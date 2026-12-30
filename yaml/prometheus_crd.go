package yaml

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	dash0 "github.com/dash0hq/dash0-api-client-go"
	sigsyaml "sigs.k8s.io/yaml"
)

// MergeAnnotations merges a PrometheusRule document's top-level
// metadata.annotations into a rule's own annotations.
// Rule-level annotations win on key conflict, mirroring the Dash0 Operator's
// behavior (dash0-operator/internal/controller/prometheus_rules_controller.go,
// mergeAnnotations).
// Nil-safe: either or both inputs may be nil.
//
// The check rule API applies the same merge when it stores a
// [dash0.CheckRuleDefinition], so callers do not need to before a write.
// A read then returns the merged keys in the rule's annotations, not in
// metadata.annotations. It is exported for downstream IaC tools that must
// model the same merge elsewhere: the Terraform provider, for example,
// compares a user's config against an API response that already reflects the
// merge, and so has to apply it to its comparison copy. Sharing the
// precedence rule keeps those consumers from drifting from the API.
func MergeAnnotations(metadataAnnotations, ruleAnnotations map[string]string) map[string]string {
	if len(metadataAnnotations) == 0 {
		return ruleAnnotations
	}

	merged := make(map[string]string, len(metadataAnnotations)+len(ruleAnnotations))
	for k, v := range metadataAnnotations {
		merged[k] = v
	}
	// Rule-level annotations are copied last, so they win on key conflict.
	for k, v := range ruleAnnotations {
		merged[k] = v
	}
	return merged
}

// UnmarshalPrometheusRule converts a Prometheus rule YAML document to a
// PrometheusAlertRule (Dash0 API format).
// The YAML must contain exactly one group with one rule.
// The check rule name is composed as "groupName - alertName".
// The document's top-level metadata.annotations are merged into the rule's
// own annotations before conversion, with rule-level annotations winning on
// key conflict.
//
// Deprecated: since <NEXT_RELEASE>. [dash0.Client.CreateCheckRule] and [dash0.Client.UpdateCheckRule] take the PrometheusRule itself.
// Unmarshal the document into a [dash0.CheckRuleDefinition] with [Unmarshal], or use [ParseAsCheckRuleDefinitions].
func UnmarshalPrometheusRule(data []byte) (*dash0.PrometheusAlertRule, error) {
	var wire prometheusRulesWire
	if err := Unmarshal(data, &wire); err != nil {
		return nil, fmt.Errorf("error parsing Prometheus rule YAML: %w", err)
	}
	promRules := wire.toPrometheusRules()

	if len(promRules.Spec.Groups) != 1 {
		return nil, fmt.Errorf("currently only one group is supported")
	}
	group := promRules.Spec.Groups[0]

	if len(group.Rules) != 1 {
		return nil, fmt.Errorf("currently only one rule per group is supported")
	}

	group.Rules[0].Annotations = MergeAnnotations(promRules.Metadata.Annotations, group.Rules[0].Annotations)

	ruleID := dash0.GetPrometheusRuleID(promRules)
	alertRule, err := dash0.ConvertPrometheusRuleToPrometheusAlertRule(&group.Rules[0], group.Interval, ruleID)
	if err != nil {
		return nil, err
	}

	// Override name to "groupName - alertName" format.
	alertRule.Name = fmt.Sprintf("%s - %s", group.Name, group.Rules[0].Alert)

	// Extract dataset from CRD metadata labels.
	if ds := promRules.Metadata.Labels[dash0.LabelDataset]; ds != "" {
		alertRule.Dataset = &ds
	}

	return alertRule, nil
}

