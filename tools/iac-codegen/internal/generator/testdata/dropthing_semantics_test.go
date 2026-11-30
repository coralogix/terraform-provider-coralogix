package dropthing

import (
	"context"
	"testing"

	"example.com/iac-test-sdk/go/openapi/gen/drop_things_service"
	"github.com/hashicorp/terraform-plugin-framework/attr"
)

func ptr[T any](v T) *T { return &v }

// shownItems flattens the API value and returns the name and mode that the model shows for each item.
func shownItems(t *testing.T, thing *drop_things_service.DropThing) [][2]string {
	t.Helper()
	model, diags := flatten(context.Background(), thing)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if model.Items.IsNull() || model.Items.IsUnknown() {
		t.Fatalf("items is %s, want a set or a list", model.Items)
	}
	var out [][2]string
	for _, element := range model.Items.Elements() {
		attrs := element.(interface{ Attributes() map[string]attr.Value }).Attributes()
		out = append(out, [2]string{attrs["name"].String(), attrs["mode"].String()})
	}
	return out
}

func TestFlattenDropsManagedItemsAndReadsFast(t *testing.T) {
	fast := drop_things_service.DROPMODE_DROP_MODE_FAST
	slow := drop_things_service.DROPMODE_DROP_MODE_SLOW
	zero := drop_things_service.DROPMODE_DROP_MODE_UNSPECIFIED
	got := shownItems(t, &drop_things_service.DropThing{Id: "x", Items: []drop_things_service.DropItem{
		{Name: ptr("managed"), Managed: ptr(true), Mode: &slow},
		{Name: ptr("missing")},
		{Name: ptr("zero"), Managed: ptr(false), Mode: &zero},
		{Name: ptr("slow"), Mode: &slow},
		{Name: ptr("fast"), Mode: &fast},
	}})
	want := [][2]string{{`"missing"`, `"fast"`}, {`"zero"`, `"fast"`}, {`"slow"`, `"slow"`}, {`"fast"`, `"fast"`}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestFlattenReadsAMissingListAsEmpty(t *testing.T) {
	for _, items := range [][]drop_things_service.DropItem{nil, {}, {{Name: ptr("managed"), Managed: ptr(true)}}} {
		if got := shownItems(t, &drop_things_service.DropThing{Id: "x", Items: items}); len(got) != 0 {
			t.Fatalf("got %v, want no items", got)
		}
	}
}
