package dash0

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// newCheckRuleDefinition returns a check rule as the API returns it, with every server-set label and annotation.
func newCheckRuleDefinition() *CheckRuleDefinition {
	return &CheckRuleDefinition{
		ApiVersion: MonitoringCoreosComv1,
		Kind:       PrometheusRuleKindPrometheusRule,
		Metadata: PrometheusRuleMetadata{
			Name: "checkout-errors",
			Labels: &map[string]string{
				LabelID:      "4b7e2c1a-0000-4000-8000-000000000001",
				LabelOrigin:  "terraform-checkout",
				LabelDataset: "production",
				LabelVersion: "3",
				LabelSource:  "terraform",
			},
			Annotations: &map[string]string{
				AnnotationFolderPath:   "/payments",
				AnnotationSharing:      "team:payments",
				"dash0.com/created-at": "2026-01-02T03:04:05Z",
				"dash0.com/updated-at": "2026-01-02T03:04:05Z",
				"dash0.com/deleted-at": "2026-01-02T03:04:05Z",
			},
		},
		Spec: PrometheusRuleSpec{Groups: []PrometheusRuleGroup{{
			Name: "checkout",
			Rules: []PrometheusRuleDefinition{{
				Alert:       Ptr("High error rate"),
				Expr:        "rate(errors[5m]) > $__threshold",
				Labels:      &map[string]string{"severity": "critical", LabelOrigin: "terraform-checkout"},
				Annotations: &map[string]string{AnnotationThresholdCritical: "10"},
			}},
		}}},
	}
}

