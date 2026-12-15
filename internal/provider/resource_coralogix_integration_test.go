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
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var integrationWithoutSensitiveDataName = "aws-metrics-collector"
var integrationWithSensitiveDataName = "gcp-metrics-collector"
var testRoleArn = os.Getenv("AWS_TEST_ROLE")

// testExternalID returns the ExternalId that the trust policy of AWS_TEST_ROLE requires.
// The format is "<secret>@<company id>". The API checks that the part after "@" is the
// company id of the caller. CI exports TEST_TEAM_ID at run time.
func testExternalID() string {
	return os.Getenv("AWS_TEST_EXTERNAL_ID_SECRET") + "@" + os.Getenv("TEST_TEAM_ID")
}

// requireEnv fails the test when one of the variables is unset. It names only the variables.
func requireEnv(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		if os.Getenv(name) == "" {
			t.Fatalf("%s must be set for this acceptance test", name)
		}
	}
}

// testAccAwsRolePreCheck fails fast when the real AWS role inputs are missing.
func testAccAwsRolePreCheck(t *testing.T) {
	t.Helper()
	testAccPreCheck(t)
	requireEnv(t, "AWS_TEST_ROLE", "AWS_TEST_EXTERNAL_ID_SECRET", "TEST_TEAM_ID")
}

// testAccAwsExternalIDPreCheck fails fast when the ExternalId inputs are missing.
// It does not need AWS_TEST_ROLE, because the test uses a role that does not exist.
func testAccAwsExternalIDPreCheck(t *testing.T) {
	t.Helper()
	testAccPreCheck(t)
	requireEnv(t, "AWS_TEST_EXTERNAL_ID_SECRET", "TEST_TEAM_ID")
}

// skipAwsRoleTests says why the tests that need a real AWS role are skipped.
// Remove the skip when the EU2 metrics collector can assume AWS_TEST_ROLE.
const skipAwsRoleTests = "the EU2 metrics collector cannot assume the CI AWS role yet"

func TestAccCoralogixResourceIntegrationWithoutSensitiveData(t *testing.T) {
	t.Skip(skipAwsRoleTests)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccAwsRolePreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckIntegrationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCoralogixResourceIntegrationWithoutSensitiveData(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("coralogix_integration.no_sensitive_data_test", "id"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "integration_key", integrationWithoutSensitiveDataName),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "version", "1.1.0"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.ApplicationName", "cxsdk"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.SubsystemName", integrationWithoutSensitiveDataName),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.AwsRegions.#", "1"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.AwsRegions.0", "eu-north-1"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.WithAggregations", "false"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.EnrichWithTags", "true"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.IntegrationName", "sdk-integration-no-sensitive-data-setup"),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.AwsRoleArn", testRoleArn),
					resource.TestCheckResourceAttr("coralogix_integration.no_sensitive_data_test", "parameters.ExternalId", testExternalID()),
				),
			},
		},
	})
}

func TestAccCoralogixResourceIntegrationWithVariablesWithoutSensitiveData(t *testing.T) {
	t.Skip(skipAwsRoleTests)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccAwsRolePreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckIntegrationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCoralogixResourceIntegrationVariablesWithoutSensitiveData(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("coralogix_integration.variable_test", "id"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "integration_key", integrationWithoutSensitiveDataName),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "version", "1.1.0"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.ApplicationName", "cxsdk"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.SubsystemName", integrationWithoutSensitiveDataName),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.AwsRegions.#", "1"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.AwsRegions.0", "eu-north-1"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.WithAggregations", "false"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.EnrichWithTags", "true"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.IntegrationName", "sdk-integration-no-sensitive-data-setup"),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.AwsRoleArn", testRoleArn),
					resource.TestCheckResourceAttr("coralogix_integration.variable_test", "parameters.ExternalId", testExternalID()),
				),
			},
		},
	})
}

func TestAccCoralogixResourceIntegrationWithSensitiveData(t *testing.T) {
	gcpServiceAccountKey := os.Getenv("GCP_SERVICE_ACCOUNT_KEY")
	if gcpServiceAccountKey == "" {
		t.Skip("GCP_SERVICE_ACCOUNT_KEY must be set for this acceptance test")
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckIntegrationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCoralogixResourceIntegrationWithSensitiveData(gcpServiceAccountKey),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("coralogix_integration.sensitive_data_test", "id"),
					resource.TestCheckResourceAttr("coralogix_integration.sensitive_data_test", "integration_key", integrationWithSensitiveDataName),
					resource.TestCheckResourceAttr("coralogix_integration.sensitive_data_test", "version", "1.9.0"),
					resource.TestCheckResourceAttr("coralogix_integration.sensitive_data_test", "parameters.ApplicationName", "cxsdk"),
					resource.TestCheckResourceAttr("coralogix_integration.sensitive_data_test", "parameters.SubsystemName", integrationWithSensitiveDataName),
					resource.TestCheckResourceAttr("coralogix_integration.sensitive_data_test", "parameters.IntegrationName", "sdk-integration-with-sensitive-data-setup"),
				),
			},
		},
	})
}

