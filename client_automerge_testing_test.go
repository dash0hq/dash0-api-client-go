package dash0

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const (
	testSampleID        = "5f0c8a2e-1b3d-4e6f-8a9b-0c1d2e3f4a5b"
	testAutoMergeTestID = "9a8b7c6d-5e4f-4a3b-9c2d-1e0f9a8b7c6d"
)

const sampleJSON = `{"apiVersion":"dash0.com/v1alpha1","kind":"AutoMergeSample","metadata":{"name":"release-candidates","labels":{"dash0.com/id":"` + testSampleID + `","dash0.com/origin":"release-candidates"},"annotations":{"dash0.com/created-at":"2026-11-01T09:00:00Z","dash0.com/updated-at":"2026-11-02T09:00:00Z","dash0.com/created-by":"member-1","dash0.com/display-name":"Release candidates"}},"spec":{"repository":{"id":"` + testRepositoryID + `"},"selector":{"type":"fixed","pullRequestNumbers":[42,7]}}}`

const sampleEntryJSON = `{"sample":` + sampleJSON + `,"pullRequestCount":2,"lastUsedAt":"2026-11-20T12:00:00Z"}`

const settingsSpecJSON = `{"botMode":"auto_approve","triggerMode":"auto","waitForChecks":true,"softThreshold":75,"softRiskCriteria":[],"protectedPaths":[],"fastTrackReverts":false}`

func autoMergeTestJSON(id string) string {
	return `{"apiVersion":"dash0.com/v1alpha1","kind":"AutoMergeTest","metadata":{"name":"Threshold trial","labels":{"dash0.com/id":"` + id + `"},"annotations":{}},"spec":{"repositoryId":"` + testRepositoryID + `","creatorId":"member-1","executionMode":"replay","status":"running","progress":{"total":2,"pending":1,"running":1,"completed":0,"failed":0,"skipped":0,"cancelled":0},"requestedPrCount":2,"changedDecisions":0,"comparedToBaseline":false,"draftConfiguration":true,"sampleId":"` + testSampleID + `","sampleName":"Release candidates","settingsVersion":null,"baselineSettingsVersion":null,"runError":null,"startedAt":"2026-12-01T10:00:00Z","finishedAt":null}}`
}

func unmarshalSample(t *testing.T) *SampleDefinition {
	t.Helper()
	var sample SampleDefinition
	if err := json.Unmarshal([]byte(sampleJSON), &sample); err != nil {
		t.Fatalf("unmarshal sample fixture: %v", err)
	}
	return &sample
}

func replayRequest(t *testing.T, settings *RepositorySettingsSpec) *CreateAutoMergeTestRequest {
	t.Helper()
	request := &CreateAutoMergeTestRequest{}
	source := AutoMergeTestReplayConfigurationSourceCurrent
	if settings != nil {
		source = AutoMergeTestReplayConfigurationSourceDraft
	}
	if err := request.Spec.FromAutoMergeTestReplayCreateSpec(AutoMergeTestReplayCreateSpec{
		Mode:                       AutoMergeTestReplayModeReplay,
		Name:                       "Threshold trial",
		CurrentSettingsFingerprint: "3f6c2a9b8d1e4f7a0b5c6d2e9f1a8b3c4d7e0f2a5b9c6d1e8f3a4b7c0d2e5f9a",
		SampleId:                   "release-candidates",
		Configuration:              AutoMergeTestReplayConfiguration{Source: source, Settings: settings},
	}); err != nil {
		t.Fatalf("build test spec: %v", err)
	}
	return request
}

