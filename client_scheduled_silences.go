package dash0

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

const scheduledSilencesPageLimit = 200

func (c *client) ListScheduledSilences(ctx context.Context, dataset *string, opts ...ListOption) ([]*ScheduledSilenceDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	options := NewListOptions(opts...)
	if err := options.requireOnly("list scheduled silences", filterScheduledSilenceState); err != nil {
		return nil, err
	}
	var all []ScheduledSilenceDefinition
	for {
		params := &GetApiScheduledSilencesParams{
			Dataset: dataset,
			Limit:   Ptr(scheduledSilencesPageLimit),
			Status:  options.ScheduledSilenceState,
		}
		if len(all) > 0 {
			params.Offset = Ptr(len(all))
		}
		resp, err := c.inner.GetApiScheduledSilencesWithResponse(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("dash0: list scheduled silences failed: %w", err)
		}
		if resp.StatusCode() != http.StatusOK {
			return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
		}
		if resp.JSON200 == nil {
			return nil, fmt.Errorf("dash0: unexpected nil response")
		}
		page := resp.JSON200.ScheduledSilences
		all = append(all, page...)
		if !BoolValue(resp.JSON200.HasMore) {
			break
		}
		if len(page) == 0 {
			return nil, fmt.Errorf("dash0: list scheduled silences failed: server reported more results but returned an empty page at offset %d", len(all))
		}
	}
	return toPointerSlice(all), nil
}

