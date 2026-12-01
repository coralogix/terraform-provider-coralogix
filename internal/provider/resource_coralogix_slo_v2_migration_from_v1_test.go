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
	"context"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	cxsdk "github.com/coralogix/coralogix-management-sdk/go"
	"github.com/coralogix/terraform-provider-coralogix/internal/clientset"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// These tests check the migration of `coralogix_slo` (the deprecated APM Service SLO, gRPC) to
// `coralogix_slo_v2`. They back docs/guides/slo-migration-guide.md.
//
// Every test reads the same way: PASS is good for the customer, FAIL is bad.
//
// A "works" test applies a v1 resource and its v2 mirror in one configuration. A second plan must be
// empty, and the v2 resource must import.
//
// A "gap" test does the same for an input that v1 accepts and that v2 rejects today. It FAILS until
// the API accepts the input, so a red test shows an open gap. It always runs. When a gap test
// passes, the gap is closed: update the guide.
//
// Environment:
//   - CORALOGIX_SLO_V2_APM_SERVICE: an APM Service Catalog service (required, as in the v2 tests).
//   - CORALOGIX_SLO_MIGRATION_LATENCY_SERVICE: a service with span traffic. Latency tests skip without it.
//   - CORALOGIX_SLO_MIGRATION_LATENCY_MS: a latency threshold in ms that is valid for that service.
//     On span metrics it must be a bucket bound of the service. Default: 100.
//   - CORALOGIX_SLO_MIGRATION_FILTER_KEY: the filter key. On an E2M account it must be a label of the
//     service catalog span duration metric. Span metrics accepts any key. Default: tfmigration_label.
const (
	sloMigrationLatencyServiceEnvVar = "CORALOGIX_SLO_MIGRATION_LATENCY_SERVICE"
	sloMigrationLatencyMsEnvVar      = "CORALOGIX_SLO_MIGRATION_LATENCY_MS"
	sloMigrationFilterKeyEnvVar      = "CORALOGIX_SLO_MIGRATION_FILTER_KEY"

	sloMigrationV1Resource = "coralogix_slo.old"
	sloMigrationV2Resource = "coralogix_slo_v2.new"
	sloMigrationAPM        = "sli_definition.request_based.apm"
)

func sloMigrationEnvOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// testAccSLOV1CheckDestroyWithoutProviderMeta reads the legacy SLO with a client built from the
// environment. The SDK provider Meta() is not configured for a framework resource.
func testAccSLOV1CheckDestroyWithoutProviderMeta(s *terraform.State) error {
	client := testAccSLOV1Client()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "coralogix_slo" {
			continue
		}
		resp, err := client.Get(context.TODO(), &cxsdk.GetLegacySloRequest{Id: wrapperspb.String(rs.Primary.ID)})
		if err == nil && resp.GetSlo().GetId().GetValue() == rs.Primary.ID {
			return fmt.Errorf("legacy slo still exists: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccSLOV1Client() *cxsdk.LegacySLOsClient {
	environmentAlias := strings.ToUpper(os.Getenv("CORALOGIX_ENV"))
	grpcURL, sdkEnvironment := terraformEnvironmentAliasToGrpcUrl[environmentAlias], terraformEnvironmentAliasToSdkEnvironment[environmentAlias]
	if domain := os.Getenv("CORALOGIX_DOMAIN"); domain != "" {
		grpcURL, sdkEnvironment = domain, domain
	}
	return clientset.NewClientSet(sdkEnvironment, os.Getenv("CORALOGIX_API_KEY"), grpcURL).LegacySLOs()
}

func testAccSLOMigrationCheckDestroy(s *terraform.State) error {
	if err := testAccSLOV1CheckDestroyWithoutProviderMeta(s); err != nil {
		return err
	}
	return testAccSLOV2CheckDestroy(s)
}

// sloMigrationWorksSteps is the common lifecycle of a mirror: apply, empty second plan, import.
func sloMigrationWorksSteps(config string, check resource.TestCheckFunc) []resource.TestStep {
	return []resource.TestStep{
		{Config: config, Check: check},
		{Config: config, PlanOnly: true},
		{ResourceName: sloMigrationV2Resource, ImportState: true, ImportStateVerify: true},
	}
}

// v1 `type = "error"` -> v2 `request_based.apm.availability`, for every v1 period.
func TestAccCoralogixResourceSLOV2MigrationFromV1Error(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	for _, period := range []string{"7_days", "14_days", "30_days"} {
		t.Run(period, func(t *testing.T) {
			config := testAccSLOMigrationErrorConfig(service, period)
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOMigrationCheckDestroy,
				Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(sloMigrationV1Resource, "period", period),
					resource.TestCheckResourceAttr(sloMigrationV1Resource, "target_percentage", "99"),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "window.slo_time_frame", period),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "target_threshold_percentage", "99"),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "product_type", "apm"),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.services.0", service),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".availability.%", "0"),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "grouping.labels.0", "service_name"),
				)),
			})
		})
	}
}

