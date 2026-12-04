package keepidthing

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/keep_id_things_service"
)

// An item of a list or a set: the stored id and the name.
type item struct{ id, name string }

// idMode says what the ids of the items are: the stored ones (the state), unknown (the plan, because
// the server assigns them), or null (the configuration, because the user never sets one).
type idMode int

const (
	idStored idMode = iota
	idUnknown
	idNull
)

func (m idMode) value(id string) types.String {
	switch m {
	case idStored:
		return types.StringValue(id)
	case idUnknown:
		return types.StringUnknown()
	}
	return types.StringNull()
}

type thing struct {
	name           string
	entries, slots []item
	rules          []item
	group          string
	members        []item
}

func must[T any](t *testing.T, v T, diags interface{ HasError() bool }) T {
	t.Helper()
	if diags.HasError() {
		t.Fatalf("%v", diags)
	}
	return v
}

func (th thing) model(t *testing.T, mode idMode) KeepIDThingModel {
	t.Helper()
	ctx := context.Background()
	var entries []KeepIDThingEntryModel
	for _, i := range th.entries {
		entries = append(entries, KeepIDThingEntryModel{Id: mode.value(i.id), Name: types.StringValue(i.name), Note: types.StringNull()})
	}
	var slots []KeepIDThingSlotModel
	for _, i := range th.slots {
		slots = append(slots, KeepIDThingSlotModel{Id: mode.value(i.id), Name: types.StringValue(i.name)})
	}
	var rules []KeepIDThingRuleModel
	for _, i := range th.rules {
		rules = append(rules, KeepIDThingRuleModel{Id: mode.value(i.id), Name: types.StringValue(i.name)})
	}
	var members []KeepIDThingMemberModel
	for _, i := range th.members {
		members = append(members, KeepIDThingMemberModel{Id: mode.value(i.id), Name: types.StringValue(i.name)})
	}
	entryList, d1 := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: keepIDThingEntryAttrTypes()}, entries)
	slotSet, d2 := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: keepIDThingSlotAttrTypes()}, slots)
	ruleList, d3 := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: keepIDThingRuleAttrTypes()}, rules)
	memberList, d4 := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: keepIDThingMemberAttrTypes()}, members)
	groupList, d5 := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: keepIDThingGroupAttrTypes()},
		[]KeepIDThingGroupModel{{Name: types.StringValue(th.group), Members: must(t, memberList, d4)}})
	id := types.StringValue("t1")
	if mode == idNull {
		id = types.StringNull()
	}
	return KeepIDThingModel{
		Id: id, Name: types.StringValue(th.name),
		Entries: must(t, entryList, d1), Slots: must(t, slotSet, d2),
		Settings: &KeepIDThingSettingsModel{Rules: must(t, ruleList, d3)},
		Groups:   must(t, groupList, d5),
	}
}

func rawOf(t *testing.T, m KeepIDThingModel) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	s := Schema()
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := plan.Set(ctx, &m); diags.HasError() {
		t.Fatal(diags)
	}
	return plan.Raw
}

// request returns the Update body and mask for a state and a plan.
func request(t *testing.T, state, plan thing) (*keep_id_things_service.UpdateKeepIDThingRequest, string) {
	t.Helper()
	s := Schema()
	body, mask, diags := updateRequest(context.Background(),
		tfsdk.Config{Schema: s, Raw: rawOf(t, plan.model(t, idNull))},
		tfsdk.Plan{Schema: s, Raw: rawOf(t, plan.model(t, idUnknown))},
		tfsdk.State{Schema: s, Raw: rawOf(t, state.model(t, idStored))})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return body, mask
}

func stored() thing {
	return thing{
		name:    "n",
		entries: []item{{"e1", "a"}, {"e2", "b"}, {"e3", "c"}},
		slots:   []item{{"s1", "x"}, {"s2", "y"}},
		rules:   []item{{"r1", "p"}, {"r2", "q"}},
		group:   "g",
		members: []item{{"m1", "u"}},
	}
}

func names(items ...string) []item {
	var out []item
	for _, n := range items {
		out = append(out, item{name: n})
	}
	return out
}

