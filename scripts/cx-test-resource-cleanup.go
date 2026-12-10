//go:build exclude

// Copyright 2025 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package main

import (
	"context"
	"log"
	"os"
	"strings"

	tcoPolicys "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/policies_service"
	teamgroupsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/team_groups_management_service"
	usersservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/users_management_service"
	clientset "github.com/coralogix/terraform-provider-coralogix/internal/clientset"
)

var envLongToShort = map[string]string{
	"APAC1":   "AP1",
	"APAC2":   "AP2",
	"APAC3":   "AP3",
	"EUROPE1": "EU1",
	"EUROPE2": "EU2",
	"USA1":    "US1",
	"USA2":    "US2",
	"USA3":    "US3",
}

func main() {
	apiKey := os.Getenv("CORALOGIX_API_KEY")
	region := os.Getenv("CORALOGIX_ENV")
	shortRegion, ok := envLongToShort[region]
	if ok {
		region = shortRegion
	}

	ctx := context.Background()
	region = strings.TrimSpace(strings.ToLower(region))
	log.Println("Cleaning up all resources in region:", region)

	// The last argument is the host of the Grafana client. The cleanup does not use that client.
	cs := clientset.NewClientSet(region, apiKey, "")
	// Dashboards
	dashboardClient := cs.Dashboards()
	dashboards, _, err := dashboardClient.DashboardCatalogServiceGetDashboardCatalog(ctx).Execute()

	if err == nil {
		log.Println("Deleting all dashboards")
		for _, d := range dashboards.GetItems() {
			_, _, _ = dashboardClient.DashboardsServiceDeleteDashboard(ctx, d.GetId()).Execute()
		}
	} else {
		log.Print("Error listing Dashboards:", err)
	}

	// Alerts
	alertClient := cs.Alerts()
	alerts, _, err := alertClient.AlertDefsServiceListAlertDefs(ctx).Execute()
	if err == nil {
		log.Println("Deleting all alerts")

		for _, alert := range alerts.GetAlertDefs() {
			alertClient.AlertDefsServiceDeleteAlertDef(ctx, alert.GetId()).Execute()
		}
	} else {
		log.Print("Error listing Alerts:", err)
	}

	// Scopes
	scopesClient := cs.Scopes()
	scopes, _, err := scopesClient.ScopesServiceGetTeamScopes(ctx).Execute()
	if err == nil {
		log.Println("Deleting all Scopes")
		for _, scope := range scopes.GetScopes() {
			scopesClient.ScopesServiceDeleteScope(ctx, scope.GetId()).Execute()
		}
	} else {
		log.Print("Error listing Scopes:", err)
	}

	// Custom Roles
	rolesClients := cs.CustomRoles()
	roles, _, err := rolesClients.RoleManagementServiceListCustomRoles(ctx).Execute()
	if err == nil {
		log.Println("Deleting all custom roles")
		for _, role := range roles.GetRoles() {
			rolesClients.RoleManagementServiceDeleteRole(ctx, role.GetRoleId()).Execute()
		}
	} else {
		log.Print("Error listing custom roles:", err)
	}

	// Enrichments
	enrichmentClient, customEnrichmentClient := cs.DataEnrichments()
	enrichments, _, err := enrichmentClient.EnrichmentServiceGetEnrichments(ctx).Execute()
	if err == nil {
		log.Println("Deleting all Enrichments")
		ids := make([]int64, 0)
		for _, enrichment := range enrichments.GetEnrichments() {
			ids = append(ids, enrichment.GetId())
		}
		if len(ids) > 0 {
			_, _, _ = enrichmentClient.EnrichmentServiceRemoveEnrichments(ctx).EnrichmentIds(ids).Execute()
		}
	} else {
		log.Print("Error listing Enrichments:", err)
	}

	// Custom enrichments (data sets)
	customEnrichments, _, err := customEnrichmentClient.CustomEnrichmentServiceGetCustomEnrichments(ctx).Execute()
	if err == nil {
		log.Println("Deleting all custom enrichments")
		for _, customEnrichment := range customEnrichments.GetCustomEnrichments() {
			_, _, _ = customEnrichmentClient.CustomEnrichmentServiceDeleteCustomEnrichment(ctx, customEnrichment.GetId()).Execute()
		}
	} else {
		log.Print("Error listing custom enrichments:", err)
	}

	// Webhooks
	webhookClient := cs.Webhooks()
	webhooks, _, err := webhookClient.OutgoingWebhooksServiceListAllOutgoingWebhooks(ctx).Execute()
	if err == nil {
		log.Println("Deleting all webhooks")
		for _, webhook := range webhooks.GetDeployed() {
			webhookClient.OutgoingWebhooksServiceDeleteOutgoingWebhook(ctx, webhook.GetId()).Execute()
		}
	} else {
		log.Print("Error listing webhooks:", err)
	}

	// Recording Rules
	recordingRulesGroupsSetClient := cs.ParsingRuleGroups()
	recordingRulesGroupsSets, _, err := recordingRulesGroupsSetClient.RuleGroupsServiceListRuleGroups(ctx).Execute()
	if err == nil {
		log.Println("Deleting all parsing rules")
		groupIds := make([]string, 0)
		for _, recordingRulesGroupsSet := range recordingRulesGroupsSets.RuleGroups {
			groupIds = append(groupIds, recordingRulesGroupsSet.Id)
		}
		_, _, err = recordingRulesGroupsSetClient.RuleGroupsServiceBulkDeleteRuleGroup(ctx).GroupIds(groupIds).Execute()
		if err != nil {
			log.Println("Error deleting all parsing rules:", err)
		}
	} else {
		log.Print("Error listing parsing rules:", err)
	}

	// Events2Metrics
	events2metricsClient := cs.Events2Metrics()
	events2metrics, _, err := events2metricsClient.Events2MetricServiceListE2M(ctx).Execute()
	if err == nil {
		log.Println("Deleting all events2metrics")
		for _, events2metric := range events2metrics.GetE2m() {
			_, _, _ = events2metricsClient.Events2MetricServiceDeleteE2M(ctx, events2metric.GetId()).Execute()
		}
	} else {
		log.Print("Error listing events2metrics:", err)
	}

	// Dashboard folders
	dashboardsFolderClient := cs.DashboardsFolders()
	dashboardsFolders, _, err := dashboardsFolderClient.DashboardFoldersServiceListDashboardFolders(ctx).Execute()
	if err == nil {
		log.Println("Deleting all dashboard folders")
		for _, dashboardsFolder := range dashboardsFolders.GetFolder() {
			_, _, _ = dashboardsFolderClient.DashboardFoldersServiceDeleteDashboardFolder(ctx, *dashboardsFolder.Id).Execute()
		}
	} else {
		log.Print("Error listing dashboard folders:", err)
	}

	// TCO (logs, spans/traces, and RUM are separate company-wide lists)
	tcoPoliciesClient := cs.TCOPolicies()
	for _, sourceType := range []tcoPolicys.V1SourceType{
		tcoPolicys.V1SOURCETYPE_SOURCE_TYPE_LOGS,
		tcoPolicys.V1SOURCETYPE_SOURCE_TYPE_SPANS,
		tcoPolicys.V1SOURCETYPE_SOURCE_TYPE_RUM,
	} {
		tcoPolicies, _, err := tcoPoliciesClient.PoliciesServiceGetCompanyPolicies(ctx).SourceType(sourceType).Execute()
		if err == nil {
			log.Println("Deleting TCO policies for", sourceType)
			for _, tcoPolicy := range tcoPolicies.GetPolicies() {
				_, _, _ = tcoPoliciesClient.PoliciesServiceDeletePolicy(ctx, tcoPolicy.GetId()).Execute()
			}
		} else {
			log.Print("Error listing TCO policies for ", sourceType, ": ", err)
		}
	}
	// Groups
	deleteTestGroups(ctx, cs.TeamGroups())
	// Connectors
	connectors, globalRouters, presets := cs.GetNotifications()
	listConnectorsRes, _, err := connectors.ConnectorsServiceListConnectorSummaries(ctx).Execute()
	if err == nil {
		log.Println("Deleting all connectors")
		for _, connector := range listConnectorsRes.Connectors {
			connectors.ConnectorsServiceDeleteConnector(ctx, *connector.Id).Execute()
		}
	} else {
		log.Print("Error listing connectors:", err)
	}

	// Presets
	listPresetsRes, _, err := presets.PresetsServiceListPresetSummaries(ctx).Execute()
	if err == nil {
		log.Println("Deleting all presets")
		for _, preset := range listPresetsRes.PresetSummaries {
			presets.PresetsServiceDeleteCustomPreset(ctx, *preset.Id).Execute()
		}
	} else {
		log.Print("Error listing presets:", err)
	}

	// Global Routers
	listRoutersRes, _, err := globalRouters.GlobalRoutersServiceListGlobalRouters(ctx).Execute()
	if err == nil {
		log.Println("Deleting all global routers")
		for _, r := range listRoutersRes.Routers {
			globalRouters.GlobalRoutersServiceDeleteGlobalRouter(ctx, *r.Id).Execute()
		}
		globalRouters.GlobalRoutersServiceDeleteGlobalRouter(ctx, "router_default").Execute()
	} else {
		log.Print("Error listing global routers:", err)
	}

	// Users. The Users API has no delete, so cleanup deactivates instead.
	deactivateTestUsers(ctx, cs.Users())

	// Views
	viewsClient := cs.Views()
	views, _, err := viewsClient.ViewsServiceListViews(ctx).Execute()
	if err == nil {
		log.Println("Deleting all views")
		for _, view := range views.GetViews() {
			if id := view.GetId(); id != 0 {
				_, _, _ = viewsClient.ViewsServiceDeleteView(ctx, id).Execute()
			}
		}
	} else {
		log.Print("Error listing views:", err)
	}

	// View folders
	viewFoldersClient := cs.ViewsFolders()
	viewFolders, _, err := viewFoldersClient.ViewsFoldersServiceListViewFolders(ctx).Execute()
	if err == nil {
		log.Println("Deleting all view folders")
		for _, f := range viewFolders.GetFolders() {
			if id := f.GetId(); id != "" {
				_, _, _ = viewFoldersClient.ViewsFoldersServiceDeleteViewFolder(ctx, id).Execute()
			}
		}
	} else {
		log.Print("Error listing view folders:", err)
	}

	// IPAccesss
	ipaccessClient := cs.IpAccess()
	ipaccess, _, err := ipaccessClient.IpAccessServiceGetCompanyIpAccessSettings(ctx).Execute()
	if err == nil {
		log.Println("Deleting all IpAccess")
		if len(ipaccess.GetSettings().IpAccess) > 0 {
			ipaccessClient.IpAccessServiceDeleteCompanyIpAccessSettings(ctx).Execute()
		}
	} else {
		log.Print("Error listing IP Access:", err)
	}

	// SLOs
	sloClient := cs.SLOs()
	slos, _, err := sloClient.SlosServiceListSlos(ctx).Execute()
	if err == nil {
		log.Println("Deleting all SLOs")
		for _, f := range slos.Slos {
			if id := f.GetId(); id != "" {
				sloClient.SlosServiceDeleteSlo(ctx, id).Execute()
			}
		}
	} else {
		log.Print("Error listing SLOs:", err)
	}
}

