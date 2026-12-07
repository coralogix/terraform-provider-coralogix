package provider

// The resources that tools/iac-codegen generates. Each line states the resource and its
// directory in internal/provider/generated. `go generate ./internal/provider/` regenerates
// them all. The CI version check of the generator reads these lines to know what to compare.

//go:generate make -C ../.. codegen RESOURCE=AiEvaluation OUT=aievaluation
//go:generate make -C ../.. codegen RESOURCE=CustomEvaluation OUT=aicustomevaluation
//go:generate make -C ../.. codegen RESOURCE=AlertDef OUT=alert
//go:generate make -C ../.. codegen RESOURCE=AlertSchedulerRule OUT=alertsscheduler
//go:generate make -C ../.. codegen RESOURCE=CompanyIpAccessSettings OUT=ipaccess
//go:generate make -C ../.. codegen RESOURCE=ConfigurationGroup OUT=configurationgroup
//go:generate make -C ../.. codegen RESOURCE=Connector OUT=connector
//go:generate make -C ../.. codegen RESOURCE=DashboardFolder OUT=dashboardsfolder
//go:generate make -C ../.. codegen RESOURCE=Dashboard OUT=dashboard
//go:generate make -C ../.. codegen RESOURCE=DeployedIntegrationInformation OUT=integration
//go:generate make -C ../.. codegen RESOURCE=E2M OUT=events2metric
//go:generate make -C ../.. codegen RESOURCE=GlobalRouter OUT=globalrouter
//go:generate make -C ../.. codegen RESOURCE=Preset OUT=preset
//go:generate make -C ../.. codegen RESOURCE=QuotaAllocationEntityTypeRuleSet OUT=quotaallocationruleset
//go:generate make -C ../.. codegen RESOURCE=RuleGroup OUT=parsingrules
//go:generate make -C ../.. codegen RESOURCE=OutRuleGroupSet OUT=recordingrulesgroupsset
//go:generate make -C ../.. codegen RESOURCE=GetTeamResponse OUT=team
//go:generate make -C ../.. codegen RESOURCE=KeyInfo OUT=apikey
//go:generate make -C ../.. codegen RESOURCE=CustomRole OUT=customrole
//go:generate make -C ../.. codegen RESOURCE=Slo OUT=slov2
//go:generate make -C ../.. codegen RESOURCE=View OUT=view
//go:generate make -C ../.. codegen RESOURCE=ViewFolder OUT=viewfolder
//go:generate make -C ../.. codegen RESOURCE=OutgoingWebhook OUT=webhook
//go:generate make -C ../.. codegen RESOURCE=v2.Target OUT=archivelogs
//go:generate make -C ../.. codegen RESOURCE=TenantConfigV2 OUT=archivemetrics
//go:generate make -C ../.. codegen RESOURCE=v2.Action OUT=action
//go:generate make -C ../.. codegen RESOURCE=GetCompanyPoliciesResponse OUT=tcopolicieslogs
//go:generate make -C ../.. codegen RESOURCE=GetCompanyPoliciesResponse OUT=tcopoliciestraces
//go:generate make -C ../.. codegen RESOURCE=GetCompanyPoliciesResponse OUT=tcopoliciesrum
//go:generate make -C ../.. codegen RESOURCE=GetRetentionsResponse OUT=archiveretentions

//go:generate make -C ../.. codegen RESOURCE=v1.Scope OUT=scope

//go:generate make -C ../.. codegen RESOURCE=rbac.v2.User OUT=user

//go:generate make -C ../.. codegen RESOURCE=SavedFunnel OUT=productanalyticsfunnels
//go:generate make -C ../.. codegen RESOURCE=SavedPathway OUT=productanalyticspathways
//go:generate make -C ../.. codegen RESOURCE=SavedHeatmap OUT=productanalyticsheatmaps
//go:generate make -C ../.. codegen RESOURCE=ProductAnalyticsSettings OUT=productanalyticssettings

//go:generate make -C ../.. codegen RESOURCE=CaseSettings OUT=casesettings
