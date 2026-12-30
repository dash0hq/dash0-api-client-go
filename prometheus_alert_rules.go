package dash0

import (
	"fmt"
	"maps"
	"math"
	"strconv"
	"strings"
	"time"
)

// GetPrometheusRuleDataset extracts the dataset from a PrometheusRules definition.
func GetPrometheusRuleDataset(rule *PrometheusRules) string {
	if rule == nil || rule.Metadata.Labels == nil {
		return ""
	}
	return rule.Metadata.Labels[LabelDataset]
}

// SetPrometheusRuleDataset sets the dash0.com/dataset label on a PrometheusRules
// CRD, initializing the labels map if needed.
func SetPrometheusRuleDataset(rule *PrometheusRules, dataset string) {
	if rule == nil {
		return
	}
	if rule.Metadata.Labels == nil {
		rule.Metadata.Labels = map[string]string{}
	}
	rule.Metadata.Labels[LabelDataset] = dataset
}

// GetPrometheusRuleID extracts the ID from a PrometheusRules definition.
func GetPrometheusRuleID(rule *PrometheusRules) string {
	if rule == nil || rule.Metadata.Labels == nil {
		return ""
	}
	return rule.Metadata.Labels[LabelID]
}

// GetPrometheusRuleName extracts the name from a PrometheusRules definition.
func GetPrometheusRuleName(rule *PrometheusRules) string {
	if rule == nil {
		return ""
	}
	return rule.Metadata.Name
}

// ClearPrometheusRuleID removes the dash0.com/id label from a PrometheusRules CRD.
func ClearPrometheusRuleID(rule *PrometheusRules) {
	if rule == nil {
		return
	}
	if rule.Metadata.Labels != nil {
		delete(rule.Metadata.Labels, LabelID)
	}
}

// SetPrometheusRuleID sets the dash0.com/id label on a PrometheusRules CRD,
// initializing the labels map if needed.
func SetPrometheusRuleID(rule *PrometheusRules, id string) {
	if rule == nil {
		return
	}
	if rule.Metadata.Labels == nil {
		rule.Metadata.Labels = map[string]string{}
	}
	rule.Metadata.Labels[LabelID] = id
}

// SetPrometheusRuleIDIfAbsent sets the dash0.com/id label on a PrometheusRules
// CRD only if it is not already set, initializing the labels map if needed.
func SetPrometheusRuleIDIfAbsent(rule *PrometheusRules, id string) {
	if rule == nil {
		return
	}
	if rule.Metadata.Labels == nil {
		rule.Metadata.Labels = map[string]string{}
	}
	if _, ok := rule.Metadata.Labels[LabelID]; !ok {
		rule.Metadata.Labels[LabelID] = id
	}
}

