package dash0

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetPrometheusRuleDataset(t *testing.T) {
	tests := []struct {
		name string
		rule *PrometheusRules
		want string
	}{
		{"nil rule", nil, ""},
		{"nil labels", &PrometheusRules{}, ""},
		{"empty labels", &PrometheusRules{Metadata: PrometheusRulesMetadata{Labels: map[string]string{}}}, ""},
		{"dataset present", &PrometheusRules{Metadata: PrometheusRulesMetadata{Labels: map[string]string{"dash0.com/dataset": "production"}}}, "production"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetPrometheusRuleDataset(tt.rule); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSetPrometheusRuleDataset(t *testing.T) {
	rule := &PrometheusRules{}
	SetPrometheusRuleDataset(rule, "production")
	if rule.Metadata.Labels["dash0.com/dataset"] != "production" {
		t.Errorf("Dataset = %q, want %q", rule.Metadata.Labels["dash0.com/dataset"], "production")
	}
}

func TestSetPrometheusRuleDataset_Nil(t *testing.T) {
	SetPrometheusRuleDataset(nil, "production") // should not panic
}

func TestGetPrometheusRuleID(t *testing.T) {
	tests := []struct {
		name string
		rule *PrometheusRules
		want string
	}{
		{"nil rule", nil, ""},
		{"nil labels", &PrometheusRules{}, ""},
		{"empty labels", &PrometheusRules{Metadata: PrometheusRulesMetadata{Labels: map[string]string{}}}, ""},
		{"id present", &PrometheusRules{Metadata: PrometheusRulesMetadata{Labels: map[string]string{"dash0.com/id": "abc"}}}, "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetPrometheusRuleID(tt.rule); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestClearPrometheusRuleID(t *testing.T) {
	rule := &PrometheusRules{Metadata: PrometheusRulesMetadata{Labels: map[string]string{"dash0.com/id": "abc"}}}
	ClearPrometheusRuleID(rule)
	if _, ok := rule.Metadata.Labels["dash0.com/id"]; ok {
		t.Error("dash0.com/id should be removed")
	}
}

func TestClearPrometheusRuleID_NilLabels(t *testing.T) {
	rule := &PrometheusRules{}
	ClearPrometheusRuleID(rule) // should not panic
}

func TestSetPrometheusRuleID(t *testing.T) {
	rule := &PrometheusRules{}
	SetPrometheusRuleID(rule, "new-id")
	if rule.Metadata.Labels == nil {
		t.Fatal("expected labels to be initialized")
	}
	if rule.Metadata.Labels["dash0.com/id"] != "new-id" {
		t.Errorf("ID = %q, want %q", rule.Metadata.Labels["dash0.com/id"], "new-id")
	}
}

func TestSetPrometheusRuleID_Overwrites(t *testing.T) {
	rule := &PrometheusRules{
		Metadata: PrometheusRulesMetadata{
			Labels: map[string]string{"dash0.com/id": "existing-id"},
		},
	}
	SetPrometheusRuleID(rule, "new-id")
	if rule.Metadata.Labels["dash0.com/id"] != "new-id" {
		t.Errorf("ID = %q, want %q", rule.Metadata.Labels["dash0.com/id"], "new-id")
	}
}

func TestSetPrometheusRuleIDIfAbsent(t *testing.T) {
	rule := &PrometheusRules{}
	SetPrometheusRuleIDIfAbsent(rule, "new-id")
	if rule.Metadata.Labels == nil {
		t.Fatal("expected labels to be initialized")
	}
	if rule.Metadata.Labels["dash0.com/id"] != "new-id" {
		t.Errorf("ID = %q, want %q", rule.Metadata.Labels["dash0.com/id"], "new-id")
	}
}

func TestSetPrometheusRuleIDIfAbsent_NoOpWhenAlreadySet(t *testing.T) {
	rule := &PrometheusRules{
		Metadata: PrometheusRulesMetadata{
			Labels: map[string]string{"dash0.com/id": "existing-id"},
		},
	}
	SetPrometheusRuleIDIfAbsent(rule, "new-id")
	if rule.Metadata.Labels["dash0.com/id"] != "existing-id" {
		t.Errorf("ID = %q, want %q (should not overwrite)", rule.Metadata.Labels["dash0.com/id"], "existing-id")
	}
}

func TestGetPrometheusRuleName(t *testing.T) {
	rule := &PrometheusRules{Metadata: PrometheusRulesMetadata{Name: "my-rule"}}
	if got := GetPrometheusRuleName(rule); got != "my-rule" {
		t.Errorf("got %q, want %q", got, "my-rule")
	}
	if got := GetPrometheusRuleName(&PrometheusRules{}); got != "" {
		t.Errorf("got %q, want empty", got)
	}
	if got := GetPrometheusRuleName(nil); got != "" {
		t.Errorf("got %q, want empty for nil", got)
	}
}

func TestConvertPrometheusRuleToPrometheusAlertRule(t *testing.T) {
	rule := &PrometheusRule{
		Alert: "HighErrorRate",
		Expr:  "sum(rate(errors[5m])) > 0.1",
		For:   5 * time.Minute,
		Labels: map[string]string{
			"severity": "critical",
		},
		Annotations: map[string]string{
			"summary":     "High error rate detected",
			"description": "Error rate exceeds threshold",
		},
	}

	checkRule, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 1*time.Minute, "test-id")
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, "Name", checkRule.Name, "HighErrorRate")
	assertEqual(t, "Expression", checkRule.Expression, "sum(rate(errors[5m])) > 0.1")
	assertPtrEqual(t, "For", checkRule.For, "5m")
	assertPtrEqual(t, "Interval", checkRule.Interval, "1m")
	assertPtrEqual(t, "Id", checkRule.Id, "test-id")
	if checkRule.Annotations == nil {
		t.Fatal("Annotations is nil")
	}
	assertPtrEqual(t, "Summary", checkRule.Annotations.Summary, "High error rate detected")
	assertPtrEqual(t, "Description", checkRule.Annotations.Description, "Error rate exceeds threshold")

	if checkRule.Labels == nil {
		t.Fatal("Labels is nil")
	}
	if (*checkRule.Labels)["severity"] != "critical" {
		t.Errorf("Labels[severity] = %q, want critical", (*checkRule.Labels)["severity"])
	}
}

func TestConvertPrometheusRuleToPrometheusAlertRule_Minimal(t *testing.T) {
	rule := &PrometheusRule{Alert: "SimpleAlert", Expr: "up == 0"}
	checkRule, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, "Name", checkRule.Name, "SimpleAlert")
	assertEqual(t, "Expression", checkRule.Expression, "up == 0")
	if checkRule.For != nil {
		t.Error("For should be nil")
	}
	if checkRule.Interval != nil {
		t.Error("Interval should be nil")
	}
	if checkRule.Id != nil {
		t.Error("Id should be nil")
	}
	if checkRule.Enabled == nil || !*checkRule.Enabled {
		t.Error("Enabled should default to true")
	}
}

func TestConvertPrometheusRuleToPrometheusAlertRule_AnnotationsPreserved(t *testing.T) {
	rule := &PrometheusRule{
		Alert: "Test",
		Expr:  "up == 0",
		Annotations: map[string]string{
			"summary":     "Sum",
			"description": "Desc",
			"runbook_url": "https://example.com",
		},
	}

	result, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatal(err)
	}

	if result.Annotations == nil {
		t.Fatal("Annotations is nil")
	}
	if result.Annotations.AdditionalProperties["runbook_url"] != "https://example.com" {
		t.Errorf("runbook_url = %q, want %q", result.Annotations.AdditionalProperties["runbook_url"], "https://example.com")
	}
	assertPtrEqual(t, "Summary", result.Annotations.Summary, "Sum")
}

func TestConvertPrometheusRuleToPrometheusAlertRule_DoesNotMutateInput(t *testing.T) {
	rule := &PrometheusRule{
		Alert: "Test",
		Expr:  "up == 0",
		Annotations: map[string]string{
			"summary": "Sum",
			"custom":  "value",
		},
		Labels: map[string]string{
			"severity": "critical",
		},
	}

	_, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(rule.Annotations) != 2 {
		t.Errorf("original annotations mutated: got %d entries, want 2", len(rule.Annotations))
	}
	if len(rule.Labels) != 1 {
		t.Errorf("original labels mutated: got %d entries, want 1", len(rule.Labels))
	}
}

func TestConvertPrometheusRuleToPrometheusAlertRule_KeepFiringFor(t *testing.T) {
	rule := &PrometheusRule{
		Alert:         "Test",
		Expr:          "up == 0",
		KeepFiringFor: 10 * time.Minute,
	}

	result, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatal(err)
	}

	assertPtrEqual(t, "KeepFiringFor", result.KeepFiringFor, "10m")
}

