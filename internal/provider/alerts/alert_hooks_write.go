// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package alerts

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	alertapi "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
	alerttypes "github.com/coralogix/terraform-provider-coralogix/internal/provider/alerts/alert_types"
)

const (
	// scheduleTimeFormat is the format of the start and the end time of the schedule.
	scheduleTimeFormat = "15:04"
	// scheduleOffsetFormat is the format of the UTC offset of the schedule.
	scheduleOffsetFormat = "Z0700"
	// defaultScheduleOffset is the offset of a schedule that sets none.
	defaultScheduleOffset = "+0000"
)

// beforeWriteAlert adds what the generated request does not hold: the schedule, which the API
// stores in UTC, and the access policy.
func beforeWriteAlert(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan, _ *tfsdk.State, body any) diag.Diagnostics {
	switch b := body.(type) {
	case *alertapi.CreateAlertDefinitionRequest:
		return beforeCreateAlert(ctx, config, plan, b)
	case *alertapi.ReplaceAlertDefinitionRequest:
		return beforeUpdateAlert(ctx, config, plan, nil, b)
	default:
		return diag.Diagnostics{diag.NewErrorDiagnostic("Unexpected request body", fmt.Sprintf("The alert request body is %T.", body))}
	}
}

func beforeCreateAlert(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan, body *alertapi.CreateAlertDefinitionRequest) diag.Diagnostics {
	diags := setActiveOn(ctx, plan, body.AlertDefProperties)
	if diags.HasError() {
		return diags
	}
	policy, policyDiags := configuredAccessPolicy(ctx, config)
	diags.Append(policyDiags...)
	body.AccessPolicy = accessPolicyForCreate(policy)
	omitRowsAsPermutations(body.AlertDefProperties)
	return diags
}

func beforeUpdateAlert(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan, _ *tfsdk.State, body *alertapi.ReplaceAlertDefinitionRequest) diag.Diagnostics {
	diags := setActiveOn(ctx, plan, body.AlertDefProperties)
	if diags.HasError() {
		return diags
	}
	policy, policyDiags := configuredAccessPolicy(ctx, config)
	diags.Append(policyDiags...)
	body.AccessPolicy = accessPolicyActionForUpdate(policy)
	diags.Append(clearOmittedDescription(ctx, plan, body.AlertDefProperties)...)
	omitRowsAsPermutations(body.AlertDefProperties)
	return diags
}

// omitRowsAsPermutations leaves use_rows_as_permutations out of the request. The API derives it from the
// DataPrime query (true when the query has group-by keys) and overrides a value that disagrees, so clients
// should not send it. A configured value stays in state (keepConfiguredRowsAsPermutations).
func omitRowsAsPermutations(properties *alertapi.AlertDefProperties) {
	if properties != nil && properties.AnalyticsThreshold != nil {
		properties.AnalyticsThreshold.UseRowsAsPermutations = nil
	}
}

var descriptionPath = path.Root("description")

// clearOmittedDescription sends description "" on Replace when the configuration leaves it out. The
// API keeps a stored description that a Replace omits and clears it only for an explicit "", so
// without this a removed description would stay on the alert. Create omits it, because a new alert has
// none to clear; a configured value, "" too, is already in the request.
func clearOmittedDescription(ctx context.Context, plan tfsdk.Plan, properties *alertapi.AlertDefProperties) diag.Diagnostics {
	if properties == nil {
		return nil
	}
	var description types.String
	diags := plan.GetAttribute(ctx, descriptionPath, &description)
	if diags.HasError() || !description.IsNull() {
		return diags
	}
	empty := ""
	properties.Description = &empty
	return diags
}

// setActiveOn sends the configured schedule, and drops what the released request did not hold. A configuration
// without a schedule sends none.
func setActiveOn(ctx context.Context, plan tfsdk.Plan, properties *alertapi.AlertDefProperties) diag.Diagnostics {
	if properties == nil {
		return nil
	}
	var schedule types.Object
	diags := plan.GetAttribute(ctx, path.Root("schedule"), &schedule)
	if diags.HasError() {
		return diags
	}
	activeOn, expandDiags := expandActiveOn(schedule)
	diags.Append(expandDiags...)
	if diags.HasError() {
		return diags
	}
	properties.ActiveOn = activeOn
	dropEmptyNoDataPolicies(reflect.ValueOf(properties))
	return diags
}

// configuredAccessPolicy returns the access_policy the configuration sets: an Optional and
// Computed attribute keeps its state value in the plan, so the plan cannot tell a configured
// policy from one the backend read carried.
func configuredAccessPolicy(ctx context.Context, config tfsdk.Config) (types.String, diag.Diagnostics) {
	var policy types.String
	diags := config.GetAttribute(ctx, path.Root("access_policy"), &policy)
	return policy, diags
}

// accessPolicyForCreate maps the configured access_policy to the plain-string field of the Create
// request: an absent or empty policy is omitted, so the alert is created without one.
func accessPolicyForCreate(policy types.String) *string {
	if policy.IsNull() || policy.IsUnknown() || policy.ValueString() == "" {
		return nil
	}
	return policy.ValueStringPointer()
}

// accessPolicyActionForUpdate maps the configured access_policy to the access policy action of the
// Replace request: a configured value upserts, an explicit "" deletes the remote policy, and an
// attribute that the configuration leaves out sends no action and leaves the remote policy unchanged.
func accessPolicyActionForUpdate(policy types.String) *alertapi.AccessPolicyAction {
	if policy.IsNull() || policy.IsUnknown() {
		return nil
	}
	if policy.ValueString() == "" {
		return &alertapi.AccessPolicyAction{Delete: map[string]interface{}{}}
	}
	return &alertapi.AccessPolicyAction{Upsert: policy.ValueStringPointer()}
}