// v1 `filters` with the four compare types -> v2 `selector.filters` with `match_operator`.
func TestAccCoralogixResourceSLOV2MigrationFromV1Filters(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	key := sloMigrationEnvOr(sloMigrationFilterKeyEnvVar, "tfmigration_label")
	config := testAccSLOMigrationFiltersConfig(service, key)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOMigrationCheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(sloMigrationV1Resource, "filters.#", "4"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.#", "4"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.0.key", key+"_is"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.0.match_operator", "is"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.0.values.#", "2"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.1.match_operator", "starts_with"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.2.match_operator", "ends_with"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.3.match_operator", "includes"),
		)),
	})
}

// v1 latency with `greater` -> v2 `request_based.apm.latency`. v1 `threshold_microseconds` divided
// by 1000 is v2 `threshold_ms`. This test applies only the v2 side: a v1 latency SLO cannot be
// created on every tenant.
func TestAccCoralogixResourceSLOV2MigrationFromV1Latency(t *testing.T) {
	service := os.Getenv(sloMigrationLatencyServiceEnvVar)
	if service == "" {
		t.Skipf("%s is not set", sloMigrationLatencyServiceEnvVar)
	}
	ms := sloMigrationEnvOr(sloMigrationLatencyMsEnvVar, "100")
	config := testAccSLOMigrationLatencyConfig(service, ms)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".latency.threshold_ms", ms),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.services.0", service),
			resource.TestCheckNoResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".availability"),
		)),
	})
}

// v1 latency and its v2 mirror side by side. PASS means a customer can keep a latency SLO in v1
// and create the mirror in v2. Today v1 cannot create a latency SLO on a span-metrics account: it
// answers every `greater` request with an internal error. So this test FAILS there, on the v1 side.
func TestAccCoralogixResourceSLOV2MigrationFromV1LatencyPair(t *testing.T) {
	service := os.Getenv(sloMigrationLatencyServiceEnvVar)
	if service == "" {
		t.Skipf("%s is not set", sloMigrationLatencyServiceEnvVar)
	}
	ms := sloMigrationEnvOr(sloMigrationLatencyMsEnvVar, "100")
	thresholdMs, err := strconv.ParseFloat(ms, 64)
	if err != nil {
		t.Fatalf("%s is not a number: %v", sloMigrationLatencyMsEnvVar, err)
	}
	microseconds := strconv.FormatInt(int64(math.Round(thresholdMs*1000)), 10)
	config := testAccSLOMigrationLatencyPairConfig(service, microseconds, ms)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOMigrationCheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(sloMigrationV1Resource, "threshold_microseconds", microseconds),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".latency.threshold_ms", ms),
		)),
	})
}

// v2 needs no `product_type` for an APM SLO built from `sli_definition`: the API sets `apm`.
func TestAccCoralogixResourceSLOV2MigrationFromV1WithoutProductType(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	config := strings.Replace(testAccSLOMigrationErrorConfig(service, "7_days"), `product_type                = "apm"`, "", 1)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOMigrationCheckDestroy,
		Steps: sloMigrationWorksSteps(config,
			resource.TestCheckResourceAttr(sloMigrationV2Resource, "product_type", "apm")),
	})
}

// The usual targets in the Coralogix docs. v1 `target_percentage` is an integer, so the v1 side has
// only whole numbers. A v2 target with decimals (99.9, 99.99) has no v1 equivalent: it is a new option.
func TestAccCoralogixResourceSLOV2MigrationFromV1Targets(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	for _, target := range []string{"90", "95", "99"} {
		t.Run(target, func(t *testing.T) {
			config := testAccSLOMigrationPairConfig(sloMigrationPair{service: service, target: target})
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOMigrationCheckDestroy,
				Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(sloMigrationV1Resource, "target_percentage", target),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "target_threshold_percentage", target),
				)),
			})
		})
	}
}

