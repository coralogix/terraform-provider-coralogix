// Package generator validates and generates complete Terraform resources.
package generator

import (
	"errors"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/version"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"
)

// Options are the explicit resource generation choices.
type Options struct {
	Resource  string
	OutputDir string
	// SDKDir selects a local SDK module and its OpenAPI. Empty keeps pinned SDK generation.
	SDKDir       string
	OperationIDs model.OperationIDs
	// OverridesPath is the behavior-overrides file of a resource that users
	// already have. "" uses the file in OutputDir, when it exists.
	OverridesPath string
	// AcceptancePath is the acceptance file. "" uses the file in OutputDir, when it exists. With a
	// file, the generator also writes acceptance_test.go.
	AcceptancePath string
}

// CheckOptions selects one resource in a local candidate OpenAPI document.
type CheckOptions struct {
	Resource     string
	OpenAPIPath  string
	OperationIDs model.OperationIDs
	// OverridesPath is the behavior-overrides file of a resource that users already have.
	OverridesPath string
	// AcceptancePath is the acceptance file. With it, Check also builds and renders the
	// acceptance test, as Generate does.
	AcceptancePath string
	// OnUntested, when it is set, takes the attributes of a released resource that no config of
	// its acceptance test sets, in place of the warning on standard error.
	OnUntested func(paths []string)
}

type validatedResource struct {
	resource  *model.Resource
	refs      []sdkcheck.Ref
	overrides *overrides.File // nil for a new resource
	// deprecated are the API fields that the contract marks deprecated (contractDeprecations).
	deprecated map[string]bool
	// examples are the examples that the contract states for the fields of the resource, keyed by
	// the field of the resource response (readExamples). A released resource keeps only the valid ones.
	examples map[string]*contractExample
	// patterns are the patterns of the string fields of the contract (readPatterns). A released
	// resource validates them only on its new attributes (markNewPatterns).
	patterns map[string]string
	// withoutDelete is the resource validated without the Delete override of the overrides, when
	// that also passes every OpenAPI and renderer check. The override is then stale unless the SDK
	// symbol checks of generate reject it. It is nil otherwise.
	withoutDelete *validatedResource
	// plain is the contract as a renderer reads it, before an inline or upsert line reshapes it.
	plain *plainContract
}

// plainContract is the contract of a resource that a renderer builds its model from: the document
// with no inline or upsert reshaping, the component, and the operation ids of the caller.
type plainContract struct {
	doc       *v3.Document
	component string
	ids       model.OperationIDs
}

// EligibilityError reports all reasons that a resource is not eligible.
type EligibilityError struct {
	Report issue.Report
}

func (e *EligibilityError) Error() string {
	return e.Report.Text("Resource is not eligible for Terraform generation")
}

// Generate resolves the provider's pinned SDK and publishes one resource.
func Generate(start string, options Options) error {
	if _, err := validateOptions(options); err != nil {
		return err
	}
	var input source.Input
	var err error
	if options.SDKDir == "" {
		input, err = source.Resolve(start)
	} else {
		input, err = resolveLocalSDK(start, options.SDKDir)
	}
	if err != nil {
		return err
	}
	if err := checkOutputLocation(input.ModuleRoot, options.OutputDir); err != nil {
		return err
	}
	return generateFromInput(options, input, input.ModuleRoot)
}

