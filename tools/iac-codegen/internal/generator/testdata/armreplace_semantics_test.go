package armreplacething

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var bucketType = map[string]attr.Type{"bucket": types.StringType}

func bucket(v string) types.Object {
	return types.ObjectValueMust(bucketType, map[string]attr.Value{"bucket": types.StringValue(v)})
}

// replaces runs the plan modifiers of the s3 arm with its state and plan values, in a resource that
// exists (or not) and is not destroyed.
func replaces(t *testing.T, exists bool, state, plan types.Object) bool {
	t.Helper()
	s := Schema()
	modifiers := s.Attributes["s3"].(schema.SingleNestedAttribute).PlanModifiers
	if len(modifiers) == 0 {
		t.Fatal("the s3 arm has no plan modifier")
	}
	raw := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	stateRaw := raw
	if !exists {
		stateRaw = tftypes.NewValue(tftypes.Object{}, nil)
	}
	req := planmodifier.ObjectRequest{
		State: tfsdk.State{Raw: stateRaw}, Plan: tfsdk.Plan{Raw: raw},
		StateValue: state, PlanValue: plan,
	}
	resp := &planmodifier.ObjectResponse{PlanValue: plan}
	for _, m := range modifiers {
		m.PlanModifyObject(context.Background(), req, resp)
	}
	return resp.RequiresReplace
}

func TestAnotherArmReplaces(t *testing.T) {
	null := types.ObjectNull(bucketType)
	if !replaces(t, true, bucket("a"), null) {
		t.Error("leaving the s3 arm for another arm must replace the resource")
	}
	if !replaces(t, true, null, bucket("a")) {
		t.Error("selecting the s3 arm instead of another arm must replace the resource")
	}
}

func TestChangeInsideTheArmUpdates(t *testing.T) {
	if replaces(t, true, bucket("a"), bucket("b")) {
		t.Error("a change inside the selected arm must not replace the resource")
	}
	if replaces(t, false, types.ObjectNull(bucketType), bucket("a")) {
		t.Error("create must not replace")
	}
	if replaces(t, true, types.ObjectNull(bucketType), types.ObjectUnknown(bucketType)) {
		t.Error("an unknown arm must not replace")
	}
}
