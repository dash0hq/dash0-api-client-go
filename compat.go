package dash0

// This file provides backwards-compatible aliases and documents migration steps
// for breaking changes introduced by upstream OpenAPI spec updates.
// Remove the aliases after the next major version bump.
//
// # Migration guide (v1.5.x to v1.6.x)
//
// CheckThresholds.Degraded and CheckThresholds.Failed changed from *float32 to
// *float64. Update any float32 variables or casts to float64.
//
// PrometheusAlertRule.Annotations changed from *map[string]string to the typed
// *PrometheusAlertRule_Annotations struct. Use Annotations.Summary,
// Annotations.Description, and Annotations.AdditionalProperties instead of
// map access.
//
// PrometheusAlertRule.Description and PrometheusAlertRule.Summary were removed.
// Use PrometheusAlertRule.Annotations.Description and
// PrometheusAlertRule.Annotations.Summary instead.
//
// PrometheusAlertRule.KeepFiringFor changed from *string (camelCase JSON key
// keepFiringFor) to *Duration (snake_case JSON key keep_firing_for).
//
// DashboardSource constants were renamed from short names (Api, Operator,
// Terraform, Ui) to prefixed names (DashboardSourceApi, DashboardSourceOperator,
// DashboardSourceTerraform, DashboardSourceUi). The old names still work but
// are deprecated.
//
// # Migration guide (v1.8.x to v1.9.0)
//
// [ViewType] constants were renamed from short names ([FailedChecks], [Logs],
// [Metrics], [Resources], [Services], [Spans], [Sql], [WebEvents]) to prefixed
// names ([ViewTypeFailedChecks], [ViewTypeLogs], [ViewTypeMetrics],
// [ViewTypeResources], [ViewTypeServices], [ViewTypeSpans], [ViewTypeSql],
// [ViewTypeWebEvents]).
// The old names still work but are deprecated.
//
// # Migration guide (v1.9.x to v1.12.0)
//
// [SignalToMetricsSource] was replaced by the shared [CrdSource] type.
// The old type and constants ([SignalToMetricsSourceApi],
// [SignalToMetricsSourceOperator], [SignalToMetricsSourceTerraform],
// [SignalToMetricsSourceUi]) still work as deprecated aliases.
//
// # Migration guide (v1.12.x to v1.12.3)
//
// The upstream OpenAPI spec regeneration reverted the v1.9.0 [ViewType]
// constant rename: the canonical names are once again the short forms
// ([FailedChecks], [Logs], [Metrics], [Resources], [Services], [Spans],
// [Sql], [WebEvents], plus the previously prefix-only [AwsLambda],
// [GcpCloudRunJobs], [GcpCloudRunServices], [GcpCloudStorage], [GcpPubsub],
// and [Profiles]).
// The prefixed names ([ViewTypeFailedChecks] etc.) remain as deprecated
// aliases.
//
// The spam-filter v1alpha1 constant was renamed from [V1alpha1] to
// [SpamFilterApiVersionV1Alpha1] because the new [SpamFilterApiVersion]
// enum type would have collided with the short name.
// The old [V1alpha1] identifier is preserved as a deprecated alias.
//
// [DashboardAnnotations.Dash0Comsource] was moved by the upstream spec into
// the new [DashboardLabels] struct accessible via
// [DashboardMetadata.Labels.Dash0Comsource].
// Update read and write call sites accordingly; there is no in-package
// shim because struct fields cannot be aliased.
//
// # Migration guide (v1.15.x to v1.16.0)
//
// The upstream OpenAPI spec reverted the [HttpRequestBodyKind] constant
// rename: the canonical names are once again the short forms ([Form],
// [Graphql], [Json], [Raw]).
// The prefixed names ([HttpRequestBodyKindForm], [HttpRequestBodyKindGraphql],
// [HttpRequestBodyKindJson], [HttpRequestBodyKindRaw]) remain as deprecated
// aliases.
//
// The upstream spec also dropped the [ResponseFormat] type (and its
// [ResponseFormatJson] and [ResponseFormatYaml] constants) along with the
// `format` query parameter on the SLO GET endpoint
// ([GetApiSlosOriginOrIdParams.Format]).
// There is no in-package shim because the type, constants, and field were
// removed wholesale by the upstream spec.
//
// # Migration guide (v1.16.x to v1.17.0)
//
// The team CRD envelope is now exposed as [TeamDefinitionV1Alpha1] so the
// API-version suffix is visible in every call site. The unversioned
// [TeamDefinition] name survives as a deprecated type alias defined in
// client_teams.go; existing call sites keep compiling, but new code should
// reference [TeamDefinitionV1Alpha1] directly.
//
// [Client.GetTeam] now returns `*TeamDefinitionV1Alpha1` (the CRD
// envelope) instead of `*GetTeamResponse` (the UI-only enriched shape).
// The client extracts the envelope from the server's enriched response
// under the hood, so callers work with a single canonical type across
// create, get, and list flows. Use the accessor helpers ([GetTeamID],
// [GetTeamName], [GetTeamDisplayName], [GetTeamOrigin]) rather than
// reaching into the label struct.
//
// [Client.ResolveMemberIDsToEmails] is new: it translates the internal
// member IDs echoed by the server back to email addresses for display.
// Use it on the read path when rendering team membership to users.
//
// # Migration guide (v1.20.x to v1.21.0)
//
// [SamplingMode] constants were renamed from short forms ([Adaptive],
// [Disabled]) to prefixed names ([SamplingModeAdaptive],
// [SamplingModeDisabled]) because the upstream spec added a second
// `disabled`/`adaptive` enum, and oapi-codegen disambiguated both.
// The old names still work but are deprecated.
//
// # Migration guide (v1.22.x to v1.23.0)
//
// Several enum constants gained a type prefix because the upstream spec added
// enums with the same values: [Continue] and [Spawn] are now
// [AgenticWorkflowTriggerDeliveryContinue] and [AgenticWorkflowTriggerDeliverySpawn],
// [None] is now [OAuthTokenEndpointAuthMethodNone], [Alternative], [Both], and
// [Original] are now [SignalToMetricsTargetDatasetModeAlternative],
// [SignalToMetricsTargetDatasetModeBoth], and [SignalToMetricsTargetDatasetModeOriginal],
// and [Failure] and [Success] are now [SloRawTypeFailure] and [SloRawTypeSuccess].
// The old names still work but are deprecated.
//
// AgenticWorkflowGuardrails.NetworkLevel moved to [AgenticWorkflowSandbox.NetworkLevel].
//
// [HttpRequestSpec.Headers] and [HttpRequestSpec.QueryParameters] are now optional
// pointers ([HttpHeaders] and [HttpQueryParameters]); both alias []NameValuePair.
//
// GetApiSyntheticChecksLocationsResponse.JSON200 now lists [SyntheticCheckLocationEntry]
// values instead of bare location strings; use [SyntheticCheckLocationEntry.Id].
//
// [Client.ListCheckRules], [Client.ListRecordingRules], [Client.ListSLOs], and
// their Iter variants gained a trailing `opts ...ListOption` parameter for
// [WithOriginPrefix].
// Existing call sites compile unchanged.
// Custom [Client] implementations and wrappers must add the parameter, and
// should forward it to the wrapped client or ignore it.
// The dash0test.MockClient *Func fields keep their previous signatures.
//
// # Migration guide (v1.23.x to v1.24.0)
//
// The generated attribute pattern rule types and operations were removed
// because the public API spec no longer publishes them.
// This covers every AttributePatternRule* type, the matching
// *ApiAttributePatternRules* request and response types and client methods,
// and the Active, Inactive, UserDefined, and AutoDerived constants.
// There is no replacement.
//
// [Client] gained [Client.ListDatasets], [Client.GetDataset], [Client.CreateDataset],
// [Client.UpdateDataset], and [Client.ListDatasetsIter].
// Custom [Client] implementations and wrappers must add them.
// dash0test.MockClient implements them through new *Func fields.
//
// # Migration guide (v1.24.x to v1.25.0)
//
// The dataset document follows a new shape.
// [DatasetDefinition] gained a required ApiVersion field, which must be "dash0.com/v1alpha1" on create and update.
// The [DatasetSpec] fields that mirrored stored settings moved into three groups, and every field is optional:
//
//   - Tracing, Logging, Metrics, Profiling, and WebEvents became [DatasetRetention] fields on Spec.Retention.
//   - IpAddresses, GeoLocation, CardholderDataRedaction, and GenAiAttributeRedaction became [DatasetPrivacy] fields on Spec.Privacy.
//   - SemanticConventionUpgrades and Darkplane became [DatasetProcessing] fields on Spec.Processing, next to SpanEventsToLogs.
//
// Spec.TelemetryFilters is gone from the document, because spam filters own filters.
// An update never changes the stored filters, and [StripDatasetServerFields] no longer clears them.
//
// The same regeneration prefixed the generated constants of two enums that now share value names.
// The bare view type constants (Logs, Spans, Metrics, and so on) are now [ViewTypeLogs], [ViewTypeSpans], [ViewTypeMetrics], and so on.
// Restricted and Unrestricted are now [DatasetRestrictionRestricted] and [DatasetRestrictionUnrestricted].
// The bare names stay as deprecated aliases.
//
// [Client] gained [Client.ListAuthTokens], [Client.GetAuthToken], [Client.CreateAuthToken],
// [Client.UpdateAuthToken], [Client.DeleteAuthToken], and [Client.ListAuthTokensIter].
// Custom [Client] implementations and wrappers must add them.
// dash0test.MockClient implements them through new *Func fields.
//
// # Migration guide (v1.25.x to v1.26.0)
//
// [DatasetListResponse] and [AuthTokenListResponse] are now slices, because the list endpoints return a plain JSON array.
// [Client.ListDatasets] and [Client.ListAuthTokens] keep their signatures.
//
// The same regeneration dropped the type prefix from the [WebhookAgenticWorkflowTriggerKind] constants.
// WebhookAgenticWorkflowTriggerKindManual is now [Manual], WebhookAgenticWorkflowTriggerKindWebhook is now [Webhook], and so on.
// The prefixed names stay as deprecated aliases.
//
// [AuthTokenSpec] and [AuthTokenResponseSpec] Actions are now *[]AuthTokenAction instead of *[]Action.
// [AuthTokenAction] is a named enum.
// Use the constants ([IngestLogs], [AsteriskRead], and so on) or convert a string with AuthTokenAction(s).
// The API now rejects unknown actions with 400.
//
// # Migration guide (v1.27.x to v1.28.0)
//
// The public spec no longer exposes two fields of the edge collector settings, so [SettingsPerOrganizationAndDatasetInfo] lost TelemetryTransformationRuleSettings and ObservedPatterns.
// The types only these fields referenced are gone too: every TelemetryTransformationRule* type and constant, Dash0TelemetryTransformationRule, ObservedPatternEntry, and the OTTLConditions, OTTLStatement, and OTTLStatements aliases.
// [Client] never used them, and there is no replacement.
//
// The [ViewType] constants are unchanged: the prefixed names ([ViewTypeLogs], [ViewTypeSpans], and so on) stay canonical, and the bare names stay deprecated aliases.
// Code generation now pins the prefixed names, so they no longer depend on whether another enum in the spec shares their values.
//
// The [TeamApiVersion] constant is now [TeamApiVersionDash0Comv1alpha1], because [AwsMetricScrapeConfigApiVersion] shares its value.
// The bare Dash0Comv1alpha1 stays as a deprecated alias.
//
// # Migration guide (v1.28.x to v1.29.0)
//
// [DatasetSpec].Slug and [DatasetLabels].Dash0Comid are *string: use [String], [StringValue] or [GetDatasetID].
// [TimeReference] is a union: build it with [TimeReferenceFromString]. [PinnedRetentionClass] is its own enum.
// Bare enum names such as [Manual], [V1alpha2] and [N30d] stay as deprecated aliases. LinearLabelAdded* is gone.
// GetApiEdgeSettings takes a *[GetApiEdgeSettingsParams]; pass nil to keep the old request.
//
// # Migration guide (v1.30.x to v1.31.0)
//
// [Client] gained [Client.ListGenerativeAiEvaluations], [Client.GetGenerativeAiEvaluation], [Client.CreateGenerativeAiEvaluation], [Client.UpdateGenerativeAiEvaluation], [Client.DeleteGenerativeAiEvaluation], and [Client.ListGenerativeAiEvaluationsIter].
// Custom [Client] implementations and wrappers must add them.
// dash0test.MockClient implements them through new *Func fields.
//
// # Migration guide (v1.31.x to v1.32.0)
//
// DashboardDefinitionKind is now [DashboardKind], because [DashboardApiListItem] shares it.
// The old name stays as a deprecated alias.
// The new [DashboardKindEphemeralDashboard] constant marks a dashboard that is deleted once its spec.ttl has passed.
//
// [LinearReleaseAgenticWorkflowTriggerSpec] and [LinearReleaseNoteAgenticWorkflowTriggerSpec] lost PipelineIds.
// Use PipelineNames or PipelineRegex instead, which match the release pipeline name rather than its UUID.
//
// # Migration guide (v1.33.x to v1.34.0)
//
// [DatasetMetricsSettings].Retention and [DatasetRetention].Metrics changed from [PinnedRetentionClass] to the new [MetricsRetentionClass].
// Metrics retention is now always 13 months: responses return [MetricsRetentionClassN13M], and the API normalizes a written 30d to 13M.
// Use [MetricsRetentionClassN13M] on these fields, and update code that compares them to PinnedRetentionClassN30d.
// There is no alias, because a struct field type cannot be aliased.
// [PinnedRetentionClass] stays the type of [DatasetProfilingSettings].Retention and [DatasetRetention].Profiles.
//
// [DashboardDefinition] GetOrigin now returns the dash0.com/origin label, and UpsertKeys returns (true, true).
// [GetDashboardID] prefers the dash0.com/id label over metadata.dash0Extensions.id, and [SetDashboardID], [SetDashboardIDIfAbsent], and [ClearDashboardID] honor it too.
//
// # Migration guide (v1.36.0)
//
// The spec gained the AutoMerge repository settings types and [AwsLogGroupPolicyDisposition], whose enums share values with existing ones, so oapi-codegen prefixed these constants:
// [DarkplaneAutoApprovalDecision] (Approve, Hold), [DarkplaneAutoApprovalMode] (AutoApprove, AutoMerge, DryRun),
// the bare [DarkplaneEvaluationTriggerVariableName] constants (DarkplaneCommitSha, DarkplaneRepository, and so on),
// [Agent0ModelSpecReasoningSummary] (Auto), [LinearWebhookAction] (Create, Remove, Update), and [SyntheticCheckRetriesOffKind] (Off).
// The bare names stay as deprecated aliases.
//
// [GenerativeAiEvaluationJudgeOutputNumericSpec].Threshold changed from *float32 to *float64.
// Update float32 variables or casts to float64.
// There is no alias, because a struct field type cannot be aliased.
//
// [Client] gained [Client.GetAwsLogGroupInstrumentationPolicy], [Client.UpdateAwsLogGroupInstrumentationPolicy], and [Client.DeleteAwsLogGroupInstrumentationPolicy].
// Custom [Client] implementations and wrappers must add them.
// dash0test.MockClient implements them through new GetAwsLogGroupInstrumentationPolicyFunc, UpdateAwsLogGroupInstrumentationPolicyFunc, and DeleteAwsLogGroupInstrumentationPolicyFunc fields.
//
// [Client] gained [Client.ListTelemetryTransformationRules], [Client.GetTelemetryTransformationRule], [Client.CreateTelemetryTransformationRule], [Client.UpdateTelemetryTransformationRule], [Client.DeleteTelemetryTransformationRule], and [Client.ListTelemetryTransformationRulesIter].
// It also gained [Client.ListDarkplaneRepositories], [Client.FindDarkplaneRepository], [Client.GetDarkplaneRepositorySettings],
// [Client.UpdateDarkplaneRepositorySettings], [Client.DeleteDarkplaneRepositorySettings], and [Client.ListDarkplaneRepositorySettingsVersions].
// Custom [Client] implementations and wrappers must add all 12 methods.
// dash0test.MockClient implements them through new ListTelemetryTransformationRulesFunc, GetTelemetryTransformationRuleFunc, CreateTelemetryTransformationRuleFunc, UpdateTelemetryTransformationRuleFunc, DeleteTelemetryTransformationRuleFunc, and ListTelemetryTransformationRulesIterFunc fields,
// and through matching *Func fields for the repository settings methods.
//
// List responses omit spec.examples, so fetch the full rule with [Client.GetTelemetryTransformationRule] before updating it.
// PUT replaces the whole rule, and omitting spec.examples removes the stored examples.
// Preserve dash0.com/updated-at from GET as the concurrency token for PUT; [StripTelemetryTransformationRuleServerFields] keeps it and spec.examples intact.
//
// The helpers below changed how they treat the dash0.com/origin label.
//
// [StripRecordingRuleServerFields], [StripSamplingRuleServerFields], [StripSignalToMetricsServerFields], [StripSLOServerFields], [StripSyntheticCheckServerFields], [StripTimeSeriesAggregationServerFields], and [StripViewServerFields] now keep the dash0.com/origin label.
// The origin is set by the caller on create, so it is not a server field.
// An SLO is the exception: the API ignores dash0.com/* labels in the request body and takes the origin from the PUT /api/slos/{originOrId} path, so a stripped SLO keeps the origin for the caller to read.
// [ConvertPersesDashboardToDashboard] now keeps the dash0.com/origin label.
// When the origin is set and dash0.com/id differs from it, metadata.dash0Extensions.id stays nil, because the API rejects a create whose origin and dash0Extensions.id differ.
// Code that relied on these functions to remove the origin must now delete the label itself.
// [StripCheckRuleServerFields] still removes dash0.com/origin, because a check rule's labels are Prometheus alert labels, not its origin.
//
// # Migration guide (v1.39.0)
//
// The spec no longer has the dash0.com/system-version and dash0.com/system-visibility agentic workflow annotations.
// [AgenticWorkflowAnnotations] lost Dash0ComsystemVersion and Dash0ComsystemVisibility, and AgenticWorkflowSystemVisibility with its Background and Managed constants is gone.
// There is no alias, because the fields they typed are gone too.
//
// [GitHubDeploymentAgenticWorkflowTrigger].Spec and [GitHubDeploymentStatusAgenticWorkflowTrigger].Spec changed from [GitHubAgenticWorkflowTriggerSpec] to [GitHubDeploymentAgenticWorkflowTriggerSpec].
// The new type has every field of the old one, so change the type name in composite literals and variable declarations.
// There is no alias, because a struct field type cannot be aliased.
//
// ListRepositorySettingsVersionsResponse is now [DarkplaneListRepositorySettingsVersionsResponse].
// The old name stays as a deprecated alias.
//
// [DatasetSpec].Permissions changed from *[]DatasetPermission to *[][DatasetGrant], whose Actions is a [DatasetGrantAction] slice.
// Write a grant as a level with [DatasetGrantActionDatasetRead], [DatasetGrantActionDatasetWrite], and [DatasetGrantActionDatasetDelete], or convert a [DatasetAction] with DatasetGrantAction(action).
// [DatasetSpec].PermittedActions is gone, and [StripDatasetServerFields] no longer clears it.
// There is no alias, because a struct field type cannot be aliased.
//
// # Migration guide (v1.41.0)
//
// [DatasetRetention] gained SessionReplays, so a dataset's session replay retention now survives a read and a write.
//
// The Darkplane experiments are now auto-merge tests.
// Every Experiment* type is renamed to AutoMergeTest*, for example ExperimentDefinition is now [AutoMergeTest], ExperimentResultDefinition is now [AutoMergeTestResult], and ExperimentAvailabilityResponse is now [AutoMergeTestAvailability].
// The enum constants follow the same rename, for example ExperimentStatusRunning is now [AutoMergeTestStatusRunning].
// The endpoints moved from /api/darkplane/.../experiments to /api/darkplane/.../tests, so use [ClientWithResponses.GetApiDarkplaneRepositoriesRepositoryIdTestsWithResponse], [ClientWithResponses.PostApiDarkplaneRepositoriesRepositoryIdTestsWithResponse], [ClientWithResponses.GetApiDarkplaneRepositoriesRepositoryIdTestsAvailabilityWithResponse], [ClientWithResponses.GetApiDarkplaneTestsTestIdWithResponse], and [ClientWithResponses.GetApiDarkplaneTestsTestIdResultsResultIdWithResponse].
// The test and result kinds changed on the wire from DarkplaneExperiment and DarkplaneExperimentResult to [AutoMergeTestKindAutoMergeTest] and [AutoMergeTestResultKindAutoMergeTestResult].
//
// The Darkplane sample kind changed on the wire from DarkplaneSample to AutoMergeSample, so SampleKindDarkplaneSample is now [SampleKindAutoMergeSample].
// The sample name, creator, repository id, last-used time, and pull request count moved out of [SampleSpec] and [PutSampleSpec], and sample metadata uses [SampleAnnotations] and [SampleWriteAnnotations].
// SampleMergedWithinDays is now [SampleMergedWithin], and MovingSampleFilters is now a [FilterCriteria] in [MovingSampleSelector].Filters.
//
// The spec removed AgreementOutcome, PrWorkType, and AgenticWorkflowAgent.Description, with no replacement.
//
// There are no aliases, because the endpoints moved and the kind values changed on the wire, so code that used the old names needs review anyway.
//
// # Migration guide (v1.44.0)
//
// [SloAnnotations] gained Dash0ComenableDefaultCheckRules for dash0.com/enable-default-check-rules, which turns the built-in check rule of an SLO on or off.
// It also gained the read-only Dash0CombuiltInAlertEnabled for dash0.com/built-in-alert-enabled.
// A decoded SLO now carries these keys in the typed fields, not in [SloAnnotations].AdditionalProperties, so read them from the fields instead of with [SloAnnotations.Get].
//
// [StripSLOServerFields] now also removes dash0.com/built-in-alert-enabled and dash0.com/window-start, so read them before stripping.
// It keeps dash0.com/enable-default-check-rules.
//
// Each required connector of an agentic workflow now needs an access suffix, and the API rejects a value without one.
// The AgenticWorkflowRequiredConnector constants without a suffix, such as AgenticWorkflowRequiredConnectorGithubUser, are removed.
// Use the Wildcard constant, such as [AgenticWorkflowRequiredConnectorGithubUserWildcard], to keep the same requirement, or the Read or Write constant.
// There are no aliases, because the API rejects the old values.
//
// The generated PUT and DELETE calls of datasets, teams, Agent0 custom skills, AWS metric scrape configs and AWS log group instrumentation policies, such as [ClientWithResponses.PutApiDatasetsOriginOrIdWithResponse], take a params argument for the API's dryRun query parameter.
// Pass nil to keep the old behavior. The methods of [Client], such as [Client.UpdateDataset], are unchanged.
//
// # Migration guide (<NEXT_RELEASE>)
//
// [Client.GetCheckRule], [Client.CreateCheckRule], [Client.UpdateCheckRule], and [Client.DeleteCheckRule] use /api/check-rules instead of /api/alerting/check-rules.
// The new endpoint takes and returns a check rule as a monitoring.coreos.com/v1 PrometheusRule with exactly one group that holds exactly one alerting rule, the new [CheckRuleDefinition].
// /api/alerting/check-rules is unchanged, so older client releases keep working.
//
// [Client.GetCheckRule], [Client.CreateCheckRule], and [Client.UpdateCheckRule] take and return *[CheckRuleDefinition] instead of *[PrometheusAlertRule].
// [Client.ListCheckRules] and [Client.DeleteCheckRule] keep their signatures, and the list still uses /api/alerting/check-rules.
// Custom [Client] implementations and wrappers must change the three signatures.
// The dash0test.MockClient GetCheckRuleFunc, CreateCheckRuleFunc, and UpdateCheckRuleFunc fields change the same way.
//
// /api/check-rules also serves SQL check rules, which a [CheckRuleDefinition] cannot hold.
// [Client.ListCheckRules] leaves them out, [Client.GetCheckRule] returns an error for one, and a create or update with the origin or ID of one returns a conflict error ([IsConflict]).
// [Client.DeleteCheckRule] deletes a SQL check rule, where /api/alerting/check-rules returned a not-found error.
//
// The API reads a check rule's settings from the PrometheusRule itself.
// The name is "<group name> - <alert>", or "<alert>" when both are the same; [GetCheckRuleName] returns it.
// Thresholds, the enabled flag, and detectors are the [AnnotationThresholdCritical], [AnnotationThresholdDegraded], [AnnotationPrometheusRuleEnabled], and detector annotations on the alerting rule.
// The API merges metadata.annotations into the rule's annotations, with the rule's keys winning, and returns the merged keys on the rule.
// It stores the group name, metadata.name, and apiVersion, so a read returns them as written, but it returns durations in Go form, such as "5m0s" for "5m".
// It rejects the dash0.com/enabled metadata annotation and a group's query_offset with 400.
//
// The check rule helpers take *[CheckRuleDefinition] and work on its metadata labels:
// [GetCheckRuleID], [SetCheckRuleID], [SetCheckRuleIDIfAbsent], and [ClearCheckRuleID] use the dash0.com/id label, which holds the ID the server assigned,
// and [GetCheckRuleDataset] and [SetCheckRuleDataset] use the dash0.com/dataset label.
// A [PrometheusAlertRule]'s Id held the check rule's origin; a [CheckRuleDefinition] keeps the origin in its dash0.com/origin label, which GetOrigin returns.
// [PrometheusAlertRuleApiListItem].Id still holds the origin of a check rule that has one.
// [CheckRuleDefinition] UpsertKeys returns (true, true), so an upsert goes to the origin when there is one.
//
// [StripCheckRuleServerFields] removes the dash0.com/id, dash0.com/dataset, dash0.com/version, and dash0.com/source labels and the dash0.com/created-at, dash0.com/updated-at, and dash0.com/deleted-at annotations, and keeps dash0.com/origin, dash0.com/folder-path, and dash0.com/sharing.
// Strip a check rule read from the API before creating it elsewhere: [Client.CreateCheckRule] returns 400 when the dash0.com/id label is set.
// It still removes dash0.com/origin from the alerting rule's labels, which are Prometheus alert labels.
//
// [ConvertPrometheusAlertRuleToCheckRuleDefinition] converts a flat check rule, such as a CheckRule document older dash0-cli releases export, to a [CheckRuleDefinition].
// yaml.ParseAsCheckRuleDefinitions parses a CheckRule or a PrometheusRule CRD into one [CheckRuleDefinition] per alerting rule.
// The flat conversions are deprecated, because the API now does them: [ConvertPrometheusRuleToPrometheusAlertRule], yaml.UnmarshalPrometheusRule, yaml.MarshalPrometheusRule, and yaml.ParseAsPrometheusAlertRules.
// Unmarshal a PrometheusRule document into a [CheckRuleDefinition] with yaml.Unmarshal, and marshal one with sigs.k8s.io/yaml.
// [Client.ImportCheckRule] still takes a [PrometheusAlertRule].

