package dash0

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStripSyntheticCheckServerFields(t *testing.T) {
	deletedAt := time.Now()
	version := "2"
	dataset := "ds"
	origin := "my-origin"
	custom := map[string]string{"key": "val"}

	c := &SyntheticCheckDefinition{
		Metadata: SyntheticCheckMetadata{
			Annotations: &SyntheticCheckAnnotations{Dash0ComdeletedAt: &deletedAt},
			Labels: &SyntheticCheckLabels{
				Dash0Comversion: &version,
				Custom:          &custom,
				Dash0Comdataset: &dataset,
				Dash0Comorigin:  &origin,
				Dash0Comid:      Ptr("keep-this"),
			},
		},
	}

	StripSyntheticCheckServerFields(c)

	if c.Metadata.Annotations.Dash0ComdeletedAt != nil {
		t.Error("Dash0ComdeletedAt should be nil")
	}
	if c.Metadata.Labels.Dash0Comversion != nil {
		t.Error("Dash0Comversion should be nil")
	}
	if c.Metadata.Labels.Custom != nil {
		t.Error("Custom should be nil")
	}
	if c.Metadata.Labels.Dash0Comdataset != nil {
		t.Error("Dash0Comdataset should be nil")
	}
	if c.Metadata.Labels.Dash0Comorigin == nil {
		t.Error("Dash0Comorigin should be preserved")
	}
	if c.Metadata.Labels.Dash0Comid == nil || *c.Metadata.Labels.Dash0Comid != "keep-this" {
		t.Error("Dash0Comid should be preserved")
	}
}

func TestStripSyntheticCheckServerFields_NilLabels(t *testing.T) {
	c := &SyntheticCheckDefinition{}
	StripSyntheticCheckServerFields(c) // should not panic
	if c.Metadata.Labels != nil {
		t.Error("Labels should remain nil")
	}
}

func TestClearSyntheticCheckID(t *testing.T) {
	c := &SyntheticCheckDefinition{Metadata: SyntheticCheckMetadata{Labels: &SyntheticCheckLabels{Dash0Comid: Ptr("sc-1")}}}
	ClearSyntheticCheckID(c)
	if c.Metadata.Labels.Dash0Comid != nil {
		t.Error("Dash0Comid should be nil")
	}
}

func TestClearSyntheticCheckID_NilLabels(t *testing.T) {
	c := &SyntheticCheckDefinition{}
	ClearSyntheticCheckID(c) // should not panic
}

