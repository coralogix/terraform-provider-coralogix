// Command tfgen generates complete Terraform Plugin Framework resources.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/generator"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/version"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "version") {
		if _, err := fmt.Fprintln(os.Stdout, version.Current); err != nil {
			return 1
		}
		return 0
	}
	if len(args) == 0 {
		printUsage()
		return 2
	}
	switch args[0] {
	case "generate":
		return runGenerate(args[1:])
	case "check":
		return runCheck(args[1:])
	case "probe":
		return runProbe(args[1:])
	default:
		printUsage()
		return 2
	}
}

func runGenerate(args []string) int {
	set := flag.NewFlagSet("tfgen generate", flag.ContinueOnError)
	set.SetOutput(os.Stderr)
	resource := set.String("resource", "", "OpenAPI component name of the complete resource")
	out := set.String("out", "", "generator-owned output directory")
	overridesFile := set.String("overrides", "", "behavior-overrides file of a resource that users already have (default: the file in --out)")
	acceptanceFile := set.String("acceptance", "", "acceptance file; with it the generator also writes acceptance_test.go (default: the file in --out)")
	sdkDir := set.String("sdk-dir", "", "local SDK module root for preview generation")
	operations := addOperationFlags(set)
	if err := set.Parse(args); err != nil {
		return 2
	}
	if set.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tfgen: unexpected arguments: %v\n", set.Args())
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "tfgen: find current directory: %s\n", err)
		return 1
	}
	err = generator.Generate(cwd, generator.Options{
		Resource:       *resource,
		OutputDir:      *out,
		OperationIDs:   operations.ids(),
		OverridesPath:  *overridesFile,
		AcceptancePath: *acceptanceFile,
		SDKDir:         *sdkDir,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tfgen: %s\n", err)
		return 1
	}
	return 0
}

func runCheck(args []string) int {
	set := flag.NewFlagSet("tfgen check", flag.ContinueOnError)
	set.SetOutput(os.Stderr)
	resource := set.String("resource", "", "OpenAPI component name of the complete resource")
	openAPI := set.String("openapi", "", "local candidate OpenAPI file")
	overridesFile := set.String("overrides", "", "behavior-overrides file of a resource that users already have")
	acceptanceFile := set.String("acceptance", "", "acceptance file; with it the check also builds the acceptance test")
	all := set.Bool("all", false, "check every component of the OpenAPI file; needs --out-dir and no --resource")
	outDir := set.String("out-dir", "", "with --all: the directory that gets one <component>.txt file of each result")
	operations := addOperationFlags(set)
	if err := set.Parse(args); err != nil {
		return 2
	}
	if set.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tfgen: unexpected arguments: %v\n", set.Args())
		return 2
	}
	if *all {
		return runCheckAll(generator.CheckOptions{
			OpenAPIPath:    *openAPI,
			Resource:       *resource,
			OperationIDs:   operations.ids(),
			OverridesPath:  *overridesFile,
			AcceptancePath: *acceptanceFile,
		}, *outDir)
	}
	if err := generator.Check(generator.CheckOptions{
		Resource:       *resource,
		OpenAPIPath:    *openAPI,
		OperationIDs:   operations.ids(),
		OverridesPath:  *overridesFile,
		AcceptancePath: *acceptanceFile,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "tfgen: %s\n", err)
		return 1
	}
	return 0
}

// runCheckAll is `tfgen check` for every component of the OpenAPI file, in one process. A component
// gets the file that `tfgen check --resource <component>` would print: empty when it passes, else
// the error and the "exit 1" line. The name of the file is the component with "/" as "_".
func runCheckAll(options generator.CheckOptions, outDir string) int {
	if outDir == "" {
		fmt.Fprintln(os.Stderr, "tfgen: --all needs --out-dir")
		return 2
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "tfgen: %s\n", err)
		return 1
	}
	var writeErr error
	err := generator.CheckEach(options, func(component string, err error) {
		text := ""
		if err != nil {
			text = fmt.Sprintf("tfgen: %s\nexit 1\n", err)
		}
		name := strings.ReplaceAll(component, "/", "_") + ".txt"
		if werr := os.WriteFile(filepath.Join(outDir, name), []byte(text), 0o644); werr != nil && writeErr == nil {
			writeErr = werr
		}
	})
	if err == nil {
		err = writeErr
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "tfgen: %s\n", err)
		return 1
	}
	return 0
}

