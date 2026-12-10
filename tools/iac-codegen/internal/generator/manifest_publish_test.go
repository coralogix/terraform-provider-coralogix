package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The generator writes the manifest of a resource to manifests/<type_name>.json of the provider, next
// to the other files of the run, and the file is the same on every run.
func TestGenerateWritesTheManifestInTheProviderModule(t *testing.T) {
	input, loadDir := dropThingInput(t)
	out := filepath.Join(input.ModuleRoot, "internal", "provider", "generated", "dropthing")
	overrides := readFile(t, filepath.Join("testdata", "dropthing-overrides.yaml"))
	writeFile(t, filepath.Join(out, "behavior-overrides.yaml"), overrides)
	options := Options{Resource: "DropThing", OutputDir: out}
	var first string
	for range 2 {
		if err := generateFromInput(options, input, loadDir); err != nil {
			t.Fatal(err)
		}
		got := readFile(t, filepath.Join(input.ModuleRoot, "manifests", "drop_thing.json"))
		if first == "" {
			first = got
		} else if got != first {
			t.Fatal("a second run changed the manifest")
		}
	}
	golden := readFile(t, filepath.Join("testdata", "golden", "dropthing-manifest.json"))
	if first != golden {
		t.Fatalf("the manifest differs from the golden:\n%s", first)
	}
}

// A resource that a handwritten hook changes has no manifest: the run reports why, and removes the
// file that an earlier run wrote.
func TestGenerateRemovesTheManifestOfAResourceWithAReadHook(t *testing.T) {
	input, loadDir := dropThingInput(t)
	out := filepath.Join(input.ModuleRoot, "internal", "provider", "generated", "dropthing")
	writeFile(t, filepath.Join(out, "behavior-overrides.yaml"), readFile(t, filepath.Join("testdata", "dropthing-overrides.yaml")))
	options := Options{Resource: "DropThing", OutputDir: out}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(input.ModuleRoot, "manifests", "drop_thing.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	writeFile(t, filepath.Join(input.ModuleRoot, "internal", "provider", "dropthings", "hooks.go"), `package dropthings

import "github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/dropthing"

var hooks = dropthing.Hooks{BeforeFlatten: nil}
`)
	var report bytes.Buffer
	old := manifestReport
	manifestReport = &report
	t.Cleanup(func() { manifestReport = old })
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the manifest stays, although a hook changes the read: %v", err)
	}
	if !strings.Contains(report.String(), "BeforeFlatten") || !strings.Contains(report.String(), "dropthing") {
		t.Fatalf("the report does not say why:\n%s", report.String())
	}
}

// readHooksOf finds the hooks that change a read, and no other hook.
func TestReadHooksOf(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "internal", "provider", "a", "a.go"), `package a

import thing "example.com/p/internal/provider/generated/thing"

func Resource() { _ = thing.NewResource(thing.Hooks{BeforeWrite: nil, ValidateConfig: nil, AfterRead: nil}) }

func DataSource() { _ = thing.NewDataSource(thing.Hooks{BeforeFlatten: nil, AfterGet: nil}) }
`)
	writeFile(t, filepath.Join(root, "internal", "provider", "b", "b.go"), `package b

import "example.com/p/internal/provider/generated/thing"

type wrapper struct{ *thing.Resource }

func (w *wrapper) Read() {}

func (w *wrapper) Metadata() {}

func set(h *thing.Hooks) { h.AfterFlatten = nil }
`)
	// Tests, generated packages, and other generated packages are not read.
	writeFile(t, filepath.Join(root, "internal", "provider", "c_test.go"), `package provider

import "example.com/p/internal/provider/generated/thing"

var _ = thing.Hooks{BeforeFlatten: nil}
`)
	writeFile(t, filepath.Join(root, "internal", "provider", "generated", "thing", "x.go"), `package thing

type Hooks struct{}
`)
	writeFile(t, filepath.Join(root, "internal", "provider", "d", "d.go"), `package d

import other "example.com/p/internal/provider/generated/other"

var _ = other.Hooks{BeforeFlatten: nil}
`)
	got, err := readHooksOf(root, "thing")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"AfterFlatten", "AfterRead", "wrapper Read method"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got, err := readHooksOf(filepath.Join(root, "missing"), "thing"); err != nil || got != nil {
		t.Fatalf("a provider without handwritten code: got %v, %v", got, err)
	}
}

// A wrapper object that an unwrap line collapses is part of the path of the manifest: the id of
// the resource is the int64 inside the object thingId, and the manifest names it "thingId.id".
func TestGenerateWritesTheManifestOfAnUnwrappedField(t *testing.T) {
	spec := readFile(t, filepath.Join("testdata", "wrappedidthing.yaml"))
	input, loadDir := copiedSyntheticInput(t)
	input.OpenAPI = []byte(spec)
	out := filepath.Join(input.ModuleRoot, "internal", "provider", "generated", "wrappedidthing")
	writeFile(t, filepath.Join(out, "behavior-overrides.yaml"), readFile(t, filepath.Join("testdata", "wrappedidthing-overrides.yaml")))
	options := Options{Resource: "GetThingResponse", OutputDir: out}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, filepath.Join(input.ModuleRoot, "manifests", "wrapped_thing.json"))
	golden := readFile(t, filepath.Join("testdata", "golden", "wrappedidthing-manifest.json"))
	if got != golden {
		t.Fatalf("the manifest differs from the golden:\n%s", got)
	}
}
