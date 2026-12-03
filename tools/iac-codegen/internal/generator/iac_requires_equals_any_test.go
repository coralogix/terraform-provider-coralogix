package generator

import (
	"regexp"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// zoneResource has a time zone that the API takes only with some time formats:
//
//	zone requires standard, with a value of allowed
//
// order is the order of the values of the enum, so a test can put an allowed value first or not.
func zoneResource(order []enumOption, requires model.IaCRequires) *tfResource {
	tf := make([]string, len(order))
	for i, o := range order {
		tf[i] = `"` + o.TF + `"`
	}
	standard := &tfAttr{
		Name: "standard", Property: "standard", Kind: "String", Optional: true, EnumSchema: "Standard",
		Validators:  []string{"stringvalidator.OneOf(" + strings.Join(tf, ", ") + ")"},
		EnumChoices: order,
	}
	zone := &tfAttr{
		Name: "zone", Property: "zone", Kind: "String", Optional: true,
		IaC: &model.IaCHints{Requires: []model.IaCRequires{requires}},
	}
	return exampleResource(&tfAttr{Name: "name", Kind: "String", Required: true}, zone, standard)
}

var (
	javaSDF  = enumOption{"STANDARD_JAVASDF", "javaSDF"}
	golang   = enumOption{"STANDARD_GOLANG", "golang"}
	secondTS = enumOption{"STANDARD_SECONDTS", "secondTS"}
	milliTS  = enumOption{"STANDARD_MILLITS", "milliTS"}
)

func anyOf(values ...any) model.IaCRequires {
	return model.IaCRequires{Field: "standard", EqualsAny: values}
}

var standardLine = regexp.MustCompile(`standard = "([^"]*)"`)

// zonePairs returns, for each resource of the configs, the value of standard and whether the resource
// sets zone. A step of the sweep can hold several copies of the resource.
func zonePairs(configs ...string) map[string][]bool {
	pairs := map[string][]bool{}
	for _, config := range configs {
		for _, block := range strings.Split(config, `resource "`)[1:] {
			m := standardLine.FindStringSubmatch(block)
			if m == nil {
				continue
			}
			pairs[m[1]] = append(pairs[m[1]], strings.Contains(block, "zone ="))
		}
	}
	return pairs
}

func sweepConfigs(data *acceptanceData) []string {
	var out []string
	for _, v := range data.Variants {
		out = append(out, v.Config)
	}
	return out
}

// The sweep sets every value of the enum. A step that sets a value that the list does not allow leaves
// the zone out, and a config that sets the zone sets an allowed value.
func TestRequiresEqualsAnySweepReachesEveryValue(t *testing.T) {
	data := exampleAcceptance(t, zoneResource([]enumOption{javaSDF, golang, secondTS, milliTS}, anyOf("STANDARD_JAVASDF", "STANDARD_GOLANG")))
	pairs := zonePairs(append(sweepConfigs(data), data.Full.Config, data.Updated.Config)...)
	for _, v := range []string{"javaSDF", "golang", "secondTS", "milliTS"} {
		if len(pairs[v]) == 0 {
			t.Errorf("no config sets standard %s: %v", v, pairs)
		}
	}
	for _, v := range []string{"secondTS", "milliTS"} {
		for _, withZone := range pairs[v] {
			if withZone {
				t.Errorf("a config sets the zone next to standard %s, which the list does not allow", v)
			}
		}
	}
	if !strings.Contains(strings.Join(append(sweepConfigs(data), data.Full.Config), "\n"), "zone =") {
		t.Error("no config sets the zone")
	}
}

// The full config keeps the value that it gives the enum when the list allows it.
func TestRequiresEqualsAnyKeepsAnAllowedValue(t *testing.T) {
	data := exampleAcceptance(t, zoneResource([]enumOption{golang, secondTS, javaSDF}, anyOf("STANDARD_JAVASDF", "STANDARD_GOLANG")))
	mustContain(t, "full", data.Full.Config, `standard = "golang"`, "zone =")
}

// The full config gives the enum the first value of the list when its own value is not allowed.
func TestRequiresEqualsAnyTakesTheFirstValueOtherwise(t *testing.T) {
	data := exampleAcceptance(t, zoneResource([]enumOption{secondTS, golang, javaSDF}, anyOf("STANDARD_JAVASDF", "STANDARD_GOLANG")))
	mustContain(t, "full", data.Full.Config, `standard = "javaSDF"`, "zone =")
	mustNotContain(t, "full", data.Full.Config, `"secondTS"`)
}

// equals is a list of one value: the sweep still reaches the other values, without the zone.
func TestRequiresEqualsLetsTheSweepReachEveryValue(t *testing.T) {
	data := exampleAcceptance(t, zoneResource([]enumOption{javaSDF, golang, secondTS},
		model.IaCRequires{Field: "standard", Equals: "STANDARD_JAVASDF", HasEquals: true}))
	pairs := zonePairs(append(sweepConfigs(data), data.Full.Config, data.Updated.Config)...)
	for _, v := range []string{"javaSDF", "golang", "secondTS"} {
		if len(pairs[v]) == 0 {
			t.Errorf("no config sets standard %s: %v", v, pairs)
		}
	}
	for _, v := range []string{"golang", "secondTS"} {
		for _, withZone := range pairs[v] {
			if withZone {
				t.Errorf("a config sets the zone next to standard %s, which equals does not allow", v)
			}
		}
	}
	mustContain(t, "full", data.Full.Config, `standard = "javaSDF"`, "zone =")
}

// Once the sweep has set every value of the sibling, the attribute stays and forces an allowed value, so
// the sweep still sets the values of the attribute itself. Here the first value of standard is not
// allowed, and zone is an enum whose values need configs of their own.
func TestRequiresEqualsKeepsTheFieldOnceTheSiblingIsCovered(t *testing.T) {
	res := zoneResource([]enumOption{secondTS, javaSDF}, model.IaCRequires{Field: "standard", Equals: "STANDARD_JAVASDF", HasEquals: true})
	zone := res.Attributes[1]
	zone.Kind, zone.EnumSchema = "String", "Zone"
	zone.EnumChoices = []enumOption{{"ZONE_UTC", "utc"}, {"ZONE_CET", "cet"}, {"ZONE_EST", "est"}}
	zone.Validators = []string{`stringvalidator.OneOf("utc", "cet", "est")`}
	data := exampleAcceptance(t, res)
	all := strings.Join(append(sweepConfigs(data), data.Full.Config, data.Updated.Config), "\n")
	for _, v := range []string{`zone = "utc"`, `zone = "cet"`, `zone = "est"`, `standard = "secondTS"`} {
		if !strings.Contains(all, v) {
			t.Errorf("no config sets %s", v)
		}
	}
	for v, withZone := range zonePairs(append(sweepConfigs(data), data.Full.Config, data.Updated.Config)...) {
		for _, z := range withZone {
			if z && v != "javaSDF" {
				t.Errorf("a config sets the zone next to standard %s", v)
			}
		}
	}
}