// resolveLocalSDK reads the preview contract and SDK from the same module tree.
// It does not change the provider's pinned SDK requirement.
func resolveLocalSDK(start, sdkDir string) (source.Input, error) {
	root, err := filepath.Abs(start)
	if err != nil {
		return source.Input{}, fmt.Errorf("resolve provider directory: %w", err)
	}
	for {
		data, readErr := os.ReadFile(filepath.Join(root, "go.mod"))
		if readErr == nil {
			mod, parseErr := modfile.Parse("go.mod", data, nil)
			if parseErr != nil {
				return source.Input{}, fmt.Errorf("parse %s/go.mod: %w", root, parseErr)
			}
			if mod.Module != nil && mod.Module.Mod.Path == providerModulePath {
				break
			}
		} else if !errors.Is(readErr, os.ErrNotExist) {
			return source.Input{}, fmt.Errorf("read %s/go.mod: %w", root, readErr)
		}
		parent := filepath.Dir(root)
		if parent == root {
			return source.Input{}, fmt.Errorf("find provider module from %s", start)
		}
		root = parent
	}
	sdkDir, err = filepath.Abs(sdkDir)
	if err != nil {
		return source.Input{}, fmt.Errorf("resolve SDK directory: %w", err)
	}
	modPath := filepath.Join(sdkDir, "go.mod")
	data, err := os.ReadFile(modPath)
	if err != nil {
		return source.Input{}, fmt.Errorf("read local SDK module %s: %w", modPath, err)
	}
	mod, err := modfile.Parse(modPath, data, nil)
	if err != nil {
		return source.Input{}, fmt.Errorf("parse local SDK module %s: %w", modPath, err)
	}
	if mod.Module == nil || mod.Module.Mod.Path != source.SDKModule {
		return source.Input{}, fmt.Errorf("local SDK %s must declare module %s", modPath, source.SDKModule)
	}
	openAPI, err := os.ReadFile(filepath.Join(sdkDir, "openapi.yaml"))
	if err != nil {
		return source.Input{}, fmt.Errorf("read local SDK OpenAPI: %w", err)
	}
	return source.Input{ModuleRoot: root, Module: providerModulePath, SDKDir: sdkDir, SDKModule: source.SDKModule, OpenAPI: openAPI}, nil
}

// Check validates a local candidate OpenAPI document without rendering files.
func Check(options CheckOptions) error {
	if options.Resource == "" {
		return errors.New("resource name is required")
	}
	if options.OpenAPIPath == "" {
		return errors.New("candidate OpenAPI path is required")
	}
	data, err := os.ReadFile(options.OpenAPIPath)
	if err != nil {
		return fmt.Errorf("read candidate OpenAPI %s: %w", options.OpenAPIPath, err)
	}
	c, err := loadContract(data)
	if err != nil {
		return err
	}
	return checkContract(c, options)
}

// CheckEach runs Check for every component of the document and passes each result to report, in
// the order of the document. It reads the document once. options.Resource must be empty.
func CheckEach(options CheckOptions, report func(component string, err error)) error {
	if options.Resource != "" {
		return errors.New("checking every component takes no resource name")
	}
	if options.OpenAPIPath == "" {
		return errors.New("candidate OpenAPI path is required")
	}
	data, err := os.ReadFile(options.OpenAPIPath)
	if err != nil {
		return fmt.Errorf("read candidate OpenAPI %s: %w", options.OpenAPIPath, err)
	}
	c, err := loadContract(data)
	if err != nil {
		return err
	}
	if c.doc.Components == nil || c.doc.Components.Schemas == nil {
		return nil
	}
	for name := range c.doc.Components.Schemas.FromOldest() {
		options.Resource = name
		report(name, checkContract(c, options))
	}
	return nil
}