func TestStripCheckRuleServerFields(t *testing.T) {
	rule := newCheckRuleDefinition()
	StripCheckRuleServerFields(rule)

	got, err := json.Marshal(rule.Metadata)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"annotations":{"dash0.com/folder-path":"/payments","dash0.com/sharing":"team:payments"},"labels":{"dash0.com/origin":"terraform-checkout"},"name":"checkout-errors"}`
	assertEqual(t, "metadata", string(got), want)

	alertLabels := *rule.Spec.Groups[0].Rules[0].Labels
	if _, ok := alertLabels[LabelOrigin]; ok {
		t.Error("dash0.com/origin should be removed from the alert labels")
	}
	assertEqual(t, "severity alert label", alertLabels["severity"], "critical")
	assertEqual(t, "threshold annotation", (*rule.Spec.Groups[0].Rules[0].Annotations)[AnnotationThresholdCritical], "10")
}

func TestStripCheckRuleServerFields_EmptiesToNil(t *testing.T) {
	rule := &CheckRuleDefinition{Metadata: PrometheusRuleMetadata{
		Labels:      &map[string]string{LabelID: "id", LabelSource: "api"},
		Annotations: &map[string]string{"dash0.com/deleted-at": "2026-01-02T03:04:05Z"},
	}}
	StripCheckRuleServerFields(rule)
	if rule.Metadata.Labels != nil || rule.Metadata.Annotations != nil {
		t.Errorf("metadata = %+v, want nil labels and annotations", rule.Metadata)
	}
}

func TestStripCheckRuleServerFields_Nil(t *testing.T) {
	StripCheckRuleServerFields(nil)
	StripCheckRuleServerFields(&CheckRuleDefinition{})
}

func TestCheckRuleIDHelpers(t *testing.T) {
	rule := newCheckRuleDefinition()
	assertEqual(t, "GetCheckRuleID", GetCheckRuleID(rule), "4b7e2c1a-0000-4000-8000-000000000001")
	assertEqual(t, "GetOrigin", rule.GetOrigin(), "terraform-checkout")

	SetCheckRuleIDIfAbsent(rule, "other")
	assertEqual(t, "after SetCheckRuleIDIfAbsent", GetCheckRuleID(rule), "4b7e2c1a-0000-4000-8000-000000000001")
	SetCheckRuleID(rule, "other")
	assertEqual(t, "after SetCheckRuleID", GetCheckRuleID(rule), "other")
	ClearCheckRuleID(rule)
	if _, ok := (*rule.Metadata.Labels)[LabelID]; ok {
		t.Error("ClearCheckRuleID should remove the dash0.com/id label")
	}
	assertEqual(t, "origin after ClearCheckRuleID", rule.GetOrigin(), "terraform-checkout")

	empty := &CheckRuleDefinition{}
	SetCheckRuleIDIfAbsent(empty, "new-id")
	assertEqual(t, "SetCheckRuleIDIfAbsent on empty labels", GetCheckRuleID(empty), "new-id")
}

func TestCheckRuleIDHelpers_Nil(t *testing.T) {
	assertEqual(t, "GetCheckRuleID", GetCheckRuleID(nil), "")
	SetCheckRuleID(nil, "id")
	SetCheckRuleIDIfAbsent(nil, "id")
	ClearCheckRuleID(nil)
	ClearCheckRuleID(&CheckRuleDefinition{})
}

func TestCheckRuleDatasetHelpers(t *testing.T) {
	assertEqual(t, "GetCheckRuleDataset", GetCheckRuleDataset(newCheckRuleDefinition()), "production")
	rule := &CheckRuleDefinition{}
	SetCheckRuleDataset(rule, "staging")
	assertEqual(t, "after SetCheckRuleDataset", GetCheckRuleDataset(rule), "staging")
	assertEqual(t, "GetCheckRuleDataset(nil)", GetCheckRuleDataset(nil), "")
	SetCheckRuleDataset(nil, "staging")
}

func TestGetCheckRuleName(t *testing.T) {
	withGroup := func(group, alert string) *CheckRuleDefinition {
		return &CheckRuleDefinition{
			Metadata: PrometheusRuleMetadata{Name: "resource-name"},
			Spec:     PrometheusRuleSpec{Groups: []PrometheusRuleGroup{{Name: group, Rules: []PrometheusRuleDefinition{{Alert: Ptr(alert)}}}}},
		}
	}
	tests := []struct {
		name string
		rule *CheckRuleDefinition
		want string
	}{
		{"group and alert", withGroup("checkout", "High error rate"), "checkout - High error rate"},
		{"group equals alert", withGroup("High error rate", "High error rate"), "High error rate"},
		{"no group falls back to metadata.name", &CheckRuleDefinition{Metadata: PrometheusRuleMetadata{Name: "resource-name"}}, "resource-name"},
		{"nil", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertEqual(t, "GetCheckRuleName", GetCheckRuleName(tt.rule), tt.want)
		})
	}
}

// TestCheckRuleCRUD checks the endpoint of every check rule method, and that a PrometheusRule is sent and returned as is.
// The list stays on /api/alerting/check-rules.
func TestCheckRuleCRUD(t *testing.T) {
	stored := newCheckRuleDefinition()
	storedJSON, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	var requests []string
	var bodies [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, body)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/alerting/check-rules":
			_, _ = w.Write([]byte(`[{"dataset":"production","id":"terraform-checkout","name":"checkout - High error rate","origin":"terraform-checkout"}]`))
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusOK)
		default:
			_, _ = w.Write(storedJSON)
		}
	}))
	defer server.Close()
	c := newTestClient(t, server.URL)
	ctx := context.Background()
	dataset := Ptr("production")

	items, err := c.ListCheckRules(ctx, dataset)
	if err != nil {
		t.Fatalf("ListCheckRules: %v", err)
	}
	if len(items) != 1 || items[0].Id != "terraform-checkout" {
		t.Errorf("ListCheckRules = %+v", items)
	}
	got, err := c.GetCheckRule(ctx, "terraform-checkout", dataset)
	if err != nil {
		t.Fatalf("GetCheckRule: %v", err)
	}
	assertEqual(t, "GetCheckRule name", GetCheckRuleName(got), "checkout - High error rate")
	assertEqual(t, "GetCheckRule id", GetCheckRuleID(got), "4b7e2c1a-0000-4000-8000-000000000001")

	toCreate := newCheckRuleDefinition()
	StripCheckRuleServerFields(toCreate)
	if _, err := c.CreateCheckRule(ctx, toCreate, dataset); err != nil {
		t.Fatalf("CreateCheckRule: %v", err)
	}
	updated, err := c.UpdateCheckRule(ctx, "terraform-checkout", toCreate, dataset)
	if err != nil {
		t.Fatalf("UpdateCheckRule: %v", err)
	}
	assertEqual(t, "UpdateCheckRule origin", updated.GetOrigin(), "terraform-checkout")
	if err := c.DeleteCheckRule(ctx, "terraform-checkout", dataset); err != nil {
		t.Fatalf("DeleteCheckRule: %v", err)
	}

	wantRequests := []string{
		"GET /api/alerting/check-rules?dataset=production",
		"GET /api/check-rules/terraform-checkout?dataset=production",
		"POST /api/check-rules?dataset=production",
		"PUT /api/check-rules/terraform-checkout?dataset=production",
		"DELETE /api/check-rules/terraform-checkout?dataset=production",
	}
	if strings.Join(requests, "\n") != strings.Join(wantRequests, "\n") {
		t.Errorf("requests =\n%s\nwant\n%s", strings.Join(requests, "\n"), strings.Join(wantRequests, "\n"))
	}
	wantBody, err := json.Marshal(toCreate)
	if err != nil {
		t.Fatal(err)
	}
	for i, method := range map[int]string{2: "POST", 3: "PUT"} {
		if i < len(bodies) && string(bodies[i]) != string(wantBody) {
			t.Errorf("%s body = %s, want %s", method, bodies[i], wantBody)
		}
	}
}

func TestGetCheckRule_RejectsSQLCheckRule(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"apiVersion":"dash0.com/v1alpha1","kind":"Dash0SQLCheckRule","metadata":{"name":"slow"},"spec":{"expression":"SELECT 1 AS value","comparator":">","thresholds":{"critical":1}}}`))
	}))
	defer server.Close()
	rule, err := newTestClient(t, server.URL).GetCheckRule(context.Background(), "sql-rule", nil)
	if err == nil || !strings.Contains(err.Error(), "Dash0SQLCheckRule") {
		t.Errorf("GetCheckRule = %+v, %v, want an error that names the kind", rule, err)
	}
}