func TestAccCoralogixResourceIntegrationInvalidConfigReadableError(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccAwsExternalIDPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckIntegrationDestroy,
		Steps: []resource.TestStep{
			{
				// Assumes the integration test call of the API reports the bad role before any other
				// problem. The ExternalId is the real one, so the API accepts its format and
				// rejects only the role, which does not exist.
				Config:      testAccCoralogixResourceIntegrationInvalidConfig(),
				ExpectError: regexp.MustCompile(`API responded with an error: Failed to get sdk config: Wrong IAM role`),
			},
		},
	})
}

func testAccCheckIntegrationDestroy(s *terraform.State) error {
	cs, err := testAccNewClientSet()
	if err != nil {
		return err
	}
	client := cs.Integrations()
	ctx := context.TODO()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "coralogix_integration" {
			continue
		}

		_, _, err := client.IntegrationServiceGetDeployedIntegration(ctx, rs.Primary.ID).Execute()
		if err == nil {
			return fmt.Errorf("Integration still exists: %v, %v", rs.Primary.ID, err)
		}
	}
	return nil
}

func testAccCoralogixResourceIntegrationWithoutSensitiveData() string {
	return fmt.Sprintf(`resource "coralogix_integration" "no_sensitive_data_test" {
integration_key = "%v"
version = "1.1.0"
# Note that the attribute casing is important here
parameters = {
	ApplicationName = "cxsdk"
	SubsystemName = "%v"
	MetricNamespaces = [
		"AWS/S3",
		"AWS/ECR",
		"AWS/EFS",
		"AWS/RDS",
		"AWS/ApplicationELB",
		"AWS/Lambda",
		"AWS/Backup",
		"AWS/EBS",
		"AWS/SNS",
		"AWS/EC2"
	]
	AwsRoleArn = "%v"
	ExternalId = %q
	IntegrationName = "sdk-integration-no-sensitive-data-setup"
	AwsRegions = ["eu-north-1"]
	Statistics = ["Average"]
	DiscoverNamespaces = false
	IncludeLinkedAccounts = false
	WithAggregations = false
	EnrichWithTags = true
}
}
	`, integrationWithoutSensitiveDataName, integrationWithoutSensitiveDataName, testRoleArn, testExternalID())
}

func testAccCoralogixResourceIntegrationWithSensitiveData(serviceAccountKey string) string {
	return fmt.Sprintf(`resource "coralogix_integration" "sensitive_data_test" {
		integration_key = "gcp-metrics-collector"
		version         = "1.9.0"
		# Note that the attribute casing is important here
		parameters = {
			ApplicationName    = "cxsdk"
			SubsystemName      = "gcp-metrics-collector"
			IntegrationName    = "sdk-integration-with-sensitive-data-setup"
			MetricPrefixes     = ["appengine.googleapis.com","cloudfunctions.googleapis.com","cloudkms.googleapis.com","cloudsql.googleapis.com","compute.googleapis.com","container.googleapis.com","datastream.googleapis.com","firestore.googleapis.com","loadbalancing.googleapis.com","network.googleapis.com","run.googleapis.com","storage.googleapis.com"]
			ServiceAccountKey  = %q
		}
	}`, serviceAccountKey)
}

func testAccCoralogixResourceIntegrationInvalidConfig() string {
	return fmt.Sprintf(`resource "coralogix_integration" "invalid_config_test" {
integration_key = "%v"
version = "1.1.0"
# Note that the attribute casing is important here
parameters = {
	ApplicationName = "cxsdk"
	SubsystemName = "%v"
	MetricNamespaces = ["AWS/S3"]
	AwsRoleArn = "arn:aws:iam::000000000000:role/nonexistent-invalid-role"
	ExternalId = "%v"
	IntegrationName = "sdk-integration-invalid-config-setup"
	AwsRegions = ["eu-north-1"]
	Statistics = ["Average"]
	DiscoverNamespaces = false
	IncludeLinkedAccounts = false
	WithAggregations = false
	EnrichWithTags = true
}
}
	`, integrationWithoutSensitiveDataName, integrationWithoutSensitiveDataName, testExternalID())
}

func testAccCoralogixResourceIntegrationVariablesWithoutSensitiveData() string {
	return fmt.Sprintf(`resource "coralogix_integration" "variable_test" {
		integration_key = "%v"
		version = "1.1.0"
		# Note that the attribute casing is important here
		parameters = {
			ApplicationName = "cxsdk"
			SubsystemName = "%v"
			MetricNamespaces = var.metrics_to_collect
			AwsRoleArn = "%v"
			ExternalId = %q
			IntegrationName = "sdk-integration-no-sensitive-data-setup"
			AwsRegions = ["eu-north-1"]
			Statistics = ["Average"]
			DiscoverNamespaces = false
			IncludeLinkedAccounts = false
			WithAggregations = false
			EnrichWithTags = true
		}
	}


	variable "metrics_to_collect" {
		description = "metric namespaces to collect"
		type = list(string)
		default = [
		"AWS/RDS",
		"AWS/SQS",
		"AWS/S3",
		"AWS/AmazonMQ",
		"AWS/Lambda",
		"AWS/Transfer"
		]
	}
	`, integrationWithoutSensitiveDataName, integrationWithoutSensitiveDataName, testRoleArn, testExternalID())
}