func checkContract(c *contract, options CheckOptions) error {
	file, err := readOverrides(options.OverridesPath)
	if err != nil {
		return err
	}
	validated, err := validateContract(c, options.Resource, options.OperationIDs, "candidate.invalid/coralogix-management-sdk", providerModulePath, file)
	if err != nil {
		return err
	}
	if validated.withoutDelete != nil {
		// Check has no SDK. As for every SDK symbol, it assumes that the SDK matches the contract.
		return unneededDeleteOverrideError(validated)
	}
	// A resource that has a manifest must keep it valid when the contract changes. The check does
	// not scan the handwritten hooks: it only finds a manifest that the generator builds wrongly.
	if _, err := manifestForContract(validated.resource, validated.refs, validated.overrides, nil, validated.plain); err != nil {
		return eligibilityIssue("MANIFEST_INVALID", "manifest", err, "Fix the manifest builder: the manifest that it writes for this contract does not match the model.")
	}
	acc, err := readAcceptance(Options{Resource: options.Resource, AcceptancePath: options.AcceptancePath})
	if err != nil {
		return err
	}
	acc = defaultAcceptance(acc, validated, options.Resource)
	if acc == nil {
		return nil
	}
	acc.OnUntested = options.OnUntested
	var prior *acceptance.UpgradeAttributes
	if options.AcceptancePath != "" {
		// Without a file, the default has no upgrade test.
		if prior, err = readUpgrade(filepath.Dir(options.AcceptancePath)); err != nil {
			return err
		}
	}
	if _, err := renderAll(validated.resource, validated.refs, "generated", validated.overrides, acc, prior, providerModulePath, validated.deprecated, validated.examples, validated.patterns); err != nil {
		return eligibilityIssue("ACCEPTANCE_INVALID", "renderer.acceptance", err,
			"Fix the acceptance file, or set the value that the test cannot make up.")
	}
	return nil
}

// generateFromInput is the internal test seam for synthetic OpenAPI and a
// small handwritten SDK. It is not available through the CLI.
func generateFromInput(options Options, input source.Input, loadDir string) error {
	pkg, err := validateOptions(options)
	if err != nil {
		return err
	}
	file, err := readOverrides(overridesPath(options))
	if err != nil {
		return err
	}
	validated, err := validateOpenAPIWith(input.OpenAPI, options.Resource, options.OperationIDs, input.SDKModule, input.Module, file)
	if err != nil {
		return err
	}
	if err := checkSDK(validated, input, loadDir); err != nil {
		return err
	}
	accFile, err := readAcceptance(options)
	if err != nil {
		return err
	}
	accFile = defaultAcceptance(accFile, validated, options.Resource)
	if err := checkUpgradeLocation(options, accFile); err != nil {
		return err
	}
	prior, err := readUpgrade(options.OutputDir)
	if err != nil {
		return err
	}
	files, err := renderAll(validated.resource, validated.refs, pkg, validated.overrides, accFile, prior, input.Module, validated.deprecated, validated.examples, validated.patterns)
	if err != nil {
		return fmt.Errorf("render resource: %w", err)
	}
	if err := checkVersionHeaders(files); err != nil {
		return err
	}
	if err := keepOverrides(options, files); err != nil {
		return err
	}
	if err := keepAcceptance(options, files); err != nil {
		return err
	}
	var extras []providerFile
	output, err := filepath.Abs(options.OutputDir)
	if err != nil {
		return fmt.Errorf("resolve output directory: %w", err)
	}
	// The test seam can write a resource outside the provider. Generate cannot.
	if inGeneratedDir(input.ModuleRoot, output) {
		if extras, err = providerFiles(options, input.ModuleRoot, input.Module, validated.overrides == nil, tfName(validated.resource.Name), files); err != nil {
			return err
		}
		// The manifest goes before the registry, which stays last.
		manifestExtra, err := manifestProviderFile(input.ModuleRoot, filepath.Base(output), validated)
		if err != nil {
			return err
		}
		extras = slices.Insert(extras, len(extras)-1, manifestExtra)
	}
	delete(files, exampleKey)
	delete(files, importKey)
	delete(files, dataSourceExampleKey)
	return publishAll(options.OutputDir, files, extras)
}

// defaultAcceptance returns the acceptance file of a run. A new resource always gets an acceptance
// test and a docs example: without a file, the test makes up every value.
func defaultAcceptance(file *acceptance.File, validated *validatedResource, resource string) *acceptance.File {
	if file == nil && validated.overrides == nil {
		return &acceptance.File{Resource: resource}
	}
	return file
}