// Targets with decimals exist only in v2. The docs name 99.9 and 99.99. The value must survive the
// round trip: the API stores a 32-bit float, so a value that drifts shows as a plan diff.
func TestAccCoralogixResourceSLOV2MigrationFromV1DecimalTargets(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	for _, target := range []string{"99.5", "99.9", "99.95", "99.99"} {
		t.Run(target, func(t *testing.T) {
			config := testAccSLOMigrationV2OnlyConfig(service, target, "28_days")
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOV2CheckDestroy,
				Steps: sloMigrationWorksSteps(config,
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "target_threshold_percentage", target)),
			})
		})
	}
}

// Time frames that v1 does not have. The docs recommend 28 days for reporting. v1 has only 7, 14 and 30.
func TestAccCoralogixResourceSLOV2MigrationFromV1NewTimeFrames(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	for _, window := range []string{"1_day", "21_days", "28_days"} {
		t.Run(window, func(t *testing.T) {
			config := testAccSLOMigrationV2OnlyConfig(service, "99", window)
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOV2CheckDestroy,
				Steps: sloMigrationWorksSteps(config,
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "window.slo_time_frame", window)),
			})
		})
	}
}

// The filters of the guide, with the keys the docs and the guide use. A filter key of a span-metrics
// account is not checked by the API, so this proves the shape, not the meaning.
func TestAccCoralogixResourceSLOV2MigrationFromV1GuideFilters(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	config := fmt.Sprintf(`
resource "coralogix_slo" "old" {
  name              = "tf_migration_old_guide_filters"
  description       = "Legacy SLO of the v1 to v2 migration test"
  service_name      = %[1]q
  type              = "error"
  target_percentage = 99
  period            = "30_days"
  filters = [
    { field = "operationname", compare_type = "starts_with", field_values = ["GET /api"] },
    { field = "env", compare_type = "is", field_values = ["prod", "staging"] },
  ]
}

resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_guide_filters"
  description                 = "Mirror of the legacy SLO"
  target_threshold_percentage = 99
  sli_definition = {
    request_based = {
      apm = {
        selector = {
          services = [%[1]q]
          filters = [
            { key = "operationname", match_operator = "starts_with", values = ["GET /api"] },
            { key = "env", match_operator = "is", values = ["prod", "staging"] },
          ]
        }
        availability = {}
      }
    }
  }
  window = { slo_time_frame = "30_days" }
}
`, service)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOMigrationCheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(sloMigrationV1Resource, "filters.#", "2"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.#", "2"),
		)),
	})
}

// The error SLO of the guide. v1 counts only server and consumer spans, and v2 availability counts
// every span kind, so the guide adds the span kind filter. The key and values are for span metrics.
func TestAccCoralogixResourceSLOV2MigrationFromV1GuideErrorSpanKind(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	config := fmt.Sprintf(`
resource "coralogix_slo" "old" {
  name              = "tf_migration_old_guide_span_kind"
  description       = "Legacy SLO of the v1 to v2 migration test"
  service_name      = %[1]q
  type              = "error"
  target_percentage = 99
  period            = "30_days"
}

resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_guide_span_kind"
  description                 = "Mirror of the legacy SLO"
  target_threshold_percentage = 99
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector = {
          services = [%[1]q]
          filters = [
            { key = "span_kind", match_operator = "is", values = ["SPAN_KIND_SERVER", "SPAN_KIND_CONSUMER"] },
          ]
        }
        availability = {}
      }
    }
  }
  window = { slo_time_frame = "30_days" }
}
`, service)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOMigrationCheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.0.key", "span_kind"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.0.values.#", "2"),
		)),
	})
}

// The usual latency thresholds of the docs (200 ms, 500 ms, 1 s). v2 only: v1 latency cannot be
// created on every tenant. On span metrics a threshold must be a bucket bound of the service.
// CORALOGIX_SLO_MIGRATION_LATENCY_MS_LIST overrides the list, comma separated.
func TestAccCoralogixResourceSLOV2MigrationFromV1LatencyThresholds(t *testing.T) {
	service := os.Getenv(sloMigrationLatencyServiceEnvVar)
	if service == "" {
		t.Skipf("%s is not set", sloMigrationLatencyServiceEnvVar)
	}
	for _, ms := range strings.Split(sloMigrationEnvOr("CORALOGIX_SLO_MIGRATION_LATENCY_MS_LIST", "200,500,1000"), ",") {
		t.Run(ms+"ms", func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOV2CheckDestroy,
				Steps: sloMigrationWorksSteps(testAccSLOMigrationLatencyConfig(service, ms),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".latency.threshold_ms", ms)),
			})
		})
	}
}

