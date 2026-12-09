// Copyright 2024 Coralogix Ltd.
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

package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var (
	archiveMetricsResourceName = "coralogix_archive_metrics.test"
	archiveMetricsBucket       = os.Getenv("ARCHIVE_METRICS_BUCKET")
)

func TestAccCoralogixResourceResourceArchiveMetrics(t *testing.T) {
	if archiveMetricsBucket == "" {
		t.Skip("ARCHIVE_METRICS_BUCKET must be set for this acceptance test")
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccArchiveMetricsPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckArchiveMetricsDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCoralogixResourceArchiveMetrics(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(archiveMetricsResourceName, "s3.region", "eu-north-1"),
					resource.TestCheckResourceAttr(archiveMetricsResourceName, "s3.bucket", archiveMetricsBucket),
				),
			},
			// The pre-check disables the archive, so the switch runs both ways. The last step
			// leaves it enabled.
			{
				Config: testAccCoralogixResourceArchiveMetricsDisabled(false),
				Check:  resource.TestCheckResourceAttr(archiveMetricsResourceName, "disabled", "false"),
			},
			{
				Config: testAccCoralogixResourceArchiveMetricsDisabled(true),
				Check:  resource.TestCheckResourceAttr(archiveMetricsResourceName, "disabled", "true"),
			},
			{
				Config: testAccCoralogixResourceArchiveMetricsDisabled(false),
				Check:  resource.TestCheckResourceAttr(archiveMetricsResourceName, "disabled", "false"),
			},
			{
				ResourceName:      archiveMetricsResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCoralogixResourceArchiveMetrics() string {
	return fmt.Sprintf(`resource "coralogix_archive_metrics" "test" {
  s3 = {
    region = "eu-north-1"
    bucket = %q
  }
}
`, archiveMetricsBucket)
}

func testAccCoralogixResourceArchiveMetricsDisabled(disabled bool) string {
	return fmt.Sprintf(`resource "coralogix_archive_metrics" "test" {
  s3 = {
    region = "eu-north-1"
    bucket = %q
  }
  disabled = %t
}
`, archiveMetricsBucket, disabled)
}
