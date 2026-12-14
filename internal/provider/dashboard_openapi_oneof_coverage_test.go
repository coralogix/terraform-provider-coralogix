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

package provider

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	dashboardservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/dashboard_service"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/dashboards"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

type dashboardOneOfCoverageStatus string
type dashboardOneOfSupportDecision string

const (
	dashboardOneOfAcceptanceCovered dashboardOneOfCoverageStatus = "acceptance-covered"
	dashboardOneOfAcceptanceGap     dashboardOneOfCoverageStatus = "acceptance-gap"
	dashboardOneOfAPIOnly           dashboardOneOfCoverageStatus = "api-only"
	dashboardOneOfLegacyMigration   dashboardOneOfCoverageStatus = "legacy-migration"

	dashboardOneOfContentJSONSupported dashboardOneOfSupportDecision = "content-json-create-update-supported"
	dashboardOneOfStructuredRejected   dashboardOneOfSupportDecision = "structured-configuration-rejected"
	dashboardOneOfReadHydratable       dashboardOneOfSupportDecision = "backend-read-hydratable"
	dashboardOneOfReadRejected         dashboardOneOfSupportDecision = "backend-read-rejected"
	dashboardOneOfOutsideCRUD          dashboardOneOfSupportDecision = "outside-provider-crud"
	dashboardOneOfLegacyOnly           dashboardOneOfSupportDecision = "legacy-migration-only"

	dashboardNoProviderPath = "not exposed by the structured coralogix_dashboard schema"

	dashboardContentJSONGeneratedOneOfContractTestName = "TestDashboardContentJSONGeneratedOneOfBranchContract"
	dashboardStructuredRejectionContractTestName       = "TestDashboardStructuredConfigurationHasNoDeprecatedTextboxDefaults"
	dashboardAutoRefreshRoundTripTestName              = "TestDashboardAutoRefreshEveryIntervalRoundTrip"
	dashboardOutsideCRUDContractTestName               = "TestDashboardOutsideCRUDOneOfContract"
)

type dashboardOneOfBranchCoverage struct {
	ProviderPath        string
	FixtureOrTest       string
	Status              dashboardOneOfCoverageStatus
	SupportDecision     dashboardOneOfSupportDecision
	ImportHydration     bool
	DataSourceHydration bool
	Explanation         string
}

type dashboardOneOfModelCoverage struct {
	ProtoSource    string
	Reconciliation string
	Branches       map[string]dashboardOneOfBranchCoverage
}

// Coverage policy:
//   - acceptance-covered: a structured provider branch is exercised through apply/read/import.
//   - acceptance-gap: the structured provider supports create and read hydration, but no branch-specific acceptance fixture exists.
//   - api-only: the generated API branch is not safely creatable through the structured provider. Hydration is recorded separately.
//   - legacy-migration: the branch is accepted only for old state/backend normalization and is not valid new configuration.
//
// A generated model or branch with no row here is not an error. The generated
// acceptance test TestAccCoralogixResourceDashboardGenerated sets every oneOf arm,
// so it covers that arm. Rows stay only for exceptions and for recorded decisions.
// A row for a model or branch that the SDK no longer has still fails.
//
// Enum values are deliberately absent. This manifest contains generated oneOf
// branches only; enum exhaustiveness belongs in unit/table tests unless selecting
// the value changes the generated request shape.
var dashboardOpenAPIOneOfCoverage = dashboardOpenAPIOneOfCoverageManifest()

// Tests classified here must use the enforced create/read/update/import/destroy
// lifecycle in addition to satisfying the broader acceptance-covered policy.
var dashboardStructuredAcceptanceLifecycleTests = []string{
	dashboardOpenAPILogsQueryTestName,
	dashboardOpenAPIMetricsQueryTestName,
	dashboardOpenAPISpansQueryTestName,
	dashboardOpenAPIDataPrimeQueryTestName,
	dashboardOpenAPINestedPresentationTestName,
	dashboardOpenAPILogsAggregationTestName,
	dashboardOpenAPISpansAndFiltersTestName,
	dashboardOpenAPIVariablesTestName,
	dashboardOpenAPIAnnotationsTestName,
	dashboardOpenAPITransitionTestName,
	dashboardOpenAPIDynamicStatTestName,
	dashboardOpenAPIDynamicStatCardTestName,
	dashboardOpenAPIDynamicGaugePieTestName,
	dashboardOpenAPIDynamicTimeSeriesTestName,
	dashboardOpenAPIDynamicBarsTestName,
	dashboardOpenAPIDynamicTableTestName,
	dashboardOpenAPIDynamicTimeSeriesTestName,
	dashboardOpenAPIDynamicGeoHeatTestName,
}

func covered(path, testName string) dashboardOneOfBranchCoverage {
	return dashboardOneOfBranchCoverage{
		ProviderPath:        path,
		FixtureOrTest:       testName,
		Status:              dashboardOneOfAcceptanceCovered,
		ImportHydration:     true,
		DataSourceHydration: true,
	}
}

func gap(path string) dashboardOneOfBranchCoverage {
	return dashboardOneOfBranchCoverage{
		ProviderPath:        path,
		Status:              dashboardOneOfAcceptanceGap,
		ImportHydration:     true,
		DataSourceHydration: true,
	}
}

func apiOnly(path string, hydration bool, explanation string) dashboardOneOfBranchCoverage {
	return dashboardOneOfBranchCoverage{
		ProviderPath:        path,
		FixtureOrTest:       dashboardContentJSONGeneratedOneOfContractTestName,
		Status:              dashboardOneOfAPIOnly,
		SupportDecision:     dashboardOneOfContentJSONSupported,
		ImportHydration:     hydration,
		DataSourceHydration: hydration,
		Explanation:         explanation,
	}
}

func structuredRejected(path, explanation string) dashboardOneOfBranchCoverage {
	return dashboardOneOfBranchCoverage{
		ProviderPath:    path,
		FixtureOrTest:   dashboardStructuredRejectionContractTestName,
		Status:          dashboardOneOfAPIOnly,
		SupportDecision: dashboardOneOfStructuredRejected,
		Explanation:     explanation,
	}
}

func outsideCRUD(path, explanation string) dashboardOneOfBranchCoverage {
	return dashboardOneOfBranchCoverage{
		ProviderPath:    path,
		FixtureOrTest:   dashboardOutsideCRUDContractTestName,
		Status:          dashboardOneOfAPIOnly,
		SupportDecision: dashboardOneOfOutsideCRUD,
		Explanation:     explanation,
	}
}

func observedAPIOnly(path, testName string, hydration bool, explanation string) dashboardOneOfBranchCoverage {
	coverage := apiOnly(path, hydration, explanation)
	coverage.FixtureOrTest = testName
	return coverage
}

func legacyMigration(path, testName, explanation string) dashboardOneOfBranchCoverage {
	return dashboardOneOfBranchCoverage{
		ProviderPath:        path,
		FixtureOrTest:       testName,
		Status:              dashboardOneOfLegacyMigration,
		SupportDecision:     dashboardOneOfLegacyOnly,
		ImportHydration:     true,
		DataSourceHydration: true,
		Explanation:         explanation,
	}
}

func apiOnlyModel(protoSource, explanation string, branches ...string) dashboardOneOfModelCoverage {
	result := dashboardOneOfModelCoverage{
		ProtoSource: protoSource,
		Branches:    make(map[string]dashboardOneOfBranchCoverage, len(branches)),
	}
	for _, branch := range branches {
		result.Branches[branch] = apiOnly(dashboardNoProviderPath, false, explanation)
	}
	return result
}

func outsideCRUDModel(protoSource, explanation string, branches ...string) dashboardOneOfModelCoverage {
	result := dashboardOneOfModelCoverage{
		ProtoSource: protoSource,
		Branches:    make(map[string]dashboardOneOfBranchCoverage, len(branches)),
	}
	for _, branch := range branches {
		result.Branches[branch] = outsideCRUD(dashboardNoProviderPath, explanation)
	}
	return result
}

func observedAPIOnlyModel(protoSource, explanation, testName string, observed []string, branches ...string) dashboardOneOfModelCoverage {
	result := apiOnlyModel(protoSource, explanation, branches...)
	for _, branch := range observed {
		coverage, ok := result.Branches[branch]
		if !ok {
			panic("observed API-only branch is absent from model: " + branch)
		}
		coverage.FixtureOrTest = testName
		result.Branches[branch] = coverage
	}
	return result
}

