package putidthing

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/put_id_things_service"
)

// idMode says what the ids of the items are: the stored ones (the state), unknown (the plan, because
// the server assigns them), or null (the configuration, because the user never sets one).
type idMode int

const (
	idStored idMode = iota
	idUnknown
	idNull
)

// An item of a list or a set: the stored id (0 for none) and the name. The entries have the text of
// the number as their id.
type item struct {
	id   int
	name string
}

type thing struct {
	entries, slots, lanes []item
}

func (m idMode) text(id int) types.String {
	switch m {
	case idStored:
		return types.StringValue("e" + string(rune('0'+id)))
	case idUnknown:
		return types.StringUnknown()
	}
	return types.StringNull()
}

func (m idMode) int64(id int) types.Int64 {
	switch m {
	case idStored:
		return types.Int64Value(int64(id))
	case idUnknown:
		return types.Int64Unknown()
	}
	return types.Int64Null()
}

func (m idMode) int32(id int) types.Int32 {
	switch m {
	case idStored:
		return types.Int32Value(int32(id))
	case idUnknown:
		return types.Int32Unknown()
	}
	return types.Int32Null()
}

func must[T any](t *testing.T, v T, diags interface{ HasError() bool }) T {
	t.Helper()
	if diags.HasError() {
		t.Fatalf("%v", diags)
	}
	return v
}

func (th thing) model(t *testing.T, mode idMode) PutIDThingModel {
	t.Helper()
	ctx := context.Background()
	var entries []PutIDThingEntryModel
	for _, i := range th.entries {
		entries = append(entries, PutIDThingEntryModel{Id: mode.text(i.id), Name: types.StringValue(i.name)})
	}
	var slots []PutIDThingSlotModel
	for _, i := range th.slots {
		slots = append(slots, PutIDThingSlotModel{Id: mode.int64(i.id), Name: types.StringValue(i.name)})
	}
	var lanes []PutIDThingLaneModel
	for _, i := range th.lanes {
		lanes = append(lanes, PutIDThingLaneModel{Id: mode.int32(i.id), Name: types.StringValue(i.name)})
	}
	entryList, d1 := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: putIDThingEntryAttrTypes()}, entries)
	slotSet, d2 := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: putIDThingSlotAttrTypes()}, slots)
	laneList, d3 := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: putIDThingLaneAttrTypes()}, lanes)
	id := types.StringValue("t1")
	if mode == idNull {
		id = types.StringNull()
	}
	return PutIDThingModel{
		Id: id, Name: types.StringValue("n"),
		Entries: must(t, entryList, d1), Slots: must(t, slotSet, d2), Lanes: must(t, laneList, d3),
	}
}

func rawOf(t *testing.T, m PutIDThingModel) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	s := Schema()
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := plan.Set(ctx, &m); diags.HasError() {
		t.Fatal(diags)
	}
	return plan.Raw
}

// request returns the Replace body for a state and a plan, or nil when nothing changed.
func request(t *testing.T, state, plan thing) *put_id_things_service.ReplacePutIDThingRequest {
	t.Helper()
	s := Schema()
	body, diags := updateRequest(context.Background(),
		tfsdk.Config{Schema: s, Raw: rawOf(t, plan.model(t, idNull))},
		tfsdk.Plan{Schema: s, Raw: rawOf(t, plan.model(t, idUnknown))},
		tfsdk.State{Schema: s, Raw: rawOf(t, state.model(t, idStored))})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return body
}

func stored() thing {
	return thing{
		entries: []item{{1, "a"}, {2, "b"}, {3, "c"}},
		slots:   []item{{11, "x"}, {12, "y"}},
		lanes:   []item{{21, "p"}, {22, "q"}},
	}
}

func names(items ...string) []item {
	var out []item
	for _, n := range items {
		out = append(out, item{name: n})
	}
	return out
}

// The replace changes one entry, one slot, and one lane. The items that it does not change keep the
// stored id, a string, an int64, or an int32, and the changed ones send none, so the server gives them
// a new id. The Replace call is a PUT: it has the same body as an update by mask.
func TestReplaceKeepsIDsOfItemsThatDoNotChange(t *testing.T) {
	plan := stored()
	plan.entries = names("a", "b2", "c")
	plan.slots = names("x", "z")
	plan.lanes = names("p", "q2")
	body := request(t, stored(), plan)
	if body == nil {
		t.Fatal("no request for a changed plan")
	}
	var entries []string
	for _, e := range body.Entries {
		id := ""
		if e.Id != nil {
			id = *e.Id
		}
		entries = append(entries, id+"/"+e.Name)
	}
	if want := []string{"e1/a", "/b2", "e3/c"}; !slices.Equal(entries, want) {
		t.Fatalf("entries = %v, want %v", entries, want)
	}
	slots := map[string]int64{}
	for _, s := range body.Slots {
		if s.Id != nil {
			slots[s.Name] = *s.Id
		}
	}
	if len(slots) != 1 || slots["x"] != 11 {
		t.Fatalf("slots = %v, want only x with 11", slots)
	}
	lanes := body.Lanes
	if len(lanes) != 2 || lanes[0].Id == nil || *lanes[0].Id != 21 || lanes[1].Id != nil {
		t.Fatalf("lanes = %+v, want 21 for p and no id for q2", lanes)
	}
}

// An id follows its item, not its position, also an integer id.
func TestReplaceMatchesItemsByValuesNotPosition(t *testing.T) {
	plan := stored()
	plan.lanes = []item{{0, "n"}, {0, "q"}, {0, "p"}}
	body := request(t, stored(), plan)
	if body == nil {
		t.Fatal("no request for a changed plan")
	}
	var got []int32
	for _, l := range body.Lanes {
		if l.Id == nil {
			got = append(got, 0)
			continue
		}
		got = append(got, *l.Id)
	}
	if want := []int32{0, 22, 21}; !slices.Equal(got, want) {
		t.Fatalf("lane ids = %v, want %v", got, want)
	}
}

// A replace that changes nothing sends no request.
func TestReplaceWithNoChangeSendsNothing(t *testing.T) {
	if body := request(t, stored(), stored()); body != nil {
		t.Fatalf("body = %+v, want none", body)
	}
}
