package acctest

import (
	"encoding/json"
	"slices"
	"testing"

	ipaccess "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/ip_access_service"
)

func TestIpAccessSettingsInUse(t *testing.T) {
	const off = `"id":"1","enableCoralogixCustomerSupportAccess":"CORALOGIX_CUSTOMER_SUPPORT_ACCESS_DISABLED"`
	for name, tc := range map[string]struct {
		body string
		want []string
	}{
		"empty team":               {`{` + off + `,"ipAccess":{},"vpcEndpointAccess":[]}`, nil},
		"IP entry":                 {`{` + off + `,"ipAccess":{"a":{"ipRange":"198.51.100.0/24"}}}`, []string{"ipAccess"}},
		"VPC entry":                {`{` + off + `,"vpcEndpointAccess":[{"vpcEndpointId":"vpce-1","scopes":["IP_ACCESS_SCOPE_TEAM_API_KEY"]}]}`, []string{"vpcEndpointAccess"}},
		"support access":           {`{"enableCoralogixCustomerSupportAccess":"CORALOGIX_CUSTOMER_SUPPORT_ACCESS_ENABLED"}`, []string{"enableCoralogixCustomerSupportAccess"}},
		"support access is absent": {`{}`, []string{"enableCoralogixCustomerSupportAccess"}},
		"later list and switch":    {`{` + off + `,"laterList":[{"a":1}],"laterSwitch":true}`, []string{"laterList", "laterSwitch"}},
		"later settings unused":    {`{` + off + `,"laterList":[],"laterSwitch":false}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			var settings ipaccess.CompanyIpAccessSettings
			if err := json.Unmarshal([]byte(tc.body), &settings); err != nil {
				t.Fatal(err)
			}
			got, err := ipAccessSettingsInUse(settings)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("in use = %v, want %v", got, tc.want)
			}
		})
	}
}