func TestConvertPrometheusRuleToPrometheusAlertRule_Thresholds(t *testing.T) {
	rule := &PrometheusRule{
		Alert: "Test",
		Expr:  "up == 0",
		Annotations: map[string]string{
			"dash0-threshold-critical": "0.95",
			"dash0-threshold-degraded": "0.8",
			"summary":                  "Sum",
		},
	}

	result, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatal(err)
	}

	if result.Thresholds == nil {
		t.Fatal("Thresholds is nil")
	}
	if result.Thresholds.Failed == nil || *result.Thresholds.Failed != 0.95 {
		t.Errorf("Thresholds.Failed = %v, want 0.95", result.Thresholds.Failed)
	}
	if result.Thresholds.Degraded == nil || *result.Thresholds.Degraded != 0.8 {
		t.Errorf("Thresholds.Degraded = %v, want 0.8", result.Thresholds.Degraded)
	}

	// Threshold annotations should be removed from the annotations map.
	if result.Annotations == nil {
		t.Fatal("Annotations is nil")
	}
	if _, ok := result.Annotations.AdditionalProperties["dash0-threshold-critical"]; ok {
		t.Error("dash0-threshold-critical should be removed from annotations")
	}
	if _, ok := result.Annotations.AdditionalProperties["dash0-threshold-degraded"]; ok {
		t.Error("dash0-threshold-degraded should be removed from annotations")
	}
	assertPtrEqual(t, "Summary", result.Annotations.Summary, "Sum")
}