func dashboardOpenAPIOneOfCoverageManifest() map[string]dashboardOneOfModelCoverage {
	const (
		widget        = "layout.sections[*].rows[*].widgets[*].definition"
		variable      = "variables[*].definition.multi_select"
		variableQuery = variable + ".source.query.query"
		filter        = widget + ".*.query.*.filters[*]"
		dynamicWidget = widget + ".dynamic"
		dynamicQuery  = dynamicWidget + ".query_definitions[*].query"
		statCard      = dynamicWidget + ".visualization.stat_card"
		geomap        = dynamicWidget + ".visualization.geomap"
		heatmap       = dynamicWidget + ".visualization.heatmap"
		table         = dynamicWidget + ".visualization.table"
	)

	visualization := observedAPIOnlyModel(
		"ast/widgets/dynamic.proto#Dynamic.Visualization.value",
		"the structured provider does not model these visualizations of WidgetDefinition.dynamic; they stay content_json-only, and import and data-source reads reject them instead of writing partial structured state",
		dashboardContentJSONDynamicQueriesTableTestName,
		[]string{"table"},
		"table", "timeSeriesLines", "timeSeriesBars", "gauge", "hexagonBins", "pieChart", "horizontalBars", "verticalBars", "heatmap", "geomap", "timeSeriesLinesMulti", "verticalBarsMulti", "horizontalBarsMulti",
		"table", "gauge", "hexagonBins", "pieChart", "horizontalBars", "verticalBars", "heatmap", "geomap", "verticalBarsMulti", "horizontalBarsMulti", "statCard",
	)
	visualization.Branches["stat"] = covered(dynamicWidget+".visualization.stat", dashboardOpenAPIDynamicStatTestName)
	visualization.Branches["statCard"] = covered(statCard, dashboardOpenAPIDynamicStatCardTestName)
	visualization.Branches["gauge"] = covered(dynamicWidget+".visualization.gauge", dashboardOpenAPIDynamicGaugePieTestName)
	visualization.Branches["pieChart"] = covered(dynamicWidget+".visualization.pie_chart", dashboardOpenAPIDynamicGaugePieTestName)
	visualization.Branches["timeSeriesLines"] = covered(dynamicWidget+".visualization.time_series_lines", dashboardOpenAPIDynamicTimeSeriesTestName)
	visualization.Branches["timeSeriesLinesMulti"] = covered(dynamicWidget+".visualization.time_series_lines_multi", dashboardOpenAPIDynamicTimeSeriesTestName)
	visualization.Branches["timeSeriesBars"] = covered(dynamicWidget+".visualization.time_series_bars", dashboardOpenAPIDynamicTimeSeriesTestName)
	visualization.Branches["verticalBars"] = covered(dynamicWidget+".visualization.vertical_bars", dashboardOpenAPIDynamicBarsTestName)
	visualization.Branches["verticalBarsMulti"] = covered(dynamicWidget+".visualization.vertical_bars_multi", dashboardOpenAPIDynamicBarsTestName)
	visualization.Branches["horizontalBars"] = covered(dynamicWidget+".visualization.horizontal_bars", dashboardOpenAPIDynamicBarsTestName)
	visualization.Branches["horizontalBarsMulti"] = covered(dynamicWidget+".visualization.horizontal_bars_multi", dashboardOpenAPIDynamicBarsTestName)
	visualization.Branches["table"] = covered(table, dashboardOpenAPIDynamicTableTestName)
	visualization.Branches["timeSeriesLines"] = covered(dynamicWidget+".visualization.time_series_lines", dashboardOpenAPIDynamicTimeSeriesTestName)
	visualization.Branches["timeSeriesLinesMulti"] = covered(dynamicWidget+".visualization.time_series_lines_multi", dashboardOpenAPIDynamicTimeSeriesTestName)
	visualization.Branches["timeSeriesBars"] = covered(dynamicWidget+".visualization.time_series_bars", dashboardOpenAPIDynamicTimeSeriesTestName)
	visualization.Branches["hexagonBins"] = covered(dynamicWidget+".visualization.hexagon_bins", dashboardOpenAPIDynamicGeoHeatTestName)
	visualization.Branches["heatmap"] = covered(dynamicWidget+".visualization.heatmap", dashboardOpenAPIDynamicGeoHeatTestName)
	visualization.Branches["geomap"] = covered(dynamicWidget+".visualization.geomap", dashboardOpenAPIDynamicGeoHeatTestName)

	return map[string]dashboardOneOfModelCoverage{
		"ActionDefinition": {
			ProtoSource: "common/action.proto#ActionDefinition.type",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"customAction": covered("layout.sections[*].rows[*].widgets[*].custom_actions", "TestAccCoralogixResourceDashboardWidgetCustomActions"),
				"goToDashboardAction": apiOnly(dashboardNoProviderPath, false,
					"the Coralogix UI's custom action form offers a name and a URL only, so this branch is unreachable through the product; a URL pointing at another dashboard achieves the same"),
			},
		},
		"AnnotationSource": {
			ProtoSource: "ast/annotations/annotation.proto#Annotation.Source.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"metrics":         covered("annotations[*].source.metrics", dashboardOpenAPIAnnotationsTestName),
				"logs":            covered("annotations[*].source.logs", dashboardOpenAPIAnnotationsTestName),
				"spans":           covered("annotations[*].source.spans", dashboardOpenAPIAnnotationsTestName),
				"manual":          covered("annotations[*].source.manual", dashboardOpenAPIAnnotationsTestName),
				"dataprime":       covered("annotations[*].source.dataprime", "TestAccCoralogixResourceDashboardDataprimeAnnotation"),
				"eventRecurrence": covered("annotations[*].source.event_recurrence", "TestAccCoralogixResourceDashboardEventRecurrenceAnnotation"),
			},
		},
		"AnnotationWidgetScope": apiOnlyModel(
			"ast/annotations/annotation.proto#Annotation.WidgetScope.value",
			"Annotation.scope is absent from DashboardAnnotationModel and the annotation schema/converters",
			"allWidgets", "specificWidgets",
		),
		"BarChartQuery": {
			ProtoSource: "ast/widgets/bar_chart.proto#BarChart.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logs":      covered(widget+".bar_chart.query.logs", dashboardOpenAPILogsQueryTestName),
				"spans":     covered(widget+".bar_chart.query.spans", dashboardOpenAPISpansQueryTestName),
				"metrics":   covered(widget+".bar_chart.query.metrics", dashboardOpenAPIMetricsQueryTestName),
				"dataprime": covered(widget+".bar_chart.query.data_prime", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"CheckDashboardRequestDataStructure": outsideCRUDModel(
			"services/dashboard_check.proto#CheckDashboardRequest.source",
			"the provider CRUD client does not invoke the dashboard-check endpoint",
			"dashboard", "dashboardId",
		),
		"ColorLabelMapping": {
			ProtoSource: "ast/widgets/common/color_label_mapping.proto#ColorLabelMapping.mapping_type",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"range": covered(statCard+".color_label_mapping.range", dashboardOpenAPIDynamicStatCardTestName),
				"value": covered(statCard+".color_label_mapping.value", dashboardOpenAPIDynamicStatCardTestName),
				"regex": covered(statCard+".color_label_mapping.regex", dashboardOpenAPIDynamicStatCardTestName),
			},
		},
		"ColorsBy": {
			ProtoSource: "ast/widgets/common/colors_by.proto#ColorsBy.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"stack":       covered(widget+".{bar_chart,horizontal_bar_chart}.colors_by=stack", dashboardOpenAPINestedPresentationTestName),
				"groupBy":     covered(widget+".{bar_chart,horizontal_bar_chart}.colors_by=group_by", dashboardOpenAPINestedPresentationTestName),
				"aggregation": covered(widget+".{bar_chart,horizontal_bar_chart}.colors_by=aggregation", dashboardOpenAPINestedPresentationTestName),
				"query":       covered(widget+".{bar_chart,horizontal_bar_chart}.colors_by=query", dashboardOpenAPINestedPresentationTestName),
				"category":    covered(widget+".{bar_chart,horizontal_bar_chart}.colors_by=category", dashboardOpenAPINestedPresentationTestName),
			},
		},
		"Dashboard": {
			ProtoSource:    "ast/dashboard.proto#Dashboard.auto_refresh + ast/dashboard.proto#Dashboard.time_frame",
			Reconciliation: "the OpenAPI generator places both protobuf oneofs on the single Dashboard REST model",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"off":               covered("auto_refresh.type=off", dashboardOpenAPIBackendHydrationTestName),
				"twoMinutes":        covered("auto_refresh.type=two_minutes", dashboardOpenAPINestedPresentationTestName),
				"fiveMinutes":       covered("auto_refresh.type=five_minutes", dashboardOpenAPINestedPresentationTestName),
				"oneMinute":         covered("auto_refresh.type=one_minute", dashboardAutoRefreshRoundTripTestName),
				"fifteenMinutes":    covered("auto_refresh.type=fifteen_minutes", dashboardAutoRefreshRoundTripTestName),
				"absoluteTimeFrame": covered("time_frame.absolute", dashboardOpenAPIBackendHydrationTestName),
				"relativeTimeFrame": covered("time_frame.relative", "TestAccCoralogixResourceDashboard"),
			},
		},
		"DataTableQuery": {
			ProtoSource: "ast/widgets/data_table.proto#DataTable.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logs":      covered(widget+".data_table.query.logs", dashboardOpenAPILogsQueryTestName),
				"spans":     covered(widget+".data_table.query.spans", dashboardOpenAPISpansQueryTestName),
				"metrics":   covered(widget+".data_table.query.metrics", dashboardOpenAPIMetricsQueryTestName),
				"dataprime": covered(widget+".data_table.query.data_prime", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"DataprimeSourceStrategy": {
			ProtoSource: "ast/annotations/annotation.proto#Annotation.DataprimeSource.Strategy.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"instant":  covered("annotations[*].source.dataprime.strategy.instant", "TestAccCoralogixResourceDashboardDataprimeAnnotation"),
				"range":    covered("annotations[*].source.dataprime.strategy.range", "TestAccCoralogixResourceDashboardDataprimeAnnotation"),
				"duration": covered("annotations[*].source.dataprime.strategy.duration", "TestAccCoralogixResourceDashboardDataprimeAnnotation"),
			},
		},
		"DisplayNameTemplateVariable": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.PropertyLinks.StatCard.StatVisualElement.DisplayNameTemplateVariable.source",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"observationField": covered(statCard+".*.template_variables[*].observation_field", dashboardOpenAPIDynamicStatCardTestName),
				"mappedValues":     covered(statCard+".*.template_variables[*].mapped_values", dashboardOpenAPIDynamicStatCardTestName),
			},
		},
		"DynamicQuery": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logs":      covered(dynamicQuery+".logs", dashboardOpenAPIDynamicStatTestName),
				"spans":     covered(dynamicQuery+".spans", dashboardOpenAPIDynamicStatTestName),
				"metrics":   covered(dynamicQuery+".metrics", dashboardOpenAPIDynamicStatTestName),
				"dataprime": covered(dynamicQuery+".data_prime", dashboardOpenAPIDynamicStatTestName),
			},
		},
		"EqualsSelection": {
			ProtoSource: "ast/filters/filter.proto#Filter.Equals.Selection.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"all":  covered(filter+".operator.selected_values=[]", dashboardOpenAPISpansAndFiltersTestName),
				"list": covered(filter+".operator.selected_values", "TestAccCoralogixResourceDashboard"),
			},
		},
		"EventRecurrenceSourceStrategy": {
			ProtoSource: "ast/annotations/annotation.proto#Annotation.EventRecurrenceSource.Strategy.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"instant":  covered("annotations[*].source.event_recurrence.strategy.instant", "TestAccCoralogixResourceDashboardEventRecurrenceAnnotation"),
				"duration": covered("annotations[*].source.event_recurrence.strategy.duration", "TestAccCoralogixResourceDashboardEventRecurrenceAnnotation"),
			},
		},
		"FilterOperator": {
			ProtoSource: "ast/filters/filter.proto#Filter.Operator.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"equals":    covered(filter+".operator.type=equals", "TestAccCoralogixResourceDashboard"),
				"notEquals": covered(filter+".operator.type=not_equals", dashboardOpenAPISpansAndFiltersTestName),
			},
		},
		"FilterPathAndValues": {
			ProtoSource:    "com/coralogixapis/events/v3/events_query_filter.proto#FilterPathAndValues.values",
			Reconciliation: "this guarded REST union is imported through dashboard query models; its protobuf declaration is outside dashboards/v1 and replaces no dashboard-local generated model",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"multipleValues": outsideCRUD(dashboardNoProviderPath, "the imported events-v3 filter structure is not reachable from Dashboard CRUD request or response models"),
				"filters":        outsideCRUD(dashboardNoProviderPath, "the imported events-v3 filter structure is not reachable from Dashboard CRUD request or response models"),
			},
		},
		"FilterSource": {
			ProtoSource: "ast/filters/filter.proto#Filter.Source.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logs":    covered(widget+".*.query.data_prime.filters[*].logs", dashboardOpenAPIDataPrimeQueryTestName),
				"spans":   covered(widget+".*.query.data_prime.filters[*].spans", dashboardOpenAPIDataPrimeQueryTestName),
				"metrics": covered(widget+".*.query.data_prime.filters[*].metrics", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"GaugeQuery": {
			ProtoSource: "ast/widgets/gauge.proto#Gauge.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"metrics":   covered(widget+".gauge.query.metrics", dashboardOpenAPIBackendHydrationTestName),
				"logs":      covered(widget+".gauge.query.logs", dashboardOpenAPILogsQueryTestName),
				"spans":     covered(widget+".gauge.query.spans", dashboardOpenAPISpansQueryTestName),
				"dataprime": covered(widget+".gauge.query.data_prime", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"GeomapAggregation": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.PropertyLinks.Geomap.GeomapAggregation.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"count": covered(geomap+".aggregation.count", dashboardOpenAPIDynamicGeoHeatTestName),
				"sum":   covered(geomap+".aggregation.sum", dashboardOpenAPIDynamicGeoHeatTestName),
				// min, max and avg share the field-based conversion that sum
				// exercises, but no test sets them.
				"min": gap(geomap + ".aggregation.min"),
				"max": gap(geomap + ".aggregation.max"),
				"avg": gap(geomap + ".aggregation.avg"),
			},
		},
		"GeomapColor": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.PropertyLinks.Geomap.GeomapColor.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"size":       covered(geomap+".color.size", dashboardOpenAPIDynamicGeoHeatTestName),
				"colorRange": covered(geomap+".color.color_range", dashboardOpenAPIDynamicGeoHeatTestName),
			},
		},
		"GeomapFieldConfig": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.PropertyLinks.Geomap.GeomapFieldConfig.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"coordinateConfig": covered(geomap+".config.coordinate_config", dashboardOpenAPIDynamicGeoHeatTestName),
				"awsRegionConfig":  covered(geomap+".config.aws_region_config", dashboardOpenAPIDynamicGeoHeatTestName),
				"ibmRegionConfig":  gap(geomap + ".config.ibm_region_config"),
				"allRegionConfig":  gap(geomap + ".config.all_region_config"),
			},
		},
		"Heatmap": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.PropertyLinks.Heatmap.color_config",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"preset":     gap(heatmap + ".preset"),
				"colorRange": covered(heatmap+".color_range", dashboardOpenAPIDynamicGeoHeatTestName),
			},
		},
		"HexagonQuery": {
			ProtoSource: "ast/widgets/hexagon.proto#Hexagon.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"metrics":   covered(widget+".hexagon.query.metrics", dashboardOpenAPIMetricsQueryTestName),
				"logs":      covered(widget+".hexagon.query.logs", dashboardOpenAPILogsQueryTestName),
				"spans":     covered(widget+".hexagon.query.spans", dashboardOpenAPISpansQueryTestName),
				"dataprime": covered(widget+".hexagon.query.data_prime", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"HorizontalBarChartQuery": {
			ProtoSource: "ast/widgets/horizontal_bar_chart.proto#HorizontalBarChart.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logs":      covered(widget+".horizontal_bar_chart.query.logs", dashboardOpenAPILogsQueryTestName),
				"spans":     covered(widget+".horizontal_bar_chart.query.spans", dashboardOpenAPISpansQueryTestName),
				"metrics":   covered(widget+".horizontal_bar_chart.query.metrics", dashboardOpenAPIMetricsQueryTestName),
				"dataprime": covered(widget+".horizontal_bar_chart.query.data_prime", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"HorizontalBarChartYAxisViewBy": {
			ProtoSource: "ast/widgets/horizontal_bar_chart.proto#HorizontalBarChart.YAxisViewBy.y_axis_view",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"category": covered(widget+".horizontal_bar_chart.y_axis_view_by=category", dashboardOpenAPINestedPresentationTestName),
				"value":    covered(widget+".horizontal_bar_chart.y_axis_view_by=value", dashboardOpenAPINestedPresentationTestName),
			},
		},
		"IntervalResolution": apiOnlyModel(
			"ast/widgets/common/interval_resolution.proto#IntervalResolution.value",
			"the REST intervalResolution field is distinct from the legacy line-chart resolution block used by the provider and is ignored by both converters",
			"auto", "manual",
		),
		"LineChartQuery": {
			ProtoSource: "ast/widgets/line_chart.proto#LineChart.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logs":      covered(widget+".line_chart.query_definitions[*].query.logs", dashboardOpenAPILogsQueryTestName),
				"metrics":   covered(widget+".line_chart.query_definitions[*].query.metrics", dashboardOpenAPIMetricsQueryTestName),
				"spans":     covered(widget+".line_chart.query_definitions[*].query.spans", dashboardOpenAPISpansQueryTestName),
				"dataprime": covered(widget+".line_chart.query_definitions[*].query.data_prime", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"LogsAggregation": {
			ProtoSource: "common/logs_aggregation.proto#LogsAggregation.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"count":         covered(widget+".*.query.logs.aggregation.type=count", "TestAccCoralogixResourceDashboard"),
				"countDistinct": covered(widget+".*.query.logs.aggregation.type=count_distinct", dashboardOpenAPILogsAggregationTestName),
				"sum":           covered(widget+".*.query.logs.aggregation.type=sum", dashboardOpenAPILogsAggregationTestName),
				"average":       covered(widget+".*.query.logs.aggregation.type=avg", dashboardOpenAPILogsAggregationTestName),
				"min":           covered(widget+".*.query.logs.aggregation.type=min", dashboardOpenAPILogsAggregationTestName),
				"max":           covered(widget+".*.query.logs.aggregation.type=max", dashboardOpenAPILogsAggregationTestName),
				"percentile":    covered(widget+".*.query.logs.aggregation.type=percentile", dashboardOpenAPILogsAggregationTestName),
			},
		},
		"LogsSourceStrategy": {
			ProtoSource: "ast/annotations/annotation.proto#Annotation.LogsSource.Strategy.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"instant":  covered("annotations[*].source.logs.strategy.instant", dashboardOpenAPIAnnotationsTestName),
				"range":    covered("annotations[*].source.logs.strategy.range", dashboardOpenAPIAnnotationsTestName),
				"duration": covered("annotations[*].source.logs.strategy.duration", dashboardOpenAPIAnnotationsTestName),
			},
		},
		"ManualSourceStrategy": {
			ProtoSource: "ast/annotations/annotation.proto#Annotation.ManualSource.Strategy.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"instant": covered("annotations[*].source.manual.strategy.instant", dashboardOpenAPIAnnotationsTestName),
				"range":   covered("annotations[*].source.manual.strategy.range", "TestAccCoralogixResourceDashboardManualAnnotation"),
			},
		},
		"MinMax": {
			ProtoSource: "ast/widgets/common/min_max.proto#MinMax.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"auto":   covered(statCard+".color_label_mapping.range.min_max.auto", dashboardOpenAPIDynamicStatCardTestName),
				"custom": covered(statCard+".color_label_mapping.range.min_max.custom", dashboardOpenAPIDynamicStatCardTestName),
			},
		},
		"MultiSelectQuery": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logsQuery":    covered(variableQuery+".logs", dashboardOpenAPIVariablesTestName),
				"metricsQuery": covered(variableQuery+".metrics", "TestAccCoralogixResourceDashboard"),
				"spansQuery":   covered(variableQuery+".spans", dashboardOpenAPIVariablesTestName),
			},
		},
		"MultiSelectSelection": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Selection.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"all":  covered(variable+".selected_values=[]", dashboardOpenAPIVariablesTestName),
				"list": covered(variable+".selected_values", "TestAccCoralogixResourceDashboard"),
			},
		},
		"MultiSelectSource": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Source.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logsPath":     covered(variable+".source.logs_path", dashboardOpenAPIVariablesTestName),
				"metricLabel":  covered(variable+".source.metric_label", dashboardOpenAPIVariablesTestName),
				"constantList": covered(variable+".source.constant_list", "TestAccCoralogixResourceDashboard"),
				"spanField":    covered(variable+".source.span_field", dashboardOpenAPIVariablesTestName),
				"query":        covered(variable+".source.query", "TestAccCoralogixResourceDashboard"),
			},
		},
		"MultiStringValue": {
			ProtoSource: "ast/variables_v2/variable_value.proto#VariableValueV2.MultiStringValue.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"all":         covered("variables_v2[*].value.multi_string.all", "TestAccCoralogixResourceDashboardVariablesV2MultiStringAll"),
				"list":        covered("variables_v2[*].value.multi_string.list", "TestAccCoralogixResourceDashboardVariablesV2Promql"),
				"selectedAll": covered("variables_v2[*].value.multi_string.selected_all", "TestAccCoralogixResourceDashboardVariablesV2LogsFieldValue"),
			},
		},
		"PieChartQuery": {
			ProtoSource: "ast/widgets/pie_chart.proto#PieChart.Query.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logs":      covered(widget+".pie_chart.query.logs", dashboardOpenAPILogsQueryTestName),
				"spans":     covered(widget+".pie_chart.query.spans", dashboardOpenAPISpansQueryTestName),
				"metrics":   covered(widget+".pie_chart.query.metrics", dashboardOpenAPIMetricsQueryTestName),
				"dataprime": covered(widget+".pie_chart.query.data_prime", dashboardOpenAPIDataPrimeQueryTestName),
			},
		},
		"PropertyDefinition": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.Table.PropertyDefinition.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"thresholds":        covered(table+".rules[*].properties[*].definition.thresholds", dashboardOpenAPIDynamicTableTestName),
				"alignment":         covered(table+".rules[*].properties[*].definition.alignment", dashboardOpenAPIDynamicTableTestName),
				"units":             covered(table+".rules[*].properties[*].definition.units", dashboardOpenAPIDynamicTableTestName),
				"regexExtract":      covered(table+".rules[*].properties[*].definition.regex_extract", dashboardOpenAPIDynamicTableTestName),
				"link":              covered(table+".rules[*].properties[*].definition.link", dashboardOpenAPIDynamicTableTestName),
				"valuesAlias":       covered(table+".rules[*].properties[*].definition.values_alias", dashboardOpenAPIDynamicTableTestName),
				"valuesMapping":     covered(table+".rules[*].properties[*].definition.values_mapping", dashboardOpenAPIDynamicTableTestName),
				"columnDisplayName": covered(table+".rules[*].properties[*].definition.column_display_name", dashboardOpenAPIDynamicTableTestName),
			},
		},
		"QueryLogsQueryType": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Query.LogsQuery.Type.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"fieldName":  covered(variableQuery+".logs.field_name", dashboardOpenAPIVariablesTestName),
				"fieldValue": covered(variableQuery+".logs.field_value", dashboardOpenAPIVariablesTestName),
			},
		},
		"QueryMetricsQueryOperator": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Query.MetricsQuery.Operator.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"equals":    covered(variableQuery+".metrics.*.label_filters[*].operator.type=equals", "TestAccCoralogixResourceDashboard"),
				"notEquals": covered(variableQuery+".metrics.*.label_filters[*].operator.type=not_equals", dashboardOpenAPIVariablesTestName),
			},
		},
		"QueryMetricsQueryStringOrVariable": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Query.MetricsQuery.StringOrVariable.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"stringValue":  covered(variableQuery+".metrics.*.*.string_value", dashboardOpenAPIVariablesTestName),
				"variableName": covered(variableQuery+".metrics.*.*.variable_name", dashboardOpenAPIVariablesTestName),
			},
		},
		"QueryMetricsQueryType": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Query.MetricsQuery.Type.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"metricName": covered(variableQuery+".metrics.metric_name", dashboardOpenAPIVariablesTestName),
				"labelName":  covered(variableQuery+".metrics.label_name", dashboardOpenAPIVariablesTestName),
				"labelValue": covered(variableQuery+".metrics.label_value", dashboardOpenAPIVariablesTestName),
			},
		},
		"QuerySourceLogsQueryType": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.QuerySource.LogsQuery.Type.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"fieldName":  apiOnly(dashboardNoProviderPath, false, "variables_v2 logs_query type schema only exposes field_value"),
				"fieldValue": covered("variables_v2[*].source.query.logs_query.type.field_value", "TestAccCoralogixResourceDashboardVariablesV2LogsFieldValue"),
			},
		},
		"QuerySourceMetricsQueryOperator": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.QuerySource.MetricsQuery.Operator.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"equals":    covered("variables_v2[*].source.query.metrics_query.type.label_value.label_filters[*].operator", "TestAccCoralogixResourceDashboardVariablesV2MetricsLabelValue"),
				"notEquals": covered("variables_v2[*].source.query.metrics_query.type.label_value.label_filters[*].operator", "TestAccCoralogixResourceDashboardVariablesV2MetricsLabelValue"),
			},
		},
		"QuerySourceMetricsQueryStringOrVariable": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.QuerySource.MetricsQuery.StringOrVariable.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"stringValue":  covered("variables_v2[*].source.query.metrics_query.*.string_value", "TestAccCoralogixResourceDashboardVariablesV2MetricsLabelValue"),
				"variableName": covered("variables_v2[*].source.query.metrics_query.*.variable_name", "TestAccCoralogixResourceDashboardVariablesV2MetricsLabelValue"),
			},
		},
		"QuerySourceMetricsQueryType": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.QuerySource.MetricsQuery.Type.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"metricName":  covered("variables_v2[*].source.query.metrics_query.type.metric_name", "TestAccCoralogixResourceDashboardVariablesV2Metrics"),
				"labelName":   covered("variables_v2[*].source.query.metrics_query.type.label_name", "TestAccCoralogixResourceDashboardVariablesV2MetricsLabelName"),
				"labelValue":  covered("variables_v2[*].source.query.metrics_query.type.label_value", "TestAccCoralogixResourceDashboardVariablesV2MetricsLabelValue"),
				"promqlQuery": covered("variables_v2[*].source.query.metrics_query.type.promql_query", "TestAccCoralogixResourceDashboardVariablesV2Promql"),
			},
		},
		"QuerySourceSpansQueryType": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.QuerySource.SpansQuery.Type.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"fieldName":  apiOnly(dashboardNoProviderPath, false, "variables_v2 spans_query type schema only exposes field_value"),
				"fieldValue": covered("variables_v2[*].source.query.spans_query.type.field_value", "TestAccCoralogixResourceDashboardVariablesV2SpansFieldValue"),
			},
		},
		"QuerySpansQueryType": {
			ProtoSource: "ast/variables/variable.proto#MultiSelect.Query.SpansQuery.Type.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"fieldName":  covered(variableQuery+".spans.field_name", dashboardOpenAPIVariablesTestName),
				"fieldValue": covered(variableQuery+".spans.field_value", dashboardOpenAPIVariablesTestName),
			},
		},
		"RuleScope": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.Table.RuleScope.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"field":     covered(table+".rules[*].rule_scope.field", dashboardOpenAPIDynamicTableTestName),
				"regex":     covered(table+".rules[*].rule_scope.regex", dashboardOpenAPIDynamicTableTestName),
				"fieldType": covered(table+".rules[*].rule_scope.field_type", dashboardOpenAPIDynamicTableTestName),
			},
		},
		"SectionOptions": {
			ProtoSource: "ast/layout.proto#SectionOptions.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"internal": covered("layout.sections[*].options.internal", "TestAccCoralogixResourceDashboardSectionOptionBranches"),
				"custom":   covered("layout.sections[*].options", "TestAccCoralogixResourceDashboard"),
			},
		},
		"SortStrategy": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.PropertyLinks.SortOrder.SortStrategy.strategy",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"category":   covered(dynamicWidget+".visualization.{vertical_bars_multi,horizontal_bars_multi}.sort_order.strategy.category", dashboardOpenAPIDynamicBarsTestName),
				"queryValue": covered(dynamicWidget+".visualization.{vertical_bars_multi,horizontal_bars_multi}.sort_order.strategy.query_value", dashboardOpenAPIDynamicBarsTestName),
			},
		},
		"SpanField": {
			ProtoSource: "common/span_field.proto#SpanField.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"metadataField":   covered(widget+".*.query.spans.*.field.type=metadata", "TestAccCoralogixResourceDashboardLinechartWidget"),
				"tagField":        covered(widget+".*.query.spans.*.field.type=tag", "TestAccCoralogixResourceDashboardLinechartWidget"),
				"processTagField": covered(widget+".*.query.spans.*.field.type=process_tag", dashboardOpenAPISpansAndFiltersTestName),
			},
		},
		"SpansAggregation": {
			ProtoSource: "common/spans_aggregation.proto#SpansAggregation.aggregation",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"metricAggregation":    covered(widget+".*.query.spans.aggregations[*].type=metric", dashboardOpenAPISpansAndFiltersTestName),
				"dimensionAggregation": covered(widget+".*.query.spans.aggregations[*].type=dimension", dashboardOpenAPISpansAndFiltersTestName),
			},
		},
		"SpansSourceStrategy": {
			ProtoSource: "ast/annotations/annotation.proto#Annotation.SpansSource.Strategy.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"instant":  covered("annotations[*].source.spans.strategy.instant", dashboardOpenAPIAnnotationsTestName),
				"range":    covered("annotations[*].source.spans.strategy.range", dashboardOpenAPIAnnotationsTestName),
				"duration": covered("annotations[*].source.spans.strategy.duration", dashboardOpenAPIAnnotationsTestName),
			},
		},
		"StatVisualElement": {
			ProtoSource: "ast/widgets/dynamic.proto#Dynamic.Visualization.PropertyLinks.StatCard.StatVisualElement.value_type",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"observationField": covered(statCard+".{title,label,primary_value}.observation_field", dashboardOpenAPIDynamicStatCardTestName),
				"mappedValues":     covered(statCard+".{title,label,primary_value}.mapped_values", dashboardOpenAPIDynamicStatCardTestName),
			},
		},
		"TextboxDefaultValue": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.TextboxSource.TextboxDefaultValue.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"singleString":         structuredRejected("variables_v2[*].source.textbox.default_value.single_string", "deprecated protobuf default; Terraform exposes default_string_value instead"),
				"singleNumeric":        structuredRejected("variables_v2[*].source.textbox.default_value.single_numeric", "deprecated protobuf default; Terraform exposes default_numeric_value instead"),
				"defaultStringValue":   covered("variables_v2[*].source.textbox.default_value.default_string_value", "TestAccCoralogixResourceDashboardVariablesV2Textbox"),
				"defaultNumericValue":  covered("variables_v2[*].source.textbox.default_value.default_numeric_value", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
				"defaultLuceneValue":   covered("variables_v2[*].source.textbox.default_value.default_lucene_value", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
				"defaultRegexValue":    covered("variables_v2[*].source.textbox.default_value.default_regex_value", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
				"defaultIntervalValue": covered("variables_v2[*].source.textbox.default_value.default_interval_value", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
			},
		},
		"TimeFrameSelect": {
			ProtoSource: "common/time_frame.proto#TimeFrameSelect.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"absoluteTimeFrame": covered("time_frame.absolute (also available on query-level time_frame blocks)", dashboardOpenAPINestedPresentationTestName),
				"relativeTimeFrame": covered("time_frame.relative (also available on query-level time_frame blocks)", dashboardOpenAPIBackendHydrationTestName),
			},
		},
		"VariableDefinition": {
			ProtoSource: "ast/variables/variable.proto#Variable.Definition.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"constant": legacyMigration("variables[*].definition.constant_value", "TestExpandDashboardVariableDefinition_ConstantValueDeprecated",
					"constant is deprecated in variable.proto; new configuration is rejected and backend/old-state values normalize to a one-item multi_select constant_list"),
				"multiSelect": covered("variables[*].definition.multi_select", dashboardOpenAPIVariablesTestName),
			},
		},
		"VariableSourceV2": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"static":  covered("variables_v2[*].source.static", "TestAccCoralogixResourceDashboardVariablesV2Static"),
				"query":   covered("variables_v2[*].source.query", "TestAccCoralogixResourceDashboardVariablesV2LogsFieldValue"),
				"textbox": covered("variables_v2[*].source.textbox", "TestAccCoralogixResourceDashboardVariablesV2Textbox"),
			},
		},
		"VariableSourceV2QuerySource": {
			ProtoSource: "ast/variables_v2/variable_source.proto#VariableSourceV2.QuerySource.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"logsQuery":      covered("variables_v2[*].source.query.logs_query", "TestAccCoralogixResourceDashboardVariablesV2LogsFieldValue"),
				"metricsQuery":   covered("variables_v2[*].source.query.metrics_query", "TestAccCoralogixResourceDashboardVariablesV2Metrics"),
				"spansQuery":     covered("variables_v2[*].source.query.spans_query", "TestAccCoralogixResourceDashboardVariablesV2SpansFieldValue"),
				"dataprimeQuery": covered("variables_v2[*].source.query.dataprime_query", "TestAccCoralogixResourceDashboardVariablesV2Dataprime"),
			},
		},
		"VariableValueV2": {
			ProtoSource: "ast/variables_v2/variable_value.proto#VariableValueV2.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"multiString":   covered("variables_v2[*].value.multi_string", "TestAccCoralogixResourceDashboardVariablesV2LogsFieldValue"),
				"singleString":  covered("variables_v2[*].value.single_string", "TestAccCoralogixResourceDashboardVariablesV2Static"),
				"singleNumeric": covered("variables_v2[*].value.single_numeric", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
				"regex":         covered("variables_v2[*].value.regex", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
				"lucene":        covered("variables_v2[*].value.lucene", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
				"interval":      covered("variables_v2[*].value.interval", "TestAccCoralogixResourceDashboardVariablesV2TextboxValueTypes"),
			},
		},
		"Visualization": visualization,
		"WidgetDefinition": {
			ProtoSource: "ast/widget.proto#Widget.Definition.value",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"lineChart":          covered(widget+".line_chart", dashboardOpenAPILogsQueryTestName),
				"dataTable":          covered(widget+".data_table", dashboardOpenAPILogsQueryTestName),
				"gauge":              covered(widget+".gauge", dashboardOpenAPIBackendHydrationTestName),
				"pieChart":           covered(widget+".pie_chart", dashboardOpenAPILogsQueryTestName),
				"barChart":           covered(widget+".bar_chart", dashboardOpenAPILogsQueryTestName),
				"horizontalBarChart": covered(widget+".horizontal_bar_chart", dashboardOpenAPILogsQueryTestName),
				"markdown":           covered(widget+".markdown", dashboardOpenAPILogsQueryTestName),
				"hexagon":            covered(widget+".hexagon", dashboardOpenAPILogsQueryTestName),
				"dynamic":            covered(dynamicWidget, dashboardOpenAPIDynamicStatTestName),
			},
		},
		"XAxis": {
			ProtoSource: "ast/widgets/bar_chart.proto#BarChart.XAxis.type",
			Branches: map[string]dashboardOneOfBranchCoverage{
				"value":       covered(widget+".bar_chart.xaxis.value", dashboardOpenAPINestedPresentationTestName),
				"time":        covered(widget+".bar_chart.xaxis.time", dashboardOpenAPINestedPresentationTestName),
				"timeBuckets": covered(widget+".bar_chart.xaxis.time_buckets", "TestAccCoralogixResourceDashboardBarChartReadsEveryStoredXAxis"),
			},
		},
	}
}

