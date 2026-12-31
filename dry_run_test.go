package dash0

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/ptrace"
)

const dryRunTestIntegrationID = "6f1c2a1e-8a43-4c1b-9a59-2a1f6e0d7c11"

type recordedRequest struct {
	method string
	path   string
	dryRun string
}

func newDryRunTestClient(t *testing.T) (Client, func() []recordedRequest) {
	t.Helper()
	var mu sync.Mutex
	var requests []recordedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, recordedRequest{method: r.Method, path: r.URL.Path, dryRun: r.URL.Query().Get("dryRun")})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/api/spans":
			_, _ = w.Write([]byte(`{"resourceSpans":[]}`))
		default:
			_, _ = w.Write([]byte(`{"name":"rule"}`))
		}
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(WithApiUrl(server.URL), WithAuthToken("auth_test123"), WithMaxRetries(0))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	return client, func() []recordedRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]recordedRequest(nil), requests...)
	}
}

func TestWithDryRun_SupportedWritesSendDryRun(t *testing.T) {
	writes := map[string]func(ctx context.Context, c Client) error{
		"UpdateCheckRule": func(ctx context.Context, c Client) error {
			_, err := c.UpdateCheckRule(ctx, "a", &PrometheusAlertRule{Name: "rule"}, nil)
			return err
		},
		"DeleteCheckRule": func(ctx context.Context, c Client) error { return c.DeleteCheckRule(ctx, "a", nil) },
		"UpdateDashboard": func(ctx context.Context, c Client) error {
			_, err := c.UpdateDashboard(ctx, "a", &DashboardDefinition{}, nil)
			return err
		},
		"DeleteDashboard": func(ctx context.Context, c Client) error { return c.DeleteDashboard(ctx, "a", nil) },
		"UpdateView": func(ctx context.Context, c Client) error {
			_, err := c.UpdateView(ctx, "a", &ViewDefinition{}, nil)
			return err
		},
		"DeleteView": func(ctx context.Context, c Client) error { return c.DeleteView(ctx, "a", nil) },
		"UpdateSyntheticCheck": func(ctx context.Context, c Client) error {
			_, err := c.UpdateSyntheticCheck(ctx, "a", &SyntheticCheckDefinition{}, nil)
			return err
		},
		"DeleteSyntheticCheck": func(ctx context.Context, c Client) error { return c.DeleteSyntheticCheck(ctx, "a", nil) },
		"UpdateNotificationChannel": func(ctx context.Context, c Client) error {
			_, err := c.UpdateNotificationChannel(ctx, "a", &NotificationChannelDefinition{})
			return err
		},
		"DeleteNotificationChannel": func(ctx context.Context, c Client) error { return c.DeleteNotificationChannel(ctx, "a") },
		"UpdateSignalToMetrics": func(ctx context.Context, c Client) error {
			_, err := c.UpdateSignalToMetrics(ctx, "a", &SignalToMetricsDefinition{}, nil)
			return err
		},
		"DeleteSignalToMetrics": func(ctx context.Context, c Client) error { return c.DeleteSignalToMetrics(ctx, "a", nil) },
		"UpdateRecordingRule": func(ctx context.Context, c Client) error {
			_, err := c.UpdateRecordingRule(ctx, "a", &RecordingRule{}, nil)
			return err
		},
		"DeleteRecordingRule": func(ctx context.Context, c Client) error { return c.DeleteRecordingRule(ctx, "a", nil) },
		"UpdateSLO": func(ctx context.Context, c Client) error {
			_, err := c.UpdateSLO(ctx, "a", &SloDefinition{}, nil)
			return err
		},
		"DeleteSLO": func(ctx context.Context, c Client) error { return c.DeleteSLO(ctx, "a", nil) },
		"UpdateSamplingRule": func(ctx context.Context, c Client) error {
			_, err := c.UpdateSamplingRule(ctx, "a", &SamplingDefinition{}, nil)
			return err
		},
		"DeleteSamplingRule": func(ctx context.Context, c Client) error { return c.DeleteSamplingRule(ctx, "a", nil) },
		"UpdateTimeSeriesAggregation": func(ctx context.Context, c Client) error {
			_, err := c.UpdateTimeSeriesAggregation(ctx, "a", &TimeSeriesAggregationDefinition{}, nil)
			return err
		},
		"DeleteTimeSeriesAggregation": func(ctx context.Context, c Client) error { return c.DeleteTimeSeriesAggregation(ctx, "a", nil) },
		"UpdateSpamFilter": func(ctx context.Context, c Client) error {
			_, err := c.UpdateSpamFilter(ctx, "a", &SpamFilter{}, nil)
			return err
		},
		"UpdateSpamFilterV1Alpha2": func(ctx context.Context, c Client) error {
			_, err := c.UpdateSpamFilterV1Alpha2(ctx, "a", &SpamFilterV1Alpha2{}, nil)
			return err
		},
		"DeleteSpamFilter": func(ctx context.Context, c Client) error { return c.DeleteSpamFilter(ctx, "a", nil) },
		"UpdateTelemetryTransformationRule": func(ctx context.Context, c Client) error {
			_, err := c.UpdateTelemetryTransformationRule(ctx, "a", &TelemetryTransformationRuleDefinition{}, nil)
			return err
		},
		"DeleteTelemetryTransformationRule": func(ctx context.Context, c Client) error {
			return c.DeleteTelemetryTransformationRule(ctx, "a", nil, nil)
		},
		"UpdateDataset": func(ctx context.Context, c Client) error {
			_, err := c.UpdateDataset(ctx, "a", &DatasetDefinition{})
			return err
		},
		"DeleteDataset": func(ctx context.Context, c Client) error { return c.DeleteDataset(ctx, "a") },
		"UpsertTeam": func(ctx context.Context, c Client) error {
			_, err := c.UpsertTeam(ctx, "a", &TeamDefinitionV1Alpha1{})
			return err
		},
		"DeleteTeam": func(ctx context.Context, c Client) error { return c.DeleteTeam(ctx, "a") },
		"UpdateCustomSkill": func(ctx context.Context, c Client) error {
			_, err := c.UpdateCustomSkill(ctx, "a", &SkillDefinition{})
			return err
		},
		"DeleteCustomSkill": func(ctx context.Context, c Client) error { return c.DeleteCustomSkill(ctx, "a") },
		"UpdateGenerativeAiEvaluation": func(ctx context.Context, c Client) error {
			_, err := c.UpdateGenerativeAiEvaluation(ctx, "a", &GenerativeAiEvaluationDefinition{}, nil)
			return err
		},
		"DeleteGenerativeAiEvaluation": func(ctx context.Context, c Client) error {
			return c.DeleteGenerativeAiEvaluation(ctx, "a", nil)
		},
		"UpdateAwsMetricScrapeConfig": func(ctx context.Context, c Client) error {
			_, err := c.UpdateAwsMetricScrapeConfig(ctx, dryRunTestIntegrationID, &AwsMetricScrapeConfigDefinition{})
			return err
		},
		"DeleteAwsMetricScrapeConfig": func(ctx context.Context, c Client) error {
			return c.DeleteAwsMetricScrapeConfig(ctx, dryRunTestIntegrationID)
		},
		"UpdateAwsLogGroupInstrumentationPolicy": func(ctx context.Context, c Client) error {
			_, err := c.UpdateAwsLogGroupInstrumentationPolicy(ctx, dryRunTestIntegrationID, &AwsLogGroupInstrumentationPolicy{})
			return err
		},
		"DeleteAwsLogGroupInstrumentationPolicy": func(ctx context.Context, c Client) error {
			_, err := c.DeleteAwsLogGroupInstrumentationPolicy(ctx, dryRunTestIntegrationID, AwsLogGroupPolicyDispositionKeep, nil)
			return err
		},
	}
	for name, write := range writes {
		t.Run(name, func(t *testing.T) {
			client, requests := newDryRunTestClient(t)

			if err := write(WithDryRun(context.Background()), client); errors.Is(err, ErrDryRunNotSupported) {
				t.Fatalf("%s: %v", name, err)
			}

			got := requests()
			if len(got) != 1 || got[0].dryRun != "true" {
				t.Fatalf("requests = %+v, want one request with dryRun=true", got)
			}
		})
	}
}

