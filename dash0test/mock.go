package dash0test

import (
	"context"
	"time"

	"github.com/dash0hq/dash0-api-client-go"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/ptrace"
)

// MockClient is a configurable mock implementation of dash0.Client.
// Set the function fields to customize behavior for each test.
//
// Example:
//
//	mock := &dash0test.MockClient{
//	    ListDashboardsFunc: func(ctx context.Context, dataset *string) ([]*dash0.DashboardApiListItem, error) {
//	        return []*dash0.DashboardApiListItem{{Id: dash0.Ptr("test-id")}}, nil
//	    },
//	}
//	svc := NewMyService(mock) // accepts dash0.Client interface
//
// ListCheckRules, ListRecordingRules, ListSLOs, and their Iter variants drop any
// [dash0.ListOption] before calling their *Func field, so those fields cannot observe
// [dash0.WithOriginPrefix].
// Their signatures predate list options and are kept so existing mocks still compile.
// ListSignalToMetricsFunc, ListSignalToMetricsIterFunc, CountSignalToMetricsFunc, ListCustomSkillsFunc, ListCustomSkillsIterFunc, ListGenerativeAiEvaluationsFunc, and ListGenerativeAiEvaluationsIterFunc do receive the options.
type MockClient struct {
	// Dashboards
	ListDashboardsFunc     func(ctx context.Context, dataset *string) ([]*dash0.DashboardApiListItem, error)
	GetDashboardFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.DashboardDefinition, error)
	CreateDashboardFunc    func(ctx context.Context, dashboard *dash0.DashboardDefinition, dataset *string) (*dash0.DashboardDefinition, error)
	UpdateDashboardFunc    func(ctx context.Context, originOrID string, dashboard *dash0.DashboardDefinition, dataset *string) (*dash0.DashboardDefinition, error)
	DeleteDashboardFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListDashboardsIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.DashboardApiListItem]

	// Check Rules
	ListCheckRulesFunc     func(ctx context.Context, dataset *string) ([]*dash0.PrometheusAlertRuleApiListItem, error)
	GetCheckRuleFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.PrometheusAlertRule, error)
	CreateCheckRuleFunc    func(ctx context.Context, rule *dash0.PrometheusAlertRule, dataset *string) (*dash0.PrometheusAlertRule, error)
	UpdateCheckRuleFunc    func(ctx context.Context, originOrID string, rule *dash0.PrometheusAlertRule, dataset *string) (*dash0.PrometheusAlertRule, error)
	DeleteCheckRuleFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListCheckRulesIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.PrometheusAlertRuleApiListItem]

	// Synthetic Checks
	ListSyntheticChecksFunc     func(ctx context.Context, dataset *string) ([]*dash0.SyntheticChecksApiListItem, error)
	GetSyntheticCheckFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.SyntheticCheckDefinition, error)
	CreateSyntheticCheckFunc    func(ctx context.Context, check *dash0.SyntheticCheckDefinition, dataset *string) (*dash0.SyntheticCheckDefinition, error)
	UpdateSyntheticCheckFunc    func(ctx context.Context, originOrID string, check *dash0.SyntheticCheckDefinition, dataset *string) (*dash0.SyntheticCheckDefinition, error)
	DeleteSyntheticCheckFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListSyntheticChecksIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.SyntheticChecksApiListItem]

	// SLOs
	ListSLOsFunc     func(ctx context.Context, dataset *string) ([]*dash0.SloDefinition, error)
	GetSLOFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.SloDefinition, error)
	CreateSLOFunc    func(ctx context.Context, slo *dash0.SloDefinition, dataset *string) (*dash0.SloDefinition, error)
	UpdateSLOFunc    func(ctx context.Context, originOrID string, slo *dash0.SloDefinition, dataset *string) (*dash0.SloDefinition, error)
	DeleteSLOFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListSLOsIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.SloDefinition]

	// Datasets
	ListDatasetsFunc     func(ctx context.Context) ([]*dash0.DatasetDefinition, error)
	GetDatasetFunc       func(ctx context.Context, originOrID string) (*dash0.DatasetDefinition, error)
	CreateDatasetFunc    func(ctx context.Context, dataset *dash0.DatasetDefinition) (*dash0.DatasetDefinition, error)
	UpdateDatasetFunc    func(ctx context.Context, originOrID string, dataset *dash0.DatasetDefinition) (*dash0.DatasetDefinition, error)
	DeleteDatasetFunc    func(ctx context.Context, originOrID string) error
	ListDatasetsIterFunc func(ctx context.Context) *dash0.Iter[dash0.DatasetDefinition]

	// Auth tokens
	ListAuthTokensFunc     func(ctx context.Context) ([]*dash0.AuthTokenResponseDefinition, error)
	GetAuthTokenFunc       func(ctx context.Context, originOrID string) (*dash0.AuthTokenResponseDefinition, error)
	CreateAuthTokenFunc    func(ctx context.Context, token *dash0.AuthTokenDefinition) (*dash0.AuthTokenResponseDefinition, error)
	UpdateAuthTokenFunc    func(ctx context.Context, originOrID string, token *dash0.AuthTokenDefinition) (*dash0.AuthTokenResponseDefinition, error)
	DeleteAuthTokenFunc    func(ctx context.Context, originOrID string) error
	ListAuthTokensIterFunc func(ctx context.Context) *dash0.Iter[dash0.AuthTokenResponseDefinition]

	// AWS metric scrape configs
	GetAwsMetricScrapeConfigFunc    func(ctx context.Context, integrationID string) (*dash0.AwsMetricScrapeConfigDefinition, error)
	UpdateAwsMetricScrapeConfigFunc func(ctx context.Context, integrationID string, cfg *dash0.AwsMetricScrapeConfigDefinition) (*dash0.AwsMetricScrapeConfigDefinition, error)
	DeleteAwsMetricScrapeConfigFunc func(ctx context.Context, integrationID string) error

	ListDarkplaneRepositoriesFunc               func(ctx context.Context, search string) ([]dash0.RepositoryDefinition, error)
	FindDarkplaneRepositoryFunc                 func(ctx context.Context, slug string) (*dash0.RepositoryDefinition, error)
	GetDarkplaneRepositorySettingsFunc          func(ctx context.Context, repositoryID string) (*dash0.RepositorySettingsDefinition, error)
	UpdateDarkplaneRepositorySettingsFunc       func(ctx context.Context, repositoryID string, settings *dash0.RepositorySettingsDefinition) (*dash0.RepositorySettingsDefinition, error)
	DeleteDarkplaneRepositorySettingsFunc       func(ctx context.Context, repositoryID string) error
	ListDarkplaneRepositorySettingsVersionsFunc func(ctx context.Context, repositoryID string) ([]dash0.RepositorySettingsDefinition, error)

	ListDarkplaneSamplesFunc               func(ctx context.Context, repositoryID string) ([]dash0.SampleDefinition, error)
	GetDarkplaneSampleFunc                 func(ctx context.Context, originOrID string) (*dash0.SampleDefinition, error)
	CreateDarkplaneSampleFunc              func(ctx context.Context, sample *dash0.SampleDefinition) (*dash0.SampleDefinition, error)
	UpsertDarkplaneSampleFunc              func(ctx context.Context, originOrID string, sample *dash0.SampleDefinition) (*dash0.SampleDefinition, error)
	DeleteDarkplaneSampleFunc              func(ctx context.Context, originOrID string) error
	ListDarkplaneExperimentsFunc           func(ctx context.Context, repositoryID string, executionMode dash0.ExperimentExecutionMode) ([]dash0.ExperimentDefinition, error)
	GetDarkplaneExperimentFunc             func(ctx context.Context, experimentID string) (*dash0.GetExperimentResponse, error)
	GetDarkplaneExperimentResultFunc       func(ctx context.Context, experimentID, resultID string) (*dash0.GetExperimentResultResponse, error)
	GetDarkplaneExperimentAvailabilityFunc func(ctx context.Context, repositoryID, sampleOriginOrID string) (*dash0.ExperimentAvailabilityResponse, error)
	CreateDarkplaneExperimentFunc          func(ctx context.Context, repositoryID string, request *dash0.CreateExperimentRequest) (*dash0.CreateExperimentResponse, error)

	// AWS log-group instrumentation policies
	GetAwsLogGroupInstrumentationPolicyFunc    func(ctx context.Context, integrationID string) (*dash0.AwsLogGroupInstrumentationPolicy, error)
	UpdateAwsLogGroupInstrumentationPolicyFunc func(ctx context.Context, integrationID string, policy *dash0.AwsLogGroupInstrumentationPolicy) (*dash0.AwsLogGroupInstrumentationPolicy, error)
	DeleteAwsLogGroupInstrumentationPolicyFunc func(ctx context.Context, integrationID string, disposition dash0.AwsLogGroupPolicyDisposition, expectedRevision *int64) (*dash0.AwsLogGroupInstrumentationPolicy, error)

	// Views
	ListViewsFunc     func(ctx context.Context, dataset *string) ([]*dash0.ViewApiListItem, error)
	GetViewFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.ViewDefinition, error)
	CreateViewFunc    func(ctx context.Context, view *dash0.ViewDefinition, dataset *string) (*dash0.ViewDefinition, error)
	UpdateViewFunc    func(ctx context.Context, originOrID string, view *dash0.ViewDefinition, dataset *string) (*dash0.ViewDefinition, error)
	DeleteViewFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListViewsIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.ViewApiListItem]

	// Sampling Rules
	ListSamplingRulesFunc     func(ctx context.Context, dataset *string) ([]*dash0.SamplingDefinition, error)
	GetSamplingRuleFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.SamplingDefinition, error)
	CreateSamplingRuleFunc    func(ctx context.Context, rule *dash0.SamplingDefinition, dataset *string) (*dash0.SamplingDefinition, error)
	UpdateSamplingRuleFunc    func(ctx context.Context, originOrID string, rule *dash0.SamplingDefinition, dataset *string) (*dash0.SamplingDefinition, error)
	DeleteSamplingRuleFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListSamplingRulesIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.SamplingDefinition]

	// Telemetry Transformation Rules
	ListTelemetryTransformationRulesFunc     func(ctx context.Context, dataset *string, opts ...dash0.ListOption) ([]*dash0.TelemetryTransformationRuleDefinition, error)
	GetTelemetryTransformationRuleFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.TelemetryTransformationRuleDefinition, error)
	CreateTelemetryTransformationRuleFunc    func(ctx context.Context, rule *dash0.TelemetryTransformationRuleDefinition, dataset *string) (*dash0.TelemetryTransformationRuleDefinition, error)
	UpdateTelemetryTransformationRuleFunc    func(ctx context.Context, originOrID string, rule *dash0.TelemetryTransformationRuleDefinition, dataset *string) (*dash0.TelemetryTransformationRuleDefinition, error)
	DeleteTelemetryTransformationRuleFunc    func(ctx context.Context, originOrID string, updatedAt *time.Time, dataset *string) error
	ListTelemetryTransformationRulesIterFunc func(ctx context.Context, dataset *string, opts ...dash0.ListOption) *dash0.Iter[dash0.TelemetryTransformationRuleDefinition]

	// Time Series Aggregations
	ListTimeSeriesAggregationsFunc     func(ctx context.Context, dataset *string) ([]*dash0.TimeSeriesAggregationDefinition, error)
	GetTimeSeriesAggregationFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.TimeSeriesAggregationDefinition, error)
	CreateTimeSeriesAggregationFunc    func(ctx context.Context, aggregation *dash0.TimeSeriesAggregationDefinition, dataset *string) (*dash0.TimeSeriesAggregationDefinition, error)
	UpdateTimeSeriesAggregationFunc    func(ctx context.Context, originOrID string, aggregation *dash0.TimeSeriesAggregationDefinition, dataset *string) (*dash0.TimeSeriesAggregationDefinition, error)
	DeleteTimeSeriesAggregationFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListTimeSeriesAggregationsIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.TimeSeriesAggregationDefinition]

	// Signal-to-Metrics
	ListSignalToMetricsFunc     func(ctx context.Context, dataset *string, opts ...dash0.ListOption) ([]*dash0.SignalToMetricsDefinition, error)
	GetSignalToMetricsFunc      func(ctx context.Context, originOrID string, dataset *string) (*dash0.SignalToMetricsDefinition, error)
	CreateSignalToMetricsFunc   func(ctx context.Context, rule *dash0.SignalToMetricsDefinition, dataset *string) (*dash0.SignalToMetricsDefinition, error)
	UpdateSignalToMetricsFunc   func(ctx context.Context, originOrID string, rule *dash0.SignalToMetricsDefinition, dataset *string) (*dash0.SignalToMetricsDefinition, error)
	DeleteSignalToMetricsFunc   func(ctx context.Context, originOrID string, dataset *string) error
	ListSignalToMetricsIterFunc func(ctx context.Context, dataset *string, opts ...dash0.ListOption) *dash0.Iter[dash0.SignalToMetricsDefinition]
	CountSignalToMetricsFunc    func(ctx context.Context, dataset *string, opts ...dash0.ListOption) (*dash0.SignalToMetricsCounts, error)
	TestSignalToMetricsFunc     func(ctx context.Context, request *dash0.SignalToMetricsTestRequest, dataset *string) (*dash0.SignalToMetricsTestResponse, error)

	// Members
	ListMembersFunc     func(ctx context.Context) ([]*dash0.MemberDefinition, error)
	InviteMemberFunc    func(ctx context.Context, request *dash0.InviteMemberRequest) error
	DeleteMemberFunc    func(ctx context.Context, memberID string) error
	ListMembersIterFunc func(ctx context.Context) *dash0.Iter[dash0.MemberDefinition]

	// Teams
	ListTeamsFunc                func(ctx context.Context) ([]*dash0.TeamsListItem, error)
	CreateTeamFunc               func(ctx context.Context, team *dash0.TeamDefinitionV1Alpha1) (*dash0.TeamDefinitionV1Alpha1, error)
	UpsertTeamFunc               func(ctx context.Context, originOrID string, team *dash0.TeamDefinitionV1Alpha1) (*dash0.TeamDefinitionV1Alpha1, error)
	GetTeamFunc                  func(ctx context.Context, originOrID string) (*dash0.TeamDefinitionV1Alpha1, error)
	GetTeamWithAssetsFunc        func(ctx context.Context, originOrID string) (*dash0.GetTeamResponse, error)
	DeleteTeamFunc               func(ctx context.Context, originOrID string) error
	UpdateTeamDisplayFunc        func(ctx context.Context, originOrID string, display *dash0.TeamDisplay) error
	AddTeamMembersFunc           func(ctx context.Context, originOrID string, request *dash0.AddTeamMembersRequest) error
	RemoveTeamMemberFunc         func(ctx context.Context, originOrID string, memberID string) error
	ListTeamsIterFunc            func(ctx context.Context) *dash0.Iter[dash0.TeamsListItem]
	ResolveMemberIDsToEmailsFunc func(ctx context.Context, ids []string) ([]string, error)

	// Recording Rules
	ListRecordingRulesFunc     func(ctx context.Context, dataset *string) ([]*dash0.RecordingRule, error)
	GetRecordingRuleFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.RecordingRule, error)
	CreateRecordingRuleFunc    func(ctx context.Context, rule *dash0.RecordingRule, dataset *string) (*dash0.RecordingRule, error)
	UpdateRecordingRuleFunc    func(ctx context.Context, originOrID string, rule *dash0.RecordingRule, dataset *string) (*dash0.RecordingRule, error)
	DeleteRecordingRuleFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListRecordingRulesIterFunc func(ctx context.Context, dataset *string) *dash0.Iter[dash0.RecordingRule]

	// Agent0 Custom Skills
	ListCustomSkillsFunc     func(ctx context.Context, opts ...dash0.ListOption) ([]*dash0.SkillDefinition, error)
	GetCustomSkillFunc       func(ctx context.Context, originOrID string) (*dash0.SkillDefinition, error)
	CreateCustomSkillFunc    func(ctx context.Context, skill *dash0.SkillDefinition) (*dash0.SkillDefinition, error)
	UpdateCustomSkillFunc    func(ctx context.Context, originOrID string, skill *dash0.SkillDefinition) (*dash0.SkillDefinition, error)
	DeleteCustomSkillFunc    func(ctx context.Context, originOrID string) error
	ListCustomSkillsIterFunc func(ctx context.Context, opts ...dash0.ListOption) *dash0.Iter[dash0.SkillDefinition]

	// Generative AI Evaluations
	ListGenerativeAiEvaluationsFunc     func(ctx context.Context, dataset *string, opts ...dash0.ListOption) ([]*dash0.GenerativeAiEvaluationDefinition, error)
	GetGenerativeAiEvaluationFunc       func(ctx context.Context, originOrID string, dataset *string) (*dash0.GenerativeAiEvaluationDefinition, error)
	CreateGenerativeAiEvaluationFunc    func(ctx context.Context, evaluation *dash0.GenerativeAiEvaluationDefinition, dataset *string) (*dash0.GenerativeAiEvaluationDefinition, error)
	UpdateGenerativeAiEvaluationFunc    func(ctx context.Context, originOrID string, evaluation *dash0.GenerativeAiEvaluationDefinition, dataset *string) (*dash0.GenerativeAiEvaluationDefinition, error)
	DeleteGenerativeAiEvaluationFunc    func(ctx context.Context, originOrID string, dataset *string) error
	ListGenerativeAiEvaluationsIterFunc func(ctx context.Context, dataset *string, opts ...dash0.ListOption) *dash0.Iter[dash0.GenerativeAiEvaluationDefinition]

	// Notification Channels
	ListNotificationChannelsFunc     func(ctx context.Context) ([]*dash0.NotificationChannelDefinition, error)
	GetNotificationChannelFunc       func(ctx context.Context, originOrID string) (*dash0.NotificationChannelDefinition, error)
	CreateNotificationChannelFunc    func(ctx context.Context, channel *dash0.NotificationChannelDefinition) (*dash0.NotificationChannelDefinition, error)
	UpdateNotificationChannelFunc    func(ctx context.Context, originOrID string, channel *dash0.NotificationChannelDefinition) (*dash0.NotificationChannelDefinition, error)
	DeleteNotificationChannelFunc    func(ctx context.Context, originOrID string) error
	ListNotificationChannelsIterFunc func(ctx context.Context) *dash0.Iter[dash0.NotificationChannelDefinition]

	// Spam Filters
	ListSpamFiltersFunc          func(ctx context.Context, dataset *string) ([]*dash0.SpamFilter, error)
	ListSpamFilterObjectsFunc    func(ctx context.Context, dataset *string) ([]dash0.SpamFilterObject, error)
	GetSpamFilterFunc            func(ctx context.Context, originOrID string, dataset *string) (dash0.SpamFilterObject, error)
	CreateSpamFilterFunc         func(ctx context.Context, filter *dash0.SpamFilter, dataset *string) (*dash0.SpamFilter, error)
	UpdateSpamFilterFunc         func(ctx context.Context, originOrID string, filter *dash0.SpamFilter, dataset *string) (*dash0.SpamFilter, error)
	CreateSpamFilterV1Alpha2Func func(ctx context.Context, filter *dash0.SpamFilterV1Alpha2, dataset *string) (*dash0.SpamFilterV1Alpha2, error)
	UpdateSpamFilterV1Alpha2Func func(ctx context.Context, originOrID string, filter *dash0.SpamFilterV1Alpha2, dataset *string) (*dash0.SpamFilterV1Alpha2, error)
	DeleteSpamFilterFunc         func(ctx context.Context, originOrID string, dataset *string) error
	ListSpamFiltersIterFunc      func(ctx context.Context, dataset *string) *dash0.Iter[dash0.SpamFilter]

	// Spans
	GetSpansFunc     func(ctx context.Context, request *dash0.GetSpansRequest) (*dash0.GetSpansResponse, error)
	GetSpansIterFunc func(ctx context.Context, request *dash0.GetSpansRequest) *dash0.Iter[dash0.ResourceSpans]

	// Logs
	GetLogRecordsFunc     func(ctx context.Context, request *dash0.GetLogRecordsRequest) (*dash0.GetLogRecordsResponse, error)
	GetLogRecordsIterFunc func(ctx context.Context, request *dash0.GetLogRecordsRequest) *dash0.Iter[dash0.ResourceLogs]

	// Failed Checks
	GetFailedChecksFunc     func(ctx context.Context, request *dash0.GetFailedChecksRequest) (*dash0.GetFailedChecksResponse, error)
	GetFailedChecksIterFunc func(ctx context.Context, request *dash0.GetFailedChecksRequest) *dash0.Iter[dash0.Issue]

	// Import
	ImportCheckRuleFunc       func(ctx context.Context, rule *dash0.PrometheusAlertRule, dataset *string) (*dash0.PrometheusAlertRule, error)
	ImportDashboardFunc       func(ctx context.Context, dashboard *dash0.DashboardDefinition, dataset *string) (*dash0.DashboardDefinition, error)
	ImportSyntheticCheckFunc  func(ctx context.Context, check *dash0.SyntheticCheckDefinition, dataset *string) (*dash0.SyntheticCheckDefinition, error)
	ImportViewFunc            func(ctx context.Context, view *dash0.ViewDefinition, dataset *string) (*dash0.ViewDefinition, error)
	ImportSignalToMetricsFunc func(ctx context.Context, rules []*dash0.SignalToMetricsDefinition, dataset string) (*dash0.SignalToMetricsBulkUpsertResponse, error)

	// OTLP
	SendLogsFunc    func(ctx context.Context, logs plog.Logs, dataset *string) error
	SendMetricsFunc func(ctx context.Context, metrics pmetric.Metrics, dataset *string) error
	SendTracesFunc  func(ctx context.Context, traces ptrace.Traces, dataset *string) error
	CloseFunc       func(ctx context.Context) error

	// Inner
	InnerFunc func() *dash0.ClientWithResponses
}

