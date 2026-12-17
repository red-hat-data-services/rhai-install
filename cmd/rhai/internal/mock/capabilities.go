package mock

import "slices"

// Capabilities describes the current fixture snapshot. Building a plan still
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

func (c Cluster) Capabilities() Capabilities {
	eligible, message := c.returnEligibility()
	caps := Capabilities{Upgrades: []string{}, ReturnStatus: message}
	inst := c.Installation
	switch {
	case c.Run != nil && len(Actions(c.Run)) > 0:
		caps.Actions = Actions(c.Run)
	case c.Run != nil && !c.Run.Completed("commit") && !c.Run.Completed("rollback"):
		caps.Blocker = Block("UNKNOWN_CHECKPOINT", "The last run has an unknown checkpoint.", "Inspect the run before making changes.")
	case inst == nil:
		caps.Actions = []string{"install", "prerequisites"}
	case inst.Manager == "OLM":
		caps.Blocker = c.conversionBlocker()
		if caps.Blocker == nil {
			caps.Actions = []string{"convert"}
			caps.Conversions = []string{GA}
		} else {
			caps.Actions = []string{"prerequisites"}
		}
	case inst.Manager == "standalone Helm":
		caps.Blocker = c.AgentSandboxBlocker()
		if caps.Blocker != nil {
			caps.Actions = []string{"prerequisites"}
		} else {
			caps.Actions = []string{"upgrade", "prerequisites"}
			caps.Upgrades = Targets(inst)
		}
	case inst.Manager != "direct" && inst.Manager != "argocd":
		caps.Blocker = Block("UNKNOWN_MANAGER", "Installation ownership is unknown.", "Verify the installation owner and refresh discovery.")
	case len(Targets(inst)) == 0:
		caps.Blocker = Block("UNKNOWN_RELEASE", "The installed release is outside the mock catalog.", "Check the release and refresh discovery.")
	default:
		caps.Actions = []string{"configure"}
		for _, target := range Targets(inst) {
			if target != inst.Release {
				caps.Upgrades = append(caps.Upgrades, target)
			}
		}
		if eligible {
			caps.Actions = append(caps.Actions, "rollback")
		}
		caps.Current = len(caps.Upgrades) == 0
		if !caps.Current {
			caps.Actions = append(caps.Actions, "upgrade")
		}
	}
	if len(caps.Actions) == 0 {
		caps.Actions = []string{"refresh"}
	}
	caps.Recommended = caps.Actions[0]
	caps.Actions = append(caps.Actions, "status", "doctor", "collect")
	return caps
}

// DiagnosticProblem keeps the recorded run fault ahead of discovery blockers
// when explaining the next action in the CLI, TUI and support archive.
func (c Cluster) DiagnosticProblem() *Problem {
	if c.Run != nil && c.Run.Fault != "" {
		if c.Run.Fault == "TARGET_APPLY_FAILED" {
			return Block(c.Run.Fault, "Target chart apply failed after ownership adoption.",
				"Resume after correcting the failure or roll back to restore OLM management.")
		}
		return Block(c.Run.Fault, "Run failed: "+c.Run.Fault, "rhai status --context "+c.Context)
	}
	return c.Capabilities().Blocker
}

// A missing provider can be resolved with consent. Only a known conflict or
// insufficient access requires external action before selecting OpenShell.
func (c Cluster) AgentSandboxBlocker() *Problem {
	_, err := resolveAgentSandbox(c, "", "direct")
	problem, ok := err.(*Problem)
	if !ok || problem.Reason == "DEPENDENCY_PROVISIONING_REQUIRED" {
		return nil
	}
	problem.Dependency = AgentSandbox
	return problem
}

type BundleChoice struct {
	Bundle
	Installed  bool
	Selected   bool
	Included   bool
	RequiredBy string
	Blocked    bool
}

// Group by discovered state so toggling a checkbox never moves the cursor
// onto a different bundle. Effective selection includes transitive requirements.
func (c Cluster) BundleChoices(catalog []Bundle, requested []string) []BundleChoice {
	var installed []string
	if c.Installation != nil {
		installed = Expand(catalog, c.Installation.Bundles)
	}
	effective := Expand(catalog, requested)
	blocked := c.AgentSandboxBlocker() != nil
	var current, adoption, available, attention []BundleChoice
	for _, b := range catalog {
		row := BundleChoice{
			Bundle: b, Installed: slices.Contains(installed, b.ID),
			Selected: slices.Contains(requested, b.ID), Included: slices.Contains(effective, b.ID),
			RequiredBy: RequiredBy(catalog, effective, b.ID),
			Blocked:    blocked && slices.Contains(b.Components, "openshell"),
		}
		switch {
		case row.Blocked:
			attention = append(attention, row)
		case row.Installed:
			current = append(current, row)
		case c.Installation != nil && c.Installation.Manager == "standalone Helm" && b.ID == "agent-ops":
			adoption = append(adoption, row)
		default:
			available = append(available, row)
		}
	}
	return slices.Concat(current, adoption, available, attention)
}
