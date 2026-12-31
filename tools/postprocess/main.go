// Command postprocess applies transformations to generated.go to fix conflicts
// introduced by oapi-codegen that cannot be resolved via configuration alone.
//
// Transformations applied:
//  1. Rename symbols that conflict with the public API of this package
//     (ClientOption, NewClient, WithHTTPClient, WithBaseURL, PrometheusRule,
//     the PrometheusResultType "string" enum value which oapi-codegen names
//     String and would clash with the hand-written String helper, and the
//     unversioned team CRD types TeamDefinition and TeamDefinitionKind which
//     are stabilised as TeamDefinitionV1Alpha1 and TeamDefinitionV1Alpha1Kind
//     to keep the CRD envelope's API-version suffix in the public surface).
//     oapi-codegen does not provide a configuration option to rename these.
//     Selector members (e.g. url.URL.String()) are left untouched so the
//     rename never rewrites a method or field access on a different type.
//  2. Remove deprecated fields from PrometheusAlertRule (Description, Summary,
//     and the deprecated KeepFiringFor) since these have been replaced by
//     annotations and the snake_case keep_firing_for field respectively.
//  3. Strip YAML handling (the gopkg.in/yaml.v2 import, response struct fields
//     named YAML*, and switch cases that call yaml.Unmarshal). The root package
//     must not depend on any YAML library; YAML support belongs in the yaml/
//     subpackage, and the TestNoYAMLDependency guard test enforces this.
//
// Usage: go run ./tools/postprocess generated.go
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"strings"
)

// symbolRenames maps generated symbol names to their replacements. These
// renames prevent the generated code from exporting symbols that clash with
// the hand-written public API.
var symbolRenames = map[string]string{
	"ClientOption":   "generatedClientOption",
	"NewClient":      "newGeneratedClient",
	"WithHTTPClient": "withGeneratedHTTPClient",
	"WithBaseURL":    "withGeneratedApiUrl",
	"PrometheusRule": "generatedPrometheusRule",
	// The PrometheusResultType "string" value is generated as the const String,
	// which clashes with the hand-written String helper in util.go.
	"String": "PrometheusResultTypeString",
	// The team CRD envelope is exposed as TeamDefinitionV1Alpha1 in the
	// public API so the version suffix is visible in every call site. The
	// unversioned name TeamDefinition survives as a deprecated alias in
	// client_teams.go for existing consumers.
	"TeamDefinition":     "TeamDefinitionV1Alpha1",
	"TeamDefinitionKind": "TeamDefinitionV1Alpha1Kind",
}