// entryIDs returns "id/name" for each entry of the body: the id is empty when the body sends none.
func entryIDs(body *keep_id_things_service.UpdateKeepIDThingRequest) []string {
	var out []string
	for _, e := range body.Entries {
		id := ""
		if e.Id != nil {
			id = *e.Id
		}
		out = append(out, id+"/"+e.Name)
	}
	return out
}

// The update changes one entry, one slot, and one rule. The items that it does not change keep the
// stored id, and the changed ones send none, so the server gives them a new id.
func TestUpdateKeepsIDsOfItemsThatDoNotChange(t *testing.T) {
	plan := stored()
	plan.entries = names("a", "b2", "c")
	plan.slots = names("x", "z")
	plan.rules = names("p", "q2")
	body, mask := request(t, stored(), plan)
	if mask != "entries,slots,settings" {
		t.Fatalf("mask = %q", mask)
	}
	if got, want := entryIDs(body), []string{"e1/a", "/b2", "e3/c"}; !slices.Equal(got, want) {
		t.Fatalf("entries = %v, want %v", got, want)
	}
	ids := map[string]string{}
	for _, s := range body.Slots {
		if s.Id != nil {
			ids[s.Name] = *s.Id
		}
	}
	if len(ids) != 1 || ids["x"] != "s1" {
		t.Fatalf("slots = %v, want only x with s1", ids)
	}
	rs := body.Settings.Rules
	if rs[0].Id == nil || *rs[0].Id != "r1" || rs[1].Id != nil {
		t.Fatalf("rules = %+v, want r1 for p and no id for q2", rs)
	}
}

// An id follows its item, not its position.
func TestUpdateMatchesItemsByValuesNotPosition(t *testing.T) {
	for name, tc := range map[string]struct {
		plan []item
		want []string
	}{
		"reorder": {names("c", "a", "b"), []string{"e3/c", "e1/a", "e2/b"}},
		"insert":  {names("n", "a", "b", "c"), []string{"/n", "e1/a", "e2/b", "e3/c"}},
		"delete":  {names("b", "c"), []string{"e2/b", "e3/c"}},
		"swap":    {names("b", "a"), []string{"e2/b", "e1/a"}},
		"replace": {names("c", "d"), []string{"e3/c", "/d"}},
	} {
		t.Run(name, func(t *testing.T) {
			plan := stored()
			plan.entries = tc.plan
			body, _ := request(t, stored(), plan)
			if got := entryIDs(body); !slices.Equal(got, tc.want) {
				t.Fatalf("entries = %v, want %v", got, tc.want)
			}
		})
	}
}

// Two items with the same values take the two stored ids once each: the server refuses a repeated id.
func TestUpdateUsesEachStoredIDOnce(t *testing.T) {
	state := stored()
	state.entries = []item{{"e1", "a"}, {"e2", "a"}}
	plan := stored()
	plan.entries = names("a", "a", "a")
	body, _ := request(t, state, plan)
	if got, want := entryIDs(body), []string{"e1/a", "e2/a", "/a"}; !slices.Equal(got, want) {
		t.Fatalf("entries = %v, want %v", got, want)
	}
}

// A change of another field does not put the items in the mask: the ids are unknown in the plan, and
// the mask does not compare them.
func TestUpdateMaskIgnoresUnknownIDs(t *testing.T) {
	plan := stored()
	plan.name = "renamed"
	if _, mask := request(t, stored(), plan); mask != "name" {
		t.Fatalf("mask = %q, want name", mask)
	}
}

// A list inside the item of another list has no stable place in the state, so the contract gives its
// Update items no id, and the request is still valid.
func TestUpdateSendsNoIDInsideAListItem(t *testing.T) {
	plan := stored()
	plan.group = "g2"
	body, mask := request(t, stored(), plan)
	if mask != "groups" {
		t.Fatalf("mask = %q", mask)
	}
	if got := body.Groups[0].Members; len(got) != 1 {
		t.Fatalf("members = %+v, want one member", got)
	}
}

// Without the stored state, expand sends no id.
func TestExpandSendsNoIDWithoutState(t *testing.T) {
	th := stored()
	th.entries = names("a")
	m := th.model(t, idUnknown)
	body, diags := expandUpdate(context.Background(), &m)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := body.Entries; len(got) != 1 || got[0].Id != nil {
		t.Fatalf("entries = %+v", got)
	}
}