// ConvertPrometheusAlertRuleToCheckRuleDefinition converts a flat check rule, such as a CheckRule document exported by an older dash0-cli, to the PrometheusRule that [Client.CreateCheckRule] and [Client.UpdateCheckRule] take.
//
// The name splits at its first " - " into the group name and the alert, and a name without " - " becomes both.
// The id becomes the dash0.com/origin label, because the flat API stores it as the origin; without an id, a dash0.com/origin alert label becomes it.
// The dataset becomes the dash0.com/dataset label, and the folder path and sharing become metadata annotations.
// Thresholds, detectors, and a disabled flag become the rule annotations the API lifts back into them, and replace any matching annotation.
// It returns nil for a nil rule.
func ConvertPrometheusAlertRuleToCheckRuleDefinition(rule *PrometheusAlertRule) *CheckRuleDefinition {
	if rule == nil {
		return nil
	}
	group, alert, found := strings.Cut(rule.Name, " - ")
	if !found {
		group, alert = rule.Name, rule.Name
	}

	alertLabels := map[string]string{}
	if rule.Labels != nil {
		alertLabels = maps.Clone(*rule.Labels)
	}
	origin := alertLabels[LabelOrigin]
	delete(alertLabels, LabelOrigin)
	if rule.Id != nil && *rule.Id != "" {
		origin = *rule.Id
	}
	labels := map[string]string{}
	if origin != "" {
		labels[LabelOrigin] = origin
	}
	if rule.Dataset != nil && *rule.Dataset != "" {
		labels[LabelDataset] = *rule.Dataset
	}

	metadataAnnotations := map[string]string{}
	annotations := map[string]string{}
	if a := rule.Annotations; a != nil {
		maps.Copy(annotations, a.AdditionalProperties)
		setIfPresent(annotations, "summary", a.Summary)
		setIfPresent(annotations, "description", a.Description)
		setIfPresent(metadataAnnotations, AnnotationFolderPath, a.FolderPath)
		setIfPresent(metadataAnnotations, AnnotationSharing, a.Sharing)
	}
	if rule.Enabled != nil {
		delete(annotations, AnnotationPrometheusRuleEnabled)
		if !*rule.Enabled {
			annotations[AnnotationPrometheusRuleEnabled] = "false"
		}
	}
	if t := rule.Thresholds; t != nil {
		formatFloat := func(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
		if t.Failed != nil {
			delete(annotations, AnnotationThresholdCriticalLegacy)
			annotations[AnnotationThresholdCritical] = formatFloat(*t.Failed)
		}
		if t.Degraded != nil {
			delete(annotations, AnnotationThresholdDegradedLegacy)
			annotations[AnnotationThresholdDegraded] = formatFloat(*t.Degraded)
		}
		if t.Baseline != nil || t.ChangeGate != nil {
			for _, key := range []string{AnnotationBaselineDirection, AnnotationBaselineSpreadFloor, AnnotationVolumeFloor, AnnotationChangeGateComparison, AnnotationChangeGateValue, AnnotationChangeGateBaselineWindow} {
				delete(annotations, key)
			}
		}
		if b := t.Baseline; b != nil {
			annotations[AnnotationBaselineDirection] = string(b.Direction)
			if b.SpreadFloor != nil {
				annotations[AnnotationBaselineSpreadFloor] = formatFloat(*b.SpreadFloor)
			}
			if b.VolumeFloor != nil {
				annotations[AnnotationVolumeFloor] = formatFloat(*b.VolumeFloor)
			}
		}
		if g := t.ChangeGate; g != nil {
			annotations[AnnotationChangeGateComparison] = string(g.Comparison)
			annotations[AnnotationChangeGateValue] = formatFloat(g.Value)
			annotations[AnnotationChangeGateBaselineWindow] = string(g.BaselineWindow)
			if g.VolumeFloor != nil {
				annotations[AnnotationVolumeFloor] = formatFloat(*g.VolumeFloor)
			}
		}
	}

	definition := &CheckRuleDefinition{
		ApiVersion: MonitoringCoreosComv1,
		Kind:       PrometheusRuleKindPrometheusRule,
		Spec: PrometheusRuleSpec{Groups: []PrometheusRuleGroup{{
			Name:     group,
			Interval: rule.Interval,
			Rules: []PrometheusRuleDefinition{{
				Alert:         &alert,
				Expr:          rule.Expression,
				For:           rule.For,
				KeepFiringFor: rule.KeepFiringFor,
				Labels:        &alertLabels,
				Annotations:   &annotations,
			}},
		}}},
	}
	if len(labels) > 0 {
		definition.Metadata.Labels = &labels
	}
	if len(metadataAnnotations) > 0 {
		definition.Metadata.Annotations = &metadataAnnotations
	}
	return definition
}

func setIfPresent(m map[string]string, key string, value *string) {
	if value != nil && *value != "" {
		m[key] = *value
	}
}

// ConvertPrometheusRuleToPrometheusAlertRule converts a Prometheus alerting rule
// to a Dash0 CheckRule.
// It extracts Dash0-specific annotations (thresholds, enabled flag) from the
// rule annotations and maps them to dedicated fields on the returned rule.
// It returns an error for non-numeric thresholds or malformed detector annotations.
//
// Deprecated: since <NEXT_RELEASE>. [Client.CreateCheckRule] and [Client.UpdateCheckRule] take a [CheckRuleDefinition], and the API reads the annotations itself.
// Put the alerting rule in a [CheckRuleDefinition] instead.
func ConvertPrometheusRuleToPrometheusAlertRule(rule *PrometheusRule, groupInterval time.Duration, ruleID string) (*PrometheusAlertRule, error) {
	checkRule := &PrometheusAlertRule{
		Name:       rule.Alert,
		Expression: rule.Expr,
	}

	if ruleID != "" {
		checkRule.Id = &ruleID
	}

	if len(rule.Labels) > 0 {
		labels := maps.Clone(rule.Labels)
		checkRule.Labels = &labels
	}

	// Copy annotations before mutating (threshold/enabled extraction removes keys).
	annotations := maps.Clone(rule.Annotations)

	if rule.For != 0 {
		s := Duration(FormatDuration(rule.For))
		checkRule.For = &s
	}

	if rule.KeepFiringFor != 0 {
		s := Duration(FormatDuration(rule.KeepFiringFor))
		checkRule.KeepFiringFor = &s
	}

	if groupInterval != 0 {
		s := Duration(FormatDuration(groupInterval))
		checkRule.Interval = &s
	}

	// Extract Dash0-specific annotations into dedicated fields.
	thresholds, err := extractThresholdsFromAnnotations(annotations)
	if err != nil {
		return nil, err
	}
	checkRule.Thresholds = thresholds

	enabled, err := extractEnabledFromAnnotations(annotations)
	if err != nil {
		return nil, err
	}
	checkRule.Enabled = enabled

	// Build the typed Annotations struct from remaining annotation map.
	var ann PrometheusAlertRule_Annotations
	hasAnnotations := false
	if summary, ok := annotations["summary"]; ok {
		ann.Summary = &summary
		delete(annotations, "summary")
		hasAnnotations = true
	}
	if description, ok := annotations["description"]; ok {
		ann.Description = &description
		delete(annotations, "description")
		hasAnnotations = true
	}
	if len(annotations) > 0 {
		ann.AdditionalProperties = annotations
		hasAnnotations = true
	}
	if hasAnnotations {
		checkRule.Annotations = &ann
	}

	return checkRule, nil
}

// extractThresholdsFromAnnotations extracts dash0-threshold-critical and
// dash0-threshold-degraded (or their legacy unprefixed form), and detector settings
// from annotations, removing consumed keys from the map.
// Returns nil if no thresholds are present.
func extractThresholdsFromAnnotations(annotations map[string]string) (*CheckThresholds, error) {
	if annotations == nil {
		return nil, nil
	}
	var thresholds CheckThresholds
	hasThresholds := false

	critKey := AnnotationThresholdCritical
	critStr, ok := annotations[critKey]
	if !ok {
		critKey = AnnotationThresholdCriticalLegacy
		critStr, ok = annotations[critKey]
	}
	if ok {
		critVal, err := strconv.ParseFloat(critStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid value for %s: %w", critKey, err)
		}
		thresholds.Failed = &critVal
		hasThresholds = true
		delete(annotations, critKey)
	}

	degKey := AnnotationThresholdDegraded
	degStr, ok := annotations[degKey]
	if !ok {
		degKey = AnnotationThresholdDegradedLegacy
		degStr, ok = annotations[degKey]
	}
	if ok {
		degVal, err := strconv.ParseFloat(degStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid value for %s: %w", degKey, err)
		}
		thresholds.Degraded = &degVal
		hasThresholds = true
		delete(annotations, degKey)
	}

	hasDetector, err := extractDetectorFromAnnotations(annotations, &thresholds)
	if err != nil {
		return nil, err
	}
	if !hasThresholds && !hasDetector {
		return nil, nil
	}
	return &thresholds, nil
}

// extractEnabledFromAnnotations extracts the dash0-enabled flag from
// annotations, removing it from the map.
// Defaults to true if not present.
func extractEnabledFromAnnotations(annotations map[string]string) (*bool, error) {
	if annotations != nil {
		if enabledStr, ok := annotations[AnnotationPrometheusRuleEnabled]; ok {
			enabledBool, err := strconv.ParseBool(enabledStr)
			if err != nil {
				return nil, fmt.Errorf("invalid value for dash0-enabled: %w", err)
			}
			delete(annotations, AnnotationPrometheusRuleEnabled)
			return &enabledBool, nil
		}
	}
	enabled := true
	return &enabled, nil
}

func extractDetectorFromAnnotations(annotations map[string]string, thresholds *CheckThresholds) (bool, error) {
	hasAnnotation := func(key string) bool {
		_, present := annotations[key]
		return present
	}
	baseline := hasAnnotation(AnnotationBaselineDirection) || hasAnnotation(AnnotationBaselineSpreadFloor)
	gate := hasAnnotation(AnnotationChangeGateComparison) || hasAnnotation(AnnotationChangeGateValue) || hasAnnotation(AnnotationChangeGateBaselineWindow)
	if baseline && gate {
		return false, fmt.Errorf("baseline and change gate detectors are mutually exclusive")
	}
	if !baseline && !gate {
		if hasAnnotation(AnnotationVolumeFloor) {
			return false, fmt.Errorf("volume floor requires a baseline or change gate detector")
		}
		return false, nil
	}
	parseNumber := func(key string, required bool) (*float64, error) {
		value, present := annotations[key]
		if !present && !required {
			return nil, nil
		}
		number, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid value for %s: %w", key, err)
		}
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return nil, fmt.Errorf("invalid finite value for %s", key)
		}
		return &number, nil
	}
	floor, err := parseNumber(AnnotationVolumeFloor, false)
	if err != nil {
		return false, err
	}
	if baseline {
		direction := AnomalyDirection(annotations[AnnotationBaselineDirection])
		switch direction {
		case AnomalyDirectionAbove, AnomalyDirectionBelow, AnomalyDirectionBoth:
		default:
			return false, fmt.Errorf("invalid baseline direction %q", direction)
		}
		spread, err := parseNumber(AnnotationBaselineSpreadFloor, false)
		if err != nil {
			return false, err
		}
		thresholds.Baseline = &CheckThresholdBaseline{Direction: direction, SpreadFloor: spread, VolumeFloor: floor}
	} else {
		comparison := ChangeGateComparison(annotations[AnnotationChangeGateComparison])
		switch comparison {
		case AbsoluteDelta, RelativeFactor:
		default:
			return false, fmt.Errorf("invalid change gate comparison %q", comparison)
		}
		value, err := parseNumber(AnnotationChangeGateValue, true)
		if err != nil {
			return false, err
		}
		window := annotations[AnnotationChangeGateBaselineWindow]
		if window == "" {
			return false, fmt.Errorf("change gate baseline window is required")
		}
		thresholds.ChangeGate = &CheckThresholdChangeGate{Comparison: comparison, Value: *value, BaselineWindow: Duration(window), VolumeFloor: floor}
	}
	for _, key := range []string{AnnotationBaselineDirection, AnnotationBaselineSpreadFloor, AnnotationVolumeFloor, AnnotationChangeGateComparison, AnnotationChangeGateValue, AnnotationChangeGateBaselineWindow} {
		delete(annotations, key)
	}
	return true, nil
}

