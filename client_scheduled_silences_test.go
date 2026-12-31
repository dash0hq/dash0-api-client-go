package dash0

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

const testScheduledSilenceID = "scheduled_silence_01kd0c3v5xf7w9m2n4p6q8r0st"

func newTestScheduledSilence() *ScheduledSilenceDefinition {
	return &ScheduledSilenceDefinition{
		ApiVersion: ScheduledSilenceApiVersionDash0Comv1alpha1,
		Kind:       Dash0ScheduledSilence,
		Metadata: ScheduledSilenceMetadata{
			Name:   Ptr("patch-host-17"),
			Labels: &ScheduledSilenceLabels{Dash0Comorigin: Ptr("tf_patch-host-17")},
		},
		Spec: ScheduledSilenceSpec{
			Filter:   FilterCriteria{{Key: "host.name", Operator: AttributeFilterOperatorIs}},
			Reason:   "Weekly host patching",
			Schedule: ScheduledSilenceSchedule{Start: "2027-01-04T02:00", Duration: "50m", RecurrenceRule: Ptr("FREQ=WEEKLY;BYDAY=MO"), TimeZone: Ptr("Europe/Berlin")},
		},
	}
}

func scheduledSilenceServer(t *testing.T, status int, response any) (Client, *http.Request, *[]byte) {
	t.Helper()
	var got http.Request
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		if body, err = io.ReadAll(r.Body); err != nil {
			t.Errorf("read request body: %v", err)
			return
		}
		got = *r
		if response == nil {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(response)
	}))
	t.Cleanup(server.Close)
	return newTestClient(t, server.URL), &got, &body
}

func assertScheduledSilenceRequest(t *testing.T, r *http.Request, method, path string) {
	t.Helper()
	assertEqual(t, "method", r.Method, method)
	assertEqual(t, "path", r.URL.Path, path)
	assertEqual(t, "dataset query", r.URL.Query().Get("dataset"), "production")
	assertEqual(t, "Authorization", r.Header.Get("Authorization"), "Bearer auth_test123")
}

func assertJSONBody(t *testing.T, body []byte, want any) {
	t.Helper()
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	assertJSONEqual(t, body, string(wantJSON))
}

