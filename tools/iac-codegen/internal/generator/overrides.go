package generator

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	iacoverrides "github.com/coralogix/coralogix-management-sdk/iac/overrides"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
	"go.yaml.in/yaml/v4"
)

// overridesPath returns the file to read: the explicit path, else the file in the
// output directory when it exists, else "".
func overridesPath(options Options) string {
	if options.OverridesPath != "" {
		return options.OverridesPath
	}
	if options.OutputDir == "" {
		return ""
	}
	candidate := filepath.Join(options.OutputDir, overrides.FileName)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}

// keepOverrides adds the behavior-overrides file of the output directory to the files
// to publish. Publish replaces the whole directory, so the file must go with the new files.
// A file at another path stays where it is.
func keepOverrides(options Options, files map[string][]byte) error {
	path := overridesPath(options)
	if path == "" || filepath.Base(path) != overrides.FileName {
		return nil
	}
	inOutput, err := sameDirectory(filepath.Dir(path), options.OutputDir)
	if err != nil || !inOutput {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read overrides %s: %w", path, err)
	}
	files[overrides.FileName] = data
	return nil
}

func sameDirectory(a, b string) (bool, error) {
	absA, err := filepath.Abs(a)
	if err != nil {
		return false, err
	}
	absB, err := filepath.Abs(b)
	if err != nil {
		return false, err
	}
	return absA == absB, nil
}

// readOverrides reads the file. It returns nil for the empty path: a new resource.
func readOverrides(path string) (*overrides.File, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read overrides %s: %w", path, err)
	}
	file, err := overrides.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("overrides %s: %w", path, err)
	}
	// A value that the API adds to an enum is named without an edit of the file.
	file.PlainNewValues = true
	return file, nil
}

// fillEnums sets the accepted values of every enums line from its contract enum, so a value that
// the API adds is accepted without a line. A line whose component is missing or is not an enum is
// left for overrideIssues to report.
func fillEnums(doc *v3.Document, file *overrides.File) issue.Report {
	if doc.Components == nil || doc.Components.Schemas == nil {
		return nil
	}
	var report issue.Report
	for _, name := range slices.Sorted(maps.Keys(file.Enums)) {
		component, _, _ := strings.Cut(name, "@")
		proxy := doc.Components.Schemas.GetOrZero(component)
		if proxy == nil {
			continue
		}
		schema, err := proxy.BuildSchema()
		if err != nil || len(schema.Enum) == 0 {
			continue
		}
		contract := make([]string, 0, len(schema.Enum))
		for _, n := range schema.Enum {
			contract = append(contract, n.Value)
		}
		err = file.FillEnum(name, contract)
		if err == nil {
			continue
		}
		item := issue.Issue{Code: "OVERRIDE_INVALID", Location: overrides.FileName + ":enums." + name, Message: err.Error(), Remediation: "Fix the enums line."}
		var undecided *overrides.UndecidedNames
		if errors.As(err, &undecided) {
			item.Code = "ENUM_NAME_UNDECIDED"
			item.Remediation = fmt.Sprintf("Add a names entry for each of these values to enums.%s: the Terraform value that a user writes.", name)
		}
		report = append(report, item)
	}
	return report
}

// overrideIssues reports every line of the file that does not match the contract.
// A line that matches nothing is an error, so a stale line cannot stay in the file.
func overrideIssues(doc *v3.Document, component string, file *overrides.File, ids model.OperationIDs, policy model.Policy) issue.Report {
	var report issue.Report
	if file.Resource != component {
		report = append(report, issue.Issue{
			Code:        "OVERRIDE_RESOURCE_MISMATCH",
			Location:    overrides.FileName,
			Message:     fmt.Sprintf("The file is for resource %q, but the selected resource is %q.", file.Resource, component),
			Remediation: "Use the behavior-overrides file of the selected resource.",
		})
	}
	// A skip line of the resource component can name a field that only the requests have.
	requestOnly, err := model.RequestOnlyFields(doc, component, ids, policy)
	if err != nil {
		requestOnly = nil // the model reports the operations that it cannot resolve
	}
	requested := requestComponents(doc, requestOperations(doc, component, ids, file))
	root, _ := model.BuildWithPolicy(doc, component, ids, policy) // Model issues are reported by the contract check.
	createOptional := createOptionalFields(doc, component, ids, file)
	response := responseComponents(doc, component)
	for _, line := range file.Lines() {
		if line.Kind == overrides.KindField && line.Component == component && slices.Equal(line.Keys, []string{"skip"}) && slices.Contains(requestOnly, line.Field) {
			continue
		}
		if line.Kind == overrides.KindField && !response[line.Component] && doc.Components != nil && doc.Components.Schemas.GetOrZero(line.Component) != nil {
			report = append(report, issue.Issue{
				Code:        "OVERRIDE_UNUSED",
				Location:    overrides.FileName + ":" + line.String(),
				Message:     fmt.Sprintf("The response of the resource does not reach %s, so Terraform has no attribute from it, and the line changes nothing.", line.Component),
				Remediation: "Put the line on the component of the field in the Get response, or delete it.",
			})
			continue
		}
		if problem := lineProblem(doc, line, component, file, requested, root, createOptional); problem != nil {
			report = append(report, issue.Issue{
				Code:        cmp.Or(problem.code, "OVERRIDE_UNUSED"),
				Location:    overrides.FileName + ":" + line.String(),
				Message:     problem.message,
				Remediation: problem.remediation(line),
			})
		}
	}
	report = append(report, dataSourceIssues(file)...)
	return report.Normalize()
}

// lineIssue says what is wrong with one line of the file. stale names the keys of a field line
// that the contract now states. It is empty when the whole line is wrong.
type lineIssue struct {
	code    string // OVERRIDE_UNUSED when empty
	message string
	stale   []string
	fix     string // what to do, when the issue is not about a stale line
}