// constRenames maps short constant names to prefixed replacements. Unlike
// symbolRenames (which apply globally), these are only applied to const
// value specs to avoid renaming identically-named struct fields.
var constRenames = map[string]string{
	// These trigger variable constants otherwise collide with schema type names.
	"DarkplaneAutoApprovalDecision": "DarkplaneEvaluationTriggerVariableNameAutoApprovalDecision",
	"DarkplaneAutoApprovalMode":     "DarkplaneEvaluationTriggerVariableNameAutoApprovalMode",
	"DarkplaneProvider":             "DarkplaneEvaluationTriggerVariableNameProvider",
	// Since the spec gained the BotMode enums, oapi-codegen prefixes these with the
	// full value; keep the names they were released under.
	"DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalDecision": "DarkplaneEvaluationTriggerVariableNameAutoApprovalDecision",
	"DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalMode":     "DarkplaneEvaluationTriggerVariableNameAutoApprovalMode",
	"DarkplaneEvaluationTriggerVariableNameDarkplaneProvider":             "DarkplaneEvaluationTriggerVariableNameProvider",
	// oapi-codegen v2.5.1 misses the TimingType/SyntheticHttpErrorType "dns"
	// collision once SyntheticPrivateLocationHealthStatus prefixes the latter first.
	"Connection": "TimingTypeConnection",
	"Dns":        "TimingTypeDns",
	"Request":    "TimingTypeRequest",
	"Response":   "TimingTypeResponse",
	"Ssl":        "TimingTypeSsl",
	"Total":      "TimingTypeTotal",
	// oapi-codegen prefixes the ViewType constants only while another enum in
	// the spec shares their values, so the names flip whenever such an enum is
	// added or removed. Pin the prefixed names; compat.go keeps the bare ones
	// as deprecated aliases.
	"AwsLambda":            "ViewTypeAwsLambda",
	"FailedChecks":         "ViewTypeFailedChecks",
	"GcpCloudRunJobs":      "ViewTypeGcpCloudRunJobs",
	"GcpCloudRunServices":  "ViewTypeGcpCloudRunServices",
	"GcpCloudSqlInstances": "ViewTypeGcpCloudSqlInstances",
	"GcpCloudStorage":      "ViewTypeGcpCloudStorage",
	"GcpPubsub":            "ViewTypeGcpPubsub",
	"Logs":                 "ViewTypeLogs",
	"Metrics":              "ViewTypeMetrics",
	"Profiles":             "ViewTypeProfiles",
	"Resources":            "ViewTypeResources",
	"Services":             "ViewTypeServices",
	"Slos":                 "ViewTypeSlos",
	"Spans":                "ViewTypeSpans",
	"Sql":                  "ViewTypeSql",
	"WebEvents":            "ViewTypeWebEvents",
	// Prefixed from the first release, so a later enum sharing a value renames nothing.
	"ExponentialHistogram": "SignalToMetricsOutputTypeExponentialHistogram",
	"Gauge":                "SignalToMetricsOutputTypeGauge",
	"Sum":                  "SignalToMetricsOutputTypeSum",
	// Same flip for TeamApiVersion: another enum (AwsMetricScrapeConfigApiVersion)
	// shares the "dash0.com/v1alpha1" value. compat.go keeps the bare name.
	"Dash0Comv1alpha1": "TeamApiVersionDash0Comv1alpha1",
	// Pinned before release so a future enum sharing these values cannot rename them.
	"Inferred": "TopologyNodeKindInferred",
	"Service":  "TopologyNodeKindService",
	"Unknown":  "TopologyNodeKindUnknown",
	// Pinned before release so a future enum sharing these values cannot rename them.
	"Beam":           "ProfileFrameTypeBeam",
	"Cpython":        "ProfileFrameTypeCpython",
	"Cuda":           "ProfileFrameTypeCuda",
	"Dotnet":         "ProfileFrameTypeDotnet",
	"Go":             "ProfileFrameTypeGo",
	"Jvm":            "ProfileFrameTypeJvm",
	"Kernel":         "ProfileFrameTypeKernel",
	"Luajit":         "ProfileFrameTypeLuajit",
	"Native":         "ProfileFrameTypeNative",
	"Perl":           "ProfileFrameTypePerl",
	"Php":            "ProfileFrameTypePhp",
	"Ruby":           "ProfileFrameTypeRuby",
	"Rust":           "ProfileFrameTypeRust",
	"V8js":           "ProfileFrameTypeV8js",
	"Field":          "ProfileStackFilterKindField",
	"Prefix":         "ProfileStackFilterKindPrefix",
	"Address":        "ProfileStacktraceFieldAddress",
	"BuildId":        "ProfileStacktraceFieldBuildId",
	"ColumnNumber":   "ProfileStacktraceFieldColumnNumber",
	"ExecutableName": "ProfileStacktraceFieldExecutableName",
	"FrameType":      "ProfileStacktraceFieldFrameType",
	"FunctionName":   "ProfileStacktraceFieldFunctionName",
	"LineNumber":     "ProfileStacktraceFieldLineNumber",
	"SourceFile":     "ProfileStacktraceFieldSourceFile",
	"SystemName":     "ProfileStacktraceFieldSystemName",
	// Pinned before release so a future enum sharing these values cannot rename them.
	"EphemeralDashboard": "DashboardKindEphemeralDashboard",
	"Browser":            "SyntheticBrowserCheckPluginKindBrowser",
	// Pinned before release so a future enum sharing this value cannot rename it.
	"IssueStatus": "FailedCheckSilencedTriggerVariableNameIssueStatus",
	// Pinned before release so a future enum sharing these values cannot rename them.
	"AuthorDeliveryRecord":                  "EvalToolIdAuthorDeliveryRecord",
	"CheckRuleStatus":                       "EvalToolIdCheckRuleStatus",
	"CodingSessionEngineeringActivity":      "EvalToolIdCodingSessionEngineeringActivity",
	"CodingSessionHarness":                  "EvalToolIdCodingSessionHarness",
	"CodingSessionToolsAndSkills":           "EvalToolIdCodingSessionToolsAndSkills",
	"CommitVerification":                    "EvalToolIdCommitVerification",
	"EvaluationHistory":                     "EvalToolIdEvaluationHistory",
	"GitBlame":                              "EvalToolIdGitBlame",
	"GitDiffBase":                           "EvalToolIdGitDiffBase",
	"GitLog":                                "EvalToolIdGitLog",
	"Grep":                                  "EvalToolIdGrep",
	"ListFiles":                             "EvalToolIdListFiles",
	"PathAuthorship":                        "EvalToolIdPathAuthorship",
	"PrChecks":                              "EvalToolIdPrChecks",
	"PrFiles":                               "EvalToolIdPrFiles",
	"PrMetadata":                            "EvalToolIdPrMetadata",
	"PrReviewsAndComments":                  "EvalToolIdPrReviewsAndComments",
	"ReadFile":                              "EvalToolIdReadFile",
	"ReadSteeringFiles":                     "EvalToolIdReadSteeringFiles",
	"ReviewAgentStats":                      "EvalToolIdReviewAgentStats",
	"SloStatus":                             "EvalToolIdSloStatus",
	"IssueId":                               "FailedCheckSilencedTriggerVariableNameIssueId",
	"Dash0AwsLogGroupInstrumentationPolicy": "AwsLogGroupPolicyKindDash0AwsLogGroupInstrumentationPolicy",
	"Dash0TelemetryTransformationRule":      "TelemetryTransformationRuleDefinitionKindDash0TelemetryTransformationRule",
	// TimeSeriesAggregationGaugeAggregation shares "max" with Agent0ReasoningEffort,
	// so oapi-codegen prefixes these. Keep the released bare names.
	"Agent0ReasoningEffortHigh":   "High",
	"Agent0ReasoningEffortLow":    "Low",
	"Agent0ReasoningEffortMax":    "Max",
	"Agent0ReasoningEffortMedium": "Medium",
	"Agent0ReasoningEffortXhigh":  "Xhigh",
}

