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
	ProbeEnumField, ProbeMessageList, ProbeNumberField, ProbeReadOnlyField, ProbeConstrainedField, ProbeRequestID, ProbeServerFilled, ProbeScalarList}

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
	armGroups = probeAddTopArmGroup(armGroups, validated.resource, inlined)
	extras := newProbeExtras(validated.resource, validated.overrides)
	var uncovered []string
	if slices.Contains(changes, ProbeOneOfArm) {
		var err error
		if _, _, uncovered, err = probeOneOfCoverage(os.Stderr, data, validated, armGroups, extras); err != nil {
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
		return probeTryChange(options, dir, data, extras, change, groups)
	}

	results := make([]ProbeResult, len(changes))
	var wg sync.WaitGroup
	for i, change := range changes {
		groups := probeGroupsFor(change, validated.resource, fieldGroups, enums, armGroups)
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = probeChange(change, groups, tryChange)
		}()
	}
	wg.Wait()
	// A oneOf that the arm change cannot reach is a blind spot: a new arm of it would go unchecked.
	// It fails the change, as a oneOf that the generator rejects does.
	probeFailUncovered(changes, results, uncovered)
	return results, nil
}

// probeFailUncovered fails the oneof-arm result when the arm change cannot reach some oneOf.
func probeFailUncovered(changes []string, results []ProbeResult, uncovered []string) {
	if len(uncovered) == 0 {
		return
	}
	for i, change := range changes {
		if change == ProbeOneOfArm {
			results[i] = probeUncoveredResult(results[i], uncovered)
		}
	}
}