func TestUpdateCheckRule_SQLConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeAPIError(w, http.StatusConflict, "the origin belongs to a SQL check rule")
	}))
	defer server.Close()
	_, err := newTestClient(t, server.URL).UpdateCheckRule(context.Background(), "sql-rule", newCheckRuleDefinition(), nil)
	if !IsConflict(err) {
		t.Errorf("UpdateCheckRule error = %v, want a conflict", err)
	}
}

func TestGetCheckRule_NestedAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Trace-Id", "header-trace-id")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error": {"code": 404, "message": "Check rule not found", "traceId": "body-trace-id"}}`))
	}))
	defer server.Close()

	client, err := NewClient(
		WithApiUrl(server.URL),
		WithAuthToken("auth_test123"),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	_, err = client.GetCheckRule(context.Background(), "nonexistent", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Message != "Check rule not found" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "Check rule not found")
	}
	if apiErr.TraceID != "header-trace-id" {
		t.Errorf("TraceID = %q, want %q (header should take precedence)", apiErr.TraceID, "header-trace-id")
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
}

func TestGetCheckRule_NestedAPIErrorBodyTraceID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": {"code": 500, "message": "internal error", "traceId": "body-only-trace"}}`))
	}))
	defer server.Close()

	client, err := NewClient(
		WithApiUrl(server.URL),
		WithAuthToken("auth_test123"),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	_, err = client.GetCheckRule(context.Background(), "some-id", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Message != "internal error" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "internal error")
	}
	if apiErr.TraceID != "body-only-trace" {
		t.Errorf("TraceID = %q, want %q (should fall back to body traceId when header absent)", apiErr.TraceID, "body-only-trace")
	}
}

func TestDeleteCheckRule_NestedAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error": {"code": 403, "message": "insufficient permissions", "traceId": "trace-403"}}`))
	}))
	defer server.Close()

	client, err := NewClient(
		WithApiUrl(server.URL),
		WithAuthToken("auth_test123"),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	err = client.DeleteCheckRule(context.Background(), "some-id", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Message != "insufficient permissions" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "insufficient permissions")
	}
	if apiErr.TraceID != "trace-403" {
		t.Errorf("TraceID = %q, want %q", apiErr.TraceID, "trace-403")
	}
	if !IsForbidden(apiErr) {
		t.Error("expected IsForbidden to return true")
	}
}

func TestCreateCheckRule_201(t *testing.T) {
	rule := newCheckRuleDefinition()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(rule)
	}))
	defer server.Close()

	got, err := newTestClient(t, server.URL).CreateCheckRule(context.Background(), rule, nil)
	if err != nil {
		t.Fatalf("CreateCheckRule failed: %v", err)
	}
	assertEqual(t, "id", GetCheckRuleID(got), "4b7e2c1a-0000-4000-8000-000000000001")
}

func TestListCheckRules_OriginPrefix(t *testing.T) {
	tests := []struct {
		name       string
		opts       []ListOption
		wantPrefix string
		wantSet    bool
	}{
		{"sends the prefix", []ListOption{WithOriginPrefix("dash0-operator_abc_")}, "dash0-operator_abc_", true},
		{"omits the parameter without options", nil, "", false},
		{"omits the parameter for an empty prefix", []ListOption{WithOriginPrefix("")}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotQuery url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.Query()
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`[]`))
			}))
			defer server.Close()

			c := newTestClient(t, server.URL)
			if _, err := c.ListCheckRules(context.Background(), Ptr("production"), tt.opts...); err != nil {
				t.Fatalf("ListCheckRules failed: %v", err)
			}
			_, gotSet := gotQuery["originPrefix"]
			if gotSet != tt.wantSet {
				t.Errorf("originPrefix present = %v, want %v", gotSet, tt.wantSet)
			}
			assertEqual(t, "originPrefix", gotQuery.Get("originPrefix"), tt.wantPrefix)
			assertEqual(t, "dataset", gotQuery.Get("dataset"), "production")

			iter := c.ListCheckRulesIter(context.Background(), Ptr("production"), tt.opts...)
			if err := iter.Err(); err != nil {
				t.Fatalf("ListCheckRulesIter failed: %v", err)
			}
			assertEqual(t, "iter originPrefix", gotQuery.Get("originPrefix"), tt.wantPrefix)
		})
	}
}

func TestListCheckRules_RejectsUnsupportedFilters(t *testing.T) {
	// The endpoint filters by origin prefix only, so ignoring another filter would return rules the caller excluded.
	for filter, opt := range map[string]ListOption{"name": WithSignalToMetricsName("checkout"), "signal": WithSignal(SignalToMetricsSignalTypeSpans), "enabled": WithEnabled(false)} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Error("no request should reach the server")
		}))
		c := newTestClient(t, server.URL)
		if _, err := c.ListCheckRules(context.Background(), nil, opt); err == nil {
			t.Errorf("ListCheckRules with the %s filter succeeded, want an error", filter)
		}
		if err := c.ListCheckRulesIter(context.Background(), nil, opt).Err(); err == nil {
			t.Errorf("ListCheckRulesIter with the %s filter succeeded, want an error", filter)
		}
		server.Close()
	}
}
