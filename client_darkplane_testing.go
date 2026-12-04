package dash0

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// darkplaneExperimentsPageLimit is the largest page the experiments endpoint accepts.
const darkplaneExperimentsPageLimit = 200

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

// ListDarkplaneExperiments returns every experiment (test run) of a repository, newest first, following the cursors.
// A non-empty executionMode returns only experiments of that mode.
func (c *client) ListDarkplaneExperiments(ctx context.Context, repositoryID string, executionMode ExperimentExecutionMode) ([]ExperimentDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	limit := darkplaneExperimentsPageLimit
	params := &GetApiDarkplaneRepositoriesRepositoryIdExperimentsParams{Limit: &limit}
	if executionMode != "" {
		params.ExecutionMode = &executionMode
	}
	var experiments []ExperimentDefinition
	for {
		resp, err := c.inner.GetApiDarkplaneRepositoriesRepositoryIdExperimentsWithResponse(ctx, repositoryID, params)
		if err != nil {
			return nil, fmt.Errorf("dash0: list Darkplane experiments failed: %w", err)
		}
		if resp.StatusCode() != http.StatusOK {
			return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
		}
		if resp.JSON200 == nil {
			return nil, fmt.Errorf("dash0: unexpected nil response")
		}
		page := resp.JSON200.Items
		experiments = append(experiments, page...)
		next := resp.JSON200.Cursors.After
		if next == nil || *next == "" {
			return experiments, nil
		}
		if len(page) == 0 {
			return nil, fmt.Errorf("dash0: list Darkplane experiments failed: server returned a cursor with an empty page after %d experiments", len(experiments))
		}
		if params.Cursor != nil && *params.Cursor == *next {
			return nil, fmt.Errorf("dash0: list Darkplane experiments failed: server returned the same cursor twice after %d experiments", len(experiments))
		}
		params.Cursor = next
	}
}

// GetDarkplaneExperiment retrieves an experiment with its progress, the settings it froze, and a summary of each pull-request result.
func (c *client) GetDarkplaneExperiment(ctx context.Context, experimentID string) (*GetExperimentResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if experimentID == "" {
		return nil, fmt.Errorf("dash0: experiment ID is required")
	}
	resp, err := c.inner.GetApiDarkplaneExperimentsExperimentIdWithResponse(ctx, experimentID)
	if err != nil {
		return nil, fmt.Errorf("dash0: get Darkplane experiment failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// GetDarkplaneExperimentResult retrieves one pull-request result of an experiment, with its full score breakdown and the feedback on the source evaluation.
func (c *client) GetDarkplaneExperimentResult(ctx context.Context, experimentID, resultID string) (*GetExperimentResultResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if experimentID == "" || resultID == "" {
		return nil, fmt.Errorf("dash0: experiment ID and result ID are required")
	}
	resp, err := c.inner.GetApiDarkplaneExperimentsExperimentIdResultsResultIdWithResponse(ctx, experimentID, resultID)
	if err != nil {
		return nil, fmt.Errorf("dash0: get Darkplane experiment result failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// GetDarkplaneExperimentAvailability returns the repository's current settings, their fingerprint, and what a run can cover.
// Pass the fingerprint as currentSettingsFingerprint to [Client.CreateDarkplaneExperiment].
// A non-empty sampleOriginOrID also counts the pull requests of that sample a replay can cover.
func (c *client) GetDarkplaneExperimentAvailability(ctx context.Context, repositoryID, sampleOriginOrID string) (*ExperimentAvailabilityResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	params := &GetApiDarkplaneRepositoriesRepositoryIdExperimentsAvailabilityParams{}
	if sampleOriginOrID != "" {
		params.SampleId = &sampleOriginOrID
	}
	resp, err := c.inner.GetApiDarkplaneRepositoriesRepositoryIdExperimentsAvailabilityWithResponse(ctx, repositoryID, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: get Darkplane experiment availability failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// CreateDarkplaneExperiment saves an experiment (test run) and starts it in the background.
// Poll [Client.GetDarkplaneExperiment] until its status is no longer pending or running.
// The server does not deduplicate a create and a run can be billed in AI credits, so the request is never replayed after an ambiguous failure.
// An empty request kind defaults to DarkplaneExperiment.
func (c *client) CreateDarkplaneExperiment(ctx context.Context, repositoryID string, request *CreateExperimentRequest) (*CreateExperimentResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	if request == nil {
		return nil, fmt.Errorf("dash0: create Darkplane experiment requires a non-nil request")
	}
	body, err := withEmptyExperimentSettingsLists(request)
	if err != nil {
		return nil, fmt.Errorf("dash0: create Darkplane experiment failed: %w", err)
	}
	resp, err := c.inner.PostApiDarkplaneRepositoriesRepositoryIdExperimentsWithResponse(ctx, repositoryID, body)
	if err != nil {
		return nil, fmt.Errorf("dash0: create Darkplane experiment failed: %w", err)
	}
	if resp.StatusCode() != http.StatusAccepted {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON202 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON202, nil
}

// withEmptyExperimentSettingsLists returns a copy of request with its default kind, whose draft settings send nil protectedPaths and softRiskCriteria as [].
// The spec types those arrays as non-nullable, so null would be rejected.
func withEmptyExperimentSettingsLists(request *CreateExperimentRequest) (CreateExperimentRequest, error) {
	body := *request
	if body.Kind == "" {
		body.Kind = ExperimentKindDarkplaneExperiment
	}
	spec, err := request.Spec.AsExperimentReplayCreateSpec()
	if err != nil {
		return body, fmt.Errorf("decode experiment spec: %w", err)
	}
	if spec.Configuration.Settings == nil {
		return body, nil
	}
	settings := withEmptyRepositorySettingsLists(*spec.Configuration.Settings)
	spec.Configuration.Settings = &settings
	if err := body.Spec.FromExperimentReplayCreateSpec(spec); err != nil {
		return body, fmt.Errorf("encode experiment spec: %w", err)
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

// GetDarkplaneExperimentID returns the dash0.com/id label of an experiment, or "" if absent.
func GetDarkplaneExperimentID(experiment *ExperimentDefinition) string {
	if experiment == nil || experiment.Metadata.Labels.Dash0Comid == nil {
		return ""
	}
	return *experiment.Metadata.Labels.Dash0Comid
}