func TestDashboardOpenAPIOneOfCoverageManifest(t *testing.T) {
	generated := generatedDashboardOneOfGuards(t)
	tests := dashboardTestFunctions(t)

	// A sanity floor only. It catches an empty guard inventory, and an SDK
	// addition can never break it.
	if len(generated) == 0 {
		t.Fatal("the generated dashboard union inventory is empty; this guard would pass without checking anything")
	}

	for _, issue := range dashboardOneOfCoverageIssues(generated, dashboardOpenAPIOneOfCoverage) {
		t.Error(issue)
	}

	for model, generatedModelBranches := range generated {
		modelCoverage, ok := dashboardOpenAPIOneOfCoverage[model]
		if !ok {
			continue
		}
		for branch := range generatedModelBranches {
			if coverage, ok := modelCoverage.Branches[branch]; ok {
				validateDashboardOneOfCoverage(t, tests, model, branch, coverage)
			}
		}
	}

	// Both used to be api-only, because the provider validator rejected them.
	// The provider carries all five auto refresh intervals now.
	assertDashboardCoveredBranch(t, "Dashboard", "oneMinute", dashboardAutoRefreshRoundTripTestName)
	assertDashboardCoveredBranch(t, "Dashboard", "fifteenMinutes", dashboardAutoRefreshRoundTripTestName)
}