func TestScheduledSilences_Integration(t *testing.T) {
	ctx := context.Background()
	dataset := Ptr("production")
	stored := newTestScheduledSilence()
	SetScheduledSilenceID(stored, testScheduledSilenceID)
	stored.Status = &ScheduledSilenceStatus{State: ScheduledSilenceStateScheduled}

	t.Run("get", func(t *testing.T) {
		client, r, _ := scheduledSilenceServer(t, http.StatusOK, stored)
		got, err := client.GetScheduledSilence(ctx, "tf_patch-host-17", dataset)
		if err != nil {
			t.Fatalf("GetScheduledSilence failed: %v", err)
		}
		assertScheduledSilenceRequest(t, r, http.MethodGet, "/api/scheduled-silences/tf_patch-host-17")
		if diff := cmp.Diff(stored, got); diff != "" {
			t.Errorf("GetScheduledSilence (-want +got):\n%s", diff)
		}
	})

	t.Run("create", func(t *testing.T) {
		client, r, body := scheduledSilenceServer(t, http.StatusOK, stored)
		got, err := client.CreateScheduledSilence(ctx, newTestScheduledSilence(), dataset)
		if err != nil {
			t.Fatalf("CreateScheduledSilence failed: %v", err)
		}
		assertScheduledSilenceRequest(t, r, http.MethodPost, "/api/scheduled-silences")
		assertJSONBody(t, *body, newTestScheduledSilence())
		assertEqual(t, "id", GetScheduledSilenceID(got), testScheduledSilenceID)
	})

	t.Run("update sends the version", func(t *testing.T) {
		client, r, body := scheduledSilenceServer(t, http.StatusOK, stored)
		silence := newTestScheduledSilence()
		silence.Metadata.Labels.Dash0Comversion = Ptr("3")
		got, err := client.UpdateScheduledSilence(ctx, "tf_patch-host-17", silence, dataset)
		if err != nil {
			t.Fatalf("UpdateScheduledSilence failed: %v", err)
		}
		assertScheduledSilenceRequest(t, r, http.MethodPut, "/api/scheduled-silences/tf_patch-host-17")
		want := newTestScheduledSilence()
		want.Metadata.Labels.Dash0Comversion = Ptr("3")
		assertJSONBody(t, *body, want)
		assertEqual(t, "id", GetScheduledSilenceID(got), testScheduledSilenceID)
	})

	t.Run("delete 204", func(t *testing.T) {
		client, r, _ := scheduledSilenceServer(t, http.StatusNoContent, nil)
		if err := client.DeleteScheduledSilence(ctx, testScheduledSilenceID, dataset); err != nil {
			t.Fatalf("DeleteScheduledSilence failed: %v", err)
		}
		assertScheduledSilenceRequest(t, r, http.MethodDelete, "/api/scheduled-silences/"+testScheduledSilenceID)
	})

	t.Run("preview", func(t *testing.T) {
		start := time.Date(2027, 1, 4, 1, 0, 0, 0, time.UTC)
		response := &ScheduledSilencePreviewResponse{
			From:     start.Add(-time.Hour),
			To:       start.Add(30 * 24 * time.Hour),
			TimeZone: "Europe/Berlin",
			Occurrences: []ScheduledSilenceOccurrence{
				{Date: openapi_types.Date{Time: time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)}, Start: start, End: start.Add(50 * time.Minute), Skipped: true},
			},
		}
		client, r, body := scheduledSilenceServer(t, http.StatusOK, response)
		newRequest := func() *ScheduledSilencePreviewRequest {
			schedule := newTestScheduledSilence().Spec.Schedule
			schedule.SkipDates = &[]openapi_types.Date{response.Occurrences[0].Date}
			return &ScheduledSilencePreviewRequest{Schedule: schedule}
		}
		got, err := client.PreviewScheduledSilence(ctx, newRequest(), dataset)
		if err != nil {
			t.Fatalf("PreviewScheduledSilence failed: %v", err)
		}
		assertScheduledSilenceRequest(t, r, http.MethodPost, "/api/scheduled-silences/preview")
		assertJSONBody(t, *body, newRequest())
		if diff := cmp.Diff(response, got); diff != "" {
			t.Errorf("PreviewScheduledSilence (-want +got):\n%s", diff)
		}
	})
}

func TestListScheduledSilences_FollowsPages(t *testing.T) {
	names := []string{"window-0", "window-1", "window-2"}
	var queries []url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertEqual(t, "method", r.Method, http.MethodGet)
		assertEqual(t, "path", r.URL.Path, "/api/scheduled-silences")
		queries = append(queries, r.URL.Query())
		var page ScheduledSilenceListResponse
		pageNames := names[2:]
		if !r.URL.Query().Has("offset") {
			page.HasMore = Ptr(true)
			pageNames = names[:2]
		}
		for _, name := range pageNames {
			silence := newTestScheduledSilence()
			silence.Metadata.Name = Ptr(name)
			page.ScheduledSilences = append(page.ScheduledSilences, *silence)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(page)
	}))
	defer server.Close()

	iter := newTestClient(t, server.URL).ListScheduledSilencesIter(context.Background(), Ptr("production"), WithScheduledSilenceState(ScheduledSilenceStateActive))
	var got []string
	for iter.Next() {
		got = append(got, GetScheduledSilenceName(iter.Current()))
	}
	if err := iter.Err(); err != nil {
		t.Fatalf("ListScheduledSilencesIter failed: %v", err)
	}
	if diff := cmp.Diff(names, got); diff != "" {
		t.Errorf("names (-want +got):\n%s", diff)
	}
	want := []url.Values{
		{"dataset": {"production"}, "limit": {"200"}, "status": {"active"}},
		{"dataset": {"production"}, "limit": {"200"}, "status": {"active"}, "offset": {"2"}},
	}
	if diff := cmp.Diff(want, queries); diff != "" {
		t.Errorf("queries (-want +got):\n%s", diff)
	}
}

func TestListScheduledSilences_UnsupportedFilterFails(t *testing.T) {
	client, _, _ := scheduledSilenceServer(t, http.StatusOK, ScheduledSilenceListResponse{})
	if _, err := client.ListScheduledSilences(context.Background(), nil, WithOriginPrefix("tf_")); err == nil {
		t.Error("ListScheduledSilences with an origin prefix = nil error, want an error")
	}
}

