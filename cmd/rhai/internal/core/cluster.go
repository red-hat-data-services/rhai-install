package core

// State contains the installation and journal data shared by discovery,
// planning and recovery. Backend storage metadata stays outside this type.
type State struct {
	Workloads    []Workload    `json:"workloads,omitempty"`
	Return       *ReturnWindow `json:"returnWindow,omitempty"`
	Context      string        `json:"context"`
	ID           string        `json:"clusterId"`
	Installation *Installation `json:"installation,omitempty"`
	Provider     string        `json:"agentSandboxProvider,omitempty"`
	Run          *Run          `json:"run,omitempty"`
}

// Cluster is a discovery snapshot. Derived observations and capabilities are
// supplied by the backend and never persisted as part of the journal.
type Cluster struct {
	State
	Observed        []BundleObservation
	APIServer       string
	DefaultDeployer string
	Capabilities    Capabilities
	Diagnostic      *Problem
	ProviderBlocker *Problem
	SourceState     string
}

func (c Cluster) ResolveDeployer(requested string) string {
	if requested != "" {
		return requested
	}
	return c.DefaultDeployer
}

type BundleObservation struct {
	ID        string `json:"id"`
	Release   string `json:"release"`
	Condition string `json:"condition"`
}

type Installation struct {
	ID      string   `json:"id"`
	Release string   `json:"productVersion"`
	Manager string   `json:"manager"`
	Bundles []string `json:"requestedFeatureBundles"`
}

type Run struct {
	ID             string              `json:"runId"`
	Checkpoint     string              `json:"checkpoint"`
	Approval       string              `json:"approvalMode,omitempty"`
	Plan           Plan                `json:"plan"`
	Source         *Installation       `json:"source,omitempty"`
	Fault          string              `json:"reason,omitempty"`
	SourceObserved []BundleObservation `json:"sourceObservedBundles,omitempty"`
}

// The pinned source survives a paused or rolled-back reverse handoff.
type ReturnWindow struct {
	RunID  string       `json:"conversionRunId,omitempty"`
	Source Installation `json:"source"`
	Closed bool         `json:"closedByHelmChange,omitempty"`
}

type Result struct {
	Cluster Cluster
	Events  []string
}

// Capabilities describes the current cluster snapshot. Building a plan still
// checks the latest state, permissions and explicit provisioning choices.
type Capabilities struct {
	Conversions  []string `json:"conversionTargets,omitempty"`
	ReturnStatus string   `json:"returnToOLM,omitempty"`
	Actions      []string `json:"availableActions"`
	Recommended  string   `json:"recommendedAction"`
	Upgrades     []string `json:"upgradeTargets"`
	Current      bool     `json:"upToDate"`
	Blocker      *Problem `json:"blocker,omitempty"`
}

// Completed permits an explicit retry without offering finished actions in discovery.
func (run *Run) Completed(action string) bool {
	return (action == "commit" && run.Checkpoint == "committed") ||
		(action == "rollback" && run.Checkpoint == "rolled_back")
}

func Actions(run *Run) []string {
	if run == nil {
		return nil
	}
	switch run.Checkpoint {
	case "adopted":
		return []string{"resume", "rollback"}
	case "verified":
		return []string{"commit", "rollback", "resume"}
	default:
		return nil
	}
}

func (c State) NeedsHandoff() bool {
	return c.Installation != nil && (c.Installation.Manager == "OLM" || c.Installation.Manager == "standalone Helm")
}