// dashboardOneOfCoverageIssues decides which manifest rows are wrong.
// A generated model or branch without a row is not an issue. The generated
// acceptance sweep covers it. A row for a model or branch that the SDK no longer
// has is an issue, because a removal is a breaking change.
func dashboardOneOfCoverageIssues(generated map[string]map[string]struct{}, manifest map[string]dashboardOneOfModelCoverage) []string {
	var issues []string
	for model, modelCoverage := range manifest {
		generatedBranches, ok := generated[model]
		if !ok {
			issues = append(issues, "manifest model "+model+" does not exist in the pinned SDK guards")
			continue
		}
		if modelCoverage.ProtoSource == "" {
			issues = append(issues, "model "+model+" has no protobuf source")
		}
		for branch := range modelCoverage.Branches {
			if _, ok := generatedBranches[branch]; !ok {
				issues = append(issues, "manifest branch "+model+"."+branch+" does not exist in the pinned SDK")
			}
		}
	}
	sort.Strings(issues)
	return issues
}

// The oracle for the policy above. A new branch or a new model in the SDK must
// not need a manifest edit. A removed branch must still fail.
func TestDashboardOneOfCoverageIssuesOracle(t *testing.T) {
	generated := generatedDashboardOneOfGuards(t)
	extended := make(map[string]map[string]struct{}, len(generated)+1)
	var existingModel string
	for model, branches := range generated {
		copied := make(map[string]struct{}, len(branches)+1)
		for branch := range branches {
			copied[branch] = struct{}{}
		}
		extended[model] = copied
		if _, ok := dashboardOpenAPIOneOfCoverage[model]; ok && existingModel == "" {
			existingModel = model
		}
	}
	if existingModel == "" {
		t.Fatal("no generated model has a manifest row; the oracle has nothing to extend")
	}

	t.Run("new branch and new model need no row", func(t *testing.T) {
		extended[existingModel]["syntheticNewBranch"] = struct{}{}
		extended["SyntheticNewModel"] = map[string]struct{}{"syntheticArm": {}}
		defer delete(extended[existingModel], "syntheticNewBranch")
		defer delete(extended, "SyntheticNewModel")

		if issues := dashboardOneOfCoverageIssues(extended, dashboardOpenAPIOneOfCoverage); len(issues) != 0 {
			t.Fatalf("an SDK addition must not need a manifest edit, got issues: %v", issues)
		}
	})

	t.Run("removed branch or model still fails", func(t *testing.T) {
		manifest := make(map[string]dashboardOneOfModelCoverage, len(dashboardOpenAPIOneOfCoverage)+1)
		for model, coverage := range dashboardOpenAPIOneOfCoverage {
			manifest[model] = coverage
		}
		manifest["SyntheticRemovedModel"] = dashboardOneOfModelCoverage{ProtoSource: "synthetic.proto"}
		stale := dashboardOpenAPIOneOfCoverage[existingModel]
		branches := make(map[string]dashboardOneOfBranchCoverage, len(stale.Branches)+1)
		for branch, coverage := range stale.Branches {
			branches[branch] = coverage
		}
		branches["syntheticRemovedBranch"] = gap("synthetic")
		stale.Branches = branches
		manifest[existingModel] = stale

		issues := dashboardOneOfCoverageIssues(generated, manifest)
		want := []string{
			"manifest branch " + existingModel + ".syntheticRemovedBranch does not exist in the pinned SDK",
			"manifest model SyntheticRemovedModel does not exist in the pinned SDK guards",
		}
		for _, w := range want {
			found := false
			for _, issue := range issues {
				found = found || issue == w
			}
			if !found {
				t.Errorf("missing issue %q in %v", w, issues)
			}
		}
	})
}