// Window-based latency is the other latency type of v2. v1 cannot express it (no window, no average
// or percentile), so it is not a migration target. The docs' worked example is a P95 over 5-minute
// windows. The test proves that both aggregations apply, plan clean and import. v2 only.
func TestAccCoralogixResourceSLOV2MigrationFromV1WindowBasedLatency(t *testing.T) {
	service := os.Getenv(sloMigrationLatencyServiceEnvVar)
	if service == "" {
		t.Skipf("%s is not set", sloMigrationLatencyServiceEnvVar)
	}
	cases := []struct {
		name, aggregation, window string
	}{
		{"p95 over 5 minutes", `quantile = { percentile = 0.95 }`, "5_minutes"},
		{"average over 1 minute", `average = {}`, "1_minute"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := fmt.Sprintf(`
resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_window_latency"
  description                 = "Window-based latency SLO of the v1 to v2 migration test"
  target_threshold_percentage = 99
  sli_definition = {
    window_based = {
      apm = {
        selector = { services = [%[1]q] }
        latency = {
          %[2]s
          threshold_ms = 1500
        }
      }
      window = %[3]q
    }
  }
  window = { slo_time_frame = "28_days" }
}
`, service, tc.aggregation, tc.window)
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOV2CheckDestroy,
				Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "sli_definition.window_based.window", tc.window),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "sli_definition.window_based.apm.latency.threshold_ms", "1500"),
				)),
			})
		})
	}
}

// A service usually has an error SLO and a latency SLO side by side.
func TestAccCoralogixResourceSLOV2MigrationFromV1ErrorAndLatencyTogether(t *testing.T) {
	service := os.Getenv(sloMigrationLatencyServiceEnvVar)
	if service == "" {
		t.Skipf("%s is not set", sloMigrationLatencyServiceEnvVar)
	}
	ms := sloMigrationEnvOr(sloMigrationLatencyMsEnvVar, "100")
	config := testAccSLOMigrationV2OnlyConfig(service, "99", "7_days") + fmt.Sprintf(`
resource "coralogix_slo_v2" "latency" {
  name                        = "tf_migration_new_together_latency"
  target_threshold_percentage = 95
  sli_definition = {
    request_based = {
      apm = {
        selector = { services = [%q] }
        latency  = { threshold_ms = %s }
      }
    }
  }
  window = { slo_time_frame = "7_days" }
}
`, service, ms)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrSet(sloMigrationV2Resource, "id"),
			resource.TestCheckResourceAttrSet("coralogix_slo_v2.latency", "id"),
		)),
	})
}

// The roll-out of the guide: v1 and the v2 mirror exist with the SAME name, then the v1 block is
// removed. The v2 SLO must keep its ID and the plan must stay empty.
func TestAccCoralogixResourceSLOV2MigrationFromV1Rollout(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	var v2ID string
	remember := func(s *terraform.State) error {
		v2ID = s.RootModule().Resources[sloMigrationV2Resource].Primary.ID
		return nil
	}
	sameID := func(s *terraform.State) error {
		if got := s.RootModule().Resources[sloMigrationV2Resource].Primary.ID; got != v2ID {
			return fmt.Errorf("v2 SLO id changed from %s to %s", v2ID, got)
		}
		return nil
	}
	both := testAccSLOMigrationRolloutConfig(service, true)
	v2Only := testAccSLOMigrationRolloutConfig(service, false)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOMigrationCheckDestroy,
		Steps: []resource.TestStep{
			{Config: both, Check: remember},
			{Config: both, PlanOnly: true},
			{Config: v2Only, Check: sameID},
			{Config: v2Only, PlanOnly: true},
		},
	})
}

