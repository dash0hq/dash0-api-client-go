package dash0

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// ListDashboards retrieves all dashboards.
func (c *client) ListDashboards(ctx context.Context, dataset *string) ([]*DashboardApiListItem, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &GetApiDashboardsParams{
		Dataset: dataset,
	}
	resp, err := c.inner.GetApiDashboardsWithResponse(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: list dashboards failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return toPointerSlice(*resp.JSON200), nil
}

// GetDashboard retrieves a dashboard by origin or ID.
func (c *client) GetDashboard(ctx context.Context, originOrID string, dataset *string) (*DashboardDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &GetApiDashboardsOriginOrIdParams{
		Dataset: dataset,
	}
	resp, err := c.inner.GetApiDashboardsOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: get dashboard failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return resp.JSON200, nil
}

// CreateDashboard creates a new dashboard.
func (c *client) CreateDashboard(ctx context.Context, dashboard *DashboardDefinition, dataset *string) (*DashboardDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &PostApiDashboardsParams{
		Dataset: dataset,
	}
	resp, err := c.inner.PostApiDashboardsWithResponse(ctx, params, *dashboard)
	if err != nil {
		return nil, fmt.Errorf("dash0: create dashboard failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusCreated {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 != nil {
		return resp.JSON200, nil
	}
	var created DashboardDefinition
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		return nil, fmt.Errorf("dash0: failed to parse dashboard response: %w", err)
	}
	return &created, nil
}

// UpdateDashboard updates an existing dashboard.
// Under [WithDryRun] it runs every check of the update and stores nothing.
func (c *client) UpdateDashboard(ctx context.Context, originOrID string, dashboard *DashboardDefinition, dataset *string) (*DashboardDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &PutApiDashboardsOriginOrIdParams{
		DryRun:  dryRunParam(ctx),
		Dataset: dataset,
	}
	resp, err := c.inner.PutApiDashboardsOriginOrIdWithResponse(ctx, originOrID, params, *dashboard)
	if err != nil {
		return nil, fmt.Errorf("dash0: update dashboard failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return resp.JSON200, nil
}

// DeleteDashboard deletes a dashboard by origin or ID.
// Under [WithDryRun] it runs every check of the delete and deletes nothing.
func (c *client) DeleteDashboard(ctx context.Context, originOrID string, dataset *string) error {
	if err := c.requireAPI(); err != nil {
		return err
	}
	params := &DeleteApiDashboardsOriginOrIdParams{
		DryRun:  dryRunParam(ctx),
		Dataset: dataset,
	}
	resp, err := c.inner.DeleteApiDashboardsOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return fmt.Errorf("dash0: delete dashboard failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusNoContent {
		return newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return nil
}

// ListDashboardsIter returns an iterator over all dashboards.
// This is a convenience wrapper around ListDashboards for consistent iteration patterns.
func (c *client) ListDashboardsIter(ctx context.Context, dataset *string) *Iter[DashboardApiListItem] {
	items, err := c.ListDashboards(ctx, dataset)
	if err != nil {
		return newIterWithError[DashboardApiListItem](err)
	}
	return newIter(items, false, nil, nil)
}

// StripDashboardServerFields removes server-generated metadata fields from a dashboard definition.
func StripDashboardServerFields(dashboard *DashboardDefinition) {
	if dashboard == nil {
		return
	}
	if dashboard.Metadata.Annotations != nil {
		dashboard.Metadata.Annotations.Dash0ComdeletedAt = nil
		dashboard.Metadata.Annotations.Dash0ComexpiresAt = nil
	}
	dashboard.Metadata.CreatedAt = nil
	dashboard.Metadata.UpdatedAt = nil
	dashboard.Metadata.Version = nil
	if dashboard.Metadata.Dash0Extensions != nil {
		dashboard.Metadata.Dash0Extensions.Dataset = nil
	}
	if dashboard.Metadata.Labels != nil {
		dashboard.Metadata.Labels.Dash0Comid = nil
	}
}

// ClearDashboardID removes the ID from a dashboard definition, both the dash0.com/id label and metadata.dash0Extensions.id.
func ClearDashboardID(dashboard *DashboardDefinition) {
	if dashboard == nil {
		return
	}
	if dashboard.Metadata.Labels != nil {
		dashboard.Metadata.Labels.Dash0Comid = nil
	}
	if dashboard.Metadata.Dash0Extensions != nil {
		dashboard.Metadata.Dash0Extensions.Id = nil
	}
}

// GetDashboardFolderPath extracts the folder path from a dashboard definition.
func GetDashboardFolderPath(dashboard *DashboardDefinition) string {
	if dashboard == nil || dashboard.Metadata.Annotations == nil || dashboard.Metadata.Annotations.Dash0ComfolderPath == nil {
		return ""
	}
	return *dashboard.Metadata.Annotations.Dash0ComfolderPath
}

// SetDashboardFolderPath sets the folder path on a dashboard definition,
// initializing the annotations struct if needed.
func SetDashboardFolderPath(dashboard *DashboardDefinition, folderPath string) {
	if dashboard == nil {
		return
	}
	if dashboard.Metadata.Annotations == nil {
		dashboard.Metadata.Annotations = &DashboardAnnotations{}
	}
	dashboard.Metadata.Annotations.Dash0ComfolderPath = &folderPath
}

// GetDashboardDataset extracts the dataset from a dashboard definition.
func GetDashboardDataset(dashboard *DashboardDefinition) string {
	if dashboard == nil || dashboard.Metadata.Dash0Extensions == nil || dashboard.Metadata.Dash0Extensions.Dataset == nil {
		return ""
	}
	return *dashboard.Metadata.Dash0Extensions.Dataset
}

// SetDashboardDataset sets the dataset on a dashboard definition, initializing
// the dash0Extensions struct if needed.
func SetDashboardDataset(dashboard *DashboardDefinition, dataset string) {
	if dashboard == nil {
		return
	}
	if dashboard.Metadata.Dash0Extensions == nil {
		dashboard.Metadata.Dash0Extensions = &DashboardMetadataExtensions{}
	}
	ds := Dataset(dataset)
	dashboard.Metadata.Dash0Extensions.Dataset = &ds
}

// GetDashboardID extracts the ID from a dashboard definition.
// It returns the dash0.com/id label, or metadata.dash0Extensions.id when the label is absent.
func GetDashboardID(dashboard *DashboardDefinition) string {
	if dashboard != nil && dashboard.Metadata.Labels != nil && dashboard.Metadata.Labels.Dash0Comid != nil && *dashboard.Metadata.Labels.Dash0Comid != "" {
		return *dashboard.Metadata.Labels.Dash0Comid
	}
	if dashboard == nil || dashboard.Metadata.Dash0Extensions == nil || dashboard.Metadata.Dash0Extensions.Id == nil || *dashboard.Metadata.Dash0Extensions.Id == "" {
		return ""
	}
	return *dashboard.Metadata.Dash0Extensions.Id
}

// GetDashboardName extracts the display name from a dashboard definition.
func GetDashboardName(dashboard *DashboardDefinition) string {
	if dashboard == nil || dashboard.Spec == nil {
		return ""
	}
	display, ok := dashboard.Spec["display"].(map[string]any)
	if !ok {
		return ""
	}
	name, ok := display["name"].(string)
	if !ok {
		return ""
	}
	return name
}

// SetDashboardID sets the ID on a dashboard definition, initializing the
// dash0Extensions struct if needed.
func SetDashboardID(dashboard *DashboardDefinition, id string) {
	if dashboard == nil {
		return
	}
	// The dash0.com/id label is server-set and POST rejects it, so drop it rather than write the new id there.
	if dashboard.Metadata.Labels != nil {
		dashboard.Metadata.Labels.Dash0Comid = nil
	}
	if dashboard.Metadata.Dash0Extensions == nil {
		dashboard.Metadata.Dash0Extensions = &DashboardMetadataExtensions{}
	}
	dashboard.Metadata.Dash0Extensions.Id = &id
}

// SetDashboardIDIfAbsent sets the ID on a dashboard definition only if it is
// not already set, initializing the dash0Extensions struct if needed.
// A dash0.com/id label counts as a set ID.
func SetDashboardIDIfAbsent(dashboard *DashboardDefinition, id string) {
	if dashboard == nil {
		return
	}
	if dashboard.Metadata.Labels != nil && dashboard.Metadata.Labels.Dash0Comid != nil && *dashboard.Metadata.Labels.Dash0Comid != "" {
		return
	}
	if dashboard.Metadata.Dash0Extensions == nil {
		dashboard.Metadata.Dash0Extensions = &DashboardMetadataExtensions{}
	}
	if dashboard.Metadata.Dash0Extensions.Id == nil {
		dashboard.Metadata.Dash0Extensions.Id = &id
	}
}

var _ AssetMetadata = (*DashboardDefinition)(nil)

// GetOrigin returns the dash0.com/origin label.
// It does not fall back to the deprecated metadata.dash0Extensions.origin.
func (dashboard *DashboardDefinition) GetOrigin() string {
	if dashboard == nil || dashboard.Metadata.Labels == nil || dashboard.Metadata.Labels.Dash0Comorigin == nil {
		return ""
	}
	return *dashboard.Metadata.Labels.Dash0Comorigin
}
func (dashboard *DashboardDefinition) GetID() string           { return GetDashboardID(dashboard) }
func (dashboard *DashboardDefinition) GetName() string         { return GetDashboardName(dashboard) }
func (*DashboardDefinition) UpsertKeys() (byOrigin, byID bool) { return true, true }
