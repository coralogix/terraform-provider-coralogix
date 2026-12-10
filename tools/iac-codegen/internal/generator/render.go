package generator

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"strconv"
	"text/template"

	"golang.org/x/tools/go/ast/astutil"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

var templates = template.Must(template.ParseFS(templateFS, "templates/*.tmpl"))

// generatedFiles maps each output file to its template.
var generatedFiles = map[string]string{
	"schema.go":   "schema.go.tmpl",
	"model.go":    "model.go.tmpl",
	"convert.go":  "convert.go.tmpl",
	"mask.go":     "mask.go.tmpl",
	"resource.go": "resource.go.tmpl",
}

var formatGenerated = formatSource

// render returns the generated files of the resource, by file name.
// renderWith is render for a resource with a behavior-overrides file (nil for a new resource).
func renderWith(r *model.Resource, refs []sdkcheck.Ref, pkg string, file *overrides.File) (map[string][]byte, error) {
	return renderAll(r, refs, pkg, file, nil, nil, "", nil, nil, nil)
}

// renderAll is renderWith that also writes the acceptance test, when acc is not nil, and the upgrade
// attributes file of its upgrade test. prior is that file of the last run, or nil. providerModule
// is the module path of the provider; the test imports its provider package. deprecated are the API
// fields that the contract marks deprecated (contractDeprecations): the schema warns about each. examples are
// the examples of the contract (readExamples) that the acceptance test of a new resource uses. For a new resource,
// it also writes the docs example and import command under exampleKey and importKey. patterns are the
// patterns of the contract (readPatterns), which a released resource validates on its new attributes.
func renderAll(r *model.Resource, refs []sdkcheck.Ref, pkg string, file *overrides.File, acc *acceptance.File, prior *acceptance.UpgradeAttributes, providerModule string, deprecated map[string]bool, examples map[string]*contractExample, patterns map[string]string) (map[string][]byte, error) {
	data, err := buildTFResourceWith(r, pkg, file)
	if err != nil {
		return nil, err
	}
	markDeprecations(data.Attributes, deprecated, file)
	if file == nil {
		markExamples(data.Attributes, examples)
	} else if prior != nil && acc != nil && prior.From == acc.UpgradeFrom {
		// A released resource keeps its tests. Only an attribute that the release lacks takes its example.
		markNewExamples(data.Attributes, examples, prior, file)
	}
	if file != nil {
		upgrade := prior
		if prior == nil || acc == nil || prior.From != acc.UpgradeFrom {
			upgrade = nil
		}
		if err := markNewPatterns(data.Attributes, patterns, upgrade, file); err != nil {
			return nil, err
		}
	}
	markIaC(data.Attributes, findIaCHints(r), file)
	if data.Conv, err = buildConvWith(r, refs, file); err != nil {
		return nil, err
	}
	if data.CRUD, err = buildCRUDWith(r, refs, file); err != nil {
		return nil, err
	}
	if err := attachExtraAttributes(data, file); err != nil {
		return nil, err
	}
	if err := attachWriteOnlyInto(data, file); err != nil {
		return nil, err
	}
	files := maps.Clone(generatedFiles)
	if len(data.WriteOnlyInto) != 0 {
		files["writeonly.go"] = "writeonly.go.tmpl"
	}
	if err := planEquality(data, files); err != nil {
		return nil, err
	}
	addValidatePlan(data, files)
	if data.Conv.Replace {
		// A full replace has no update mask (E11).
		delete(files, "mask.go")
		files["replace.go"] = "replace.go.tmpl"
	}
	if file.HasDataSource() {
		if data.DataSource, err = buildDataSource(r, refs, data.Conv, data.CRUD, file); err != nil {
			return nil, err
		}
		data.DataSource.Descriptions = append(data.DataSource.Descriptions, writeOnlyDescriptions(data.WriteOnlyInto)...)
		files[dataSourceFile] = "data_source.go.tmpl"
	}
	out, err := executeTemplates(files, data)
	if err != nil {
		return nil, err
	}
	if acc != nil {
		if err := renderTestFiles(out, data, providerModule, acc, prior, file == nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// planEquality decides whether the package has equality.go, and whether its ModifyPlan applies.
func planEquality(data *tfResource, files map[string]string) error {
	data.EqualityFile = data.Conv.UsesEquality() || len(data.EnumAliases) != 0 || data.PlanKeepsState || len(data.FilledPaths) != 0
	// A server-filled attribute that the configuration leaves out is proposed as null when its object
	// has attributes of its own that the config can set, so the framework plans every computed value
	// unknown, also the ones of an update that changes nothing. The step keeps the state for them.
	data.EqualityPlan = data.Conv.UsesFieldEquality() || len(data.EnumAliases) != 0 || data.PlanKeepsState || len(data.FilledPaths) != 0
	if !data.EqualityFile {
		return nil
	}
	// An implicit zero default of a set item is read back as the zero value, so the step keeps the state
	// for it as for any computed value. A declared default is refused: see the test of this refusal.
	if data.PlanKeepsState && data.SetServerDefaults && data.DeclaredSetDefault() {
		return fmt.Errorf("keepUnsetComputedState and the server default of an attribute inside a set of objects in one resource are not supported")
	}
	// ModifyPlan keeps the state in place of every unknown that the configuration does not set. A
	// server default plans unknown on purpose, so onlyUnsetUnknowns skips the attributes with a
	// server default (resetsToDefault) and the change that resets them stays.
	files["equality.go"] = "equality.go.tmpl"
	return nil
}

// executeTemplates renders each file of files, a map from file name to template name, in a fixed
// order, and formats it.
func executeTemplates(files map[string]string, data *tfResource) (map[string][]byte, error) {
	out := map[string][]byte{}
	order := []string{"schema.go", "model.go", "convert.go", "equality.go", "mask.go", "resource.go", "replace.go", "validate.go", "writeonly.go", dataSourceFile}
	for _, file := range order {
		tmpl, ok := files[file]
		if !ok {
			continue
		}
		var buf bytes.Buffer
		if err := templates.ExecuteTemplate(&buf, tmpl, data); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		src, err := formatGenerated(file, buf.Bytes())
		if err != nil {
			return nil, err
		}
		out[file] = src
	}
	return out, nil
}

// renderTestFiles adds the acceptance test and the upgrade attributes file of its upgrade test to
// out. A new resource has no handwritten docs, so it also adds the docs example, which is the full
// config of the test, the import command, and the docs example of the data source.
func renderTestFiles(out map[string][]byte, data *tfResource, providerModule string, acc *acceptance.File, prior *acceptance.UpgradeAttributes, newResource bool) error {
	accData, err := buildAcceptance(data, providerModule, acc, prior)
	if err != nil {
		return err
	}
	if out["acceptance_test.go"], err = renderAcceptance(accData); err != nil {
		return err
	}
	if accData.UpgradeAttributes != nil {
		if out[acceptance.UpgradeFileName], err = accData.UpgradeAttributes.Marshal(); err != nil {
			return err
		}
	}
	if newResource {
		if out[exampleKey], err = renderExample(accData, data.CRUD.TypeName); err != nil {
			return err
		}
		out[importKey] = renderImport(data.CRUD)
		out[dataSourceExampleKey] = renderDataSourceExample(data.CRUD)
	}
	return nil
}

// formatSource removes the unused imports and formats the file. A template
// lists every import that the file can use.
func formatSource(file string, src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse generated %s: %w\n%s", file, err, src)
	}
	var unused []string
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return nil, err
		}
		if !astutil.UsesImport(f, p) {
			unused = append(unused, p)
		}
	}
	for _, p := range unused {
		astutil.DeleteImport(fset, f, p)
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return nil, fmt.Errorf("format generated %s: %w", file, err)
	}
	return buf.Bytes(), nil
}