// MarshalPrometheusRule converts a PrometheusAlertRule (Dash0 API format)
// back to a Prometheus rule YAML document.
// Detector volume floors must already be compiled into the expression by the backend.
//
// Deprecated: since <NEXT_RELEASE>. [dash0.Client.GetCheckRule] returns the PrometheusRule itself.
// Marshal the [dash0.CheckRuleDefinition] with sigs.k8s.io/yaml, or convert a flat rule with [dash0.ConvertPrometheusAlertRuleToCheckRuleDefinition] first.
func MarshalPrometheusRule(rule *dash0.PrometheusAlertRule) ([]byte, error) {
	if rule.Thresholds != nil {
		if rule.Thresholds.Baseline != nil && rule.Thresholds.ChangeGate != nil {
			return nil, fmt.Errorf("baseline and change gate detectors are mutually exclusive")
		}
		if (rule.Thresholds.Baseline != nil && rule.Thresholds.Baseline.VolumeFloor != nil) ||
			(rule.Thresholds.ChangeGate != nil && rule.Thresholds.ChangeGate.VolumeFloor != nil) {
			return nil, fmt.Errorf("detector volume floors must be compiled into the expression by the backend before YAML export")
		}
		if baseline := rule.Thresholds.Baseline; baseline != nil {
			switch baseline.Direction {
			case dash0.AnomalyDirectionAbove, dash0.AnomalyDirectionBelow, dash0.AnomalyDirectionBoth:
			default:
				return nil, fmt.Errorf("invalid baseline direction %q", baseline.Direction)
			}
		}
	}
	nameParts := strings.SplitN(rule.Name, " - ", 2)
	var groupName, alertName string
	if len(nameParts) == 2 {
		groupName = nameParts[0]
		alertName = nameParts[1]
	} else {
		groupName = rule.Name
		alertName = rule.Name
	}

	// Build annotations map from the typed Annotations struct.
	annotations := make(map[string]string)
	if rule.Annotations != nil {
		if rule.Annotations.Summary != nil && *rule.Annotations.Summary != "" {
			annotations["summary"] = *rule.Annotations.Summary
		}
		if rule.Annotations.Description != nil && *rule.Annotations.Description != "" {
			annotations["description"] = *rule.Annotations.Description
		}
		for k, v := range rule.Annotations.AdditionalProperties {
			annotations[k] = v
		}
	}

	// Typed detector settings are authoritative on API reads.
	if rule.Thresholds != nil && (rule.Thresholds.Baseline != nil || rule.Thresholds.ChangeGate != nil) {
		for _, key := range []string{
			dash0.AnnotationBaselineDirection, dash0.AnnotationBaselineSpreadFloor,
			dash0.AnnotationChangeGateComparison, dash0.AnnotationChangeGateValue, dash0.AnnotationChangeGateBaselineWindow,
		} {
			delete(annotations, key)
		}
		delete(annotations, dash0.AnnotationVolumeFloor)
	}
	if rule.Thresholds != nil {
		if baseline := rule.Thresholds.Baseline; baseline != nil {
			annotations[dash0.AnnotationBaselineDirection] = string(baseline.Direction)
			if baseline.SpreadFloor != nil {
				annotations[dash0.AnnotationBaselineSpreadFloor] = strconv.FormatFloat(*baseline.SpreadFloor, 'f', -1, 64)
			}
		}
		if gate := rule.Thresholds.ChangeGate; gate != nil {
			annotations[dash0.AnnotationChangeGateComparison] = string(gate.Comparison)
			annotations[dash0.AnnotationChangeGateValue] = strconv.FormatFloat(gate.Value, 'f', -1, 64)
			annotations[dash0.AnnotationChangeGateBaselineWindow] = string(gate.BaselineWindow)
		}
	}

	// Only add enabled annotation if false (true is the default)
	if rule.Enabled != nil && !*rule.Enabled {
		annotations[dash0.AnnotationPrometheusRuleEnabled] = strconv.FormatBool(false)
	}

	// A set threshold is written even at zero: an expression using $__threshold needs it,
	// and the tier (critical or degraded) cannot be recovered otherwise.
	if rule.Thresholds != nil {
		if rule.Thresholds.Failed != nil {
			annotations[dash0.AnnotationThresholdCritical] = strconv.FormatFloat(*rule.Thresholds.Failed, 'f', -1, 64)
		}
		if rule.Thresholds.Degraded != nil {
			annotations[dash0.AnnotationThresholdDegraded] = strconv.FormatFloat(*rule.Thresholds.Degraded, 'f', -1, 64)
		}
	}

	var labels map[string]string
	if rule.Labels != nil {
		labels = *rule.Labels
	}

	promRule := dash0.PrometheusRule{
		Alert:       alertName,
		Expr:        rule.Expression,
		Annotations: annotations,
		Labels:      labels,
	}

	// Convert *Duration (string) to time.Duration
	if rule.For != nil {
		d, err := time.ParseDuration(*rule.For)
		if err != nil {
			return nil, fmt.Errorf("invalid \"for\" duration %q: %w", *rule.For, err)
		}
		promRule.For = d
	}
	if rule.KeepFiringFor != nil {
		d, err := time.ParseDuration(*rule.KeepFiringFor)
		if err != nil {
			return nil, fmt.Errorf("invalid \"keep_firing_for\" duration %q: %w", *rule.KeepFiringFor, err)
		}
		promRule.KeepFiringFor = d
	}

	var groupInterval time.Duration
	if rule.Interval != nil {
		d, err := time.ParseDuration(*rule.Interval)
		if err != nil {
			return nil, fmt.Errorf("invalid \"interval\" duration %q: %w", *rule.Interval, err)
		}
		groupInterval = d
	}

	promRules := &dash0.PrometheusRules{
		APIVersion: "monitoring.coreos.com/v1",
		Kind:       "PrometheusRule",
		Metadata:   dash0.PrometheusRulesMetadata{},
		Spec: dash0.PrometheusRulesSpec{
			Groups: []dash0.PrometheusRulesGroup{
				{
					Name:     groupName,
					Interval: groupInterval,
					Rules:    []dash0.PrometheusRule{promRule},
				},
			},
		},
	}

	// Marshal via the wire type so durations serialize as strings.
	yamlBytes, err := sigsyaml.Marshal(fromPrometheusRules(promRules))
	if err != nil {
		return nil, fmt.Errorf("error marshaling Prometheus rules to YAML: %w", err)
	}

	return yamlBytes, nil
}