// typedConstRenames maps an enum type to the renames of its constants. Unlike
// constRenames, a rename here applies only to constants declared with that
// type and to the case labels of that type's methods, so two enums can share
// a bare constant name.
var typedConstRenames = map[string]map[string]string{
	// LinearWebhookAction and AwsLogGroupPolicyDisposition share "remove", which
	// gave both enums prefixed names. Pinned so the names stay if the collision
	// goes away; compat.go keeps the bare LinearWebhookAction names.
	"LinearWebhookAction": {
		"Create": "LinearWebhookActionCreate",
		"Remove": "LinearWebhookActionRemove",
		"Update": "LinearWebhookActionUpdate",
	},
	"AwsLogGroupPolicyDisposition": {
		"Keep":   "AwsLogGroupPolicyDispositionKeep",
		"Remove": "AwsLogGroupPolicyDispositionRemove",
	},
	// Enum constants new since v1.40.0 with bare names. Pinned to prefixed
	// names before their first release.
	"Agent0ModelSelectionOrigin": {
		"ParentPick":    "Agent0ModelSelectionOriginParentPick",
		"PromptRequest": "Agent0ModelSelectionOriginPromptRequest",
	},
	"FailedCheckSilencedTriggerVariableName": {
		"IssueStart": "FailedCheckSilencedTriggerVariableNameIssueStart",
	},
	"PullRequestListDirection": {
		"Ascending":  "PullRequestListDirectionAscending",
		"Descending": "PullRequestListDirectionDescending",
	},
	"RepositoryListOrder": {
		"Status": "RepositoryListOrderStatus",
	},
	// Enum constants new since v1.43.0 with bare names. Pinned to prefixed
	// names before their first release.
	"AgenticWorkflowGitHubIdentity": {
		"App":   "AgenticWorkflowGitHubIdentityApp",
		"Owner": "AgenticWorkflowGitHubIdentityOwner",
	},
	"InstrumentationCandidateState": {
		"RepositoryOnly": "InstrumentationCandidateStateRepositoryOnly",
		"Untraced":       "InstrumentationCandidateStateUntraced",
		"Unverified":     "InstrumentationCandidateStateUnverified",
	},
	"InstrumentationCandidateTriggerVariableName": {
		"InstrumentationClassification": "InstrumentationCandidateTriggerVariableNameInstrumentationClassification",
		"InstrumentationDataset":        "InstrumentationCandidateTriggerVariableNameInstrumentationDataset",
		"InstrumentationDetectionRunId": "InstrumentationCandidateTriggerVariableNameInstrumentationDetectionRunId",
		"InstrumentationFolder":         "InstrumentationCandidateTriggerVariableNameInstrumentationFolder",
		"InstrumentationMatchStrength":  "InstrumentationCandidateTriggerVariableNameInstrumentationMatchStrength",
		"InstrumentationNamespace":      "InstrumentationCandidateTriggerVariableNameInstrumentationNamespace",
		"InstrumentationRepository":     "InstrumentationCandidateTriggerVariableNameInstrumentationRepository",
		"InstrumentationState":          "InstrumentationCandidateTriggerVariableNameInstrumentationState",
		"InstrumentationWorkloadKind":   "InstrumentationCandidateTriggerVariableNameInstrumentationWorkloadKind",
		"InstrumentationWorkloadName":   "InstrumentationCandidateTriggerVariableNameInstrumentationWorkloadName",
	},
	"SyntheticBrowserCheckWarningKind": {
		"RouteHidesCors": "SyntheticBrowserCheckWarningKindRouteHidesCors",
	},
	"TlsCertificateIssuerAssertionKind": {
		"TlsCertificateIssuer": "TlsCertificateIssuerAssertionKindTlsCertificateIssuer",
	},
	"TlsCertificateKeyAlgorithm": {
		"Ecdsa":   "TlsCertificateKeyAlgorithmEcdsa",
		"Ed25519": "TlsCertificateKeyAlgorithmEd25519",
		"Rsa":     "TlsCertificateKeyAlgorithmRsa",
	},
	"TlsCertificateKeyAssertionKind": {
		"TlsCertificateKey": "TlsCertificateKeyAssertionKindTlsCertificateKey",
	},
	"TlsCipherSuiteAssertionKind": {
		"TlsCipherSuite": "TlsCipherSuiteAssertionKindTlsCipherSuite",
	},
	"TlsKeyExchangeGroupAssertionKind": {
		"TlsKeyExchangeGroup": "TlsKeyExchangeGroupAssertionKindTlsKeyExchangeGroup",
	},
	"TlsKeyExchangeGroupName": {
		"SecP256r1MLKEM768":  "TlsKeyExchangeGroupNameSecP256r1MLKEM768",
		"SecP384r1MLKEM1024": "TlsKeyExchangeGroupNameSecP384r1MLKEM1024",
		"Secp256r1":          "TlsKeyExchangeGroupNameSecp256r1",
		"Secp384r1":          "TlsKeyExchangeGroupNameSecp384r1",
		"Secp521r1":          "TlsKeyExchangeGroupNameSecp521r1",
		"X25519":             "TlsKeyExchangeGroupNameX25519",
		"X25519MLKEM768":     "TlsKeyExchangeGroupNameX25519MLKEM768",
	},
	"TlsKeyExchangeGroupSupportAssertionKind": {
		"TlsKeyExchangeGroupSupport": "TlsKeyExchangeGroupSupportAssertionKindTlsKeyExchangeGroupSupport",
	},
	"TlsVersionAssertionKind": {
		"TlsVersion": "TlsVersionAssertionKindTlsVersion",
	},
	"TlsVersionSupportAssertionKind": {
		"TlsVersionSupport": "TlsVersionSupportAssertionKindTlsVersionSupport",
	},
	// Enum constants new since v1.46.0 with bare names. Pinned to prefixed
	// names before their first release.
	"AutoMergeEvaluationActionWithheldReason": {
		"ChecksFailing":        "AutoMergeEvaluationActionWithheldReasonChecksFailing",
		"ChecksPending":        "AutoMergeEvaluationActionWithheldReasonChecksPending",
		"ChecksUnverifiable":   "AutoMergeEvaluationActionWithheldReasonChecksUnverifiable",
		"PathRule":             "AutoMergeEvaluationActionWithheldReasonPathRule",
		"PreviousAction":       "AutoMergeEvaluationActionWithheldReasonPreviousAction",
		"PreviouslyRejected":   "AutoMergeEvaluationActionWithheldReasonPreviouslyRejected",
		"ProviderUnsupported":  "AutoMergeEvaluationActionWithheldReasonProviderUnsupported",
		"PullRequestChanged":   "AutoMergeEvaluationActionWithheldReasonPullRequestChanged",
		"PullRequestClosed":    "AutoMergeEvaluationActionWithheldReasonPullRequestClosed",
		"ReportOnlyMode":       "AutoMergeEvaluationActionWithheldReasonReportOnlyMode",
		"ReviewerNotSatisfied": "AutoMergeEvaluationActionWithheldReasonReviewerNotSatisfied",
		"SafetyHold":           "AutoMergeEvaluationActionWithheldReasonSafetyHold",
	},
	"AutoMergeEvaluationKind": {
		"DarkplaneEvaluation": "AutoMergeEvaluationKindDarkplaneEvaluation",
	},
	// New enums share these values, which prefixed the released bare names.
	// Keep the released names.
	"OrderingDirection": {
		"OrderingDirectionAscending":  "Ascending",
		"OrderingDirectionDescending": "Descending",
	},
	"Agent0SandboxProfileType": {
		"Agent0SandboxProfileTypeCatalog": "Catalog",
		"Agent0SandboxProfileTypeCustom":  "Custom",
		"Agent0SandboxProfileTypeDefault": "Default",
	},
	"AgenticWorkflowConcurrencyPolicy": {
		"AgenticWorkflowConcurrencyPolicyParallel":  "Parallel",
		"AgenticWorkflowConcurrencyPolicyQueue":     "Queue",
		"AgenticWorkflowConcurrencyPolicySkip":      "Skip",
		"AgenticWorkflowConcurrencyPolicySupersede": "Supersede",
	},
	"DatasetAction": {
		"DatasetActionDatasetCreateAgent0Automation":            "DatasetCreateAgent0Automation",
		"DatasetActionDatasetCreateCheckRule":                   "DatasetCreateCheckRule",
		"DatasetActionDatasetCreateRecordingRuleGroup":          "DatasetCreateRecordingRuleGroup",
		"DatasetActionDatasetCreateSLO":                         "DatasetCreateSLO",
		"DatasetActionDatasetCreateSyntheticCheck":              "DatasetCreateSyntheticCheck",
		"DatasetActionDatasetDelete":                            "DatasetDelete",
		"DatasetActionDatasetManagePlatformVariablesAndSecrets": "DatasetManagePlatformVariablesAndSecrets",
		"DatasetActionDatasetManageSandboxEnvironments":         "DatasetManageSandboxEnvironments",
		"DatasetActionDatasetRead":                              "DatasetRead",
		"DatasetActionDatasetWrite":                             "DatasetWrite",
	},
	"SyntheticHttpCheckPluginKind": {
		"SyntheticHttpCheckPluginKindHttp": "Http",
	},
	"AuthTokenAction": {
		"AuthTokenActionAsterisk":         "Asterisk",
		"AuthTokenActionAsteriskRead":     "AsteriskRead",
		"AuthTokenActionEdgeSettingsRead": "EdgeSettingsRead",
		"AuthTokenActionIngest":           "Ingest",
		"AuthTokenActionIngestDebuginfo":  "IngestDebuginfo",
		"AuthTokenActionIngestLogs":       "IngestLogs",
		"AuthTokenActionIngestMetrics":    "IngestMetrics",
		"AuthTokenActionIngestProfiles":   "IngestProfiles",
		"AuthTokenActionIngestSpans":      "IngestSpans",
		// New since v1.38.0, pinned before release.
		"BillingRead":           "AuthTokenActionBillingRead",
		"CollectorFleetConnect": "AuthTokenActionCollectorFleetConnect",
	},
	"SyntheticCheckRetriesFixedKind": {
		"SyntheticCheckRetriesFixedKindFixed": "Fixed",
	},
	// Every enum constant new since v1.38.0, pinned before release so a spec
	// collision, or one going away, cannot rename it. oapi-codegen names a
	// constant either bare or with its type prefix, so each pin maps the bare
	// name to the name it has now.
	"Agent0ModelClassPreference": {
		"Auto": "Agent0ModelClassPreferenceAuto",
	},
	"AgenticWorkflowAgentType": {
		"Adhoc":      "AgenticWorkflowAgentTypeAdhoc",
		"Background": "AgenticWorkflowAgentTypeBackground",
		"Custom":     "AgenticWorkflowAgentTypeCustom",
		"Managed":    "AgenticWorkflowAgentTypeManaged",
	},
	"AgenticWorkflowBusyThreadPolicy": {
		"Batch": "AgenticWorkflowBusyThreadPolicyBatch",
		"Queue": "AgenticWorkflowBusyThreadPolicyQueue",
	},
	"AppliedPricingTermType": {
		"GracePeriod": "AppliedPricingTermTypeGracePeriod",
		"Percentage":  "AppliedPricingTermTypePercentage",
	},
	"BillingDimension": {
		"ExtendedRetention": "BillingDimensionExtendedRetention",
		"Index":             "BillingDimensionIndex",
		"Ingest":            "BillingDimensionIngest",
	},
	"BillingForecastGroupBy": {
		"Dataset": "BillingForecastGroupByDataset",
	},
	"BillingPeriodStatus": {
		"Closed": "BillingPeriodStatusClosed",
		"Open":   "BillingPeriodStatusOpen",
	},
	"BillingUsageGroupBy": {
		"Dataset":       "BillingUsageGroupByDataset",
		"ModelClass":    "BillingUsageGroupByModelClass",
		"Principal":     "BillingUsageGroupByPrincipal",
		"PrincipalKind": "BillingUsageGroupByPrincipalKind",
	},
	"DatasetGrantAction": {
		"DatasetDelete": "DatasetGrantActionDatasetDelete",
		"DatasetRead":   "DatasetGrantActionDatasetRead",
		"DatasetWrite":  "DatasetGrantActionDatasetWrite",
	},
	"EvaluationOutcome": {
		"Approved": "EvaluationOutcomeApproved",
		"Rejected": "EvaluationOutcomeRejected",
	},
	"AutoMergeTestApiVersion": {
		"Dash0Comv1alpha1": "AutoMergeTestApiVersionDash0Comv1alpha1",
	},
	"AutoMergeTestCreateStatus": {
		"Accepted": "AutoMergeTestCreateStatusAccepted",
	},
	"AutoMergeTestCriterionValueSource": {
		"CandidatePromptRerun":  "AutoMergeTestCriterionValueSourceCandidatePromptRerun",
		"CurrentRunReused":      "AutoMergeTestCriterionValueSourceCurrentRunReused",
		"ProductionValueReused": "AutoMergeTestCriterionValueSourceProductionValueReused",
	},
	"AutoMergeTestEvidenceCutoffReason": {
		"FinalHeadCommit":       "AutoMergeTestEvidenceCutoffReasonFinalHeadCommit",
		"LinkedApproval":        "AutoMergeTestEvidenceCutoffReasonLinkedApproval",
		"SourceEvaluationStart": "AutoMergeTestEvidenceCutoffReasonSourceEvaluationStart",
	},
	"AutoMergeTestExecutionMode": {
		"Deterministic": "AutoMergeTestExecutionModeDeterministic",
		"Prompt":        "AutoMergeTestExecutionModePrompt",
		"Replay":        "AutoMergeTestExecutionModeReplay",
	},
	"AutoMergeTestKind": {
		"AutoMergeTest": "AutoMergeTestKindAutoMergeTest",
	},
	"AutoMergeTestReplayBaselineSource": {
		"Current": "AutoMergeTestReplayBaselineSourceCurrent",
		"Version": "AutoMergeTestReplayBaselineSourceVersion",
	},
	"AutoMergeTestReplayConfigurationSource": {
		"Current": "AutoMergeTestReplayConfigurationSourceCurrent",
		"Draft":   "AutoMergeTestReplayConfigurationSourceDraft",
		"Version": "AutoMergeTestReplayConfigurationSourceVersion",
	},
	"AutoMergeTestReplayMode": {
		"Replay": "AutoMergeTestReplayModeReplay",
	},
	"AutoMergeTestResultKind": {
		"AutoMergeTestResult": "AutoMergeTestResultKindAutoMergeTestResult",
	},
	"AutoMergeTestResultStatus": {
		"Cancelled": "AutoMergeTestResultStatusCancelled",
		"Completed": "AutoMergeTestResultStatusCompleted",
		"Failed":    "AutoMergeTestResultStatusFailed",
		"Pending":   "AutoMergeTestResultStatusPending",
		"Running":   "AutoMergeTestResultStatusRunning",
		"Skipped":   "AutoMergeTestResultStatusSkipped",
	},
	"AutoMergeTestStatus": {
		"Cancelled":             "AutoMergeTestStatusCancelled",
		"Completed":             "AutoMergeTestStatusCompleted",
		"CompletedWithFailures": "AutoMergeTestStatusCompletedWithFailures",
		"Failed":                "AutoMergeTestStatusFailed",
		"Pending":               "AutoMergeTestStatusPending",
		"Running":               "AutoMergeTestStatusRunning",
	},
	"FeedbackDefinitionKind": {
		"DarkplaneFeedback": "FeedbackDefinitionKindDarkplaneFeedback",
	},
	"FeedbackOrigin": {
		"Direct":   "FeedbackOriginDirect",
		"Reaction": "FeedbackOriginReaction",
		"Relayed":  "FeedbackOriginRelayed",
	},
	"FeedbackSentiment": {
		"Negative": "FeedbackSentimentNegative",
		"Positive": "FeedbackSentimentPositive",
	},
	"FeedbackSourceKind": {
		"Slack": "FeedbackSourceKindSlack",
	},
	"FixedSampleSelectorType": {
		"Fixed": "FixedSampleSelectorTypeFixed",
	},
	"ForecastBaselineWindow": {
		"N1h":  "ForecastBaselineWindowN1h",
		"N24h": "ForecastBaselineWindowN24h",
		"N30m": "ForecastBaselineWindowN30m",
		"N7d":  "ForecastBaselineWindowN7d",
	},
	"ForecastCycleSource": {
		"Default30d":   "ForecastCycleSourceDefault30d",
		"PostTrial":    "ForecastCycleSourcePostTrial",
		"Subscription": "ForecastCycleSourceSubscription",
	},
	"HttpOAuth2GrantType": {
		"ClientCredentials": "HttpOAuth2GrantTypeClientCredentials",
		"Password":          "HttpOAuth2GrantTypePassword",
	},
	"HttpOAuth2TokenAuthentication": {
		"BasicHeader": "HttpOAuth2TokenAuthenticationBasicHeader",
		"Body":        "HttpOAuth2TokenAuthenticationBody",
	},
	"MovingSampleSelectorType": {
		"Moving": "MovingSampleSelectorTypeMoving",
	},
	"OperationPatternRulesMode": {
		"Disable": "OperationPatternRulesModeDisable",
		"DryRun":  "OperationPatternRulesModeDryRun",
		"Enable":  "OperationPatternRulesModeEnable",
	},
	"PullRequestState": {
		"Closed": "PullRequestStateClosed",
		"Merged": "PullRequestStateMerged",
		"Open":   "PullRequestStateOpen",
	},
	"RepositoryProvider": {
		"Bitbucket": "RepositoryProviderBitbucket",
	},
	"SampleApiVersion": {
		"Dash0Comv1alpha1": "SampleApiVersionDash0Comv1alpha1",
	},
	"SampleKind": {
		"AutoMergeSample": "SampleKindAutoMergeSample",
	},
	"SignalKind": {
		"Agent0Credit":         "SignalKindAgent0Credit",
		"ConvertedSpanEvent":   "SignalKindConvertedSpanEvent",
		"ExponentialHistogram": "SignalKindExponentialHistogram",
		"Gauge":                "SignalKindGauge",
		"Histogram":            "SignalKindHistogram",
		"LogRecord":            "SignalKindLogRecord",
		"ProfileSample":        "SignalKindProfileSample",
		"SessionReplay":        "SignalKindSessionReplay",
		"Span":                 "SignalKindSpan",
		"SpanEvent":            "SignalKindSpanEvent",
		"Storage120days":       "SignalKindStorage120days",
		"Storage210days":       "SignalKindStorage210days",
		"Storage390days":       "SignalKindStorage390days",
		"Storage60days":        "SignalKindStorage60days",
		"Storage90days":        "SignalKindStorage90days",
		"Sum":                  "SignalKindSum",
		"Summary":              "SignalKindSummary",
		"SyntheticHttpCheck":   "SignalKindSyntheticHttpCheck",
		"UniqueCommitter":      "SignalKindUniqueCommitter",
		"WebEventLog":          "SignalKindWebEventLog",
		"WebEventSpan":         "SignalKindWebEventSpan",
	},
	"SyntheticCheckAttemptOutcome": {
		"Critical": "SyntheticCheckAttemptOutcomeCritical",
		"Degraded": "SyntheticCheckAttemptOutcomeDegraded",
		"Healthy":  "SyntheticCheckAttemptOutcomeHealthy",
	},
	"SyntheticCheckType": {
		"Browser": "SyntheticCheckTypeBrowser",
		"Http":    "SyntheticCheckTypeHttp",
	},
	"SyntheticHttpErrorType": {
		"Auth": "SyntheticHttpErrorTypeAuth",
	},
	"TimeSeriesAggregationAttributeModificationKind": {
		"DropEntity": "TimeSeriesAggregationAttributeModificationKindDropEntity",
		"KeepEntity": "TimeSeriesAggregationAttributeModificationKindKeepEntity",
	},
	"TimeSeriesAggregationGaugeAggregation": {
		"Avg":  "TimeSeriesAggregationGaugeAggregationAvg",
		"Last": "TimeSeriesAggregationGaugeAggregationLast",
		"Max":  "TimeSeriesAggregationGaugeAggregationMax",
		"Min":  "TimeSeriesAggregationGaugeAggregationMin",
		"Sum":  "TimeSeriesAggregationGaugeAggregationSum",
	},
}