type operationFlags struct {
	create *string
	get    *string
	update *string
	delete *string
}

// runProbe tries typical future changes of the contract on one resource. It prints one line for each
// change: "<change>\tok", or "<change>\tFAIL\t<component>\t<first issue>". It exits 1 when a change
// fails. See generator.Probe.
func runProbe(args []string) int {
	set := flag.NewFlagSet("tfgen probe", flag.ContinueOnError)
	set.SetOutput(os.Stderr)
	resource := set.String("resource", "", "OpenAPI component name of the complete resource")
	openAPI := set.String("openapi", "", "local OpenAPI file")
	overridesFile := set.String("overrides", "", "behavior-overrides file of a resource that users already have")
	acceptanceFile := set.String("acceptance", "", "acceptance file")
	parallel := set.Int("parallel", 0, "checks that run at once (default 1): a changed dashboard needs up to 4 GB for one check")
	part := set.String("part", "", `try only part K of N of the changes, as "K/N": CI runs the parts of a large resource on several runners`)
	operations := addOperationFlags(set)
	if err := set.Parse(args); err != nil {
		return 2
	}
	if set.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tfgen: unexpected arguments: %v\n", set.Args())
		return 2
	}
	partNumber, parts, err := parseProbePart(*part)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tfgen: %s\n", err)
		return 2
	}
	results, err := generator.ProbeAll(generator.ProbeOptions{
		Parallel:       *parallel,
		Part:           partNumber,
		Parts:          parts,
		Resource:       *resource,
		OpenAPIPath:    *openAPI,
		OperationIDs:   operations.ids(),
		OverridesPath:  *overridesFile,
		AcceptancePath: *acceptanceFile,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tfgen: %s\n", err)
		return 1
	}
	failed := false
	for _, result := range results {
		if result.Passed {
			fmt.Printf("%s\tok\n", result.Change)
			continue
		}
		failed = true
		fmt.Printf("%s\tFAIL\t%s\t%s\n", result.Change, result.Component, strings.ReplaceAll(result.Problem, "\n", " "))
	}
	if failed {
		return 1
	}
	return 0
}

// parseProbePart reads "K/N". An empty value is no part: both numbers are 0.
func parseProbePart(value string) (part, parts int, err error) {
	if value == "" {
		return 0, 0, nil
	}
	if _, scanErr := fmt.Sscanf(value, "%d/%d", &part, &parts); scanErr != nil || fmt.Sprintf("%d/%d", part, parts) != value || part < 1 || part > parts {
		return 0, 0, fmt.Errorf("--part must be K/N with 1 <= K <= N, not %q", value)
	}
	return part, parts, nil
}

func addOperationFlags(set *flag.FlagSet) operationFlags {
	return operationFlags{
		create: set.String("create-operation", "", "exact Create operationId when discovery is ambiguous"),
		get:    set.String("get-operation", "", "exact Get operationId when discovery is ambiguous"),
		update: set.String("update-operation", "", "exact Update or Replace operationId when discovery is ambiguous"),
		delete: set.String("delete-operation", "", "exact Delete operationId when discovery is ambiguous"),
	}
}

func (f operationFlags) ids() model.OperationIDs {
	return model.OperationIDs{Create: *f.create, Get: *f.get, Update: *f.update, Delete: *f.delete}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: tfgen generate --resource <resource_name> --out <generated_output_directory> [--sdk-dir <local_sdk_root>] [--overrides <file>] [--acceptance <file>]")
	fmt.Fprintln(os.Stderr, "       tfgen check --resource <resource_name> --openapi <candidate_openapi_file> [--overrides <file>]")
	fmt.Fprintln(os.Stderr, "       tfgen check --all --openapi <candidate_openapi_file> --out-dir <directory>")
	fmt.Fprintln(os.Stderr, "       tfgen probe --resource <resource_name> --openapi <openapi_file> [--overrides <file>] [--acceptance <file>] [--part K/N]")
	fmt.Fprintln(os.Stderr, "       tfgen --version")
}
