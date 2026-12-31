package dash0_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	dash0 "github.com/dash0hq/dash0-api-client-go"
	"github.com/dash0hq/dash0-api-client-go/profiles"
)

// Transport

func ExampleNewTransport() {
	t := dash0.NewTransport(
		dash0.WithTransportMaxRetries(3),
		dash0.WithTransportTimeout(10*time.Second),
	)
	fmt.Println(t.HTTPClient() != nil)
	// Output: true
}

func ExampleTransport_HTTPClient() {
	t := dash0.NewTransport()
	httpClient := t.HTTPClient()
	fmt.Println(httpClient != nil)
	// Output: true
}

func ExampleWithTransport() {
	t := dash0.NewTransport(
		dash0.WithTransportMaxRetries(3),
		dash0.WithTransportMaxConcurrentRequests(5),
	)

	// Use the same transport for both a raw HTTP client and a typed client.
	httpClient := t.HTTPClient()
	_ = httpClient

	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
		dash0.WithTransport(t),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()
	fmt.Println(client != nil)
	// Output: true
}

func ExampleWithRetryOnConflict() {
	// Concurrent writes to one dataset race its optimistic-concurrency version
	// check, and the loser comes back as a 409. Retrying converges instead of
	// failing the write.
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
		dash0.WithRetryOnConflict(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()
	fmt.Println(client != nil)
	// Output: true
}

func ExampleWithTransportRetryOnConflict() {
	t := dash0.NewTransport(
		dash0.WithTransportMaxRetries(3),
		dash0.WithTransportRetryOnConflict(),
	)
	fmt.Println(t.RoundTripper() != nil)
	// Output: true
}

// Client construction

func ExampleNewClient_apiOnly() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	dashboards, err := client.ListDashboards(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Found %d dashboards\n", len(dashboards))
}

func ExampleNewClient_apiAndOtlp() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithOtlpEndpoint(dash0.OtlpEncodingJson, "https://ingress.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()
	_ = client
}

func ExampleNewClient_fromProfile() {
	cfg, err := profiles.ResolveConfiguration("", "")
	if err != nil {
		log.Fatal(err)
	}

	opts := append(cfg.ClientOptions(), dash0.WithUserAgent("my-tool/1.0"))
	client, err := dash0.NewClient(opts...)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	dashboards, err := client.ListDashboards(context.Background(), cfg.DatasetPtr())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Found %d dashboards\n", len(dashboards))
}

func ExampleErrInvalidAuthToken() {
	_, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken\n"),
	)
	fmt.Println(errors.Is(err, dash0.ErrInvalidAuthToken))
	fmt.Println(err)
	// Output:
	// true
	// dash0: invalid auth token: it has leading or trailing whitespace; remove it, for example a newline read from a file
}

// Dry run