func TestWithDryRun_WithoutDryRunSendsNoParameter(t *testing.T) {
	client, requests := newDryRunTestClient(t)

	if _, err := client.UpdateCheckRule(context.Background(), "my-rule", &PrometheusAlertRule{Name: "rule"}, nil); err != nil {
		t.Fatalf("UpdateCheckRule: %v", err)
	}

	got := requests()
	if len(got) != 1 || got[0].dryRun != "" {
		t.Fatalf("requests = %+v, want one request without dryRun", got)
	}
}

func TestWithDryRun_UnsupportedWriteIsNotSent(t *testing.T) {
	client, requests := newDryRunTestClient(t)
	ctx := WithDryRun(context.Background())

	_, err := client.CreateCheckRule(ctx, &PrometheusAlertRule{Name: "rule"}, nil)
	if !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("CreateCheckRule error = %v, want ErrDryRunNotSupported", err)
	}
	if _, err := client.CreateScheduledSilence(ctx, &ScheduledSilenceDefinition{}, nil); !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("CreateScheduledSilence error = %v, want ErrDryRunNotSupported", err)
	}
	if _, err := client.UpdateScheduledSilence(ctx, "my-silence", &ScheduledSilenceDefinition{}, nil); !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("UpdateScheduledSilence error = %v, want ErrDryRunNotSupported", err)
	}
	if err := client.DeleteScheduledSilence(ctx, "my-silence", nil); !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("DeleteScheduledSilence error = %v, want ErrDryRunNotSupported", err)
	}
	if err := client.DeleteDarkplaneRepositorySettings(ctx, "my-repository"); !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("DeleteDarkplaneRepositorySettings error = %v, want ErrDryRunNotSupported", err)
	}
	if got := requests(); len(got) != 0 {
		t.Fatalf("requests = %+v, want none", got)
	}
}