// checkSDK checks every SDK symbol that the generated code uses. A Delete override is stale when
// the resource without it also passes these checks.
func checkSDK(validated *validatedResource, input source.Input, loadDir string) error {
	refs := validated.refs
	if validated.withoutDelete != nil {
		refs = slices.Concat(refs, validated.withoutDelete.refs)
	}
	loaded, err := sdkcheck.Load(refs, loadDir)
	if err != nil {
		return err
	}
	if report := sdkIssues(validated.refs, loaded, input); len(report) != 0 {
		return &EligibilityError{Report: report.Normalize()}
	}
	if validated.withoutDelete != nil && len(sdkIssues(validated.withoutDelete.refs, loaded, input)) == 0 {
		// Without the override, the SDK also has every symbol: the DELETE can be the Delete.
		return unneededDeleteOverrideError(validated)
	}
	return nil
}

func validateOptions(options Options) (string, error) {
	if options.Resource == "" {
		return "", errors.New("resource name is required")
	}
	if options.OutputDir == "" {
		return "", errors.New("output directory is required")
	}
	pkg := filepath.Base(filepath.Clean(options.OutputDir))
	if !token.IsIdentifier(pkg) || token.Lookup(pkg).IsKeyword() {
		return "", fmt.Errorf("output directory base %q is not a valid Go package name", pkg)
	}
	return pkg, nil
}

// validateOpenAPI is the single OpenAPI eligibility path for Check and Generate.
// sdkModule only supplies deterministic expected SDK import names. This function
// does not load Go packages.
func validateOpenAPI(data []byte, resourceName string, operationIDs model.OperationIDs, sdkModule, providerModule string) (*validatedResource, error) {
	return validateOpenAPIWith(data, resourceName, operationIDs, sdkModule, providerModule, nil)
}

// filledPolicy fills the accepted values of each enum of the file from the contract, before
// anything reads them, and returns the policy of the file. A new resource has no file and no policy.
func filledPolicy(doc *v3.Document, file *overrides.File) (model.Policy, issue.Report) {
	if file == nil {
		return model.Policy{}, nil
	}
	if report := fillEnums(doc, file); len(report) != 0 {
		return model.Policy{}, report
	}
	return file.Policy(), nil
}

// validateOpenAPIWith is validateOpenAPI for a resource with a behavior-overrides
// file. file is nil for a new resource.
func validateOpenAPIWith(data []byte, resourceName string, operationIDs model.OperationIDs, sdkModule, providerModule string, file *overrides.File) (*validatedResource, error) {
	c, err := loadContract(data)
	if err != nil {
		return nil, err
	}
	return validateContract(c, resourceName, operationIDs, sdkModule, providerModule, file)
}

// contract is an OpenAPI document that is read once. Validation does not change it, so one
// contract serves the validation of every component (CheckEach).
type contract struct {
	data []byte // the document as the generator reads it
	doc  *v3.Document
}

// loadContract reads the OpenAPI document.
func loadContract(data []byte) (*contract, error) {
	// An exclusive numeric bound with an exact inclusive form is read as that form (bounds.go).
	data, err := exclusiveBoundsExact(data)
	if err != nil {
		return nil, eligibilityIssue("OPENAPI_INVALID", "openapi", err, "Correct the source OpenAPI document.")
	}
	doc, err := model.Load(data)
	if err != nil {
		code := "OPENAPI_INVALID"
		if strings.Contains(err.Error(), "$ref") || strings.Contains(err.Error(), "reference") {
			code = "REFERENCE_UNRESOLVED"
		}
		return nil, &EligibilityError{Report: issue.Report{{Code: code, Location: "openapi", Message: err.Error(), Remediation: "Correct the source OpenAPI document."}}}
	}
	return &contract{data: data, doc: doc}, nil
}