func TestListScheduledSilences_EmptyPageWithMoreFails(t *testing.T) {
	client, _, _ := scheduledSilenceServer(t, http.StatusOK, ScheduledSilenceListResponse{ScheduledSilences: []ScheduledSilenceDefinition{}, HasMore: Ptr(true)})
	// The timeout turns an endless request loop into a failure.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if got, err := client.ListScheduledSilences(ctx, nil); err == nil || ctx.Err() != nil {
		t.Errorf("ListScheduledSilences = %v, %v, want an error for the empty page", got, err)
	}
}

var scheduledSilenceCalls = map[string]func(context.Context, Client) error{
	"list": func(ctx context.Context, c Client) error {
		_, err := c.ListScheduledSilences(ctx, nil)
		return err
	},
	"iter": func(ctx context.Context, c Client) error { return c.ListScheduledSilencesIter(ctx, nil).Err() },
	"get": func(ctx context.Context, c Client) error {
		_, err := c.GetScheduledSilence(ctx, "a", nil)
		return err
	},
	"create": func(ctx context.Context, c Client) error {
		_, err := c.CreateScheduledSilence(ctx, newTestScheduledSilence(), nil)
		return err
	},
	"update": func(ctx context.Context, c Client) error {
		_, err := c.UpdateScheduledSilence(ctx, "a", newTestScheduledSilence(), nil)
		return err
	},
	"delete": func(ctx context.Context, c Client) error { return c.DeleteScheduledSilence(ctx, "a", nil) },
	"preview": func(ctx context.Context, c Client) error {
		_, err := c.PreviewScheduledSilence(ctx, &ScheduledSilencePreviewRequest{Schedule: newTestScheduledSilence().Spec.Schedule}, nil)
		return err
	},
}

func TestScheduledSilences_APIErrors(t *testing.T) {
	for name, status := range map[string]int{
		"list":    http.StatusForbidden,
		"iter":    http.StatusForbidden,
		"get":     http.StatusNotFound,
		"create":  http.StatusBadRequest,
		"update":  http.StatusBadRequest,
		"delete":  http.StatusNotFound,
		"preview": http.StatusBadRequest,
	} {
		t.Run(name, func(t *testing.T) {
			client, _, _ := scheduledSilenceServer(t, status, ErrorResponse{Error: Error{Code: status, Message: "rejected by the server"}})
			var apiErr *APIError
			if err := scheduledSilenceCalls[name](context.Background(), client); !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want an *APIError", err)
			}
			if apiErr.StatusCode != status {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, status)
			}
			assertEqual(t, "Message", apiErr.Message, "rejected by the server")
		})
	}
}

func TestScheduledSilences_NonJSONResponseFails(t *testing.T) {
	for name, call := range scheduledSilenceCalls {
		if name == "delete" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			client, _, _ := scheduledSilenceServer(t, http.StatusOK, nil)
			if err := call(context.Background(), client); err == nil {
				t.Error("error = nil, want an error for a response without JSON")
			}
		})
	}
}

func TestScheduledSilences_WithoutAPIURL(t *testing.T) {
	client, err := NewClient(WithOtlpEndpoint(OtlpEncodingJson, "http://localhost:4318"), WithAuthToken("auth_test123"))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	for name, call := range scheduledSilenceCalls {
		if err := call(context.Background(), client); !errors.Is(err, ErrAPINotConfigured) {
			t.Errorf("%s error = %v, want ErrAPINotConfigured", name, err)
		}
	}
}

func TestScheduledSilences_NilInputFails(t *testing.T) {
	client := newTestClient(t, "http://localhost:0")
	if _, err := client.CreateScheduledSilence(context.Background(), nil, nil); err == nil {
		t.Error("CreateScheduledSilence(nil) = nil error")
	}
	if _, err := client.UpdateScheduledSilence(context.Background(), "a", nil, nil); err == nil {
		t.Error("UpdateScheduledSilence(nil) = nil error")
	}
	if _, err := client.PreviewScheduledSilence(context.Background(), nil, nil); err == nil {
		t.Error("PreviewScheduledSilence(nil) = nil error")
	}
}

