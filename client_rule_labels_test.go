package dash0

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSignalControlRules_KeepLabels(t *testing.T) {
	tests := []struct {
		name   string
		rule   any
		labels func(rule any) *RuleLabels
	}{
		{"sampling rule", &SamplingDefinition{}, func(r any) *RuleLabels { return r.(*SamplingDefinition).Spec.Labels }},
		{"signal-to-metrics rule", &SignalToMetricsDefinition{}, func(r any) *RuleLabels { return r.(*SignalToMetricsDefinition).Spec.Labels }},
		{"spam filter v1alpha1", &SpamFilter{}, func(r any) *RuleLabels { return r.(*SpamFilter).Spec.Labels }},
		{"spam filter v1alpha2", &SpamFilterV1Alpha2{}, func(r any) *RuleLabels { return r.(*SpamFilterV1Alpha2).Spec.Labels }},
		{"time series aggregation", &TimeSeriesAggregationDefinition{}, func(r any) *RuleLabels { return r.(*TimeSeriesAggregationDefinition).Spec.Labels }},
		{"telemetry transformation rule", &TelemetryTransformationRuleDefinition{}, func(r any) *RuleLabels { return r.(*TelemetryTransformationRuleDefinition).Spec.Labels }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := RuleLabels{"cluster:small-a", "shared"}
			if err := json.Unmarshal([]byte(`{"spec":{"labels":["cluster:small-a","shared"]}}`), tt.rule); err != nil {
				t.Fatalf("failed to decode the rule: %v", err)
			}
			if diff := cmp.Diff(&want, tt.labels(tt.rule)); diff != "" {
				t.Errorf("decoded labels mismatch (-want +got):\n%s", diff)
			}

			encoded, err := json.Marshal(tt.rule)
			if err != nil {
				t.Fatalf("failed to encode the rule: %v", err)
			}
			var body struct {
				Spec struct {
					Labels RuleLabels `json:"labels"`
				} `json:"spec"`
			}
			if err := json.Unmarshal(encoded, &body); err != nil {
				t.Fatalf("failed to decode the request body: %v", err)
			}
			if diff := cmp.Diff(want, body.Spec.Labels); diff != "" {
				t.Errorf("sent labels mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