func wholeLine(err error) *lineIssue {
	if err == nil {
		return nil
	}
	return &lineIssue{message: err.Error()}
}

// remediation tells what to delete. A field line can set several keys, and the contract can
// state only some of them. The other keys still keep the released behavior.
func (i *lineIssue) remediation(line overrides.Line) string {
	if i.fix != "" {
		return i.fix
	}
	if len(i.stale) == 0 {
		return "Delete the line: the API contract no longer differs here, or fix the name."
	}
	keep := slices.DeleteFunc(slices.Clone(line.Keys), func(key string) bool { return slices.Contains(i.stale, key) })
	if len(keep) == 0 {
		return "Delete the line: the API contract now states everything that it sets."
	}
	return fmt.Sprintf("Delete only the key %s. Keep %s: the contract does not state it.", strings.Join(i.stale, ", "), strings.Join(keep, ", "))
}

// lineProblem checks one line. resource is the component of the resource response. requested are
// the components that a request body reaches.
func lineProblem(doc *v3.Document, line overrides.Line, resource string, file *overrides.File, requested map[string]bool, root *model.Resource, createOptional map[string]bool) *lineIssue {
	if doc.Components == nil || doc.Components.Schemas == nil {
		return wholeLine(errors.New("the API contract has no component schemas"))
	}
	// An enums entry "<Enum>@<variant>" is another spelling of the contract enum <Enum>. Other lines
	// name a component exactly.
	contractComponent := line.Component
	if line.Kind == overrides.KindEnum {
		contractComponent, _, _ = strings.Cut(line.Component, "@")
	}
	proxy := doc.Components.Schemas.GetOrZero(contractComponent)
	if proxy == nil {
		return wholeLine(fmt.Errorf("no component %q", contractComponent))
	}
	schema, err := proxy.BuildSchema()
	if err != nil {
		return wholeLine(fmt.Errorf("component %q: %w", line.Component, err))
	}
	if line.Kind == overrides.KindField || line.Kind == overrides.KindGroup {
		if schema, err = withInlinedFields(schema, file, line.Component); err != nil {
			return wholeLine(err)
		}
	}
	switch line.Kind {
	case overrides.KindEnum:
		return enumLineProblem(schema, line)
	case overrides.KindEmptyRequired:
		// A missing required list means that no field is required.
		return wholeLine(fmt.Errorf("component %q: a missing required list already means that no field is required, so no override is needed", line.Component))
	case overrides.KindField:
		nested := line.Component != resource
		// A nested component that only a response reaches binds no request: the request holds its
		// own component in that place, such as an input object next to its output object.
		responseOnly := nested && !requested[line.Component]
		if !nested && root != nil {
			for _, field := range root.Fields {
				if field.Name == line.Field && field.Create != nil && !field.Create.Required {
					// A response requirement does not make the field required in Create.
					responseOnly = true
				}
			}
		}
		// The resource component can be one that only the response reaches too: Create has a body of
		// its own. Then the required list of the response says nothing about a field that Create
		// leaves optional without a default, and the line is what makes it required in Terraform.
		var byCreate map[string]bool
		if !nested && !requested[line.Component] {
			byCreate = createOptional
		}
		return fieldLineProblem(schema, line, siblingFields(file, resource, line), nested, responseOnly, byCreate)
	case overrides.KindGroup:
		for _, field := range line.GroupFields {
			if schema.Properties == nil || schema.Properties.GetOrZero(field) == nil {
				return wholeLine(fmt.Errorf("component %q has no field %q", line.Component, field))
			}
		}
	}
	return nil
}

// createOperationID returns the operation that creates the resource: the file names it, or an
// option does, or the model finds it. It returns "" when it cannot be resolved yet.
func createOperationID(doc *v3.Document, component string, ids model.OperationIDs, file *overrides.File) string {
	if o := file.API.Operations; o != nil && o.Create != "" {
		return o.Create
	}
	if ids.Create != "" {
		return ids.Create
	}
	resource, err := model.BuildWithPolicy(doc, component, ids, file.Policy())
	if err != nil {
		return ""
	}
	return resource.Create.OperationID
}

// createOptionalFields returns the fields of the resource component (the fields of its inlined
// objects too) that the Create request body has, leaves optional, and gives no default. A field in
// an inlined object is optional when the body or the object leaves it optional. It returns nil when
// the Create body cannot be read.
func createOptionalFields(doc *v3.Document, component string, ids model.OperationIDs, file *overrides.File) map[string]bool {
	id := createOperationID(doc, component, ids, file)
	if id == "" || doc.Paths == nil || doc.Paths.PathItems == nil || doc.Components == nil || doc.Components.Schemas == nil {
		return nil
	}
	var body *base.Schema
	for _, item := range doc.Paths.PathItems.FromOldest() {
		for _, op := range item.GetOperations().FromOldest() {
			if op.OperationId != id || op.RequestBody == nil || op.RequestBody.Content == nil {
				continue
			}
			for _, media := range op.RequestBody.Content.FromOldest() {
				if media.Schema != nil {
					body, _ = media.Schema.BuildSchema()
				}
				break
			}
		}
	}
	proxy := doc.Components.Schemas.GetOrZero(component)
	if body == nil || body.Properties == nil || proxy == nil {
		return nil
	}
	resource, err := proxy.BuildSchema()
	if err != nil {
		return nil
	}
	if resource, err = withInlinedFields(resource, file, component); err != nil || resource.Properties == nil {
		return nil
	}
	var inlined []string
	for _, line := range file.Lines() {
		if line.Kind == overrides.KindField && line.Component == component && line.Inline {
			inlined = append(inlined, line.Field)
		}
	}
	hasDefault := func(p *base.SchemaProxy) bool {
		built, err := p.BuildSchema()
		return err != nil || built.Default != nil
	}
	out := map[string]bool{}
	for name := range resource.Properties.KeysFromOldest() {
		if direct := body.Properties.GetOrZero(name); direct != nil {
			out[name] = !slices.Contains(body.Required, name) && !hasDefault(direct)
			continue
		}
		for _, parent := range inlined {
			parentProxy := body.Properties.GetOrZero(parent)
			if parentProxy == nil {
				continue
			}
			object, err := parentProxy.BuildSchema()
			if err != nil {
				continue
			}
			if len(object.AllOf) == 1 {
				if object, err = object.AllOf[0].BuildSchema(); err != nil {
					continue
				}
			}
			if object.Properties == nil {
				continue
			}
			if child := object.Properties.GetOrZero(name); child != nil {
				out[name] = !(slices.Contains(body.Required, parent) && slices.Contains(object.Required, name)) && !hasDefault(child)
			}
		}
	}
	return out
}

