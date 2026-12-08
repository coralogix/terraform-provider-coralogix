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

package dashboards

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	cxsdkOpenapi "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	"github.com/coralogix/coralogix-management-sdk/go/openapi/dashboardjson"
	dashboardservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/dashboard_service"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	gendashboard "github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/dashboard"
	"github.com/coralogix/terraform-provider-coralogix/internal/utils"
)

const (
	// dashboardValidationEnabledEnvVar turns plan-time dashboard validation off
	// when set to a false value. Validation is on by default.
	dashboardValidationEnabledEnvVar = "CORALOGIX_DASHBOARD_VALIDATION"
	// dashboardValidationTimeoutEnvVar overrides how long the validation call may
	// take before the plan gives up on it and continues.
	dashboardValidationTimeoutEnvVar = "CORALOGIX_DASHBOARD_VALIDATION_TIMEOUT"

	dashboardValidationDefaultTimeout = 5 * time.Second

	// dashboardValidationMaxReportedIssues caps how many issues become
	// warnings, so one badly broken dashboard cannot bury the rest of the plan.
	dashboardValidationMaxReportedIssues = 20
)

// dashboardValidationSettings is the plan-time validation configuration. It is
// read from the environment rather than from provider schema because the
// provider is muxed, and terraform-plugin-mux requires the provider schema to
// be identical across the SDKv2 and framework servers.
type dashboardValidationSettings struct {
	Enabled bool
	Timeout time.Duration
}

func dashboardValidationSettingsFromEnv() dashboardValidationSettings {
	settings := dashboardValidationSettings{
		Enabled: true,
		Timeout: dashboardValidationDefaultTimeout,
	}

	if raw := os.Getenv(dashboardValidationEnabledEnvVar); raw != "" {
		if enabled, err := strconv.ParseBool(raw); err == nil {
			settings.Enabled = enabled
		}
	}

	if raw := os.Getenv(dashboardValidationTimeoutEnvVar); raw != "" {
		if timeout, err := time.ParseDuration(raw); err == nil && timeout > 0 {
			settings.Timeout = timeout
		}
	}

	return settings
}

// planCheck runs the plan-time check of the backend. client is nil until the provider configures the
// resource.
type planCheck struct {
	client *dashboardservice.DashboardServiceAPIService
}

// modifyPlan is the ModifyPlan hook of the resource: it plans null for auto_refresh when content_json
// manages the dashboard, and reports backend validation issues as plan-time warnings.
//
// The create and replace endpoints apply structural validation only, so a
// dashboard that carries a stale variable reference or a duplicate widget id is
// stored without complaint and renders broken. The check endpoint reports those
// problems and persists nothing. Running it during the plan puts them in front
// of the user while the change is still free to fix.
//
// Validation is advisory. Every failure path warns and continues, so a plan is
// never blocked because validation was disabled, unavailable, slow, or unhappy.
func (c *planCheck) modifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		// A destroy plan has nothing to check.
		return
	}
	planNullWhenContentJSONManages(ctx, req, resp)
	c.report(ctx, req, resp)
}

// planNullWhenContentJSONManages plans a null value for auto_refresh and slug_name when content_json
// manages the dashboard: the read path writes null into them whatever the API returns. Without this,
// the framework plans an omitted computed attribute as unknown, or slug_name keeps a slug of the
// state when a typed dashboard switches to content_json, and the apply reads null: the plan would
// never be empty, or the apply would fail with an inconsistent result. Planning null states the
// outcome of the apply. A configured value is the practitioner's, and there is no prior plan to
// stabilize while the resource is created.
func planNullWhenContentJSONManages(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Config.Raw.IsNull() {
		return
	}
	var contentJSON types.String
	if resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("content_json"), &contentJSON)...); resp.Diagnostics.HasError() || contentJSON.IsNull() || contentJSON.IsUnknown() {
		return
	}
	var autoRefresh types.Object
	if resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("auto_refresh"), &autoRefresh)...); resp.Diagnostics.HasError() {
		return
	}
	if autoRefresh.IsNull() {
		var planned types.Object
		if resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("auto_refresh"), &planned)...); resp.Diagnostics.HasError() {
			return
		}
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("auto_refresh"), types.ObjectNull(planned.AttributeTypes(ctx)))...)
	}
	var slugName types.String
	if resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("slug_name"), &slugName)...); resp.Diagnostics.HasError() || !slugName.IsNull() {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("slug_name"), types.StringNull())...)
}

