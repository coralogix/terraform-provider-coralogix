package acceptance

import (
	"strings"
	"testing"
)

func TestImportIgnoreNeedsAReason(t *testing.T) {
	f, err := Parse([]byte("resource: R\nimportIgnore:\n  create_time: Create and Get differ in precision.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if f.ImportIgnore["create_time"] == "" {
		t.Fatalf("importIgnore = %v", f.ImportIgnore)
	}
	if _, err := Parse([]byte("resource: R\nimportIgnore:\n  create_time: ' '\n")); err == nil || !strings.Contains(err.Error(), "importIgnore.create_time: reason is required") {
		t.Fatalf("err = %v", err)
	}
}