// ListRepositorySettingsVersionsResponse is a deprecated alias for [DarkplaneListRepositorySettingsVersionsResponse].
//
// Deprecated: since v1.39.0. Use [DarkplaneListRepositorySettingsVersionsResponse] instead.
type ListRepositorySettingsVersionsResponse = DarkplaneListRepositorySettingsVersionsResponse

// DashboardDefinitionKind is a deprecated alias for [DashboardKind].
//
// Deprecated: since v1.32.0. Use [DashboardKind] instead.
type DashboardDefinitionKind = DashboardKind

// DashboardSource is a deprecated alias for [CrdSource].
//
// Deprecated: since v1.12.0. Use [CrdSource] instead.
type DashboardSource = CrdSource

// DashboardSourceApi is a deprecated alias for [Api].
//
// Deprecated: since v1.12.0. Use [Api] instead.
const DashboardSourceApi = Api

// DashboardSourceOperator is a deprecated alias for [Operator].
//
// Deprecated: since v1.12.0. Use [Operator] instead.
const DashboardSourceOperator = Operator

// DashboardSourceTerraform is a deprecated alias for [Terraform].
//
// Deprecated: since v1.12.0. Use [Terraform] instead.
const DashboardSourceTerraform = Terraform

// DashboardSourceUi is a deprecated alias for [Ui].
//
// Deprecated: since v1.12.0. Use [Ui] instead.
const DashboardSourceUi = Ui