func TestListAutoMergeSamples(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/repositories/"+testRepositoryID+"/samples")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"samples":[`+sampleEntryJSON+`],"maxPullRequests":50}`)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).ListAutoMergeSamples(context.Background(), testRepositoryID)
	if err != nil {
		t.Fatalf("ListAutoMergeSamples failed: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("samples = %d, want 1", len(got))
	}
	assertEqual(t, "id", GetAutoMergeSampleID(&got[0].Sample), testSampleID)
	assertEqual(t, "origin", GetAutoMergeSampleOrigin(&got[0].Sample), "release-candidates")
	assertEqual(t, "repository", got[0].Sample.Spec.Repository.Id, testRepositoryID)
	assertEqual(t, "pull request count", fmt.Sprint(got[0].PullRequestCount), "2")
	if got[0].LastUsedAt == nil {
		t.Error("lastUsedAt = nil, want the last use")
	}
	selector, err := got[0].Sample.Spec.Selector.AsFixedSampleSelector()
	if err != nil || len(selector.PullRequestNumbers) != 2 || selector.PullRequestNumbers[0] != 42 {
		t.Errorf("selector = %+v, %v, want fixed [42 7]", selector, err)
	}
}

func TestGetAutoMergeSample(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/samples/release-candidates")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, sampleEntryJSON)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).GetAutoMergeSample(context.Background(), "release-candidates")
	if err != nil {
		t.Fatalf("GetAutoMergeSample failed: %v", err)
	}
	assertEqual(t, "id", GetAutoMergeSampleID(&got.Sample), testSampleID)
	assertEqual(t, "name", GetAutoMergeSampleName(&got.Sample), "Release candidates")
	assertEqual(t, "pull request count", fmt.Sprint(got.PullRequestCount), "2")
}

// sampleWriteBody captures a sample write and checks it carries only what the API reads.
func sampleWriteBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Errorf("decode request: %v", err)
		return nil
	}
	return body
}

func checkSampleWrite(t *testing.T, body map[string]any, wantRepository bool) {
	t.Helper()
	const metadata = `"metadata":{"name":"release-candidates","labels":{"dash0.com/origin":"release-candidates"},"annotations":{"dash0.com/display-name":"Release candidates"}}`
	want := `{"apiVersion":"dash0.com/v1alpha1","kind":"AutoMergeSample",` + metadata + `,"spec":{"selector":{"type":"fixed","pullRequestNumbers":[42,7]}}}`
	if wantRepository {
		want = `{"apiVersion":"dash0.com/v1alpha1","kind":"AutoMergeSample",` + metadata + `,"spec":{"repository":{"id":"` + testRepositoryID + `"},"selector":{"type":"fixed","pullRequestNumbers":[42,7]}}}`
	}
	got, _ := json.Marshal(body)
	var wantMap map[string]any
	_ = json.Unmarshal([]byte(want), &wantMap)
	wantJSON, _ := json.Marshal(wantMap)
	assertEqual(t, "request body", string(got), string(wantJSON))
}

func TestCreateAutoMergeSample(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/repositories/"+testRepositoryID+"/samples")
		body = sampleWriteBody(t, r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, sampleJSON)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).CreateAutoMergeSample(context.Background(), unmarshalSample(t))
	if err != nil {
		t.Fatalf("CreateAutoMergeSample failed: %v", err)
	}
	assertEqual(t, "id", GetAutoMergeSampleID(got), testSampleID)
	checkSampleWrite(t, body, false)
}

func TestUpsertAutoMergeSample(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusCreated} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var body map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut {
					t.Errorf("method = %s, want PUT", r.Method)
				}
				assertEqual(t, "path", r.URL.Path, "/api/darkplane/samples/release-candidates")
				body = sampleWriteBody(t, r)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = io.WriteString(w, sampleJSON)
			}))
			t.Cleanup(server.Close)

			got, err := newTestClient(t, server.URL).UpsertAutoMergeSample(context.Background(), "release-candidates", unmarshalSample(t))
			if err != nil {
				t.Fatalf("UpsertAutoMergeSample failed: %v", err)
			}
			assertEqual(t, "id", GetAutoMergeSampleID(got), testSampleID)
			checkSampleWrite(t, body, true)
		})
	}
}

func TestDeleteAutoMergeSample(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/samples/"+testSampleID)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	if err := newTestClient(t, server.URL).DeleteAutoMergeSample(context.Background(), testSampleID); err != nil {
		t.Fatalf("DeleteAutoMergeSample failed: %v", err)
	}
}

func TestListAutoMergeTests_FollowsCursorsAndPassesExecutionMode(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/repositories/"+testRepositoryID+"/tests")
		assertEqual(t, "executionMode", r.URL.Query().Get("executionMode"), "replay")
		assertEqual(t, "limit", r.URL.Query().Get("limit"), "200")
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("cursor") {
		case "":
			_, _ = io.WriteString(w, `{"items":[`+autoMergeTestJSON("exp-1")+`],"cursors":{"after":"page-2"}}`)
		case "page-2":
			_, _ = io.WriteString(w, `{"items":[`+autoMergeTestJSON("exp-2")+`],"cursors":{}}`)
		default:
			t.Errorf("unexpected cursor %q", r.URL.Query().Get("cursor"))
		}
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).ListAutoMergeTests(context.Background(), testRepositoryID, AutoMergeTestExecutionModeReplay)
	if err != nil {
		t.Fatalf("ListAutoMergeTests failed: %v", err)
	}
	if calls != 2 || len(got) != 2 {
		t.Fatalf("calls = %d, tests = %d, want 2 and 2", calls, len(got))
	}
	assertEqual(t, "second id", GetAutoMergeTestID(&got[1]), "exp-2")
	assertEqual(t, "status", string(got[0].Spec.Status), "running")
}