// deprecatedFields lists fields to remove from specific structs. Each entry
// maps a struct type name to a set of field names whose doc comments contain
// "Deprecated". Only fields with deprecated comments are actually removed, so
// if a field is listed here but the spec drops the deprecation marker in the
// future, it will be left alone.
var deprecatedFields = map[string]map[string]bool{
	"PrometheusAlertRule": {
		"Description":   true,
		"Summary":       true,
		"KeepFiringFor": true,
	},
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <file.go>\n", os.Args[0])
		os.Exit(1)
	}
	filename := os.Args[1]

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	renameSymbols(file)
	renameTypedConsts(file)
	renameConsts(file)
	removeDeprecatedFields(file, fset)
	stripYAMLHandling(file)
	// Note: we intentionally do NOT remove duplicate struct fields. If
	// oapi-codegen produces duplicates, the build should fail loudly so the
	// OpenAPI spec bug is surfaced rather than silently papered over.

	out, err := os.Create(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "write error: %v\n", err)
		os.Exit(1)
	}
	cfg := &printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}
	if err := cfg.Fprint(out, fset, file); err != nil {
		fmt.Fprintf(os.Stderr, "print error: %v\n", err)
		os.Exit(1)
	}
	if err := out.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close error: %v\n", err)
		os.Exit(1)
	}
}

