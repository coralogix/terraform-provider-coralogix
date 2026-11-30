package main

import (
	"path/filepath"
	"testing"
)

func TestCheckAcceptsLocalCandidate(t *testing.T) {
	openAPI := filepath.Join("..", "..", "internal", "generator", "testdata", "openapi.yaml")
	if status := run([]string{"check", "--resource", "Thing", "--openapi", openAPI}); status != 0 {
		t.Fatalf("status = %d, want 0", status)
	}
}

func TestCheckDoesNotAcceptOutput(t *testing.T) {
	if status := run([]string{"check", "--resource", "Thing", "--openapi", "candidate.yaml", "--out", "generated"}); status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
}

func TestParseProbePart(t *testing.T) {
	for value, want := range map[string][2]int{"": {0, 0}, "1/1": {1, 1}, "2/3": {2, 3}} {
		part, parts, err := parseProbePart(value)
		if err != nil || part != want[0] || parts != want[1] {
			t.Errorf("parseProbePart(%q) = %d, %d, %v; want %v", value, part, parts, err, want)
		}
	}
	for _, value := range []string{"0/3", "4/3", "1", "a/b", "1/3x", "01/3"} {
		if _, _, err := parseProbePart(value); err == nil {
			t.Errorf("parseProbePart(%q) must fail", value)
		}
	}
}
