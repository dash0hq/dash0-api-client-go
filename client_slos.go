package dash0

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// sloDisplayNameAnnotation is the annotation key that carries the SLO display
// name. It lives in the annotations map rather than as a typed field, so it is
// read and written through SloAnnotations.Get/Set (AdditionalProperties).
const sloDisplayNameAnnotation = "dash0.com/display-name"

const sloWindowStartAnnotation = "dash0.com/window-start"

// ListSLOs retrieves all SLOs.
// Pass [WithOriginPrefix] to restrict the result to SLOs whose origin starts with a given prefix.
// Any other [ListOption] filter returns an error, because the endpoint does not support it.
func (c *client) ListSLOs(ctx context.Context, dataset *string, opts ...ListOption) ([]*SloDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	options := NewListOptions(opts...)
	if err := options.requireOnly("list SLOs", filterOriginPrefix); err != nil {
		return nil, err
	}
	params := &GetApiSlosParams{
		Dataset:      dataset,
		OriginPrefix: options.OriginPrefix,
	}
	resp, err := c.inner.GetApiSlosWithResponse(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: list SLOs failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return toPointerSlice(*resp.JSON200), nil
}

// GetSLO retrieves an SLO by origin or ID.
func (c *client) GetSLO(ctx context.Context, originOrID string, dataset *string) (*SloDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &GetApiSlosOriginOrIdParams{
		Dataset: dataset,
	}
	resp, err := c.inner.GetApiSlosOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: get SLO failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return resp.JSON200, nil
}

// CreateSLO creates a new SLO.
func (c *client) CreateSLO(ctx context.Context, slo *SloDefinition, dataset *string) (*SloDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &PostApiSlosParams{
		Dataset: dataset,
	}
	resp, err := c.inner.PostApiSlosWithResponse(ctx, params, *slo)
	if err != nil {
		return nil, fmt.Errorf("dash0: create SLO failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusCreated {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}
	var created SloDefinition
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		return nil, fmt.Errorf("dash0: failed to parse SLO response: %w", err)
	}
	return &created, nil
}

// UpdateSLO updates an existing SLO (create-or-replace).
// Under [WithDryRun] it runs every check of the update and stores nothing.
func (c *client) UpdateSLO(ctx context.Context, originOrID string, slo *SloDefinition, dataset *string) (*SloDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &PutApiSlosOriginOrIdParams{
		DryRun:  dryRunParam(ctx),
		Dataset: dataset,
	}
	resp, err := c.inner.PutApiSlosOriginOrIdWithResponse(ctx, originOrID, params, *slo)
	if err != nil {
		return nil, fmt.Errorf("dash0: update SLO failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return resp.JSON200, nil
}

// DeleteSLO deletes an SLO by origin or ID.
// Under [WithDryRun] it runs every check of the delete and deletes nothing.
func (c *client) DeleteSLO(ctx context.Context, originOrID string, dataset *string) error {
	if err := c.requireAPI(); err != nil {
		return err
	}
	params := &DeleteApiSlosOriginOrIdParams{
		DryRun:  dryRunParam(ctx),
		Dataset: dataset,
	}
	resp, err := c.inner.DeleteApiSlosOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return fmt.Errorf("dash0: delete SLO failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusNoContent {
		return newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return nil
}

// ListSLOsIter returns an iterator over all SLOs.
// This is a convenience wrapper around ListSLOs for consistent iteration patterns.
func (c *client) ListSLOsIter(ctx context.Context, dataset *string, opts ...ListOption) *Iter[SloDefinition] {
	items, err := c.ListSLOs(ctx, dataset, opts...)
	if err != nil {
		return newIterWithError[SloDefinition](err)
	}
	return newIter(items, false, nil, nil)
}

// StripSLOServerFields removes server-generated fields from an SLO definition.
//
// This includes dash0.com/id: unlike dashboards, views, check rules, and
// synthetic checks — whose ids are client-settable upsert keys and therefore
// user intent — SLO ids are assigned by the server (`slo_<ulid>`) and cannot be
// chosen by a caller. The id is server-managed metadata, so it is stripped here
// alongside version/dataset/source, matching StripSpamFilterServerFields,
// StripNotificationChannelServerFields, StripRecordingRuleServerFields, and
// StripTeamServerFields, which all clear their (likewise non-client-settable)
// ids.
//
// dash0.com/origin is kept, as [StripTeamServerFields] keeps a team's origin,
// so a stripped SLO still carries the origin a caller upserts it by. The API
// ignores dash0.com/* labels in an SLO request body, so the caller passes the
// origin in the PUT /api/slos/{originOrId} path, see [Client.UpdateSLO].
//
// The read-only annotations dash0.com/built-in-alert-enabled and dash0.com/window-start are removed too.
// dash0.com/window-start has no typed field, because the published API spec hides it, so it is removed from AdditionalProperties.
// The API's own SLO schema marks it "Set by the server; read-only", and the API ignores it in a request body.
// dash0.com/enable-default-check-rules is kept, because the caller sets it to turn the built-in check rule on or off.
//
// User-defined (non-dash0.com/*) labels and annotations are preserved.
//
// Callers that need the id must read it (via [GetSLOID]) before calling this.
func StripSLOServerFields(slo *SloDefinition) {
	if slo == nil {
		return
	}
	if slo.Metadata.Annotations != nil {
		slo.Metadata.Annotations.Dash0ComcreatedAt = nil
		slo.Metadata.Annotations.Dash0ComupdatedAt = nil
		slo.Metadata.Annotations.Dash0ComdeletedAt = nil
		slo.Metadata.Annotations.Dash0CombuiltInAlertEnabled = nil
		delete(slo.Metadata.Annotations.AdditionalProperties, sloWindowStartAnnotation)
	}
	if slo.Metadata.Labels != nil {
		slo.Metadata.Labels.Dash0Comid = nil
		slo.Metadata.Labels.Dash0Comversion = nil
		slo.Metadata.Labels.Dash0Comdataset = nil
		slo.Metadata.Labels.Dash0Comsource = nil
	}
}

// ClearSLOID removes the ID from an SLO definition.
func ClearSLOID(slo *SloDefinition) {
	if slo == nil {
		return
	}
	if slo.Metadata.Labels != nil {
		slo.Metadata.Labels.Dash0Comid = nil
	}
}

// GetSLODataset extracts the dataset from an SLO definition.
func GetSLODataset(slo *SloDefinition) string {
	if slo == nil || slo.Metadata.Labels == nil || slo.Metadata.Labels.Dash0Comdataset == nil {
		return ""
	}
	return *slo.Metadata.Labels.Dash0Comdataset
}

// SetSLODataset sets the dataset on an SLO definition, initializing the labels
// struct if needed.
func SetSLODataset(slo *SloDefinition, dataset string) {
	if slo == nil {
		return
	}
	if slo.Metadata.Labels == nil {
		slo.Metadata.Labels = &SloLabels{}
	}
	slo.Metadata.Labels.Dash0Comdataset = &dataset
}

// GetSLOID extracts the ID from an SLO definition.
func GetSLOID(slo *SloDefinition) string {
	if slo == nil || slo.Metadata.Labels == nil || slo.Metadata.Labels.Dash0Comid == nil {
		return ""
	}
	return *slo.Metadata.Labels.Dash0Comid
}

// GetSLOOrigin extracts the dash0.com/origin label from an SLO definition.
// Returns the empty string when the SLO is nil, has no labels, or the label
// is unset.
//
// SLO ids are server-assigned, so origin is the only identifier a
// hand-authored document can pin, and it doubles as the upsert key.
func GetSLOOrigin(slo *SloDefinition) string {
	if slo == nil || slo.Metadata.Labels == nil || slo.Metadata.Labels.Dash0Comorigin == nil {
		return ""
	}
	return *slo.Metadata.Labels.Dash0Comorigin
}

// GetSLOName extracts the display name from an SLO definition, reading the
// dash0.com/display-name annotation and falling back to metadata.name when it
// is not set.
func GetSLOName(slo *SloDefinition) string {
	if slo == nil {
		return ""
	}
	if slo.Metadata.Annotations != nil {
		if name, ok := slo.Metadata.Annotations.Get(sloDisplayNameAnnotation); ok && name != "" {
			return name
		}
	}
	return slo.Metadata.Name
}

// SetSLOID sets the dash0.com/id label on an SLO definition, initializing the
// labels struct if needed.
func SetSLOID(slo *SloDefinition, id string) {
	if slo == nil {
		return
	}
	if slo.Metadata.Labels == nil {
		slo.Metadata.Labels = &SloLabels{}
	}
	slo.Metadata.Labels.Dash0Comid = &id
}

// SetSLOIDIfAbsent sets the dash0.com/id label on an SLO definition only if it
// is not already set, initializing the labels struct if needed.
func SetSLOIDIfAbsent(slo *SloDefinition, id string) {
	if slo == nil {
		return
	}
	if slo.Metadata.Labels == nil {
		slo.Metadata.Labels = &SloLabels{}
	}
	if slo.Metadata.Labels.Dash0Comid == nil {
		slo.Metadata.Labels.Dash0Comid = &id
	}
}

var _ AssetMetadata = (*SloDefinition)(nil)

func (slo *SloDefinition) GetOrigin() string             { return GetSLOOrigin(slo) }
func (slo *SloDefinition) GetID() string                 { return GetSLOID(slo) }
func (slo *SloDefinition) GetName() string               { return GetSLOName(slo) }
func (*SloDefinition) UpsertKeys() (byOrigin, byID bool) { return true, true }
