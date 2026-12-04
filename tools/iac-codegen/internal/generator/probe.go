package generator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	"go.yaml.in/yaml/v4"
)

// The future-change probe answers one question for a resource: when the API grows in a typical way,
// does the resource still generate with no edit to its overrides, its hooks, or its acceptance
// file? It changes the contract the way an API team does, runs the same check as `tfgen check`, and
// reports each change that the resource cannot take.
//
// A change adds a new optional field to every message that the resource uses, or a new value to
// every enum that it uses. The new field is added to the response message and to the request
// messages together, as a real API change does. Each new name is unique.

// Probe changes, in report order.
const (
	ProbeStringField  = "string-field"
	ProbeBoolField    = "bool-field"
	ProbeIntegerField = "integer-field"
	ProbeEnumValue    = "enum-value"
	// ProbeObjectField adds an optional field that holds a new message with one string field.
	ProbeObjectField = "object-field"
	// ProbeOneOfArm adds a new arm, a new message, to every oneOf that a message has.
	ProbeOneOfArm = "oneof-arm"
	// ProbeDefaultField adds two optional fields that the server defaults: a bool that defaults to true
	// and a string that defaults to a text. Both track presence, as the contract rules need.
	ProbeDefaultField = "default-field"
	// ProbeCollectionField adds an optional list of strings and an optional map of strings.
	ProbeCollectionField = "collection-field"
	// ProbeNestedOneOf adds an optional field that holds a new message, and that message has a oneOf.
	ProbeNestedOneOf = "nested-oneof"
	// The next changes are the kinds of field that the real API added in the past months.
	// ProbeEnumField adds a field of a new enum type, and one that also has a default.
	ProbeEnumField = "enum-field"
	// ProbeMessageList adds a list of a new message, and a set of it.
	ProbeMessageList = "message-list"
	// ProbeNumberField adds a double, an int64, and an int32 that has a default and bounds.
	ProbeNumberField = "number-field"
	// ProbeReadOnlyField adds read-only fields to the response message only: a string, a timestamp and an integer.
	ProbeReadOnlyField = "readonly-field"
	// ProbeConstrainedField adds a string with a pattern and length limits, and a deprecated string.
	ProbeConstrainedField = "constrained-field"
	// ProbeScalarList adds a list of enum values and a list of int64 with a minimum size.
	ProbeScalarList = "scalar-list"
	// ProbeRequestID adds an optional string requestId to the Create body, the idempotency key of
	// the API guidelines. The key is no field of the resource, so no acceptance config sets it.
	ProbeRequestID = "request-id"
	// ProbeServerFilled adds an object field that the response message requires and the request messages
	// leave optional, to each message that a nested object holds: the server stores a value when a
	// request omits the field. A resource follows the contract for such a field with no line.
	ProbeServerFilled = "server-filled-field"
)

// defaultProbeParallel is the number of checks that run at once when the options do not say.
const defaultProbeParallel = 1

// ProbeShapeChanges are the changes that add a new message, a default or a collection: a nested object, a
// oneOf arm, a server default, a list and a map, and a oneOf inside a new object. ProbeAll tries them after
// ProbeChanges.
var ProbeShapeChanges = []string{ProbeObjectField, ProbeOneOfArm, ProbeDefaultField, ProbeCollectionField, ProbeNestedOneOf,
	ProbeEnumField, ProbeMessageList, ProbeNumberField, ProbeReadOnlyField, ProbeConstrainedField, ProbeRequestID, ProbeScalarList, ProbeServerFilled}

// ProbeChanges are the changes that Probe tries.
var ProbeChanges = []string{ProbeStringField, ProbeBoolField, ProbeIntegerField, ProbeEnumValue}

