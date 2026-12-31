package dash0

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testEvaluationID = "5f0c2a9e-7b1d-4c3e-8a6f-1e2d3c4b5a69"

// completedEvaluationJSON is a completed evaluation that approved but withheld its action, with
// every evaluation field the spec defines set to a value that differs from its zero value.
const completedEvaluationJSON = `{
  "evaluation": {
    "apiVersion": "dash0.com/v1alpha1",
    "kind": "DarkplaneEvaluation",
    "metadata": {
      "name": "` + testEvaluationID + `",
      "labels": {"dash0.com/id": "` + testEvaluationID + `"},
      "annotations": {"dash0.com/created-by": "user-7"}
    },
    "spec": {
      "pullRequestId": "pr-42",
      "commitSha": "9fceb02d0ae598e95dc970b74767f19372d61af8",
      "mode": "auto_merge",
      "status": "completed",
      "failureMessage": "not a failure, but the field is set",
      "outcome": "approved",
      "score": 81.5,
      "threshold": 75,
      "criteria": [{"name": "Blast radius", "value": 90, "multiplier": 0.5, "weighted": 45, "rationale": "Small change"}],
      "criteriaSets": [{"name": "frontend", "criterionIndexes": [0], "score": 81.5, "outcome": "approved"}],
      "startedAt": "2026-12-30T10:00:00Z",
      "finishedAt": "2026-12-30T10:01:30Z",
      "durationMs": 90000,
      "providerAction": "none",
      "actionWithheldReason": "checks_pending"
    }
  },
  "feedback": {"positive": 2, "negative": 1, "entries": []}
}`

// runningEvaluationJSON is an evaluation still in progress: every nullable field is null.
const runningEvaluationJSON = `{
  "evaluation": {
    "apiVersion": "dash0.com/v1alpha1",
    "kind": "DarkplaneEvaluation",
    "metadata": {"name": "` + testEvaluationID + `", "labels": {}, "annotations": {}},
    "spec": {
      "pullRequestId": "pr-42",
      "commitSha": null,
      "mode": "dry_run",
      "status": "running",
      "outcome": null,
      "score": null,
      "threshold": null,
      "criteria": [],
      "startedAt": "2026-12-30T10:00:00Z",
      "finishedAt": null,
      "durationMs": null,
      "providerAction": "in_progress",
      "actionWithheldReason": null
    }
  },
  "feedback": {"positive": 0, "negative": 0, "entries": []}
}`

// writeTypedAPIError writes an error body that carries a machine-readable type, as the AutoMerge routes do.
func writeTypedAPIError(w http.ResponseWriter, status int, errorType, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{"code": status, "type": errorType, "message": message, "traceId": "trace-1"},
	})
}

