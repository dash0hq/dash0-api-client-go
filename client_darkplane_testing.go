package dash0

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// autoMergeTestsPageLimit is the largest page the tests endpoint accepts.
const autoMergeTestsPageLimit = 200

// ListDarkplaneSamples returns the AutoMerge samples of a repository, newest first.
func (c *client) ListDarkplaneSamples(ctx context.Context, repositoryID string) ([]SampleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	resp, err := c.inner.GetApiDarkplaneRepositoriesRepositoryIdSamplesWithResponse(ctx, repositoryID)
	if err != nil {
		return nil, fmt.Errorf("dash0: list Darkplane samples failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200.Samples, nil
}

// GetDarkplaneSample retrieves a sample by its dash0.com/origin label, or by its dash0.com/id when originOrID is a UUID.
func (c *client) GetDarkplaneSample(ctx context.Context, originOrID string) (*SampleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if originOrID == "" {
		return nil, fmt.Errorf("dash0: sample origin or ID is required")
	}
	resp, err := c.inner.GetApiDarkplaneSamplesOriginOrIdWithResponse(ctx, originOrID)
	if err != nil {
		return nil, fmt.Errorf("dash0: get Darkplane sample failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return &resp.JSON200.Sample, nil
}

// CreateDarkplaneSample saves a new sample in the repository named by sample.Spec.RepositoryId.
// It sends the apiVersion, the dash0.com/origin label, spec.name, and spec.selector; the server sets everything else.
// The request is never replayed, so an ambiguous failure does not create the sample twice.
func (c *client) CreateDarkplaneSample(ctx context.Context, sample *SampleDefinition) (*SampleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if sample == nil {
		return nil, fmt.Errorf("dash0: create Darkplane sample requires a non-nil sample")
	}
	if sample.Spec.RepositoryId == "" {
		return nil, fmt.Errorf("dash0: sample spec.repositoryId is required")
	}
	request := CreateSampleRequest{
		ApiVersion: sampleAPIVersion(sample),
		Kind:       SampleKindDarkplaneSample,
		Metadata:   sampleWriteMetadata(sample),
		Spec:       CreateSampleSpec{Name: sample.Spec.Name, Selector: sample.Spec.Selector},
	}
	resp, err := c.inner.PostApiDarkplaneRepositoriesRepositoryIdSamplesWithResponse(ctx, sample.Spec.RepositoryId, request)
	if err != nil {
		return nil, fmt.Errorf("dash0: create Darkplane sample failed: %w", err)
	}
	if resp.StatusCode() != http.StatusCreated {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON201 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON201, nil
}

// UpsertDarkplaneSample replaces the sample at originOrID, or creates it there when none exists.
// A new sample takes originOrID as its dash0.com/id when it is a UUID, and as its dash0.com/origin otherwise.
// A replaced sample keeps its stored ID, origin, and last use, and cannot move to another repository.
func (c *client) UpsertDarkplaneSample(ctx context.Context, originOrID string, sample *SampleDefinition) (*SampleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if originOrID == "" {
		return nil, fmt.Errorf("dash0: sample origin or ID is required")
	}
	if sample == nil {
		return nil, fmt.Errorf("dash0: upsert Darkplane sample requires a non-nil sample")
	}
	request := PutSampleRequest{
		ApiVersion: sampleAPIVersion(sample),
		Kind:       SampleKindDarkplaneSample,
		Metadata:   sampleWriteMetadata(sample),
		Spec:       PutSampleSpec{RepositoryId: sample.Spec.RepositoryId, Name: sample.Spec.Name, Selector: sample.Spec.Selector},
	}
	resp, err := c.inner.PutApiDarkplaneSamplesOriginOrIdWithResponse(ctx, originOrID, request)
	if err != nil {
		return nil, fmt.Errorf("dash0: upsert Darkplane sample failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusCreated {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}
	var saved SampleDefinition
	if err := json.Unmarshal(resp.Body, &saved); err != nil {
		return nil, fmt.Errorf("dash0: failed to parse Darkplane sample response: %w", err)
	}
	return &saved, nil
}

// DeleteDarkplaneSample deletes a sample by its dash0.com/origin label, or by its dash0.com/id when originOrID is a UUID.
func (c *client) DeleteDarkplaneSample(ctx context.Context, originOrID string) error {
	if err := c.requireAPI(); err != nil {
		return err
	}
	if originOrID == "" {
		return fmt.Errorf("dash0: sample origin or ID is required")
	}
	resp, err := c.inner.DeleteApiDarkplaneSamplesOriginOrIdWithResponse(ctx, originOrID)
	if err != nil {
		return fmt.Errorf("dash0: delete Darkplane sample failed: %w", err)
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

// sampleWriteMetadata returns the dash0.com/origin label, the only metadata a sample write reads.
func sampleWriteMetadata(sample *SampleDefinition) *SampleWriteMetadata {
	origin := GetDarkplaneSampleOrigin(sample)
	if origin == "" {
		return nil
	}
	return &SampleWriteMetadata{Labels: &SampleWriteLabels{Dash0Comorigin: &origin}}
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
// An empty request kind defaults to [AutoMergeTestKindDarkplaneExperiment].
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
		body.Kind = AutoMergeTestKindDarkplaneExperiment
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

// StripDarkplaneSampleServerFields removes the fields the server sets, so a fetched sample can be written back or exported.
// It keeps dash0.com/origin, metadata.name, spec.repositoryId, spec.name, and spec.selector.
func StripDarkplaneSampleServerFields(sample *SampleDefinition) {
	if sample == nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = nil
	sample.Metadata.Labels.Dash0Comversion = nil
	sample.Metadata.Annotations = ResourceAnnotations{}
	sample.Spec.CreatorId = ""
	sample.Spec.PullRequestCount = 0
	sample.Spec.LastUsedAt = nil
}

// GetDarkplaneSampleID returns the dash0.com/id label of a sample, or "" if absent.
func GetDarkplaneSampleID(sample *SampleDefinition) string {
	if sample == nil || sample.Metadata.Labels.Dash0Comid == nil {
		return ""
	}
	return *sample.Metadata.Labels.Dash0Comid
}

// GetDarkplaneSampleOrigin returns the dash0.com/origin label of a sample, or "" if absent.
func GetDarkplaneSampleOrigin(sample *SampleDefinition) string {
	if sample == nil || sample.Metadata.Labels.Dash0Comorigin == nil {
		return ""
	}
	return *sample.Metadata.Labels.Dash0Comorigin
}

// GetDarkplaneSampleName returns spec.name, falling back to metadata.name when spec.name is empty.
func GetDarkplaneSampleName(sample *SampleDefinition) string {
	if sample == nil {
		return ""
	}
	if sample.Spec.Name != "" {
		return sample.Spec.Name
	}
	return sample.Metadata.Name
}

// SetDarkplaneSampleID overwrites the dash0.com/id label of a sample.
func SetDarkplaneSampleID(sample *SampleDefinition, id string) {
	if sample == nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = &id
}

// SetDarkplaneSampleIDIfAbsent sets the dash0.com/id label of a sample only when it has none.
func SetDarkplaneSampleIDIfAbsent(sample *SampleDefinition, id string) {
	if sample == nil || sample.Metadata.Labels.Dash0Comid != nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = &id
}

// ClearDarkplaneSampleID removes the dash0.com/id label of a sample and keeps its origin.
func ClearDarkplaneSampleID(sample *SampleDefinition) {
	if sample == nil {
		return
	}
	sample.Metadata.Labels.Dash0Comid = nil
}

var _ AssetMetadata = (*SampleDefinition)(nil)

func (sample *SampleDefinition) GetOrigin() string { return GetDarkplaneSampleOrigin(sample) }
func (sample *SampleDefinition) GetID() string     { return GetDarkplaneSampleID(sample) }
func (sample *SampleDefinition) GetName() string   { return GetDarkplaneSampleName(sample) }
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