// ProbeOptions are the inputs of Probe. They are the inputs of `tfgen check`.
type ProbeOptions struct {
	Resource       string
	OpenAPIPath    string
	OperationIDs   model.OperationIDs
	OverridesPath  string
	AcceptancePath string
	// Parallel is the number of checks that run at once. A changed dashboard needs up to 4 GB for a
	// check, so the default is 1. A value below 1 is the default.
	Parallel int
	// Part and Parts select the changes that ProbeAll tries: part Part of Parts. Both 0 is every change.
	Part, Parts int
}

// ProbeResult is the outcome of one change.
type ProbeResult struct {
	Change string
	// Passed: the resource passes the check after the change, or the resource has nothing that the
	// change can touch.
	Passed bool
	// Component is the message or enum whose change breaks the resource, and Problem the first
	// issue of the check. Both are empty when Passed.
	Component, Problem string
}

// Probe tries every change in ProbeChanges on the contract of the resource. It returns an error when
// the resource does not pass the check before any change: there is nothing to compare with.
func Probe(options ProbeOptions) ([]ProbeResult, error) {
	return probeChanges(options, ProbeChanges)
}

// ProbeAll is Probe with the changes of ProbeShapeChanges after those of ProbeChanges. With Parts above
// 1, it tries only part Part of the changes: CI runs the parts of a large resource on several runners.
func ProbeAll(options ProbeOptions) ([]ProbeResult, error) {
	return probeChanges(options, probePart(slices.Concat(ProbeChanges, ProbeShapeChanges), options.Part, options.Parts))
}

// probePart returns the changes whose position has the remainder part-1 when divided by parts. Part
// 1 of 1, or no part, is every change.
func probePart(changes []string, part, parts int) []string {
	if parts <= 1 {
		return changes
	}
	var out []string
	for i, change := range changes {
		if i%parts == part-1 {
			out = append(out, change)
		}
	}
	return out
}

func probeChanges(options ProbeOptions, changes []string) ([]ProbeResult, error) {
	data, err := os.ReadFile(options.OpenAPIPath)
	if err != nil {
		return nil, fmt.Errorf("read OpenAPI %s: %w", options.OpenAPIPath, err)
	}
	if err := Check(checkOptionsOf(options, options.OpenAPIPath)); err != nil {
		return nil, fmt.Errorf("the resource fails the check before any change: %w", err)
	}
	file, err := readOverrides(options.OverridesPath)
	if err != nil {
		return nil, err
	}
	validated, err := validateOpenAPIWith(data, options.Resource, options.OperationIDs, "candidate.invalid/coralogix-management-sdk", providerModulePath, file)
	if err != nil {
		return nil, err
	}
	fieldGroups, enums := probeTargets(validated.resource)
	var inlined *overrides.Inlined
	if validated.overrides != nil {
		inlined = validated.overrides.Inlined
	}
	armGroups := probeArmTargets(fieldGroups, probeInlinedTargets(validated.resource, inlined))
	extras := &probeExtras{armEnums: probeArmEnums(validated.resource, validated.overrides)}
	if slices.Contains(changes, ProbeOneOfArm) {
		if _, _, _, err := probeOneOfCoverage(os.Stderr, data, validated, armGroups, extras); err != nil {
			return nil, err
		}
	}

	dir, err := os.MkdirTemp("", "tfgen-probe-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	// A change has its own candidate file, so the changes run at once. The dashboard needs most of
	// the time, and its changes are what the others wait for.
	parallel := options.Parallel
	if parallel < 1 {
		parallel = defaultProbeParallel
	}
	slots := make(chan struct{}, parallel)
	tryChange := func(change string, groups [][]string) error {
		slots <- struct{}{}
		defer func() { <-slots }()
		mutated, err := probeMutateWith(data, change, groups, extras)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, change+".yaml")
		if err := os.WriteFile(path, mutated, 0o600); err != nil {
			return err
		}
		var untested []string
		check := checkOptionsOf(options, path)
		check.OnUntested = func(paths []string) { untested = paths }
		if err := Check(check); err != nil {
			return err
		}
		return probeUntested(untested)
	}

	results := make([]ProbeResult, len(changes))
	var wg sync.WaitGroup
	for i, change := range changes {
		groups := fieldGroups
		switch change {
		case ProbeEnumValue:
			groups = enums
		case ProbeOneOfArm:
			groups = armGroups
		case ProbeRequestID:
			groups = probeRequestIDTargets(validated.resource)
		case ProbeServerFilled:
			groups = probeServerFilledTargets(validated.resource)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = probeChange(change, groups, tryChange)
		}()
	}
	wg.Wait()
	return results, nil
}