// withInlinedFields returns the component with the fields of its inlined objects: they are
// attributes of the component, so their lines are lines of the component. An inlined object can
// inline an object of its own (its lines inline a field), and the fields of that one are attributes of
// the component too. The model checks that an inlined field is an object.
func withInlinedFields(schema *base.Schema, file *overrides.File, component string) (*base.Schema, error) {
	if schema.Properties == nil || len(inlinedFieldsOf(file, component)) == 0 {
		return schema, nil
	}
	out := *schema
	out.Properties = orderedmap.New[string, *base.SchemaProxy]()
	out.Required = slices.Clone(schema.Required)
	for name, proxy := range schema.Properties.FromOldest() {
		out.Properties.Set(name, proxy)
	}
	if err := addInlinedFields(&out, schema, file, component, 0); err != nil {
		return nil, err
	}
	return &out, nil
}

// inlinedFieldsOf returns the fields of the component that the file inlines.
func inlinedFieldsOf(file *overrides.File, component string) []string {
	var inlined []string
	for _, line := range file.Lines() {
		if line.Kind == overrides.KindField && line.Component == component && line.Inline {
			inlined = append(inlined, line.Field)
		}
	}
	return inlined
}

// addInlinedFields adds the fields of the objects that the lines of holder inline to out, and then the
// fields of the objects that those objects inline, to a depth of 8 levels.
func addInlinedFields(out *base.Schema, holder *base.Schema, file *overrides.File, component string, depth int) error {
	if depth > 8 || holder.Properties == nil {
		return nil
	}
	for _, name := range inlinedFieldsOf(file, component) {
		proxy := holder.Properties.GetOrZero(name)
		if proxy == nil {
			continue // the line of the inlined field reports it
		}
		object, err := proxy.BuildSchema()
		if err != nil {
			return fmt.Errorf("field %q: %w", name, err)
		}
		objectComponent := refComponent(proxy)
		if len(object.AllOf) == 1 {
			objectComponent = refComponent(object.AllOf[0])
			if object, err = object.AllOf[0].BuildSchema(); err != nil {
				return fmt.Errorf("field %q: %w", name, err)
			}
		}
		if object.Properties == nil {
			continue
		}
		for child, childProxy := range object.Properties.FromOldest() {
			// A field of the object with the name of the inlined field takes its place, and the other
			// keys of the line of the inlined field are its keys.
			if out.Properties.GetOrZero(child) == nil || child == name {
				out.Properties.Set(child, childProxy)
			}
		}
		out.Required = append(out.Required, object.Required...)
		if objectComponent != "" {
			if err := addInlinedFields(out, object, file, objectComponent, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

// refComponent returns the name of the component that the schema proxy refers to, or "".
func refComponent(proxy *base.SchemaProxy) string {
	ref := proxy.GetReference()
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[i+1:]
	}
	return ""
}

// enumLineProblem checks an enums line. Each value that the file names must be in the contract.
// A value of the contract that the line does not reject is accepted, so a new API value needs no line.
func enumLineProblem(schema *base.Schema, line overrides.Line) *lineIssue {
	if len(schema.Enum) == 0 {
		return wholeLine(fmt.Errorf("component %q is not an enum", line.Component))
	}
	contract := make([]string, 0, len(schema.Enum))
	for _, n := range schema.Enum {
		contract = append(contract, n.Value)
	}
	for _, value := range slices.Concat(line.EnumValues, line.EnumRejected) {
		if !slices.Contains(contract, value) {
			return wholeLine(fmt.Errorf("enum %q has no value %q", line.Component, value))
		}
	}
	if hasZeroValue(contract) && line.EnumZero == "" && !line.EnumZeroNull {
		return &lineIssue{
			code:    "ENUM_ZERO_UNDECIDED",
			message: fmt.Sprintf("enum %q has the zero value %s, but the line has no zero", line.Component, contract[0]),
			fix:     "Add zero with the Terraform value of the zero value, or zeroNull: true when the released resource read it as null. Without either, a response that has the value fails with Unsupported API value.",
		}
	}
	if (line.EnumZero != "" || line.EnumZeroNull) && !hasZeroValue(contract) {
		return &lineIssue{
			code:    "ENUM_ZERO_INVALID",
			message: fmt.Sprintf("enum %q starts with %s, a business value, not a *_UNSPECIFIED sentinel", line.Component, contract[0]),
			fix:     "Remove zero and put that value in values. A missing field reads back as that first value, not as an enum zero.",
		}
	}
	return nil
}

// hasZeroValue reports whether the first value of the enum is the protobuf zero value.
func hasZeroValue(contract []string) bool { return overrides.HasZeroValue(contract) }

// requestOperations returns the ids of the Create and Update operations of the resource. The ids
// that api.operations names come first: an upsert or a delete: none contract builds only after
// reshape, which runs later, and it always names them. Otherwise the model infers them, and
// nil means that it cannot be built yet; the build then reports why.
func requestOperations(doc *v3.Document, component string, ids model.OperationIDs, file *overrides.File) map[string]bool {
	if o := file.API.Operations; o != nil && o.Create != "" && o.Update != "" {
		return map[string]bool{o.Create: true, o.Update: true}
	}
	if ids.Create != "" && ids.Update != "" {
		return map[string]bool{ids.Create: true, ids.Update: true}
	}
	resource, err := model.BuildWithPolicy(doc, component, ids, file.Policy())
	if err != nil {
		return nil
	}
	out := map[string]bool{}
	for _, id := range []string{resource.Create.OperationID, resource.Update.OperationID} {
		if id != "" {
			out[id] = true
		}
	}
	return out
}

// requestComponents returns the components that the request body of an operation in ops reaches,
// or of any operation when ops is nil. Another resource's operation can send a component that
// this resource only reads.
func requestComponents(doc *v3.Document, ops map[string]bool) map[string]bool {
	out := map[string]bool{}
	if doc.Paths == nil || doc.Paths.PathItems == nil {
		return out
	}
	walk := componentWalker(out)
	for _, item := range doc.Paths.PathItems.FromOldest() {
		for _, op := range item.GetOperations().FromOldest() {
			if op.RequestBody == nil || op.RequestBody.Content == nil || ops != nil && !ops[op.OperationId] {
				continue
			}
			for _, media := range op.RequestBody.Content.FromOldest() {
				walk(media.Schema)
			}
		}
	}
	return out
}

// responseComponents returns the resource component and every component that it reaches. The
// Terraform schema is built from them only, so a field line on any other component changes nothing.
func responseComponents(doc *v3.Document, component string) map[string]bool {
	out := map[string]bool{component: true}
	if doc.Components != nil && doc.Components.Schemas != nil {
		componentWalker(out)(doc.Components.Schemas.GetOrZero(component))
	}
	return out
}

// componentWalker returns a function that adds to out every component that a schema reaches.
func componentWalker(out map[string]bool) func(*base.SchemaProxy) {
	var walk func(proxy *base.SchemaProxy)
	walk = func(proxy *base.SchemaProxy) {
		if proxy == nil {
			return
		}
		if proxy.IsReference() {
			name := strings.TrimPrefix(proxy.GetReference(), "#/components/schemas/")
			if out[name] {
				return
			}
			out[name] = true
		}
		schema, err := proxy.BuildSchema()
		if err != nil || schema == nil {
			return
		}
		if schema.Properties != nil {
			for _, child := range schema.Properties.FromOldest() {
				walk(child)
			}
		}
		if schema.Items != nil && schema.Items.IsA() {
			walk(schema.Items.A)
		}
		if schema.AdditionalProperties != nil && schema.AdditionalProperties.IsA() {
			walk(schema.AdditionalProperties.A)
		}
		for _, list := range [][]*base.SchemaProxy{schema.AllOf, schema.OneOf, schema.AnyOf} {
			for _, child := range list {
				walk(child)
			}
		}
	}
	return walk
}

// readOnlyStaleKeys returns the keys of the line that the contract already states, because it marks
// the field read-only: readOnly, and serverOwned, since the manifest shows a skipped read-only field
// as computed by itself.
func readOnlyStaleKeys(schema *base.Schema, line overrides.Line) []string {
	if !iacoverrides.ContractReadOnly(schema, line.Field) {
		return nil
	}
	var stale []string
	if line.ReadOnly {
		stale = append(stale, "readOnly")
	}
	if slices.Contains(line.Keys, "serverOwned") {
		stale = append(stale, "serverOwned")
	}
	return stale
}

// fieldLineProblem checks a field line. The field must exist. A readOnly or required key is
// stale when the contract states the same fact.
// group lists the fields of the group that holds the field, or is nil (see siblingFields).
// shared is true for a nested component, which the requests and the response usually share, so
// its required list binds the requests too. responseOnly is true for a nested component that no
// request reaches: its required list binds no request, so a required or optional line is not stale.
func fieldLineProblem(schema *base.Schema, line overrides.Line, group []string, shared, responseOnly bool, createOptional map[string]bool) *lineIssue {
	if schema.Properties == nil || schema.Properties.GetOrZero(line.Field) == nil {
		return wholeLine(fmt.Errorf("component %q has no field %q", line.Component, line.Field))
	}
	if problem := equalityProblem(schema, line); problem != nil {
		return problem
	}
	stale := readOnlyStaleKeys(schema, line)
	if line.Deprecation == overrides.DeprecationText {
		// The generator writes this text for a deprecated field by itself.
		stale = append(stale, "deprecation")
	}
	requiredByContract := slices.Contains(schema.Required, line.Field)
	if createOptional[line.Field] {
		// The Create body has its own field, optional and without a default: the required list of
		// the response, which no request reaches, does not state that Terraform requires it.
		requiredByContract = false
	}
	// An inline line with required: true is checked against every schema that it inlines (reshape.go).
	if line.Required && !line.Inline && !responseOnly && requiredByContract && !(shared && requiredLineStatesPresence(schema, line.Field)) {
		stale = append(stale, "required")
	}
	if line.Optional && shared && !responseOnly && !slices.Contains(schema.Required, line.Field) {
		// The resource component has request components of its own: the contract check reports
		// an optional line that relaxes none of them.
		stale = append(stale, "optional")
	}
	if line.Collection != "" {
		if problem := collectionProblem(schema, line); problem != nil {
			return problem
		}
	}
	if line.Optional {
		if problem := optionalProblem(schema, line); problem != nil {
			return problem
		}
	}
	if line.Name != "" {
		if problem := nameProblem(schema, line, group); problem != nil {
			return problem
		}
	}
	if len(line.RequestValueBy) != 0 {
		if problem := requestValueByProblem(schema, line); problem != nil {
			return problem
		}
	}
	if line.KeyedBy != nil {
		if problem := keyedByProblem(schema, line); problem != nil {
			return problem
		}
	}
	if len(stale) == 0 {
		return nil
	}
	return &lineIssue{
		message: fmt.Sprintf("the contract already states that %q is %s", line.Field, strings.Join(stale, " and ")),
		stale:   stale,
	}
}

// equalityProblem checks the equality key of a field line. The key compares a string that the
// user writes as a YAML or JSON document. On another kind of field, or on a field that only the
// server sets, the generated plan modifier and flatten would have nothing to compare.
func equalityProblem(schema *base.Schema, line overrides.Line) *lineIssue {
	if line.Equality == "" {
		return nil
	}
	built, err := schema.Properties.GetOrZero(line.Field).BuildSchema()
	if err != nil {
		return wholeLine(fmt.Errorf("field %q: %w", line.Field, err))
	}
	if line.Equality == overrides.EqualityCaseInsensitive {
		return caseInsensitiveElementsProblem(built, line)
	}
	if !slices.Equal(built.Type, []string{"string"}) || len(built.Enum) != 0 || built.Format != "" {
		return &lineIssue{
			code:    "OVERRIDE_EQUALITY_NOT_STRING",
			message: fmt.Sprintf("equality: %s compares a string document, but %q is not a plain string (type %v, format %q, %d enum values)", line.Equality, line.Field, built.Type, built.Format, len(built.Enum)),
			fix:     "Delete the equality key, or set it on a string field that holds a YAML or JSON document.",
		}
	}
	if line.ReadOnly || built.ReadOnly != nil && *built.ReadOnly {
		return &lineIssue{
			code:    "OVERRIDE_EQUALITY_COMPUTED",
			message: fmt.Sprintf("equality: %s keeps the text that the user writes, but only the server sets %q", line.Equality, line.Field),
			fix:     "Delete the equality key: Terraform never compares a configured value of a computed-only field.",
		}
	}
	return nil
}

// caseInsensitiveElementsProblem checks equality: caseInsensitive. The key keeps the spelling of
// the prior element of a list or set of plain strings, or of a plain string field whose value the
// API echoes in another case.
func caseInsensitiveElementsProblem(built *base.Schema, line overrides.Line) *lineIssue {
	plain := func(s *base.Schema) bool {
		return s != nil && slices.Equal(s.Type, []string{"string"}) && len(s.Enum) == 0 && s.Format == ""
	}
	if plain(built) {
		if line.ReadOnly {
			return &lineIssue{
				code:    "OVERRIDE_EQUALITY_COMPUTED",
				message: fmt.Sprintf("equality: caseInsensitive keeps the text that the user writes, but only the server sets %q", line.Field),
				fix:     "Delete the equality key: Terraform never compares a configured value of a computed-only field.",
			}
		}
		return nil
	}
	var items *base.Schema
	if slices.Equal(built.Type, []string{"array"}) && built.Items != nil && built.Items.IsA() {
		items, _ = built.Items.A.BuildSchema()
	}
	if !plain(items) {
		return &lineIssue{
			code:    "OVERRIDE_EQUALITY_NOT_STRING",
			message: fmt.Sprintf("equality: caseInsensitive keeps the spelling of a string or of the elements of a list or set of plain strings, but %q is not one", line.Field),
			fix:     "Delete the equality key, or set it on a string or a list of strings.",
		}
	}
	if line.ReadOnly || built.ReadOnly != nil && *built.ReadOnly {
		return &lineIssue{
			code:    "OVERRIDE_EQUALITY_COMPUTED",
			message: fmt.Sprintf("equality: caseInsensitive keeps the text that the user writes, but only the server sets %q", line.Field),
			fix:     "Delete the equality key: Terraform never compares a configured value of a computed-only field.",
		}
	}
	return nil
}

// unwrapUsedByCopy reports whether a copy of the component at a place decided an unwrap: a place that
// skips a field has a copy of its own, and the original has no place left that holds it.
func unwrapUsedByCopy(r *model.Resource, file *overrides.File, name string) bool {
	for _, c := range file.PlaceClones {
		if c.Component == name && r.UnwrapUsed["unwrap."+c.Name] {
			return true
		}
	}
	return false
}

// unwrapUsageIssues reports each unwrap line that decided no place of the resource: a component of
// the list that no field holds, an unwrap: true line that the model rejected first, or an
// unwrap: false line on a field whose component the list does not name. It also reports a field
// line on the property of a wrapper that collapses in every place: Terraform has no attribute
// for that property, so the line would change nothing.
func unwrapUsageIssues(r *model.Resource, file *overrides.File) issue.Report {
	if file == nil {
		return nil
	}
	var report issue.Report
	for _, name := range file.Unwrap {
		if !r.UnwrapUsed["unwrap."+name] && !unwrapUsedByCopy(r, file, name) {
			report = append(report, issue.Issue{
				Code:        "OVERRIDE_UNUSED",
				Location:    overrides.FileName + ":unwrap." + name,
				Message:     fmt.Sprintf("No field of the resource holds %s in a place without an unwrap key.", name),
				Remediation: "Delete the entry from the unwrap list, or fix the component name.",
			})
		}
	}
	for _, line := range file.Lines() {
		if line.Kind != overrides.KindField {
			continue
		}
		if hidden := hiddenKeys(r, line); len(hidden) != 0 {
			report = append(report, issue.Issue{
				Code:        "OVERRIDE_UNUSED",
				Location:    overrides.FileName + ":" + line.String(),
				Message:     fmt.Sprintf("%s collapses in every place, so Terraform has no %s attribute, and %s change nothing.", line.Component, line.Field, strings.Join(hidden, ", ")),
				Remediation: "Move the keys to the field that holds the wrapper, or delete them.",
			})
		}
		if !slices.Contains(line.Keys, "unwrap") || r.UnwrapUsed[line.Component+"."+line.Field] {
			continue
		}
		message := fmt.Sprintf("unwrap: false keeps the object of %s.%s, but the unwrap list does not name its component.", line.Component, line.Field)
		if *file.Types[line.Component].Fields[line.Field].Unwrap {
			message = fmt.Sprintf("unwrap: true names %s.%s, but the resource does not manage that field.", line.Component, line.Field)
		}
		report = append(report, issue.Issue{
			Code:        "OVERRIDE_UNUSED",
			Location:    overrides.FileName + ":" + line.String() + ".unwrap",
			Message:     message,
			Remediation: "Delete the unwrap key.",
		})
	}
	return report.Normalize()
}

// hiddenKeys returns the keys of a field line on the property of a wrapper that collapses in
// every place. An unwrap key still decides the wrapper inside that property, and a collection
// key still decides whether the list inside it is a set: the value of the wrapper is that list.
func hiddenKeys(r *model.Resource, line overrides.Line) []string {
	if !r.HiddenWrappers[line.Component] {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(line.Keys), func(key string) bool { return key == "unwrap" || key == "collection" || key == "join" })
}

// stringAcceptsEmpty reports whether a string schema accepts "": it has no format, no minimum
// length, and no pattern that refuses "".
func stringAcceptsEmpty(built *base.Schema) bool {
	if built.Format != "" || built.MinLength != nil && *built.MinLength >= 1 {
		return false
	}
	// A pattern that refuses "" makes the value non-empty, so the line states nothing.
	if built.Pattern != "" {
		re, err := regexp.Compile(built.Pattern)
		return err == nil && re.MatchString("")
	}
	return true
}

// requiredLineStatesPresence reports whether a required key on a field that the contract already
// requires is what states its presence: a bool or number whose zero value is valid and that has
// no presence marker and no server default. Terraform requires the attribute and sends it every
// time, so omission never happens, but the contract cannot say so without a presence-tracking
// scalar. A plain string that accepts "" is the same: the contract cannot say that a required
// value may be empty, and the line says that the released attribute sends what the user writes,
// "" too.
func requiredLineStatesPresence(schema *base.Schema, field string) bool {
	built, err := schema.Properties.GetOrZero(field).BuildSchema()
	if err != nil || len(built.Type) != 1 || len(built.Enum) != 0 || built.Default != nil {
		return false
	}
	if built.Type[0] == "string" {
		return stringAcceptsEmpty(built)
	}
	if presence := built.Extensions.GetOrZero("x-coralogix-presence"); presence != nil && presence.Value == "true" {
		return false
	}
	switch built.Type[0] {
	case "boolean":
		return true
	case "integer", "number":
		return (built.Minimum == nil || *built.Minimum <= 0) && (built.Maximum == nil || *built.Maximum >= 0)
	}
	return false
}

func hasNoRequiredList(schema *base.Schema) bool {
	return schema.GoLow() == nil || schema.GoLow().Required.IsEmpty()
}

// throughAllOf returns the schema that a schema with no type of its own and one allOf entry
// stands for, as the OpenAPI generator writes an enum or an object that has a description.
func throughAllOf(s *base.Schema) (*base.Schema, error) {
	for len(s.Type) == 0 && len(s.Enum) == 0 && len(s.AllOf) == 1 {
		inner, err := s.AllOf[0].BuildSchema()
		if err != nil {
			return nil, err
		}
		s = inner
	}
	return s, nil
}

// requestValueByProblem checks a requestValueBy line. The field is a string, each key is an
// object field of the component, and each value is a value of the enum of the field when the
// field is an enum.
func requestValueByProblem(schema *base.Schema, line overrides.Line) *lineIssue {
	built, err := schema.Properties.GetOrZero(line.Field).BuildSchema()
	if err == nil {
		// The OpenAPI generator writes an enum with a description as allOf of one $ref.
		built, err = throughAllOf(built)
	}
	if err != nil {
		return wholeLine(fmt.Errorf("field %q: %w", line.Field, err))
	}
	// The renderer sends each value as a string.
	if !slices.Equal(built.Type, []string{"string"}) {
		return wholeLine(fmt.Errorf("requestValueBy needs a string or a string enum, but %q is %v", line.Field, built.Type))
	}
	for _, field := range slices.Sorted(maps.Keys(line.RequestValueBy)) {
		proxy := schema.Properties.GetOrZero(field)
		if proxy == nil {
			return wholeLine(fmt.Errorf("requestValueBy names %q, which component %q does not have", field, line.Component))
		}
		s, err := proxy.BuildSchema()
		if err == nil {
			s, err = throughAllOf(s)
		}
		if err != nil {
			return wholeLine(fmt.Errorf("field %q: %w", field, err))
		}
		// The renderer tests the field for nil, so it must be an object, also behind a $ref.
		if !slices.Equal(s.Type, []string{"object"}) && len(s.AllOf) == 0 && (len(s.Type) != 0 || s.Properties == nil) {
			return wholeLine(fmt.Errorf("requestValueBy names %q, which is not an object", field))
		}
		value := line.RequestValueBy[field]
		if len(built.Enum) != 0 && !slices.ContainsFunc(built.Enum, func(n *yaml.Node) bool { return n.Value == value }) {
			return wholeLine(fmt.Errorf("requestValueBy sends %q, which the enum of %q does not have", value, line.Field))
		}
	}
	return nil
}

// keyedByProblem checks a keyedBy line. The field is a list of objects. The key is a required
// string property of the object. The value, when the line names one, is a required string
// property, and the object has no other property.
func keyedByProblem(schema *base.Schema, line overrides.Line) *lineIssue {
	built, err := schema.Properties.GetOrZero(line.Field).BuildSchema()
	if err != nil {
		return wholeLine(fmt.Errorf("field %q: %w", line.Field, err))
	}
	if !slices.Equal(built.Type, []string{"array"}) || built.Items == nil || built.Items.A == nil {
		return wholeLine(fmt.Errorf("keyedBy needs a list of objects, but %q is %v", line.Field, built.Type))
	}
	item, err := built.Items.A.BuildSchema()
	if err != nil {
		return wholeLine(fmt.Errorf("field %q: %w", line.Field, err))
	}
	if item.Properties == nil {
		return wholeLine(fmt.Errorf("keyedBy needs a list of objects, but the items of %q have no properties", line.Field))
	}
	isString := func(name string) bool {
		proxy := item.Properties.GetOrZero(name)
		if proxy == nil {
			return false
		}
		s, err := proxy.BuildSchema()
		return err == nil && slices.Equal(s.Type, []string{"string"}) && len(s.Enum) == 0
	}
	key, value := line.KeyedBy.Key, line.KeyedBy.Value
	if line.KeyedBy.Object {
		return keyedObjectProblem(item, line, isString)
	}
	if !isString(key) || !slices.Contains(item.Required, key) {
		return wholeLine(fmt.Errorf("keyedBy: the key %q is not a required string property of the items of %q", key, line.Field))
	}
	if value != "" && (!isString(value) || item.Properties.Len() != 2) {
		return wholeLine(fmt.Errorf("keyedBy: the value %q must be a string property, and the items of %q must have only the key and the value", value, line.Field))
	}
	if value != "" && !slices.Contains(item.Required, value) {
		// A map of strings has no place for an item without a value.
		return wholeLine(fmt.Errorf("keyedBy: the value %q is not a required property of the items of %q", value, line.Field))
	}
	return nil
}

// keyedObjectProblem checks a keyedBy object line. The key is a required enum property of the
// item. Each arm names an enum value and a property of the item. keyAs is a string property.
func keyedObjectProblem(item *base.Schema, line overrides.Line, isString func(string) bool) *lineIssue {
	k := line.KeyedBy
	proxy := item.Properties.GetOrZero(k.Key)
	var values []string
	enum := ""
	if proxy != nil {
		// The OpenAPI generator writes an enum with a description or an example as allOf of one
		// $ref, so the key's enum is the component of that $ref.
		ref := proxy
		if s, err := proxy.BuildSchema(); err == nil && !proxy.IsReference() && len(s.Type) == 0 && len(s.Enum) == 0 && len(s.AllOf) == 1 {
			ref = s.AllOf[0]
		}
		if ref.IsReference() {
			enum = strings.TrimPrefix(ref.GetReference(), "#/components/schemas/")
		}
		if s, err := proxy.BuildSchema(); err == nil {
			if s, err = throughAllOf(s); err == nil {
				for _, n := range s.Enum {
					values = append(values, n.Value)
				}
			}
		}
	}
	if len(values) == 0 || !slices.Contains(item.Required, k.Key) {
		return wholeLine(fmt.Errorf("keyedBy: the key %q is not a required enum property of the items of %q", k.Key, line.Field))
	}
	// The object has an attribute per value that the enums line of the key accepts, so an arm of
	// another value, or a key without an enums line, would change nothing.
	accepted, ok := line.Accepted[enum]
	if !ok || len(accepted) == 0 {
		return wholeLine(fmt.Errorf("keyedBy: the key %q needs an enums line with values for its enum %q", k.Key, enum))
	}
	// Each value becomes an attribute and a Go field, so two values must not normalize to one name.
	tfNames, goNames := map[string]string{}, map[string]string{}
	for _, v := range slices.Sorted(maps.Keys(accepted)) {
		tf, gn := TerraformName(accepted[v]), model.GoName(accepted[v])
		if other, ok := tfNames[tf]; ok {
			return wholeLine(fmt.Errorf("keyedBy: values %q and %q both become the attribute %q", other, v, tf))
		}
		if other, ok := goNames[gn]; ok {
			return wholeLine(fmt.Errorf("keyedBy: values %q and %q both become the Go field %q", other, v, gn))
		}
		tfNames[tf], goNames[gn] = v, v
	}
	groups, err := oneOfArmGroups(item)
	if err != nil {
		return wholeLine(fmt.Errorf("field %q: %w", line.Field, err))
	}
	var groupArms []string
	for _, g := range groups {
		groupArms = append(groupArms, g.arms...)
	}
	// A value without an arm gets an attribute with no arm of the union, so a union that
	// requires an arm needs one for every value that the resource accepts.
	for _, g := range groups {
		if g.allowNone {
			continue
		}
		for _, v := range slices.Sorted(maps.Keys(accepted)) {
			if !slices.Contains(g.arms, k.Arms[v]) {
				return wholeLine(fmt.Errorf("keyedBy: %q has no arm in arms, but the items of %q require one of %v", v, line.Field, g.arms))
			}
		}
	}
	for _, v := range slices.Sorted(maps.Keys(k.Arms)) {
		if _, ok := accepted[v]; !ok {
			return wholeLine(fmt.Errorf("keyedBy: arms names %q, which the enums line of %q does not accept", v, k.Key))
		}
		if item.Properties.GetOrZero(k.Arms[v]) == nil {
			return wholeLine(fmt.Errorf("keyedBy: arms names %q, which the items of %q do not have", k.Arms[v], line.Field))
		}
		// The keyed object drops every oneOf arm but the one of its value, so an arm must be one.
		if !slices.Contains(groupArms, k.Arms[v]) {
			return wholeLine(fmt.Errorf("keyedBy: arms names %q, which is not a oneOf arm of the items of %q", k.Arms[v], line.Field))
		}
	}
	if k.KeyAs != "" && !isString(k.KeyAs) {
		return wholeLine(fmt.Errorf("keyedBy: keyAs %q is not a string property of the items of %q", k.KeyAs, line.Field))
	}
	return nil
}

// oneOfArmGroup is a oneOf group of a contract schema: its arms, and whether it allows no arm.
type oneOfArmGroup struct {
	arms      []string
	allowNone bool
}

// oneOfArmGroups returns the oneOf groups of s: its own oneOf, and the oneOf of each allOf
// entry. An arm is the one required property of a oneOf entry; the "no arm" entry has none, and
// its presence lets the group have no arm.
func oneOfArmGroups(s *base.Schema) ([]oneOfArmGroup, error) {
	schemas := []*base.Schema{s}
	for _, proxy := range s.AllOf {
		e, err := proxy.BuildSchema()
		if err != nil {
			return nil, err
		}
		schemas = append(schemas, e)
	}
	var groups []oneOfArmGroup
	for _, e := range schemas {
		if len(e.OneOf) == 0 {
			continue
		}
		var g oneOfArmGroup
		for _, proxy := range e.OneOf {
			entry, err := proxy.BuildSchema()
			if err != nil {
				return nil, err
			}
			switch {
			case entry.Not != nil:
				g.allowNone = true
			case len(entry.Required) == 1:
				g.arms = append(g.arms, entry.Required[0])
			}
		}
		groups = append(groups, g)
	}
	return groups, nil
}

// optionalProblem checks an optional line. The SDK holds a field that the contract requires as a
// value, which Create would send as its zero value when Terraform leaves the field out. Only a
// list or a map is nil when it is left out, so only they can be optional, or a field whose line
// also has a static default: Terraform then always has the value to send.
func optionalProblem(schema *base.Schema, line overrides.Line) *lineIssue {
	built, err := schema.Properties.GetOrZero(line.Field).BuildSchema()
	if err != nil {
		return wholeLine(fmt.Errorf("field %q: %w", line.Field, err))
	}
	isMap := slices.Equal(built.Type, []string{"object"}) && built.AdditionalProperties != nil && built.AdditionalProperties.A != nil
	if !slices.Equal(built.Type, []string{"array"}) && !isMap && !slices.Contains(line.Keys, "default") {
		return wholeLine(fmt.Errorf("optional needs a list or a map, or a default on the line, but %q is %v: the SDK holds a required value, which Create sends as its zero value", line.Field, built.Type))
	}
	return nil
}

// siblingFields returns the fields that share an object with the field of a field line, when
// the resource component puts the field in a group: the group is an object, so the field is an
// attribute of it, next to the other fields of the group. It returns nil for any other field,
// which is an attribute of its component.
func siblingFields(file *overrides.File, resource string, line overrides.Line) []string {
	if line.Component != resource {
		return nil
	}
	path := file.GroupPath(line.Field)
	if len(path) == 0 {
		return nil
	}
	g := file.Groups[path[0]]
	if len(path) == 2 {
		g = g.Groups[path[1]]
	}
	return g.Fields
}

// nameProblem checks a name line. The name must differ from the name that the JSON name
// gives, and from the name of every other field of the object that holds the attribute that has an
// attribute. That object is the component, or the group when the field is in one: a group is an
// attribute of the component, so its fields can use the name of a field of the component. group
// lists the fields of the group, or is nil. The Terraform names come from TerraformName, as the
// attributes of the resource do.
func nameProblem(schema *base.Schema, line overrides.Line, group []string) *lineIssue {
	if line.Name == TerraformName(line.Field) {
		return &lineIssue{message: fmt.Sprintf("%q is already the Terraform name of %q", line.Name, line.Field), stale: []string{"name"}}
	}
	for field := range schema.Properties.KeysFromOldest() {
		if group != nil && !slices.Contains(group, field) {
			continue
		}
		if field != line.Field && TerraformName(field) == line.Name && !slices.Contains(line.NoAttribute, field) {
			return wholeLine(fmt.Errorf("name %q is the Terraform name of field %q", line.Name, field))
		}
	}
	return nil
}

// collectionProblem checks a collection: set line. It accepts a list or an
// object map of objects; the shared model validates the lifecycle's wire-shape
// pairing and matching element types.
func collectionProblem(schema *base.Schema, line overrides.Line) *lineIssue {
	built, err := schema.Properties.GetOrZero(line.Field).BuildSchema()
	if err != nil {
		return wholeLine(fmt.Errorf("field %q: %w", line.Field, err))
	}
	list := slices.Equal(built.Type, []string{"array"})
	objectMap := slices.Equal(built.Type, []string{"object"}) && built.AdditionalProperties != nil && built.AdditionalProperties.A != nil
	if !list && !objectMap {
		return wholeLine(fmt.Errorf("collection: set needs a list or an object map, but %q is %v", line.Field, built.Type))
	}
	if n := built.Extensions.GetOrZero("x-coralogix-collection"); n != nil && n.Value == "set" {
		return &lineIssue{message: fmt.Sprintf("the contract already states that %q is a set", line.Field), stale: []string{"collection"}}
	}
	return nil
}