// SignalToMetricsSource is a deprecated alias for [CrdSource].
//
// Deprecated: since v1.12.0. Use [CrdSource] instead.
type SignalToMetricsSource = CrdSource

// SignalToMetricsSourceApi is a deprecated alias for [Api].
//
// Deprecated: since v1.12.0. Use [Api] instead.
const SignalToMetricsSourceApi = Api

// SignalToMetricsSourceOperator is a deprecated alias for [Operator].
//
// Deprecated: since v1.12.0. Use [Operator] instead.
const SignalToMetricsSourceOperator = Operator

// SignalToMetricsSourceTerraform is a deprecated alias for [Terraform].
//
// Deprecated: since v1.12.0. Use [Terraform] instead.
const SignalToMetricsSourceTerraform = Terraform

// SignalToMetricsSourceUi is a deprecated alias for [Ui].
//
// Deprecated: since v1.12.0. Use [Ui] instead.
const SignalToMetricsSourceUi = Ui

// AwsLambda is a deprecated alias for [ViewTypeAwsLambda].
//
// Deprecated: since v1.25.0. Use [ViewTypeAwsLambda] instead.
const AwsLambda = ViewTypeAwsLambda

// FailedChecks is a deprecated alias for [ViewTypeFailedChecks].
//
// Deprecated: since v1.25.0. Use [ViewTypeFailedChecks] instead.
const FailedChecks = ViewTypeFailedChecks

