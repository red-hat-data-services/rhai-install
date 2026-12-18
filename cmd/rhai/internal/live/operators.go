package live

import (
	"slices"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// ClusterVersion can be available while a particular operator is failing.
// Read structured conditions instead of parsing the free-form failure message.
func (s scan) clusterOperators(binding *Requirements) *core.Problem {
	var required []string
	// Without a matching qualification, an empty list tells us nothing
	// about whether an unhealthy operator affects installation.
	requirement := core.OperatorUnknown
	if binding != nil && slices.Contains(binding.Versions, s.report.OpenShift) {
		required = binding.RequiredOperators
		requirement = core.OperatorOptional
	}
	if s.report.PlatformWarning == "" && len(required) == 0 {
		return nil
	}
	s.progress("Checking OpenShift operators")
	seen := make(map[string]bool)
	var warnings []core.OperatorWarning
	p := s.list("/apis/config.openshift.io/v1/clusteroperators", jsonType, func(v item) {
		name := v.Metadata.Name
		seen[name] = true
		w := core.OperatorWarning{Name: name, Requirement: requirement}
		if slices.Contains(required, name) {
			w.Requirement = core.OperatorRequired
		}
		var available, healthy bool
		for _, c := range v.Status.Conditions {
			switch c.Type {
			case "Available":
				available = c.Status == "True"
				if c.Status == "False" {
					w.State, w.Reason, w.LastTransitionTime = "unavailable", c.Reason, c.LastTransitionTime
				}
			case "Degraded":
				healthy = c.Status == "False"
				if c.Status == "True" && w.State == "" {
					w.State, w.Reason, w.LastTransitionTime = "degraded", c.Reason, c.LastTransitionTime
				}
			}
		}
		if w.Requirement == core.OperatorRequired && w.State == "" && (!available || !healthy) {
			w.State = "unknown"
		}
		if w.State != "" {
			warnings = append(warnings, w)
		}
	})
	if p != nil {
		if len(required) > 0 {
			return p
		}
		// Extra diagnostics must not hide an otherwise successful discovery.
		s.report.OperatorLookupError = p
		return nil
	}
	for _, name := range required {
		if !seen[name] {
			warnings = append(warnings, core.OperatorWarning{Name: name, State: "missing", Requirement: core.OperatorRequired})
		}
	}
	for _, w := range warnings {
		if w.Requirement == core.OperatorRequired {
			s.report.Blockers = append(s.report.Blockers, core.Block("REQUIRED_OPERATOR_NOT_READY", "Required OpenShift operator "+w.Name+" is "+w.State+".", "Ask the cluster administrator to check the operator, then retry."))
		}
	}
	s.report.OperatorWarnings = warnings
	return nil
}