// probeChange tries one change on every group, and narrows a failure to one group.
func probeChange(change string, groups [][]string, try func(string, [][]string) error) ProbeResult {
	if len(groups) == 0 {
		return ProbeResult{Change: change, Passed: true}
	}
	err := try(change, groups)
	if err == nil {
		return ProbeResult{Change: change, Passed: true}
	}
	culprit, problem := probeCulprit(groups, err, func(sub [][]string) error { return try(change, sub) })
	return ProbeResult{Change: change, Component: culprit, Problem: problem}
}

func checkOptionsOf(options ProbeOptions, openAPIPath string) CheckOptions {
	return CheckOptions{
		Resource:       options.Resource,
		OpenAPIPath:    openAPIPath,
		OperationIDs:   options.OperationIDs,
		OverridesPath:  options.OverridesPath,
		AcceptancePath: options.AcceptancePath,
	}
}

// probeCulprit narrows a failing change to one group by halving, and returns the first component
// of that group and the first issue of the failure. When both halves pass alone, the groups fail
// only together, and the first group stands for them.
func probeCulprit(groups [][]string, failure error, try func([][]string) error) (string, string) {
	for len(groups) > 1 {
		half := len(groups) / 2
		if err := try(groups[:half]); err != nil {
			groups, failure = groups[:half], err
		} else if err := try(groups[half:]); err != nil {
			groups, failure = groups[half:], err
		} else {
			break
		}
	}
	return strings.Join(groups[0], "+"), firstProblem(failure)
}

// firstProblem is the first issue of an eligibility error, as "CODE location: message".
func firstProblem(err error) string {
	var eligibility *EligibilityError
	if errors.As(err, &eligibility) && len(eligibility.Report) != 0 {
		first := eligibility.Report[0]
		return strings.TrimSpace(fmt.Sprintf("%s %s: %s", first.Code, first.Location, first.Message))
	}
	return err.Error()
}

// probeTargets lists what the changes touch: the groups of messages that hold one field of the
// resource (the response message and the request messages of one object, changed together), and
// the enums.
func probeTopLevel(resource *model.Resource) ([]string, bool) {
	names := []string{resource.Name}
	for _, operation := range []model.Operation{resource.Create, resource.Update} {
		if operation.Method == "" {
			continue // the resource has no such write
		}
		component := operation.RequestComponent
		if component == "" {
			component = operation.Body
		}
		if component == "" || component == "inline" {
			return nil, false
		}
		names = append(names, component)
	}
	return names, true
}

func probeTargets(resource *model.Resource) (fieldGroups [][]string, enums [][]string) {
	c := &probeCollector{seenGroup: map[string]bool{}, seenEnum: map[string]bool{}, seen: map[*model.Type]bool{}}
	// The resource itself: the response message, and the request message of each write that it has.
	// A request body that is no component (an inline schema) cannot take the field with the response,
	// so the top level is left out: the field would be in one place only.
	if names, ok := probeTopLevel(resource); ok {
		c.addGroup(names...)
	}
	for _, field := range resource.Fields {
		c.walk(field.Type)
	}
	sort.Slice(c.groups, func(i, j int) bool { return strings.Join(c.groups[i], "+") < strings.Join(c.groups[j], "+") })
	sort.Slice(c.enums, func(i, j int) bool { return c.enums[i][0] < c.enums[j][0] })
	return c.groups, c.enums
}

// probeCollector gathers the groups and the enums of a resource type.
type probeCollector struct {
	groups, enums       [][]string
	seenGroup, seenEnum map[string]bool
	seen                map[*model.Type]bool
}