// GcpCloudRunJobs is a deprecated alias for [ViewTypeGcpCloudRunJobs].
//
// Deprecated: since v1.25.0. Use [ViewTypeGcpCloudRunJobs] instead.
const GcpCloudRunJobs = ViewTypeGcpCloudRunJobs

// GcpCloudRunServices is a deprecated alias for [ViewTypeGcpCloudRunServices].
//
// Deprecated: since v1.25.0. Use [ViewTypeGcpCloudRunServices] instead.
const GcpCloudRunServices = ViewTypeGcpCloudRunServices

// GcpCloudSqlInstances is a deprecated alias for [ViewTypeGcpCloudSqlInstances].
//
// Deprecated: since v1.25.0. Use [ViewTypeGcpCloudSqlInstances] instead.
const GcpCloudSqlInstances = ViewTypeGcpCloudSqlInstances

// GcpCloudStorage is a deprecated alias for [ViewTypeGcpCloudStorage].
//
// Deprecated: since v1.25.0. Use [ViewTypeGcpCloudStorage] instead.
const GcpCloudStorage = ViewTypeGcpCloudStorage

// GcpPubsub is a deprecated alias for [ViewTypeGcpPubsub].
//
// Deprecated: since v1.25.0. Use [ViewTypeGcpPubsub] instead.
const GcpPubsub = ViewTypeGcpPubsub

