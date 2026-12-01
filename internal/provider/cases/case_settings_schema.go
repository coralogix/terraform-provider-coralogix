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

package cases

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	alertSuppressionStrategies = []string{
		"ALERT_SUPPRESSION_STRATEGY_IGNORE",
		"ALERT_SUPPRESSION_STRATEGY_CREATE_CASE",
	}
	casePriorities = []string{
		"CASE_PRIORITY_P1",
		"CASE_PRIORITY_P2",
		"CASE_PRIORITY_P3",
		"CASE_PRIORITY_P4",
		"CASE_PRIORITY_P5",
	}
	indicatorPriorities = []string{
		"INDICATOR_PRIORITY_P1",
		"INDICATOR_PRIORITY_P2",
		"INDICATOR_PRIORITY_P3",
		"INDICATOR_PRIORITY_P4",
		"INDICATOR_PRIORITY_P5",
	}
	kpiTypes = []string{
		"KPI_TYPE_TIME_TO_ACKNOWLEDGE",
		"KPI_TYPE_TIME_TO_RESOLVE",
		"KPI_TYPE_TIME_TO_UPDATE",
	}
)

func durationAttribute(required bool, description string) schema.StringAttribute {
	return schema.StringAttribute{
		Required:            required,
		Optional:            !required,
		CustomType:          timetypes.GoDurationType{},
		MarkdownDescription: description + " A Go duration string such as `600s`, `10m` or `24h`. Values that describe the same duration are equal. An import reads the duration in seconds, such as `86400s`; a configuration in another form then shows one update that changes nothing.",
	}
}

func optionalFalseBool(description string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(false),
		MarkdownDescription: description + " Defaults to `false`.",
	}
}

func caseSettingsSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Version:             0,
		MarkdownDescription: "Coralogix Case settings: a team configuration that decides which alerts open Cases and how Cases move through their lifecycle.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The ID of the Case settings configuration.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "A human-readable name of the configuration. The API cannot clear a name, so removing it replaces the resource.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 4096),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIf(nameRemoved, "Removing name replaces the resource.", "Removing `name` replaces the resource."),
				},
			},
			"global_indicator_settings": globalIndicatorSettingsSchema(),
			"case_lifecycle":            caseLifecycleSchema(),
			"create_time": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The time the configuration was created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"update_time": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The time the configuration was last updated.",
			},
		},
	}
}

func nameRemoved(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = !req.StateValue.IsNull() && req.PlanValue.IsNull() && !req.ConfigValue.IsUnknown()
}

func globalIndicatorSettingsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Which alerts are processed into Cases.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "When `false`, no alerts are processed into Cases.",
			},
			"filtering_conditions": schema.ListNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Conditions an alert must match to be processed. An alert is processed when it matches any condition. Omit to process every alert.",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 1000),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"enabled": optionalFalseBool("Whether this condition is used."),
						"priorities": schema.SetAttribute{
							Optional:            true,
							ElementType:         types.StringType,
							MarkdownDescription: "Alert priorities that match. Omit to match every priority. One of " + quotedList(indicatorPriorities) + ".",
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(1),
								setvalidator.ValueStringsAre(stringvalidator.OneOf(indicatorPriorities...)),
							},
						},
						"entity_labels": schema.SetNestedAttribute{
							Optional:            true,
							MarkdownDescription: "Entity labels that match, as key and value pairs. Omit to match every entity label.",
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(1),
							},
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key": schema.StringAttribute{
										Required:            true,
										MarkdownDescription: "The label key.",
									},
									"value": schema.StringAttribute{
										Required:            true,
										MarkdownDescription: "The label value.",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func caseLifecycleSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "How Cases move through their lifecycle.",
		Attributes: map[string]schema.Attribute{
			"suppression_period":       durationAttribute(true, "The period during which duplicate or related Cases are suppressed."),
			"resolution_snooze_period": durationAttribute(true, "The period after resolution during which new Cases are snoozed."),
			"alert_suppression_strategy": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "How Cases process suppressed alerts. One of " + quotedList(alertSuppressionStrategies) + ".",
				Validators: []validator.String{
					stringvalidator.OneOf(alertSuppressionStrategies...),
				},
			},
			"auto_resolve": schema.SingleNestedAttribute{
				Required:            true,
				MarkdownDescription: "Resolve inactive Cases automatically. The API requires this block; set `enabled = false` to turn it off.",
				Attributes: map[string]schema.Attribute{
					"enabled":         optionalFalseBool("Whether inactive Cases are resolved."),
					"inactive_period": durationAttribute(true, "The period of inactivity after which a Case is resolved."),
				},
			},
			"auto_close": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				MarkdownDescription: "Close resolved Cases automatically. When omitted, the API sets a period of one week. Removing the block keeps the period that the API holds; set the period to change it.",
				Attributes: map[string]schema.Attribute{
					"post_resolution_period": durationAttribute(true, "The period after resolution after which a Case is closed."),
				},
			},
			"kpi": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "KPI breach thresholds by Case priority.",
				Attributes: map[string]schema.Attribute{
					"thresholds": schema.ListNestedAttribute{
						Required:            true,
						MarkdownDescription: "The KPI thresholds.",
						Validators: []validator.List{
							listvalidator.SizeAtLeast(1),
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"enabled": optionalFalseBool("Whether this threshold is used."),
								"priority": schema.StringAttribute{
									Required:            true,
									MarkdownDescription: "The Case priority this threshold applies to. One of " + quotedList(casePriorities) + ".",
									Validators: []validator.String{
										stringvalidator.OneOf(casePriorities...),
									},
								},
								"type": schema.StringAttribute{
									Required:            true,
									MarkdownDescription: "The KPI. One of " + quotedList(kpiTypes) + ".",
									Validators: []validator.String{
										stringvalidator.OneOf(kpiTypes...),
									},
								},
								"threshold": durationAttribute(true, "The elapsed time after which the KPI is breached."),
							},
						},
					},
				},
			},
		},
	}
}

func quotedList(values []string) string {
	return "`" + strings.Join(values, "`, `") + "`"
}