func (c *probeCollector) addGroup(names ...string) {
	var group []string
	for _, name := range names {
		if name != "" && name != "inline" && !slices.Contains(group, name) {
			group = append(group, name)
		}
	}
	key := strings.Join(group, "+")
	if len(group) != 0 && !c.seenGroup[key] {
		c.seenGroup[key] = true
		c.groups = append(c.groups, group)
	}
}

func (c *probeCollector) walk(t *model.Type) {
	if t == nil || c.seen[t] {
		return
	}
	c.seen[t] = true
	switch t.Kind {
	case model.Object:
		c.addGroup(t.Schema, t.CreateSchema, t.UpdateSchema)
		for _, field := range t.Fields {
			c.walk(field.Type)
		}
	case model.OneOf:
		// A message whose one oneOf group covers all of its fields has this kind. The typedArms lines of a
		// resource drive such messages, so they are probe targets too.
		c.addGroup(t.Schema, t.CreateSchema, t.UpdateSchema)
		for _, arm := range t.Fields {
			c.walk(arm.Type)
		}
	case model.List, model.Set, model.Map:
		c.walk(t.Elem)
	case model.Enum:
		if t.Schema != "" && !c.seenEnum[t.Schema] {
			c.seenEnum[t.Schema] = true
			c.enums = append(c.enums, []string{t.Schema})
		}
	}
}

// probeMutate returns the contract with the change applied to each group. A component that has no
// properties mapping (a message that is only an allOf) or no enum list is left as it is.
func probeMutate(data []byte, change string, groups [][]string) ([]byte, error) {
	return probeMutateWith(data, change, groups, nil)
}

// probeMutateWith is probeMutate with the extras of the oneof-arm change: the enum values that a
// requestValueBy line needs for the new arm. No extras (nil) is probeMutate.
func probeMutateWith(data []byte, change string, groups [][]string, extras *probeExtras) ([]byte, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse the contract: %w", err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil, errors.New("the contract is not a document")
	}
	schemas := mapValue(mapValue(root.Content[0], "components"), "schemas")
	if schemas == nil {
		return nil, errors.New("the contract has no components.schemas")
	}
	if probeMutateWhole(root.Content[0], schemas, change, groups) {
		clearFlowStyle(&root)
		return yaml.Marshal(&root)
	}
	for index, group := range groups {
		armEdited := false
		for _, name := range group {
			component := mapValue(schemas, name)
			switch change {
			case ProbeEnumValue:
				probeAddEnumValue(component, index)
			case ProbeObjectField:
				probeAddObjectField(schemas, component, index)
			case ProbeOneOfArm:
				extras.markFound(name, component != nil)
				if probeAddOneOfArm(schemas, component, index) {
					armEdited = true
					extras.markEdited(name)
				}
			case ProbeDefaultField:
				probeAddFields(component, index, map[string]string{
					"zzProbeDefaultBool":   "{type: boolean, default: true, x-coralogix-presence: true}",
					"zzProbeDefaultString": "{type: string, default: zz-default, x-coralogix-presence: true}",
				})
			case ProbeCollectionField:
				probeAddFields(component, index, map[string]string{
					"zzProbeList": "{type: array, items: {type: string}}",
					"zzProbeMap":  "{type: object, additionalProperties: {type: string}}",
				})
			case ProbeNestedOneOf:
				probeAddNestedOneOf(schemas, component, index)
			case ProbeEnumField, ProbeMessageList, ProbeNumberField, ProbeReadOnlyField, ProbeConstrainedField, ProbeScalarList:
				probeAddKindFields(schemas, component, index, change, name == group[0])
			default:
				probeAddField(component, change, fmt.Sprintf("zzProbe%d", index))
			}
		}
		if armEdited {
			extras.addArmValues(schemas, group, index)
		}
	}
	clearFlowStyle(&root)
	return yaml.Marshal(&root)
}

