// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package notifications

import (
	"context"
	"testing"

	connectors "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/connectors_service"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/connector"
)

// wrapsConnector stands for a request body that wraps a connector. The test names no request type
// other than Create: the Replace type leaves the SDK when the API moves its Update to a PATCH.
type wrapsConnector struct{ connector connectors.Connector }

func (w *wrapsConnector) GetConnectorOk() (*connectors.Connector, bool) { return &w.connector, true }

// The hooks find the connector in each request body: the Create and the Replace body wrap one, and
// a body that has the connector fields itself (the Update body of a PATCH) is the connector.
func TestConnectorOfReadsEveryBody(t *testing.T) {
	create := &connectors.CreateConnectorRequest{}
	replace := &wrapsConnector{}
	direct := &connectors.Connector{}
	for name, tc := range map[string]struct {
		body any
		got  func() *connectors.ConnectorConfig
	}{
		"create":  {create, func() *connectors.ConnectorConfig { return create.Connector.ConnectorConfig }},
		"replace": {replace, func() *connectors.ConnectorConfig { return replace.connector.ConnectorConfig }},
		"direct":  {direct, func() *connectors.ConnectorConfig { return direct.ConnectorConfig }},
	} {
		t.Run(name, func(t *testing.T) {
			c, err := connectorOf(tc.body)
			if err != nil {
				t.Fatal(err)
			}
			mergeSecretFields(c, map[string]string{"token": "s"})
			got := tc.got()
			if got == nil || len(got.Fields) != 1 || got.Fields[0].FieldName != "token" {
				t.Fatalf("the body does not hold the secret field: %+v", got)
			}
		})
	}
}

// A body that holds no connector is an error, so a write-only value is never dropped silently.
func TestConnectorOfRejectsOtherBodies(t *testing.T) {
	if _, err := connectorOf(&struct{}{}); err == nil {
		t.Fatal("connectorOf accepted a body without a connector")
	}
}

// connectorConfigWith returns a configuration of the connector with a write-only template for
// alerts.body and a write-only field value for token.
func connectorConfigWith(t *testing.T) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	s := connector.Schema()
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	templates := mapOf(t, types.StringType, map[string]attr.Value{"alerts.body": types.StringValue("secret template")})
	if diags := plan.SetAttribute(ctx, path.Root(templatesWoAttr), templates); diags.HasError() {
		t.Fatal(diags)
	}
	values := mapOf(t, types.StringType, map[string]attr.Value{"token": types.StringValue("secret value")})
	if diags := plan.SetAttribute(ctx, path.Root("connector_config").AtName("field_values_wo"), values); diags.HasError() {
		t.Fatal(diags)
	}
	return tfsdk.Config{Schema: s, Raw: plan.Raw}
}

// The write-only values go into a body that is the connector, as into one that wraps it.
func TestWriteOnlyValuesGoIntoABodyThatIsTheConnector(t *testing.T) {
	body := &connectors.Connector{ConfigOverrides: []connectors.EntityTypeConfigOverrides{{EntityType: templateEntityTypes["alerts"]}}}
	if diags := mergeWriteOnlyIntoRequest(context.Background(), connectorConfigWith(t), tfsdk.Plan{}, nil, body); diags.HasError() {
		t.Fatal(diags)
	}
	if f := body.ConfigOverrides[0].Fields; len(f) != 1 || f[0].FieldName != "body" || f[0].Template == nil || *f[0].Template != "secret template" {
		t.Errorf("config overrides = %+v, want the template of body", body.ConfigOverrides)
	}
	if c := body.ConnectorConfig; c == nil || len(c.Fields) != 1 || c.Fields[0].FieldName != "token" {
		t.Errorf("connector config = %+v, want the value of token", c)
	}
}

// Write-only values and a body without a connector are an error, not a silent drop.
func TestWriteOnlyValuesNeedAConnectorBody(t *testing.T) {
	diags := mergeWriteOnlyIntoRequest(context.Background(), connectorConfigWith(t), tfsdk.Plan{}, nil, &struct{}{})
	if !diags.HasError() {
		t.Fatal("a body without a connector dropped the write-only values without an error")
	}
}