// --- Legacy threshold-annotation extraction ---
//
// extractThresholdsFromAnnotations must fall back to the legacy unprefixed
// key when the current-form key is absent, not just check the current form.

func TestConvertPrometheusRuleToPrometheusAlertRule_LegacyDegradedAnnotation_Succeeds(t *testing.T) {
	rule := &PrometheusRule{
		Alert: "AdserviceErrorBudgetBurn",
		Expr:  "sum(rate(http_requests_errors[5m])) > 0",
		Annotations: map[string]string{
			"threshold-degraded": "0.5",
			"summary":            "Sum",
		},
	}

	result, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatalf("expected success with legacy threshold-degraded annotation, got error: %v", err)
	}
	if result.Thresholds == nil || result.Thresholds.Degraded == nil || *result.Thresholds.Degraded != 0.5 {
		t.Errorf("Thresholds.Degraded = %v, want 0.5", result.Thresholds)
	}
	if result.Annotations == nil {
		t.Fatal("Annotations is nil")
	}
	if _, ok := result.Annotations.AdditionalProperties["threshold-degraded"]; ok {
		t.Error("threshold-degraded should be removed from annotations")
	}
}

func TestConvertPrometheusRuleToPrometheusAlertRule_LegacyCriticalAnnotation_Succeeds(t *testing.T) {
	rule := &PrometheusRule{
		Alert: "AdserviceErrorBudgetBurn",
		Expr:  "sum(rate(http_requests_errors[5m])) > 0",
		Annotations: map[string]string{
			"threshold-critical": "0.9",
			"summary":            "Sum",
		},
	}

	result, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatalf("expected success with legacy threshold-critical annotation, got error: %v", err)
	}
	if result.Thresholds == nil || result.Thresholds.Failed == nil || *result.Thresholds.Failed != 0.9 {
		t.Errorf("Thresholds.Failed = %v, want 0.9", result.Thresholds)
	}
	if result.Annotations == nil {
		t.Fatal("Annotations is nil")
	}
	if _, ok := result.Annotations.AdditionalProperties["threshold-critical"]; ok {
		t.Error("threshold-critical should be removed from annotations")
	}
}

func TestConvertPrometheusRuleToPrometheusAlertRule_EnabledFalse(t *testing.T) {
	rule := &PrometheusRule{
		Alert: "Test",
		Expr:  "up == 0",
		Annotations: map[string]string{
			"dash0-enabled": "false",
		},
	}

	result, err := ConvertPrometheusRuleToPrometheusAlertRule(rule, 0, "")
	if err != nil {
		t.Fatal(err)
	}

	if result.Enabled == nil || *result.Enabled {
		t.Error("Enabled should be false")
	}

	// dash0-enabled should be removed from annotations.
	if result.Annotations != nil {
		if _, ok := result.Annotations.AdditionalProperties["dash0-enabled"]; ok {
			t.Error("dash0-enabled should be removed from annotations")
		}
	}
}

