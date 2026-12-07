package echothing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"example.com/iac-test-sdk/go/openapi/gen/echo_things_service"
)

// With readNewValues, a set of an enum reads a value that the API added after the provider was
// generated in its plain spelling, with a warning. The names style of the line is not applied.
func TestReadNewEnumSetReadsANewValue(t *testing.T) {
	var diags diag.Diagnostics
	api := []echo_things_service.Level{echo_things_service.Level("LEVEL_LOW"), echo_things_service.Level("LEVEL_URGENT")}
	got := flattenEnumsMappedSet(context.Background(), path.Root("levels"), api, levelFromAPI, levelFromNewAPI, &diags)
	want, _ := types.SetValueFrom(context.Background(), types.StringType, []string{"Low", "level_urgent"})
	if diags.HasError() || diags.WarningsCount() != 1 || !got.Equal(want) {
		t.Fatalf("levels = %s (%v), want %s and one warning", got, diags, want)
	}
}