func validateContract(c *contract, resourceName string, operationIDs model.OperationIDs, sdkModule, providerModule string, file *overrides.File) (*validatedResource, error) {
	doc := c.doc
	spec := c.data // the contract that doc reads
	data := c.data
	skipListArmFields(doc, file)
	skipSplitItemGaps(doc, file)
	rewritten, err := dropStringArmExtras(doc, data, file)
	if err != nil {
		return nil, eligibilityIssue("OPENAPI_INVALID", "openapi", err, "Correct the source OpenAPI document.")
	}
	if rewritten != nil {
		// The message of an asString line stays a oneOf of the arms that the string shows.
		data, spec = rewritten, rewritten
		if doc, err = model.Load(rewritten); err != nil {
			return nil, fmt.Errorf("read the contract without the properties that a string cannot show: %w", err)
		}
	}
	policy, report := filledPolicy(doc, file)
	if len(report) != 0 {
		return nil, &EligibilityError{Report: report}
	}
	component, report := resolveResource(doc, resourceName)
	if len(report) != 0 {
		return nil, &EligibilityError{Report: report}
	}
	file, policy = withUpdateIDFromContract(doc, component, operationIDs, file, policy)
	// source is the file as written. file has a copy of a component for each place that inlines a field.
	source := file
	plain := &plainContract{doc: doc, component: component, ids: operationIDs}
	if file != nil {
		if report = overrideIssues(doc, component, file, operationIDs, policy); len(report) != 0 {
			return nil, &EligibilityError{Report: report}
		}
		if file, err = withPlaceClones(file); err != nil {
			return nil, eligibilityIssue("OVERRIDE_INVALID", overrides.FileName, err, "Fix the at line.")
		}
		policy = file.Policy()
		// The upsert and inline keys change the contract that the model reads (reshape.go).
		reshaped, ids, report := reshape(data, component, operationIDs, file, policy)
		if len(report) != 0 {
			return nil, &EligibilityError{Report: report}
		}
		if file.Inlined != nil {
			// A field that a nested inline line moved out of an object keeps the skip line of the
			// object's component, so the policy is built again.
			file.CarrySkips()
			policy = file.Policy()
			spec = reshaped
			if doc, err = model.Load(reshaped); err != nil {
				return nil, fmt.Errorf("read the reshaped contract: %w", err)
			}
			operationIDs = ids
		}
	}
	if report = terraformContractIssues(doc, component, operationIDs, policy, file); len(report) != 0 {
		return nil, &EligibilityError{Report: report}
	}
	resource, err := model.BuildWithPolicy(doc, component, operationIDs, policy)
	if err != nil {
		return nil, fmt.Errorf("build validated resource: %w", err)
	}
	readDigitStrings(resource, policy)
	filledReport := markServerFilled(resource, file)
	if report := append(append(filledReport, completeArms(resource, file)...), readBackIssues(resource, file)...); len(report) != 0 {
		return nil, &EligibilityError{Report: report}
	}
	hits := findExamples(resource, readExamples(spec))
	if file == nil {
		if report := exampleIssues(hits); len(report) != 0 {
			return nil, &EligibilityError{Report: report}
		}
	} else {
		// A released resource keeps its tests, and uses an example only for an attribute that the
		// release does not have (markNewExamples). An example that the schema rules out is left
		// out: the test makes up a value for the attribute, as it did before.
		hits = slices.DeleteFunc(hits, func(h exampleHit) bool { return exampleProblem(h.Type, h.Value) != "" })
	}
	examples := exampleMap(hits)
	dropUnusedList(resource, file)
	if report = unwrapUsageIssues(resource, file); len(report) != 0 {
		return nil, &EligibilityError{Report: report}
	}
	tag, err := sdkcheck.ResourceTag(doc, resource)
	if err != nil {
		return nil, eligibilityIssue("OPERATION_TAG_INCOMPATIBLE", "paths", err, "Give every lifecycle operation exactly one matching SDK package tag.")
	}
	refs, err := resolveSDKNames(resource, tag, sdkModule, providerModule)
	if err != nil {
		return nil, eligibilityIssue("SDK_SHAPE_UNSUPPORTED", "resource", err, "Use OpenAPI shapes that have deterministic generated Go SDK names and types.")
	}
	if file != nil {
		// The Terraform keys of a released resource change the built model. The SDK names of
		// the model before the change still hold the fields of the removed oneOf arms.
		armRefs, err := applyReleasedShape(resource, file, refs)
		if err != nil {
			return nil, eligibilityIssue("OVERRIDE_INVALID", overrides.FileName, err, "Fix the requiresReplace or unsupportedArms line.")
		}
		if refs, err = resolveSDKNames(resource, tag, sdkModule, providerModule); err != nil {
			return nil, eligibilityIssue("SDK_SHAPE_UNSUPPORTED", "resource", err, "Use OpenAPI shapes that have deterministic generated Go SDK names and types.")
		}
		refs = append(refs, armRefs...)
	}
	refs = placeSDKNames(inlineSDKNames(upsertSDKNames(refs, file), file), file)
	if file != nil {
		if refs, err = showSDKNames(doc, refs, file); err != nil {
			return nil, eligibilityIssue("OVERRIDE_INVALID", overrides.FileName, err, "Fix the show line of the dataSource section.")
		}
	}
	if file != nil {
		if refs, err = dropSDKNames(doc, refs, file); err != nil {
			return nil, eligibilityIssue("OVERRIDE_INVALID", overrides.FileName, err, "Fix the dropItemWhen line.")
		}
	}
	if err := switchIssue(doc, resource, file); err != nil {
		return nil, eligibilityIssue("OVERRIDE_INVALID", overrides.FileName+":api.switch", err,
			"Name a top-level bool field of a singleton that no write request holds, and two POST operations with no parameter and no body.")
	}
	if refs, err = switchSDKNames(refs, file); err != nil {
		return nil, eligibilityIssue("SDK_SHAPE_UNSUPPORTED", overrides.FileName+":api.switch", err, "Use an SDK that has the switch operations.")
	}
	if file != nil && file.DataSource != nil && file.DataSource.QueryID {
		if err := validateDataSourceQueryID(doc, resource); err != nil {
			return nil, eligibilityIssue("DATASOURCE_QUERY_ID_UNSUPPORTED", overrides.FileName+":dataSource.queryID", err,
				"Use queryID only for a singleton with a server-set string id and an optional string Get query parameter named id.")
		}
		ref, err := dataSourceQueryIDRef(refs)
		if err != nil {
			return nil, eligibilityIssue("SDK_SHAPE_UNSUPPORTED", overrides.FileName+":dataSource.queryID", err,
				"Use an SDK that exposes the optional id query setter on the Get request builder.")
		}
		refs = append(refs, ref)
	}
	if err := distributeFields(resource, file); err != nil {
		return nil, eligibilityIssue("OVERRIDE_INVALID", overrides.FileName, err, "Fix the distributeTo line.")
	}
	if err := distributeToArms(resource, file); err != nil {
		return nil, eligibilityIssue("OVERRIDE_INVALID", overrides.FileName, err, "Fix the distributeTo.arms line.")
	}
	if report = rendererIssues(resource, refs, file); len(report) != 0 {
		return nil, &EligibilityError{Report: report.Normalize()}
	}
	return &validatedResource{resource: resource, refs: refs, overrides: file, deprecated: contractDeprecations(spec), examples: examples, patterns: readPatterns(spec),
		plain:         plain,
		withoutDelete: validateWithoutDelete(data, resourceName, operationIDs, sdkModule, providerModule, source)}, nil
}