// Create has no id to send: its item type has none.
func TestCreateSendsNoID(t *testing.T) {
	th := stored()
	th.entries = names("a")
	m := th.model(t, idUnknown)
	body, diags := expandCreate(context.Background(), &m)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := body.Entries; len(got) != 1 || got[0].Name != "a" {
		t.Fatalf("entries = %+v", got)
	}
}

func entryObjects(t *testing.T, models ...KeepIDThingEntryModel) types.List {
	t.Helper()
	v, diags := types.ListValueFrom(context.Background(), types.ObjectType{AttrTypes: keepIDThingEntryAttrTypes()}, models)
	return must(t, v, diags)
}

// stateWithEntries returns the context that holds a state with the entries.
func stateWithEntries(t *testing.T, entries types.List) context.Context {
	t.Helper()
	m := stored().model(t, idStored)
	m.Entries = entries
	s := Schema()
	return withStoredState(context.Background(), tfsdk.State{Schema: s, Raw: rawOf(t, m)})
}

// idText is the text of a stored string id that storedItemIDs returned, or "" for none.
func idText(v attr.Value) string {
	if s, ok := v.(types.String); ok {
		return s.ValueString()
	}
	return ""
}

// An item with a value that the plan does not know yet takes the stored item that is left after the
// items with the same values took theirs: it cannot take the stored item of an exact match.
func TestUpdateMatchesExactItemsBeforeItemsWithUnknownValues(t *testing.T) {
	str := types.StringValue
	state := entryObjects(t,
		KeepIDThingEntryModel{Id: str("e1"), Name: str("a"), Note: str("high")},
		KeepIDThingEntryModel{Id: str("e2"), Name: str("a"), Note: str("low")})
	planned := entryObjects(t,
		KeepIDThingEntryModel{Id: types.StringUnknown(), Name: str("a"), Note: types.StringUnknown()},
		KeepIDThingEntryModel{Id: types.StringUnknown(), Name: str("a"), Note: str("high")})
	got := storedItemIDs(stateWithEntries(t, state), path.Root("entries"), planned, "id")
	if len(got) != 2 || idText(got[0]) != "e2" || idText(got[1]) != "e1" {
		t.Fatalf("ids = %v, want e2 for the item with the unknown note and e1 for the exact match", got)
	}
}

// Two items with unknown values can fit the same stored items. The first one must not keep the stored
// item that the second one needs when it fits another: the assignment is reconsidered, so no unchanged
// item loses its id.
func TestUpdateReassignsItemsWithUnknownValues(t *testing.T) {
	str, unknown := types.StringValue, types.StringUnknown()
	state := entryObjects(t,
		KeepIDThingEntryModel{Id: str("e1"), Name: str("a"), Note: str("high")},
		KeepIDThingEntryModel{Id: str("e2"), Name: str("b"), Note: str("high")})
	// The first item fits both stored items, the second one fits only e1.
	planned := entryObjects(t,
		KeepIDThingEntryModel{Id: unknown, Name: unknown, Note: str("high")},
		KeepIDThingEntryModel{Id: unknown, Name: str("a"), Note: unknown})
	got := storedItemIDs(stateWithEntries(t, state), path.Root("entries"), planned, "id")
	if len(got) != 2 || idText(got[0]) != "e2" || idText(got[1]) != "e1" {
		t.Fatalf("ids = %v, want e2 and e1", got)
	}
	// An item with the same values as a stored item keeps it, also when another item could take it.
	planned = entryObjects(t,
		KeepIDThingEntryModel{Id: unknown, Name: unknown, Note: str("high")},
		KeepIDThingEntryModel{Id: unknown, Name: str("b"), Note: str("high")})
	got = storedItemIDs(stateWithEntries(t, state), path.Root("entries"), planned, "id")
	if len(got) != 2 || idText(got[0]) != "e1" || idText(got[1]) != "e2" {
		t.Fatalf("ids = %v, want e1 for the item with the unknown name and e2 for the exact match", got)
	}
	// An item that fits no stored item gets no id.
	planned = entryObjects(t,
		KeepIDThingEntryModel{Id: unknown, Name: str("z"), Note: unknown},
		KeepIDThingEntryModel{Id: unknown, Name: str("a"), Note: str("high")})
	got = storedItemIDs(stateWithEntries(t, state), path.Root("entries"), planned, "id")
	if len(got) != 2 || got[0] != nil || idText(got[1]) != "e1" {
		t.Fatalf("ids = %v, want none and e1", got)
	}
}

