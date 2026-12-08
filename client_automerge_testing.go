package dash0

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// autoMergeTestsPageLimit is the largest page the tests endpoint accepts.
const autoMergeTestsPageLimit = 200

// ListAutoMergeSamples returns the AutoMerge samples of a repository, newest first, each with its pull-request count and last use.
func (c *client) ListAutoMergeSamples(ctx context.Context, repositoryID string) ([]SampleEntry, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	resp, err := c.inner.GetApiDarkplaneRepositoriesRepositoryIdSamplesWithResponse(ctx, repositoryID)
	if err != nil {
		return nil, fmt.Errorf("dash0: list AutoMerge samples failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200.Samples, nil
}

// GetAutoMergeSample retrieves a sample, with its pull-request count and last use, by its dash0.com/origin label, or by its dash0.com/id when originOrID is a UUID.
func (c *client) GetAutoMergeSample(ctx context.Context, originOrID string) (*SampleEntry, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if originOrID == "" {
		return nil, fmt.Errorf("dash0: sample origin or ID is required")
	}
	resp, err := c.inner.GetApiDarkplaneSamplesOriginOrIdWithResponse(ctx, originOrID)
	if err != nil {
		return nil, fmt.Errorf("dash0: get AutoMerge sample failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// CreateAutoMergeSample saves a new sample in the repository named by sample.Spec.Repository.Id.
// It sends the apiVersion, metadata.name, the dash0.com/origin label, the dash0.com/display-name annotation, and spec.selector; the server sets everything else.
// The request is never replayed, so an ambiguous failure does not create the sample twice.
func (c *client) CreateAutoMergeSample(ctx context.Context, sample *SampleDefinition) (*SampleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if sample == nil {
		return nil, fmt.Errorf("dash0: create AutoMerge sample requires a non-nil sample")
	}
	if sample.Spec.Repository.Id == "" {
		return nil, fmt.Errorf("dash0: sample spec.repository.id is required")
	}
	request := CreateSampleRequest{
		ApiVersion: sampleAPIVersion(sample),
		Kind:       SampleKindAutoMergeSample,
		Metadata:   sampleWriteMetadata(sample),
		Spec:       CreateSampleSpec{Selector: sample.Spec.Selector},
	}
	resp, err := c.inner.PostApiDarkplaneRepositoriesRepositoryIdSamplesWithResponse(ctx, sample.Spec.Repository.Id, request)
	if err != nil {
		return nil, fmt.Errorf("dash0: create AutoMerge sample failed: %w", err)
	}
	if resp.StatusCode() != http.StatusCreated {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON201 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON201, nil
}

// UpsertAutoMergeSample replaces the sample at originOrID, or creates it there when none exists.
// A new sample takes originOrID as its dash0.com/id when it is a UUID, and as its dash0.com/origin otherwise.
// A replaced sample keeps its stored ID, origin, and last use, and cannot move to another repository.
func (c *client) UpsertAutoMergeSample(ctx context.Context, originOrID string, sample *SampleDefinition) (*SampleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if originOrID == "" {
		return nil, fmt.Errorf("dash0: sample origin or ID is required")
	}
	if sample == nil {
		return nil, fmt.Errorf("dash0: upsert AutoMerge sample requires a non-nil sample")
	}
	request := PutSampleRequest{
		ApiVersion: sampleAPIVersion(sample),
		Kind:       SampleKindAutoMergeSample,
		Metadata:   sampleWriteMetadata(sample),
		Spec:       PutSampleSpec{Repository: sample.Spec.Repository, Selector: sample.Spec.Selector},
	}
	resp, err := c.inner.PutApiDarkplaneSamplesOriginOrIdWithResponse(ctx, originOrID, request)
	if err != nil {
		return nil, fmt.Errorf("dash0: upsert AutoMerge sample failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusCreated {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}
	var saved SampleDefinition
	if err := json.Unmarshal(resp.Body, &saved); err != nil {
		return nil, fmt.Errorf("dash0: failed to parse AutoMerge sample response: %w", err)
	}
	return &saved, nil
}

// DeleteAutoMergeSample deletes a sample by its dash0.com/origin label, or by its dash0.com/id when originOrID is a UUID.
func (c *client) DeleteAutoMergeSample(ctx context.Context, originOrID string) error {
	if err := c.requireAPI(); err != nil {
		return err
	}
	if originOrID == "" {
		return fmt.Errorf("dash0: sample origin or ID is required")
	}
	resp, err := c.inner.DeleteApiDarkplaneSamplesOriginOrIdWithResponse(ctx, originOrID)
	if err != nil {
		return fmt.Errorf("dash0: delete AutoMerge sample failed: %w", err)
	}
	if resp.StatusCode() != http.StatusNoContent && resp.StatusCode() != http.StatusOK {
		return newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return nil
}

// sampleAPIVersion returns the apiVersion to forward, so the server rejects a document written for a version it does not accept rather than reading it as the default.
func sampleAPIVersion(sample *SampleDefinition) *SampleApiVersion {
	if sample.ApiVersion == "" {
		return nil
	}
	apiVersion := sample.ApiVersion
	return &apiVersion
}

// sampleWriteMetadata returns the metadata a sample write reads: metadata.name, the dash0.com/origin label, and the dash0.com/display-name annotation.
func sampleWriteMetadata(sample *SampleDefinition) SampleWriteMetadata {
	metadata := SampleWriteMetadata{Name: sample.Metadata.Name}
	if origin := GetAutoMergeSampleOrigin(sample); origin != "" {
		metadata.Labels = &SampleWriteLabels{Dash0Comorigin: &origin}
	}
	if displayName := sample.Metadata.Annotations.Dash0ComdisplayName; displayName != nil && *displayName != "" {
		name := *displayName
		metadata.Annotations = &SampleWriteAnnotations{Dash0ComdisplayName: &name}
	}
	return metadata
}

// ListAutoMergeTests returns every test run of a repository, newest first, following the cursors.
// A non-empty executionMode returns only tests of that mode.
func (c *client) ListAutoMergeTests(ctx context.Context, repositoryID string, executionMode AutoMergeTestExecutionMode) ([]AutoMergeTest, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	limit := autoMergeTestsPageLimit
	params := &GetApiDarkplaneRepositoriesRepositoryIdTestsParams{Limit: &limit}
	if executionMode != "" {
		params.ExecutionMode = &executionMode
	}
	var tests []AutoMergeTest
	for {
		resp, err := c.inner.GetApiDarkplaneRepositoriesRepositoryIdTestsWithResponse(ctx, repositoryID, params)
		if err != nil {
			return nil, fmt.Errorf("dash0: list AutoMerge tests failed: %w", err)
		}
		if resp.StatusCode() != http.StatusOK {
			return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
		}
		if resp.JSON200 == nil {
			return nil, fmt.Errorf("dash0: unexpected nil response")
		}
		page := resp.JSON200.Items
		tests = append(tests, page...)
		next := resp.JSON200.Cursors.After
		if next == nil || *next == "" {
			return tests, nil
		}
		if len(page) == 0 {
			return nil, fmt.Errorf("dash0: list AutoMerge tests failed: server returned a cursor with an empty page after %d tests", len(tests))
		}
		if params.Cursor != nil && *params.Cursor == *next {
			return nil, fmt.Errorf("dash0: list AutoMerge tests failed: server returned the same cursor twice after %d tests", len(tests))
		}
		params.Cursor = next
	}
}

// GetAutoMergeTest retrieves a test with its progress, the settings it froze, and a summary of each pull-request result.
func (c *client) GetAutoMergeTest(ctx context.Context, testID string) (*GetAutoMergeTestResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if testID == "" {
		return nil, fmt.Errorf("dash0: test ID is required")
	}
	resp, err := c.inner.GetApiDarkplaneTestsTestIdWithResponse(ctx, testID)
	if err != nil {
		return nil, fmt.Errorf("dash0: get AutoMerge test failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// GetAutoMergeTestResult retrieves one pull-request result of a test, with its full score breakdown and the feedback on the source evaluation.
func (c *client) GetAutoMergeTestResult(ctx context.Context, testID, resultID string) (*GetAutoMergeTestResultResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if testID == "" || resultID == "" {
		return nil, fmt.Errorf("dash0: test ID and result ID are required")
	}
	resp, err := c.inner.GetApiDarkplaneTestsTestIdResultsResultIdWithResponse(ctx, testID, resultID)
	if err != nil {
		return nil, fmt.Errorf("dash0: get AutoMerge test result failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// GetAutoMergeTestAvailability returns the repository's current settings, their fingerprint, and what a run can cover.
// Pass the fingerprint as currentSettingsFingerprint to [Client.CreateAutoMergeTest].
// A non-empty sampleOriginOrID also counts the pull requests of that sample a replay can cover.
func (c *client) GetAutoMergeTestAvailability(ctx context.Context, repositoryID, sampleOriginOrID string) (*AutoMergeTestAvailability, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	params := &GetApiDarkplaneRepositoriesRepositoryIdTestsAvailabilityParams{}
	if sampleOriginOrID != "" {
		params.SampleId = &sampleOriginOrID
	}
	resp, err := c.inner.GetApiDarkplaneRepositoriesRepositoryIdTestsAvailabilityWithResponse(ctx, repositoryID, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: get AutoMerge test availability failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// CreateAutoMergeTest saves a test run and starts it in the background.
// Poll [Client.GetAutoMergeTest] until its status is no longer pending or running.
// The server does not deduplicate a create and a run can be billed in AI credits, so the request is never replayed after an ambiguous failure.
// An empty request kind defaults to [AutoMergeTestKindAutoMergeTest].
func (c *client) CreateAutoMergeTest(ctx context.Context, repositoryID string, request *CreateAutoMergeTestRequest) (*CreateAutoMergeTestResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	if request == nil {
		return nil, fmt.Errorf("dash0: create AutoMerge test requires a non-nil request")
	}
	body, err := withEmptyTestSettingsLists(request)
	if err != nil {
		return nil, fmt.Errorf("dash0: create AutoMerge test failed: %w", err)
	}
	resp, err := c.inner.PostApiDarkplaneRepositoriesRepositoryIdTestsWithResponse(ctx, repositoryID, body)
	if err != nil {
		return nil, fmt.Errorf("dash0: create AutoMerge test failed: %w", err)
	}
	if resp.StatusCode() != http.StatusAccepted {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON202 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON202, nil
}

// withEmptyTestSettingsLists returns a copy of request with its default kind, whose draft settings send nil protectedPaths and softRiskCriteria as [].
// The spec types those arrays as non-nullable, so null would be rejected.
func withEmptyTestSettingsLists(request *CreateAutoMergeTestRequest) (CreateAutoMergeTestRequest, error) {
	body := *request
	if body.Kind == "" {
		body.Kind = AutoMergeTestKindAutoMergeTest
	}
	spec, err := request.Spec.AsAutoMergeTestReplayCreateSpec()
	if err != nil {
		return body, fmt.Errorf("decode test spec: %w", err)
	}
	if spec.Configuration.Settings == nil {
		return body, nil
	}
	settings := withEmptyRepositorySettingsLists(*spec.Configuration.Settings)
	spec.Configuration.Settings = &settings
	if err := body.Spec.FromAutoMergeTestReplayCreateSpec(spec); err != nil {
		return body, fmt.Errorf("encode test spec: %w", err)
	}
	return body, nil
}

// StripAutoMergeSampleServerFields removes the fields the server sets, so a fetched sample can be written back or exported.
// It keeps metadata.name, the dash0.com/origin label, the dash0.com/display-name annotation, spec.repository, and spec.selector.
func StripAutoMergeSampleServerFields(sample *SampleDefinition) {
	if sample == nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = nil
	sample.Metadata.Labels.Dash0Comversion = nil
	sample.Metadata.Annotations = SampleAnnotations{Dash0ComdisplayName: sample.Metadata.Annotations.Dash0ComdisplayName}
}

// GetAutoMergeSampleID returns the dash0.com/id label of a sample, or "" if absent.
func GetAutoMergeSampleID(sample *SampleDefinition) string {
	if sample == nil || sample.Metadata.Labels.Dash0Comid == nil {
		return ""
	}
	return *sample.Metadata.Labels.Dash0Comid
}

// GetAutoMergeSampleOrigin returns the dash0.com/origin label of a sample, or "" if absent.
func GetAutoMergeSampleOrigin(sample *SampleDefinition) string {
	if sample == nil || sample.Metadata.Labels.Dash0Comorigin == nil {
		return ""
	}
	return *sample.Metadata.Labels.Dash0Comorigin
}

// GetAutoMergeSampleName returns the dash0.com/display-name annotation, falling back to metadata.name when it is empty.
func GetAutoMergeSampleName(sample *SampleDefinition) string {
	if sample == nil {
		return ""
	}
	if displayName := sample.Metadata.Annotations.Dash0ComdisplayName; displayName != nil && *displayName != "" {
		return *displayName
	}
	return sample.Metadata.Name
}

// SetAutoMergeSampleID overwrites the dash0.com/id label of a sample.
func SetAutoMergeSampleID(sample *SampleDefinition, id string) {
	if sample == nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = &id
}

// SetAutoMergeSampleIDIfAbsent sets the dash0.com/id label of a sample only when it has none.
func SetAutoMergeSampleIDIfAbsent(sample *SampleDefinition, id string) {
	if sample == nil || sample.Metadata.Labels.Dash0Comid != nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = &id
}

// ClearAutoMergeSampleID removes the dash0.com/id label of a sample and keeps its origin.
func ClearAutoMergeSampleID(sample *SampleDefinition) {
	if sample == nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = nil
}

var _ AssetMetadata = (*SampleDefinition)(nil)

func (sample *SampleDefinition) GetOrigin() string { return GetAutoMergeSampleOrigin(sample) }
func (sample *SampleDefinition) GetID() string     { return GetAutoMergeSampleID(sample) }
func (sample *SampleDefinition) GetName() string   { return GetAutoMergeSampleName(sample) }
func (*SampleDefinition) UpsertKeys() (byOrigin, byID bool) {
	return true, true
}

// GetAutoMergeTestID returns the dash0.com/id label of a test, or "" if absent.
func GetAutoMergeTestID(test *AutoMergeTest) string {
	if test == nil || test.Metadata.Labels.Dash0Comid == nil {
		return ""
	}
	return *test.Metadata.Labels.Dash0Comid
}