// Dashboards

func (m *MockClient) ListDashboards(ctx context.Context, dataset *string) ([]*dash0.DashboardApiListItem, error) {
	if m.ListDashboardsFunc != nil {
		return m.ListDashboardsFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetDashboard(ctx context.Context, originOrID string, dataset *string) (*dash0.DashboardDefinition, error) {
	if m.GetDashboardFunc != nil {
		return m.GetDashboardFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateDashboard(ctx context.Context, dashboard *dash0.DashboardDefinition, dataset *string) (*dash0.DashboardDefinition, error) {
	if m.CreateDashboardFunc != nil {
		return m.CreateDashboardFunc(ctx, dashboard, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateDashboard(ctx context.Context, originOrID string, dashboard *dash0.DashboardDefinition, dataset *string) (*dash0.DashboardDefinition, error) {
	if m.UpdateDashboardFunc != nil {
		return m.UpdateDashboardFunc(ctx, originOrID, dashboard, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteDashboard(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteDashboardFunc != nil {
		return m.DeleteDashboardFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListDashboardsIter(ctx context.Context, dataset *string) *dash0.Iter[dash0.DashboardApiListItem] {
	if m.ListDashboardsIterFunc != nil {
		return m.ListDashboardsIterFunc(ctx, dataset)
	}
	return nil
}

// Check Rules

func (m *MockClient) ListCheckRules(ctx context.Context, dataset *string, _ ...dash0.ListOption) ([]*dash0.PrometheusAlertRuleApiListItem, error) {
	if m.ListCheckRulesFunc != nil {
		return m.ListCheckRulesFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetCheckRule(ctx context.Context, originOrID string, dataset *string) (*dash0.PrometheusAlertRule, error) {
	if m.GetCheckRuleFunc != nil {
		return m.GetCheckRuleFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateCheckRule(ctx context.Context, rule *dash0.PrometheusAlertRule, dataset *string) (*dash0.PrometheusAlertRule, error) {
	if m.CreateCheckRuleFunc != nil {
		return m.CreateCheckRuleFunc(ctx, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateCheckRule(ctx context.Context, originOrID string, rule *dash0.PrometheusAlertRule, dataset *string) (*dash0.PrometheusAlertRule, error) {
	if m.UpdateCheckRuleFunc != nil {
		return m.UpdateCheckRuleFunc(ctx, originOrID, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteCheckRule(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteCheckRuleFunc != nil {
		return m.DeleteCheckRuleFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListCheckRulesIter(ctx context.Context, dataset *string, _ ...dash0.ListOption) *dash0.Iter[dash0.PrometheusAlertRuleApiListItem] {
	if m.ListCheckRulesIterFunc != nil {
		return m.ListCheckRulesIterFunc(ctx, dataset)
	}
	return nil
}

// Synthetic Checks

func (m *MockClient) ListSyntheticChecks(ctx context.Context, dataset *string) ([]*dash0.SyntheticChecksApiListItem, error) {
	if m.ListSyntheticChecksFunc != nil {
		return m.ListSyntheticChecksFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetSyntheticCheck(ctx context.Context, originOrID string, dataset *string) (*dash0.SyntheticCheckDefinition, error) {
	if m.GetSyntheticCheckFunc != nil {
		return m.GetSyntheticCheckFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateSyntheticCheck(ctx context.Context, check *dash0.SyntheticCheckDefinition, dataset *string) (*dash0.SyntheticCheckDefinition, error) {
	if m.CreateSyntheticCheckFunc != nil {
		return m.CreateSyntheticCheckFunc(ctx, check, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateSyntheticCheck(ctx context.Context, originOrID string, check *dash0.SyntheticCheckDefinition, dataset *string) (*dash0.SyntheticCheckDefinition, error) {
	if m.UpdateSyntheticCheckFunc != nil {
		return m.UpdateSyntheticCheckFunc(ctx, originOrID, check, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteSyntheticCheck(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteSyntheticCheckFunc != nil {
		return m.DeleteSyntheticCheckFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListSyntheticChecksIter(ctx context.Context, dataset *string) *dash0.Iter[dash0.SyntheticChecksApiListItem] {
	if m.ListSyntheticChecksIterFunc != nil {
		return m.ListSyntheticChecksIterFunc(ctx, dataset)
	}
	return nil
}

// SLOs

func (m *MockClient) ListSLOs(ctx context.Context, dataset *string, _ ...dash0.ListOption) ([]*dash0.SloDefinition, error) {
	if m.ListSLOsFunc != nil {
		return m.ListSLOsFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetSLO(ctx context.Context, originOrID string, dataset *string) (*dash0.SloDefinition, error) {
	if m.GetSLOFunc != nil {
		return m.GetSLOFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateSLO(ctx context.Context, slo *dash0.SloDefinition, dataset *string) (*dash0.SloDefinition, error) {
	if m.CreateSLOFunc != nil {
		return m.CreateSLOFunc(ctx, slo, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateSLO(ctx context.Context, originOrID string, slo *dash0.SloDefinition, dataset *string) (*dash0.SloDefinition, error) {
	if m.UpdateSLOFunc != nil {
		return m.UpdateSLOFunc(ctx, originOrID, slo, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteSLO(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteSLOFunc != nil {
		return m.DeleteSLOFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListSLOsIter(ctx context.Context, dataset *string, _ ...dash0.ListOption) *dash0.Iter[dash0.SloDefinition] {
	if m.ListSLOsIterFunc != nil {
		return m.ListSLOsIterFunc(ctx, dataset)
	}
	return nil
}

// Datasets

func (m *MockClient) ListDatasets(ctx context.Context) ([]*dash0.DatasetDefinition, error) {
	if m.ListDatasetsFunc != nil {
		return m.ListDatasetsFunc(ctx)
	}
	return nil, nil
}

func (m *MockClient) GetDataset(ctx context.Context, originOrID string) (*dash0.DatasetDefinition, error) {
	if m.GetDatasetFunc != nil {
		return m.GetDatasetFunc(ctx, originOrID)
	}
	return nil, nil
}

func (m *MockClient) CreateDataset(ctx context.Context, dataset *dash0.DatasetDefinition) (*dash0.DatasetDefinition, error) {
	if m.CreateDatasetFunc != nil {
		return m.CreateDatasetFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateDataset(ctx context.Context, originOrID string, dataset *dash0.DatasetDefinition) (*dash0.DatasetDefinition, error) {
	if m.UpdateDatasetFunc != nil {
		return m.UpdateDatasetFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteDataset(ctx context.Context, originOrID string) error {
	if m.DeleteDatasetFunc != nil {
		return m.DeleteDatasetFunc(ctx, originOrID)
	}
	return nil
}

func (m *MockClient) ListDatasetsIter(ctx context.Context) *dash0.Iter[dash0.DatasetDefinition] {
	if m.ListDatasetsIterFunc != nil {
		return m.ListDatasetsIterFunc(ctx)
	}
	return nil
}

// AWS metric scrape configs

func (m *MockClient) GetAwsMetricScrapeConfig(ctx context.Context, integrationID string) (*dash0.AwsMetricScrapeConfigDefinition, error) {
	if m.GetAwsMetricScrapeConfigFunc != nil {
		return m.GetAwsMetricScrapeConfigFunc(ctx, integrationID)
	}
	return nil, nil
}

func (m *MockClient) UpdateAwsMetricScrapeConfig(ctx context.Context, integrationID string, cfg *dash0.AwsMetricScrapeConfigDefinition) (*dash0.AwsMetricScrapeConfigDefinition, error) {
	if m.UpdateAwsMetricScrapeConfigFunc != nil {
		return m.UpdateAwsMetricScrapeConfigFunc(ctx, integrationID, cfg)
	}
	return nil, nil
}

func (m *MockClient) DeleteAwsMetricScrapeConfig(ctx context.Context, integrationID string) error {
	if m.DeleteAwsMetricScrapeConfigFunc != nil {
		return m.DeleteAwsMetricScrapeConfigFunc(ctx, integrationID)
	}
	return nil
}

// Darkplane repositories and their AutoMerge settings

func (m *MockClient) ListDarkplaneRepositories(ctx context.Context, search string) ([]dash0.RepositoryDefinition, error) {
	if m.ListDarkplaneRepositoriesFunc != nil {
		return m.ListDarkplaneRepositoriesFunc(ctx, search)
	}
	return nil, nil
}

func (m *MockClient) FindDarkplaneRepository(ctx context.Context, slug string) (*dash0.RepositoryDefinition, error) {
	if m.FindDarkplaneRepositoryFunc != nil {
		return m.FindDarkplaneRepositoryFunc(ctx, slug)
	}
	return nil, nil
}

func (m *MockClient) GetDarkplaneRepositorySettings(ctx context.Context, repositoryID string) (*dash0.RepositorySettingsDefinition, error) {
	if m.GetDarkplaneRepositorySettingsFunc != nil {
		return m.GetDarkplaneRepositorySettingsFunc(ctx, repositoryID)
	}
	return nil, nil
}

func (m *MockClient) UpdateDarkplaneRepositorySettings(ctx context.Context, repositoryID string, settings *dash0.RepositorySettingsDefinition) (*dash0.RepositorySettingsDefinition, error) {
	if m.UpdateDarkplaneRepositorySettingsFunc != nil {
		return m.UpdateDarkplaneRepositorySettingsFunc(ctx, repositoryID, settings)
	}
	return nil, nil
}

func (m *MockClient) DeleteDarkplaneRepositorySettings(ctx context.Context, repositoryID string) error {
	if m.DeleteDarkplaneRepositorySettingsFunc != nil {
		return m.DeleteDarkplaneRepositorySettingsFunc(ctx, repositoryID)
	}
	return nil
}

func (m *MockClient) ListDarkplaneRepositorySettingsVersions(ctx context.Context, repositoryID string) ([]dash0.RepositorySettingsDefinition, error) {
	if m.ListDarkplaneRepositorySettingsVersionsFunc != nil {
		return m.ListDarkplaneRepositorySettingsVersionsFunc(ctx, repositoryID)
	}
	return nil, nil
}

// Darkplane AutoMerge samples and experiments (tests)

func (m *MockClient) ListDarkplaneSamples(ctx context.Context, repositoryID string) ([]dash0.SampleDefinition, error) {
	if m.ListDarkplaneSamplesFunc != nil {
		return m.ListDarkplaneSamplesFunc(ctx, repositoryID)
	}
	return nil, nil
}

func (m *MockClient) GetDarkplaneSample(ctx context.Context, originOrID string) (*dash0.SampleDefinition, error) {
	if m.GetDarkplaneSampleFunc != nil {
		return m.GetDarkplaneSampleFunc(ctx, originOrID)
	}
	return nil, nil
}

func (m *MockClient) CreateDarkplaneSample(ctx context.Context, sample *dash0.SampleDefinition) (*dash0.SampleDefinition, error) {
	if m.CreateDarkplaneSampleFunc != nil {
		return m.CreateDarkplaneSampleFunc(ctx, sample)
	}
	return nil, nil
}

func (m *MockClient) UpsertDarkplaneSample(ctx context.Context, originOrID string, sample *dash0.SampleDefinition) (*dash0.SampleDefinition, error) {
	if m.UpsertDarkplaneSampleFunc != nil {
		return m.UpsertDarkplaneSampleFunc(ctx, originOrID, sample)
	}
	return nil, nil
}

func (m *MockClient) DeleteDarkplaneSample(ctx context.Context, originOrID string) error {
	if m.DeleteDarkplaneSampleFunc != nil {
		return m.DeleteDarkplaneSampleFunc(ctx, originOrID)
	}
	return nil
}

func (m *MockClient) ListDarkplaneExperiments(ctx context.Context, repositoryID string, executionMode dash0.ExperimentExecutionMode) ([]dash0.ExperimentDefinition, error) {
	if m.ListDarkplaneExperimentsFunc != nil {
		return m.ListDarkplaneExperimentsFunc(ctx, repositoryID, executionMode)
	}
	return nil, nil
}

func (m *MockClient) GetDarkplaneExperiment(ctx context.Context, experimentID string) (*dash0.GetExperimentResponse, error) {
	if m.GetDarkplaneExperimentFunc != nil {
		return m.GetDarkplaneExperimentFunc(ctx, experimentID)
	}
	return nil, nil
}

func (m *MockClient) GetDarkplaneExperimentResult(ctx context.Context, experimentID, resultID string) (*dash0.GetExperimentResultResponse, error) {
	if m.GetDarkplaneExperimentResultFunc != nil {
		return m.GetDarkplaneExperimentResultFunc(ctx, experimentID, resultID)
	}
	return nil, nil
}

func (m *MockClient) GetDarkplaneExperimentAvailability(ctx context.Context, repositoryID, sampleOriginOrID string) (*dash0.ExperimentAvailabilityResponse, error) {
	if m.GetDarkplaneExperimentAvailabilityFunc != nil {
		return m.GetDarkplaneExperimentAvailabilityFunc(ctx, repositoryID, sampleOriginOrID)
	}
	return nil, nil
}

func (m *MockClient) CreateDarkplaneExperiment(ctx context.Context, repositoryID string, request *dash0.CreateExperimentRequest) (*dash0.CreateExperimentResponse, error) {
	if m.CreateDarkplaneExperimentFunc != nil {
		return m.CreateDarkplaneExperimentFunc(ctx, repositoryID, request)
	}
	return nil, nil
}

// AWS log-group instrumentation policies

func (m *MockClient) GetAwsLogGroupInstrumentationPolicy(ctx context.Context, integrationID string) (*dash0.AwsLogGroupInstrumentationPolicy, error) {
	if m.GetAwsLogGroupInstrumentationPolicyFunc != nil {
		return m.GetAwsLogGroupInstrumentationPolicyFunc(ctx, integrationID)
	}
	return nil, nil
}

func (m *MockClient) UpdateAwsLogGroupInstrumentationPolicy(ctx context.Context, integrationID string, policy *dash0.AwsLogGroupInstrumentationPolicy) (*dash0.AwsLogGroupInstrumentationPolicy, error) {
	if m.UpdateAwsLogGroupInstrumentationPolicyFunc != nil {
		return m.UpdateAwsLogGroupInstrumentationPolicyFunc(ctx, integrationID, policy)
	}
	return nil, nil
}

func (m *MockClient) DeleteAwsLogGroupInstrumentationPolicy(ctx context.Context, integrationID string, disposition dash0.AwsLogGroupPolicyDisposition, expectedRevision *int64) (*dash0.AwsLogGroupInstrumentationPolicy, error) {
	if m.DeleteAwsLogGroupInstrumentationPolicyFunc != nil {
		return m.DeleteAwsLogGroupInstrumentationPolicyFunc(ctx, integrationID, disposition, expectedRevision)
	}
	return nil, nil
}

// Auth tokens

func (m *MockClient) ListAuthTokens(ctx context.Context) ([]*dash0.AuthTokenResponseDefinition, error) {
	if m.ListAuthTokensFunc != nil {
		return m.ListAuthTokensFunc(ctx)
	}
	return nil, nil
}

func (m *MockClient) GetAuthToken(ctx context.Context, originOrID string) (*dash0.AuthTokenResponseDefinition, error) {
	if m.GetAuthTokenFunc != nil {
		return m.GetAuthTokenFunc(ctx, originOrID)
	}
	return nil, nil
}

func (m *MockClient) CreateAuthToken(ctx context.Context, token *dash0.AuthTokenDefinition) (*dash0.AuthTokenResponseDefinition, error) {
	if m.CreateAuthTokenFunc != nil {
		return m.CreateAuthTokenFunc(ctx, token)
	}
	return nil, nil
}

func (m *MockClient) UpdateAuthToken(ctx context.Context, originOrID string, token *dash0.AuthTokenDefinition) (*dash0.AuthTokenResponseDefinition, error) {
	if m.UpdateAuthTokenFunc != nil {
		return m.UpdateAuthTokenFunc(ctx, originOrID, token)
	}
	return nil, nil
}

func (m *MockClient) DeleteAuthToken(ctx context.Context, originOrID string) error {
	if m.DeleteAuthTokenFunc != nil {
		return m.DeleteAuthTokenFunc(ctx, originOrID)
	}
	return nil
}

func (m *MockClient) ListAuthTokensIter(ctx context.Context) *dash0.Iter[dash0.AuthTokenResponseDefinition] {
	if m.ListAuthTokensIterFunc != nil {
		return m.ListAuthTokensIterFunc(ctx)
	}
	return nil
}

// Views

func (m *MockClient) ListViews(ctx context.Context, dataset *string) ([]*dash0.ViewApiListItem, error) {
	if m.ListViewsFunc != nil {
		return m.ListViewsFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetView(ctx context.Context, originOrID string, dataset *string) (*dash0.ViewDefinition, error) {
	if m.GetViewFunc != nil {
		return m.GetViewFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateView(ctx context.Context, view *dash0.ViewDefinition, dataset *string) (*dash0.ViewDefinition, error) {
	if m.CreateViewFunc != nil {
		return m.CreateViewFunc(ctx, view, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateView(ctx context.Context, originOrID string, view *dash0.ViewDefinition, dataset *string) (*dash0.ViewDefinition, error) {
	if m.UpdateViewFunc != nil {
		return m.UpdateViewFunc(ctx, originOrID, view, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteView(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteViewFunc != nil {
		return m.DeleteViewFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListViewsIter(ctx context.Context, dataset *string) *dash0.Iter[dash0.ViewApiListItem] {
	if m.ListViewsIterFunc != nil {
		return m.ListViewsIterFunc(ctx, dataset)
	}
	return nil
}

// Sampling Rules

func (m *MockClient) ListSamplingRules(ctx context.Context, dataset *string) ([]*dash0.SamplingDefinition, error) {
	if m.ListSamplingRulesFunc != nil {
		return m.ListSamplingRulesFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetSamplingRule(ctx context.Context, originOrID string, dataset *string) (*dash0.SamplingDefinition, error) {
	if m.GetSamplingRuleFunc != nil {
		return m.GetSamplingRuleFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateSamplingRule(ctx context.Context, rule *dash0.SamplingDefinition, dataset *string) (*dash0.SamplingDefinition, error) {
	if m.CreateSamplingRuleFunc != nil {
		return m.CreateSamplingRuleFunc(ctx, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateSamplingRule(ctx context.Context, originOrID string, rule *dash0.SamplingDefinition, dataset *string) (*dash0.SamplingDefinition, error) {
	if m.UpdateSamplingRuleFunc != nil {
		return m.UpdateSamplingRuleFunc(ctx, originOrID, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteSamplingRule(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteSamplingRuleFunc != nil {
		return m.DeleteSamplingRuleFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListSamplingRulesIter(ctx context.Context, dataset *string) *dash0.Iter[dash0.SamplingDefinition] {
	if m.ListSamplingRulesIterFunc != nil {
		return m.ListSamplingRulesIterFunc(ctx, dataset)
	}
	return nil
}

// Telemetry Transformation Rules

func (m *MockClient) ListTelemetryTransformationRules(ctx context.Context, dataset *string, opts ...dash0.ListOption) ([]*dash0.TelemetryTransformationRuleDefinition, error) {
	if m.ListTelemetryTransformationRulesFunc != nil {
		return m.ListTelemetryTransformationRulesFunc(ctx, dataset, opts...)
	}
	return nil, nil
}

func (m *MockClient) GetTelemetryTransformationRule(ctx context.Context, originOrID string, dataset *string) (*dash0.TelemetryTransformationRuleDefinition, error) {
	if m.GetTelemetryTransformationRuleFunc != nil {
		return m.GetTelemetryTransformationRuleFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateTelemetryTransformationRule(ctx context.Context, rule *dash0.TelemetryTransformationRuleDefinition, dataset *string) (*dash0.TelemetryTransformationRuleDefinition, error) {
	if m.CreateTelemetryTransformationRuleFunc != nil {
		return m.CreateTelemetryTransformationRuleFunc(ctx, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateTelemetryTransformationRule(ctx context.Context, originOrID string, rule *dash0.TelemetryTransformationRuleDefinition, dataset *string) (*dash0.TelemetryTransformationRuleDefinition, error) {
	if m.UpdateTelemetryTransformationRuleFunc != nil {
		return m.UpdateTelemetryTransformationRuleFunc(ctx, originOrID, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteTelemetryTransformationRule(ctx context.Context, originOrID string, updatedAt *time.Time, dataset *string) error {
	if m.DeleteTelemetryTransformationRuleFunc != nil {
		return m.DeleteTelemetryTransformationRuleFunc(ctx, originOrID, updatedAt, dataset)
	}
	return nil
}

func (m *MockClient) ListTelemetryTransformationRulesIter(ctx context.Context, dataset *string, opts ...dash0.ListOption) *dash0.Iter[dash0.TelemetryTransformationRuleDefinition] {
	if m.ListTelemetryTransformationRulesIterFunc != nil {
		return m.ListTelemetryTransformationRulesIterFunc(ctx, dataset, opts...)
	}
	return nil
}

// Time Series Aggregations

func (m *MockClient) ListTimeSeriesAggregations(ctx context.Context, dataset *string) ([]*dash0.TimeSeriesAggregationDefinition, error) {
	if m.ListTimeSeriesAggregationsFunc != nil {
		return m.ListTimeSeriesAggregationsFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetTimeSeriesAggregation(ctx context.Context, originOrID string, dataset *string) (*dash0.TimeSeriesAggregationDefinition, error) {
	if m.GetTimeSeriesAggregationFunc != nil {
		return m.GetTimeSeriesAggregationFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateTimeSeriesAggregation(ctx context.Context, aggregation *dash0.TimeSeriesAggregationDefinition, dataset *string) (*dash0.TimeSeriesAggregationDefinition, error) {
	if m.CreateTimeSeriesAggregationFunc != nil {
		return m.CreateTimeSeriesAggregationFunc(ctx, aggregation, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateTimeSeriesAggregation(ctx context.Context, originOrID string, aggregation *dash0.TimeSeriesAggregationDefinition, dataset *string) (*dash0.TimeSeriesAggregationDefinition, error) {
	if m.UpdateTimeSeriesAggregationFunc != nil {
		return m.UpdateTimeSeriesAggregationFunc(ctx, originOrID, aggregation, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteTimeSeriesAggregation(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteTimeSeriesAggregationFunc != nil {
		return m.DeleteTimeSeriesAggregationFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListTimeSeriesAggregationsIter(ctx context.Context, dataset *string) *dash0.Iter[dash0.TimeSeriesAggregationDefinition] {
	if m.ListTimeSeriesAggregationsIterFunc != nil {
		return m.ListTimeSeriesAggregationsIterFunc(ctx, dataset)
	}
	return nil
}

// Signal-to-Metrics

func (m *MockClient) ListSignalToMetrics(ctx context.Context, dataset *string, opts ...dash0.ListOption) ([]*dash0.SignalToMetricsDefinition, error) {
	if m.ListSignalToMetricsFunc != nil {
		return m.ListSignalToMetricsFunc(ctx, dataset, opts...)
	}
	return nil, nil
}

func (m *MockClient) GetSignalToMetrics(ctx context.Context, originOrID string, dataset *string) (*dash0.SignalToMetricsDefinition, error) {
	if m.GetSignalToMetricsFunc != nil {
		return m.GetSignalToMetricsFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateSignalToMetrics(ctx context.Context, rule *dash0.SignalToMetricsDefinition, dataset *string) (*dash0.SignalToMetricsDefinition, error) {
	if m.CreateSignalToMetricsFunc != nil {
		return m.CreateSignalToMetricsFunc(ctx, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateSignalToMetrics(ctx context.Context, originOrID string, rule *dash0.SignalToMetricsDefinition, dataset *string) (*dash0.SignalToMetricsDefinition, error) {
	if m.UpdateSignalToMetricsFunc != nil {
		return m.UpdateSignalToMetricsFunc(ctx, originOrID, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteSignalToMetrics(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteSignalToMetricsFunc != nil {
		return m.DeleteSignalToMetricsFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListSignalToMetricsIter(ctx context.Context, dataset *string, opts ...dash0.ListOption) *dash0.Iter[dash0.SignalToMetricsDefinition] {
	if m.ListSignalToMetricsIterFunc != nil {
		return m.ListSignalToMetricsIterFunc(ctx, dataset, opts...)
	}
	return nil
}

func (m *MockClient) CountSignalToMetrics(ctx context.Context, dataset *string, opts ...dash0.ListOption) (*dash0.SignalToMetricsCounts, error) {
	if m.CountSignalToMetricsFunc != nil {
		return m.CountSignalToMetricsFunc(ctx, dataset, opts...)
	}
	return nil, nil
}

func (m *MockClient) TestSignalToMetrics(ctx context.Context, request *dash0.SignalToMetricsTestRequest, dataset *string) (*dash0.SignalToMetricsTestResponse, error) {
	if m.TestSignalToMetricsFunc != nil {
		return m.TestSignalToMetricsFunc(ctx, request, dataset)
	}
	return nil, nil
}

// Members

func (m *MockClient) ListMembers(ctx context.Context) ([]*dash0.MemberDefinition, error) {
	if m.ListMembersFunc != nil {
		return m.ListMembersFunc(ctx)
	}
	return nil, nil
}

func (m *MockClient) InviteMember(ctx context.Context, request *dash0.InviteMemberRequest) error {
	if m.InviteMemberFunc != nil {
		return m.InviteMemberFunc(ctx, request)
	}
	return nil
}

func (m *MockClient) DeleteMember(ctx context.Context, memberID string) error {
	if m.DeleteMemberFunc != nil {
		return m.DeleteMemberFunc(ctx, memberID)
	}
	return nil
}

func (m *MockClient) ListMembersIter(ctx context.Context) *dash0.Iter[dash0.MemberDefinition] {
	if m.ListMembersIterFunc != nil {
		return m.ListMembersIterFunc(ctx)
	}
	return nil
}

// Teams

func (m *MockClient) ListTeams(ctx context.Context) ([]*dash0.TeamsListItem, error) {
	if m.ListTeamsFunc != nil {
		return m.ListTeamsFunc(ctx)
	}
	return nil, nil
}

func (m *MockClient) CreateTeam(ctx context.Context, team *dash0.TeamDefinitionV1Alpha1) (*dash0.TeamDefinitionV1Alpha1, error) {
	if m.CreateTeamFunc != nil {
		return m.CreateTeamFunc(ctx, team)
	}
	return nil, nil
}

func (m *MockClient) UpsertTeam(ctx context.Context, originOrID string, team *dash0.TeamDefinitionV1Alpha1) (*dash0.TeamDefinitionV1Alpha1, error) {
	if m.UpsertTeamFunc != nil {
		return m.UpsertTeamFunc(ctx, originOrID, team)
	}
	return nil, nil
}

func (m *MockClient) GetTeam(ctx context.Context, originOrID string) (*dash0.TeamDefinitionV1Alpha1, error) {
	if m.GetTeamFunc != nil {
		return m.GetTeamFunc(ctx, originOrID)
	}
	return nil, nil
}

func (m *MockClient) GetTeamWithAssets(ctx context.Context, originOrID string) (*dash0.GetTeamResponse, error) {
	if m.GetTeamWithAssetsFunc != nil {
		return m.GetTeamWithAssetsFunc(ctx, originOrID)
	}
	return nil, nil
}

func (m *MockClient) DeleteTeam(ctx context.Context, originOrID string) error {
	if m.DeleteTeamFunc != nil {
		return m.DeleteTeamFunc(ctx, originOrID)
	}
	return nil
}

func (m *MockClient) UpdateTeamDisplay(ctx context.Context, originOrID string, display *dash0.TeamDisplay) error {
	if m.UpdateTeamDisplayFunc != nil {
		return m.UpdateTeamDisplayFunc(ctx, originOrID, display)
	}
	return nil
}

func (m *MockClient) AddTeamMembers(ctx context.Context, originOrID string, request *dash0.AddTeamMembersRequest) error {
	if m.AddTeamMembersFunc != nil {
		return m.AddTeamMembersFunc(ctx, originOrID, request)
	}
	return nil
}

func (m *MockClient) RemoveTeamMember(ctx context.Context, originOrID string, memberID string) error {
	if m.RemoveTeamMemberFunc != nil {
		return m.RemoveTeamMemberFunc(ctx, originOrID, memberID)
	}
	return nil
}

func (m *MockClient) ListTeamsIter(ctx context.Context) *dash0.Iter[dash0.TeamsListItem] {
	if m.ListTeamsIterFunc != nil {
		return m.ListTeamsIterFunc(ctx)
	}
	return nil
}

func (m *MockClient) ResolveMemberIDsToEmails(ctx context.Context, ids []string) ([]string, error) {
	if m.ResolveMemberIDsToEmailsFunc != nil {
		return m.ResolveMemberIDsToEmailsFunc(ctx, ids)
	}
	return nil, nil
}

// Recording Rules

func (m *MockClient) ListRecordingRules(ctx context.Context, dataset *string, _ ...dash0.ListOption) ([]*dash0.RecordingRule, error) {
	if m.ListRecordingRulesFunc != nil {
		return m.ListRecordingRulesFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetRecordingRule(ctx context.Context, originOrID string, dataset *string) (*dash0.RecordingRule, error) {
	if m.GetRecordingRuleFunc != nil {
		return m.GetRecordingRuleFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateRecordingRule(ctx context.Context, rule *dash0.RecordingRule, dataset *string) (*dash0.RecordingRule, error) {
	if m.CreateRecordingRuleFunc != nil {
		return m.CreateRecordingRuleFunc(ctx, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateRecordingRule(ctx context.Context, originOrID string, rule *dash0.RecordingRule, dataset *string) (*dash0.RecordingRule, error) {
	if m.UpdateRecordingRuleFunc != nil {
		return m.UpdateRecordingRuleFunc(ctx, originOrID, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteRecordingRule(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteRecordingRuleFunc != nil {
		return m.DeleteRecordingRuleFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListRecordingRulesIter(ctx context.Context, dataset *string, _ ...dash0.ListOption) *dash0.Iter[dash0.RecordingRule] {
	if m.ListRecordingRulesIterFunc != nil {
		return m.ListRecordingRulesIterFunc(ctx, dataset)
	}
	return nil
}

// Agent0 Custom Skills

func (m *MockClient) ListCustomSkills(ctx context.Context, opts ...dash0.ListOption) ([]*dash0.SkillDefinition, error) {
	if m.ListCustomSkillsFunc != nil {
		return m.ListCustomSkillsFunc(ctx, opts...)
	}
	return nil, nil
}

func (m *MockClient) GetCustomSkill(ctx context.Context, originOrID string) (*dash0.SkillDefinition, error) {
	if m.GetCustomSkillFunc != nil {
		return m.GetCustomSkillFunc(ctx, originOrID)
	}
	return nil, nil
}

func (m *MockClient) CreateCustomSkill(ctx context.Context, skill *dash0.SkillDefinition) (*dash0.SkillDefinition, error) {
	if m.CreateCustomSkillFunc != nil {
		return m.CreateCustomSkillFunc(ctx, skill)
	}
	return nil, nil
}

func (m *MockClient) UpdateCustomSkill(ctx context.Context, originOrID string, skill *dash0.SkillDefinition) (*dash0.SkillDefinition, error) {
	if m.UpdateCustomSkillFunc != nil {
		return m.UpdateCustomSkillFunc(ctx, originOrID, skill)
	}
	return nil, nil
}

func (m *MockClient) DeleteCustomSkill(ctx context.Context, originOrID string) error {
	if m.DeleteCustomSkillFunc != nil {
		return m.DeleteCustomSkillFunc(ctx, originOrID)
	}
	return nil
}

func (m *MockClient) ListCustomSkillsIter(ctx context.Context, opts ...dash0.ListOption) *dash0.Iter[dash0.SkillDefinition] {
	if m.ListCustomSkillsIterFunc != nil {
		return m.ListCustomSkillsIterFunc(ctx, opts...)
	}
	return nil
}

// Generative AI Evaluations

func (m *MockClient) ListGenerativeAiEvaluations(ctx context.Context, dataset *string, opts ...dash0.ListOption) ([]*dash0.GenerativeAiEvaluationDefinition, error) {
	if m.ListGenerativeAiEvaluationsFunc != nil {
		return m.ListGenerativeAiEvaluationsFunc(ctx, dataset, opts...)
	}
	return nil, nil
}

func (m *MockClient) GetGenerativeAiEvaluation(ctx context.Context, originOrID string, dataset *string) (*dash0.GenerativeAiEvaluationDefinition, error) {
	if m.GetGenerativeAiEvaluationFunc != nil {
		return m.GetGenerativeAiEvaluationFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateGenerativeAiEvaluation(ctx context.Context, evaluation *dash0.GenerativeAiEvaluationDefinition, dataset *string) (*dash0.GenerativeAiEvaluationDefinition, error) {
	if m.CreateGenerativeAiEvaluationFunc != nil {
		return m.CreateGenerativeAiEvaluationFunc(ctx, evaluation, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateGenerativeAiEvaluation(ctx context.Context, originOrID string, evaluation *dash0.GenerativeAiEvaluationDefinition, dataset *string) (*dash0.GenerativeAiEvaluationDefinition, error) {
	if m.UpdateGenerativeAiEvaluationFunc != nil {
		return m.UpdateGenerativeAiEvaluationFunc(ctx, originOrID, evaluation, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteGenerativeAiEvaluation(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteGenerativeAiEvaluationFunc != nil {
		return m.DeleteGenerativeAiEvaluationFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListGenerativeAiEvaluationsIter(ctx context.Context, dataset *string, opts ...dash0.ListOption) *dash0.Iter[dash0.GenerativeAiEvaluationDefinition] {
	if m.ListGenerativeAiEvaluationsIterFunc != nil {
		return m.ListGenerativeAiEvaluationsIterFunc(ctx, dataset, opts...)
	}
	return nil
}

// Notification Channels

func (m *MockClient) ListNotificationChannels(ctx context.Context) ([]*dash0.NotificationChannelDefinition, error) {
	if m.ListNotificationChannelsFunc != nil {
		return m.ListNotificationChannelsFunc(ctx)
	}
	return nil, nil
}

func (m *MockClient) GetNotificationChannel(ctx context.Context, originOrID string) (*dash0.NotificationChannelDefinition, error) {
	if m.GetNotificationChannelFunc != nil {
		return m.GetNotificationChannelFunc(ctx, originOrID)
	}
	return nil, nil
}

func (m *MockClient) CreateNotificationChannel(ctx context.Context, channel *dash0.NotificationChannelDefinition) (*dash0.NotificationChannelDefinition, error) {
	if m.CreateNotificationChannelFunc != nil {
		return m.CreateNotificationChannelFunc(ctx, channel)
	}
	return nil, nil
}

func (m *MockClient) UpdateNotificationChannel(ctx context.Context, originOrID string, channel *dash0.NotificationChannelDefinition) (*dash0.NotificationChannelDefinition, error) {
	if m.UpdateNotificationChannelFunc != nil {
		return m.UpdateNotificationChannelFunc(ctx, originOrID, channel)
	}
	return nil, nil
}

func (m *MockClient) DeleteNotificationChannel(ctx context.Context, originOrID string) error {
	if m.DeleteNotificationChannelFunc != nil {
		return m.DeleteNotificationChannelFunc(ctx, originOrID)
	}
	return nil
}

func (m *MockClient) ListNotificationChannelsIter(ctx context.Context) *dash0.Iter[dash0.NotificationChannelDefinition] {
	if m.ListNotificationChannelsIterFunc != nil {
		return m.ListNotificationChannelsIterFunc(ctx)
	}
	return nil
}

// Spam Filters

func (m *MockClient) ListSpamFilters(ctx context.Context, dataset *string) ([]*dash0.SpamFilter, error) {
	if m.ListSpamFiltersFunc != nil {
		return m.ListSpamFiltersFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) ListSpamFilterObjects(ctx context.Context, dataset *string) ([]dash0.SpamFilterObject, error) {
	if m.ListSpamFilterObjectsFunc != nil {
		return m.ListSpamFilterObjectsFunc(ctx, dataset)
	}
	return nil, nil
}

func (m *MockClient) GetSpamFilter(ctx context.Context, originOrID string, dataset *string) (dash0.SpamFilterObject, error) {
	if m.GetSpamFilterFunc != nil {
		return m.GetSpamFilterFunc(ctx, originOrID, dataset)
	}
	return nil, nil
}

func (m *MockClient) CreateSpamFilter(ctx context.Context, filter *dash0.SpamFilter, dataset *string) (*dash0.SpamFilter, error) {
	if m.CreateSpamFilterFunc != nil {
		return m.CreateSpamFilterFunc(ctx, filter, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateSpamFilter(ctx context.Context, originOrID string, filter *dash0.SpamFilter, dataset *string) (*dash0.SpamFilter, error) {
	if m.UpdateSpamFilterFunc != nil {
		return m.UpdateSpamFilterFunc(ctx, originOrID, filter, dataset)
	}
	return nil, nil
}

func (m *MockClient) DeleteSpamFilter(ctx context.Context, originOrID string, dataset *string) error {
	if m.DeleteSpamFilterFunc != nil {
		return m.DeleteSpamFilterFunc(ctx, originOrID, dataset)
	}
	return nil
}

func (m *MockClient) ListSpamFiltersIter(ctx context.Context, dataset *string) *dash0.Iter[dash0.SpamFilter] {
	if m.ListSpamFiltersIterFunc != nil {
		return m.ListSpamFiltersIterFunc(ctx, dataset)
	}
	return nil
}

func (m *MockClient) CreateSpamFilterV1Alpha2(ctx context.Context, filter *dash0.SpamFilterV1Alpha2, dataset *string) (*dash0.SpamFilterV1Alpha2, error) {
	if m.CreateSpamFilterV1Alpha2Func != nil {
		return m.CreateSpamFilterV1Alpha2Func(ctx, filter, dataset)
	}
	return nil, nil
}

func (m *MockClient) UpdateSpamFilterV1Alpha2(ctx context.Context, originOrID string, filter *dash0.SpamFilterV1Alpha2, dataset *string) (*dash0.SpamFilterV1Alpha2, error) {
	if m.UpdateSpamFilterV1Alpha2Func != nil {
		return m.UpdateSpamFilterV1Alpha2Func(ctx, originOrID, filter, dataset)
	}
	return nil, nil
}

// Spans

func (m *MockClient) GetSpans(ctx context.Context, request *dash0.GetSpansRequest) (*dash0.GetSpansResponse, error) {
	if m.GetSpansFunc != nil {
		return m.GetSpansFunc(ctx, request)
	}
	return nil, nil
}

func (m *MockClient) GetSpansIter(ctx context.Context, request *dash0.GetSpansRequest) *dash0.Iter[dash0.ResourceSpans] {
	if m.GetSpansIterFunc != nil {
		return m.GetSpansIterFunc(ctx, request)
	}
	return nil
}

// Logs

func (m *MockClient) GetLogRecords(ctx context.Context, request *dash0.GetLogRecordsRequest) (*dash0.GetLogRecordsResponse, error) {
	if m.GetLogRecordsFunc != nil {
		return m.GetLogRecordsFunc(ctx, request)
	}
	return nil, nil
}

func (m *MockClient) GetLogRecordsIter(ctx context.Context, request *dash0.GetLogRecordsRequest) *dash0.Iter[dash0.ResourceLogs] {
	if m.GetLogRecordsIterFunc != nil {
		return m.GetLogRecordsIterFunc(ctx, request)
	}
	return nil
}

// Failed Checks

func (m *MockClient) GetFailedChecks(ctx context.Context, request *dash0.GetFailedChecksRequest) (*dash0.GetFailedChecksResponse, error) {
	if m.GetFailedChecksFunc != nil {
		return m.GetFailedChecksFunc(ctx, request)
	}
	return nil, nil
}

func (m *MockClient) GetFailedChecksIter(ctx context.Context, request *dash0.GetFailedChecksRequest) *dash0.Iter[dash0.Issue] {
	if m.GetFailedChecksIterFunc != nil {
		return m.GetFailedChecksIterFunc(ctx, request)
	}
	return nil
}

// Import

func (m *MockClient) ImportCheckRule(ctx context.Context, rule *dash0.PrometheusAlertRule, dataset *string) (*dash0.PrometheusAlertRule, error) {
	if m.ImportCheckRuleFunc != nil {
		return m.ImportCheckRuleFunc(ctx, rule, dataset)
	}
	return nil, nil
}

func (m *MockClient) ImportDashboard(ctx context.Context, dashboard *dash0.DashboardDefinition, dataset *string) (*dash0.DashboardDefinition, error) {
	if m.ImportDashboardFunc != nil {
		return m.ImportDashboardFunc(ctx, dashboard, dataset)
	}
	return nil, nil
}

func (m *MockClient) ImportSyntheticCheck(ctx context.Context, check *dash0.SyntheticCheckDefinition, dataset *string) (*dash0.SyntheticCheckDefinition, error) {
	if m.ImportSyntheticCheckFunc != nil {
		return m.ImportSyntheticCheckFunc(ctx, check, dataset)
	}
	return nil, nil
}

func (m *MockClient) ImportView(ctx context.Context, view *dash0.ViewDefinition, dataset *string) (*dash0.ViewDefinition, error) {
	if m.ImportViewFunc != nil {
		return m.ImportViewFunc(ctx, view, dataset)
	}
	return nil, nil
}

func (m *MockClient) ImportSignalToMetrics(ctx context.Context, rules []*dash0.SignalToMetricsDefinition, dataset string) (*dash0.SignalToMetricsBulkUpsertResponse, error) {
	if m.ImportSignalToMetricsFunc != nil {
		return m.ImportSignalToMetricsFunc(ctx, rules, dataset)
	}
	return nil, nil
}

// OTLP

func (m *MockClient) SendTraces(ctx context.Context, traces ptrace.Traces, dataset *string) error {
	if m.SendTracesFunc != nil {
		return m.SendTracesFunc(ctx, traces, dataset)
	}
	return nil
}

func (m *MockClient) SendMetrics(ctx context.Context, metrics pmetric.Metrics, dataset *string) error {
	if m.SendMetricsFunc != nil {
		return m.SendMetricsFunc(ctx, metrics, dataset)
	}
	return nil
}

func (m *MockClient) SendLogs(ctx context.Context, logs plog.Logs, dataset *string) error {
	if m.SendLogsFunc != nil {
		return m.SendLogsFunc(ctx, logs, dataset)
	}
	return nil
}

func (m *MockClient) Close(ctx context.Context) error {
	if m.CloseFunc != nil {
		return m.CloseFunc(ctx)
	}
	return nil
}

// Inner

func (m *MockClient) Inner() *dash0.ClientWithResponses {
	if m.InnerFunc != nil {
		return m.InnerFunc()
	}
	return nil
}

// Compile-time check that MockClient implements dash0.Client.
var _ dash0.Client = (*MockClient)(nil)

// MockOAuthClient is a configurable mock implementation of dash0.OAuthClient.
// Set the function fields to customize behavior for each test.
//
// Example:
//
//	mock := &dash0test.MockOAuthClient{
//	    ExchangeTokenFunc: func(ctx context.Context, request *dash0.OAuthTokenRequest) (*dash0.OAuthTokenResponse, error) {
//	        return &dash0.OAuthTokenResponse{AccessToken: "test-token", TokenType: "Bearer", ExpiresIn: 3600}, nil
//	    },
//	}
type MockOAuthClient struct {
	GetAuthorizationServerMetadataFunc func(ctx context.Context) (*dash0.OAuthAuthorizationServerMetadata, error)
	GetProtectedResourceMetadataFunc   func(ctx context.Context) (*dash0.OAuthProtectedResourceMetadata, error)
	AuthorizeURLFunc                   func(params *dash0.AuthorizeURLParams) (string, error)
	RegisterClientFunc                 func(ctx context.Context, request *dash0.OAuthClientRegistrationRequest) (*dash0.OAuthClientRegistrationResponse, error)
	ExchangeTokenFunc                  func(ctx context.Context, request *dash0.OAuthTokenRequest) (*dash0.OAuthTokenResponse, error)
	RevokeTokenFunc                    func(ctx context.Context, request *dash0.OAuthRevocationRequest) error
	CloseFunc                          func(ctx context.Context) error
}

func (m *MockOAuthClient) GetAuthorizationServerMetadata(ctx context.Context) (*dash0.OAuthAuthorizationServerMetadata, error) {
	if m.GetAuthorizationServerMetadataFunc != nil {
		return m.GetAuthorizationServerMetadataFunc(ctx)
	}
	return nil, nil
}

func (m *MockOAuthClient) GetProtectedResourceMetadata(ctx context.Context) (*dash0.OAuthProtectedResourceMetadata, error) {
	if m.GetProtectedResourceMetadataFunc != nil {
		return m.GetProtectedResourceMetadataFunc(ctx)
	}
	return nil, nil
}

func (m *MockOAuthClient) AuthorizeURL(params *dash0.AuthorizeURLParams) (string, error) {
	if m.AuthorizeURLFunc != nil {
		return m.AuthorizeURLFunc(params)
	}
	return "", nil
}

func (m *MockOAuthClient) RegisterClient(ctx context.Context, request *dash0.OAuthClientRegistrationRequest) (*dash0.OAuthClientRegistrationResponse, error) {
	if m.RegisterClientFunc != nil {
		return m.RegisterClientFunc(ctx, request)
	}
	return nil, nil
}

func (m *MockOAuthClient) ExchangeToken(ctx context.Context, request *dash0.OAuthTokenRequest) (*dash0.OAuthTokenResponse, error) {
	if m.ExchangeTokenFunc != nil {
		return m.ExchangeTokenFunc(ctx, request)
	}
	return nil, nil
}

func (m *MockOAuthClient) RevokeToken(ctx context.Context, request *dash0.OAuthRevocationRequest) error {
	if m.RevokeTokenFunc != nil {
		return m.RevokeTokenFunc(ctx, request)
	}
	return nil
}

func (m *MockOAuthClient) Close(ctx context.Context) error {
	if m.CloseFunc != nil {
		return m.CloseFunc(ctx)
	}
	return nil
}

// Compile-time check that MockOAuthClient implements dash0.OAuthClient.
var _ dash0.OAuthClient = (*MockOAuthClient)(nil)