// A list, a set, or a map inside an item compares its elements, so an unknown server value inside
// it does not hide an item that did not change.
func TestSameValueLooksInsideCollections(t *testing.T) {
	obj := func(id types.String, name string) attr.Value {
		return types.ObjectValueMust(map[string]attr.Type{"id": types.StringType, "name": types.StringType},
			map[string]attr.Value{"id": id, "name": types.StringValue(name)})
	}
	elem := types.ObjectType{AttrTypes: map[string]attr.Type{"id": types.StringType, "name": types.StringType}}
	planned := map[string]attr.Value{
		"list": types.ListValueMust(elem, []attr.Value{obj(types.StringUnknown(), "x")}),
		"set":  types.SetValueMust(elem, []attr.Value{obj(types.StringUnknown(), "x"), obj(types.StringUnknown(), "y")}),
		"map":  types.MapValueMust(elem, map[string]attr.Value{"k": obj(types.StringUnknown(), "x")}),
	}
	known := map[string]attr.Value{
		"list": types.ListValueMust(elem, []attr.Value{obj(types.StringValue("1"), "x")}),
		"set":  types.SetValueMust(elem, []attr.Value{obj(types.StringValue("2"), "y"), obj(types.StringValue("1"), "x")}),
		"map":  types.MapValueMust(elem, map[string]attr.Value{"k": obj(types.StringValue("1"), "x")}),
	}
	for name, want := range planned {
		if !sameValue(want, known[name], true) {
			t.Errorf("%s: an unknown server value hides an unchanged item", name)
		}
		if sameValue(want, known[name], false) {
			t.Errorf("%s: an unknown value matches without the wildcard", name)
		}
	}
	changed := types.ListValueMust(elem, []attr.Value{obj(types.StringValue("1"), "z")})
	if sameValue(planned["list"], changed, true) {
		t.Error("a changed value inside a list still matches")
	}
}

// A planned set element with an unknown value fits several stored elements. It must not take the
// stored element that a later planned element needs: the elements match as a set, in any order.
func TestSameValueMatchesSetElementsWithWildcards(t *testing.T) {
	elemType := types.ObjectType{AttrTypes: map[string]attr.Type{"name": types.StringType, "note": types.StringType}}
	obj := func(name string, note types.String) attr.Value {
		return types.ObjectValueMust(elemType.AttrTypes, map[string]attr.Value{"name": types.StringValue(name), "note": note})
	}
	set := func(elements ...attr.Value) attr.Value { return types.SetValueMust(elemType, elements) }
	unknown, high, low := types.StringUnknown(), types.StringValue("high"), types.StringValue("low")
	// The unknown element comes first and fits both stored elements; the second needs "high".
	planned := set(obj("a", unknown), obj("a", high))
	if !sameValue(planned, set(obj("a", high), obj("a", low)), true) {
		t.Error("an unknown element took the stored element that a later configured element needs")
	}
	if !sameValue(planned, set(obj("a", low), obj("a", high)), true) {
		t.Error("the stored order changes the result")
	}
	// Three elements: each stored element is taken once, so a chain of reassignments is needed.
	chain := set(obj("a", unknown), obj("a", high), obj("b", unknown))
	if !sameValue(chain, set(obj("a", high), obj("a", low), obj("b", low)), true) {
		t.Error("a chain of wildcard elements does not match")
	}
	// No element of the plan fits the second stored element: they do not match.
	if sameValue(set(obj("a", unknown), obj("a", high)), set(obj("a", high), obj("b", low)), true) {
		t.Error("a stored element of another name matches")
	}
	if sameValue(planned, set(obj("a", high), obj("a", low)), false) {
		t.Error("an unknown element matches without the wildcard")
	}
}