func ExampleWithDryRun() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method, r.URL.Path, "dryRun="+r.URL.Query().Get("dryRun"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"high-error-rate"}`))
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}

	ctx := dash0.WithDryRun(context.Background())
	if _, err := client.UpdateCheckRule(ctx, "high-error-rate", &dash0.PrometheusAlertRule{Name: "high-error-rate"}, nil); err != nil {
		log.Fatal(err)
	}
	// Output:
	// PUT /api/alerting/check-rules/high-error-rate dryRun=true
}

func ExampleIsDryRun() {
	fmt.Println(dash0.IsDryRun(context.Background()))
	fmt.Println(dash0.IsDryRun(dash0.WithDryRun(context.Background())))
	// Output:
	// false
	// true
}

func ExampleErrDryRunNotSupported() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := dash0.WithDryRun(context.Background())
	_, err = client.CreateCheckRule(ctx, &dash0.PrometheusAlertRule{Name: "high-error-rate"}, nil)
	fmt.Println(errors.Is(err, dash0.ErrDryRunNotSupported))
	// Output:
	// true
}

// DatasetPtr

func ExampleDatasetPtr() {
	// Returns nil for "default" — the API treats absent dataset as "default".
	p := dash0.DatasetPtr("default")
	fmt.Println(p) // Output: <nil>
}

func ExampleDatasetPtr_nonDefault() {
	p := dash0.DatasetPtr("production")
	fmt.Println(*p) // Output: production
}

// Import

func ExampleClient_ImportDashboard() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	dashboard := &dash0.DashboardDefinition{
		Metadata: dash0.DashboardMetadata{Name: "My Dashboard"},
		Spec: map[string]any{
			"display": map[string]any{"name": "My Dashboard"},
		},
	}
	imported, err := client.ImportDashboard(context.Background(), dashboard, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetDashboardID(imported))
}

func ExampleClient_ImportCheckRule() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	rule := &dash0.PrometheusAlertRule{
		Name:       "HighErrorRate",
		Expression: "sum(rate(http_errors_total[5m])) > 0.1",
	}
	imported, err := client.ImportCheckRule(context.Background(), rule, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetCheckRuleID(imported))
}

func ExampleClient_ImportSignalToMetrics() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request dash0.SignalToMetricsBulkUpsertRequest
		_ = json.NewDecoder(r.Body).Decode(&request)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(dash0.SignalToMetricsBulkUpsertResponse{Created: len(request.Items)})
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// The origin label identifies each rule across imports, so a second import of the same rules updates them.
	rules := []*dash0.SignalToMetricsDefinition{
		{
			Kind: dash0.Dash0SignalToMetrics,
			Metadata: dash0.SignalToMetricsMetadata{
				Name:   "checkout-span-count",
				Labels: &dash0.SignalToMetricsLabels{Dash0Comorigin: dash0.Ptr("tf_checkout_span_count")},
			},
			Spec: dash0.SignalToMetricsSpec{
				Enabled: true,
				Display: dash0.SignalToMetricsDisplay{Name: "Checkout span count"},
				Match:   dash0.SignalToMetricsMatch{Signal: dash0.SignalToMetricsSignalTypeSpans},
				Output:  dash0.SignalToMetricsOutput{Name: "checkout_spans_total", Interval: "60s"},
			},
		},
	}
	result, err := client.ImportSignalToMetrics(context.Background(), rules, "production")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("created %d, updated %d\n", result.Created, result.Updated)
	// Output: created 1, updated 0
}

// Dashboard helpers

func ExampleGetDashboardName() {
	dashboard := &dash0.DashboardDefinition{
		Spec: map[string]any{
			"display": map[string]any{"name": "API Latency"},
		},
	}
	fmt.Println(dash0.GetDashboardName(dashboard))
	// Output: API Latency
}

func ExampleGetDashboardID() {
	dashboard := &dash0.DashboardDefinition{
		Metadata: dash0.DashboardMetadata{
			Dash0Extensions: &dash0.DashboardMetadataExtensions{
				Id: dash0.Ptr("d-123"),
			},
		},
	}
	fmt.Println(dash0.GetDashboardID(dashboard))
	// Output: d-123
}

func ExampleGetDashboardFolderPath() {
	dashboard := &dash0.DashboardDefinition{
		Metadata: dash0.DashboardMetadata{
			Annotations: &dash0.DashboardAnnotations{
				Dash0ComfolderPath: dash0.Ptr("/team/sre"),
			},
		},
	}
	fmt.Println(dash0.GetDashboardFolderPath(dashboard))
	// Output: /team/sre
}

func ExampleSetDashboardFolderPath() {
	dashboard := &dash0.DashboardDefinition{}
	dash0.SetDashboardFolderPath(dashboard, "/team/sre")
	fmt.Println(*dashboard.Metadata.Annotations.Dash0ComfolderPath)
	// Output: /team/sre
}

func ExampleGetDashboardDataset() {
	dashboard := &dash0.DashboardDefinition{
		Metadata: dash0.DashboardMetadata{
			Dash0Extensions: &dash0.DashboardMetadataExtensions{
				Dataset: dash0.Ptr("production"),
			},
		},
	}
	fmt.Println(dash0.GetDashboardDataset(dashboard))
	// Output: production
}

func ExampleSetDashboardDataset() {
	dashboard := &dash0.DashboardDefinition{}
	dash0.SetDashboardDataset(dashboard, "production")
	fmt.Println(string(*dashboard.Metadata.Dash0Extensions.Dataset))
	// Output: production
}

func ExampleSetDashboardID() {
	dashboard := &dash0.DashboardDefinition{}
	dash0.SetDashboardID(dashboard, "d-456")
	fmt.Println(*dashboard.Metadata.Dash0Extensions.Id)
	// Output: d-456
}

func ExampleSetDashboardIDIfAbsent() {
	dashboard := &dash0.DashboardDefinition{
		Metadata: dash0.DashboardMetadata{
			Dash0Extensions: &dash0.DashboardMetadataExtensions{
				Id: dash0.Ptr("existing"),
			},
		},
	}
	// Does not overwrite an existing ID.
	dash0.SetDashboardIDIfAbsent(dashboard, "new-id")
	fmt.Println(*dashboard.Metadata.Dash0Extensions.Id)
	// Output: existing
}

func ExampleStripDashboardServerFields() {
	dashboard := &dash0.DashboardDefinition{
		Metadata: dash0.DashboardMetadata{
			Version: dash0.Ptr(int64(3)),
		},
	}
	dash0.StripDashboardServerFields(dashboard)
	fmt.Println(dashboard.Metadata.Version == nil)
	// Output: true
}

func ExampleClearDashboardID() {
	dashboard := &dash0.DashboardDefinition{
		Metadata: dash0.DashboardMetadata{
			Dash0Extensions: &dash0.DashboardMetadataExtensions{
				Id: dash0.Ptr("d-123"),
			},
		},
	}
	dash0.ClearDashboardID(dashboard)
	fmt.Println(dashboard.Metadata.Dash0Extensions.Id == nil)
	// Output: true
}

// Check rule helpers

func ExampleGetCheckRuleName() {
	rule := &dash0.PrometheusAlertRule{Name: "HighErrorRate"}
	fmt.Println(dash0.GetCheckRuleName(rule))
	// Output: HighErrorRate
}

func ExampleGetCheckRuleID() {
	rule := &dash0.PrometheusAlertRule{Id: dash0.Ptr("cr-42")}
	fmt.Println(dash0.GetCheckRuleID(rule))
	// Output: cr-42
}

func ExampleGetCheckRuleDataset() {
	rule := &dash0.PrometheusAlertRule{Dataset: dash0.Ptr("production")}
	fmt.Println(dash0.GetCheckRuleDataset(rule))
	// Output: production
}

func ExampleSetCheckRuleDataset() {
	rule := &dash0.PrometheusAlertRule{Name: "HighErrorRate"}
	dash0.SetCheckRuleDataset(rule, "production")
	fmt.Println(dash0.StringValue(rule.Dataset))
	// Output: production
}

func ExampleSetCheckRuleID() {
	rule := &dash0.PrometheusAlertRule{Name: "HighErrorRate"}
	dash0.SetCheckRuleID(rule, "cr-42")
	fmt.Println(*rule.Id)
	// Output: cr-42
}

func ExampleSetCheckRuleIDIfAbsent() {
	rule := &dash0.PrometheusAlertRule{Id: dash0.Ptr("existing")}
	dash0.SetCheckRuleIDIfAbsent(rule, "new-id")
	fmt.Println(*rule.Id)
	// Output: existing
}

func ExampleStripCheckRuleServerFields() {
	rule := &dash0.PrometheusAlertRule{
		Name:    "HighErrorRate",
		Dataset: dash0.Ptr("prod"),
	}
	dash0.StripCheckRuleServerFields(rule)
	fmt.Println(rule.Dataset == nil)
	// Output: true
}

func ExampleClearCheckRuleID() {
	rule := &dash0.PrometheusAlertRule{Id: dash0.Ptr("cr-42")}
	dash0.ClearCheckRuleID(rule)
	fmt.Println(rule.Id == nil)
	// Output: true
}

// View helpers

func ExampleGetViewName() {
	view := &dash0.ViewDefinition{
		Spec: dash0.ViewSpec{Display: dash0.ViewDisplay{Name: "Error Logs"}},
	}
	fmt.Println(dash0.GetViewName(view))
	// Output: Error Logs
}

func ExampleGetViewName_fallback() {
	// Falls back to metadata.name when no display name is set.
	view := &dash0.ViewDefinition{
		Metadata: dash0.ViewMetadata{Name: "error-logs"},
	}
	fmt.Println(dash0.GetViewName(view))
	// Output: error-logs
}

func ExampleGetViewID() {
	view := &dash0.ViewDefinition{
		Metadata: dash0.ViewMetadata{
			Labels: &dash0.ViewLabels{Dash0Comid: dash0.Ptr("v-99")},
		},
	}
	fmt.Println(dash0.GetViewID(view))
	// Output: v-99
}

func ExampleGetViewDataset() {
	view := &dash0.ViewDefinition{
		Metadata: dash0.ViewMetadata{
			Labels: &dash0.ViewLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Println(dash0.GetViewDataset(view))
	// Output: production
}

func ExampleSetViewDataset() {
	view := &dash0.ViewDefinition{}
	dash0.SetViewDataset(view, "production")
	fmt.Println(*view.Metadata.Labels.Dash0Comdataset)
	// Output: production
}

func ExampleSetViewID() {
	view := &dash0.ViewDefinition{}
	dash0.SetViewID(view, "v-99")
	fmt.Println(*view.Metadata.Labels.Dash0Comid)
	// Output: v-99
}

// Time series aggregation helpers

func ExampleGetTimeSeriesAggregationName() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{
		Spec: dash0.TimeSeriesAggregationSpec{
			Display: &dash0.TimeSeriesAggregationDisplay{Name: "HTTP request duration rollup"},
		},
	}
	fmt.Println(dash0.GetTimeSeriesAggregationName(aggregation))
	// Output: HTTP request duration rollup
}

func ExampleGetTimeSeriesAggregationName_fallback() {
	// Falls back to metadata.name when the spec carries no display block.
	aggregation := &dash0.TimeSeriesAggregationDefinition{
		Metadata: dash0.TimeSeriesAggregationMetadata{Name: "http-request-duration-rollup"},
	}
	fmt.Println(dash0.GetTimeSeriesAggregationName(aggregation))
	// Output: http-request-duration-rollup
}

func ExampleGetTimeSeriesAggregationID() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{
		Metadata: dash0.TimeSeriesAggregationMetadata{
			Labels: &dash0.TimeSeriesAggregationLabels{Dash0Comid: dash0.Ptr("tsa-123")},
		},
	}
	fmt.Println(dash0.GetTimeSeriesAggregationID(aggregation))
	// Output: tsa-123
}

func ExampleGetTimeSeriesAggregationDataset() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{
		Metadata: dash0.TimeSeriesAggregationMetadata{
			Labels: &dash0.TimeSeriesAggregationLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Println(dash0.GetTimeSeriesAggregationDataset(aggregation))
	// Output: production
}

func ExampleSetTimeSeriesAggregationDataset() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{}
	dash0.SetTimeSeriesAggregationDataset(aggregation, "production")
	fmt.Println(*aggregation.Metadata.Labels.Dash0Comdataset)
	// Output: production
}

func ExampleSetTimeSeriesAggregationID() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{}
	dash0.SetTimeSeriesAggregationID(aggregation, "tsa-456")
	fmt.Println(*aggregation.Metadata.Labels.Dash0Comid)
	// Output: tsa-456
}

func ExampleSetTimeSeriesAggregationIDIfAbsent() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{
		Metadata: dash0.TimeSeriesAggregationMetadata{
			Labels: &dash0.TimeSeriesAggregationLabels{Dash0Comid: dash0.Ptr("existing")},
		},
	}
	// Does not overwrite an existing ID.
	dash0.SetTimeSeriesAggregationIDIfAbsent(aggregation, "tsa-456")
	fmt.Println(*aggregation.Metadata.Labels.Dash0Comid)
	// Output: existing
}

func ExampleStripTimeSeriesAggregationServerFields() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{
		Metadata: dash0.TimeSeriesAggregationMetadata{
			Name: "http-request-duration-rollup",
			Labels: &dash0.TimeSeriesAggregationLabels{
				Dash0Comid:      dash0.Ptr("tsa-123"),
				Dash0Comversion: dash0.Ptr("2"),
			},
		},
	}
	dash0.StripTimeSeriesAggregationServerFields(aggregation)
	// The version is server-assigned and is cleared; the ID is preserved so the
	// definition still addresses the same aggregation on update.
	fmt.Println(aggregation.Metadata.Labels.Dash0Comversion == nil)
	fmt.Println(dash0.GetTimeSeriesAggregationID(aggregation))
	// Output:
	// true
	// tsa-123
}

func ExampleClearTimeSeriesAggregationID() {
	aggregation := &dash0.TimeSeriesAggregationDefinition{
		Metadata: dash0.TimeSeriesAggregationMetadata{
			Labels: &dash0.TimeSeriesAggregationLabels{Dash0Comid: dash0.Ptr("tsa-123")},
		},
	}
	dash0.ClearTimeSeriesAggregationID(aggregation)
	fmt.Println(aggregation.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

// Sampling rules

func ExampleClient_ListSamplingRules() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(dash0.GetSamplingRulesResponse{
			SamplingRules: []dash0.SamplingDefinition{
				{
					Metadata: dash0.SamplingMetadata{Name: "keep-errors"},
					Spec: dash0.SamplingSpec{
						Enabled: true,
						Display: &dash0.SamplingDisplay{Name: "Keep error traces"},
					},
				},
			},
		})
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	rules, err := client.ListSamplingRules(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, rule := range rules {
		fmt.Println(dash0.GetSamplingRuleName(rule), rule.Spec.Enabled)
	}
	// Output: Keep error traces true
}

func ExampleClient_CreateSamplingRule() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rule dash0.SamplingDefinition
		_ = json.NewDecoder(r.Body).Decode(&rule)
		dash0.SetSamplingRuleID(&rule, "sr-123")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(rule)
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// Keep every trace that contains an error span.
	var conditions dash0.SamplingCondition
	if err := conditions.FromSamplingConditionError(dash0.SamplingConditionError{
		Kind: dash0.SamplingConditionErrorKindError,
	}); err != nil {
		log.Fatal(err)
	}
	rule := &dash0.SamplingDefinition{
		Kind:     dash0.Dash0Sampling,
		Metadata: dash0.SamplingMetadata{Name: "keep-errors"},
		Spec: dash0.SamplingSpec{
			Enabled:    true,
			Display:    &dash0.SamplingDisplay{Name: "Keep error traces"},
			Conditions: conditions,
		},
	}
	created, err := client.CreateSamplingRule(context.Background(), rule, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetSamplingRuleID(created))
	// Output: sr-123
}

func ExampleClient_UpdateSamplingRule() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rule dash0.SamplingDefinition
		if r.Method == http.MethodPut {
			_ = json.NewDecoder(r.Body).Decode(&rule)
		} else {
			rule = dash0.SamplingDefinition{
				Metadata: dash0.SamplingMetadata{
					Name: "keep-errors",
					Labels: &dash0.SamplingLabels{
						Dash0Comid:      dash0.Ptr("sr-123"),
						Dash0Comversion: dash0.Ptr("3"),
					},
				},
				Spec: dash0.SamplingSpec{Enabled: true},
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(rule)
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// Fetch the rule, drop the server-managed fields, and send it back disabled.
	rule, err := client.GetSamplingRule(context.Background(), "sr-123", nil)
	if err != nil {
		log.Fatal(err)
	}
	dash0.StripSamplingRuleServerFields(rule)
	rule.Spec.Enabled = false
	updated, err := client.UpdateSamplingRule(context.Background(), dash0.GetSamplingRuleID(rule), rule, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetSamplingRuleID(updated), updated.Spec.Enabled)
	// Output: sr-123 false
}

// Sampling rule helpers

func ExampleGetSamplingRuleName() {
	rule := &dash0.SamplingDefinition{
		Spec: dash0.SamplingSpec{
			Display: &dash0.SamplingDisplay{Name: "Keep error traces"},
		},
	}
	fmt.Println(dash0.GetSamplingRuleName(rule))
	// Output: Keep error traces
}

func ExampleGetSamplingRuleName_fallback() {
	// Falls back to metadata.name when the spec carries no display block.
	rule := &dash0.SamplingDefinition{
		Metadata: dash0.SamplingMetadata{Name: "keep-errors"},
	}
	fmt.Println(dash0.GetSamplingRuleName(rule))
	// Output: keep-errors
}

func ExampleGetSamplingRuleID() {
	rule := &dash0.SamplingDefinition{
		Metadata: dash0.SamplingMetadata{
			Labels: &dash0.SamplingLabels{Dash0Comid: dash0.Ptr("sr-123")},
		},
	}
	fmt.Println(dash0.GetSamplingRuleID(rule))
	// Output: sr-123
}

func ExampleGetSamplingRuleOrigin() {
	rule := &dash0.SamplingDefinition{
		Metadata: dash0.SamplingMetadata{
			Labels: &dash0.SamplingLabels{Dash0Comorigin: dash0.Ptr("terraform-sampling")},
		},
	}
	fmt.Println(dash0.GetSamplingRuleOrigin(rule))
	// Output: terraform-sampling
}

func ExampleGetSamplingRuleDataset() {
	rule := &dash0.SamplingDefinition{
		Metadata: dash0.SamplingMetadata{
			Labels: &dash0.SamplingLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Println(dash0.GetSamplingRuleDataset(rule))
	// Output: production
}

func ExampleSetSamplingRuleDataset() {
	rule := &dash0.SamplingDefinition{}
	dash0.SetSamplingRuleDataset(rule, "production")
	fmt.Println(*rule.Metadata.Labels.Dash0Comdataset)
	// Output: production
}

func ExampleSetSamplingRuleID() {
	rule := &dash0.SamplingDefinition{}
	dash0.SetSamplingRuleID(rule, "sr-456")
	fmt.Println(*rule.Metadata.Labels.Dash0Comid)
	// Output: sr-456
}

func ExampleSetSamplingRuleIDIfAbsent() {
	rule := &dash0.SamplingDefinition{
		Metadata: dash0.SamplingMetadata{
			Labels: &dash0.SamplingLabels{Dash0Comid: dash0.Ptr("existing")},
		},
	}
	// Does not overwrite an existing ID.
	dash0.SetSamplingRuleIDIfAbsent(rule, "sr-456")
	fmt.Println(*rule.Metadata.Labels.Dash0Comid)
	// Output: existing
}

func ExampleStripSamplingRuleServerFields() {
	rule := &dash0.SamplingDefinition{
		Metadata: dash0.SamplingMetadata{
			Name: "keep-errors",
			Labels: &dash0.SamplingLabels{
				Dash0Comid:      dash0.Ptr("sr-123"),
				Dash0Comversion: dash0.Ptr("2"),
			},
		},
		Spec: dash0.SamplingSpec{Enabled: true},
	}
	dash0.StripSamplingRuleServerFields(rule)
	// The version is server-assigned and is cleared.
	// The ID and the user-set enabled flag are preserved, so the rule round-trips unchanged on update.
	fmt.Println(rule.Metadata.Labels.Dash0Comversion == nil)
	fmt.Println(dash0.GetSamplingRuleID(rule))
	fmt.Println(rule.Spec.Enabled)
	// Output:
	// true
	// sr-123
	// true
}

func ExampleClearSamplingRuleID() {
	rule := &dash0.SamplingDefinition{
		Metadata: dash0.SamplingMetadata{
			Labels: &dash0.SamplingLabels{Dash0Comid: dash0.Ptr("sr-123")},
		},
	}
	dash0.ClearSamplingRuleID(rule)
	fmt.Println(rule.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

// Telemetry transformation rules

const telemetryTransformationRuleExampleBody = `{
	"kind": "Dash0TelemetryTransformationRule",
	"metadata": {
		"name": "normalize-logs",
		"labels": {"dash0.com/id": "ttr-123", "dash0.com/origin": "tf_normalize-logs", "dash0.com/dataset": "production", "dash0.com/source": "terraform"},
		"annotations": {"dash0.com/created-at": "2026-10-27T14:00:00Z", "dash0.com/updated-at": "2026-10-27T14:03:08.123456789Z"}
	},
	"spec": {
		"enabled": true, "signal": "logs", "context": "log", "priority": 200,
		"display": {"name": "Normalize logs"},
		"conditions": ["severity_number < 9"],
		"transformations": [{"name": "Normalize severity", "statements": ["set(severity_text, \"INFO\")"]}],
		"examples": [{"name": "demo log", "otlp": {"resourceLogs": [{"resource": {}, "scopeLogs": [{"scope": {"name": "demo"}, "logRecords": [{"severityNumber": 5, "body": {"stringValue": "demo"}}]}]}]}}]
	}
}`

func ExampleClient_ListTelemetryTransformationRules() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rule dash0.TelemetryTransformationRuleDefinition
		_ = json.Unmarshal([]byte(telemetryTransformationRuleExampleBody), &rule)
		// The list endpoint omits examples; use a single GET before a replacement PUT.
		rule.Spec.Examples = nil
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dash0.TelemetryTransformationRuleListResponse{
			TelemetryTransformationRules: []dash0.TelemetryTransformationRuleDefinition{rule},
		})
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	rules, err := client.ListTelemetryTransformationRules(context.Background(), dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	for _, rule := range rules {
		fmt.Println(dash0.GetTelemetryTransformationRuleName(rule), rule.Spec.Examples == nil)
	}
	// Output: Normalize logs true
}

func ExampleClient_GetTelemetryTransformationRule() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(telemetryTransformationRuleExampleBody))
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	rule, err := client.GetTelemetryTransformationRule(context.Background(), "tf_normalize-logs", dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetTelemetryTransformationRuleName(rule), (*rule.Spec.Examples)[0].Name)
	// Output: Normalize logs demo log
}

func ExampleClient_CreateTelemetryTransformationRule() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rule dash0.TelemetryTransformationRuleDefinition
		_ = json.NewDecoder(r.Body).Decode(&rule)
		dash0.SetTelemetryTransformationRuleID(&rule, "ttr-123")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rule)
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	rule := &dash0.TelemetryTransformationRuleDefinition{
		Kind: dash0.TelemetryTransformationRuleDefinitionKindDash0TelemetryTransformationRule,
		Metadata: dash0.TelemetryTransformationRuleMetadata{
			Name:   "normalize-logs",
			Labels: &dash0.TelemetryTransformationRuleLabels{Dash0Comorigin: dash0.Ptr("tf_normalize-logs")},
		},
		Spec: dash0.TelemetryTransformationRuleSpec{
			Enabled: true,
			Signal:  dash0.TelemetryTransformationRuleSignalTypeLogs,
			Context: dash0.TelemetryTransformationRuleContextLog,
			Transformations: []dash0.TelemetryTransformationRuleTransformation{
				{Name: "Normalize severity", Statements: dash0.OTTLStatements{`set(severity_text, "INFO")`}},
			},
		},
	}
	created, err := client.CreateTelemetryTransformationRule(context.Background(), rule, dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetTelemetryTransformationRuleID(created))
	// Output: ttr-123
}

func ExampleClient_UpdateTelemetryTransformationRule() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(telemetryTransformationRuleExampleBody))
			return
		}
		var rule dash0.TelemetryTransformationRuleDefinition
		_ = json.NewDecoder(r.Body).Decode(&rule)
		if rule.Metadata.Annotations == nil || rule.Metadata.Annotations.Dash0ComupdatedAt == nil ||
			rule.Metadata.Annotations.Dash0ComupdatedAt.Format(time.RFC3339Nano) != "2026-10-27T14:03:08.123456789Z" {
			http.Error(w, "missing or stale updated-at", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(rule)
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// PUT replaces the whole rule; a list item omits examples and would remove them.
	rule, err := client.GetTelemetryTransformationRule(context.Background(), "ttr-123", dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	dash0.StripTelemetryTransformationRuleServerFields(rule)
	rule.Spec.Enabled = false
	updated, err := client.UpdateTelemetryTransformationRule(context.Background(), "ttr-123", rule, dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(updated.Spec.Enabled, (*updated.Spec.Examples)[0].Name,
		updated.Metadata.Annotations.Dash0ComupdatedAt.Format(time.RFC3339Nano))
	// Output: false demo log 2026-10-27T14:03:08.123456789Z
}

func ExampleClient_DeleteTelemetryTransformationRule() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	if err := client.DeleteTelemetryTransformationRule(context.Background(), "ttr-123", nil, dash0.Ptr("production")); err != nil {
		log.Fatal(err)
	}
	fmt.Println("deleted")
	// Output: deleted
}

func ExampleClient_ListTelemetryTransformationRulesIter() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rule dash0.TelemetryTransformationRuleDefinition
		_ = json.Unmarshal([]byte(telemetryTransformationRuleExampleBody), &rule)
		rule.Spec.Examples = nil
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dash0.TelemetryTransformationRuleListResponse{
			TelemetryTransformationRules: []dash0.TelemetryTransformationRuleDefinition{rule},
		})
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	iter := client.ListTelemetryTransformationRulesIter(context.Background(), dash0.Ptr("production"))
	for iter.Next() {
		fmt.Println(dash0.GetTelemetryTransformationRuleName(iter.Current()))
	}
	if err := iter.Err(); err != nil {
		log.Fatal(err)
	}
	// Output: Normalize logs
}

func ExampleStripTelemetryTransformationRuleServerFields() {
	dash0.StripTelemetryTransformationRuleServerFields(nil)
	var rule dash0.TelemetryTransformationRuleDefinition
	if err := json.Unmarshal([]byte(telemetryTransformationRuleExampleBody), &rule); err != nil {
		log.Fatal(err)
	}
	dash0.StripTelemetryTransformationRuleServerFields(&rule)
	fmt.Println(rule.Metadata.Annotations.Dash0ComcreatedAt == nil, rule.Metadata.Labels.Dash0Comsource == nil)
	fmt.Println(rule.Metadata.Annotations.Dash0ComupdatedAt.Format(time.RFC3339Nano))
	fmt.Println((*rule.Spec.Examples)[0].Name)
	// Output:
	// true true
	// 2026-10-27T14:03:08.123456789Z
	// demo log
}

func ExampleGetTelemetryTransformationRuleID() {
	rule := &dash0.TelemetryTransformationRuleDefinition{
		Metadata: dash0.TelemetryTransformationRuleMetadata{
			Labels: &dash0.TelemetryTransformationRuleLabels{Dash0Comid: dash0.Ptr("ttr-123")},
		},
	}
	fmt.Printf("%s %q\n", dash0.GetTelemetryTransformationRuleID(rule), dash0.GetTelemetryTransformationRuleID(nil))
	// Output: ttr-123 ""
}

func ExampleSetTelemetryTransformationRuleID() {
	dash0.SetTelemetryTransformationRuleID(nil, "ttr-456")
	rule := &dash0.TelemetryTransformationRuleDefinition{}
	dash0.SetTelemetryTransformationRuleID(rule, "ttr-123")
	dash0.SetTelemetryTransformationRuleID(rule, "ttr-456")
	fmt.Println(dash0.GetTelemetryTransformationRuleID(rule))
	// Output: ttr-456
}

func ExampleClearTelemetryTransformationRuleID() {
	dash0.ClearTelemetryTransformationRuleID(nil)
	rule := &dash0.TelemetryTransformationRuleDefinition{}
	dash0.SetTelemetryTransformationRuleID(rule, "ttr-123")
	dash0.ClearTelemetryTransformationRuleID(rule)
	fmt.Println(dash0.GetTelemetryTransformationRuleID(rule) == "")
	// Output: true
}

func ExampleSetTelemetryTransformationRuleIDIfAbsent() {
	dash0.SetTelemetryTransformationRuleIDIfAbsent(nil, "ttr-123")
	rule := &dash0.TelemetryTransformationRuleDefinition{}
	dash0.SetTelemetryTransformationRuleIDIfAbsent(rule, "ttr-123")
	dash0.SetTelemetryTransformationRuleIDIfAbsent(rule, "ttr-456")
	fmt.Println(dash0.GetTelemetryTransformationRuleID(rule))
	// Output: ttr-123
}

func ExampleGetTelemetryTransformationRuleName() {
	rule := &dash0.TelemetryTransformationRuleDefinition{
		Metadata: dash0.TelemetryTransformationRuleMetadata{Name: "normalize-logs"},
		Spec: dash0.TelemetryTransformationRuleSpec{
			Display: &dash0.TelemetryTransformationRuleDisplay{Name: "Normalize logs"},
		},
	}
	fmt.Println(dash0.GetTelemetryTransformationRuleName(rule))
	rule.Spec.Display = nil
	fmt.Println(dash0.GetTelemetryTransformationRuleName(rule))
	fmt.Printf("%q\n", dash0.GetTelemetryTransformationRuleName(nil))
	// Output:
	// Normalize logs
	// normalize-logs
	// ""
}

func ExampleGetTelemetryTransformationRuleDataset() {
	rule := &dash0.TelemetryTransformationRuleDefinition{
		Metadata: dash0.TelemetryTransformationRuleMetadata{
			Labels: &dash0.TelemetryTransformationRuleLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Printf("%s %q\n", dash0.GetTelemetryTransformationRuleDataset(rule), dash0.GetTelemetryTransformationRuleDataset(nil))
	// Output: production ""
}

func ExampleSetTelemetryTransformationRuleDataset() {
	dash0.SetTelemetryTransformationRuleDataset(nil, "production")
	rule := &dash0.TelemetryTransformationRuleDefinition{}
	dash0.SetTelemetryTransformationRuleDataset(rule, "production")
	fmt.Println(dash0.GetTelemetryTransformationRuleDataset(rule))
	// Output: production
}

// Signal-to-metrics

func ExampleClient_CountSignalToMetrics() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(dash0.GetSignalToMetricsResponse{
			Counts: &dash0.SignalToMetricsCounts{
				Logs:  dash0.SignalToMetricsSignalCounts{Total: 4, Enabled: 3},
				Spans: dash0.SignalToMetricsSignalCounts{Total: 2, Enabled: 2},
			},
		})
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	counts, err := client.CountSignalToMetrics(context.Background(), dash0.Ptr("production"), dash0.WithOriginPrefix("tf_"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("logs: %d active, %d inactive\n", counts.Logs.Enabled, counts.Logs.Total-counts.Logs.Enabled)
	fmt.Printf("spans: %d active, %d inactive\n", counts.Spans.Enabled, counts.Spans.Total-counts.Spans.Enabled)
	// Output:
	// logs: 3 active, 1 inactive
	// spans: 2 active, 0 inactive
}

func ExampleClient_TestSignalToMetrics() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(dash0.SignalToMetricsTestResponse{
			ExecutionTime: time.Date(2026, 10, 27, 12, 0, 0, 0, time.UTC),
			MatchedCount:  1280,
			TimeRange: dash0.TimeRange{
				From: time.Date(2026, 10, 27, 11, 0, 0, 0, time.UTC),
				To:   time.Date(2026, 10, 27, 12, 0, 0, 0, time.UTC),
			},
		})
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	rule := dash0.SignalToMetricsDefinition{
		Kind:     dash0.Dash0SignalToMetrics,
		Metadata: dash0.SignalToMetricsMetadata{Name: "checkout-span-count"},
		Spec: dash0.SignalToMetricsSpec{
			Enabled: true,
			Display: dash0.SignalToMetricsDisplay{Name: "Checkout span count"},
			Match:   dash0.SignalToMetricsMatch{Signal: dash0.SignalToMetricsSignalTypeSpans},
			Output:  dash0.SignalToMetricsOutput{Name: "checkout_spans_total", Interval: "60s"},
		},
	}
	// Leave TimeRange nil to test against the last 15 minutes.
	result, err := client.TestSignalToMetrics(context.Background(), &dash0.SignalToMetricsTestRequest{
		Definition: rule,
		TimeRange:  &dash0.TimeReferenceRange{From: dash0.TimeReferenceFromString("now-1h"), To: dash0.TimeReferenceFromString("now")},
	}, nil)
	if dash0.IsBadRequest(err) {
		// The definition failed validation, and the error message lists why.
		fmt.Println("invalid rule:", err)
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d spans matched between %s and %s\n", result.MatchedCount, result.TimeRange.From.Format(time.Kitchen), result.TimeRange.To.Format(time.Kitchen))
	// Output: 1280 spans matched between 11:00AM and 12:00PM
}

func ExampleGetSignalToMetricsName() {
	rule := &dash0.SignalToMetricsDefinition{
		Spec: dash0.SignalToMetricsSpec{
			Display: dash0.SignalToMetricsDisplay{Name: "Checkout span count"},
		},
	}
	fmt.Println(dash0.GetSignalToMetricsName(rule))
	// Output: Checkout span count
}

func ExampleGetSignalToMetricsName_fallback() {
	// Falls back to metadata.name when the display name is empty.
	rule := &dash0.SignalToMetricsDefinition{
		Metadata: dash0.SignalToMetricsMetadata{Name: "checkout-span-count"},
	}
	fmt.Println(dash0.GetSignalToMetricsName(rule))
	// Output: checkout-span-count
}

func ExampleGetSignalToMetricsID() {
	rule := &dash0.SignalToMetricsDefinition{
		Metadata: dash0.SignalToMetricsMetadata{
			Labels: &dash0.SignalToMetricsLabels{Dash0Comid: dash0.Ptr("s2m-123")},
		},
	}
	fmt.Println(dash0.GetSignalToMetricsID(rule))
	// Output: s2m-123
}

func ExampleGetSignalToMetricsDataset() {
	rule := &dash0.SignalToMetricsDefinition{
		Metadata: dash0.SignalToMetricsMetadata{
			Labels: &dash0.SignalToMetricsLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Println(dash0.GetSignalToMetricsDataset(rule))
	// Output: production
}

func ExampleSetSignalToMetricsDataset() {
	rule := &dash0.SignalToMetricsDefinition{}
	dash0.SetSignalToMetricsDataset(rule, "production")
	fmt.Println(*rule.Metadata.Labels.Dash0Comdataset)
	// Output: production
}

func ExampleSetSignalToMetricsID() {
	rule := &dash0.SignalToMetricsDefinition{}
	dash0.SetSignalToMetricsID(rule, "tsa-456")
	fmt.Println(*rule.Metadata.Labels.Dash0Comid)
	// Output: tsa-456
}

func ExampleSetSignalToMetricsIDIfAbsent() {
	rule := &dash0.SignalToMetricsDefinition{
		Metadata: dash0.SignalToMetricsMetadata{
			Labels: &dash0.SignalToMetricsLabels{Dash0Comid: dash0.Ptr("existing")},
		},
	}
	// Does not overwrite an existing ID.
	dash0.SetSignalToMetricsIDIfAbsent(rule, "tsa-456")
	fmt.Println(*rule.Metadata.Labels.Dash0Comid)
	// Output: existing
}

func ExampleStripSignalToMetricsServerFields() {
	rule := &dash0.SignalToMetricsDefinition{
		Metadata: dash0.SignalToMetricsMetadata{
			Name: "checkout-span-count",
			Labels: &dash0.SignalToMetricsLabels{
				Dash0Comid:      dash0.Ptr("s2m-123"),
				Dash0Comversion: dash0.Ptr("2"),
			},
		},
	}
	dash0.StripSignalToMetricsServerFields(rule)
	// The version is server-assigned and is cleared; the ID is preserved so the
	// definition still addresses the same rule on update.
	fmt.Println(rule.Metadata.Labels.Dash0Comversion == nil)
	fmt.Println(dash0.GetSignalToMetricsID(rule))
	// Output:
	// true
	// s2m-123
}

func ExampleClearSignalToMetricsID() {
	rule := &dash0.SignalToMetricsDefinition{
		Metadata: dash0.SignalToMetricsMetadata{
			Labels: &dash0.SignalToMetricsLabels{Dash0Comid: dash0.Ptr("s2m-123")},
		},
	}
	dash0.ClearSignalToMetricsID(rule)
	fmt.Println(rule.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

func ExampleWithOriginPrefix() {
	// Pass the option to a list call to restrict it to assets you own:
	//
	//	rules, err := client.ListCheckRules(ctx, dash0.Ptr("default"), dash0.WithOriginPrefix("dash0-operator_abc_"))
	opts := dash0.NewListOptions(dash0.WithOriginPrefix("dash0-operator_abc_"))
	fmt.Println(*opts.OriginPrefix)
	// Output: dash0-operator_abc_
}

func ExampleWithScheduledSilenceState() {
	// Pass the option to a list call to have the server filter the result:
	//
	//	silences, err := client.ListScheduledSilences(ctx, dash0.Ptr("default"), dash0.WithScheduledSilenceState(dash0.ScheduledSilenceStateCompleted))
	opts := dash0.NewListOptions(dash0.WithScheduledSilenceState(dash0.ScheduledSilenceStateCompleted))
	fmt.Println(*opts.ScheduledSilenceState)
	// Output: completed
}

func ExampleWithSignalToMetricsName() {
	// Pass the option to a signal-to-metrics list call to search the display name, output metric name, and ID:
	//
	//	rules, err := client.ListSignalToMetrics(ctx, dash0.Ptr("default"), dash0.WithSignalToMetricsName("checkout"))
	opts := dash0.NewListOptions(dash0.WithSignalToMetricsName("checkout"))
	fmt.Println(*opts.SignalToMetricsName)
	// Output: checkout
}

func ExampleWithSignal() {
	// Pass the option to a signal-to-metrics list call to keep only the rules for one source signal:
	//
	//	rules, err := client.ListSignalToMetrics(ctx, dash0.Ptr("default"), dash0.WithSignal(dash0.SignalToMetricsSignalTypeLogs))
	opts := dash0.NewListOptions(dash0.WithSignal(dash0.SignalToMetricsSignalTypeLogs))
	fmt.Println(*opts.Signal)
	// Output: logs
}

func ExampleWithEnabled() {
	// Pass the option to a signal-to-metrics list call to keep only the disabled rules:
	//
	//	rules, err := client.ListSignalToMetrics(ctx, dash0.Ptr("default"), dash0.WithEnabled(false))
	opts := dash0.NewListOptions(dash0.WithEnabled(false))
	fmt.Println(*opts.Enabled)
	// Output: false
}

func ExampleNewListOptions() {
	opts := dash0.NewListOptions(dash0.WithOriginPrefix(""))
	fmt.Println(opts.OriginPrefix == nil)
	// Output: true
}

// Synthetic check helpers

func ExampleGetSyntheticCheckName() {
	check := &dash0.SyntheticCheckDefinition{
		Spec: dash0.SyntheticCheckSpec{
			Display: &dash0.SyntheticCheckDisplay{Name: "Homepage Ping"},
		},
	}
	fmt.Println(dash0.GetSyntheticCheckName(check))
	// Output: Homepage Ping
}

func ExampleGetSyntheticCheckID() {
	check := &dash0.SyntheticCheckDefinition{
		Metadata: dash0.SyntheticCheckMetadata{
			Labels: &dash0.SyntheticCheckLabels{Dash0Comid: dash0.Ptr("sc-7")},
		},
	}
	fmt.Println(dash0.GetSyntheticCheckID(check))
	// Output: sc-7
}

func ExampleGetSyntheticCheckDataset() {
	check := &dash0.SyntheticCheckDefinition{
		Metadata: dash0.SyntheticCheckMetadata{
			Labels: &dash0.SyntheticCheckLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Println(dash0.GetSyntheticCheckDataset(check))
	// Output: production
}

func ExampleSetSyntheticCheckDataset() {
	check := &dash0.SyntheticCheckDefinition{}
	dash0.SetSyntheticCheckDataset(check, "production")
	fmt.Println(*check.Metadata.Labels.Dash0Comdataset)
	// Output: production
}

func ExampleSetSyntheticCheckID() {
	check := &dash0.SyntheticCheckDefinition{}
	dash0.SetSyntheticCheckID(check, "sc-7")
	fmt.Println(*check.Metadata.Labels.Dash0Comid)
	// Output: sc-7
}

// Scheduled silences

const scheduledSilenceExampleBody = `{
	"apiVersion": "dash0.com/v1alpha1",
	"kind": "Dash0ScheduledSilence",
	"metadata": {
		"name": "patch-host-17",
		"labels": {"dash0.com/id": "scheduled_silence_01", "dash0.com/origin": "patch-host-17", "dash0.com/dataset": "production", "dash0.com/version": "3"},
		"annotations": {"dash0.com/display-name": "Patch host 17"}
	},
	"spec": {
		"reason": "Host patching",
		"filter": [{"key": "host.name", "operator": "is", "value": "host-17"}],
		"schedule": {"start": "2027-01-04T02:00", "duration": "50m", "timeZone": "Europe/Berlin"}
	},
	"status": {"state": "scheduled"}
}`

func ExampleClient_ListScheduledSilences() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"scheduledSilences": [%s], "hasMore": false}`, scheduledSilenceExampleBody)
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	silences, err := client.ListScheduledSilences(context.Background(), dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	for _, silence := range silences {
		fmt.Println(dash0.GetScheduledSilenceName(silence), silence.Status.State)
	}
	// Output: Patch host 17 scheduled
}