func (c *planCheck) report(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !req.State.Raw.IsNull() && req.State.Raw.Equal(req.Plan.Raw) {
		// Nothing is changing, so there is nothing new to tell the user. This
		// keeps a plan over unchanged dashboards free of validation calls.
		return
	}
	if c.client == nil {
		return
	}

	settings := dashboardValidationSettingsFromEnv()
	if !settings.Enabled {
		return
	}

	planSchema := gendashboard.Schema()
	isComputed := func(attributePath *tftypes.AttributePath) bool {
		attribute, err := planSchema.AttributeAtTerraformPath(ctx, attributePath)
		if err != nil {
			return false
		}
		return attribute.IsComputed()
	}
	resolves := func(attributePath *tftypes.AttributePath) bool {
		_, err := planSchema.AttributeAtTerraformPath(ctx, attributePath)
		return err == nil
	}
	unknownPaths, convertible := unknownUserValuePaths(req.Plan.Raw, isComputed)
	if !convertible {
		log.Print("[DEBUG] Skipping Dashboard validation: an unknown value sits at a path issues cannot be matched against")
		return
	}

	dashboard, shape, diags := dashboardToCheck(ctx, req.Plan)
	if !diags.HasError() {
		setCheckID(ctx, req.Plan, dashboard)
	}
	if diags.HasError() {
		// Create and Update report extraction failures as errors. Doing the
		// same here would fail the plan, so this only logs.
		log.Printf("[DEBUG] Skipping Dashboard validation: %v", diags.Errors())
		return
	}

	checkCtx, cancel := context.WithTimeout(ctx, settings.Timeout)
	defer cancel()

	issues, err := c.check(checkCtx, dashboard)
	if err != nil {
		log.Printf("[WARN] Dashboard validation failed: %s", err)
		resp.Diagnostics.AddWarning(
			"Could not validate Dashboard",
			fmt.Sprintf("The dashboard was not validated and the plan continues unchanged: %s\n\n"+
				"Set %s=false to stop validating dashboards, or %s to allow more time.",
				err, dashboardValidationEnabledEnvVar, dashboardValidationTimeoutEnvVar),
		)
		return
	}

	log.Printf("[DEBUG] Dashboard validation returned %d issue(s)", len(issues))
	addDashboardIssueWarnings(&resp.Diagnostics, issues, unknownPaths, resolves, shape)
}

// dashboardToCheck returns the dashboard that a write of the plan would send, and how the user wrote
// it. It is the generated conversion that Create uses, or the dashboard of content_json with the
// folder of the plan laid over it.
func dashboardToCheck(ctx context.Context, plan tfsdk.Plan) (*dashboardservice.Dashboard, dashboardConfigShape, diag.Diagnostics) {
	var shape dashboardConfigShape
	var contentJSON types.String
	var folder types.Object
	var diags diag.Diagnostics
	diags.Append(plan.GetAttribute(ctx, path.Root("content_json"), &contentJSON)...)
	diags.Append(plan.GetAttribute(ctx, path.Root("folder"), &folder)...)
	if diags.HasError() {
		return nil, shape, diags
	}
	shape.FolderConfigured = !utils.ObjIsNullOrUnknown(folder)
	if !contentJSON.IsNull() {
		shape.ContentJSON = true
		parsed := new(dashboardservice.Dashboard)
		if err := dashboardjson.Unmarshal([]byte(contentJSON.ValueString()), parsed); err != nil {
			diags.AddError("Error unmarshalling dashboard content json", err.Error())
			return nil, shape, diags
		}
		applyFolder(parsed, folder)
		return parsed, shape, diags
	}
	var model gendashboard.DashboardModel
	diags.Append(plan.Get(ctx, &model)...)
	if diags.HasError() {
		return nil, shape, diags
	}
	dashboard, expandDiags := gendashboard.Expand(ctx, &model)
	diags.Append(expandDiags...)
	return dashboard, shape, diags
}