func TestDashboardOpenAPIStructuredAcceptanceLifecycleDelegation(t *testing.T) {
	calls := dashboardTestFunctionCalls(t)
	for _, testName := range dashboardStructuredAcceptanceLifecycleTests {
		if _, ok := calls[testName]; !ok {
			t.Errorf("structured acceptance lifecycle test %s does not exist", testName)
			continue
		}
		if !dashboardFunctionDelegatesTo(calls, testName, "dashboardOpenAPIStructuredLifecycleSteps", nil) {
			t.Errorf("structured acceptance test %s does not delegate to the enforced create/update/import lifecycle", testName)
		}
	}
}

func TestDashboardProtoAndRESTOneOfReconciliation(t *testing.T) {
	filterPath := dashboardOpenAPIOneOfCoverage["FilterPathAndValues"]
	if !strings.Contains(filterPath.ProtoSource, "events/v3/events_query_filter.proto") {
		t.Fatalf("FilterPathAndValues must identify its imported, REST-only-for-dashboards protobuf source")
	}
	if filterPath.Reconciliation == "" {
		t.Fatalf("FilterPathAndValues discrepancy has no explanation")
	}

	dashboard := dashboardOpenAPIOneOfCoverage["Dashboard"]
	if !strings.Contains(dashboard.ProtoSource, "auto_refresh") || !strings.Contains(dashboard.ProtoSource, "time_frame") {
		t.Fatalf("Dashboard must identify both protobuf oneofs merged into its generated REST model")
	}
	if dashboard.Reconciliation == "" {
		t.Fatalf("Dashboard merge discrepancy has no explanation")
	}
}