func TestListAutoMergeTests_OmitsEmptyExecutionMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("executionMode") {
			t.Errorf("executionMode = %q, want absent", r.URL.Query().Get("executionMode"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"items":[],"cursors":{}}`)
	}))
	t.Cleanup(server.Close)

	if _, err := newTestClient(t, server.URL).ListAutoMergeTests(context.Background(), testRepositoryID, ""); err != nil {
		t.Fatalf("ListAutoMergeTests failed: %v", err)
	}
}

func TestListAutoMergeTests_RejectsCursorsThatDoNotAdvance(t *testing.T) {
	tests := []struct {
		name      string
		page      func(calls int) string
		wantCalls int
	}{
		{
			name: "an empty page with a cursor",
			// Every page carries a new cursor, so only the empty-page check stops the loop.
			page:      func(calls int) string { return fmt.Sprintf(`{"items":[],"cursors":{"after":"page-%d"}}`, calls+1) },
			wantCalls: 1,
		},
		{
			name:      "the same cursor twice",
			page:      func(int) string { return `{"items":[` + autoMergeTestJSON("exp-1") + `],"cursors":{"after":"page-2"}}` },
			wantCalls: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tt.page(calls))
			}))
			t.Cleanup(server.Close)

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := newTestClient(t, server.URL).ListAutoMergeTests(ctx, testRepositoryID, ""); err == nil {
				t.Fatal("ListAutoMergeTests succeeded, want an error")
			}
			if calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", calls, tt.wantCalls)
			}
		})
	}
}

func TestGetAutoMergeTest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/tests/"+testAutoMergeTestID)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"test":`+autoMergeTestJSON(testAutoMergeTestID)+`,"currentSettings":`+settingsSpecJSON+`,"candidateSettings":`+settingsSpecJSON+`,"results":[{"id":"result-1","pullRequestNumber":42,"pullRequestTitle":"Fix","pullRequestState":"merged","status":"completed","feedback":{}}]}`)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).GetAutoMergeTest(context.Background(), testAutoMergeTestID)
	if err != nil {
		t.Fatalf("GetAutoMergeTest failed: %v", err)
	}
	assertEqual(t, "id", GetAutoMergeTestID(&got.Test), testAutoMergeTestID)
	if len(got.Results) != 1 || got.Results[0].PullRequestNumber != 42 {
		t.Errorf("results = %+v, want one result for #42", got.Results)
	}
}

func TestGetAutoMergeTestResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/tests/"+testAutoMergeTestID+"/results/result-1")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"result":{"kind":"AutoMergeTestResult","metadata":{"name":"#42","labels":{"dash0.com/id":"result-1"},"annotations":{}},"spec":{"pullRequestNumber":42,"pullRequestTitle":"Fix","pullRequestState":"merged","status":"completed","criterionSources":[],"feedback":{}}},"feedback":{"entries":[],"negative":0,"positive":1}}`)
	}))
	t.Cleanup(server.Close)

	got, err := newTestClient(t, server.URL).GetAutoMergeTestResult(context.Background(), testAutoMergeTestID, "result-1")
	if err != nil {
		t.Fatalf("GetAutoMergeTestResult failed: %v", err)
	}
	if got.Result.Spec.PullRequestNumber != 42 || got.Feedback.Positive != 1 {
		t.Errorf("result = %+v, want #42 with 1 positive feedback", got)
	}
}

