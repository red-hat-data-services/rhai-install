package core

// Target is local kubeconfig metadata. Listing targets never authenticates.
type Target struct {
	Name, Server string
	Current      bool
}

// Inspection is a read-only observation. It cannot authorize a plan.
type Inspection struct {
	Platform       string     `json:"platform,omitempty"`
	IdentitySource string     `json:"identitySource,omitempty"`
	Context        string     `json:"context"`
	APIServer      string     `json:"apiServer,omitempty"`
	ClusterID      string     `json:"clusterId,omitempty"`
	OpenShift      string     `json:"openShiftVersion,omitempty"`
	Kubernetes     string     `json:"kubernetesVersion,omitempty"`
	ReadyNodes     int        `json:"readyLinuxAmd64Nodes"`
	CPU            string     `json:"allocatableCPU,omitempty"`
	Memory         string     `json:"allocatableMemory,omitempty"`
	Checks         []string   `json:"checks,omitempty"`
	Blockers       []*Problem `json:"blockers,omitempty"`
	// Failed indicates an unsuccessful observation, distinct from observing
	// a cluster where a new installation would be blocked.
	Failed bool `json:"discoveryFailed"`
}

func (r Inspection) Eligibility() string {
	if r.Failed {
		return "unknown"
	}
	for _, b := range r.Blockers {
		if b.Reason != "REQUIREMENTS_PENDING" {
			return "blocked"
		}
	}
	if len(r.Blockers) > 0 {
		return "incomplete"
	}
	return "eligible"
}