// Dash0Comv1alpha1 is a deprecated alias for [TeamApiVersionDash0Comv1alpha1].
//
// Deprecated: since v1.28.0. Use [TeamApiVersionDash0Comv1alpha1] instead.
const Dash0Comv1alpha1 = TeamApiVersionDash0Comv1alpha1

// Logs is a deprecated alias for [ViewTypeLogs].
//
// Deprecated: since v1.25.0. Use [ViewTypeLogs] instead.
const Logs = ViewTypeLogs

// Metrics is a deprecated alias for [ViewTypeMetrics].
//
// Deprecated: since v1.25.0. Use [ViewTypeMetrics] instead.
const Metrics = ViewTypeMetrics

// Profiles is a deprecated alias for [ViewTypeProfiles].
//
// Deprecated: since v1.25.0. Use [ViewTypeProfiles] instead.
const Profiles = ViewTypeProfiles

// Resources is a deprecated alias for [ViewTypeResources].
//
// Deprecated: since v1.25.0. Use [ViewTypeResources] instead.
const Resources = ViewTypeResources

// Services is a deprecated alias for [ViewTypeServices].
//
// Deprecated: since v1.25.0. Use [ViewTypeServices] instead.
const Services = ViewTypeServices

// Slos is a deprecated alias for [ViewTypeSlos].
//
// Deprecated: since v1.25.0. Use [ViewTypeSlos] instead.
const Slos = ViewTypeSlos

// Spans is a deprecated alias for [ViewTypeSpans].
//
// Deprecated: since v1.25.0. Use [ViewTypeSpans] instead.
const Spans = ViewTypeSpans