func TestGetAutoMergeTestAvailability(t *testing.T) {
	tests := []struct {
		name   string
		sample string
	}{
		{"with a sample", "release-candidates"},
		{"without a sample", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, "path", r.URL.Path, "/api/darkplane/repositories/"+testRepositoryID+"/tests/availability")
				if got, has := r.URL.Query().Get("sampleId"), r.URL.Query().Has("sampleId"); got != tt.sample || has != (tt.sample != "") {
					t.Errorf("sampleId = %q (present %v), want %q", got, has, tt.sample)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"currentSettings":`+settingsSpecJSON+`,"currentSettingsFingerprint":"3f6c2a9b8d1e4f7a0b5c6d2e9f1a8b3c4d7e0f2a5b9c6d1e8f3a4b7c0d2e5f9a","currentSettingsUpdatedAt":null,"billingActive":true,"replayablePullRequests":2,"availablePullRequests":{"prompt":0,"deterministic":0}}`)
			}))
			t.Cleanup(server.Close)

			got, err := newTestClient(t, server.URL).GetAutoMergeTestAvailability(context.Background(), testRepositoryID, tt.sample)
			if err != nil {
				t.Fatalf("GetAutoMergeTestAvailability failed: %v", err)
			}
			assertEqual(t, "fingerprint", got.CurrentSettingsFingerprint, "3f6c2a9b8d1e4f7a0b5c6d2e9f1a8b3c4d7e0f2a5b9c6d1e8f3a4b7c0d2e5f9a")
		})
	}
}

func TestCreateAutoMergeTest(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		assertEqual(t, "path", r.URL.Path, "/api/darkplane/repositories/"+testRepositoryID+"/tests")
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"status":"accepted","test":`+autoMergeTestJSON(testAutoMergeTestID)+`}`)
	}))
	t.Cleanup(server.Close)

	request := replayRequest(t, &RepositorySettingsSpec{})
	specBefore, _ := json.Marshal(request.Spec)
	got, err := newTestClient(t, server.URL).CreateAutoMergeTest(context.Background(), testRepositoryID, request)
	if err != nil {
		t.Fatalf("CreateAutoMergeTest failed: %v", err)
	}
	assertEqual(t, "status", string(got.Status), "accepted")
	assertEqual(t, "id", GetAutoMergeTestID(&got.Test), testAutoMergeTestID)
	assertEqual(t, "kind", fmt.Sprint(body["kind"]), "AutoMergeTest")
	settings, _ := body["spec"].(map[string]any)["configuration"].(map[string]any)["settings"].(map[string]any)
	for _, field := range []string{"protectedPaths", "softRiskCriteria"} {
		if list, ok := settings[field].([]any); !ok || len(list) != 0 {
			t.Errorf("settings.%s = %#v, want []", field, settings[field])
		}
	}
	specAfter, _ := json.Marshal(request.Spec)
	if request.Kind != "" || string(specAfter) != string(specBefore) {
		t.Errorf("the caller's request was changed: kind = %q, spec = %s, want %s", request.Kind, specAfter, specBefore)
	}
}

func TestCreateAutoMergeTest_IsNotReplayed(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		writeAPIError(w, http.StatusServiceUnavailable, "try again")
	}))
	t.Cleanup(server.Close)

	_, err := newTestClient(t, server.URL).CreateAutoMergeTest(context.Background(), testRepositoryID, replayRequest(t, nil))
	if err == nil {
		t.Fatal("CreateAutoMergeTest succeeded, want an error")
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1: a resent create starts and bills a second test", calls)
	}
}

func TestAutoMergeTesting_RequireIDs(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:1")
	ctx := context.Background()
	calls := map[string]func() error{
		"list samples":  func() error { _, err := c.ListAutoMergeSamples(ctx, ""); return err },
		"get sample":    func() error { _, err := c.GetAutoMergeSample(ctx, ""); return err },
		"create sample": func() error { _, err := c.CreateAutoMergeSample(ctx, &SampleDefinition{}); return err },
		"upsert sample": func() error { _, err := c.UpsertAutoMergeSample(ctx, "", &SampleDefinition{}); return err },
		"delete sample": func() error { return c.DeleteAutoMergeSample(ctx, "") },
		"list tests":    func() error { _, err := c.ListAutoMergeTests(ctx, "", ""); return err },
		"get test":      func() error { _, err := c.GetAutoMergeTest(ctx, ""); return err },
		"get result":    func() error { _, err := c.GetAutoMergeTestResult(ctx, testAutoMergeTestID, ""); return err },
		"availability":  func() error { _, err := c.GetAutoMergeTestAvailability(ctx, "", ""); return err },
		"create test": func() error {
			_, err := c.CreateAutoMergeTest(ctx, "", &CreateAutoMergeTestRequest{})
			return err
		},
	}
	for name, call := range calls {
		var apiErr *APIError
		if err := call(); err == nil || errors.As(err, &apiErr) {
			t.Errorf("%s: err = %v, want a validation error before any request", name, err)
		}
	}
}