// renameSymbols replaces occurrences of conflicting identifiers throughout the
// AST. Selector members (the Sel in expressions like url.URL.String()) are left
// untouched, so a rename never rewrites a method or field access on a different
// type that happens to share a name with a generated symbol.
func renameSymbols(file *ast.File) {
	ast.Walk(symbolRenamer{}, file)
}

// symbolRenamer is an ast.Visitor that applies symbolRenames to identifiers,
// skipping the selector member of selector expressions.
type symbolRenamer struct{}

func (r symbolRenamer) Visit(n ast.Node) ast.Visitor {
	switch node := n.(type) {
	case *ast.SelectorExpr:
		// Rename within the X expression, but never the selector member: it
		// resolves to a method or field on another type (for example the
		// standard library's url.URL.String()).
		ast.Walk(r, node.X)
		return nil
	case *ast.Ident:
		if replacement, found := symbolRenames[node.Name]; found {
			node.Name = replacement
		}
		return nil
	}
	return r
}

// renameTypedConsts renames the constants listed in typedConstRenames, both
// where they are declared and where their type's methods use them as case
// labels.
func renameTypedConsts(file *ast.File) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.CONST {
				continue
			}
			for _, spec := range d.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				typeIdent, ok := vs.Type.(*ast.Ident)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					if replacement, found := typedConstRenames[typeIdent.Name][name.Name]; found {
						name.Name = replacement
					}
				}
			}
		case *ast.FuncDecl:
			renames := typedConstRenames[receiverTypeName(d)]
			if renames == nil || d.Body == nil {
				continue
			}
			ast.Inspect(d.Body, func(n ast.Node) bool {
				cc, ok := n.(*ast.CaseClause)
				if !ok {
					return true
				}
				for _, expr := range cc.List {
					if ident, ok := expr.(*ast.Ident); ok {
						if replacement, found := renames[ident.Name]; found {
							ident.Name = replacement
						}
					}
				}
				return true
			})
		}
	}
}

