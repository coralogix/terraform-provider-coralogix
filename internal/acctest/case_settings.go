package acctest

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	casesettings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/case_settings_service"
)

const (
	caseSettingsAck      = "CASE_SETTINGS_GENERATED_LIVE_ALLOW_MUTATION"
	caseSettingsAckValue = "I_UNDERSTAND_THIS_USES_A_DISPOSABLE_TEAM"
	// caseSettingsTestNamePrefix starts the name that the generated test gives its configuration
	// (the name line of acceptance.yaml: the run is acc-<8 characters>). It is specific, so that the
	// guard never removes settings that a team named for itself.
	caseSettingsTestNamePrefix = "case-settings-acc-"
)

// RequireDisposableCaseSettingsTeam stops a test that would create the case settings of a team that
// already has them. A team has one configuration: a second create fails, and the delete of the resource
// removes the configuration, so a run against a team that holds real settings would destroy them. The
// test needs the explicit acknowledgement, and a team with no configuration. The configuration that an
// earlier cancelled run left behind is the one exception: its name starts with case-settings-acc-,
// the prefix of the generated test, and the guard removes it. configs is unused: the guard does not depend on the config.
func RequireDisposableCaseSettingsTeam(t *testing.T, _ ...string) {
	t.Helper()
	if os.Getenv(caseSettingsAck) != caseSettingsAckValue {
		t.Fatalf("set %s=%s only when the API key belongs to a disposable team: this test creates the case settings of the team and deletes them", caseSettingsAck, caseSettingsAckValue)
	}
	clients, err := newClientSet()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	service := clients.CaseSettings()
	active, httpResp, err := service.CaseSettingsServiceGetActiveCaseSettings(ctx).Execute()
	if noActiveCaseSettings(httpResp, err) {
		return
	}
	if err != nil {
		status := 0
		if httpResp != nil {
			status = httpResp.StatusCode
		}
		t.Fatalf("preflight read of the case settings failed (HTTP %d): %v; refusing to modify the team", status, err)
	}
	settings := active.GetCaseSettings()
	if !strings.HasPrefix(settings.GetName(), caseSettingsTestNamePrefix) {
		t.Fatalf("preflight found the case settings %q, which this test did not create; refusing to remove them", settings.GetName())
	}
	if _, httpResp, err := service.CaseSettingsServiceDeleteCaseSettings(ctx, settings.GetId()).Execute(); err != nil && (httpResp == nil || httpResp.StatusCode != http.StatusNotFound) {
		t.Fatalf("remove the case settings %q that an earlier run left behind: %v", settings.GetName(), err)
	}
}

// noActiveCaseSettings reports whether the read says that the team has no configuration. A 404 of a
// route that does not exist is an error, not proof that the team has none, so the message must name the
// missing configuration.
func noActiveCaseSettings(httpResp *http.Response, err error) bool {
	if err == nil || httpResp == nil || httpResp.StatusCode != http.StatusNotFound {
		return false
	}
	var apiErr *casesettings.GenericOpenAPIError
	return errors.As(err, &apiErr) && strings.Contains(string(apiErr.Body()), "No active")
}