func TestConvertRejectsMalformedDetectorAnnotations(t *testing.T) {
	for _, annotations := range []map[string]string{
		{AnnotationBaselineDirection: "sideways"},
		{AnnotationBaselineDirection: "above", AnnotationBaselineSpreadFloor: "invalid"},
		{AnnotationBaselineDirection: "above", AnnotationVolumeFloor: "NaN"},
		{AnnotationBaselineDirection: "above", AnnotationChangeGateComparison: "relative_factor"},
		{AnnotationChangeGateComparison: "relative_factor", AnnotationChangeGateValue: "2"},
		{AnnotationChangeGateComparison: "relative_factor", AnnotationChangeGateValue: "invalid", AnnotationChangeGateBaselineWindow: "1h"},
		{AnnotationChangeGateComparison: "invalid", AnnotationChangeGateValue: "2", AnnotationChangeGateBaselineWindow: "1h"},
		{AnnotationVolumeFloor: "50"},
	} {
		_, err := ConvertPrometheusRuleToPrometheusAlertRule(&PrometheusRule{Alert: "rule", Expr: "observed", Annotations: annotations}, time.Minute, "")
		require.Error(t, err)
	}
}

func TestConvertPrometheusAlertRuleToCheckRuleDefinition(t *testing.T) {
	flat := &PrometheusAlertRule{
		Id:            Ptr("terraform-checkout"),
		Name:          "checkout - High error rate - EU",
		Expression:    "rate(errors[5m]) > $__threshold",
		Dataset:       Ptr("production"),
		Interval:      Ptr("2m"),
		For:           Ptr("5m"),
		KeepFiringFor: Ptr("1m"),
		Enabled:       Ptr(true),
		Labels:        &map[string]string{"severity": "critical", LabelOrigin: "stale-origin"},
		Annotations: &PrometheusAlertRule_Annotations{
			Summary:    Ptr("Errors are high"),
			FolderPath: Ptr("/payments"),
			Sharing:    Ptr("team:payments"),
			AdditionalProperties: map[string]string{
				"runbook":                         "https://runbooks/checkout",
				AnnotationPrometheusRuleEnabled:   "false",
				AnnotationThresholdCriticalLegacy: "99",
				AnnotationThresholdDegraded:       "98",
				AnnotationBaselineDirection:       "below",
			},
		},
		Thresholds: &CheckThresholds{
			Failed:     Ptr(10.5),
			Degraded:   Ptr(0.0),
			ChangeGate: &CheckThresholdChangeGate{Comparison: RelativeFactor, Value: 2, BaselineWindow: "1h", VolumeFloor: Ptr(0.25)},
		},
	}

	got, err := json.Marshal(ConvertPrometheusAlertRuleToCheckRuleDefinition(flat))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"apiVersion":"monitoring.coreos.com/v1","kind":"PrometheusRule",` +
		`"metadata":{"annotations":{"dash0.com/folder-path":"/payments","dash0.com/sharing":"team:payments"},"labels":{"dash0.com/dataset":"production","dash0.com/origin":"terraform-checkout"},"name":""},` +
		`"spec":{"groups":[{"interval":"2m","name":"checkout","rules":[{"alert":"High error rate - EU",` +
		`"annotations":{"dash0-threshold-critical":"10.5","dash0-threshold-degraded":"0","dash0.com/change-gate-baseline-window":"1h","dash0.com/change-gate-comparison":"relative_factor","dash0.com/change-gate-value":"2","dash0.com/volume-floor":"0.25","runbook":"https://runbooks/checkout","summary":"Errors are high"},` +
		`"expr":"rate(errors[5m]) \u003e $__threshold","for":"5m","keep_firing_for":"1m","labels":{"severity":"critical"}}]}]}}`
	assertEqual(t, "definition", string(got), want)
	assertEqual(t, "input origin label", (*flat.Labels)[LabelOrigin], "stale-origin")
}

func TestConvertPrometheusAlertRuleToCheckRuleDefinition_OriginFromLabels(t *testing.T) {
	rule := ConvertPrometheusAlertRuleToCheckRuleDefinition(&PrometheusAlertRule{
		Name:    "Disk full",
		Labels:  &map[string]string{LabelOrigin: "operator-disk"},
		Enabled: Ptr(false),
	})
	assertEqual(t, "origin", rule.GetOrigin(), "operator-disk")
	assertEqual(t, "name", GetCheckRuleName(rule), "Disk full")
	assertEqual(t, "enabled annotation", (*rule.Spec.Groups[0].Rules[0].Annotations)[AnnotationPrometheusRuleEnabled], "false")
	if len(*rule.Spec.Groups[0].Rules[0].Labels) != 0 {
		t.Errorf("alert labels = %v, want none", *rule.Spec.Groups[0].Rules[0].Labels)
	}
	if ConvertPrometheusAlertRuleToCheckRuleDefinition(nil) != nil {
		t.Error("nil rule should convert to nil")
	}
}