// receiverTypeName returns the receiver's type name, or "" for a function.
func receiverTypeName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	expr := fn.Recv.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

// renameConsts renames const identifiers listed in constRenames. Only names
// that appear as the identifier of a const ValueSpec are renamed, leaving
// identically-named struct fields untouched.
func renameConsts(file *ast.File) {
	// Collect the set of positions that are const value spec names.
	constPositions := map[token.Pos]bool{}
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.CONST {
			continue
		}
		for _, spec := range genDecl.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range vs.Names {
				if _, found := constRenames[name.Name]; found {
					constPositions[name.Pos()] = true
				}
			}
		}
	}

	// Walk the AST and rename only identifiers at collected positions.
	ast.Inspect(file, func(n ast.Node) bool {
		if cc, ok := n.(*ast.CaseClause); ok {
			for _, expr := range cc.List {
				if ident, ok := expr.(*ast.Ident); ok {
					if replacement, found := constRenames[ident.Name]; found {
						ident.Name = replacement
					}
				}
			}
		}
		if ident, ok := n.(*ast.Ident); ok {
			if constPositions[ident.Pos()] {
				if replacement, found := constRenames[ident.Name]; found {
					ident.Name = replacement
				}
			}
		}
		return true
	})
}

// removeDeprecatedFields removes fields listed in the deprecatedFields map
// from their respective structs, but only if the field's doc comment actually
// contains "Deprecated".
func removeDeprecatedFields(file *ast.File, fset *token.FileSet) {
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			fields, ok := deprecatedFields[typeSpec.Name.Name]
			if !ok {
				continue
			}
			st, ok := typeSpec.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				continue
			}

			var toRemove []int
			for i, field := range st.Fields.List {
				for _, name := range field.Names {
					if !fields[name.Name] {
						continue
					}
					if isDeprecated(field, file, fset) {
						toRemove = append(toRemove, i)
						fmt.Fprintf(os.Stderr, "postprocess: removing deprecated field %s.%s at %s\n",
							typeSpec.Name.Name, name.Name, fset.Position(field.Pos()))
					}
				}
			}

			if len(toRemove) > 0 {
				removeFieldsByIndex(st, toRemove, file, fset)
			}
		}
	}
}