// Sql is a deprecated alias for [ViewTypeSql].
//
// Deprecated: since v1.25.0. Use [ViewTypeSql] instead.
const Sql = ViewTypeSql

// WebEvents is a deprecated alias for [ViewTypeWebEvents].
//
// Deprecated: since v1.25.0. Use [ViewTypeWebEvents] instead.
const WebEvents = ViewTypeWebEvents

// Restricted is a deprecated alias for [DatasetRestrictionRestricted].
//
// Deprecated: since v1.25.0. Use [DatasetRestrictionRestricted] instead.
const Restricted = DatasetRestrictionRestricted

// Unrestricted is a deprecated alias for [DatasetRestrictionUnrestricted].
//
// Deprecated: since v1.25.0. Use [DatasetRestrictionUnrestricted] instead.
const Unrestricted = DatasetRestrictionUnrestricted

// Deprecated: since v1.12.3. Use [SpamFilterApiVersionV1alpha1] instead
// (the enum value on the wider [SpamFilterApiVersion] type generated by the
// current upstream spec).
const V1alpha1 = SpamFilterApiVersionV1alpha1

// Dash0SpamFilter is a deprecated alias for [SpamFilterDefinitionKindDash0SpamFilter].
//
// Deprecated: since v1.12.1. Use [SpamFilterDefinitionKindDash0SpamFilter] instead.
const Dash0SpamFilter = SpamFilterDefinitionKindDash0SpamFilter

// HttpRequestBodyKindForm is a deprecated alias for [Form].
//
// Deprecated: since v1.16.0. Use [Form] instead.
const HttpRequestBodyKindForm = Form

// HttpRequestBodyKindGraphql is a deprecated alias for [Graphql].
//
// Deprecated: since v1.16.0. Use [Graphql] instead.
const HttpRequestBodyKindGraphql = Graphql

// HttpRequestBodyKindJson is a deprecated alias for [Json].
//
// Deprecated: since v1.16.0. Use [Json] instead.
const HttpRequestBodyKindJson = Json

// HttpRequestBodyKindRaw is a deprecated alias for [Raw].
//
// Deprecated: since v1.16.0. Use [Raw] instead.
const HttpRequestBodyKindRaw = Raw

// Adaptive is a deprecated alias for [SamplingModeAdaptive].
//
// Deprecated: since v1.21.0. Use [SamplingModeAdaptive] instead.
const Adaptive = SamplingModeAdaptive

// Disabled is a deprecated alias for [SamplingModeDisabled].
//
// Deprecated: since v1.21.0. Use [SamplingModeDisabled] instead.
const Disabled = SamplingModeDisabled

// Continue is a deprecated alias for [AgenticWorkflowTriggerDeliveryContinue].
//
// Deprecated: since v1.23.0. Use [AgenticWorkflowTriggerDeliveryContinue] instead.
const Continue = AgenticWorkflowTriggerDeliveryContinue

// Spawn is a deprecated alias for [AgenticWorkflowTriggerDeliverySpawn].
//
// Deprecated: since v1.23.0. Use [AgenticWorkflowTriggerDeliverySpawn] instead.
const Spawn = AgenticWorkflowTriggerDeliverySpawn

// None is a deprecated alias for [OAuthTokenEndpointAuthMethodNone].
//
// Deprecated: since v1.23.0. Use [OAuthTokenEndpointAuthMethodNone] instead.
const None = OAuthTokenEndpointAuthMethodNone

// Alternative is a deprecated alias for [SignalToMetricsTargetDatasetModeAlternative].
//
// Deprecated: since v1.23.0. Use [SignalToMetricsTargetDatasetModeAlternative] instead.
const Alternative = SignalToMetricsTargetDatasetModeAlternative

// Both is a deprecated alias for [SignalToMetricsTargetDatasetModeBoth].
//
// Deprecated: since v1.23.0. Use [SignalToMetricsTargetDatasetModeBoth] instead.
const Both = SignalToMetricsTargetDatasetModeBoth

// Original is a deprecated alias for [SignalToMetricsTargetDatasetModeOriginal].
//
// Deprecated: since v1.23.0. Use [SignalToMetricsTargetDatasetModeOriginal] instead.
const Original = SignalToMetricsTargetDatasetModeOriginal

// Failure is a deprecated alias for [SloRawTypeFailure].
//
// Deprecated: since v1.23.0. Use [SloRawTypeFailure] instead.
const Failure = SloRawTypeFailure

// Success is a deprecated alias for [SloRawTypeSuccess].
//
// Deprecated: since v1.23.0. Use [SloRawTypeSuccess] instead.
const Success = SloRawTypeSuccess

// DarkplanePullRequestEvaluation is a deprecated alias for [WebhookAgenticWorkflowTriggerKindDarkplanePullRequestEvaluation].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindDarkplanePullRequestEvaluation] instead.
const DarkplanePullRequestEvaluation = WebhookAgenticWorkflowTriggerKindDarkplanePullRequestEvaluation

// FailedCheckNew is a deprecated alias for [WebhookAgenticWorkflowTriggerKindFailedCheckNew].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindFailedCheckNew] instead.
const FailedCheckNew = WebhookAgenticWorkflowTriggerKindFailedCheckNew

// GithubCheckRun is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubCheckRun].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubCheckRun] instead.
const GithubCheckRun = WebhookAgenticWorkflowTriggerKindGithubCheckRun

// GithubCheckSuite is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubCheckSuite].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubCheckSuite] instead.
const GithubCheckSuite = WebhookAgenticWorkflowTriggerKindGithubCheckSuite

// GithubDeployment is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubDeployment].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubDeployment] instead.
const GithubDeployment = WebhookAgenticWorkflowTriggerKindGithubDeployment

// GithubDeploymentStatus is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubDeploymentStatus].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubDeploymentStatus] instead.
const GithubDeploymentStatus = WebhookAgenticWorkflowTriggerKindGithubDeploymentStatus

// GithubIssueComment is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubIssueComment].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubIssueComment] instead.
const GithubIssueComment = WebhookAgenticWorkflowTriggerKindGithubIssueComment

// GithubPullRequest is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubPullRequest].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubPullRequest] instead.
const GithubPullRequest = WebhookAgenticWorkflowTriggerKindGithubPullRequest

// GithubPullRequestReview is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubPullRequestReview].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubPullRequestReview] instead.
const GithubPullRequestReview = WebhookAgenticWorkflowTriggerKindGithubPullRequestReview

// GithubPullRequestReviewComment is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubPullRequestReviewComment].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubPullRequestReviewComment] instead.
const GithubPullRequestReviewComment = WebhookAgenticWorkflowTriggerKindGithubPullRequestReviewComment