// ParseAsPrometheusAlertRules detects whether data is a CheckRule or
// PrometheusRule CRD, unmarshals it, and returns one or more normalized check
// rules ready for the API.
// A plain CheckRule returns a slice of length 1.
// A PrometheusRule CRD returns one entry per alerting rule (recording rules are
// skipped).
// For a PrometheusRule CRD, the document's top-level metadata.annotations are
// merged into each rule's own annotations before conversion, with rule-level
// annotations winning on key conflict.
//
// Deprecated: since <NEXT_RELEASE>. The check rule methods of [dash0.Client] take a [dash0.CheckRuleDefinition].
// Use [ParseAsCheckRuleDefinitions] instead.
func ParseAsPrometheusAlertRules(data []byte) ([]*dash0.PrometheusAlertRule, error) {
	detectedKind, err := DetectKind(data)
	if err != nil {
		return nil, err
	}
	kind := strings.ToLower(detectedKind)
	if kind == "prometheusrule" {
		var wire prometheusRulesWire
		if err := Unmarshal(data, &wire); err != nil {
			return nil, fmt.Errorf("failed to parse PrometheusRule definition: %w", err)
		}
		promRules := wire.toPrometheusRules()

		ruleID := dash0.GetPrometheusRuleID(promRules)
		var dataset *string
		if ds := promRules.Metadata.Labels[dash0.LabelDataset]; ds != "" {
			dataset = &ds
		}

		var rules []*dash0.PrometheusAlertRule
		for _, group := range promRules.Spec.Groups {
			for i := range group.Rules {
				rule := &group.Rules[i]
				if rule.Alert == "" {
					continue
				}
				rule.Annotations = MergeAnnotations(promRules.Metadata.Annotations, rule.Annotations)
				checkRule, err := dash0.ConvertPrometheusRuleToPrometheusAlertRule(rule, group.Interval, ruleID)
				if err != nil {
					return nil, fmt.Errorf("failed to convert rule %q: %w", rule.Alert, err)
				}
				checkRule.Dataset = dataset
				rules = append(rules, checkRule)
			}
		}
		if len(rules) == 0 {
			return nil, fmt.Errorf("no alerting rules found in PrometheusRule (recording rules are not supported)")
		}
		return rules, nil
	}

	var rule dash0.PrometheusAlertRule
	if err := Unmarshal(data, &rule); err != nil {
		return nil, fmt.Errorf("failed to parse check rule definition: %w", err)
	}
	return []*dash0.PrometheusAlertRule{&rule}, nil
}

// ParseAsCheckRuleDefinitions detects whether data is a CheckRule or a
// PrometheusRule CRD and returns one check rule per alerting rule, ready for
// [dash0.Client.CreateCheckRule] and [dash0.Client.UpdateCheckRule].
//
// A CheckRule, the flat document older dash0-cli releases export, returns a
// slice of length 1, converted with
// [dash0.ConvertPrometheusAlertRuleToCheckRuleDefinition].
//
// A PrometheusRule CRD returns one definition per alerting rule, in document
// order, and skips recording rules.
// Each definition holds the CRD's metadata and one group with the alerting
// rule's group settings and that rule alone.
// The definitions of a CRD with several alerting rules share its
// dash0.com/origin and dash0.com/id labels, so give each its own before
// writing them, or each write replaces the one before.
func ParseAsCheckRuleDefinitions(data []byte) ([]*dash0.CheckRuleDefinition, error) {
	kind, err := DetectKind(data)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(kind, "PrometheusRule") {
		var rule dash0.PrometheusAlertRule
		if err := Unmarshal(data, &rule); err != nil {
			return nil, fmt.Errorf("failed to parse check rule definition: %w", err)
		}
		return []*dash0.CheckRuleDefinition{dash0.ConvertPrometheusAlertRuleToCheckRuleDefinition(&rule)}, nil
	}

	var crd dash0.CheckRuleDefinition
	if err := Unmarshal(data, &crd); err != nil {
		return nil, fmt.Errorf("failed to parse PrometheusRule definition: %w", err)
	}
	var definitions []*dash0.CheckRuleDefinition
	for _, group := range crd.Spec.Groups {
		for _, rule := range group.Rules {
			if rule.Alert == nil || *rule.Alert == "" {
				continue
			}
			single := group
			single.Labels = clonePtrMap(group.Labels)
			single.Rules = []dash0.PrometheusRuleDefinition{rule}
			definition := crd
			definition.Metadata.Labels = clonePtrMap(crd.Metadata.Labels)
			definition.Metadata.Annotations = clonePtrMap(crd.Metadata.Annotations)
			definition.Spec.Groups = []dash0.PrometheusRuleGroup{single}
			definitions = append(definitions, &definition)
		}
	}
	if len(definitions) == 0 {
		return nil, fmt.Errorf("no alerting rules found in PrometheusRule (recording rules are not supported)")
	}
	return definitions, nil
}

func clonePtrMap(m *map[string]string) *map[string]string {
	if m == nil {
		return nil
	}
	clone := maps.Clone(*m)
	return &clone
}