func ExampleClient_ListScheduledSilencesIter() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"scheduledSilences": [%s], "hasMore": false}`, scheduledSilenceExampleBody)
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	iter := client.ListScheduledSilencesIter(context.Background(), dash0.Ptr("production"))
	for iter.Next() {
		fmt.Println(dash0.GetScheduledSilenceName(iter.Current()))
	}
	if err := iter.Err(); err != nil {
		log.Fatal(err)
	}
	// Output: Patch host 17
}

func ExampleClient_GetScheduledSilence() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(scheduledSilenceExampleBody))
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	silence, err := client.GetScheduledSilence(context.Background(), "patch-host-17", dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(silence.Spec.Schedule.Start, silence.Spec.Schedule.Duration)
	// Output: 2027-01-04T02:00 50m
}

func ExampleClient_CreateScheduledSilence() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(scheduledSilenceExampleBody))
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	host := dash0.AttributeFilter{Key: "host.name", Operator: dash0.AttributeFilterOperatorIs, Value: &dash0.AttributeFilter_Value{}}
	if err := host.Value.FromAttributeFilterStringValue("host-17"); err != nil {
		log.Fatal(err)
	}
	created, err := client.CreateScheduledSilence(context.Background(), &dash0.ScheduledSilenceDefinition{
		ApiVersion: dash0.ScheduledSilenceApiVersionDash0Comv1alpha1,
		Kind:       dash0.Dash0ScheduledSilence,
		Metadata:   dash0.ScheduledSilenceMetadata{Name: dash0.Ptr("patch-host-17")},
		Spec: dash0.ScheduledSilenceSpec{
			Filter:   dash0.FilterCriteria{host},
			Reason:   "Host patching",
			Schedule: dash0.ScheduledSilenceSchedule{Start: "2027-01-04T02:00", Duration: "50m", TimeZone: dash0.Ptr("Europe/Berlin")},
		},
	}, dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetScheduledSilenceID(created))
	// Output: scheduled_silence_01
}

func ExampleClient_UpdateScheduledSilence() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(scheduledSilenceExampleBody))
			return
		}
		_, _ = io.Copy(w, r.Body)
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	silence, err := client.GetScheduledSilence(context.Background(), "patch-host-17", dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	// Keep the version, so the update fails if the scheduled silence changed since the read.
	version := silence.Metadata.Labels.Dash0Comversion
	dash0.StripScheduledSilenceServerFields(silence)
	silence.Metadata.Labels.Dash0Comversion = version
	silence.Spec.Schedule.Duration = "2h"
	updated, err := client.UpdateScheduledSilence(context.Background(), "patch-host-17", silence, dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(updated.Spec.Schedule.Duration)
	// Output: 2h
}

func ExampleClient_DeleteScheduledSilence() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	if err := client.DeleteScheduledSilence(context.Background(), "patch-host-17", dash0.Ptr("production")); err != nil {
		log.Fatal(err)
	}
	fmt.Println("deleted")
	// Output: deleted
}

func ExampleClient_PreviewScheduledSilence() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"from": "2027-01-01T00:00:00Z", "to": "2027-01-31T00:00:00Z", "timeZone": "Europe/Berlin",
			"occurrences": [{"date": "2027-01-04", "start": "2027-01-04T01:00:00Z", "end": "2027-01-04T01:50:00Z", "skipped": false}]
		}`))
	}))
	defer server.Close()

	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	preview, err := client.PreviewScheduledSilence(context.Background(), &dash0.ScheduledSilencePreviewRequest{
		Schedule: dash0.ScheduledSilenceSchedule{Start: "2027-01-04T02:00", Duration: "50m", TimeZone: dash0.Ptr("Europe/Berlin")},
	}, dash0.Ptr("production"))
	if err != nil {
		log.Fatal(err)
	}
	for _, occurrence := range preview.Occurrences {
		fmt.Println(occurrence.Start.Format(time.RFC3339), occurrence.Skipped)
	}
	// Output: 2027-01-04T01:00:00Z false
}