// GithubRelease is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubRelease].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubRelease] instead.
const GithubRelease = WebhookAgenticWorkflowTriggerKindGithubRelease

// GithubWorkflowDispatch is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubWorkflowDispatch].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubWorkflowDispatch] instead.
const GithubWorkflowDispatch = WebhookAgenticWorkflowTriggerKindGithubWorkflowDispatch

// GithubWorkflowJob is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubWorkflowJob].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubWorkflowJob] instead.
const GithubWorkflowJob = WebhookAgenticWorkflowTriggerKindGithubWorkflowJob

// GithubWorkflowRun is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubWorkflowRun].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubWorkflowRun] instead.
const GithubWorkflowRun = WebhookAgenticWorkflowTriggerKindGithubWorkflowRun

// GitlabMergeRequest is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGitlabMergeRequest].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGitlabMergeRequest] instead.
const GitlabMergeRequest = WebhookAgenticWorkflowTriggerKindGitlabMergeRequest

// GitlabNote is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGitlabNote].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGitlabNote] instead.
const GitlabNote = WebhookAgenticWorkflowTriggerKindGitlabNote

// LinearComment is a deprecated alias for [WebhookAgenticWorkflowTriggerKindLinearComment].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindLinearComment] instead.
const LinearComment = WebhookAgenticWorkflowTriggerKindLinearComment

// Manual is a deprecated alias for [WebhookAgenticWorkflowTriggerKindManual].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindManual] instead.
const Manual = WebhookAgenticWorkflowTriggerKindManual

// Schedule is a deprecated alias for [WebhookAgenticWorkflowTriggerKindSchedule].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindSchedule] instead.
const Schedule = WebhookAgenticWorkflowTriggerKindSchedule

// SlackBotFailedCheckNew is a deprecated alias for [WebhookAgenticWorkflowTriggerKindSlackBotFailedCheckNew].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindSlackBotFailedCheckNew] instead.
const SlackBotFailedCheckNew = WebhookAgenticWorkflowTriggerKindSlackBotFailedCheckNew

// SlackBotMessage is a deprecated alias for [WebhookAgenticWorkflowTriggerKindSlackBotMessage].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindSlackBotMessage] instead.
const SlackBotMessage = WebhookAgenticWorkflowTriggerKindSlackBotMessage

// SlackBotReaction is a deprecated alias for [WebhookAgenticWorkflowTriggerKindSlackBotReaction].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindSlackBotReaction] instead.
const SlackBotReaction = WebhookAgenticWorkflowTriggerKindSlackBotReaction

// Webhook is a deprecated alias for [WebhookAgenticWorkflowTriggerKindWebhook].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindWebhook] instead.
const Webhook = WebhookAgenticWorkflowTriggerKindWebhook

// V1alpha2 is a deprecated alias for [SpamFilterApiVersionV1Alpha2V1alpha2].
//
// Deprecated: since v1.29.0. Use [SpamFilterApiVersionV1Alpha2V1alpha2] instead.
const V1alpha2 = SpamFilterApiVersionV1Alpha2V1alpha2

// Contains is a deprecated alias for [StringAssertionOperatorContains].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorContains] instead.
const Contains = StringAssertionOperatorContains

// Csv is a deprecated alias for [WebEventExportFormatCsv].
//
// Deprecated: since v1.29.0. Use [WebEventExportFormatCsv] instead.
const Csv = WebEventExportFormatCsv

// DoesNotContain is a deprecated alias for [StringAssertionOperatorDoesNotContain].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorDoesNotContain] instead.
const DoesNotContain = StringAssertionOperatorDoesNotContain

// DoesNotEndWith is a deprecated alias for [StringAssertionOperatorDoesNotEndWith].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorDoesNotEndWith] instead.
const DoesNotEndWith = StringAssertionOperatorDoesNotEndWith

// DoesNotMatch is a deprecated alias for [StringAssertionOperatorDoesNotMatch].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorDoesNotMatch] instead.
const DoesNotMatch = StringAssertionOperatorDoesNotMatch

// DoesNotStartWith is a deprecated alias for [StringAssertionOperatorDoesNotStartWith].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorDoesNotStartWith] instead.
const DoesNotStartWith = StringAssertionOperatorDoesNotStartWith

// EndsWith is a deprecated alias for [StringAssertionOperatorEndsWith].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorEndsWith] instead.
const EndsWith = StringAssertionOperatorEndsWith

// Github is a deprecated alias for [DarkplaneProviderGithub].
//
// Deprecated: since v1.29.0. Use [DarkplaneProviderGithub] instead.
const Github = DarkplaneProviderGithub

// GithubPush is a deprecated alias for [WebhookAgenticWorkflowTriggerKindGithubPush].
//
// Deprecated: since v1.29.0. Use [WebhookAgenticWorkflowTriggerKindGithubPush] instead.
const GithubPush = WebhookAgenticWorkflowTriggerKindGithubPush

// Gitlab is a deprecated alias for [DarkplaneProviderGitlab].
//
// Deprecated: since v1.29.0. Use [DarkplaneProviderGitlab] instead.
const Gitlab = DarkplaneProviderGitlab

// Gt is a deprecated alias for [SloComparisonOperatorGt].
//
// Deprecated: since v1.29.0. Use [SloComparisonOperatorGt] instead.
const Gt = SloComparisonOperatorGt

// Gte is a deprecated alias for [SloComparisonOperatorGte].
//
// Deprecated: since v1.29.0. Use [SloComparisonOperatorGte] instead.
const Gte = SloComparisonOperatorGte

// Is is a deprecated alias for [StringAssertionOperatorIs].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorIs] instead.
const Is = StringAssertionOperatorIs

// IsNot is a deprecated alias for [StringAssertionOperatorIsNot].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorIsNot] instead.
const IsNot = StringAssertionOperatorIsNot

// IsNotOneOf is a deprecated alias for [StringAssertionOperatorIsNotOneOf].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorIsNotOneOf] instead.
const IsNotOneOf = StringAssertionOperatorIsNotOneOf

// IsNotSet is a deprecated alias for [StringAssertionOperatorIsNotSet].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorIsNotSet] instead.
const IsNotSet = StringAssertionOperatorIsNotSet

// IsOneOf is a deprecated alias for [StringAssertionOperatorIsOneOf].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorIsOneOf] instead.
const IsOneOf = StringAssertionOperatorIsOneOf

// IsSet is a deprecated alias for [StringAssertionOperatorIsSet].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorIsSet] instead.
const IsSet = StringAssertionOperatorIsSet

// Lt is a deprecated alias for [SloComparisonOperatorLt].
//
// Deprecated: since v1.29.0. Use [SloComparisonOperatorLt] instead.
const Lt = SloComparisonOperatorLt