func TestGetSyntheticCheckDataset(t *testing.T) {
	tests := []struct {
		name  string
		check *SyntheticCheckDefinition
		want  string
	}{
		{"nil check", nil, ""},
		{"nil labels", &SyntheticCheckDefinition{}, ""},
		{"nil dataset", &SyntheticCheckDefinition{Metadata: SyntheticCheckMetadata{Labels: &SyntheticCheckLabels{}}}, ""},
		{"with dataset", &SyntheticCheckDefinition{Metadata: SyntheticCheckMetadata{Labels: &SyntheticCheckLabels{Dash0Comdataset: Ptr("production")}}}, "production"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetSyntheticCheckDataset(tt.check); got != tt.want {
				t.Errorf("GetSyntheticCheckDataset() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSetSyntheticCheckDataset(t *testing.T) {
	check := &SyntheticCheckDefinition{}
	SetSyntheticCheckDataset(check, "production")
	if check.Metadata.Labels == nil || check.Metadata.Labels.Dash0Comdataset == nil {
		t.Fatal("expected dataset to be set")
	}
	if *check.Metadata.Labels.Dash0Comdataset != "production" {
		t.Errorf("Dataset = %q, want %q", *check.Metadata.Labels.Dash0Comdataset, "production")
	}
}

func TestSetSyntheticCheckDataset_Nil(t *testing.T) {
	SetSyntheticCheckDataset(nil, "production") // should not panic
}

func TestGetSyntheticCheckID(t *testing.T) {
	tests := []struct {
		name  string
		check *SyntheticCheckDefinition
		want  string
	}{
		{
			"with ID",
			&SyntheticCheckDefinition{Metadata: SyntheticCheckMetadata{Labels: &SyntheticCheckLabels{Dash0Comid: Ptr("sc-123")}}},
			"sc-123",
		},
		{"nil check", nil, ""},
		{"nil labels", &SyntheticCheckDefinition{}, ""},
		{"nil ID", &SyntheticCheckDefinition{Metadata: SyntheticCheckMetadata{Labels: &SyntheticCheckLabels{}}}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetSyntheticCheckID(tt.check); got != tt.want {
				t.Errorf("GetSyntheticCheckID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSetSyntheticCheckID(t *testing.T) {
	c := &SyntheticCheckDefinition{}
	SetSyntheticCheckID(c, "new-id")
	if c.Metadata.Labels == nil || c.Metadata.Labels.Dash0Comid == nil {
		t.Fatal("expected ID to be set")
	}
	if *c.Metadata.Labels.Dash0Comid != "new-id" {
		t.Errorf("ID = %q, want %q", *c.Metadata.Labels.Dash0Comid, "new-id")
	}
}

func TestSetSyntheticCheckID_Overwrites(t *testing.T) {
	c := &SyntheticCheckDefinition{
		Metadata: SyntheticCheckMetadata{Labels: &SyntheticCheckLabels{Dash0Comid: Ptr("existing-id")}},
	}
	SetSyntheticCheckID(c, "new-id")
	if *c.Metadata.Labels.Dash0Comid != "new-id" {
		t.Errorf("ID = %q, want %q", *c.Metadata.Labels.Dash0Comid, "new-id")
	}
}

func TestSetSyntheticCheckIDIfAbsent(t *testing.T) {
	c := &SyntheticCheckDefinition{}
	SetSyntheticCheckIDIfAbsent(c, "new-id")
	if c.Metadata.Labels == nil || c.Metadata.Labels.Dash0Comid == nil {
		t.Fatal("expected ID to be set")
	}
	if *c.Metadata.Labels.Dash0Comid != "new-id" {
		t.Errorf("ID = %q, want %q", *c.Metadata.Labels.Dash0Comid, "new-id")
	}
}

func TestSetSyntheticCheckIDIfAbsent_NoOpWhenAlreadySet(t *testing.T) {
	c := &SyntheticCheckDefinition{
		Metadata: SyntheticCheckMetadata{Labels: &SyntheticCheckLabels{Dash0Comid: Ptr("existing-id")}},
	}
	SetSyntheticCheckIDIfAbsent(c, "new-id")
	if *c.Metadata.Labels.Dash0Comid != "existing-id" {
		t.Errorf("ID = %q, want %q (should not overwrite)", *c.Metadata.Labels.Dash0Comid, "existing-id")
	}
}

func TestGetSyntheticCheckName(t *testing.T) {
	tests := []struct {
		name  string
		check *SyntheticCheckDefinition
		want  string
	}{
		{
			"from display name",
			&SyntheticCheckDefinition{Spec: SyntheticCheckSpec{Display: &SyntheticCheckDisplay{Name: "Display Name"}}},
			"Display Name",
		},
		{
			"falls back to metadata name",
			&SyntheticCheckDefinition{Metadata: SyntheticCheckMetadata{Name: "meta-name"}},
			"meta-name",
		},
		{"nil check", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetSyntheticCheckName(tt.check); got != tt.want {
				t.Errorf("GetSyntheticCheckName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCreateSyntheticCheck_201(t *testing.T) {
	check := SyntheticCheckDefinition{
		Metadata: SyntheticCheckMetadata{
			Labels: &SyntheticCheckLabels{
				Dash0Comid: Ptr("sc-123"),
			},
		},
		Spec: SyntheticCheckSpec{
			Display: &SyntheticCheckDisplay{Name: "Test Check"},
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(check)
	}))
	defer server.Close()

	client, err := NewClient(
		WithApiUrl(server.URL),
		WithAuthToken("auth_test123"),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	got, err := client.CreateSyntheticCheck(context.Background(), &check, nil)
	if err != nil {
		t.Fatalf("CreateSyntheticCheck failed: %v", err)
	}

	if GetSyntheticCheckName(got) != "Test Check" {
		t.Errorf("expected name %q, got %q", "Test Check", GetSyntheticCheckName(got))
	}
	if GetSyntheticCheckID(got) != "sc-123" {
		t.Errorf("expected ID %q, got %q", "sc-123", GetSyntheticCheckID(got))
	}
}

func TestHttpCheckAssertion_TlsKindsRoundTrip(t *testing.T) {
	raw := `[{"kind":"tls_version","spec":{"operator":"gte","value":"1.2"}},` +
		`{"kind":"tls_version_support","spec":{"expect":"rejected","versions":["1.0","1.1"]}}]`
	var assertions HttpCheckAssertions
	if err := json.Unmarshal([]byte(raw), &assertions); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	version, err := assertions[0].AsTlsVersionAssertion()
	if err != nil {
		t.Fatalf("AsTlsVersionAssertion: %v", err)
	}
	if version.Kind != TlsVersionAssertionKindTlsVersion || version.Spec.Operator != NumericAssertionOperatorGte || version.Spec.Value != TlsProtocolVersionV12 {
		t.Errorf("tls_version = %+v", version)
	}

	support, err := assertions[1].AsTlsVersionSupportAssertion()
	if err != nil {
		t.Fatalf("AsTlsVersionSupportAssertion: %v", err)
	}
	if support.Kind != TlsVersionSupportAssertionKindTlsVersionSupport || support.Spec.Expect != TlsCapabilityExpectationTlsRejected ||
		len(support.Spec.Versions) != 2 || support.Spec.Versions[0] != TlsProbeVersionV10 || support.Spec.Versions[1] != TlsProbeVersionV11 {
		t.Errorf("tls_version_support = %+v", support)
	}

	var rebuilt HttpCheckAssertion
	if err := rebuilt.FromTlsVersionSupportAssertion(support); err != nil {
		t.Fatalf("FromTlsVersionSupportAssertion: %v", err)
	}
	got, err := json.Marshal(HttpCheckAssertions{assertions[0], rebuilt})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != raw {
		t.Errorf("round trip:\n got %s\nwant %s", got, raw)
	}
}