// readBackIssues reports a Create response that a singleton cannot read back from.
func readBackIssues(resource *model.Resource, file *overrides.File) issue.Report {
	switch {
	case resource.Singleton && resource.Create.Response.ID != "":
		// A singleton has no id to read it with after Create, and no id field to keep.
		return issue.Report{{Code: "READ_BACK_SINGLETON_UNSUPPORTED", Location: overrides.FileName + ":api.createResponseOnlyIDProperty",
			Message:     fmt.Sprintf("The resource %s is a singleton, so api.createResponseOnlyIDProperty has no id to read it back with.", resource.Name),
			Remediation: "Delete api.createResponseOnlyIDProperty from the overrides."}}
	case resource.Create.Response.Empty && file.IDFromAPI():
		// When the read after an empty Create fails, the API has given no id, and the state
		// would hold a made-up one.
		return issue.Report{{Code: "READ_BACK_SINGLETON_UNSUPPORTED", Location: overrides.FileName + ":singletonID.fromAPI",
			Message:     fmt.Sprintf("The Create response of %s has no fields, so it has no id, and singletonID.fromAPI needs the id of the API.", resource.Name),
			Remediation: "Use singletonID.fixed, or a Create response that returns the resource."}}
	}
	return nil
}

// validateWithoutDelete validates the contract again without the Delete override. It returns the
// result when every check passes: a DELETE of the API can then be the Delete. Any issue, a DELETE
// that the generator cannot use or no DELETE at all, means that the override is needed, and it
// returns nil.
func validateWithoutDelete(data []byte, resourceName string, operationIDs model.OperationIDs, sdkModule, providerModule string, file *overrides.File) *validatedResource {
	if file == nil || file.API.Delete == nil {
		return nil
	}
	without := *file
	without.API.Delete = nil
	validated, err := validateOpenAPIWith(data, resourceName, operationIDs, sdkModule, providerModule, &without)
	if err != nil {
		return nil
	}
	return validated
}

