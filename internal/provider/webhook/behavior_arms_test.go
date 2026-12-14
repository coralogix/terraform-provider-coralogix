package webhook

import (
	"reflect"
	"testing"

	webhooks "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/outgoing_webhooks_service"
	generatedwebhook "github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/webhook"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type fakeNewArm struct{}

type fakeInputData struct {
	Name           string
	Slack          *fakeNewArm
	NewThing       *fakeNewArm
	OtherThing     map[string]interface{}
	Type           *webhooks.WebhookType
	Url            *string
	GenericWebhook *fakeNewArm
}

func TestWebhookTypeOfArmDerivesNewArm(t *testing.T) {
	released := map[string]webhooks.WebhookType{"Slack": webhooks.WEBHOOKTYPE_SLACK}
	known := []webhooks.WebhookType{webhooks.WEBHOOKTYPE_SLACK, "NEW_THING"}
	cases := map[string]struct {
		data fakeInputData
		want webhooks.WebhookType
	}{
		"released arm":                   {fakeInputData{Slack: &fakeNewArm{}}, webhooks.WEBHOOKTYPE_SLACK},
		"new arm with an SDK type":       {fakeInputData{NewThing: &fakeNewArm{}}, "NEW_THING"},
		"new arm without an SDK type":    {fakeInputData{OtherThing: map[string]interface{}{"a": 1}}, ""},
		"no arm":                         {fakeInputData{}, ""},
		"GenericWebhook is not released": {fakeInputData{GenericWebhook: &fakeNewArm{}}, ""},
	}
	for name, tc := range cases {
		if got := webhookTypeOfArm(&tc.data, released, known); got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

func TestReleasedWebhookTypeKeepsReleasedArms(t *testing.T) {
	events := &webhooks.AwsEventBridgeConfig{}
	if got := releasedWebhookType(&webhooks.OutgoingWebhookInputData{AwsEventBridge: events}); got != webhooks.WEBHOOKTYPE_AWS_EVENT_BRIDGE {
		t.Errorf("got %q", got)
	}
	if got := releasedWebhookType(&webhooks.OutgoingWebhookInputData{MicrosoftTeams: map[string]interface{}{}}); got != "" {
		t.Errorf("microsoft_teams must send no type, got %q", got)
	}
}

type fakeArmWithURL struct {
	Url          types.String
	UrlWo        types.String
	UrlWoVersion types.Int64
}

type fakeModel struct {
	Name types.String
	Fake *fakeArmWithURL
}

func TestWebhookModelArmsFindsNewArmURL(t *testing.T) {
	model := &fakeModel{Fake: &fakeArmWithURL{Url: types.StringValue("u")}}
	arms := webhookModelArms(reflect.ValueOf(model))
	if len(arms) != 1 {
		t.Fatalf("got %d arms", len(arms))
	}
	field, ok := webhookArmField(arms[0], "Url")
	if !ok {
		t.Fatal("Url field not found")
	}
	field.Set(reflect.ValueOf(types.StringValue("v")))
	if model.Fake.Url.ValueString() != "v" {
		t.Errorf("Url was not set on the arm: %v", model.Fake.Url)
	}
}

func TestWebhookWriteURLRealArms(t *testing.T) {
	model := &generatedwebhook.OutgoingWebhookModel{Jira: &generatedwebhook.JiraConfigModel{Url: types.StringValue("plain")}}
	data := &webhooks.OutgoingWebhookInputData{}
	webhookWriteURL(model, data)
	if data.Url == nil || *data.Url != "plain" {
		t.Fatalf("got %v", data.Url)
	}
	model = &generatedwebhook.OutgoingWebhookModel{Slack: &generatedwebhook.SlackConfigModel{Url: types.StringValue("plain"), UrlWo: types.StringValue("secret")}}
	data = &webhooks.OutgoingWebhookInputData{}
	webhookWriteURL(model, data)
	if data.Url == nil || *data.Url != "secret" {
		t.Fatalf("write-only URL must win, got %v", data.Url)
	}
}

func TestWebhookStripWriteOnlyURLsRealArms(t *testing.T) {
	current := &generatedwebhook.OutgoingWebhookModel{Demisto: &generatedwebhook.DemistoConfigModel{Url: types.StringValue("x")}}
	previous := &generatedwebhook.OutgoingWebhookModel{Demisto: &generatedwebhook.DemistoConfigModel{UrlWoVersion: types.Int64Value(3)}}
	webhookStripWriteOnlyURLs(current, previous)
	if !current.Demisto.Url.IsNull() || current.Demisto.UrlWoVersion.ValueInt64() != 3 {
		t.Errorf("got %v %v", current.Demisto.Url, current.Demisto.UrlWoVersion)
	}
}