var _ AssetMetadata = (*PrometheusAlertRule)(nil)

// GetOrigin returns the dash0.com/origin label of a flat check rule.
func (rule *PrometheusAlertRule) GetOrigin() string {
	if rule == nil || rule.Labels == nil {
		return ""
	}
	return (*rule.Labels)[LabelOrigin]
}

// GetID returns the id of a flat check rule, which the flat API sets to the check rule's origin.
func (rule *PrometheusAlertRule) GetID() string {
	if rule == nil || rule.Id == nil {
		return ""
	}
	return *rule.Id
}

// GetName returns the name of a flat check rule.
func (rule *PrometheusAlertRule) GetName() string {
	if rule == nil {
		return ""
	}
	return rule.Name
}

func (*PrometheusAlertRule) UpsertKeys() (byOrigin, byID bool) { return false, true }

var _ AssetMetadata = (*PrometheusRules)(nil)

func (rule *PrometheusRules) GetOrigin() string {
	if rule == nil {
		return ""
	}
	return rule.Metadata.Labels[LabelOrigin]
}
func (rule *PrometheusRules) GetID() string                { return GetPrometheusRuleID(rule) }
func (rule *PrometheusRules) GetName() string              { return GetPrometheusRuleName(rule) }
func (*PrometheusRules) UpsertKeys() (byOrigin, byID bool) { return false, true }
