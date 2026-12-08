package generator

import (
	"regexp"
	"strings"
	"testing"
)

// The minimal step checks that the state holds the declared server default of a nested value that its
// config leaves out, here the interval of a set item.
func TestMinimalStepChecksAnOmittedNestedServerDefault(t *testing.T) {
	out := generateGroupSetWithOverrides(t, true, func(overrides string) string {
		return replaceOnce(t, overrides, "groups: {collection: set, computed: true, useStateForUnknown: true}", "groups: {collection: set, required: true}")
	})
	test := readGenerated(t, out, "acceptance_test.go")
	if setsField(accConfigs(t, test)["minimalConfig"], "interval") {
		t.Fatal("the minimal config sets the interval")
	}
	start := strings.Index(test, "func minimalChecks(")
	if start < 0 {
		t.Fatalf("acceptance_test.go has no minimalChecks:\n%s", test)
	}
	minimal := test[start : start+strings.Index(test[start:], "\n}\n")]
	if !regexp.MustCompile(`"interval":\s+"60"`).MatchString(minimal) {
		t.Errorf("minimalChecks does not check the server default of the interval:\n%s", minimal)
	}
}