// isDeprecated checks whether a field has a doc comment or an associated
// comment group containing "Deprecated".
func isDeprecated(field *ast.Field, file *ast.File, fset *token.FileSet) bool {
	if field.Doc != nil {
		for _, c := range field.Doc.List {
			if strings.Contains(c.Text, "Deprecated") {
				return true
			}
		}
	}
	// Also check free-floating comment groups that appear right before the field.
	fieldLine := fset.Position(field.Pos()).Line
	for _, cg := range file.Comments {
		cgEndLine := fset.Position(cg.End()).Line
		if cgEndLine == fieldLine-1 || cgEndLine == fieldLine {
			for _, c := range cg.List {
				if strings.Contains(c.Text, "Deprecated") {
					return true
				}
			}
		}
	}
	return false
}

// stripYAMLHandling removes YAML imports, response struct fields, and switch
// cases generated by oapi-codegen. The root package must not depend on any
// YAML library; YAML logic belongs in the yaml/ subpackage. Callers that need
// to consume a YAML response body can read the raw Body bytes and decode them
// using helpers in the yaml/ subpackage.
func stripYAMLHandling(file *ast.File) {
	ast.Walk(yamlStripper{}, file)
	removeYAMLImports(file)
}

// yamlStripper removes YAML-prefixed struct fields and case clauses that
// reference the yaml package selector.
type yamlStripper struct{}