func ExampleStripScheduledSilenceServerFields() {
	var silence dash0.ScheduledSilenceDefinition
	if err := json.Unmarshal([]byte(scheduledSilenceExampleBody), &silence); err != nil {
		log.Fatal(err)
	}
	dash0.StripScheduledSilenceServerFields(&silence)
	fmt.Println(dash0.GetScheduledSilenceOrigin(&silence), dash0.GetScheduledSilenceID(&silence) == "", silence.Status == nil)
	// Output: patch-host-17 true true
}

func ExampleGetScheduledSilenceID() {
	var silence dash0.ScheduledSilenceDefinition
	if err := json.Unmarshal([]byte(scheduledSilenceExampleBody), &silence); err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetScheduledSilenceID(&silence))
	// Output: scheduled_silence_01
}

func ExampleGetScheduledSilenceOrigin() {
	var silence dash0.ScheduledSilenceDefinition
	if err := json.Unmarshal([]byte(scheduledSilenceExampleBody), &silence); err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetScheduledSilenceOrigin(&silence))
	// Output: patch-host-17
}

func ExampleGetScheduledSilenceDataset() {
	var silence dash0.ScheduledSilenceDefinition
	if err := json.Unmarshal([]byte(scheduledSilenceExampleBody), &silence); err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetScheduledSilenceDataset(&silence))
	// Output: production
}

func ExampleGetScheduledSilenceName() {
	var silence dash0.ScheduledSilenceDefinition
	if err := json.Unmarshal([]byte(scheduledSilenceExampleBody), &silence); err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetScheduledSilenceName(&silence))
	// Output: Patch host 17
}

func ExampleSetScheduledSilenceDataset() {
	silence := &dash0.ScheduledSilenceDefinition{}
	dash0.SetScheduledSilenceDataset(silence, "production")
	fmt.Println(dash0.GetScheduledSilenceDataset(silence))
	// Output: production
}

func ExampleSetScheduledSilenceID() {
	silence := &dash0.ScheduledSilenceDefinition{}
	dash0.SetScheduledSilenceID(silence, "scheduled_silence_01")
	dash0.SetScheduledSilenceID(silence, "scheduled_silence_02")
	fmt.Println(dash0.GetScheduledSilenceID(silence))
	// Output: scheduled_silence_02
}

func ExampleSetScheduledSilenceIDIfAbsent() {
	silence := &dash0.ScheduledSilenceDefinition{
		Metadata: dash0.ScheduledSilenceMetadata{
			Labels: &dash0.ScheduledSilenceLabels{Dash0Comorigin: dash0.Ptr("patch-host-17")},
		},
	}
	dash0.SetScheduledSilenceIDIfAbsent(silence, "scheduled_silence_01")
	dash0.SetScheduledSilenceIDIfAbsent(silence, "scheduled_silence_02")
	fmt.Println(dash0.GetScheduledSilenceID(silence), dash0.GetScheduledSilenceOrigin(silence))
	// Output: scheduled_silence_01 patch-host-17
}

func ExampleClearScheduledSilenceID() {
	var silence dash0.ScheduledSilenceDefinition
	if err := json.Unmarshal([]byte(scheduledSilenceExampleBody), &silence); err != nil {
		log.Fatal(err)
	}
	dash0.ClearScheduledSilenceID(&silence)
	fmt.Println(dash0.GetScheduledSilenceID(&silence) == "")
	// Output: true
}

// SLO helpers

func ExampleGetSLOName() {
	slo := &dash0.SloDefinition{
		Metadata: dash0.SloMetadata{
			Name: "checkout-availability",
			Annotations: &dash0.SloAnnotations{
				AdditionalProperties: map[string]string{"dash0.com/display-name": "Checkout availability"},
			},
		},
	}
	fmt.Println(dash0.GetSLOName(slo))
	// Output: Checkout availability
}

func ExampleGetSLOID() {
	slo := &dash0.SloDefinition{
		Metadata: dash0.SloMetadata{
			Labels: &dash0.SloLabels{Dash0Comid: dash0.Ptr("slo_01k5vpx97efdnrkqan15b41k84")},
		},
	}
	fmt.Println(dash0.GetSLOID(slo))
	// Output: slo_01k5vpx97efdnrkqan15b41k84
}

func ExampleGetSLOOrigin() {
	slo := &dash0.SloDefinition{
		Metadata: dash0.SloMetadata{
			Labels: &dash0.SloLabels{Dash0Comorigin: dash0.Ptr("tf_6f2a1c8e-3b47-4d90-a1e5-9c73b0d84f21")},
		},
	}
	fmt.Println(dash0.GetSLOOrigin(slo))
	// Output: tf_6f2a1c8e-3b47-4d90-a1e5-9c73b0d84f21
}

func ExampleGetSLODataset() {
	slo := &dash0.SloDefinition{
		Metadata: dash0.SloMetadata{
			Labels: &dash0.SloLabels{Dash0Comdataset: dash0.Ptr("default")},
		},
	}
	fmt.Println(dash0.GetSLODataset(slo))
	// Output: default
}

func ExampleSetSLODataset() {
	slo := &dash0.SloDefinition{}
	dash0.SetSLODataset(slo, "default")
	fmt.Println(*slo.Metadata.Labels.Dash0Comdataset)
	// Output: default
}

func ExampleSetSLOID() {
	slo := &dash0.SloDefinition{}
	dash0.SetSLOID(slo, "slo_01k5vpx97efdnrkqan15b41k84")
	fmt.Println(*slo.Metadata.Labels.Dash0Comid)
	// Output: slo_01k5vpx97efdnrkqan15b41k84
}

func ExampleSetSLOIDIfAbsent() {
	slo := &dash0.SloDefinition{
		Metadata: dash0.SloMetadata{
			Labels: &dash0.SloLabels{Dash0Comid: dash0.Ptr("existing-id")},
		},
	}
	dash0.SetSLOIDIfAbsent(slo, "new-id")
	fmt.Println(*slo.Metadata.Labels.Dash0Comid)
	// Output: existing-id
}

func ExampleClearSLOID() {
	slo := &dash0.SloDefinition{
		Metadata: dash0.SloMetadata{
			Labels: &dash0.SloLabels{Dash0Comid: dash0.Ptr("slo_01k5vpx97efdnrkqan15b41k84")},
		},
	}
	dash0.ClearSLOID(slo)
	fmt.Println(slo.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

func ExampleStripSLOServerFields() {
	slo := &dash0.SloDefinition{
		Metadata: dash0.SloMetadata{
			Labels: &dash0.SloLabels{
				Dash0Comid:      dash0.Ptr("slo_01k5vpx97efdnrkqan15b41k84"),
				Dash0Comversion: dash0.Ptr("2"),
				Dash0Comdataset: dash0.Ptr("default"),
				Dash0Comorigin:  dash0.Ptr("my-origin"),
			},
		},
	}
	// Read any identifier you still need before stripping — the id is
	// server-assigned for SLOs, so it is removed along with the other
	// server-managed labels.
	id := dash0.GetSLOID(slo)
	dash0.StripSLOServerFields(slo)
	fmt.Println(id, dash0.GetSLOID(slo) == "", slo.Metadata.Labels.Dash0Comversion == nil)
	// Output: slo_01k5vpx97efdnrkqan15b41k84 true true
}

// Generative AI evaluations

func ExampleClient_ListGenerativeAiEvaluations() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// List the evaluations that Terraform manages in the default dataset.
	evaluations, err := client.ListGenerativeAiEvaluations(context.Background(), nil, dash0.WithOriginPrefix("tf_"))
	if err != nil {
		log.Fatal(err)
	}
	for _, evaluation := range evaluations {
		fmt.Println(dash0.GetGenerativeAiEvaluationOrigin(evaluation), dash0.GetGenerativeAiEvaluationName(evaluation))
	}
}

func ExampleClient_GetGenerativeAiEvaluation() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// Get takes an origin or an ID.
	evaluation, err := client.GetGenerativeAiEvaluation(context.Background(), "tf_answer-relevance", nil)
	if err != nil {
		log.Fatal(err)
	}
	// A deleted evaluation is still returned, with the dash0.com/deleted-at annotation set.
	deleted := evaluation.Metadata.Annotations != nil && evaluation.Metadata.Annotations.Dash0ComdeletedAt != nil
	fmt.Println(dash0.GetGenerativeAiEvaluationName(evaluation), deleted)
}

func ExampleClient_CreateGenerativeAiEvaluation() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// A boolean judge labels each verdict "pass" or "fail".
	var output dash0.GenerativeAiEvaluationJudgeOutput
	if err := output.FromGenerativeAiEvaluationJudgeOutputBoolean(dash0.GenerativeAiEvaluationJudgeOutputBoolean{
		Kind: dash0.Boolean,
	}); err != nil {
		log.Fatal(err)
	}
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Kind: dash0.Dash0GenerativeAiEvaluation,
		Metadata: dash0.GenerativeAiEvaluationMetadata{
			Name:   "answer-relevance",
			Labels: &dash0.GenerativeAiEvaluationLabels{Dash0Comorigin: dash0.Ptr("tf_answer-relevance")},
		},
		Spec: dash0.GenerativeAiEvaluationSpec{
			Display: dash0.GenerativeAiEvaluationDisplay{Name: "Answer relevance"},
			Enabled: true,
			Judge: dash0.GenerativeAiEvaluationJudge{
				Model:        dash0.GenerativeAiEvaluationModelLight,
				Output:       output,
				SystemPrompt: "You judge whether an answer is relevant.",
				UserPrompt:   "Is the answer relevant to the question?",
			},
			// Every evaluation must match spans that set gen_ai.operation.name.
			Match: dash0.GenerativeAiEvaluationMatch{Filters: dash0.FilterCriteria{{
				Key:      "gen_ai.operation.name",
				Operator: dash0.AttributeFilterOperatorIsSet,
			}}},
			Sample: dash0.GenerativeAiEvaluationSampling{Rate: 0.25},
		},
	}
	created, err := client.CreateGenerativeAiEvaluation(context.Background(), evaluation, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetGenerativeAiEvaluationID(created))
}

