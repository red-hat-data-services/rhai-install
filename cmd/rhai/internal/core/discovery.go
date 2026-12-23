package core

// Target is local kubeconfig metadata. Listing targets never authenticates.
type Target struct {
	Name, Server             string
	Cluster, Namespace, User string
	Current                  bool
}

// InstallationRecord identifies an observed resource. A name match alone
// does not establish ownership.
type InstallationRecord struct {
	Kind, Namespace, Name string
}

// ObservedInstallation describes control-plane evidence, not workload health.
type ObservedInstallation struct {
	OperatorNamespace string `json:"-"`
	Product           string `json:"product,omitempty"`
	Manager           string `json:"manager,omitempty"`
	OperatorVersion   string `json:"operatorVersion,omitempty"`
	OperatorPhase     string `json:"operatorPhase,omitempty"`
	DSCPhase          string `json:"dscPhase,omitempty"`
	DSCIPhase         string `json:"dsciPhase,omitempty"`
	Readiness         string `json:"readiness"`
}

type OperatorRequirement string

const (
	OperatorUnknown  OperatorRequirement = "unknown"
	OperatorOptional OperatorRequirement = "optional"
	OperatorRequired OperatorRequirement = "required"
)

// OperatorWarning records a ClusterOperator condition, independent of
// installation eligibility unless the selected product requires that operator.
type OperatorWarning struct {
	Name               string              `json:"name"`
	State              string              `json:"state"`
	Reason             string              `json:"reason,omitempty"`
	Requirement        OperatorRequirement `json:"requirement"`
	LastTransitionTime string              `json:"lastTransitionTime,omitempty"`
}

// Inspection is a read-only observation. It cannot authorize a plan.
type Inspection struct {
	ReferenceReceipt bool          `json:"referenceReceipt,omitempty"`
	ReferenceModel   string        `json:"referenceModel,omitempty"` // Observed Ready condition only.
	CertManager      ProviderCheck `json:"certManager,omitzero"`
	Gateway          ProviderCheck `json:"gateway,omitzero"`
	// A missing key means unobserved. An empty slice means no matching resources.
	ServedAPIs map[string][]string `json:"servedAPIs,omitempty"`
	// Keep local kubeconfig references out of the status JSON.
	LocalTarget         Target                `json:"-"`
	Records             []InstallationRecord  `json:"-"`
	Installation        *ObservedInstallation `json:"installation,omitempty"`
	OperatorWarnings    []OperatorWarning     `json:"operatorWarnings,omitempty"`
	OperatorLookupError *Problem              `json:"operatorLookupError,omitempty"`
	PlatformWarning     string                `json:"platformWarning,omitempty"`
	PlatformStatus      string                `json:"platformStatus,omitempty"`
	Platform            string                `json:"platform,omitempty"`
	IdentitySource      string                `json:"identitySource,omitempty"`
	Context             string                `json:"context"`
	APIServer           string                `json:"apiServer,omitempty"`
	ClusterID           string                `json:"clusterId,omitempty"`
	OpenShift           string                `json:"openShiftVersion,omitempty"`
	Kubernetes          string                `json:"kubernetesVersion,omitempty"`
	TotalNodes          int                   `json:"totalNodes"`
	TotalReadyNodes     int                   `json:"readyNodes"`
	Workers             int                   `json:"workers"`
	ReadyWorkers        int                   `json:"readyWorkers"`
	ReadyNodes          int                   `json:"readyLinuxAmd64Nodes"`
	CPU                 string                `json:"allocatableCPU,omitempty"`
	Memory              string                `json:"allocatableMemory,omitempty"`
	Checks              []string              `json:"checks,omitempty"`
	Blockers            []*Problem            `json:"blockers,omitempty"`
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

func (r Inspection) HasWarnings() bool {
	return r.PlatformWarning != "" || len(r.OperatorWarnings) > 0 || r.OperatorLookupError != nil
}