// newRetryingTestClient retries up to twice with waits short enough for a unit test.
func newRetryingTestClient(t *testing.T, serverURL string) Client {
	t.Helper()
	c, err := NewClient(
		WithApiUrl(serverURL),
		WithAuthToken("auth_test123"),
		WithMaxRetries(2),
		WithRetryWaitMin(time.Millisecond),
		WithRetryWaitMax(10*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	return c
}

func TestTriggerAutoMergeEvaluation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/repositories/"+testRepositoryID+"/pull-requests/42/evaluations")
		assertEqual(t, "authorization", r.Header.Get("Authorization"), "Bearer auth_test123")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"status":"accepted","evaluationId":"`+testEvaluationID+`"}`)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).TriggerAutoMergeEvaluation(context.Background(), testRepositoryID, 42)
	if err != nil {
		t.Fatalf("TriggerAutoMergeEvaluation failed: %v", err)
	}
	assertEqual(t, "evaluationId", got.EvaluationId, testEvaluationID)
	assertEqual(t, "status", string(got.Status), "accepted")
}

func TestTriggerAutoMergeEvaluation_RejectsInvalidArguments(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	t.Cleanup(server.Close)
	c := newTestClient(t, server.URL)

	if _, err := c.TriggerAutoMergeEvaluation(context.Background(), "", 42); err == nil {
		t.Error("accepted an empty repository ID")
	}
	if _, err := c.TriggerAutoMergeEvaluation(context.Background(), testRepositoryID, 0); err == nil {
		t.Error("accepted pull request number 0")
	}
	if _, err := c.GetAutoMergeEvaluation(context.Background(), ""); err == nil {
		t.Error("accepted an empty evaluation ID")
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("sent %d requests, want 0", n)
	}
}

func TestTriggerAutoMergeEvaluation_RateLimitedSurfacesRetryAfter(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "17")
		writeTypedAPIError(w, http.StatusTooManyRequests, "manual_evaluation_limit_reached", "Try again after the time in the Retry-After header.")
	}))
	t.Cleanup(server.Close)

	_, err := newRetryingTestClient(t, server.URL).TriggerAutoMergeEvaluation(context.Background(), testRepositoryID, 42)
	if !IsRateLimited(err) {
		t.Fatalf("err = %v, want a 429", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T, want *APIError", err)
	}
	if apiErr.RetryAfter != 17*time.Second {
		t.Errorf("RetryAfter = %v, want 17s", apiErr.RetryAfter)
	}
	assertEqual(t, "type", apiErr.Type, "manual_evaluation_limit_reached")
	if n := calls.Load(); n != 1 {
		t.Errorf("sent %d requests, want 1: the client does not resend a trigger after a 429", n)
	}
}

func TestTriggerAutoMergeEvaluation_Conflicts(t *testing.T) {
	tests := []struct {
		name                  string
		errorType             string
		wantAutoMergeDisabled bool
	}{
		{name: "AutoMerge off for the organization", errorType: "automerge_disabled", wantAutoMergeDisabled: true},
		{name: "AI credit limit reached", errorType: "agent0_budget_exhausted"},
		{name: "evaluation already running, untyped", errorType: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if tt.errorType == "" {
					writeAPIError(w, http.StatusConflict, "An evaluation is already running.")
					return
				}
				writeTypedAPIError(w, http.StatusConflict, tt.errorType, "No evaluation can start.")
			}))
			t.Cleanup(server.Close)

			_, err := newRetryingTestClient(t, server.URL).TriggerAutoMergeEvaluation(context.Background(), testRepositoryID, 42)
			if !IsConflict(err) {
				t.Fatalf("err = %v, want a 409", err)
			}
			if got := IsAutoMergeDisabled(err); got != tt.wantAutoMergeDisabled {
				t.Errorf("IsAutoMergeDisabled = %v, want %v", got, tt.wantAutoMergeDisabled)
			}
			var apiErr *APIError
			if errors.As(err, &apiErr) && apiErr.Message == "" {
				t.Error("the message saying which conflict it was is lost")
			}
			if n := calls.Load(); n != 1 {
				t.Errorf("sent %d requests, want 1", n)
			}
		})
	}
	if IsAutoMergeDisabled(errors.New("automerge_disabled")) {
		t.Error("IsAutoMergeDisabled matched an error that is not an *APIError")
	}
}

func TestAutoMergeEvaluations_PermissionErrors(t *testing.T) {
	calls := map[string]func(Client) error{
		"trigger": func(c Client) error {
			_, err := c.TriggerAutoMergeEvaluation(context.Background(), testRepositoryID, 42)
			return err
		},
		"get": func(c Client) error {
			_, err := c.GetAutoMergeEvaluation(context.Background(), testEvaluationID)
			return err
		},
	}
	statuses := []struct {
		status int
		is     func(error) bool
	}{
		{http.StatusUnauthorized, IsUnauthorized},
		{http.StatusForbidden, IsForbidden},
		{http.StatusNotFound, IsNotFound},
	}
	for name, call := range calls {
		for _, st := range statuses {
			t.Run(name+" "+http.StatusText(st.status), func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					writeAPIError(w, st.status, "denied")
				}))
				t.Cleanup(server.Close)

				err := call(newTestClient(t, server.URL))
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.StatusCode != st.status || !st.is(err) {
					t.Fatalf("err = %v, want a %d APIError", err, st.status)
				}
				assertEqual(t, "message", apiErr.Message, "denied")
			})
		}
	}
}

func TestTriggerAutoMergeEvaluation_ServerErrorsAreRetryableButNotReplayed(t *testing.T) {
	for _, status := range []int{http.StatusInternalServerError, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				writeAPIError(w, status, "unavailable")
			}))
			t.Cleanup(server.Close)

			_, err := newRetryingTestClient(t, server.URL).TriggerAutoMergeEvaluation(context.Background(), testRepositoryID, 42)
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != status || !IsServerError(err) {
				t.Fatalf("err = %v, want a %d APIError that IsServerError reports", err, status)
			}
			if n := calls.Load(); n != 1 {
				t.Errorf("sent %d requests, want 1: the caller decides whether to start another evaluation", n)
			}
		})
	}
}

func TestGetAutoMergeEvaluation_RetriesServerErrors(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			writeAPIError(w, http.StatusServiceUnavailable, "not available")
		case 2:
			writeAPIError(w, http.StatusInternalServerError, "provider failed")
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, completedEvaluationJSON)
		}
	}))
	t.Cleanup(server.Close)

	got, err := newRetryingTestClient(t, server.URL).GetAutoMergeEvaluation(context.Background(), testEvaluationID)
	if err != nil {
		t.Fatalf("GetAutoMergeEvaluation failed after a 503 and a 500: %v", err)
	}
	assertEqual(t, "name", got.Evaluation.Metadata.Name, testEvaluationID)
	if n := calls.Load(); n != 3 {
		t.Errorf("sent %d requests, want 3", n)
	}
}

func TestGetAutoMergeEvaluation_DecodesEveryField(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/evaluations/"+testEvaluationID)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, completedEvaluationJSON)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).GetAutoMergeEvaluation(context.Background(), testEvaluationID)
	if err != nil {
		t.Fatalf("GetAutoMergeEvaluation failed: %v", err)
	}
	evaluation := got.Evaluation
	assertEqual(t, "apiVersion", string(evaluation.ApiVersion), "dash0.com/v1alpha1")
	assertEqual(t, "kind", string(evaluation.Kind), string(AutoMergeEvaluationKindDarkplaneEvaluation))
	assertPtrEqual(t, "id label", evaluation.Metadata.Labels.Dash0Comid, testEvaluationID)
	assertEqual(t, "name", evaluation.Metadata.Name, testEvaluationID)
	assertPtrEqual(t, "created-by", evaluation.Metadata.Annotations.Dash0ComcreatedBy, "user-7")

	spec := evaluation.Spec
	assertEqual(t, "pullRequestId", spec.PullRequestId, "pr-42")
	assertPtrEqual(t, "commitSha", spec.CommitSha, "9fceb02d0ae598e95dc970b74767f19372d61af8")
	assertEqual(t, "mode", string(spec.Mode), string(AutoMergeEvaluationModeAutoMerge))
	assertEqual(t, "status", string(spec.Status), string(AutoMergeEvaluationStatusCompleted))
	assertPtrEqual(t, "failureMessage", spec.FailureMessage, "not a failure, but the field is set")
	assertPtrEqual(t, "outcome", spec.Outcome, EvaluationOutcomeApproved)
	assertPtrEqual(t, "score", spec.Score, float32(81.5))
	assertPtrEqual(t, "threshold", spec.Threshold, float32(75))
	if len(spec.Criteria) != 1 || spec.Criteria[0].Name != "Blast radius" || spec.Criteria[0].Multiplier != 0.5 {
		t.Errorf("criteria = %+v, want the one Blast radius criterion", spec.Criteria)
	}
	if spec.CriteriaSets == nil || len(*spec.CriteriaSets) != 1 || (*spec.CriteriaSets)[0].Score != 81.5 {
		t.Errorf("criteriaSets = %+v, want one set scoring 81.5", spec.CriteriaSets)
	}
	assertEqual(t, "startedAt", spec.StartedAt.UTC().Format(time.RFC3339), "2026-12-30T10:00:00Z")
	if spec.FinishedAt == nil || !spec.FinishedAt.Equal(time.Date(2026, 12, 30, 10, 1, 30, 0, time.UTC)) {
		t.Errorf("finishedAt = %v, want 2026-12-30T10:01:30Z", spec.FinishedAt)
	}
	assertPtrEqual(t, "durationMs", spec.DurationMs, 90000)
	assertEqual(t, "providerAction", string(spec.ProviderAction), string(AutoMergeEvaluationProviderActionNone))
	assertPtrEqual(t, "actionWithheldReason", spec.ActionWithheldReason, AutoMergeEvaluationActionWithheldReasonChecksPending)
	if got.Feedback.Positive != 2 || got.Feedback.Negative != 1 {
		t.Errorf("feedback = %+v, want 2 positive and 1 negative", got.Feedback)
	}
}

func TestGetAutoMergeEvaluation_DecodesARunningEvaluation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, runningEvaluationJSON)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).GetAutoMergeEvaluation(context.Background(), testEvaluationID)
	if err != nil {
		t.Fatalf("GetAutoMergeEvaluation failed: %v", err)
	}
	spec := got.Evaluation.Spec
	assertEqual(t, "status", string(spec.Status), string(AutoMergeEvaluationStatusRunning))
	assertEqual(t, "providerAction", string(spec.ProviderAction), string(AutoMergeEvaluationProviderActionInProgress))
	if spec.CommitSha != nil || spec.Outcome != nil || spec.Score != nil || spec.Threshold != nil ||
		spec.FinishedAt != nil || spec.DurationMs != nil || spec.ActionWithheldReason != nil {
		t.Errorf("a null field decoded to a value: %+v", spec)
	}
}

func TestGetAutoMergeEvaluation_DecodesEveryWithheldReason(t *testing.T) {
	// The spec's enum, written out here rather than read from the generated constants,
	// so a constant that drifts from the wire value fails this test.
	tests := []struct {
		wire  string
		want  AutoMergeEvaluationActionWithheldReason
		valid bool
	}{
		{"report_only_mode", AutoMergeEvaluationActionWithheldReasonReportOnlyMode, true},
		{"path_rule", AutoMergeEvaluationActionWithheldReasonPathRule, true},
		{"previously_rejected", AutoMergeEvaluationActionWithheldReasonPreviouslyRejected, true},
		{"previous_action", AutoMergeEvaluationActionWithheldReasonPreviousAction, true},
		{"checks_failing", AutoMergeEvaluationActionWithheldReasonChecksFailing, true},
		{"checks_pending", AutoMergeEvaluationActionWithheldReasonChecksPending, true},
		{"checks_unverifiable", AutoMergeEvaluationActionWithheldReasonChecksUnverifiable, true},
		{"pull_request_changed", AutoMergeEvaluationActionWithheldReasonPullRequestChanged, true},
		{"pull_request_closed", AutoMergeEvaluationActionWithheldReasonPullRequestClosed, true},
		{"reviewer_not_satisfied", AutoMergeEvaluationActionWithheldReasonReviewerNotSatisfied, true},
		{"provider_unsupported", AutoMergeEvaluationActionWithheldReasonProviderUnsupported, true},
		{"safety_hold", AutoMergeEvaluationActionWithheldReasonSafetyHold, true},
		// The spec says new values can be added, so an unknown one decodes as it is.
		{"merge_queue_full", AutoMergeEvaluationActionWithheldReason("merge_queue_full"), false},
	}
	for _, tt := range tests {
		t.Run(tt.wire, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, strings.Replace(completedEvaluationJSON, `"checks_pending"`, `"`+tt.wire+`"`, 1))
			}))
			t.Cleanup(server.Close)

			got, err := newTestClient(t, server.URL).GetAutoMergeEvaluation(context.Background(), testEvaluationID)
			if err != nil {
				t.Fatalf("GetAutoMergeEvaluation failed: %v", err)
			}
			reason := got.Evaluation.Spec.ActionWithheldReason
			assertPtrEqual(t, "actionWithheldReason", reason, tt.want)
			if reason != nil && reason.Valid() != tt.valid {
				t.Errorf("Valid() = %v, want %v", reason.Valid(), tt.valid)
			}
		})
	}
}
