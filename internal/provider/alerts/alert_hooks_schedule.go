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
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	alertapi "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
	alerttypes "github.com/coralogix/terraform-provider-coralogix/internal/provider/alerts/alert_types"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/alert"
)

// The generated resource reads and writes the schedule as the user wrote it. The only part that it cannot
// state is utc_offset, a Terraform-only attribute: a schedule without time_zone is written to the API in
// UTC, and the user reads it in the offset. These two functions convert days_of_week, start_time and
// end_time between the offset and UTC. They touch no other field of the schedule.

const (
	// scheduleOffsetFormat is the format of the UTC offset of the schedule.
	scheduleOffsetFormat = "Z0700"
	// defaultScheduleOffset is the offset of a schedule that sets none.
	defaultScheduleOffset = "+0000"
)

var scheduleOffsetPath = path.Root("schedule").AtName("active_on").AtName("utc_offset")

// hasTimeZone reports whether the window is local time in an IANA zone. The API applies the zone, so the
// provider sends and reads the window as it is.
func hasTimeZone(window *alertapi.ActivitySchedule) bool {
	return window.TimeZone != nil && *window.TimeZone != ""
}

// scheduleToUTC moves the window of a request from the configured offset to UTC. The days of the week move
// with the day that the start time falls on in UTC.
func scheduleToUTC(ctx context.Context, plan tfsdk.Plan, window *alertapi.ActivitySchedule) diag.Diagnostics {
	if window == nil || hasTimeZone(window) || window.StartTime == nil || window.EndTime == nil {
		return nil
	}
	var offset types.String
	diags := plan.GetAttribute(ctx, scheduleOffsetPath, &offset)
	if diags.HasError() {
		return diags
	}
	zone, err := offsetZone(offset)
	if err != nil {
		diags.AddAttributeError(scheduleOffsetPath, "Invalid UTC Offset", err.Error())
		return diags
	}
	start, end := timeOfDayIn(window.StartTime, zone), timeOfDayIn(window.EndTime, zone)
	startUTC, endUTC := start.UTC(), end.UTC()
	window.DayOfWeek = alerttypes.ShiftDaysOfWeek(window.DayOfWeek, dayDelta(start, startUTC))
	window.StartTime, window.EndTime = apiTimeOfDay(startUTC), apiTimeOfDay(endUTC)
	return diags
}

// scheduleFromUTC shows the window of a response, which the API holds in UTC, in the offset of the model. The
// generated read has set the offset from the plan or the prior state, or to the default.
func scheduleFromUTC(schedule *alert.AlertDefScheduleModel, window *alertapi.ActivitySchedule) diag.Diagnostics {
	if schedule == nil || schedule.ActiveOn == nil || window == nil || hasTimeZone(window) {
		return nil
	}
	activeOn := schedule.ActiveOn
	zone, err := offsetZone(activeOn.UtcOffset)
	if err != nil {
		return diag.Diagnostics{diag.NewAttributeErrorDiagnostic(scheduleOffsetPath, "Invalid UTC Offset", err.Error())}
	}
	startUTC, endUTC := timeOfDayIn(window.StartTime, time.UTC), timeOfDayIn(window.EndTime, time.UTC)
	start, end := startUTC.In(zone), endUTC.In(zone)
	days := alerttypes.ShiftDaysOfWeek(window.DayOfWeek, dayDelta(startUTC, start))
	dayValues := make([]attr.Value, 0, len(days))
	for _, day := range days {
		dayValues = append(dayValues, types.StringValue(alerttypes.DaysOfWeekProtoToSchemaMap[day]))
	}
	daySet, diags := types.SetValue(types.StringType, dayValues)
	if diags.HasError() {
		return diags
	}
	activeOn.DayOfWeek = daySet
	activeOn.StartTime = types.StringValue(start.Format("15:04"))
	activeOn.EndTime = types.StringValue(end.Format("15:04"))
	return diags
}

// offsetZone returns the fixed zone of a UTC offset such as -0700. A null or unknown offset is the default.
func offsetZone(offset types.String) (*time.Location, error) {
	text := defaultScheduleOffset
	if !offset.IsNull() && !offset.IsUnknown() && offset.ValueString() != "" {
		text = offset.ValueString()
	}
	parsed, err := time.Parse(scheduleOffsetFormat, text)
	if err != nil {
		return nil, fmt.Errorf("UTC offset %v is not valid", text)
	}
	name, seconds := parsed.Zone()
	return time.FixedZone(name, seconds), nil
}

// timeOfDayIn returns the time of day in a day that an offset can shift to the next or the previous one. A
// missing time, or a missing number of it, is zero: the API leaves out a zero.
func timeOfDayIn(t *alertapi.TimeOfDay, zone *time.Location) time.Time {
	var hours, minutes int
	if t != nil && t.Hours != nil {
		hours = int(*t.Hours)
	}
	if t != nil && t.Minutes != nil {
		minutes = int(*t.Minutes)
	}
	return time.Date(2021, 2, 1, hours, minutes, 0, 0, zone)
}

func apiTimeOfDay(t time.Time) *alertapi.TimeOfDay {
	hours, minutes := int32(t.Hour()), int32(t.Minute())
	return &alertapi.TimeOfDay{Hours: &hours, Minutes: &minutes}
}

// dayDelta is the number of calendar days from one time to the other.
func dayDelta(from, to time.Time) int {
	fromDay := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	toDay := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(toDay.Sub(fromDay).Hours() / 24)
}