// probeTryChange writes the candidate with the change and runs the check on it.
func probeTryChange(options ProbeOptions, dir string, data []byte, extras *probeExtras, change string, groups [][]string) error {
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

// probeGroupsFor returns the groups that a change edits.
func probeGroupsFor(change string, resource *model.Resource, fieldGroups, enums, armGroups [][]string) [][]string {
	switch change {
	case ProbeEnumValue:
		return enums
	case ProbeOneOfArm:
		return armGroups
	case ProbeRequestID:
		return probeRequestIDTargets(resource)
	case ProbeServerFilled:
		return probeServerFilledTargets(resource)
	}
	return fieldGroups
}

// probeUncoveredResult makes the result of the oneof-arm change a failure that names the first oneOf
// that the change skipped. A failure that the check found stays the first problem.
func probeUncoveredResult(result ProbeResult, uncovered []string) ProbeResult {
	if !result.Passed {
		return result
	}
	unit, reason, _ := strings.Cut(uncovered[0], ": ")
	return ProbeResult{Change: result.Change, Component: unit, Problem: "COVERAGE_GAP oneof-arm: the probe cannot add an arm to this oneOf (" + reason + ")"}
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

// probeTopNames lists what holds the top-level oneOf of the resource: the response message, and the
// request body of each write that it has. A request body that is no component (an inline schema) is
// named "op:<operationId>": the oneof-arm change edits it with the response, as a real API change does.
func probeTopNames(resource *model.Resource) []string {
	names := []string{resource.Name}
	for _, operation := range []model.Operation{resource.Create, resource.Update} {
		if operation.Method == "" {
			continue // the resource has no such write
		}
		name := operation.RequestComponent
		if name == "" {
			name = operation.Body
		}
		if name == "inline" && operation.OperationID != "" {
			name = probeOpPrefix + operation.OperationID
		}
		if name != "" && name != "inline" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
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
		var newArms []probeArm
		for _, name := range group {
			component := probeComponent(root.Content[0], schemas, name)
			added := probeMutateMember(schemas, component, change, name, group, index, extras)
			if len(added) != 0 {
				newArms = probeMergeArms(newArms, added)
			}
		}
		if len(newArms) != 0 {
			extras.addArmValues(schemas, group, newArms)
		}
	}
	clearFlowStyle(&root)
	return yaml.Marshal(&root)
}

// probeMutateMember applies the change to one member of a group. It returns the new oneOf arms that the
// member got, which only the oneof-arm change has.
func probeMutateMember(schemas, component *yaml.Node, change, name string, group []string, index int, extras *probeExtras) []probeArm {
	switch change {
	case ProbeEnumValue:
		probeAddEnumValue(component, index)
	case ProbeObjectField:
		probeAddObjectField(schemas, component, index)
	case ProbeOneOfArm:
		extras.markFound(name, component != nil)
		added := probeAddOneOfArm(schemas, component, index)
		if len(added) != 0 {
			extras.markEdited(name)
		}
		return added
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
	return nil
}

// probeOpPrefix starts the name of a group member that is the inline request body of an operation:
// "op:" and the operationId. The body is no component, so the name of the operation stands for it.
const probeOpPrefix = "op:"

// probeComponent returns the schema node of a group member: a component, or the inline request body
// of an operation. It returns nil for a name that the contract does not have.
func probeComponent(root, schemas *yaml.Node, name string) *yaml.Node {
	if id, ok := strings.CutPrefix(name, probeOpPrefix); ok {
		return probeCreateBody(root, schemas, id)
	}
	return mapValue(schemas, name)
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

// probeArm is a new arm of a oneOf that the probe added, with the arms that the oneOf had before.
type probeArm struct {
	name     string
	existing []string
}

// probeArmNameAt is the name of the new arm of the k-th oneOf of a message in the group at index. A
// message with one oneOf has one arm name per group. A message with several oneOfs (an allOf of
// oneOfs) has one more name for each other oneOf, so the names are unique in the message.
func probeArmNameAt(index, k int) string {
	if k == 0 {
		return armName(index)
	}
	return fmt.Sprintf("zzProbeArm%dOneOf%d", index, k)
}

// probeOneOfLists returns the oneOf lists of a message: its own oneOf, and the oneOf of each entry of
// its allOf. The contract writes a message with two or more oneOfs as an allOf of oneOfs.
func probeOneOfLists(component *yaml.Node) []*yaml.Node {
	var lists []*yaml.Node
	if oneOf := mapValue(component, "oneOf"); oneOf != nil && oneOf.Kind == yaml.SequenceNode {
		lists = append(lists, oneOf)
	}
	if allOf := mapValue(component, "allOf"); allOf != nil && allOf.Kind == yaml.SequenceNode {
		for _, entry := range allOf.Content {
			if oneOf := mapValue(entry, "oneOf"); oneOf != nil && oneOf.Kind == yaml.SequenceNode {
				lists = append(lists, oneOf)
			}
		}
	}
	return lists
}

// probeMergeArms adds the arms of more to arms, one entry for each name.
func probeMergeArms(arms, more []probeArm) []probeArm {
	for _, arm := range more {
		i := slices.IndexFunc(arms, func(a probeArm) bool { return a.name == arm.name })
		if i < 0 {
			arms = append(arms, arm)
			continue
		}
		for _, existing := range arm.existing {
			if !slices.Contains(arms[i].existing, existing) {
				arms[i].existing = append(arms[i].existing, existing)
			}
		}
	}
	return arms
}

// probeNestedEmpty returns the name of a new message with no fields, added once for the group at index.
// A oneOf whose arms all have no fields is a choice of a name (a refresh interval, a mode), and a new
// arm of it has no fields either.
func probeNestedEmpty(schemas *yaml.Node, index int) string {
	name := fmt.Sprintf("ZzProbeEmpty%d", index)
	if mapValue(schemas, name) == nil {
		schemas.Content = append(schemas.Content, probeScalar(name), probeNode("{type: object, additionalProperties: false}"))
	}
	return name
}

// probeArmsAreFieldless reports whether the oneOf has arms, and every arm is a message with no fields.
func probeArmsAreFieldless(schemas, properties *yaml.Node, arms []string) bool {
	if len(arms) == 0 {
		return false
	}
	for _, arm := range arms {
		property := mapValue(properties, arm)
		ref := mapValue(property, "$ref")
		if ref == nil {
			if allOf := mapValue(property, "allOf"); allOf != nil && allOf.Kind == yaml.SequenceNode && len(allOf.Content) == 1 {
				ref = mapValue(allOf.Content[0], "$ref")
			}
		}
		if ref == nil {
			return false
		}
		message := mapValue(schemas, strings.TrimPrefix(ref.Value, "#/components/schemas/"))
		if message == nil || mapValue(message, "type") == nil || mapValue(message, "type").Value != "object" {
			return false
		}
		if fields := mapValue(message, "properties"); fields != nil && len(fields.Content) != 0 {
			return false
		}
		if mapValue(message, "allOf") != nil || mapValue(message, "oneOf") != nil {
			return false
		}
	}
	return true
}

// probeAddOneOfArm adds an arm to each oneOf of the message. A oneOf is a list of arms that each
// require one property, and, when the oneOf is optional, a last entry that allows none of them. A
// message without such a list is left as it is. It returns the arms that it added.
func probeAddOneOfArm(schemas, component *yaml.Node, index int) []probeArm {
	properties := mapValue(component, "properties")
	if properties == nil || properties.Kind != yaml.MappingNode {
		return nil
	}
	var added []probeArm
	for k, oneOf := range probeOneOfLists(component) {
		name := probeArmNameAt(index, k)
		arm := func() *yaml.Node { return probeNode(fmt.Sprintf("{required: [%s], type: object}", name)) }
		at := len(oneOf.Content)
		var existing []string
		for i, entry := range oneOf.Content {
			if required := mapValue(entry, "required"); required != nil && required.Kind == yaml.SequenceNode {
				for _, item := range required.Content {
					existing = append(existing, item.Value)
				}
			}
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
		var message string
		if probeArmsAreFieldless(schemas, properties, existing) {
			message = probeNestedEmpty(schemas, index)
		} else {
			message = probeNested(schemas, index)
		}
		properties.Content = append(properties.Content, probeScalar(name), probeRef(message))
		added = append(added, probeArm{name: name, existing: existing})
	}
	return added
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