// unneededDeleteOverrideError reports a Delete override that generation does not need. A stale
// override must not hide a DELETE of the API.
func unneededDeleteOverrideError(validated *validatedResource) error {
	return &EligibilityError{Report: issue.Report{{
		Code:        "DELETE_OVERRIDE_UNNEEDED",
		Location:    overrides.FileName + ":api.delete.operation",
		Message:     fmt.Sprintf("The overrides name the Delete operation %q, but the resource is eligible without it: the API has the DELETE operation %s.", validated.overrides.API.Delete.Operation, validated.withoutDelete.resource.Delete.OperationID),
		Remediation: "Delete api.delete from the overrides: the generated resource uses the DELETE.",
	}}}
}

// rendererIssues runs the same builders that generate uses, without rendering
// or writing files. This keeps candidate checks aligned with generation when a
// valid model or deterministic SDK shape still cannot become Terraform code.
func rendererIssues(resource *model.Resource, refs []sdkcheck.Ref, file *overrides.File) issue.Report {
	checks := []struct {
		location string
		run      func() error
	}{
		{"renderer.schema", func() error {
			out, err := buildTFResourceWith(resource, "generated", file)
			if err != nil {
				return err
			}
			return checkFilledAttributes(resource, file, out)
		}},
		{"renderer.conversion", func() error { _, err := buildConvWith(resource, refs, file); return err }},
		{"renderer.crud", func() error { _, err := buildCRUDWith(resource, refs, file); return err }},
		{"renderer.datasource", func() error { return dataSourceShape(resource, refs, file) }},
	}
	var report issue.Report
	for _, check := range checks {
		if err := check.run(); err != nil {
			report = append(report, shapeIssue(check.location, err))
		}
	}
	if len(report) != 0 {
		return report
	}
	if _, err := renderWith(resource, refs, "generated", file); err != nil {
		report = append(report, issue.Issue{
			Code:        "RENDERER_OUTPUT_INVALID",
			Location:    "renderer.output",
			Message:     err.Error(),
			Remediation: "Use names and shapes that render as valid formatted Go code.",
		})
	}
	return report
}