func TestDashboardDynamicContentJSONImportAndDataSourceWaiver(t *testing.T) {
	models := map[string][]string{
		"Visualization": {},
	}
	observed := map[string]struct{}{
		"Visualization.table": {},
	}
	for model, branches := range models {
		for _, branch := range branches {
			coverage := dashboardOpenAPIOneOfCoverage[model].Branches[branch]
			if coverage.Status != dashboardOneOfAPIOnly {
				t.Errorf("%s.%s status = %q, want api-only", model, branch, coverage.Status)
			}
			_, isObserved := observed[model+"."+branch]
			if isObserved && coverage.FixtureOrTest != dashboardContentJSONDynamicQueriesTableTestName {
				t.Errorf("%s.%s fixture = %q, want %q", model, branch, coverage.FixtureOrTest, dashboardContentJSONDynamicQueriesTableTestName)
			}
			if !isObserved && coverage.FixtureOrTest != dashboardContentJSONGeneratedOneOfContractTestName {
				t.Errorf("%s.%s fixture = %q, want shared generated-model contract %q", model, branch, coverage.FixtureOrTest, dashboardContentJSONGeneratedOneOfContractTestName)
			}
			if coverage.SupportDecision != dashboardOneOfContentJSONSupported {
				t.Errorf("%s.%s support decision = %q, want %q", model, branch, coverage.SupportDecision, dashboardOneOfContentJSONSupported)
			}
			if coverage.ImportHydration || coverage.DataSourceHydration {
				t.Errorf("%s.%s must not claim import/data-source hydration for content_json-only coverage", model, branch)
			}
			if !strings.Contains(coverage.Explanation, "import") || !strings.Contains(coverage.Explanation, "data-source") {
				t.Errorf("%s.%s does not document the content_json hydration waiver", model, branch)
			}
		}
	}
}