// Day-two changes of the v2 SLO: target, time frame, filters and description change in place. The ID
// stays the same.
func TestAccCoralogixResourceSLOV2MigrationFromV1UpdateInPlace(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	var id string
	remember := func(s *terraform.State) error {
		id = s.RootModule().Resources[sloMigrationV2Resource].Primary.ID
		return nil
	}
	sameID := func(s *terraform.State) error {
		if got := s.RootModule().Resources[sloMigrationV2Resource].Primary.ID; got != id {
			return fmt.Errorf("SLO id changed from %s to %s", id, got)
		}
		return nil
	}
	first := testAccSLOMigrationV2OnlyConfig(service, "99", "7_days")
	second := testAccSLOMigrationV2OnlyConfig(service, "99.9", "28_days")
	third := testAccSLOMigrationPairV2OnlyWithFilter(service)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: []resource.TestStep{
			{Config: first, Check: remember},
			{Config: second, Check: resource.ComposeAggregateTestCheckFunc(
				sameID,
				resource.TestCheckResourceAttr(sloMigrationV2Resource, "target_threshold_percentage", "99.9"),
				resource.TestCheckResourceAttr(sloMigrationV2Resource, "window.slo_time_frame", "28_days"),
			)},
			{Config: second, PlanOnly: true},
			{Config: third, Check: resource.ComposeAggregateTestCheckFunc(
				sameID,
				resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.#", "1"),
			)},
			{Config: first, Check: resource.ComposeAggregateTestCheckFunc(
				sameID,
				resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.#", "0"),
			)},
			{Config: first, PlanOnly: true},
		},
	})
}

// The data source swap: `data.coralogix_slo` -> `data.coralogix_slo_v2`. Both read the same kind of SLO.
func TestAccCoralogixResourceSLOV2MigrationFromV1DataSource(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	config := testAccSLOMigrationErrorConfig(service, "7_days") + `
data "coralogix_slo" "old" {
  id = coralogix_slo.old.id
}

data "coralogix_slo_v2" "new" {
  id = coralogix_slo_v2.new.id
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOMigrationCheckDestroy,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.coralogix_slo.old", "target_percentage", "99"),
				resource.TestCheckResourceAttr("data.coralogix_slo.old", "period", "7_days"),
				resource.TestCheckResourceAttr("data.coralogix_slo_v2.new", "target_threshold_percentage", "99"),
				resource.TestCheckResourceAttr("data.coralogix_slo_v2.new", "window.slo_time_frame", "7_days"),
				resource.TestCheckResourceAttr("data.coralogix_slo_v2.new", sloMigrationAPM+".selector.services.0", service),
			),
		}},
	})
}

// v1 accepts a service that is not in the catalog: the SLO can never get data. That is a bug of v1,
// not a gap. v2 must reject it. PASS means v2 rejects the SLO and names the reason.
func TestAccCoralogixResourceSLOV2MigrationFromV1UnknownServiceIsRejected(t *testing.T) {
	config := testAccSLOMigrationV2OnlyConfig("tfmigration_no_such_service", "99", "7_days")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: []resource.TestStep{{
			Config:      config,
			ExpectError: regexp.MustCompile(`not found in catalog`),
		}},
	})
}

// Gaps: inputs that v1 accepts and that v2 rejects today. Each case is a v1 resource and its v2
// mirror. PASS means the customer can migrate the SLO. These tests fail until the API closes the gap.
func TestAccCoralogixResourceSLOV2MigrationFromV1Gaps(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	cases := []struct {
		name  string
		pair  sloMigrationPair
		cause string
	}{
		{"target 100 percent", sloMigrationPair{service: service, target: "100"}, "v2 answers a target of 100 with a 500"},
		{"25 filters", sloMigrationPair{service: service, target: "99", filters: 25}, "v2 allows at most 20 filters"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("gap: %s", tc.cause)
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOMigrationCheckDestroy,
				Steps: sloMigrationWorksSteps(testAccSLOMigrationPairConfig(tc.pair),
					resource.TestCheckResourceAttrSet(sloMigrationV2Resource, "id")),
			})
		})
	}
}

func testAccSLOMigrationErrorConfig(service, period string) string {
	return fmt.Sprintf(`
resource "coralogix_slo" "old" {
  name              = "tf_migration_old_error_%[2]s"
  description       = "Legacy SLO of the v1 to v2 migration test"
  service_name      = %[1]q
  type              = "error"
  target_percentage = 99
  period            = %[2]q
}

resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_error_%[2]s"
  description                 = "Mirror of the legacy SLO"
  target_threshold_percentage = 99
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector     = { services = [%[1]q] }
        availability = {}
      }
    }
  }
  window = {
    slo_time_frame = %[2]q
  }
}
`, service, period)
}

func testAccSLOMigrationFiltersConfig(service, key string) string {
	return fmt.Sprintf(`