func shapeIssue(location string, err error) issue.Issue {
	if errors.Is(err, errPriorContainer) {
		return issue.Issue{
			Code:        "OVERRIDE_PRIOR_CONTAINER",
			Location:    location,
			Message:     err.Error(),
			Remediation: "Delete the equality or keepPriorOrder key from the fields of the object that the map or the computed object holds.",
		}
	}
	if errors.Is(err, errUnwrapCombination) {
		return issue.Issue{
			Code:        "UNWRAP_COMBINATION_UNSUPPORTED",
			Location:    location,
			Message:     err.Error(),
			Remediation: "Delete the keepPriorOrder or equality key, or the unwrap line of the field.",
		}
	}
	if errors.Is(err, errDataSourceLookup) {
		return issue.Issue{
			Code:        "OVERRIDE_INVALID",
			Location:    overrides.FileName + ":dataSource.lookup",
			Message:     err.Error(),
			Remediation: "Delete name from dataSource.lookup, or give the API a List that the data source can use.",
		}
	}
	if errors.Is(err, errDescriptionSuffix) {
		return issue.Issue{
			Code:        "OVERRIDE_INVALID",
			Location:    location,
			Message:     err.Error(),
			Remediation: "Use description or markdownDescription for the whole text of the field, or delete one of the keys.",
		}
	}
	if errors.Is(err, errStaleOverrideKey) {
		return issue.Issue{
			Code:        "OVERRIDE_UNUSED",
			Location:    location,
			Message:     err.Error(),
			Remediation: "Delete only the named key from the line.",
		}
	}
	return issue.Issue{
		Code:        "RENDERER_SHAPE_UNSUPPORTED",
		Location:    location,
		Message:     err.Error(),
		Remediation: "Use a resource shape that the generic Terraform renderer supports.",
	}
}

func eligibilityIssue(code, location string, err error, remediation string) error {
	return &EligibilityError{Report: issue.Report{{Code: code, Location: location, Message: err.Error(), Remediation: remediation}}}
}

// sdkIssues checks that every name exists, and that each package comes from the pinned SDK or,
// for the clientset, from the same provider checkout.
func sdkIssues(refs []sdkcheck.Ref, loaded map[string]*packages.Package, input source.Input) issue.Report {
	return sdkcheck.Issues(refs, loaded, func(ref sdkcheck.Ref) sdkcheck.Source {
		if ref.Rule == ruleProviderClientSet {
			return sdkcheck.Source{Module: input.Module, Dir: input.ModuleRoot, Remediation: "Load the provider clientset from the same provider checkout."}
		}
		remediation := "Load the Go SDK and OpenAPI from the same provider-pinned module version."
		if input.SDKVersion == "" {
			remediation = "Add the local SDK module to go.work and use that directory for --sdk-dir."
		}
		return sdkcheck.Source{Module: input.SDKModule, Version: input.SDKVersion, Dir: input.SDKDir, Remediation: remediation}
	})
}

func checkVersionHeaders(files map[string][]byte) error {
	for name, data := range files {
		if filepath.Ext(name) != ".go" {
			continue
		}
		if len(data) < len(version.Header) || string(data[:len(version.Header)]) != version.Header {
			return fmt.Errorf("render resource: %s lacks generator version header", name)
		}
	}
	return nil
}

// readDigitStrings reads a digit string (protoc-gen-openapiv3 writes a 64-bit number as one, without
// a format) as the integer string that it holds, where a terraformType Int64 line names the field.
// The schema alone cannot tell it from a string that is validated as digits, so a field without a
// line stays a string.
func readDigitStrings(r *model.Resource, p model.Policy) {
	seen := map[*model.Type]bool{}
	var walk func(component string, t *model.Type)
	read := func(component, field string, t *model.Type) {
		if t != nil && t.Kind == model.String && t.DigitString != "" && p.AsInt64(component, field) {
			t.Kind, t.WireString, t.Format = model.Integer, true, t.DigitString
		}
	}
	walk = func(component string, t *model.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		walk(component, t.Elem)
		for _, f := range t.Fields {
			read(t.Schema, f.Name, f.Type)
			walk(t.Schema, f.Type)
		}
	}
	for _, f := range r.Fields {
		read(r.Name, f.Name, f.Type)
		walk(r.Name, f.Type)
	}
}