// dayDelta is the number of calendar days from one time to the other.
func dayDelta(from, to time.Time) int {
	fromDay := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	toDay := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(toDay.Sub(fromDay).Hours() / 24)
}

// scheduleActiveOn is the active_on object of the schedule.
type scheduleActiveOn struct {
	daysOfWeek []string
	startTime  string
	endTime    string
	utcOffset  string
	// timeZone is the IANA name that the times are local to. Empty: the times are read with utcOffset.
	timeZone string
}

// readActiveOn returns the active_on object of a schedule, and false when the schedule is null,
// unknown, or has no active_on.
func readActiveOn(schedule types.Object) (scheduleActiveOn, bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	if schedule.IsNull() || schedule.IsUnknown() {
		return scheduleActiveOn{}, false, nil
	}
	activeOn, ok := schedule.Attributes()["active_on"].(types.Object)
	if !ok || activeOn.IsNull() || activeOn.IsUnknown() {
		return scheduleActiveOn{}, false, nil
	}
	attrs := activeOn.Attributes()
	out := scheduleActiveOn{utcOffset: defaultScheduleOffset}
	out.startTime = stringAttr(attrs["start_time"])
	out.endTime = stringAttr(attrs["end_time"])
	if offset := stringAttr(attrs["utc_offset"]); offset != "" {
		out.utcOffset = offset
	}
	out.timeZone = stringAttr(attrs["time_zone"])
	if days, ok := attrs["days_of_week"].(types.Set); ok {
		for _, element := range days.Elements() {
			out.daysOfWeek = append(out.daysOfWeek, stringAttr(element))
		}
	}
	return out, true, diags
}

func stringAttr(v any) string {
	if s, ok := v.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
		return s.ValueString()
	}
	return ""
}

// expandActiveOn converts the schedule of the configuration to the window of the API. With a time
// zone, the window is the local time as written: the API applies the zone and daylight saving time.
// Without one, the start and the end time are in the configured offset, and the window is in UTC, so
// the days of the week move with the day that the start time falls on in UTC.
func expandActiveOn(schedule types.Object) (*alertapi.ActivitySchedule, diag.Diagnostics) {
	activeOn, ok, diags := readActiveOn(schedule)
	if !ok || diags.HasError() {
		return nil, diags
	}
	if activeOn.timeZone != "" {
		return expandLocalActiveOn(activeOn)
	}
	offsetTime, err := time.Parse(scheduleOffsetFormat, activeOn.utcOffset)
	if err != nil {
		diags.AddError("Failed to parse start time", err.Error())
		return nil, diags
	}
	_, offset := offsetTime.Zone()
	location := time.FixedZone("", offset)
	startTime, err := time.ParseInLocation(scheduleTimeFormat, activeOn.startTime, location)
	if err != nil {
		diags.AddError("Failed to parse start time", err.Error())
	}
	endTime, err := time.ParseInLocation(scheduleTimeFormat, activeOn.endTime, location)
	if err != nil {
		diags.AddError("Failed to parse end time", err.Error())
	}
	if diags.HasError() {
		return nil, diags
	}
	days := make([]alertapi.DayOfWeek, 0, len(activeOn.daysOfWeek))
	for _, day := range activeOn.daysOfWeek {
		days = append(days, alerttypes.DaysOfWeekSchemaToProtoMap[day])
	}
	startUTC, endUTC := startTime.UTC(), endTime.UTC()
	if shift := dayDelta(startTime, startUTC); shift != 0 {
		days = alerttypes.ShiftDaysOfWeek(days, shift)
	}
	startHour, startMinute := int32(startUTC.Hour()), int32(startUTC.Minute())
	endHour, endMinute := int32(endUTC.Hour()), int32(endUTC.Minute())
	return &alertapi.ActivitySchedule{
		DayOfWeek: days,
		StartTime: &alertapi.TimeOfDay{Hours: &startHour, Minutes: &startMinute},
		EndTime:   &alertapi.TimeOfDay{Hours: &endHour, Minutes: &endMinute},
	}, diags
}

// expandLocalActiveOn builds the window of a schedule with a time zone. The times and the days stay as
// written, because the API reads them in that zone.
func expandLocalActiveOn(activeOn scheduleActiveOn) (*alertapi.ActivitySchedule, diag.Diagnostics) {
	var diags diag.Diagnostics
	startTime, err := time.Parse(scheduleTimeFormat, activeOn.startTime)
	if err != nil {
		diags.AddError("Failed to parse start time", err.Error())
	}
	endTime, err := time.Parse(scheduleTimeFormat, activeOn.endTime)
	if err != nil {
		diags.AddError("Failed to parse end time", err.Error())
	}
	if diags.HasError() {
		return nil, diags
	}
	days := make([]alertapi.DayOfWeek, 0, len(activeOn.daysOfWeek))
	for _, day := range activeOn.daysOfWeek {
		days = append(days, alerttypes.DaysOfWeekSchemaToProtoMap[day])
	}
	startHour, startMinute := int32(startTime.Hour()), int32(startTime.Minute())
	endHour, endMinute := int32(endTime.Hour()), int32(endTime.Minute())
	timeZone := activeOn.timeZone
	return &alertapi.ActivitySchedule{
		DayOfWeek: days,
		StartTime: &alertapi.TimeOfDay{Hours: &startHour, Minutes: &startMinute},
		EndTime:   &alertapi.TimeOfDay{Hours: &endHour, Minutes: &endMinute},
		TimeZone:  &timeZone,
	}, diags
}