// probeMutateWhole applies the changes that edit a group as a whole (the operations of the request id, the
// required list of the server-filled field) and reports whether the change is one of them.
func probeMutateWhole(root, schemas *yaml.Node, change string, groups [][]string) bool {
	switch change {
	case ProbeRequestID:
		for _, group := range groups {
			probeAddRequestID(root, schemas, group[0])
		}
	case ProbeServerFilled:
		for index, group := range groups {
			probeAddServerFilled(schemas, group, index)
		}
	default:
		return false
	}
	return true
}

func probeAddField(component *yaml.Node, change, name string) {
	properties := mapValue(component, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode {
		return
	}
	schema := map[string]string{
		ProbeStringField:  "type: string",
		ProbeBoolField:    "type: boolean",
		ProbeIntegerField: "{type: integer, format: int32}",
	}[change]
	var value yaml.Node
	if err := yaml.Unmarshal([]byte(schema), &value); err != nil || len(value.Content) == 0 {
		return
	}
	properties.Content = append(properties.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}, value.Content[0])
}

// probeAddFields adds each field to the properties of the component. The name of a field ends with the
// index of the group, so every group has its own names.
func probeAddFields(component *yaml.Node, index int, fields map[string]string) {
	properties := mapValue(component, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode {
		return
	}
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if value := probeNode(fields[name]); value != nil {
			properties.Content = append(properties.Content, probeScalar(fmt.Sprintf("%s%d", name, index)), value)
		}
	}
}

// probeAddNestedOneOf adds an optional field that holds a new message with a oneOf of two arms and the
// entry that allows none, as the contract writes a oneOf. Every message of the group refers to the
// one new message.
func probeAddNestedOneOf(schemas, component *yaml.Node, index int) {
	properties := mapValue(component, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode {
		return
	}
	message := fmt.Sprintf("ZzProbeChoice%d", index)
	if mapValue(schemas, message) == nil {
		schemas.Content = append(schemas.Content, probeScalar(message), probeNode(
			"{type: object, oneOf: [{required: [zzProbeLeft], type: object}, {required: [zzProbeRight], type: object},"+
				" {type: object, not: {anyOf: [{required: [zzProbeLeft], type: object}, {required: [zzProbeRight], type: object}]}}],"+
				" properties: {zzProbeLeft: {type: string}, zzProbeRight: {type: string}}}"))
	}
	properties.Content = append(properties.Content, probeScalar(fmt.Sprintf("zzProbeChoice%d", index)), probeRef(message))
}

func probeAddEnumValue(component *yaml.Node, index int) {
	values := mapValue(component, "enum")
	if values == nil || values.Kind != yaml.SequenceNode || len(values.Content) == 0 {
		return
	}
	var texts []string
	for _, item := range values.Content {
		if item.Kind != yaml.ScalarNode || item.Tag != "!!str" {
			return // an enum of numbers is not a protobuf enum
		}
		texts = append(texts, item.Value)
	}
	// The new value has the prefix of the others, as a new protobuf value has.
	prefix := texts[0]
	for _, text := range texts[1:] {
		for !strings.HasPrefix(text, prefix) {
			prefix = prefix[:len(prefix)-1]
		}
	}
	if cut := strings.LastIndex(prefix, "_"); cut >= 0 {
		prefix = prefix[:cut+1]
	} else {
		prefix = ""
	}
	values.Content = append(values.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: fmt.Sprintf("%sZZ_PROBE_%d", prefix, index)})
}

// probeNested returns the name of the new message of the group at index. A message holds one string
// field. It is added to the schemas once, and every message of the group refers to it, as the
// messages of one API change refer to one new message.
func probeNested(schemas *yaml.Node, index int) string {
	name := fmt.Sprintf("ZzProbeMessage%d", index)
	if mapValue(schemas, name) == nil {
		schemas.Content = append(schemas.Content, probeScalar(name), probeNode("{type: object, properties: {zzProbeValue: {type: string}}}"))
	}
	return name
}