func TestAutoMergeTesting_ReturnAPIErrors(t *testing.T) {
	calls := map[string]func(Client) error{
		"list samples": func(c Client) error {
			_, err := c.ListAutoMergeSamples(context.Background(), testRepositoryID)
			return err
		},
		"get sample": func(c Client) error {
			_, err := c.GetAutoMergeSample(context.Background(), "release-candidates")
			return err
		},
		"create sample": func(c Client) error {
			_, err := c.CreateAutoMergeSample(context.Background(), unmarshalSample(t))
			return err
		},
		"upsert sample": func(c Client) error {
			_, err := c.UpsertAutoMergeSample(context.Background(), "release-candidates", unmarshalSample(t))
			return err
		},
		"delete sample": func(c Client) error {
			return c.DeleteAutoMergeSample(context.Background(), "release-candidates")
		},
		"list tests": func(c Client) error {
			_, err := c.ListAutoMergeTests(context.Background(), testRepositoryID, "")
			return err
		},
		"get test": func(c Client) error {
			_, err := c.GetAutoMergeTest(context.Background(), testAutoMergeTestID)
			return err
		},
		"get test result": func(c Client) error {
			_, err := c.GetAutoMergeTestResult(context.Background(), testAutoMergeTestID, "result-1")
			return err
		},
		"get test availability": func(c Client) error {
			_, err := c.GetAutoMergeTestAvailability(context.Background(), testRepositoryID, "")
			return err
		},
		"create test": func(c Client) error {
			_, err := c.CreateAutoMergeTest(context.Background(), testRepositoryID, replayRequest(t, nil))
			return err
		},
	}
	statuses := []struct {
		status int
		is     func(error) bool
	}{
		{http.StatusBadRequest, IsBadRequest},
		{http.StatusForbidden, IsForbidden},
		{http.StatusNotFound, IsNotFound},
	}
	for name, call := range calls {
		for _, st := range statuses {
			t.Run(fmt.Sprintf("%s %d", name, st.status), func(t *testing.T) {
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

func TestStripAutoMergeSampleServerFields(t *testing.T) {
	sample := unmarshalSample(t)
	StripAutoMergeSampleServerFields(sample)

	got, err := json.Marshal(sample)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"apiVersion":"dash0.com/v1alpha1","kind":"AutoMergeSample","metadata":{"annotations":{"dash0.com/display-name":"Release candidates"},"labels":{"dash0.com/origin":"release-candidates"},"name":"release-candidates"},"spec":{"repository":{"id":"` + testRepositoryID + `"},"selector":{"type":"fixed","pullRequestNumbers":[42,7]}}}`
	assertEqual(t, "stripped sample", string(got), want)

	StripAutoMergeSampleServerFields(nil)
}

func TestAutoMergeSampleIDHelpers(t *testing.T) {
	sample := unmarshalSample(t)
	SetAutoMergeSampleIDIfAbsent(sample, "other")
	assertEqual(t, "id kept", GetAutoMergeSampleID(sample), testSampleID)
	SetAutoMergeSampleID(sample, "other")
	assertEqual(t, "id overwritten", GetAutoMergeSampleID(sample), "other")
	ClearAutoMergeSampleID(sample)
	assertEqual(t, "id cleared", GetAutoMergeSampleID(sample), "")
	assertEqual(t, "origin kept", GetAutoMergeSampleOrigin(sample), "release-candidates")
	SetAutoMergeSampleIDIfAbsent(sample, "new")
	assertEqual(t, "id set when absent", GetAutoMergeSampleID(sample), "new")

	sample.Metadata.Annotations.Dash0ComdisplayName = nil
	assertEqual(t, "name fallback", GetAutoMergeSampleName(sample), "release-candidates")
}

func TestAutoMergeTestingAccessors_AcceptNil(t *testing.T) {
	assertEqual(t, "sample id", GetAutoMergeSampleID(nil), "")
	assertEqual(t, "sample origin", GetAutoMergeSampleOrigin(nil), "")
	assertEqual(t, "sample name", GetAutoMergeSampleName(nil), "")
	assertEqual(t, "test id", GetAutoMergeTestID(nil), "")
	assertEqual(t, "zero sample id", GetAutoMergeSampleID(&SampleDefinition{}), "")
	assertEqual(t, "zero test id", GetAutoMergeTestID(&AutoMergeTest{}), "")
	SetAutoMergeSampleID(nil, "x")
	SetAutoMergeSampleIDIfAbsent(nil, "x")
	ClearAutoMergeSampleID(nil)
}