// GetScheduledSilence also returns a deleted scheduled silence, with dash0.com/deleted-at set, until the server purges it.
func (c *client) GetScheduledSilence(ctx context.Context, originOrID string, dataset *string) (*ScheduledSilenceDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &GetApiScheduledSilencesOriginOrIdParams{Dataset: dataset}
	resp, err := c.inner.GetApiScheduledSilencesOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: get scheduled silence failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// CreateScheduledSilence fails if the definition carries a dash0.com/id label; remove it with [ClearScheduledSilenceID].
func (c *client) CreateScheduledSilence(ctx context.Context, silence *ScheduledSilenceDefinition, dataset *string) (*ScheduledSilenceDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if silence == nil {
		return nil, fmt.Errorf("dash0: create scheduled silence requires a non-nil scheduled silence")
	}
	params := &PostApiScheduledSilencesParams{Dataset: dataset}
	resp, err := c.inner.PostApiScheduledSilencesWithResponse(ctx, params, withEmptyScheduledSilenceLists(silence))
	if err != nil {
		return nil, fmt.Errorf("dash0: create scheduled silence failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// UpdateScheduledSilence creates the scheduled silence if the origin is unknown, and restores a deleted one.
// If the definition carries a dash0.com/version label, the update fails unless that is the latest version.
func (c *client) UpdateScheduledSilence(ctx context.Context, originOrID string, silence *ScheduledSilenceDefinition, dataset *string) (*ScheduledSilenceDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if silence == nil {
		return nil, fmt.Errorf("dash0: update scheduled silence requires a non-nil scheduled silence")
	}
	params := &PutApiScheduledSilencesOriginOrIdParams{Dataset: dataset}
	resp, err := c.inner.PutApiScheduledSilencesOriginOrIdWithResponse(ctx, originOrID, params, withEmptyScheduledSilenceLists(silence))
	if err != nil {
		return nil, fmt.Errorf("dash0: update scheduled silence failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

func (c *client) DeleteScheduledSilence(ctx context.Context, originOrID string, dataset *string) error {
	if err := c.requireAPI(); err != nil {
		return err
	}
	params := &DeleteApiScheduledSilencesOriginOrIdParams{Dataset: dataset}
	resp, err := c.inner.DeleteApiScheduledSilencesOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return fmt.Errorf("dash0: delete scheduled silence failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusNoContent {
		return newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return nil
}

func (c *client) ListScheduledSilencesIter(ctx context.Context, dataset *string, opts ...ListOption) *Iter[ScheduledSilenceDefinition] {
	items, err := c.ListScheduledSilences(ctx, dataset, opts...)
	if err != nil {
		return newIterWithError[ScheduledSilenceDefinition](err)
	}
	return newIter(items, false, nil, nil)
}

func (c *client) PreviewScheduledSilence(ctx context.Context, request *ScheduledSilencePreviewRequest, dataset *string) (*ScheduledSilencePreviewResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if request == nil {
		return nil, fmt.Errorf("dash0: preview scheduled silence requires a non-nil request")
	}
	ctx = withIdempotent(ctx)
	params := &PostApiScheduledSilencesPreviewParams{Dataset: dataset}
	body := *request
	body.Schedule = withEmptySkipDates(body.Schedule)
	resp, err := c.inner.PostApiScheduledSilencesPreviewWithResponse(ctx, params, body)
	if err != nil {
		return nil, fmt.Errorf("dash0: preview scheduled silence failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}

// withEmptyScheduledSilenceLists replaces nil lists, which would be sent as null and which the spec does not allow.
func withEmptyScheduledSilenceLists(silence *ScheduledSilenceDefinition) ScheduledSilenceDefinition {
	body := *silence
	if body.Spec.Filter == nil {
		body.Spec.Filter = FilterCriteria{}
	}
	body.Spec.Schedule = withEmptySkipDates(body.Spec.Schedule)
	return body
}

func withEmptySkipDates(schedule ScheduledSilenceSchedule) ScheduledSilenceSchedule {
	if schedule.SkipDates != nil && *schedule.SkipDates == nil {
		schedule.SkipDates = &[]openapi_types.Date{}
	}
	return schedule
}

// StripScheduledSilenceServerFields prepares a fetched scheduled silence for a write.
// It also removes the dataset label, and the version label that lets [Client.UpdateScheduledSilence] detect a conflicting change.
func StripScheduledSilenceServerFields(silence *ScheduledSilenceDefinition) {
	if silence == nil {
		return
	}
	silence.Status = nil
	if silence.Metadata.Annotations != nil {
		silence.Metadata.Annotations.Dash0ComcreatedAt = nil
		silence.Metadata.Annotations.Dash0ComcreatedBy = nil
		silence.Metadata.Annotations.Dash0ComcreatorAvatarUrl = nil
		silence.Metadata.Annotations.Dash0ComcreatorName = nil
		silence.Metadata.Annotations.Dash0ComdeletedAt = nil
		silence.Metadata.Annotations.Dash0ComupdatedAt = nil
	}
	if silence.Metadata.Labels != nil {
		silence.Metadata.Labels.Dash0Comid = nil
		silence.Metadata.Labels.Dash0Comversion = nil
		silence.Metadata.Labels.Dash0Comsource = nil
		silence.Metadata.Labels.Dash0Comdataset = nil
	}
}

func ClearScheduledSilenceID(silence *ScheduledSilenceDefinition) {
	if silence == nil || silence.Metadata.Labels == nil {
		return
	}
	silence.Metadata.Labels.Dash0Comid = nil
}

func GetScheduledSilenceID(silence *ScheduledSilenceDefinition) string {
	if silence == nil || silence.Metadata.Labels == nil {
		return ""
	}
	return StringValue(silence.Metadata.Labels.Dash0Comid)
}

func GetScheduledSilenceOrigin(silence *ScheduledSilenceDefinition) string {
	if silence == nil || silence.Metadata.Labels == nil {
		return ""
	}
	return StringValue(silence.Metadata.Labels.Dash0Comorigin)
}

func GetScheduledSilenceDataset(silence *ScheduledSilenceDefinition) string {
	if silence == nil || silence.Metadata.Labels == nil {
		return ""
	}
	return StringValue(silence.Metadata.Labels.Dash0Comdataset)
}

// GetScheduledSilenceName returns the display name, or metadata.name if the display name is absent or blank.
func GetScheduledSilenceName(silence *ScheduledSilenceDefinition) string {
	if silence == nil {
		return ""
	}
	if silence.Metadata.Annotations != nil {
		if name := StringValue(silence.Metadata.Annotations.Dash0ComdisplayName); strings.TrimSpace(name) != "" {
			return name
		}
	}
	return StringValue(silence.Metadata.Name)
}

func SetScheduledSilenceDataset(silence *ScheduledSilenceDefinition, dataset string) {
	if silence == nil {
		return
	}
	if silence.Metadata.Labels == nil {
		silence.Metadata.Labels = &ScheduledSilenceLabels{}
	}
	silence.Metadata.Labels.Dash0Comdataset = &dataset
}

func SetScheduledSilenceID(silence *ScheduledSilenceDefinition, id string) {
	if silence == nil {
		return
	}
	if silence.Metadata.Labels == nil {
		silence.Metadata.Labels = &ScheduledSilenceLabels{}
	}
	silence.Metadata.Labels.Dash0Comid = &id
}

func SetScheduledSilenceIDIfAbsent(silence *ScheduledSilenceDefinition, id string) {
	if silence == nil || (silence.Metadata.Labels != nil && silence.Metadata.Labels.Dash0Comid != nil) {
		return
	}
	SetScheduledSilenceID(silence, id)
}

var _ AssetMetadata = (*ScheduledSilenceDefinition)(nil)

func (silence *ScheduledSilenceDefinition) GetOrigin() string {
	return GetScheduledSilenceOrigin(silence)
}
func (silence *ScheduledSilenceDefinition) GetID() string             { return GetScheduledSilenceID(silence) }
func (silence *ScheduledSilenceDefinition) GetName() string           { return GetScheduledSilenceName(silence) }
func (*ScheduledSilenceDefinition) UpsertKeys() (byOrigin, byID bool) { return true, true }