func TestWithDryRun_OTLPSendIsNotSent(t *testing.T) {
	server, requests := newMockOTLPServer(t)
	client := newOTLPClient(t, server.URL)
	ctx := WithDryRun(context.Background())

	if err := client.SendTraces(ctx, ptrace.NewTraces(), nil); !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("SendTraces error = %v, want ErrDryRunNotSupported", err)
	}
	if err := client.SendMetrics(ctx, pmetric.NewMetrics(), nil); !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("SendMetrics error = %v, want ErrDryRunNotSupported", err)
	}
	if err := client.SendLogs(ctx, plog.NewLogs(), nil); !errors.Is(err, ErrDryRunNotSupported) {
		t.Fatalf("SendLogs error = %v, want ErrDryRunNotSupported", err)
	}
	if got := len(*requests); got != 0 {
		t.Fatalf("got %d OTLP requests, want none", got)
	}
}

func TestWithDryRun_ReadsAreSent(t *testing.T) {
	client, requests := newDryRunTestClient(t)
	ctx := WithDryRun(context.Background())

	if _, err := client.GetCheckRule(ctx, "my-rule", nil); err != nil {
		t.Fatalf("GetCheckRule: %v", err)
	}
	if _, err := client.GetSpans(ctx, &GetSpansRequest{}); err != nil {
		t.Fatalf("GetSpans: %v", err)
	}
	if _, err := client.PreviewScheduledSilence(ctx, &ScheduledSilencePreviewRequest{}, nil); err != nil {
		t.Fatalf("PreviewScheduledSilence: %v", err)
	}

	got := requests()
	if len(got) != 3 {
		t.Fatalf("got %d requests, want 3: %+v", len(got), got)
	}
}

func TestIsDryRun(t *testing.T) {
	if IsDryRun(context.Background()) {
		t.Error("IsDryRun(Background) = true, want false")
	}
	if !IsDryRun(WithDryRun(context.Background())) {
		t.Error("IsDryRun(WithDryRun(Background)) = false, want true")
	}
}