func ExampleClient_UpdateGenerativeAiEvaluation() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// Fetch the evaluation, drop the server-managed fields, and send it back with a higher sample rate.
	// Strip keeps the origin, which is the upsert key.
	evaluation, err := client.GetGenerativeAiEvaluation(context.Background(), "tf_answer-relevance", nil)
	if err != nil {
		log.Fatal(err)
	}
	dash0.StripGenerativeAiEvaluationServerFields(evaluation)
	evaluation.Spec.Sample.Rate = 0.5
	updated, err := client.UpdateGenerativeAiEvaluation(context.Background(), dash0.GetGenerativeAiEvaluationOrigin(evaluation), evaluation, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetGenerativeAiEvaluationOrigin(updated), updated.Spec.Sample.Rate)
}

func ExampleClient_DeleteGenerativeAiEvaluation() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// Delete takes an origin or an ID.
	// Deleting an evaluation that is already deleted returns a not-found error.
	err = client.DeleteGenerativeAiEvaluation(context.Background(), "tf_answer-relevance", nil)
	if err != nil && !dash0.IsNotFound(err) {
		log.Fatal(err)
	}
}

// Generative AI evaluation helpers

func ExampleGetGenerativeAiEvaluationName() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Metadata: dash0.GenerativeAiEvaluationMetadata{Name: "answer-relevance"},
		Spec: dash0.GenerativeAiEvaluationSpec{
			Display: dash0.GenerativeAiEvaluationDisplay{Name: "Answer relevance"},
		},
	}
	fmt.Println(dash0.GetGenerativeAiEvaluationName(evaluation))
	// Output: Answer relevance
}

func ExampleGetGenerativeAiEvaluationID() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Metadata: dash0.GenerativeAiEvaluationMetadata{
			Labels: &dash0.GenerativeAiEvaluationLabels{Dash0Comid: dash0.Ptr("eval_01k9z3d4q5r6s7t8u9v0w1x2y3")},
		},
	}
	fmt.Println(dash0.GetGenerativeAiEvaluationID(evaluation))
	// Output: eval_01k9z3d4q5r6s7t8u9v0w1x2y3
}

func ExampleGetGenerativeAiEvaluationOrigin() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Metadata: dash0.GenerativeAiEvaluationMetadata{
			Labels: &dash0.GenerativeAiEvaluationLabels{Dash0Comorigin: dash0.Ptr("tf_answer-relevance")},
		},
	}
	fmt.Println(dash0.GetGenerativeAiEvaluationOrigin(evaluation))
	// Output: tf_answer-relevance
}

func ExampleGetGenerativeAiEvaluationDataset() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Metadata: dash0.GenerativeAiEvaluationMetadata{
			Labels: &dash0.GenerativeAiEvaluationLabels{Dash0Comdataset: dash0.Ptr("default")},
		},
	}
	fmt.Println(dash0.GetGenerativeAiEvaluationDataset(evaluation))
	// Output: default
}

func ExampleSetGenerativeAiEvaluationDataset() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{}
	dash0.SetGenerativeAiEvaluationDataset(evaluation, "default")
	fmt.Println(*evaluation.Metadata.Labels.Dash0Comdataset)
	// Output: default
}

func ExampleSetGenerativeAiEvaluationID() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{}
	dash0.SetGenerativeAiEvaluationID(evaluation, "eval_01k9z3d4q5r6s7t8u9v0w1x2y3")
	fmt.Println(*evaluation.Metadata.Labels.Dash0Comid)
	// Output: eval_01k9z3d4q5r6s7t8u9v0w1x2y3
}

func ExampleSetGenerativeAiEvaluationIDIfAbsent() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Metadata: dash0.GenerativeAiEvaluationMetadata{
			Labels: &dash0.GenerativeAiEvaluationLabels{Dash0Comid: dash0.Ptr("existing-id")},
		},
	}
	dash0.SetGenerativeAiEvaluationIDIfAbsent(evaluation, "new-id")
	fmt.Println(*evaluation.Metadata.Labels.Dash0Comid)
	// Output: existing-id
}

func ExampleClearGenerativeAiEvaluationID() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Metadata: dash0.GenerativeAiEvaluationMetadata{
			Labels: &dash0.GenerativeAiEvaluationLabels{Dash0Comid: dash0.Ptr("eval_01k9z3d4q5r6s7t8u9v0w1x2y3")},
		},
	}
	dash0.ClearGenerativeAiEvaluationID(evaluation)
	fmt.Println(evaluation.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

func ExampleStripGenerativeAiEvaluationServerFields() {
	evaluation := &dash0.GenerativeAiEvaluationDefinition{
		Metadata: dash0.GenerativeAiEvaluationMetadata{
			Labels: &dash0.GenerativeAiEvaluationLabels{
				Dash0Comid:      dash0.Ptr("eval_01k9z3d4q5r6s7t8u9v0w1x2y3"),
				Dash0Comversion: dash0.Ptr("2"),
				Dash0Comorigin:  dash0.Ptr("tf_answer-relevance"),
			},
			Annotations: &dash0.GenerativeAiEvaluationGroupAnnotations{
				Dash0ComfolderPath: dash0.Ptr("/checkout"),
			},
		},
	}
	dash0.StripGenerativeAiEvaluationServerFields(evaluation)
	fmt.Println(dash0.GetGenerativeAiEvaluationID(evaluation) == "", evaluation.Metadata.Labels.Dash0Comversion == nil)
	fmt.Println(dash0.GetGenerativeAiEvaluationOrigin(evaluation), *evaluation.Metadata.Annotations.Dash0ComfolderPath)
	// Output:
	// true true
	// tf_answer-relevance /checkout
}

// AWS log-group instrumentation policy helpers

func ExampleSetAwsLogGroupInstrumentationPolicyRevision() {
	stored := &dash0.AwsLogGroupInstrumentationPolicy{
		Metadata: dash0.AwsLogGroupPolicyMetadata{
			Labels: &dash0.AwsLogGroupPolicyLabels{Dash0Comversion: dash0.Ptr("7"), Dash0Comorigin: dash0.Ptr("tf_prod")},
		},
	}
	desired := &dash0.AwsLogGroupInstrumentationPolicy{
		ApiVersion: dash0.AwsLogGroupPolicyApiVersionDash0Comv1alpha1,
		Kind:       dash0.AwsLogGroupPolicyKindDash0AwsLogGroupInstrumentationPolicy,
		Spec: dash0.AwsLogGroupPolicySpec{
			Rules: []dash0.AwsLogGroupPolicyRule{{Conditions: []dash0.AwsLogGroupPolicyCondition{
				{Key: "dash0.cloud.tags.team", Operator: dash0.AwsLogGroupPolicyOperatorIs, Value: dash0.Ptr("platform")},
			}}},
		},
	}
	// Fence the update on the revision that was read, so a concurrent edit fails with IsSupersededVersion instead of being overwritten.
	if revision, ok := dash0.GetAwsLogGroupInstrumentationPolicyRevision(stored); ok {
		dash0.SetAwsLogGroupInstrumentationPolicyRevision(desired, revision)
	}
	dash0.SetAwsLogGroupInstrumentationPolicyOrigin(desired, dash0.GetAwsLogGroupInstrumentationPolicyOrigin(stored))
	fmt.Println(*desired.Metadata.Labels.Dash0Comversion, dash0.GetAwsLogGroupInstrumentationPolicyOrigin(desired))
	// Output: 7 tf_prod
}

// AWS metric scrape config helpers

func ExampleStripAwsMetricScrapeConfigServerFields() {
	cfg := &dash0.AwsMetricScrapeConfigDefinition{
		ApiVersion: dash0.AwsMetricScrapeConfigApiVersionDash0Comv1alpha1,
		Kind:       dash0.Dash0AwsMetricScrapeConfig,
		Metadata: dash0.AwsMetricScrapeConfigMetadata{
			Labels: &dash0.AwsMetricScrapeConfigLabels{
				Dash0Comid:      dash0.Ptr("491cb653-954b-4d0b-a84c-4b426b562938"),
				Dash0Comdataset: dash0.Ptr("default"),
				Dash0Comorigin:  dash0.Ptr("tf_my-config"),
			},
		},
		Spec: dash0.AwsMetricScrapeConfigSpec{
			Namespaces: []dash0.AwsMetricScrapeConfigNamespace{
				{Namespace: "AWS/Lambda", Metrics: []string{"Errors", "Invocations"}},
			},
		},
	}
	// Strip a fetched config before comparing it with the desired one or sending it back.
	dash0.StripAwsMetricScrapeConfigServerFields(cfg)
	fmt.Println(dash0.GetAwsMetricScrapeConfigOrigin(cfg), cfg.Metadata.Labels.Dash0Comid == nil)
	// Output: tf_my-config true
}

func ExampleGetAwsMetricScrapeConfigID() {
	cfg := &dash0.AwsMetricScrapeConfigDefinition{
		Metadata: dash0.AwsMetricScrapeConfigMetadata{
			Labels: &dash0.AwsMetricScrapeConfigLabels{Dash0Comid: dash0.Ptr("491cb653-954b-4d0b-a84c-4b426b562938")},
		},
	}
	fmt.Println(dash0.GetAwsMetricScrapeConfigID(cfg))
	// Output: 491cb653-954b-4d0b-a84c-4b426b562938
}

func ExampleGetAwsMetricScrapeConfigName() {
	cfg := &dash0.AwsMetricScrapeConfigDefinition{
		Metadata: dash0.AwsMetricScrapeConfigMetadata{Name: dash0.Ptr("prod-account")},
	}
	fmt.Println(dash0.GetAwsMetricScrapeConfigName(cfg))
	// Output: prod-account
}

func ExampleGetAwsMetricScrapeConfigOrigin() {
	cfg := &dash0.AwsMetricScrapeConfigDefinition{
		Metadata: dash0.AwsMetricScrapeConfigMetadata{
			Labels: &dash0.AwsMetricScrapeConfigLabels{Dash0Comorigin: dash0.Ptr("tf_my-config")},
		},
	}
	fmt.Println(dash0.GetAwsMetricScrapeConfigOrigin(cfg))
	// Output: tf_my-config
}

func ExampleSetAwsMetricScrapeConfigOrigin() {
	cfg := &dash0.AwsMetricScrapeConfigDefinition{}
	dash0.SetAwsMetricScrapeConfigOrigin(cfg, "tf_my-config")
	fmt.Println(*cfg.Metadata.Labels.Dash0Comorigin)
	// Output: tf_my-config
}

// Prometheus rule helpers

func ExampleGetPrometheusRuleName() {
	rule := &dash0.PrometheusRules{
		Metadata: dash0.PrometheusRulesMetadata{Name: "my-rules"},
	}
	fmt.Println(dash0.GetPrometheusRuleName(rule))
	// Output: my-rules
}

func ExampleGetPrometheusRuleDataset() {
	rule := &dash0.PrometheusRules{
		Metadata: dash0.PrometheusRulesMetadata{
			Labels: map[string]string{"dash0.com/dataset": "production"},
		},
	}
	fmt.Println(dash0.GetPrometheusRuleDataset(rule))
	// Output: production
}

func ExampleSetPrometheusRuleDataset() {
	rule := &dash0.PrometheusRules{}
	dash0.SetPrometheusRuleDataset(rule, "production")
	fmt.Println(rule.Metadata.Labels["dash0.com/dataset"])
	// Output: production
}

// Perses dashboard helpers

func ExampleConvertPersesDashboardToDashboard() {
	perses := &dash0.PersesDashboard{
		APIVersion: "perses.dev/v1alpha1",
		Kind:       "PersesDashboard",
		Metadata:   dash0.PersesDashboardMetadata{Name: "my-perses-dashboard"},
		Spec: map[string]any{
			"display": map[string]any{"name": "Perses Dashboard"},
		},
	}
	dashboard := dash0.ConvertPersesDashboardToDashboard(perses)
	fmt.Println(dashboard.Metadata.Name)
	// Output: Perses Dashboard
}

func ExampleGetPersesDashboardFolderPath() {
	perses := &dash0.PersesDashboard{
		Metadata: dash0.PersesDashboardMetadata{
			Annotations: map[string]string{dash0.AnnotationFolderPath: "/team/sre"},
		},
	}
	fmt.Println(dash0.GetPersesDashboardFolderPath(perses))
	// Output: /team/sre
}

func ExampleSetPersesDashboardFolderPath() {
	perses := &dash0.PersesDashboard{}
	dash0.SetPersesDashboardFolderPath(perses, "/team/sre")
	fmt.Println(perses.Metadata.Annotations[dash0.AnnotationFolderPath])
	// Output: /team/sre
}

func ExampleGetPersesDashboardDataset() {
	perses := &dash0.PersesDashboard{
		Metadata: dash0.PersesDashboardMetadata{
			Labels: map[string]string{"dash0.com/dataset": "production"},
		},
	}
	fmt.Println(dash0.GetPersesDashboardDataset(perses))
	// Output: production
}

func ExampleSetPersesDashboardDataset() {
	perses := &dash0.PersesDashboard{}
	dash0.SetPersesDashboardDataset(perses, "production")
	fmt.Println(perses.Metadata.Labels["dash0.com/dataset"])
	// Output: production
}

// Recording rule helpers

func ExampleGetRecordingRuleName() {
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Name: "cpu-usage-rules"},
	}
	fmt.Println(dash0.GetRecordingRuleName(rule))
	// Output: cpu-usage-rules
}

func ExampleGetRecordingRuleID() {
	labels := map[string]string{"dash0.com/id": "rr-42"}
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Labels: &labels},
	}
	fmt.Println(dash0.GetRecordingRuleID(rule))
	// Output: rr-42
}

func ExampleGetRecordingRuleDataset() {
	labels := map[string]string{"dash0.com/dataset": "production"}
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Labels: &labels},
	}
	fmt.Println(dash0.GetRecordingRuleDataset(rule))
	// Output: production
}

func ExampleSetRecordingRuleDataset() {
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Name: "cpu-usage-rules"},
	}
	dash0.SetRecordingRuleDataset(rule, "production")
	fmt.Println((*rule.Metadata.Labels)["dash0.com/dataset"])
	// Output: production
}

func ExampleSetRecordingRuleID() {
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Name: "cpu-usage-rules"},
	}
	dash0.SetRecordingRuleID(rule, "rr-42")
	fmt.Println((*rule.Metadata.Labels)["dash0.com/id"])
	// Output: rr-42
}

func ExampleSetRecordingRuleIDIfAbsent() {
	labels := map[string]string{"dash0.com/id": "existing"}
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Labels: &labels},
	}
	dash0.SetRecordingRuleIDIfAbsent(rule, "new-id")
	fmt.Println((*rule.Metadata.Labels)["dash0.com/id"])
	// Output: existing
}