func TestScheduledSilences_NilListsAreSentEmpty(t *testing.T) {
	var none []openapi_types.Date
	silence := newTestScheduledSilence()
	silence.Spec.Filter = nil
	silence.Spec.Schedule.SkipDates = &none
	want := newTestScheduledSilence()
	want.Spec.Filter = FilterCriteria{}
	want.Spec.Schedule.SkipDates = &[]openapi_types.Date{}

	client, _, body := scheduledSilenceServer(t, http.StatusOK, want)
	if _, err := client.CreateScheduledSilence(context.Background(), silence, nil); err != nil {
		t.Fatalf("CreateScheduledSilence failed: %v", err)
	}
	assertJSONBody(t, *body, want)
	if _, err := client.UpdateScheduledSilence(context.Background(), "a", silence, nil); err != nil {
		t.Fatalf("UpdateScheduledSilence failed: %v", err)
	}
	assertJSONBody(t, *body, want)
	if silence.Spec.Filter != nil || *silence.Spec.Schedule.SkipDates != nil {
		t.Error("the caller's definition was modified")
	}

	client, _, body = scheduledSilenceServer(t, http.StatusOK, ScheduledSilencePreviewResponse{Occurrences: []ScheduledSilenceOccurrence{}})
	if _, err := client.PreviewScheduledSilence(context.Background(), &ScheduledSilencePreviewRequest{Schedule: silence.Spec.Schedule}, nil); err != nil {
		t.Fatalf("PreviewScheduledSilence failed: %v", err)
	}
	assertJSONBody(t, *body, ScheduledSilencePreviewRequest{Schedule: want.Spec.Schedule})
}

func TestStripScheduledSilenceServerFields(t *testing.T) {
	now := time.Now()
	silence := newTestScheduledSilence()
	silence.Status = &ScheduledSilenceStatus{State: ScheduledSilenceStateActive}
	silence.Metadata.Annotations = &ScheduledSilenceAnnotations{
		Dash0ComcreatedAt:        &now,
		Dash0ComcreatedBy:        Ptr("user_1"),
		Dash0ComcreatorAvatarUrl: Ptr("https://example.com/a.png"),
		Dash0ComcreatorName:      Ptr("Ada"),
		Dash0ComdeletedAt:        &now,
		Dash0ComupdatedAt:        &now,
		Dash0ComdisplayName:      Ptr("Patch host 17"),
		AdditionalProperties:     map[string]string{"owner": "platform"},
	}
	silence.Metadata.Labels = &ScheduledSilenceLabels{
		Dash0Comid:           Ptr(testScheduledSilenceID),
		Dash0Comversion:      Ptr("3"),
		Dash0Comsource:       Ptr(Terraform),
		Dash0Comdataset:      Ptr("production"),
		Dash0Comorigin:       Ptr("tf_patch-host-17"),
		AdditionalProperties: map[string]string{"team": "platform"},
	}
	want := newTestScheduledSilence()
	want.Metadata.Annotations = &ScheduledSilenceAnnotations{
		Dash0ComdisplayName:  Ptr("Patch host 17"),
		AdditionalProperties: map[string]string{"owner": "platform"},
	}
	want.Metadata.Labels.AdditionalProperties = map[string]string{"team": "platform"}

	StripScheduledSilenceServerFields(silence)
	if diff := cmp.Diff(want, silence); diff != "" {
		t.Errorf("StripScheduledSilenceServerFields (-want +got):\n%s", diff)
	}
}

func TestGetScheduledSilenceName_BlankDisplayName(t *testing.T) {
	silence := newTestScheduledSilence()
	silence.Metadata.Annotations = &ScheduledSilenceAnnotations{Dash0ComdisplayName: Ptr("  ")}
	assertEqual(t, "name", GetScheduledSilenceName(silence), "patch-host-17")
}

func TestScheduledSilenceHelpers_NilSafe(t *testing.T) {
	for _, silence := range []*ScheduledSilenceDefinition{nil, {}} {
		StripScheduledSilenceServerFields(silence)
		ClearScheduledSilenceID(silence)
		assertEqual(t, "id", GetScheduledSilenceID(silence), "")
		assertEqual(t, "origin", GetScheduledSilenceOrigin(silence), "")
		assertEqual(t, "dataset", GetScheduledSilenceDataset(silence), "")
		assertEqual(t, "name", GetScheduledSilenceName(silence), "")
		SetScheduledSilenceIDIfAbsent(silence, "a")
		SetScheduledSilenceID(silence, "a")
		SetScheduledSilenceDataset(silence, "a")
	}
}