// setCheckID gives the dashboard the id of the plan when the plan knows it: a dashboard that exists
// is checked by its id, and a new one has none.
func setCheckID(ctx context.Context, plan tfsdk.Plan, dashboard *dashboardservice.Dashboard) {
	var id types.String
	if dashboard == nil || plan.GetAttribute(ctx, path.Root("id"), &id).HasError() || id.IsNull() || id.IsUnknown() {
		return
	}
	dashboard.Id = id.ValueStringPointer()
}

// check asks the backend to report validation issues for a dashboard without persisting anything.
// The create and replace endpoints only apply structural validation, so this reports semantic
// problems - stale variable references, duplicate widget ids, queries that do not compile - that a
// create would accept and that only show up when the dashboard is rendered.
func (c *planCheck) check(ctx context.Context, dashboard *dashboardservice.Dashboard) ([]dashboardservice.Issue, error) {
	if dashboard == nil {
		return nil, fmt.Errorf("dashboard is required")
	}
	requestID := newDashboardRequestID("Check")
	request := dashboardservice.CheckDashboardRequestDataStructure{Dashboard: dashboard, RequestId: &requestID}
	response, httpResponse, err := c.client.
		DashboardsServiceCheckDashboard(ctx).
		CheckDashboardRequestDataStructure(request).
		Execute()
	if err != nil {
		return nil, errors.New(utils.FormatOpenAPIErrors(cxsdkOpenapi.NewAPIError(httpResponse, err), "Check", request))
	}
	if response == nil {
		return nil, fmt.Errorf("check response is required")
	}
	return response.Issues, nil
}

// addDashboardIssueWarnings turns validation issues into plan warnings.
//
// Both severities become warnings. The backend reports issues that create and
// replace accept, so failing the plan on them would reject configurations that
// apply cleanly today, and a new backend check would break plans that nobody
// changed. The severity is kept in the summary so users can still tell the two
// apart.
//
// unknownPaths lists attributes Terraform could not resolve at plan time. An
// issue that touches one of them is dropped, because the value the backend
// judged is not the value the user wrote.
//
// shape says how the user wrote the dashboard, which changes where a warning
// has to point. See dashboardIssueTarget.
func addDashboardIssueWarnings(diagnostics *diag.Diagnostics, issues []dashboardservice.Issue, unknownPaths []path.Path, resolves func(*tftypes.AttributePath) bool, shape dashboardConfigShape) {
	reported := 0
	skipped := 0

	for _, issue := range issues {
		message := issue.GetMessage()
		if message == "" {
			continue
		}

		location := issue.GetLocation()
		attributePath, mapped := attributePathFromPointer(location, resolves)
		if issueTouchesUnknown(attributePath, mapped, unknownPaths) {
			log.Printf("[DEBUG] Dropping Dashboard validation issue at %q: it covers a value that is not known yet", location)
			skipped++
			continue
		}

		if reported == dashboardValidationMaxReportedIssues {
			diagnostics.AddWarning(
				"Dashboard validation issues omitted",
				fmt.Sprintf("%d more validation issues were found and are not listed here.", len(issues)-reported-skipped),
			)
			return
		}
		reported++

		summary := dashboardIssueSummary(issue.GetSeverity())
		targetPath, targeted, keepLocation := dashboardIssueTarget(attributePath, mapped, shape)
		if keepLocation && location != "" {
			message = fmt.Sprintf("%s: %s", location, message)
		}

		if targeted {
			diagnostics.AddAttributeWarning(targetPath, summary, message)
			continue
		}
		diagnostics.AddWarning(summary, message)
	}
}

// dashboardConfigShape records how the user wrote the dashboard, which decides
// where a warning can usefully point.
type dashboardConfigShape struct {
	// ContentJSON is true when the body came from the content_json attribute.
	ContentJSON bool
	// FolderConfigured is true when the folder attribute holds a value. That is
	// the condition expandOpenAPIDashboardFolder uses to merge the folder over
	// the parsed JSON, so it is also what decides who owns a folder issue.
	FolderConfigured bool
}

