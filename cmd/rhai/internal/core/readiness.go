package core

// InferenceReadiness describes the proposed CPU path only. A missing external
// dependency can prevent that path without preventing a read-only review.
type InferenceReadiness struct {
	State      string           `json:"state"`
	NextAction string           `json:"nextAction"`
	Checks     []ReadinessCheck `json:"checks"`
}

type ReadinessCheck struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Detail string `json:"detail"`
	Action string `json:"nextAction,omitempty"`
}

func (p *InferencePreview) Readiness() *InferenceReadiness {
	if p == nil {
		return nil
	}
	const release = "Release team · verify signed charts and target qualification."
	out := &InferenceReadiness{State: "incomplete", NextAction: release}
	add := func(name, state, detail, action string) {
		out.Checks = append(out.Checks, ReadinessCheck{name, state, detail, action})
		if (state == "missing" || state == "blocked") && out.State != "blocked" {
			out.State, out.NextAction = "blocked", action
		}
	}
	add("Discovery", "passed", "cluster identity established and no known installation conflicts", "")
	g := p.Gateway
	switch g.State {
	case "no GatewayClass found", "incomplete APIs":
		add("Gateway", "missing", g.State, g.Action)
	case "no accepted GatewayClass", "no programmed Gateway", "listener not ready", "multiple candidates":
		add("Gateway", "blocked", g.State, g.Action)
	case "accepted class only":
		add("GatewayClass", "passed", "accepted class observed", "")
		add("Gateway", "proposed", "namespaced Gateway", g.Action)
	default:
		add("Gateway", "unverified", g.State, g.Action)
	}
	c := p.CertManager
	switch {
	case p.ManagedCertManager:
		add("cert-manager", "proposed", "shared installation and CRDs", c.Action)
	case c.State == "incomplete APIs" || c.State == "Helm records found" || c.State == "orphaned CRDs":
		add("cert-manager", "blocked", c.State, c.Action)
	default:
		add("cert-manager", "unverified", c.State, c.Action)
	}
	add("Release", "unverified", "signed release pending", release)
	add("Permissions", "unverified", "installation access not verified", "Check required verbs against the final resource inventory before approval.")
	return out
}
