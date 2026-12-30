package dash0

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// CheckRuleDefinition is a check rule as a monitoring.coreos.com/v1 PrometheusRule with exactly one group that holds exactly one alerting rule.
// The API names the check rule "<group name> - <alert>", or "<alert>" when both are the same.
// Dash0 settings are annotations on the alerting rule: [AnnotationThresholdCritical], [AnnotationThresholdDegraded], [AnnotationPrometheusRuleEnabled], dash0.com/on-no-data, and the detector annotations such as [AnnotationBaselineDirection].
// The API merges metadata.annotations into the rule's annotations, and the rule's keys win.
//
// It has the same fields as [RecordingRule], so a PrometheusRule parsed as one converts to the other with CheckRuleDefinition(rule).
type CheckRuleDefinition generatedPrometheusRule

// ListCheckRules retrieves all PromQL check rules.
// It uses /api/alerting/check-rules, whose list leaves out SQL check rules and keeps this item type.
// Pass [WithOriginPrefix] to restrict the result to check rules whose origin starts with a given prefix.
// Any other [ListOption] filter returns an error, because the endpoint does not support it.
func (c *client) ListCheckRules(ctx context.Context, dataset *string, opts ...ListOption) ([]*PrometheusAlertRuleApiListItem, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	options := NewListOptions(opts...)
	if err := options.requireOnly("list check rules", filterOriginPrefix); err != nil {
		return nil, err
	}
	params := &GetApiAlertingCheckRulesParams{
		Dataset:      dataset,
		OriginPrefix: options.OriginPrefix,
	}
	resp, err := c.inner.GetApiAlertingCheckRulesWithResponse(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: list check rules failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return toPointerSlice(*resp.JSON200), nil
}

// GetCheckRule retrieves a PromQL check rule by origin or ID.
// It returns an error for a SQL check rule, which a [CheckRuleDefinition] cannot hold.
// A deleted check rule is returned with the dash0.com/deleted-at annotation in its metadata.
func (c *client) GetCheckRule(ctx context.Context, originOrID string, dataset *string) (*CheckRuleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &GetApiCheckRulesOriginOrIdParams{
		Dataset: dataset,
	}
	resp, err := c.inner.GetApiCheckRulesOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return nil, fmt.Errorf("dash0: get check rule failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	// The endpoint also returns SQL check rules, and decoding one as a PrometheusRule drops its query.
	if resp.JSON200.Kind != PrometheusRuleKindPrometheusRule {
		return nil, fmt.Errorf("dash0: check rule %q has the unsupported kind %q, want %q", originOrID, resp.JSON200.Kind, PrometheusRuleKindPrometheusRule)
	}
	return (*CheckRuleDefinition)(resp.JSON200), nil
}

// CreateCheckRule creates a new check rule.
// The API rejects a rule that sets the dash0.com/id label, so clear it with [ClearCheckRuleID] first.
// A dash0.com/origin that belongs to a SQL check rule is a conflict.
func (c *client) CreateCheckRule(ctx context.Context, rule *CheckRuleDefinition, dataset *string) (*CheckRuleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &PostApiCheckRulesParams{
		Dataset: dataset,
	}
	resp, err := c.inner.PostApiCheckRulesWithResponse(ctx, params, generatedPrometheusRule(*rule))
	if err != nil {
		return nil, fmt.Errorf("dash0: create check rule failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusCreated {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 != nil {
		return (*CheckRuleDefinition)(resp.JSON200), nil
	}
	var created CheckRuleDefinition
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		return nil, fmt.Errorf("dash0: failed to parse check rule response: %w", err)
	}
	return &created, nil
}

// UpdateCheckRule creates or replaces the check rule with the given origin or ID.
// A PUT to a deleted check rule restores it.
// An origin or ID that belongs to a SQL check rule is a conflict.
// Under [WithDryRun] it runs every check of the update and stores nothing.
func (c *client) UpdateCheckRule(ctx context.Context, originOrID string, rule *CheckRuleDefinition, dataset *string) (*CheckRuleDefinition, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	params := &PutApiCheckRulesOriginOrIdParams{
		Dataset: dataset,
		DryRun:  dryRunParam(ctx),
	}
	resp, err := c.inner.PutApiCheckRulesOriginOrIdWithResponse(ctx, originOrID, params, generatedPrometheusRule(*rule))
	if err != nil {
		return nil, fmt.Errorf("dash0: update check rule failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return (*CheckRuleDefinition)(resp.JSON200), nil
}

// DeleteCheckRule deletes a check rule by origin or ID, including a SQL check rule.
// Under [WithDryRun] it runs every check of the delete and deletes nothing.
func (c *client) DeleteCheckRule(ctx context.Context, originOrID string, dataset *string) error {
	if err := c.requireAPI(); err != nil {
		return err
	}
	params := &DeleteApiCheckRulesOriginOrIdParams{
		Dataset: dataset,
		DryRun:  dryRunParam(ctx),
	}
	resp, err := c.inner.DeleteApiCheckRulesOriginOrIdWithResponse(ctx, originOrID, params)
	if err != nil {
		return fmt.Errorf("dash0: delete check rule failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusNoContent {
		return newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	return nil
}

// ListCheckRulesIter returns an iterator over all check rules.
// This is a convenience wrapper around ListCheckRules for consistent iteration patterns.
func (c *client) ListCheckRulesIter(ctx context.Context, dataset *string, opts ...ListOption) *Iter[PrometheusAlertRuleApiListItem] {
	items, err := c.ListCheckRules(ctx, dataset, opts...)
	if err != nil {
		return newIterWithError[PrometheusAlertRuleApiListItem](err)
	}
	return newIter(items, false, nil, nil)
}

// StripCheckRuleServerFields removes server-generated fields from a check rule definition.
// It removes the dash0.com/id, dash0.com/dataset, dash0.com/version, and dash0.com/source labels and the dash0.com/created-at, dash0.com/updated-at, and dash0.com/deleted-at annotations from the metadata.
// It keeps the dash0.com/origin label and the dash0.com/folder-path and dash0.com/sharing annotations.
// It also removes dash0.com/origin from the alerting rules' labels: those are Prometheus alert labels, copied onto every alert the rule emits, not the rule's origin.
// When this leaves the metadata labels or annotations empty, it sets them to nil.
func StripCheckRuleServerFields(rule *CheckRuleDefinition) {
	if rule == nil {
		return
	}
	if labels := rule.Metadata.Labels; labels != nil {
		for _, key := range []string{LabelID, LabelDataset, LabelVersion, LabelSource} {
			delete(*labels, key)
		}
		if len(*labels) == 0 {
			rule.Metadata.Labels = nil
		}
	}
	if annotations := rule.Metadata.Annotations; annotations != nil {
		for _, key := range []string{"dash0.com/created-at", "dash0.com/updated-at", "dash0.com/deleted-at"} {
			delete(*annotations, key)
		}
		if len(*annotations) == 0 {
			rule.Metadata.Annotations = nil
		}
	}
	for i := range rule.Spec.Groups {
		for j := range rule.Spec.Groups[i].Rules {
			if labels := rule.Spec.Groups[i].Rules[j].Labels; labels != nil {
				delete(*labels, LabelOrigin)
			}
		}
	}
}

// ClearCheckRuleID removes the dash0.com/id label from a check rule definition.
func ClearCheckRuleID(rule *CheckRuleDefinition) {
	if rule == nil || rule.Metadata.Labels == nil {
		return
	}
	delete(*rule.Metadata.Labels, LabelID)
}

// GetCheckRuleDataset returns the dash0.com/dataset label of a check rule definition.
func GetCheckRuleDataset(rule *CheckRuleDefinition) string {
	if rule == nil || rule.Metadata.Labels == nil {
		return ""
	}
	return (*rule.Metadata.Labels)[LabelDataset]
}

// SetCheckRuleDataset sets the dash0.com/dataset label on a check rule definition.
func SetCheckRuleDataset(rule *CheckRuleDefinition, dataset string) {
	if rule == nil {
		return
	}
	setCheckRuleLabel(rule, LabelDataset, dataset)
}

// GetCheckRuleID returns the dash0.com/id label of a check rule definition: the ID the server assigned.
// The origin is in [CheckRuleDefinition.GetOrigin].
func GetCheckRuleID(rule *CheckRuleDefinition) string {
	if rule == nil || rule.Metadata.Labels == nil {
		return ""
	}
	return (*rule.Metadata.Labels)[LabelID]
}

// GetCheckRuleName returns the name Dash0 shows for a check rule: "<group name> - <alert>", or "<alert>" when both are the same.
// It returns metadata.name when the definition does not hold exactly one group with exactly one alerting rule.
func GetCheckRuleName(rule *CheckRuleDefinition) string {
	if rule == nil {
		return ""
	}
	if len(rule.Spec.Groups) != 1 || len(rule.Spec.Groups[0].Rules) != 1 || rule.Spec.Groups[0].Rules[0].Alert == nil {
		return rule.Metadata.Name
	}
	group, alert := rule.Spec.Groups[0].Name, *rule.Spec.Groups[0].Rules[0].Alert
	if group == alert {
		return alert
	}
	return group + " - " + alert
}

// SetCheckRuleID sets the dash0.com/id label on a check rule definition.
func SetCheckRuleID(rule *CheckRuleDefinition, id string) {
	if rule == nil {
		return
	}
	setCheckRuleLabel(rule, LabelID, id)
}

// SetCheckRuleIDIfAbsent sets the dash0.com/id label on a check rule definition only if it is
// not already set.
func SetCheckRuleIDIfAbsent(rule *CheckRuleDefinition, id string) {
	if rule == nil {
		return
	}
	if rule.Metadata.Labels != nil {
		if _, ok := (*rule.Metadata.Labels)[LabelID]; ok {
			return
		}
	}
	setCheckRuleLabel(rule, LabelID, id)
}

func setCheckRuleLabel(rule *CheckRuleDefinition, key, value string) {
	if rule.Metadata.Labels == nil {
		rule.Metadata.Labels = &map[string]string{}
	}
	(*rule.Metadata.Labels)[key] = value
}

var _ AssetMetadata = (*CheckRuleDefinition)(nil)

func (rule *CheckRuleDefinition) GetOrigin() string {
	if rule == nil || rule.Metadata.Labels == nil {
		return ""
	}
	return (*rule.Metadata.Labels)[LabelOrigin]
}
func (rule *CheckRuleDefinition) GetID() string                { return GetCheckRuleID(rule) }
func (rule *CheckRuleDefinition) GetName() string              { return GetCheckRuleName(rule) }
func (*CheckRuleDefinition) UpsertKeys() (byOrigin, byID bool) { return true, true }