// Lte is a deprecated alias for [SloComparisonOperatorLte].
//
// Deprecated: since v1.29.0. Use [SloComparisonOperatorLte] instead.
const Lte = SloComparisonOperatorLte

// Matches is a deprecated alias for [StringAssertionOperatorMatches].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorMatches] instead.
const Matches = StringAssertionOperatorMatches

// N120d is a deprecated alias for [RetentionClassN120d].
//
// Deprecated: since v1.29.0. Use [RetentionClassN120d] instead.
const N120d = RetentionClassN120d

// N210d is a deprecated alias for [RetentionClassN210d].
//
// Deprecated: since v1.29.0. Use [RetentionClassN210d] instead.
const N210d = RetentionClassN210d

// N30d is a deprecated alias for [RetentionClassN30d].
//
// Deprecated: since v1.29.0. Use [RetentionClassN30d] instead.
const N30d = RetentionClassN30d

// N390d is a deprecated alias for [RetentionClassN390d].
//
// Deprecated: since v1.29.0. Use [RetentionClassN390d] instead.
const N390d = RetentionClassN390d

// N60d is a deprecated alias for [RetentionClassN60d].
//
// Deprecated: since v1.29.0. Use [RetentionClassN60d] instead.
const N60d = RetentionClassN60d

// N90d is a deprecated alias for [RetentionClassN90d].
//
// Deprecated: since v1.29.0. Use [RetentionClassN90d] instead.
const N90d = RetentionClassN90d

// Ndjson is a deprecated alias for [WebEventExportFormatNdjson].
//
// Deprecated: since v1.29.0. Use [WebEventExportFormatNdjson] instead.
const Ndjson = WebEventExportFormatNdjson

// StartsWith is a deprecated alias for [StringAssertionOperatorStartsWith].
//
// Deprecated: since v1.29.0. Use [StringAssertionOperatorStartsWith] instead.
const StartsWith = StringAssertionOperatorStartsWith

// Txt is a deprecated alias for [WebEventExportFormatTxt].
//
// Deprecated: since v1.29.0. Use [WebEventExportFormatTxt] instead.
const Txt = WebEventExportFormatTxt

// Yaml is a deprecated alias for [WebEventExportFormatYaml].
//
// Deprecated: since v1.29.0. Use [WebEventExportFormatYaml] instead.
const Yaml = WebEventExportFormatYaml

// Approve is a deprecated alias for [DarkplaneAutoApprovalDecisionApprove].
//
// Deprecated: since v1.38.0. Use [DarkplaneAutoApprovalDecisionApprove] instead.
const Approve = DarkplaneAutoApprovalDecisionApprove

// Auto is a deprecated alias for [Agent0ModelSpecReasoningSummaryAuto].
//
// Deprecated: since v1.38.0. Use [Agent0ModelSpecReasoningSummaryAuto] instead.
const Auto = Agent0ModelSpecReasoningSummaryAuto

// AutoApprove is a deprecated alias for [DarkplaneAutoApprovalModeAutoApprove].
//
// Deprecated: since v1.38.0. Use [DarkplaneAutoApprovalModeAutoApprove] instead.
const AutoApprove = DarkplaneAutoApprovalModeAutoApprove

// AutoMerge is a deprecated alias for [DarkplaneAutoApprovalModeAutoMerge].
//
// Deprecated: since v1.38.0. Use [DarkplaneAutoApprovalModeAutoMerge] instead.
const AutoMerge = DarkplaneAutoApprovalModeAutoMerge

// Create is a deprecated alias for [LinearWebhookActionCreate].
//
// Deprecated: since v1.36.0. Use [LinearWebhookActionCreate] instead.
const Create = LinearWebhookActionCreate

// DarkplaneAutoApprovalEvaluationId is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalEvaluationId].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalEvaluationId] instead.
const DarkplaneAutoApprovalEvaluationId = DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalEvaluationId

// DarkplaneAutoApprovalReasoning is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalReasoning].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalReasoning] instead.
const DarkplaneAutoApprovalReasoning = DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalReasoning

// DarkplaneAutoApprovalScore is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalScore].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalScore] instead.
const DarkplaneAutoApprovalScore = DarkplaneEvaluationTriggerVariableNameDarkplaneAutoApprovalScore

// DarkplaneCommitSha is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplaneCommitSha].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplaneCommitSha] instead.
const DarkplaneCommitSha = DarkplaneEvaluationTriggerVariableNameDarkplaneCommitSha

// DarkplanePullRequestId is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestId].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestId] instead.
const DarkplanePullRequestId = DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestId

// DarkplanePullRequestNumber is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestNumber].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestNumber] instead.
const DarkplanePullRequestNumber = DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestNumber

// DarkplanePullRequestUrl is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestUrl].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestUrl] instead.
const DarkplanePullRequestUrl = DarkplaneEvaluationTriggerVariableNameDarkplanePullRequestUrl

// DarkplaneRepository is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplaneRepository].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplaneRepository] instead.
const DarkplaneRepository = DarkplaneEvaluationTriggerVariableNameDarkplaneRepository

// DarkplaneRepositoryId is a deprecated alias for [DarkplaneEvaluationTriggerVariableNameDarkplaneRepositoryId].
//
// Deprecated: since v1.38.0. Use [DarkplaneEvaluationTriggerVariableNameDarkplaneRepositoryId] instead.
const DarkplaneRepositoryId = DarkplaneEvaluationTriggerVariableNameDarkplaneRepositoryId

// DryRun is a deprecated alias for [DarkplaneAutoApprovalModeDryRun].
//
// Deprecated: since v1.38.0. Use [DarkplaneAutoApprovalModeDryRun] instead.
const DryRun = DarkplaneAutoApprovalModeDryRun

// Hold is a deprecated alias for [DarkplaneAutoApprovalDecisionHold].
//
// Deprecated: since v1.38.0. Use [DarkplaneAutoApprovalDecisionHold] instead.
const Hold = DarkplaneAutoApprovalDecisionHold

// Off is a deprecated alias for [SyntheticCheckRetriesOffKindOff].
//
// Deprecated: since v1.38.0. Use [SyntheticCheckRetriesOffKindOff] instead.
const Off = SyntheticCheckRetriesOffKindOff

// Remove is a deprecated alias for [LinearWebhookActionRemove].
//
// Deprecated: since v1.36.0. Use [LinearWebhookActionRemove] instead.
const Remove = LinearWebhookActionRemove

// Update is a deprecated alias for [LinearWebhookActionUpdate].
//
// Deprecated: since v1.36.0. Use [LinearWebhookActionUpdate] instead.
const Update = LinearWebhookActionUpdate
