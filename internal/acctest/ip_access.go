package acctest

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	ipaccess "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/ip_access_service"
)

const (
	ipAccessAck      = "IP_ACCESS_GENERATED_LIVE_ALLOW_MUTATION"
	ipAccessAckValue = "I_UNDERSTAND_THIS_USES_A_DISPOSABLE_TEAM"
)

// RequireDisposableIpAccessTeam stops a test that would replace the IP access settings of the team,
// unless the settings are safe to overwrite. The resource holds the settings of the whole team, and
// its delete removes them, so a run against a team that has an allowlist would destroy it. The test
// needs the explicit acknowledgement of the handwritten live test, and a team that has no entry in any
// list and keeps support access disabled. configs is unused: the guard does not depend on the config.
func RequireDisposableIpAccessTeam(t *testing.T, _ ...string) {
	t.Helper()
	if os.Getenv(ipAccessAck) != ipAccessAckValue {
		t.Fatalf("set %s=%s only when the API key belongs to a disposable team: this test replaces the IP access settings of the team and deletes them", ipAccessAck, ipAccessAckValue)
	}
	clients, err := newClientSet()
	if err != nil {
		t.Fatal(err)
	}
	out, httpResp, err := clients.IpAccess().IpAccessServiceGetCompanyIpAccessSettings(context.Background()).Execute()
	if err != nil {
		status := 0
		if httpResp != nil {
			status = httpResp.StatusCode
		}
		t.Fatalf("preflight read of the IP access settings failed (HTTP %d): %v; refusing to modify the team", status, err)
	}
	settings := out.GetSettings()
	inUse, err := ipAccessSettingsInUse(settings)
	if err != nil {
		t.Fatalf("preflight check of the IP access settings failed: %v; refusing to modify the team", err)
	}
	if len(inUse) != 0 {
		t.Fatalf("preflight found IP access settings in use (%s); refusing to overwrite the settings of this team", strings.Join(inUse, ", "))
	}
}

// ipAccessSettingsInUse returns the sorted API names of the settings that a test would destroy: a
// list or map that has an entry, a switch that is on, and support access that is not disabled. It
// reads the JSON form, so a setting that the API adds later needs no change here.
func ipAccessSettingsInUse(settings ipaccess.CompanyIpAccessSettings) ([]string, error) {
	raw, err := json.Marshal(settings)
	if err != nil {
		return nil, err
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	var inUse []string
	if settings.GetEnableCoralogixCustomerSupportAccess() != ipaccess.CORALOGIXCUSTOMERSUPPORTACCESS_CORALOGIX_CUSTOMER_SUPPORT_ACCESS_DISABLED {
		inUse = append(inUse, "enableCoralogixCustomerSupportAccess")
	}
	for name, value := range fields {
		switch v := value.(type) {
		case []any:
			if len(v) != 0 {
				inUse = append(inUse, name)
			}
		case map[string]any:
			if len(v) != 0 {
				inUse = append(inUse, name)
			}
		case bool:
			if v {
				inUse = append(inUse, name)
			}
		}
	}
	slices.Sort(inUse)
	return inUse, nil
}