resource "coralogix_slo" "old" {
  name              = "tf_migration_old_filters"
  description       = "Legacy SLO of the v1 to v2 migration test"
  service_name      = %[1]q
  type              = "error"
  target_percentage = 99
  period            = "7_days"
  filters = [
    { field = "%[2]s_is", compare_type = "is", field_values = ["a", "b"] },
    { field = "%[2]s_starts", compare_type = "starts_with", field_values = ["x"] },
    { field = "%[2]s_ends", compare_type = "ends_with", field_values = ["y"] },
    { field = "%[2]s_includes", compare_type = "includes", field_values = ["z"] },
  ]
}

resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_filters"
  description                 = "Mirror of the legacy SLO"
  target_threshold_percentage = 99
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector = {
          services = [%[1]q]
          filters = [
            { key = "%[2]s_is", values = ["a", "b"], match_operator = "is" },
            { key = "%[2]s_starts", values = ["x"], match_operator = "starts_with" },
            { key = "%[2]s_ends", values = ["y"], match_operator = "ends_with" },
            { key = "%[2]s_includes", values = ["z"], match_operator = "includes" },
          ]
        }
        availability = {}
      }
    }
  }
  window = {
    slo_time_frame = "7_days"
  }
}
`, service, key)
}

func testAccSLOMigrationLatencyConfig(service, thresholdMs string) string {
	return fmt.Sprintf(`
resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_latency"
  description                 = "Mirror of a legacy latency SLO"
  target_threshold_percentage = 99
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector = { services = [%[1]q] }
        latency  = { threshold_ms = %[2]s }
      }
    }
  }
  window = {
    slo_time_frame = "7_days"
  }
}
`, service, thresholdMs)
}

func testAccSLOMigrationLatencyPairConfig(service, microseconds, thresholdMs string) string {
	return fmt.Sprintf(`
resource "coralogix_slo" "old" {
  name                   = "tf_migration_old_latency"
  description            = "Legacy SLO of the v1 to v2 migration test"
  service_name           = %[1]q
  type                   = "latency"
  threshold_microseconds = %[2]s
  threshold_symbol_type  = "greater"
  target_percentage      = 99
  period                 = "7_days"
}

resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_latency_pair"
  description                 = "Mirror of the legacy latency SLO"
  target_threshold_percentage = 99
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector = { services = [%[1]q] }
        latency  = { threshold_ms = %[3]s }
      }
    }
  }
  window = {
    slo_time_frame = "7_days"
  }
}
`, service, microseconds, thresholdMs)
}

// sloMigrationPair describes an error SLO in v1 and its v2 mirror.
type sloMigrationPair struct {
	service string
	target  string
	filters int
}

func testAccSLOMigrationPairConfig(p sloMigrationPair) string {
	var v1Filters, v2Filters []string
	for i := 0; i < p.filters; i++ {
		v1Filters = append(v1Filters, fmt.Sprintf(`{ field = "tfmigration_key_%d", compare_type = "is", field_values = ["a"] }`, i))
		v2Filters = append(v2Filters, fmt.Sprintf(`{ key = "tfmigration_key_%d", values = ["a"], match_operator = "is" }`, i))
	}
	v1FiltersHCL, v2FiltersHCL := "", ""
	if p.filters > 0 {
		v1FiltersHCL = "filters = [\n" + strings.Join(v1Filters, ",\n") + ",\n]"
		v2FiltersHCL = "filters = [\n" + strings.Join(v2Filters, ",\n") + ",\n]"
	}
	return fmt.Sprintf(`
resource "coralogix_slo" "old" {
  name              = "tf_migration_old_gap"
  description       = "Legacy SLO of the v1 to v2 migration test"
  service_name      = %[1]q
  type              = "error"
  target_percentage = %[2]s
  period            = "7_days"
  %[3]s
}

resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_gap"
  description                 = "Mirror of the legacy SLO"
  target_threshold_percentage = %[2]s
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector = {
          services = [%[1]q]
          %[4]s
        }
        availability = {}
      }
    }
  }
  window = {
    slo_time_frame = "7_days"
  }
}
`, p.service, p.target, v1FiltersHCL, v2FiltersHCL)
}

// testAccSLOMigrationV2OnlyConfig is an error SLO of v2 without a v1 side.
func testAccSLOMigrationV2OnlyConfig(service, target, window string) string {
	return fmt.Sprintf(`
resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_v2_only"
  description                 = "SLO of the v1 to v2 migration test"
  target_threshold_percentage = %[2]s
  sli_definition = {
    request_based = {
      apm = {
        selector     = { services = [%[1]q] }
        availability = {}
      }
    }
  }
  window = { slo_time_frame = %[3]q }
}
`, service, target, window)
}

// testAccSLOMigrationPairV2OnlyWithFilter is the SLO of testAccSLOMigrationV2OnlyConfig with one
// filter, a new description, a target of 99.9 and a window of 28 days.
func testAccSLOMigrationPairV2OnlyWithFilter(service string) string {
	return fmt.Sprintf(`
resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_new_v2_only"
  description                 = "Changed description"
  target_threshold_percentage = 99.9
  sli_definition = {
    request_based = {
      apm = {
        selector = {
          services = [%[1]q]
          filters  = [{ key = "operationname", match_operator = "starts_with", values = ["GET /api"] }]
        }
        availability = {}
      }
    }
  }
  window = { slo_time_frame = "28_days" }
}
`, service)
}

// testAccSLOMigrationRolloutConfig has the v2 mirror and, when withV1 is set, the v1 SLO. Both have
// the same name, as the guide allows.
func testAccSLOMigrationRolloutConfig(service string, withV1 bool) string {
	v1 := ""
	if withV1 {
		v1 = fmt.Sprintf(`
resource "coralogix_slo" "old" {
  name              = "tf_migration_rollout"
  description       = "Legacy SLO of the v1 to v2 migration test"
  service_name      = %q
  type              = "error"
  target_percentage = 99
  period            = "7_days"
}
`, service)
	}
	return v1 + fmt.Sprintf(`
resource "coralogix_slo_v2" "new" {
  name                        = "tf_migration_rollout"
  description                 = "Mirror of the legacy SLO"
  target_threshold_percentage = 99
  sli_definition = {
    request_based = {
      apm = {
        selector     = { services = [%q] }
        availability = {}
      }
    }
  }
  window = { slo_time_frame = "7_days" }
}
`, service)
}

// sloMigrationV2 describes an error SLO of v2 for the tests below. It has no v1 side.
type sloMigrationV2 struct {
	name        string
	description string // the whole `description = ...` line, or empty
	filters     string // the whole `filters = [...]` attribute, or empty
	window      string
}

func (c sloMigrationV2) config(service, resourceName string) string {
	window := c.window
	if window == "" {
		window = "7_days"
	}
	return fmt.Sprintf(`