// deleteTestGroups deletes every group except the ones the CI setup keeps ("CI Group ...").
// It reads every page first, so a delete does not move a group to a page already read.
func deleteTestGroups(ctx context.Context, groupsClient *teamgroupsservice.TeamGroupsManagementServiceAPIService) {
	var ids []int64
	pageToken := ""
	for {
		req := groupsClient.GroupsMgmtServiceGetTeamGroups(ctx).PageSize(100)
		if pageToken != "" {
			req = req.PageToken(pageToken)
		}
		groups, _, err := req.Execute()
		if err != nil {
			log.Print("Error listing groups:", err)
			return
		}
		for _, group := range groups.GetGroups() {
			if !strings.HasPrefix(group.GetName(), "CI Group") {
				ids = append(ids, group.GetGroupId())
			}
		}
		next := groups.GetNextPageToken()
		if len(groups.GetGroups()) == 0 || next == "" || next == pageToken {
			break
		}
		pageToken = next
	}

	log.Println("Deleting all groups")
	for _, id := range ids {
		_, _, _ = groupsClient.GroupsMgmtServiceDeleteTeamGroup(ctx, id).Execute()
	}
}

// deactivateTestUsers deactivates the active users the acceptance tests created. It
// pages the whole team: deactivated users stay searchable, so the team keeps growing
// and test users can sit on any page. PUT replaces the template, so every other field
// is sent back as read.
func deactivateTestUsers(ctx context.Context, usersClient *usersservice.UsersManagementServiceAPIService) {
	inactive := usersservice.USERSTATUS_USER_STATUS_INACTIVE
	updates := []usersservice.UpdateUserRequest{}
	var pageToken int64

	for {
		req := usersClient.UsersMgmtServiceSearchUsers(ctx).PageSize(100)
		if pageToken != 0 {
			req = req.PageToken(pageToken)
		}
		searchRes, _, err := req.Execute()
		if err != nil {
			log.Print("Error searching users:", err)
			return
		}
		for _, user := range searchRes.Users {
			if !strings.HasPrefix(user.GetUsername(), "tf-acc-user") || user.GetStatus() == inactive {
				continue
			}
			// The update is sent after this loop, and it still takes a pointer to the id.
			id := user.UserId
			updates = append(updates, usersservice.UpdateUserRequest{
				UserId: &id,
				UserTemplate: &usersservice.UserTemplate{
					FirstName:        user.FirstName,
					LastName:         user.LastName,
					Status:           &inactive,
					AllowedLoginMode: user.AllowedLoginMode,
					AccessType:       user.AccessType,
				},
			})
		}
		// The token is an offset. A missing one, or one that does not move forward,
		// means this was the last page.
		next := searchRes.GetNextPageToken()
		if len(searchRes.Users) == 0 || next <= pageToken {
			break
		}
		pageToken = next
	}

	if len(updates) == 0 {
		return
	}
	log.Printf("Deactivating %d test users", len(updates))
	if _, _, err := usersClient.UsersMgmtServiceUpdateUsers(ctx).UpdateUserRequest(updates).Execute(); err != nil {
		log.Print("Error deactivating users:", err)
	}
}