func ExampleStripRecordingRuleServerFields() {
	labels := map[string]string{
		"dash0.com/id":     "rr-42",
		"dash0.com/origin": "terraform",
	}
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Labels: &labels},
	}
	dash0.StripRecordingRuleServerFields(rule)
	_, hasID := (*rule.Metadata.Labels)["dash0.com/id"]
	fmt.Println(hasID)
	// Output: false
}

func ExampleClearRecordingRuleID() {
	labels := map[string]string{"dash0.com/id": "rr-42"}
	rule := &dash0.RecordingRule{
		Metadata: dash0.PrometheusRuleMetadata{Labels: &labels},
	}
	dash0.ClearRecordingRuleID(rule)
	fmt.Println(dash0.GetRecordingRuleID(rule) == "")
	// Output: true
}

// OAuthClient

func ExampleNewOAuthClient() {
	client, err := dash0.NewOAuthClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()
	fmt.Println(client != nil)
	// Output: true
}

func ExampleOAuthClient_AuthorizeURL() {
	client, err := dash0.NewOAuthClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
	)
	if err != nil {
		log.Fatal(err)
	}

	authorizeURL, err := client.AuthorizeURL(&dash0.AuthorizeURLParams{
		ResponseType:        dash0.OAuthResponseTypeCode,
		ClientID:            "my-client",
		RedirectURI:         "http://localhost:8080/callback",
		State:               "csrf-token",
		CodeChallenge:       "challenge",
		CodeChallengeMethod: dash0.OAuthCodeChallengeMethodS256,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(authorizeURL != "")
	// Output: true
}

func ExampleOAuthClient_RegisterClient() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"client_id":                 "generated-id",
			"client_name":               "My CLI",
			"registration_access_token": "reg_token",
		})
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	resp, err := client.RegisterClient(context.Background(), &dash0.OAuthClientRegistrationRequest{
		ClientName:   "My CLI",
		RedirectUris: []string{"http://localhost:8080/callback"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.ClientId)
	// Output: generated-id
}

func ExampleOAuthClient_ExchangeToken() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "dash0_at_example",
			"token_type":   "Bearer",
			"expires_in":   900,
		})
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	resp, err := client.ExchangeToken(context.Background(), &dash0.OAuthTokenRequest{
		GrantType:    dash0.OAuthGrantTypeAuthorizationCode,
		Code:         dash0.Ptr("auth-code"),
		RedirectUri:  dash0.Ptr("http://localhost:8080/callback"),
		CodeVerifier: dash0.Ptr("verifier"),
		ClientId:     dash0.Ptr("my-client"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.TokenType)
	// Output: Bearer
}

func ExampleOAuthClient_GetAuthorizationServerMetadata() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                   "https://auth.example.com",
			"authorization_endpoint":   "https://auth.example.com/oauth/authorize",
			"token_endpoint":           "https://auth.example.com/oauth/token",
			"response_types_supported": []string{"code"},
		})
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	metadata, err := client.GetAuthorizationServerMetadata(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(metadata.Issuer)
	// Output: https://auth.example.com
}

func ExampleOAuthClient_GetProtectedResourceMetadata() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"resource":              "https://api.example.com",
			"authorization_servers": []string{"https://auth.example.com"},
		})
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	metadata, err := client.GetProtectedResourceMetadata(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(metadata.Resource)
	// Output: https://api.example.com
}

func ExampleOAuthClient_RevokeToken() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	hint := dash0.OAuthTokenTypeRefreshToken
	err = client.RevokeToken(context.Background(), &dash0.OAuthRevocationRequest{
		Token:         "dash0_rt_to-revoke",
		TokenTypeHint: &hint,
	})
	fmt.Println(err == nil)
	// Output: true
}

func ExampleIsOAuthInvalidGrant() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":             "invalid_grant",
			"error_description": "refresh token revoked",
		})
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	_, err = client.ExchangeToken(context.Background(), &dash0.OAuthTokenRequest{
		GrantType:    dash0.OAuthGrantTypeRefreshToken,
		RefreshToken: dash0.Ptr("dash0_rt_revoked"),
		ClientId:     dash0.Ptr("my-client"),
	})
	fmt.Println(dash0.IsOAuthInvalidGrant(err))
	// Output: true
}

func ExampleIsOAuthTerminalError() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":             "invalid_client",
			"error_description": "client deleted server-side",
		})
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	_, err = client.ExchangeToken(context.Background(), &dash0.OAuthTokenRequest{
		GrantType:    dash0.OAuthGrantTypeRefreshToken,
		RefreshToken: dash0.Ptr("dash0_rt_orphaned"),
		ClientId:     dash0.Ptr("deleted-client"),
	})
	// IsOAuthTerminalError covers invalid_grant, invalid_client, and
	// unauthorized_client — any "the IdP will not accept this credential
	// again" signal that warrants a fresh interactive login.
	fmt.Println(dash0.IsOAuthTerminalError(err))
	// Output: true
}

func ExampleIsOAuthTokenError() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":             "invalid_grant",
			"error_description": "authorization code has expired",
		})
	}))
	defer server.Close()

	client, err := dash0.NewOAuthClient(dash0.WithApiUrl(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	_, err = client.ExchangeToken(context.Background(), &dash0.OAuthTokenRequest{
		GrantType: dash0.OAuthGrantTypeAuthorizationCode,
		Code:      dash0.Ptr("expired"),
		ClientId:  dash0.Ptr("my-client"),
	})
	fmt.Println(dash0.IsOAuthTokenError(err))
	// Output: true
}

// FormatDuration

func ExampleFormatDuration() {
	fmt.Println(dash0.FormatDuration(5 * 60e9))   // 5 minutes
	fmt.Println(dash0.FormatDuration(90e9))       // 1m30s
	fmt.Println(dash0.FormatDuration(2 * 3600e9)) // 2 hours
	// Output:
	// 5m
	// 1m30s
	// 2h
}

// Spam filter helpers

func ExampleGetSpamFilterName() {
	filter := &dash0.SpamFilter{
		Metadata: dash0.SpamFilterMetadata{Name: "Drop noisy health checks"},
	}
	fmt.Println(dash0.GetSpamFilterName(filter))
	// Output: Drop noisy health checks
}

func ExampleGetSpamFilterID() {
	filter := &dash0.SpamFilter{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comid: dash0.Ptr("sf-123")},
		},
	}
	fmt.Println(dash0.GetSpamFilterID(filter))
	// Output: sf-123
}

func ExampleGetSpamFilterDataset() {
	filter := &dash0.SpamFilter{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Println(dash0.GetSpamFilterDataset(filter))
	// Output: production
}

func ExampleSetSpamFilterDataset() {
	filter := &dash0.SpamFilter{}
	dash0.SetSpamFilterDataset(filter, "production")
	fmt.Println(*filter.Metadata.Labels.Dash0Comdataset)
	// Output: production
}

func ExampleSetSpamFilterID() {
	filter := &dash0.SpamFilter{}
	dash0.SetSpamFilterID(filter, "sf-456")
	fmt.Println(*filter.Metadata.Labels.Dash0Comid)
	// Output: sf-456
}

func ExampleSetSpamFilterIDIfAbsent() {
	filter := &dash0.SpamFilter{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comid: dash0.Ptr("existing")},
		},
	}
	// Does not overwrite an existing ID.
	dash0.SetSpamFilterIDIfAbsent(filter, "new-id")
	fmt.Println(*filter.Metadata.Labels.Dash0Comid)
	// Output: existing
}

func ExampleStripSpamFilterServerFields() {
	filter := &dash0.SpamFilter{
		Metadata: dash0.SpamFilterMetadata{
			Name:        "Drop noisy health checks",
			Annotations: &dash0.SpamFilterAnnotations{Dash0Comenabled: dash0.Ptr(dash0.False)},
			Labels: &dash0.SpamFilterLabels{
				Dash0Comid:     dash0.Ptr("sf-123"),
				Dash0Comorigin: dash0.Ptr("tf_health"),
			},
		},
	}
	dash0.StripSpamFilterServerFields(filter)
	// The ID is gone, while the origin and the disabled state stay.
	fmt.Println(filter.Metadata.Labels.Dash0Comid == nil, *filter.Metadata.Labels.Dash0Comorigin)
	fmt.Println(*filter.Metadata.Annotations.Dash0Comenabled)
	// Output:
	// true tf_health
	// false
}

func ExampleClearSpamFilterID() {
	filter := &dash0.SpamFilter{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comid: dash0.Ptr("sf-123")},
		},
	}
	dash0.ClearSpamFilterID(filter)
	fmt.Println(filter.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

func ExampleGetSpamFilterV1Alpha2Name() {
	filter := &dash0.SpamFilterV1Alpha2{
		Metadata: dash0.SpamFilterMetadata{Name: "Drop noisy health checks"},
	}
	fmt.Println(dash0.GetSpamFilterV1Alpha2Name(filter))
	// Output: Drop noisy health checks
}

func ExampleGetSpamFilterV1Alpha2ID() {
	filter := &dash0.SpamFilterV1Alpha2{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comid: dash0.Ptr("sf-123")},
		},
	}
	fmt.Println(dash0.GetSpamFilterV1Alpha2ID(filter))
	// Output: sf-123
}

func ExampleGetSpamFilterV1Alpha2Dataset() {
	filter := &dash0.SpamFilterV1Alpha2{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comdataset: dash0.Ptr("production")},
		},
	}
	fmt.Println(dash0.GetSpamFilterV1Alpha2Dataset(filter))
	// Output: production
}

func ExampleSetSpamFilterV1Alpha2Dataset() {
	filter := &dash0.SpamFilterV1Alpha2{}
	dash0.SetSpamFilterV1Alpha2Dataset(filter, "production")
	fmt.Println(*filter.Metadata.Labels.Dash0Comdataset)
	// Output: production
}

func ExampleSetSpamFilterV1Alpha2ID() {
	filter := &dash0.SpamFilterV1Alpha2{}
	dash0.SetSpamFilterV1Alpha2ID(filter, "sf-456")
	fmt.Println(*filter.Metadata.Labels.Dash0Comid)
	// Output: sf-456
}

func ExampleSetSpamFilterV1Alpha2IDIfAbsent() {
	filter := &dash0.SpamFilterV1Alpha2{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comid: dash0.Ptr("existing")},
		},
	}
	// Does not overwrite an existing ID.
	dash0.SetSpamFilterV1Alpha2IDIfAbsent(filter, "new-id")
	fmt.Println(*filter.Metadata.Labels.Dash0Comid)
	// Output: existing
}

func ExampleStripSpamFilterV1Alpha2ServerFields() {
	filter := &dash0.SpamFilterV1Alpha2{
		Metadata: dash0.SpamFilterMetadata{
			Name:        "Drop noisy health checks",
			Annotations: &dash0.SpamFilterAnnotations{Dash0Comenabled: dash0.Ptr(dash0.False)},
			Labels: &dash0.SpamFilterLabels{
				Dash0Comid:      dash0.Ptr("sf-123"),
				Dash0Comdataset: dash0.Ptr("production"),
			},
		},
	}
	dash0.StripSpamFilterV1Alpha2ServerFields(filter)
	// The ID is gone, while the dataset and the disabled state stay.
	fmt.Println(filter.Metadata.Labels.Dash0Comid == nil, *filter.Metadata.Labels.Dash0Comdataset, *filter.Metadata.Annotations.Dash0Comenabled)
	// Output: true production false
}

func ExampleClearSpamFilterV1Alpha2ID() {
	filter := &dash0.SpamFilterV1Alpha2{
		Metadata: dash0.SpamFilterMetadata{
			Labels: &dash0.SpamFilterLabels{Dash0Comid: dash0.Ptr("sf-123")},
		},
	}
	dash0.ClearSpamFilterV1Alpha2ID(filter)
	fmt.Println(filter.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

// Spam filters

// spamFilterListBody is a list response that holds one filter of each apiVersion.
const spamFilterListBody = `{"spamFilters": [
	{"apiVersion": "v1alpha1", "kind": "Dash0SpamFilter", "metadata": {"name": "Drop debug logs"}, "spec": {"contexts": ["log"], "filter": []}},
	{"apiVersion": "v1alpha2", "kind": "Dash0SpamFilter", "metadata": {"name": "Drop health checks"}, "spec": {"context": "span", "filter": []}}
]}`

func ExampleClient_ListSpamFilterObjects() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(spamFilterListBody))
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	filters, err := client.ListSpamFilterObjects(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, obj := range filters {
		switch filter := obj.(type) {
		case *dash0.SpamFilter:
			fmt.Println(dash0.GetSpamFilterName(filter), filter.Spec.Contexts)
		case *dash0.SpamFilterV1Alpha2:
			fmt.Println(dash0.GetSpamFilterV1Alpha2Name(filter), filter.Spec.Context)
		}
	}
	// Output:
	// Drop debug logs [log]
	// Drop health checks span
}

func ExampleClient_GetSpamFilter() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"apiVersion": "v1alpha2", "kind": "Dash0SpamFilter", "metadata": {"name": "Drop health checks"}, "spec": {"context": "span", "filter": []}}`))
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// The server returns the filter in the apiVersion it was stored in.
	obj, err := client.GetSpamFilter(context.Background(), "tf_health", nil)
	if err != nil {
		log.Fatal(err)
	}
	switch filter := obj.(type) {
	case *dash0.SpamFilter:
		fmt.Println("v1alpha1 contexts:", filter.Spec.Contexts)
	case *dash0.SpamFilterV1Alpha2:
		fmt.Println("v1alpha2 context:", filter.Spec.Context)
	}
	// Output: v1alpha2 context: span
}

func ExampleClient_CreateSpamFilterV1Alpha2() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var filter dash0.SpamFilterV1Alpha2
		_ = json.NewDecoder(r.Body).Decode(&filter)
		dash0.SetSpamFilterV1Alpha2ID(&filter, "sf-123")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(filter)
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	var route dash0.AttributeFilter_Value
	if err := route.FromAttributeFilterStringValue("/healthz"); err != nil {
		log.Fatal(err)
	}
	filter := &dash0.SpamFilterV1Alpha2{
		ApiVersion: dash0.V1alpha2,
		Kind:       dash0.SpamFilterDefinitionV1Alpha2KindDash0SpamFilter,
		Metadata:   dash0.SpamFilterMetadata{Name: "Drop health checks"},
		Spec: dash0.SpamFilterSpecV1Alpha2{
			Context: "span",
			Filter:  dash0.FilterCriteria{{Key: "http.route", Operator: "is", Value: &route}},
		},
	}
	created, err := client.CreateSpamFilterV1Alpha2(context.Background(), filter, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetSpamFilterV1Alpha2ID(created), created.Spec.Context)
	// Output: sf-123 span
}

func ExampleClient_UpdateSpamFilterV1Alpha2() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"apiVersion": "v1alpha2",
				"kind": "Dash0SpamFilter",
				"metadata": {
					"name": "Drop health checks",
					"labels": {"dash0.com/id": "sf-123", "dash0.com/origin": "tf_health", "dash0.com/source": "terraform"}
				},
				"spec": {"context": "span", "filter": []}
			}`))
			return
		}
		var filter dash0.SpamFilterV1Alpha2
		_ = json.NewDecoder(r.Body).Decode(&filter)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(filter)
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	obj, err := client.GetSpamFilter(context.Background(), "tf_health", nil)
	if err != nil {
		log.Fatal(err)
	}
	filter, ok := obj.(*dash0.SpamFilterV1Alpha2)
	if !ok {
		log.Fatalf("expected a v1alpha2 filter, got %T", obj)
	}

	// Strip clears the origin and the ID, so the update addresses the filter by the origin it was read with.
	dash0.StripSpamFilterV1Alpha2ServerFields(filter)
	filter.Metadata.Annotations = &dash0.SpamFilterAnnotations{Dash0Comenabled: dash0.Ptr(dash0.False)}
	updated, err := client.UpdateSpamFilterV1Alpha2(context.Background(), "tf_health", filter, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetSpamFilterV1Alpha2Name(updated), *updated.Metadata.Annotations.Dash0Comenabled)
	// Output: Drop health checks false
}