func (y yamlStripper) Visit(n ast.Node) ast.Visitor {
	switch node := n.(type) {
	case *ast.StructType:
		if node.Fields == nil {
			return y
		}
		filtered := make([]*ast.Field, 0, len(node.Fields.List))
		for _, field := range node.Fields.List {
			if len(field.Names) == 1 && strings.HasPrefix(field.Names[0].Name, "YAML") {
				continue
			}
			filtered = append(filtered, field)
		}
		node.Fields.List = filtered
	case *ast.SwitchStmt:
		if node.Body == nil {
			return y
		}
		filtered := make([]ast.Stmt, 0, len(node.Body.List))
		for _, stmt := range node.Body.List {
			cc, ok := stmt.(*ast.CaseClause)
			if ok && caseReferencesYAMLPackage(cc) {
				continue
			}
			filtered = append(filtered, stmt)
		}
		node.Body.List = filtered
	}
	return y
}

// caseReferencesYAMLPackage reports whether a switch case body contains a
// selector expression rooted at the identifier "yaml" (e.g., yaml.Unmarshal).
func caseReferencesYAMLPackage(cc *ast.CaseClause) bool {
	found := false
	ast.Inspect(cc, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		if ident.Name == "yaml" {
			found = true
			return false
		}
		return true
	})
	return found
}

// removeYAMLImports drops any import whose path contains "yaml" from the file's
// import declarations. The root package must not depend on a YAML library.
func removeYAMLImports(file *ast.File) {
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.IMPORT {
			continue
		}
		filtered := make([]ast.Spec, 0, len(genDecl.Specs))
		for _, spec := range genDecl.Specs {
			imp, ok := spec.(*ast.ImportSpec)
			if ok && strings.Contains(imp.Path.Value, "yaml") {
				continue
			}
			filtered = append(filtered, spec)
		}
		genDecl.Specs = filtered
	}
}

// removeFieldsByIndex removes fields at the given indices from a struct,
// including any associated doc/deprecated comment groups.
func removeFieldsByIndex(st *ast.StructType, indices []int, file *ast.File, fset *token.FileSet) {
	remove := map[int]bool{}
	for _, idx := range indices {
		remove[idx] = true
	}

	var removedPositions []token.Pos
	for idx := range remove {
		removedPositions = append(removedPositions, st.Fields.List[idx].Pos())
	}

	filtered := make([]*ast.Field, 0, len(st.Fields.List)-len(remove))
	for i, f := range st.Fields.List {
		if !remove[i] {
			filtered = append(filtered, f)
		}
	}
	st.Fields.List = filtered

	// Remove comment groups associated with removed fields.
	var filteredComments []*ast.CommentGroup
	for _, cg := range file.Comments {
		shouldRemove := false
		for _, pos := range removedPositions {
			cgEnd := fset.Position(cg.End())
			fieldStart := fset.Position(pos)
			if cgEnd.Line == fieldStart.Line || cgEnd.Line == fieldStart.Line-1 {
				for _, c := range cg.List {
					if strings.Contains(c.Text, "Deprecated") {
						shouldRemove = true
						break
					}
				}
			}
		}
		if !shouldRemove {
			filteredComments = append(filteredComments, cg)
		}
	}
	file.Comments = filteredComments
}