func TestDashboardOutsideCRUDOneOfContract(t *testing.T) {
	outOfScopeModels := []reflect.Type{
		reflect.TypeOf(dashboardservice.CheckDashboardRequestDataStructure{}),
		reflect.TypeOf(dashboardservice.FilterPathAndValues{}),
	}
	crudModels := []reflect.Type{
		reflect.TypeOf(dashboardservice.Dashboard{}),
		reflect.TypeOf(dashboardservice.CreateDashboardRequestDataStructure{}),
		reflect.TypeOf(dashboardservice.ReplaceDashboardRequestDataStructure{}),
	}
	for _, outOfScope := range outOfScopeModels {
		for _, crud := range crudModels {
			if dashboardGeneratedTypeReachable(crud, outOfScope) {
				t.Fatalf("%s unexpectedly reaches out-of-scope union %s", crud.Name(), outOfScope.Name())
			}
		}
	}

	expected := map[string][]string{
		"CheckDashboardRequestDataStructure": {"dashboard", "dashboardId"},
		"FilterPathAndValues":                {"multipleValues", "filters"},
	}
	for model, branches := range expected {
		coverage := dashboardOpenAPIOneOfCoverage[model]
		for _, branch := range branches {
			decision := coverage.Branches[branch]
			if decision.SupportDecision != dashboardOneOfOutsideCRUD || decision.FixtureOrTest != dashboardOutsideCRUDContractTestName {
				t.Errorf("%s.%s decision = %q/%q, want outside-CRUD contract", model, branch, decision.SupportDecision, decision.FixtureOrTest)
			}
		}
	}
}

func dashboardGeneratedTypeReachable(root, target reflect.Type) bool {
	packagePath := reflect.TypeOf(dashboardservice.Dashboard{}).PkgPath()
	queue := []reflect.Type{root}
	visited := make(map[reflect.Type]struct{})
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for current.Kind() == reflect.Pointer || current.Kind() == reflect.Slice || current.Kind() == reflect.Array {
			current = current.Elem()
		}
		if current == target {
			return true
		}
		if current.Kind() != reflect.Struct || current.PkgPath() != packagePath {
			continue
		}
		if _, seen := visited[current]; seen {
			continue
		}
		visited[current] = struct{}{}
		for fieldIndex := 0; fieldIndex < current.NumField(); fieldIndex++ {
			queue = append(queue, current.Field(fieldIndex).Type)
		}
	}
	return false
}

func dashboardGeneratedModelType(name string) (reflect.Type, bool) {
	packagePath := reflect.TypeOf(dashboardservice.Dashboard{}).PkgPath()
	queue := []reflect.Type{reflect.TypeOf(dashboardservice.Dashboard{})}
	visited := make(map[reflect.Type]struct{})
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for current.Kind() == reflect.Pointer || current.Kind() == reflect.Slice || current.Kind() == reflect.Array {
			current = current.Elem()
		}
		if current.Kind() != reflect.Struct || current.PkgPath() != packagePath {
			continue
		}
		if current.Name() == name {
			return current, true
		}
		if _, seen := visited[current]; seen {
			continue
		}
		visited[current] = struct{}{}
		for fieldIndex := 0; fieldIndex < current.NumField(); fieldIndex++ {
			queue = append(queue, current.Field(fieldIndex).Type)
		}
	}
	return nil, false
}

func validateDashboardOneOfCoverage(t *testing.T, tests map[string]struct{}, model, branch string, coverage dashboardOneOfBranchCoverage) {
	t.Helper()
	if coverage.ProviderPath == "" {
		t.Errorf("%s.%s has no provider entry path classification", model, branch)
	}

	switch coverage.Status {
	case dashboardOneOfAcceptanceCovered:
		validateDashboardOneOfAcceptanceCovered(t, model, branch, coverage)
	case dashboardOneOfAcceptanceGap:
		validateDashboardOneOfAcceptanceGap(t, model, branch, coverage)
	case dashboardOneOfAPIOnly:
		validateDashboardOneOfAPIOnly(t, model, branch, coverage)
	case dashboardOneOfLegacyMigration:
		validateDashboardOneOfLegacyMigration(t, model, branch, coverage)
	default:
		t.Errorf("%s.%s has unknown status %q", model, branch, coverage.Status)
	}

	if coverage.FixtureOrTest != "" {
		if _, ok := tests[coverage.FixtureOrTest]; !ok {
			t.Errorf("%s.%s references nonexistent test %s", model, branch, coverage.FixtureOrTest)
		}
	}
}

func validateDashboardOneOfAcceptanceCovered(t *testing.T, model, branch string, coverage dashboardOneOfBranchCoverage) {
	t.Helper()
	if coverage.FixtureOrTest == "" {
		t.Errorf("%s.%s is covered without a fixture/test", model, branch)
	}
	if !coverage.ImportHydration || !coverage.DataSourceHydration {
		t.Errorf("%s.%s is acceptance-covered without both hydration paths", model, branch)
	}
}

func validateDashboardOneOfAcceptanceGap(t *testing.T, model, branch string, coverage dashboardOneOfBranchCoverage) {
	t.Helper()
	if coverage.FixtureOrTest != "" {
		t.Errorf("%s.%s is an acceptance gap but references %s", model, branch, coverage.FixtureOrTest)
	}
	if !coverage.ImportHydration || !coverage.DataSourceHydration {
		t.Errorf("%s.%s is a structured branch without both hydration paths", model, branch)
	}
}

func validateDashboardOneOfAPIOnly(t *testing.T, model, branch string, coverage dashboardOneOfBranchCoverage) {
	t.Helper()
	if coverage.Explanation == "" || coverage.FixtureOrTest == "" || coverage.SupportDecision == "" {
		t.Errorf("%s.%s API-only decision is missing category, explanation, or executable evidence", model, branch)
	}
	validateDashboardOneOfAPIOnlySupportDecision(t, model, branch, coverage)
}

func validateDashboardOneOfAPIOnlySupportDecision(t *testing.T, model, branch string, coverage dashboardOneOfBranchCoverage) {
	t.Helper()
	switch coverage.SupportDecision {
	case dashboardOneOfContentJSONSupported:
		validateDashboardOneOfContentJSONSupported(t, model, branch, coverage)
	case dashboardOneOfStructuredRejected:
		if coverage.FixtureOrTest != dashboardStructuredRejectionContractTestName {
			t.Errorf("%s.%s structured rejection does not reference %s", model, branch, dashboardStructuredRejectionContractTestName)
		}
	case dashboardOneOfReadHydratable:
		if !coverage.ImportHydration && !coverage.DataSourceHydration {
			t.Errorf("%s.%s claims read hydration without an import or data-source path", model, branch)
		}
	case dashboardOneOfReadRejected:
		if coverage.ImportHydration || coverage.DataSourceHydration {
			t.Errorf("%s.%s claims deterministic read rejection and hydration", model, branch)
		}
	case dashboardOneOfOutsideCRUD:
		if coverage.FixtureOrTest != dashboardOutsideCRUDContractTestName || coverage.ImportHydration || coverage.DataSourceHydration {
			t.Errorf("%s.%s outside-CRUD decision has inconsistent evidence or hydration", model, branch)
		}
	default:
		t.Errorf("%s.%s has unknown API-only support decision %q", model, branch, coverage.SupportDecision)
	}
}