// Notification channel helpers

func ExampleGetNotificationChannelName() {
	channel := &dash0.NotificationChannelDefinition{
		Metadata: dash0.NotificationChannelMetadata{Name: "Slack Alerts"},
	}
	fmt.Println(dash0.GetNotificationChannelName(channel))
	// Output: Slack Alerts
}

func ExampleGetNotificationChannelOrigin() {
	channel := &dash0.NotificationChannelDefinition{
		Metadata: dash0.NotificationChannelMetadata{
			Labels: &dash0.NotificationChannelLabels{Dash0Comorigin: dash0.Ptr("terraform")},
		},
	}
	fmt.Println(dash0.GetNotificationChannelOrigin(channel))
	// Output: terraform
}

func ExampleSetNotificationChannelOrigin() {
	channel := &dash0.NotificationChannelDefinition{
		Metadata: dash0.NotificationChannelMetadata{Name: "Slack Alerts"},
	}
	dash0.SetNotificationChannelOrigin(channel, "terraform")
	fmt.Println(*channel.Metadata.Labels.Dash0Comorigin)
	// Output: terraform
}

func ExampleStripNotificationChannelServerFields() {
	channel := &dash0.NotificationChannelDefinition{
		Metadata: dash0.NotificationChannelMetadata{Name: "Slack Alerts"},
	}
	dash0.SetNotificationChannelID(channel, "nc-123")
	dash0.StripNotificationChannelServerFields(channel)
	fmt.Println(channel.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

func ExampleClearNotificationChannelID() {
	channel := &dash0.NotificationChannelDefinition{
		Metadata: dash0.NotificationChannelMetadata{Name: "Slack Alerts"},
	}
	dash0.SetNotificationChannelID(channel, "nc-123")
	dash0.ClearNotificationChannelID(channel)
	fmt.Println(channel.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

// Deep links

func ExampleAppBaseURL() {
	fmt.Println(dash0.AppBaseURL("https://api.eu-west-1.aws.dash0.com"))
	// Output: https://app.dash0.com
}

func ExampleDeeplinkURL() {
	fmt.Println(dash0.DeeplinkURL("https://api.us-west-2.aws.dash0.com", dash0.DeeplinkAssetTypeDashboard, "abc-123", dash0.Ptr("production")))
	// Output: https://app.dash0.com/goto/dashboards?dashboard_id=abc-123&dataset=production
}

func ExampleViewDeeplinkURL() {
	fmt.Println(dash0.ViewDeeplinkURL("https://api.us-west-2.aws.dash0.com", dash0.ViewTypeSpans, "view-7", dash0.Ptr("production")))
	// Output: https://app.dash0.com/goto/traces/explorer?dataset=production&view_id=view-7
}

func ExampleFailedChecksExplorerURL() {
	filters := []dash0.DeeplinkFilter{{Key: "priority", Operator: "is", Value: "p1"}}
	fmt.Println(dash0.FailedChecksExplorerURL("https://api.us-west-2.aws.dash0.com", filters, "now-1h", "now", dash0.Ptr("production")))
	// Output: https://app.dash0.com/goto/alerting/failed-checks?dataset=production&filter=%5B%7B%22key%22%3A%22priority%22%2C%22operator%22%3A%22is%22%2C%22value%22%3A%22p1%22%7D%5D&from=now-1h&to=now
}

// Failed checks

func ExampleClient_GetFailedChecks() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	resp, err := client.GetFailedChecks(context.Background(), &dash0.GetFailedChecksRequest{
		TimeRange:  dash0.TimeReferenceRange{From: dash0.TimeReferenceFromString("now-1h"), To: dash0.TimeReferenceFromString("now")},
		Pagination: &dash0.CursorPagination{Limit: dash0.Int64(50)},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, issue := range resp.Issues {
		fmt.Println(issue.Id, issue.InstanceStatus, issue.CheckRule.Name)
	}
}

func ExampleClient_GetFailedChecksIter() {
	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	iter := client.GetFailedChecksIter(context.Background(), &dash0.GetFailedChecksRequest{
		TimeRange:  dash0.TimeReferenceRange{From: dash0.TimeReferenceFromString("now-1h"), To: dash0.TimeReferenceFromString("now")},
		Pagination: &dash0.CursorPagination{Limit: dash0.Int64(100)},
	})
	for iter.Next() {
		issue := iter.Current()
		fmt.Println(issue.Id, issue.InstanceStatus)
	}
	if err := iter.Err(); err != nil {
		log.Fatal(err)
	}
}

// PKCE and OAuth state helpers

func ExampleGeneratePKCEPair() {
	pair, err := dash0.GeneratePKCEPair()
	if err != nil {
		log.Fatal(err)
	}
	// The verifier is base64url(32 random bytes) without padding — 43 chars.
	// The S256 challenge is base64url(SHA-256(verifier)) — also 43 chars.
	fmt.Println(len(pair.Verifier), len(pair.Challenge))
	// Output: 43 43
}

func ExampleGenerateOAuthState() {
	state, err := dash0.GenerateOAuthState()
	if err != nil {
		log.Fatal(err)
	}
	// base64url(32 random bytes) without padding — 43 chars.
	fmt.Println(len(state))
	// Output: 43
}

// Teams

func ExampleGetTeamName() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Metadata: dash0.TeamMetadata{Name: "backend-team"},
	}
	fmt.Println(dash0.GetTeamName(team))
	// Output: backend-team
}

func ExampleGetTeamDisplayName() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Spec: dash0.TeamSpec{Display: dash0.TeamDisplay{Name: "Backend Team"}},
	}
	fmt.Println(dash0.GetTeamDisplayName(team))
	// Output: Backend Team
}

func ExampleGetTeamID() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Metadata: dash0.TeamMetadata{
			Labels: &dash0.TeamLabels{Dash0Comid: dash0.Ptr("00000000-0000-0000-0000-000000000001")},
		},
	}
	fmt.Println(dash0.GetTeamID(team))
	// Output: 00000000-0000-0000-0000-000000000001
}

func ExampleGetTeamOrigin() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Metadata: dash0.TeamMetadata{
			Labels: &dash0.TeamLabels{Dash0Comorigin: dash0.Ptr("tf_backend")},
		},
	}
	fmt.Println(dash0.GetTeamOrigin(team))
	// Output: tf_backend
}

func ExampleSetTeamID() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Metadata: dash0.TeamMetadata{Name: "backend-team"},
	}
	dash0.SetTeamID(team, "00000000-0000-0000-0000-000000000001")
	fmt.Println(*team.Metadata.Labels.Dash0Comid)
	// Output: 00000000-0000-0000-0000-000000000001
}

func ExampleSetTeamIDIfAbsent() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Metadata: dash0.TeamMetadata{
			Labels: &dash0.TeamLabels{Dash0Comid: dash0.Ptr("existing")},
		},
	}
	// Does not overwrite an existing ID.
	dash0.SetTeamIDIfAbsent(team, "new-id")
	fmt.Println(*team.Metadata.Labels.Dash0Comid)
	// Output: existing
}