func probeScalar(text string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: text}
}

// probeNode reads a snippet of YAML. It returns nil for a snippet that is not valid.
func probeNode(text string) *yaml.Node {
	var value yaml.Node
	if err := yaml.Unmarshal([]byte(text), &value); err != nil || len(value.Content) == 0 {
		return nil
	}
	return value.Content[0]
}

// probeRef is the property of a field that holds the message, in the form of the contract.
func probeRef(message string) *yaml.Node {
	return probeNode(fmt.Sprintf("{allOf: [{$ref: '#/components/schemas/%s'}], description: Added by the probe.}", message))
}

func probeAddObjectField(schemas, component *yaml.Node, index int) {
	properties := mapValue(component, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode {
		return
	}
	properties.Content = append(properties.Content, probeScalar(fmt.Sprintf("zzProbeObject%d", index)), probeRef(probeNested(schemas, index)))
}

// probeAddOneOfArm adds an arm to the oneOf of the message. The oneOf is a list of arms that each
// require one property, and, when the oneOf is optional, a last entry that allows none of them. A
// message without such a list is left as it is. It reports whether it added the arm.
func probeAddOneOfArm(schemas, component *yaml.Node, index int) bool {
	properties, oneOf := mapValue(component, "properties"), mapValue(component, "oneOf")
	if properties == nil || properties.Kind != yaml.MappingNode || oneOf == nil || oneOf.Kind != yaml.SequenceNode {
		return false
	}
	name := armName(index)
	arm := func() *yaml.Node { return probeNode(fmt.Sprintf("{required: [%s], type: object}", name)) }
	at := len(oneOf.Content)
	for i, entry := range oneOf.Content {
		if not := mapValue(entry, "not"); not != nil {
			at = i
			if anyOf := mapValue(not, "anyOf"); anyOf != nil && anyOf.Kind == yaml.SequenceNode {
				anyOf.Content = append(anyOf.Content, arm())
			}
		}
	}
	entries := append([]*yaml.Node{}, oneOf.Content[:at]...)
	entries = append(entries, arm())
	oneOf.Content = append(entries, oneOf.Content[at:]...)
	properties.Content = append(properties.Content, probeScalar(name), probeRef(probeNested(schemas, index)))
	return true
}

// probeUntested fails when a field that the probe added is one that no config of the acceptance test
// sets. The field would ship untested: the test that a person has to extend is the gap.
func probeUntested(paths []string) error {
	var probe []string
	for _, path := range paths {
		if strings.Contains(path, "zz_probe") {
			probe = append(probe, path)
		}
	}
	if len(probe) == 0 {
		return nil
	}
	return &EligibilityError{Report: issue.Report{{
		Code:        "FIELD_UNTESTED",
		Location:    "acceptance",
		Message:     "No config of the acceptance test sets " + strings.Join(probe, ", ") + ".",
		Remediation: "Make the generated test set the new field, with no line in the acceptance file.",
	}}}
}

// probeKindFields are the fields of the changes that add the kinds of field that the real API added. The
// text is the schema of the field in the form of the contract. {enum} and {message} stand for a new enum
// and a new message of the group. A field with responseOnly is added to the response message only.
var probeKindFields = map[string][]struct {
	name, schema string
	responseOnly bool
}{
	ProbeEnumField: {
		{"zzProbeEnum", "{allOf: [{$ref: '#/components/schemas/{enum}'}], description: Added by the probe.}", false},
		{"zzProbeEnumDefault", "{allOf: [{$ref: '#/components/schemas/{enum}'}], default: ZZ_PROBE_ENUM_FIRST, description: Added by the probe.}", false},
	},
	ProbeMessageList: {
		{"zzProbeMessageList", "{type: array, minItems: 0, maxItems: 10, items: {$ref: '#/components/schemas/{message}'}}", false},
		{"zzProbeMessageSet", "{type: array, minItems: 0, maxItems: 10, x-coralogix-collection: set, items: {$ref: '#/components/schemas/{message}'}}", false},
	},
	ProbeNumberField: {
		{"zzProbeDouble", "{type: number, format: double, minimum: 0, multipleOf: 0.5, x-coralogix-presence: true}", false},
		{"zzProbeInt64", "{type: integer, format: int64, minimum: 1, maximum: 100, x-coralogix-presence: true}", false},
		{"zzProbeBounded", "{type: integer, format: int32, default: 5, minimum: 1, maximum: 10, x-coralogix-presence: true}", false},
	},
	ProbeReadOnlyField: {
		{"zzProbeReadString", "{type: string, readOnly: true, minLength: 1, maxLength: 64, x-coralogix-presence: true}", true},
		{"zzProbeReadTime", "{type: string, format: date-time, readOnly: true, x-coralogix-presence: true}", true},
		{"zzProbeReadInt", "{type: integer, format: int32, readOnly: true, minimum: 0, maximum: 1000}", true},
	},
	ProbeConstrainedField: {
		{"zzProbeConstrained", "{type: string, minLength: 1, maxLength: 64, pattern: '^[a-z]+$', x-coralogix-presence: true}", false},
		{"zzProbeDeprecated", "{type: string, deprecated: true, x-coralogix-presence: true}", false},
	},
	ProbeScalarList: {
		{"zzProbeEnumList", "{type: array, minItems: 0, maxItems: 10, items: {$ref: '#/components/schemas/{enum}'}}", false},
		{"zzProbeInt64List", "{type: array, minItems: 1, maxItems: 10, items: {type: integer, format: int64}}", false},
	},
}

// probeAddKindFields adds the fields of the change to the component. The new enum and the new message are
// added to the schemas once for the group. isResponse is true for the response message of the group.
func probeAddKindFields(schemas, component *yaml.Node, index int, change string, isResponse bool) {
	properties := mapValue(component, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode {
		return
	}
	enum, message := fmt.Sprintf("ZzProbeEnum%d", index), probeNested(schemas, index)
	if mapValue(schemas, enum) == nil {
		schemas.Content = append(schemas.Content, probeScalar(enum), probeNode(
			"{type: string, enum: [ZZ_PROBE_ENUM_UNSPECIFIED, ZZ_PROBE_ENUM_FIRST, ZZ_PROBE_ENUM_SECOND]}"))
	}
	for _, field := range probeKindFields[change] {
		if field.responseOnly && !isResponse {
			continue
		}
		text := strings.NewReplacer("{enum}", enum, "{message}", message).Replace(field.schema)
		if value := probeNode(text); value != nil {
			properties.Content = append(properties.Content, probeScalar(fmt.Sprintf("%s%d", field.name, index)), value)
		}
	}
}

// probeRequestIDTargets returns the Create operation of the resource, as a group of one name, when
// the Create body can take an idempotency key that Update does not have. The key is the same
// property in both bodies when they are one component or one call, and then it is a field of the resource.
func probeRequestIDTargets(resource *model.Resource) [][]string {
	create, update := resource.Create, resource.Update
	if resource.Singleton || update.Method == "" || update.OperationID == "" {
		return nil // a singleton is set by one call, which is its Create and its Update
	}
	if create.Method == "" || create.OperationID == "" || create.Body == "" || create.BodyItems {
		return nil
	}
	if (create.Path == update.Path && create.Method == update.Method) || create.OperationID == update.OperationID || (create.Body != "inline" && create.Body == update.Body) {
		return nil // one call writes the resource, so a property of its body is a field
	}
	return [][]string{{create.OperationID}}
}

// probeAddRequestID adds an optional string requestId to the Create body of the operation. The body
// is the component that the operation refers to, or the inline schema. A body that has the
// property already stays as it is.
func probeAddRequestID(root, schemas *yaml.Node, operationID string) {
	body := probeCreateBody(root, schemas, operationID)
	properties := mapValue(body, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode || mapValue(properties, "requestId") != nil {
		return
	}
	if value := probeNode("{type: string, x-coralogix-presence: true}"); value != nil {
		properties.Content = append(properties.Content, probeScalar("requestId"), value)
	}
}

// probeCreateBody returns the schema node of the request body of an operation, or nil.
func probeCreateBody(root, schemas *yaml.Node, operationID string) *yaml.Node {
	paths := mapValue(root, "paths")
	if paths == nil {
		return nil
	}
	for i := 1; i < len(paths.Content); i += 2 {
		item := paths.Content[i]
		for j := 1; j < len(item.Content); j += 2 {
			operation := item.Content[j]
			if id := mapValue(operation, "operationId"); id == nil || id.Value != operationID {
				continue
			}
			schema := mapValue(mapValue(mapValue(mapValue(operation, "requestBody"), "content"), "application/json"), "schema")
			if ref := mapValue(schema, "$ref"); ref != nil {
				return mapValue(schemas, strings.TrimPrefix(ref.Value, "#/components/schemas/"))
			}
			return schema
		}
	}
	return nil
}

// probeServerFilledTargets returns the groups of messages of the nested objects that the resource holds
// through objects only. A field that the server fills in is covered there: a top-level field is refused
// by the contract check, and a field inside a list, set, or map item or a oneOf is refused by the
// generator, so the probe does not ask for what no resource can take.
func probeServerFilledTargets(resource *model.Resource) [][]string {
	c := &probeCollector{seenGroup: map[string]bool{}, seenEnum: map[string]bool{}, seen: map[*model.Type]bool{}}
	var walk func(t *model.Type)
	walk = func(t *model.Type) {
		if t == nil || t.Kind != model.Object || t.Schema == "" || c.seen[t] {
			return
		}
		c.seen[t] = true
		// A component that a request shares with the response has one "required" list: a field in it
		// is required in the request too, so the contract cannot state the field that the server fills
		// in there (it is a required field, which is another change).
		requests := slices.DeleteFunc([]string{t.CreateSchema, t.UpdateSchema}, func(name string) bool { return name == "" })
		if len(requests) != 0 && !slices.Contains(requests, t.Schema) {
			c.addGroup(t.Schema, t.CreateSchema, t.UpdateSchema)
		}
		for _, field := range t.Fields {
			walk(field.Type)
		}
	}
	for _, field := range resource.Fields {
		if field.Type != nil && field.Type.Kind == model.Object {
			for _, nested := range field.Type.Fields {
				walk(nested.Type)
			}
		}
	}
	sort.Slice(c.groups, func(i, j int) bool { return strings.Join(c.groups[i], "+") < strings.Join(c.groups[j], "+") })
	return c.groups
}

// probeAddServerFilled adds an object field to each message of the group, and lists it in the "required"
// list of the response message (the first of the group) only.
func probeAddServerFilled(schemas *yaml.Node, group []string, index int) {
	message := fmt.Sprintf("ZzProbeFilled%d", index)
	if mapValue(schemas, message) == nil {
		schemas.Content = append(schemas.Content, probeScalar(message), probeNode(
			"{type: object, description: Added by the probe., properties: {zzProbeFilledValue: {type: string, x-coralogix-presence: true}}}"))
	}
	name := fmt.Sprintf("zzProbeFilled%d", index)
	for i, component := range group {
		node := mapValue(schemas, component)
		properties := mapValue(node, "properties")
		if properties == nil || properties.Kind != yaml.MappingNode {
			continue
		}
		properties.Content = append(properties.Content, probeScalar(name), probeRef(message))
		if i != 0 {
			continue
		}
		if required := mapValue(node, "required"); required != nil && required.Kind == yaml.SequenceNode {
			required.Content = append(required.Content, probeScalar(name))
		} else if node != nil && node.Kind == yaml.MappingNode {
			list := probeNode("[" + name + "]")
			node.Content = append(node.Content, probeScalar("required"), list)
		}
	}
}