// dashboardIssueTarget decides which attribute a warning is attached to, and
// whether the raw pointer has to stay in the message.
//
// With the structured attributes the mapped path is the answer: it points at
// the block the user wrote. With content_json those attributes are null,
// because they conflict with it, so a path like layout.sections[0] names
// nothing the user can edit and Terraform has no source range to print. The
// warning goes on content_json instead and keeps the pointer, which is the only
// way back to the offending part of the JSON.
//
// The folder can come from either side. A configured folder attribute is merged
// over the JSON, so its issues point at that attribute. A folder left to the
// JSON stays with content_json like everything else in the file.
func dashboardIssueTarget(attributePath path.Path, mapped bool, shape dashboardConfigShape) (target path.Path, targeted, keepLocation bool) {
	if !mapped {
		return path.Empty(), false, true
	}
	if !shape.ContentJSON {
		return attributePath, true, false
	}
	if shape.FolderConfigured && pathsOverlap(attributePath, path.Root("folder")) {
		return attributePath, true, false
	}

	return path.Root("content_json"), true, true
}

func issueTouchesUnknown(attributePath path.Path, mapped bool, unknownPaths []path.Path) bool {
	if len(unknownPaths) == 0 {
		return false
	}
	if !mapped {
		// A dashboard level issue cannot be tied to an attribute, so there is
		// no way to tell whether an unknown value caused it.
		return true
	}

	for _, unknownPath := range unknownPaths {
		if pathsOverlap(attributePath, unknownPath) {
			return true
		}
	}

	return false
}

func dashboardIssueSummary(severity dashboardservice.IssueSeverity) string {
	if severity == dashboardservice.ISSUESEVERITY_SEVERITY_ERROR {
		return "Dashboard validation error"
	}
	return "Dashboard validation warning"
}

// unknownUserValuePaths lists the attributes the user controls whose value is
// not known yet, usually because they reference another resource that does not
// exist. A dashboard is still worth validating when some of them are unknown,
// but an issue reported against one of them may be about a value the user did
// set and Terraform simply cannot see, so those issues are dropped later.
//
// Unknowns on Computed attributes are not collected. Every dashboard, section,
// row and widget id is Computed and unknown on create, and expansion fills in
// the ones that matter.
//
// The second return value is false when a path cannot be expressed as a
// framework path. The caller then has no way to match issues against it and
// skips validation instead of reporting something it cannot vouch for.
func unknownUserValuePaths(plan tftypes.Value, isComputed func(*tftypes.AttributePath) bool) ([]path.Path, bool) {
	var unknown []path.Path
	convertible := true

	// The walk only errors when the callback errors, and this one never does.
	_ = tftypes.Walk(plan, func(attrPath *tftypes.AttributePath, value tftypes.Value) (bool, error) {
		if value.IsKnown() {
			return true, nil
		}
		if isComputed(attrPath) {
			// Skip the subtree: everything under a computed attribute is
			// unknown for the same reason.
			return false, nil
		}

		converted, ok := frameworkPathFromTerraformPath(attrPath)
		if !ok {
			convertible = false
			return false, nil
		}
		unknown = append(unknown, converted)

		return false, nil
	})

	return unknown, convertible
}

// frameworkPathFromTerraformPath converts a path from the low level plan value
// to the path type diagnostics use. It reports false for set elements, which
// are addressed by value and have no equivalent this code can build.
func frameworkPathFromTerraformPath(attrPath *tftypes.AttributePath) (path.Path, bool) {
	converted := path.Empty()
	for _, step := range attrPath.Steps() {
		switch typedStep := step.(type) {
		case tftypes.AttributeName:
			converted = converted.AtName(string(typedStep))
		case tftypes.ElementKeyInt:
			converted = converted.AtListIndex(int(typedStep))
		case tftypes.ElementKeyString:
			converted = converted.AtMapKey(string(typedStep))
		default:
			return path.Empty(), false
		}
	}

	return converted, true
}

// pathsOverlap reports whether two attribute paths refer to the same value or
// to values that contain one another. A widget whose reference is unknown makes
// an issue about that widget suspect; an issue about its sibling does not.
func pathsOverlap(left, right path.Path) bool {
	leftString, rightString := left.String(), right.String()
	if len(leftString) > len(rightString) {
		leftString, rightString = rightString, leftString
	}
	if leftString == rightString {
		return true
	}

	if !strings.HasPrefix(rightString, leftString) {
		return false
	}

	// Guard against "widgets[1]" matching the prefix of "widgets[10]".
	switch rightString[len(leftString)] {
	case '.', '[':
		return true
	default:
		return false
	}
}