func validateDashboardOneOfContentJSONSupported(t *testing.T, model, branch string, coverage dashboardOneOfBranchCoverage) {
	t.Helper()
	modelType, ok := dashboardGeneratedModelType(model)
	if !ok || !dashboardGeneratedTypeReachable(reflect.TypeOf(dashboardservice.Dashboard{}), modelType) {
		t.Errorf("%s.%s claims content_json support but %s is not reachable from Dashboard", model, branch, model)
	}
	if coverage.FixtureOrTest != dashboardContentJSONGeneratedOneOfContractTestName && coverage.FixtureOrTest != dashboardContentJSONDynamicQueriesTableTestName {
		t.Errorf("%s.%s content_json decision references unrelated evidence %s", model, branch, coverage.FixtureOrTest)
	}
}

func validateDashboardOneOfLegacyMigration(t *testing.T, model, branch string, coverage dashboardOneOfBranchCoverage) {
	t.Helper()
	if coverage.Explanation == "" || coverage.FixtureOrTest == "" || coverage.SupportDecision != dashboardOneOfLegacyOnly {
		t.Errorf("%s.%s legacy migration classification is incomplete", model, branch)
	}
}

func assertDashboardCoveredBranch(t *testing.T, model, branch, fixtureOrTest string) {
	t.Helper()
	coverage, ok := dashboardOpenAPIOneOfCoverage[model].Branches[branch]
	if !ok {
		t.Fatalf("required branch %s.%s is absent", model, branch)
	}
	if coverage.Status != dashboardOneOfAcceptanceCovered {
		t.Fatalf("%s.%s status = %q, want %q", model, branch, coverage.Status, dashboardOneOfAcceptanceCovered)
	}
	if coverage.FixtureOrTest != fixtureOrTest {
		t.Fatalf("%s.%s evidence = %q, want %q", model, branch, coverage.FixtureOrTest, fixtureOrTest)
	}
}

func generatedDashboardOneOfGuards(t *testing.T) map[string]map[string]struct{} {
	t.Helper()
	pc := reflect.ValueOf(dashboardservice.Dashboard.ToMap).Pointer()
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		t.Fatal("cannot locate pinned dashboard SDK source")
	}
	file, _ := fn.FileLine(pc)
	dir := filepath.Dir(file)

	typePattern := regexp.MustCompile(`(?m)^type ([A-Za-z0-9_]+) struct \{`)
	guardPattern := regexp.MustCompile(`oneOf field ([A-Za-z0-9_]+) must be set through the typed field`)
	result := make(map[string]map[string]struct{})

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read pinned dashboard SDK model directory: %s", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "model_") || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %s", entry.Name(), err)
		}
		guards := guardPattern.FindAllSubmatch(content, -1)
		if len(guards) == 0 {
			continue
		}
		modelMatch := typePattern.FindSubmatch(content)
		if len(modelMatch) != 2 {
			t.Fatalf("find model type in %s", entry.Name())
		}
		model := string(modelMatch[1])
		branches := make(map[string]struct{}, len(guards))
		for _, guard := range guards {
			branches[string(guard[1])] = struct{}{}
		}
		result[model] = branches
	}
	return result
}

func dashboardTestFunctions(t *testing.T) map[string]struct{} {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate provider test directory")
	}
	root := filepath.Dir(file)
	result := make(map[string]struct{})
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && strings.HasPrefix(function.Name.Name, "Test") {
				result[function.Name.Name] = struct{}{}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("discover dashboard tests: %s", err)
	}
	return result
}

func dashboardTestFunctionCalls(t *testing.T) map[string]map[string]struct{} {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate provider test directory")
	}
	root := filepath.Dir(file)
	result := make(map[string]map[string]struct{})
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}
			called := make(map[string]struct{})
			ast.Inspect(function.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				if identifier, ok := call.Fun.(*ast.Ident); ok {
					called[identifier.Name] = struct{}{}
				}
				return true
			})
			result[function.Name.Name] = called
		}
		return nil
	})
	if err != nil {
		t.Fatalf("discover dashboard test call graph: %s", err)
	}
	return result
}

func dashboardFunctionDelegatesTo(calls map[string]map[string]struct{}, function, target string, visited map[string]struct{}) bool {
	if function == target {
		return true
	}
	if visited == nil {
		visited = make(map[string]struct{})
	}
	if _, seen := visited[function]; seen {
		return false
	}
	visited[function] = struct{}{}
	for called := range calls[function] {
		if dashboardFunctionDelegatesTo(calls, called, target, visited) {
			return true
		}
	}
	return false
}

// The manifest is only useful for spotting schema-wiring drift if its paths
// actually name attributes. Nothing else checks them: ProviderPath is free text
// that doubles as an explanation for branches the schema does not expose, so a
// covered branch could record a path with a missing or misspelled segment and
// every other assertion here would still pass.
//
// Two notations are deliberately out of scope: a bare * standing for "any
// sibling", and a trailing =value asserting an enum member rather than a path.
func TestDashboardOneOfManifestPathsResolveAgainstSchema(t *testing.T) {
	resp := &resource.SchemaResponse{}
	dashboards.NewDashboardResource().(resource.ResourceWithConfigure).Schema(context.Background(), resource.SchemaRequest{}, resp)
	if len(resp.Schema.Attributes) == 0 {
		t.Fatal("the dashboard resource schema came back empty; this guard would pass without checking anything")
	}

	resolved := 0
	for model, coverage := range dashboardOpenAPIOneOfCoverage {
		for branch, branchCoverage := range coverage.Branches {
			if branchCoverage.Status != dashboardOneOfAcceptanceCovered {
				continue
			}

			path := strings.TrimSpace(regexp.MustCompile(`\s*\(.*\)$`).ReplaceAllString(branchCoverage.ProviderPath, ""))
			if strings.Contains(strings.ReplaceAll(path, "[*]", ""), "*") || strings.Contains(path, "=") {
				continue
			}

			resolved++
			if reason := dashboardResolveProviderPath(resp.Schema.Attributes, path); reason != "" {
				t.Errorf("%s.%s records path %q, which does not resolve: %s", model, branch, branchCoverage.ProviderPath, reason)
			}
		}
	}

	if resolved == 0 {
		t.Fatal("no covered branch path was resolved; the manifest or this guard changed shape")
	}
	t.Logf("resolved %d covered branch path(s) against the schema", resolved)
}

// Walks dotted segments, treating name[*] as a collection to descend into. A
// {a,b,c} segment means the same branch is reachable through several siblings
// and resolves if any of them does.
func dashboardResolveProviderPath(attributes map[string]schema.Attribute, path string) string {
	current := attributes

	for _, raw := range strings.Split(path, ".") {
		name := strings.TrimSuffix(raw, "[*]")

		if alternatives, ok := strings.CutPrefix(name, "{"); ok {
			alternatives, ok = strings.CutSuffix(alternatives, "}")
			if !ok {
				return "unterminated alternation in " + name
			}

			var matched schema.Attribute
			for _, alternative := range strings.Split(alternatives, ",") {
				if attribute, ok := current[strings.TrimSpace(alternative)]; ok {
					matched = attribute
					break
				}
			}
			if matched == nil {
				return "no attribute among " + name
			}

			current = dashboardNestedAttributes(matched)
			continue
		}

		attribute, ok := current[name]
		if !ok {
			return "no attribute " + name
		}
		current = dashboardNestedAttributes(attribute)
	}

	return ""
}

func dashboardNestedAttributes(attribute schema.Attribute) map[string]schema.Attribute {
	switch typed := attribute.(type) {
	case schema.SingleNestedAttribute:
		return typed.Attributes
	case schema.ListNestedAttribute:
		return typed.NestedObject.Attributes
	case schema.SetNestedAttribute:
		return typed.NestedObject.Attributes
	case schema.MapNestedAttribute:
		return typed.NestedObject.Attributes
	default:
		return nil
	}
}