resource "coralogix_slo_v2" %[1]q {
  name = %[2]q
  %[3]s
  target_threshold_percentage = 99
  sli_definition = {
    request_based = {
      apm = {
        selector = {
          services = [%[4]q]
          %[5]s
        }
        availability = {}
      }
    }
  }
  window = { slo_time_frame = %[6]q }
}
`, resourceName, c.name, c.description, service, c.filters, window)
}

// v2 allows at most 20 filters and 50 values per filter. The limit itself must work.
func TestAccCoralogixResourceSLOV2MigrationFromV1TwentyFilters(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	var filters []string
	for i := 0; i < 20; i++ {
		values := `"a"`
		if i == 0 {
			var many []string
			for v := 0; v < 50; v++ {
				many = append(many, fmt.Sprintf("%q", fmt.Sprintf("value_%d", v)))
			}
			values = strings.Join(many, ", ")
		}
		filters = append(filters, fmt.Sprintf(`{ key = "tfmigration_key_%d", values = [%s], match_operator = "is" }`, i, values))
	}
	config := sloMigrationV2{
		name:    "tf_migration_twenty_filters",
		filters: "filters = [\n" + strings.Join(filters, ",\n") + ",\n]",
	}.config(service, "new")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.#", "20"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.0.values.#", "50"),
		)),
	})
}

// v1 names allow only letters, digits, `_` and `:`. v2 allows more, and two SLOs can share a name.
func TestAccCoralogixResourceSLOV2MigrationFromV1Names(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	for _, name := range []string{"tf migration name with spaces", "tf-migration-name-with-hyphens", "tf migration ünïcode name"} {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccSLOV2CheckDestroy,
				Steps: sloMigrationWorksSteps(sloMigrationV2{name: name}.config(service, "new"),
					resource.TestCheckResourceAttr(sloMigrationV2Resource, "name", name)),
			})
		})
	}

	t.Run("two SLOs with the same name", func(t *testing.T) {
		config := sloMigrationV2{name: "tf_migration_same_name"}.config(service, "new") +
			sloMigrationV2{name: "tf_migration_same_name"}.config(service, "second")
		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			CheckDestroy:             testAccSLOV2CheckDestroy,
			Steps: []resource.TestStep{
				{Config: config, Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(sloMigrationV2Resource, "id"),
					resource.TestCheckResourceAttrSet("coralogix_slo_v2.second", "id"),
				)},
				{Config: config, PlanOnly: true},
			},
		})
	})
}

// `calendar_month` is a time frame that only v2 has.
func TestAccCoralogixResourceSLOV2MigrationFromV1CalendarMonth(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: sloMigrationWorksSteps(
			sloMigrationV2{name: "tf_migration_calendar_month", window: "calendar_month"}.config(service, "new"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, "window.slo_time_frame", "calendar_month")),
	})
}

// A customer changes an error SLO into a latency SLO and back. The ID must stay the same.
func TestAccCoralogixResourceSLOV2MigrationFromV1ChangeSLIType(t *testing.T) {
	service := os.Getenv(sloMigrationLatencyServiceEnvVar)
	if service == "" {
		t.Skipf("%s is not set", sloMigrationLatencyServiceEnvVar)
	}
	ms := sloMigrationEnvOr(sloMigrationLatencyMsEnvVar, "100")
	var id string
	remember := func(s *terraform.State) error {
		id = s.RootModule().Resources[sloMigrationV2Resource].Primary.ID
		return nil
	}
	sameID := func(s *terraform.State) error {
		if got := s.RootModule().Resources[sloMigrationV2Resource].Primary.ID; got != id {
			return fmt.Errorf("SLO id changed from %s to %s", id, got)
		}
		return nil
	}
	errorConfig := testAccSLOMigrationV2OnlyConfig(service, "99", "7_days")
	latencyConfig := testAccSLOMigrationLatencyConfig(service, ms)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: []resource.TestStep{
			{Config: errorConfig, Check: remember},
			{Config: latencyConfig, Check: resource.ComposeAggregateTestCheckFunc(
				sameID,
				resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".latency.threshold_ms", ms),
				resource.TestCheckNoResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".availability"),
			)},
			{Config: latencyConfig, PlanOnly: true},
			{Config: errorConfig, Check: resource.ComposeAggregateTestCheckFunc(
				sameID,
				resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".availability.%", "0"),
			)},
			{Config: errorConfig, PlanOnly: true},
		},
	})
}

// v1 required a description. v2 does not. A customer can also remove it later.
func TestAccCoralogixResourceSLOV2MigrationFromV1OptionalDescription(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	withText := sloMigrationV2{name: "tf_migration_description", description: `description = "Some description"`}.config(service, "new")
	without := sloMigrationV2{name: "tf_migration_description"}.config(service, "new")
	noDescription := func(s *terraform.State) error {
		got := s.RootModule().Resources[sloMigrationV2Resource].Primary.Attributes["description"]
		if got != "" {
			return fmt.Errorf("description is %q, want none", got)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: []resource.TestStep{
			{Config: without, Check: noDescription},
			{Config: without, PlanOnly: true},
			{Config: withText, Check: resource.TestCheckResourceAttr(sloMigrationV2Resource, "description", "Some description")},
			{Config: without, Check: noDescription},
			{Config: without, PlanOnly: true},
		},
	})
}

// Two filters can use the same key with different match types.
func TestAccCoralogixResourceSLOV2MigrationFromV1SameKeyTwice(t *testing.T) {
	service := os.Getenv(sloV2APMServiceEnvVar)
	config := sloMigrationV2{
		name: "tf_migration_same_key",
		filters: `filters = [
      { key = "operationname", match_operator = "starts_with", values = ["GET /api"] },
      { key = "operationname", match_operator = "ends_with", values = [".json"] },
    ]`,
	}.config(service, "new")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSLOV2APMPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccSLOV2CheckDestroy,
		Steps: sloMigrationWorksSteps(config, resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.#", "2"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.0.key", "operationname"),
			resource.TestCheckResourceAttr(sloMigrationV2Resource, sloMigrationAPM+".selector.filters.1.key", "operationname"),
		)),
	})
}