// dashboardPointerAliases maps API field names onto the path the Terraform
// schema uses, for the fields whose shape differs between the two. Only the
// start of a pointer is aliased, which is where the reshaping happens.
//
// Anything else that diverges - dashboard level actions, which Terraform keeps
// per widget, or the auto refresh interval, which the API spells as a set of
// mutually exclusive fields - produces a path that is not in the schema and is
// rejected by the resolver, so the issue becomes a resource level warning.
var dashboardPointerAliases = map[string][]string{
	"folderId":   {"folder", "id"},
	"folderPath": {"folder", "path"},
}

// attributePathFromPointer converts an RFC 6901 JSON Pointer returned by the
// validation endpoint into a Terraform attribute path, so a warning lands on
// the offending block instead of on the resource as a whole.
//
//	/layout/sections/0/rows/0/widgets/1 -> layout.sections[0].rows[0].widgets[1]
//
// resolves reports whether a path exists in the resource schema. The API body
// and the Terraform schema do not always agree on shape, and a path that only
// looks plausible is worse than no path: it would neither point at anything a
// user can edit nor match an unknown value the issue should have been filtered
// against.
//
// It reports false for a pointer it cannot map, including the empty pointer the
// API uses for dashboard-level issues. The caller then warns without a path.
func attributePathFromPointer(pointer string, resolves func(*tftypes.AttributePath) bool) (path.Path, bool) {
	trimmed := strings.TrimPrefix(pointer, "/")
	if trimmed == "" {
		return path.Empty(), false
	}

	segments := strings.Split(trimmed, "/")
	if aliased, ok := dashboardPointerAliases[unescapePointerSegment(segments[0])]; ok {
		segments = append(append([]string{}, aliased...), segments[1:]...)
	}

	attributePath := path.Empty()
	terraformPath := tftypes.NewAttributePath()
	for _, segment := range segments {
		segment = unescapePointerSegment(segment)
		if segment == "" {
			return path.Empty(), false
		}

		if index, err := strconv.Atoi(segment); err == nil {
			if index < 0 {
				return path.Empty(), false
			}
			attributePath = attributePath.AtListIndex(index)
			terraformPath = terraformPath.WithElementKeyInt(index)
			continue
		}

		name := camelToSnake(segment)
		attributePath = attributePath.AtName(name)
		terraformPath = terraformPath.WithAttributeName(name)
	}

	if !resolves(trimTrailingElementKeys(terraformPath)) {
		return path.Empty(), false
	}

	return attributePath, true
}

// trimTrailingElementKeys drops trailing collection keys from a path. A list
// element has no schema of its own, so "layout.sections[0]" cannot be looked
// up, while the "layout.sections" it belongs to can.
func trimTrailingElementKeys(terraformPath *tftypes.AttributePath) *tftypes.AttributePath {
	steps := terraformPath.Steps()
	for len(steps) > 0 {
		if _, ok := steps[len(steps)-1].(tftypes.AttributeName); ok {
			break
		}
		steps = steps[:len(steps)-1]
	}

	return tftypes.NewAttributePathWithSteps(steps)
}

// unescapePointerSegment decodes the two escapes RFC 6901 defines, in the order
// the RFC requires: ~1 before ~0, so that an encoded tilde is not re-read.
func unescapePointerSegment(segment string) string {
	segment = strings.ReplaceAll(segment, "~1", "/")
	return strings.ReplaceAll(segment, "~0", "~")
}

// camelToSnake converts an API field name to the Terraform attribute name, for
// example variablesV2 to variables_v2 and folderId to folder_id.
func camelToSnake(name string) string {
	var builder strings.Builder
	builder.Grow(len(name) + 4)

	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			// A boundary is a lower-to-upper change, or the end of an acronym
			// such as the "ID" in "widgetIDs".
			previousIsLower := i > 0 && !unicode.IsUpper(runes[i-1]) && runes[i-1] != '_'
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if i > 0 && (previousIsLower || nextIsLower) {
				builder.WriteRune('_')
			}
			builder.WriteRune(unicode.ToLower(r))
			continue
		}

		builder.WriteRune(r)
	}

	return builder.String()
}