func ExampleClearTeamID() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Metadata: dash0.TeamMetadata{
			Labels: &dash0.TeamLabels{Dash0Comid: dash0.Ptr("00000000-0000-0000-0000-000000000001")},
		},
	}
	dash0.ClearTeamID(team)
	fmt.Println(team.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

func ExampleStripTeamServerFields() {
	team := &dash0.TeamDefinitionV1Alpha1{
		Metadata: dash0.TeamMetadata{
			Name: "backend-team",
			Labels: &dash0.TeamLabels{
				Dash0Comid:     dash0.Ptr("00000000-0000-0000-0000-000000000001"),
				Dash0Comorigin: dash0.Ptr("00000000-0000-0000-0000-000000000001"),
			},
		},
	}
	dash0.StripTeamServerFields(team)
	// dash0.com/origin is preserved because it is client-settable on create
	// and immutable after; IaC callers rely on it for PUT-by-origin idempotency.
	fmt.Println(team.Metadata.Labels.Dash0Comid == nil)
	fmt.Println(*team.Metadata.Labels.Dash0Comorigin)
	fmt.Println(team.Metadata.Name)
	// Output:
	// true
	// 00000000-0000-0000-0000-000000000001
	// backend-team
}

// ExampleClient_ResolveMemberIDsToEmails demonstrates the read-path
// helper that translates the internal member IDs echoed by the server
// back to email addresses for display. IDs that do not resolve to an
// email are passed through as-is.
func ExampleClient_ResolveMemberIDsToEmails() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		members := []dash0.MemberDefinition{
			{
				Metadata: dash0.MemberMetadata{
					Name:   "alice",
					Labels: &dash0.MemberLabels{Dash0Comid: dash0.Ptr("00000000-0000-0000-0000-0000000000A1")},
				},
				Spec: dash0.MemberSpec{Display: dash0.MemberDisplay{Email: dash0.Ptr("alice@example.com")}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(members)
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	ids := []string{"00000000-0000-0000-0000-0000000000A1", "user_orphaned"}
	emails, err := client.ResolveMemberIDsToEmails(context.Background(), ids)
	if err != nil {
		log.Fatal(err)
	}
	for _, email := range emails {
		fmt.Println(email)
	}
	// Output:
	// alice@example.com
	// user_orphaned
}

// Auth token providers

func ExampleStaticAuthTokenProvider() {
	provider := dash0.StaticAuthTokenProvider("auth_yourtoken")

	authToken, err := provider.AuthToken(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(authToken)
	// Output: auth_yourtoken
}

func ExampleWithAuthTokenProvider() {
	// A provider is consulted before every request, so a short-lived credential
	// can be renewed while the client is in use. Use this instead of
	// dash0.WithAuthToken whenever an operation may outlive its access token,
	// for example a long telemetry export driven by an OAuth login.
	provider := dash0.StaticAuthTokenProvider("dash0_at_yourtoken")

	client, err := dash0.NewClient(
		dash0.WithApiUrl("https://api.eu-west-1.aws.dash0.com"),
		dash0.WithAuthTokenProvider(provider),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	fmt.Println(client != nil)
	// Output: true
}

// Dataset helpers

func ExampleGetDatasetID() {
	dataset := &dash0.DatasetDefinition{
		Metadata: dash0.DatasetMetadata{Labels: &dash0.DatasetLabels{Dash0Comid: dash0.String("staging")}},
	}
	fmt.Println(dash0.GetDatasetID(dataset))
	// Output: staging
}

func ExampleSetDatasetID() {
	dataset := &dash0.DatasetDefinition{Metadata: dash0.DatasetMetadata{Name: "Staging"}}
	dash0.SetDatasetID(dataset, "staging")
	fmt.Println(dash0.GetDatasetID(dataset))
	// Output: staging
}

func ExampleGetDatasetName() {
	dataset := &dash0.DatasetDefinition{Metadata: dash0.DatasetMetadata{Name: "Staging"}}
	fmt.Println(dash0.GetDatasetName(dataset))
	// Output: Staging
}

func ExampleSetDatasetIDIfAbsent() {
	dataset := &dash0.DatasetDefinition{}
	dash0.SetDatasetIDIfAbsent(dataset, "staging")
	dash0.SetDatasetIDIfAbsent(dataset, "other")
	fmt.Println(dash0.GetDatasetID(dataset))
	// Output: staging
}

func ExampleClearDatasetID() {
	dataset := &dash0.DatasetDefinition{
		Metadata: dash0.DatasetMetadata{Labels: &dash0.DatasetLabels{Dash0Comid: dash0.String("staging")}},
	}
	dash0.ClearDatasetID(dataset)
	fmt.Println(dash0.GetDatasetID(dataset) == "")
	// Output: true
}

func ExampleStripDatasetServerFields() {
	dataset := &dash0.DatasetDefinition{
		Metadata: dash0.DatasetMetadata{
			Labels: &dash0.DatasetLabels{Dash0Comid: dash0.String("staging"), Dash0Comversion: dash0.Ptr("3")},
		},
	}
	dash0.StripDatasetServerFields(dataset)
	fmt.Println(dash0.GetDatasetID(dataset), dataset.Metadata.Labels.Dash0Comversion == nil)
	// Output: staging true
}

// Auth token helpers

func ExampleAuthTokenResponseSpec_Format() {
	token := &dash0.AuthTokenResponseDefinition{
		Metadata: dash0.AuthTokenMetadata{Name: "ci"},
		Spec:     dash0.AuthTokenResponseSpec{Token: dash0.Ptr("auth_secret")},
	}
	fmt.Printf("%v\n", token.Spec)
	fmt.Println(strings.Contains(fmt.Sprintf("%v %+v %#v", token, &token.Spec, token), "auth_secret"))
	// Output:
	// {<nil> <nil> <nil> <nil> <nil> [REDACTED]}
	// false
}

func ExampleAuthTokenResponseSpec_LogValue() {
	spec := dash0.AuthTokenResponseSpec{Token: dash0.Ptr("auth_secret")}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
	logger.Info("created", "spec", spec)
	// Output: level=INFO msg=created spec.token=[REDACTED]
}

func ExampleConvertAuthTokenResponseToDefinition() {
	response := &dash0.AuthTokenResponseDefinition{
		ApiVersion: "dash0.com/v1alpha1",
		Metadata:   dash0.AuthTokenMetadata{Name: "ci"},
		Spec:       dash0.AuthTokenResponseSpec{Token: dash0.Ptr("auth_secret")},
	}
	request := dash0.ConvertAuthTokenResponseToDefinition(response)
	body, _ := json.Marshal(request)
	fmt.Println(strings.Contains(string(body), "auth_secret"), request.Metadata.Name)
	// Output: false ci
}

func ExampleGetAuthTokenID() {
	request := &dash0.AuthTokenDefinition{}
	dash0.SetAuthTokenID(request, "0b9a6a52-1c7c-4a43-9b0e-5d5a8d6f6e11")
	response := &dash0.AuthTokenResponseDefinition{Metadata: request.Metadata}
	fmt.Println(dash0.GetAuthTokenID(response))
	// Output: 0b9a6a52-1c7c-4a43-9b0e-5d5a8d6f6e11
}

func ExampleGetAuthTokenName() {
	token := &dash0.AuthTokenResponseDefinition{Metadata: dash0.AuthTokenMetadata{Name: "ci"}}
	fmt.Println(dash0.GetAuthTokenName(token))
	// Output: ci
}

func ExampleSetAuthTokenIDIfAbsent() {
	token := &dash0.AuthTokenDefinition{}
	dash0.SetAuthTokenIDIfAbsent(token, "0b9a6a52-1c7c-4a43-9b0e-5d5a8d6f6e11")
	dash0.SetAuthTokenIDIfAbsent(token, "7f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f")
	fmt.Println(token.Metadata.Labels.Dash0Comid)
	// Output: 0b9a6a52-1c7c-4a43-9b0e-5d5a8d6f6e11
}

func ExampleClearAuthTokenID() {
	token := &dash0.AuthTokenDefinition{}
	dash0.SetAuthTokenID(token, "0b9a6a52-1c7c-4a43-9b0e-5d5a8d6f6e11")
	dash0.ClearAuthTokenID(token)
	fmt.Println(token.Metadata.Labels.Dash0Comid == nil)
	// Output: true
}

func ExampleStripAuthTokenServerFields() {
	token := &dash0.AuthTokenDefinition{
		Metadata: dash0.AuthTokenMetadata{Labels: &dash0.AuthTokenLabels{Dash0Comorigin: dash0.Ptr("ci"), Dash0Comsource: dash0.Ptr(dash0.Api)}},
	}
	dash0.StripAuthTokenServerFields(token)
	fmt.Println(*token.Metadata.Labels.Dash0Comorigin, token.Metadata.Labels.Dash0Comsource == nil)
	// Output: ci true
}

// Agent0 Custom Skills

func ExampleClient_UpdateCustomSkill() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var skill dash0.SkillDefinition
		_ = json.NewDecoder(r.Body).Decode(&skill)
		skill.Metadata.Name = dash0.Ptr("incident-response")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(skill)
	}))
	defer server.Close()

	client, err := dash0.NewClient(
		dash0.WithApiUrl(server.URL),
		dash0.WithAuthToken("auth_yourtoken"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	skill := &dash0.SkillDefinition{
		Kind: dash0.Dash0Skill,
		Spec: dash0.SkillSpec{
			Files: []dash0.SkillFile{{
				RelativePath: "SKILL.md",
				Content:      "---\nname: incident-response\ndescription: Triage an incident.\n---\n",
			}},
			Permissions: &[]dash0.SkillPermission{
				{Role: dash0.Ptr("basic_member"), Actions: []dash0.CustomSkillAction{dash0.CustomSkillRead}},
			},
		},
	}
	updated, err := client.UpdateCustomSkill(context.Background(), "tf_incident-response", skill)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetCustomSkillName(updated))
	// Output: incident-response
}

func ExampleStripCustomSkillServerFields() {
	skill := &dash0.SkillDefinition{
		Metadata: dash0.SkillMetadata{
			Name:   dash0.Ptr("incident-response"),
			Labels: &dash0.SkillLabels{Dash0Comorigin: dash0.Ptr("tf_incident-response"), Dash0Comversion: dash0.Ptr("3")},
		},
		Spec: dash0.SkillSpec{
			Permissions: &[]dash0.SkillPermission{
				{Role: dash0.Ptr("admin"), Actions: []dash0.CustomSkillAction{dash0.CustomSkillRead, dash0.CustomSkillDelete}},
				{Role: dash0.Ptr("basic_member"), Actions: []dash0.CustomSkillAction{dash0.CustomSkillRead}},
			},
		},
	}
	dash0.StripCustomSkillServerFields(skill)
	fmt.Println(dash0.GetCustomSkillOrigin(skill), skill.Metadata.Labels.Dash0Comversion == nil, len(*skill.Spec.Permissions))
	// Output: tf_incident-response true 1
}

func ExampleGetCustomSkillID() {
	skill := &dash0.SkillDefinition{}
	dash0.SetCustomSkillID(skill, "skill_01")
	fmt.Println(dash0.GetCustomSkillID(skill))
	// Output: skill_01
}

func ExampleSetCustomSkillID() {
	skill := &dash0.SkillDefinition{}
	dash0.SetCustomSkillID(skill, "skill_01")
	dash0.SetCustomSkillID(skill, "skill_02")
	fmt.Println(dash0.GetCustomSkillID(skill))
	// Output: skill_02
}

func ExampleGetCustomSkillName() {
	skill := &dash0.SkillDefinition{Metadata: dash0.SkillMetadata{Name: dash0.Ptr("incident-response")}}
	fmt.Println(dash0.GetCustomSkillName(skill))
	// Output: incident-response
}

func ExampleSetCustomSkillIDIfAbsent() {
	skill := &dash0.SkillDefinition{}
	dash0.SetCustomSkillIDIfAbsent(skill, "skill_01")
	dash0.SetCustomSkillIDIfAbsent(skill, "skill_02")
	fmt.Println(dash0.GetCustomSkillID(skill))
	// Output: skill_01
}

func ExampleClearCustomSkillID() {
	skill := &dash0.SkillDefinition{}
	dash0.SetCustomSkillID(skill, "skill_01")
	dash0.ClearCustomSkillID(skill)
	fmt.Println(dash0.GetCustomSkillID(skill) == "")
	// Output: true
}

func ExampleSetCustomSkillOrigin() {
	skill := &dash0.SkillDefinition{}
	dash0.SetCustomSkillOrigin(skill, "tf_incident-response")
	fmt.Println(dash0.GetCustomSkillOrigin(skill))
	// Output: tf_incident-response
}

func ExampleGetCustomSkillOrigin() {
	skill := &dash0.SkillDefinition{}
	fmt.Printf("%q\n", dash0.GetCustomSkillOrigin(skill))
	dash0.SetCustomSkillOrigin(skill, "tf_incident-response")
	fmt.Println(dash0.GetCustomSkillOrigin(skill))
	// Output:
	// ""
	// tf_incident-response
}

// AssetMetadata

func ExampleAssetMetadata() {
	assets := []dash0.AssetMetadata{
		&dash0.SloDefinition{Metadata: dash0.SloMetadata{Labels: &dash0.SloLabels{Dash0Comorigin: dash0.Ptr("checkout-latency")}}},
		&dash0.PrometheusAlertRule{Id: dash0.Ptr("high-error-rate")},
	}
	for _, asset := range assets {
		// Address the asset by its origin when the API upserts by origin and the document has one.
		byOrigin, _ := asset.UpsertKeys()
		if byOrigin && asset.GetOrigin() != "" {
			fmt.Println("origin:", asset.GetOrigin())
		} else {
			fmt.Println("id:", asset.GetID())
		}
	}
	// Output:
	// origin: checkout-latency
	// id: high-error-rate
}

// Darkplane repository settings

const darkplaneRepositoryExampleBody = `{"kind":"DarkplaneRepository","metadata":{"name":"acme/api","labels":{"dash0.com/id":"repo-123"},"annotations":{}},"spec":{"provider":"github","account":"acme","name":"api","botMode":"auto_approve","openPullRequests":3,"timeToMergeP50Seconds":5400,"autoApprovalRate":0.4}}`

const darkplaneRepositorySettingsExampleBody = `{"kind":"DarkplaneRepositorySettings","metadata":{"name":"acme/api","labels":{"dash0.com/id":"repo-123","dash0.com/version":"2"},"annotations":{}},"spec":{"botMode":"auto_approve","triggerMode":"auto","waitForChecks":true,"softThreshold":75,"softRiskCriteria":[],"protectedPaths":["deploy/**"],"fastTrackReverts":false,"pathRules":[],"reviewer":{"automergeAcceptedVerdicts":["approve"],"commentRequests":true,"enabled":false,"requireForAutomerge":false,"settleDelaySeconds":120,"skipAfterHumanReview":true,"triggerMode":"ready"}},"usesDefaultCriteria":true}`

func newDarkplaneExampleClient(handler http.HandlerFunc) (dash0.Client, func()) {
	server := httptest.NewServer(handler)
	client, err := dash0.NewClient(dash0.WithApiUrl(server.URL), dash0.WithAuthToken("auth_yourtoken"))
	if err != nil {
		log.Fatal(err)
	}
	return client, func() {
		_ = client.Close(context.Background())
		server.Close()
	}
}

func serveDarkplaneRepositories(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"items":[` + darkplaneRepositoryExampleBody + `],"cursors":{}}`))
}

func serveDarkplaneRepositorySettings(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(darkplaneRepositorySettingsExampleBody))
}

func ExampleClient_ListDarkplaneRepositories() {
	client, done := newDarkplaneExampleClient(serveDarkplaneRepositories)
	defer done()

	repositories, err := client.ListDarkplaneRepositories(context.Background(), "acme/")
	if err != nil {
		log.Fatal(err)
	}
	for i := range repositories {
		fmt.Println(dash0.GetDarkplaneRepositorySlug(&repositories[i]), repositories[i].Spec.BotMode)
	}
	// Output: acme/api auto_approve
}

func ExampleClient_FindDarkplaneRepository() {
	client, done := newDarkplaneExampleClient(serveDarkplaneRepositories)
	defer done()

	repository, err := client.FindDarkplaneRepository(context.Background(), "acme/api")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dash0.GetDarkplaneRepositoryID(repository))

	_, err = client.FindDarkplaneRepository(context.Background(), "acme/web")
	fmt.Println(dash0.IsNotFound(err))
	// Output:
	// repo-123
	// true
}

func ExampleClient_GetDarkplaneRepositorySettings() {
	client, done := newDarkplaneExampleClient(serveDarkplaneRepositorySettings)
	defer done()

	settings, err := client.GetDarkplaneRepositorySettings(context.Background(), "repo-123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(settings.Spec.BotMode, settings.Spec.SoftThreshold, settings.Spec.ProtectedPaths)
	// Output: auto_approve 75 [deploy/**]
}

func ExampleClient_UpdateDarkplaneRepositorySettings() {
	client, done := newDarkplaneExampleClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			var request dash0.RepositorySettingsRequest
			_ = json.NewDecoder(r.Body).Decode(&request)
			fmt.Println("sent version", *request.Metadata.Labels.Dash0Comversion)
		}
		serveDarkplaneRepositorySettings(w, r)
	})
	defer done()

	settings, err := client.GetDarkplaneRepositorySettings(context.Background(), "repo-123")
	if err != nil {
		log.Fatal(err)
	}
	settings.Spec.SoftThreshold = 80
	// The version label from the GET makes the server reject the write if someone saved in between.
	if _, err := client.UpdateDarkplaneRepositorySettings(context.Background(), "repo-123", settings); err != nil {
		if dash0.IsForbidden(err) {
			log.Fatal("the token cannot change repository settings")
		}
		log.Fatal(err)
	}
	// Output: sent version 2
}

func ExampleClient_ListDarkplaneRepositorySettingsVersions() {
	client, done := newDarkplaneExampleClient(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"versions":[` + darkplaneRepositorySettingsExampleBody + `]}`))
	})
	defer done()

	versions, err := client.ListDarkplaneRepositorySettingsVersions(context.Background(), "repo-123")
	if err != nil {
		log.Fatal(err)
	}
	for i := range versions {
		fmt.Println(dash0.GetDarkplaneRepositorySettingsVersion(&versions[i]))
	}
	// Output: 2
}

func ExampleGetDarkplaneRepositorySlug() {
	var repository dash0.RepositoryDefinition
	_ = json.Unmarshal([]byte(darkplaneRepositoryExampleBody), &repository)
	fmt.Println(dash0.GetDarkplaneRepositorySlug(&repository))
	// Output: acme/api
}

func ExampleGetDarkplaneRepositoryID() {
	var repository dash0.RepositoryDefinition
	_ = json.Unmarshal([]byte(darkplaneRepositoryExampleBody), &repository)
	fmt.Println(dash0.GetDarkplaneRepositoryID(&repository))
	// Output: repo-123
}

func ExampleGetDarkplaneRepositorySettingsID() {
	var settings dash0.RepositorySettingsDefinition
	_ = json.Unmarshal([]byte(darkplaneRepositorySettingsExampleBody), &settings)
	fmt.Println(dash0.GetDarkplaneRepositorySettingsID(&settings))
	// Output: repo-123
}

func ExampleGetDarkplaneRepositorySettingsVersion() {
	var settings dash0.RepositorySettingsDefinition
	_ = json.Unmarshal([]byte(darkplaneRepositorySettingsExampleBody), &settings)
	fmt.Println(dash0.GetDarkplaneRepositorySettingsVersion(&settings))
	// Output: 2
}

func ExampleAlignDatasetPermissionLevels() {
	desired := &dash0.DatasetDefinition{Spec: dash0.DatasetSpec{Permissions: &[]dash0.DatasetGrant{
		{Role: dash0.Ptr("basic_member"), Actions: []dash0.DatasetGrantAction{dash0.DatasetGrantActionDatasetRead, dash0.DatasetGrantActionDatasetWrite}},
	}}}
	// GET returns the edit bundle the server stored for [dataset:read, dataset:write].
	actual := &dash0.DatasetDefinition{Spec: dash0.DatasetSpec{Permissions: &[]dash0.DatasetGrant{
		{Role: dash0.Ptr("basic_member"), Actions: []dash0.DatasetGrantAction{
			dash0.DatasetGrantActionDatasetRead,
			dash0.DatasetGrantAction(dash0.DatasetCreateSyntheticCheck),
			dash0.DatasetGrantAction(dash0.DatasetCreateCheckRule),
			dash0.DatasetGrantAction(dash0.DatasetCreateRecordingRuleGroup),
			dash0.DatasetGrantAction(dash0.DatasetCreateSLO),
			dash0.DatasetGrantAction(dash0.DatasetManagePlatformVariablesAndSecrets),
		}},
	}}}

	dash0.AlignDatasetPermissionLevels(desired, actual)
	fmt.Println((*actual.Spec.Permissions)[0].Actions)
	// Output: [dataset:read dataset:write]
}
