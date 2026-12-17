package mock

import (
	"slices"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func (c Cluster) Capabilities() core.Capabilities {
	eligible, message := c.returnEligibility()
	caps := core.Capabilities{Upgrades: []string{}, ReturnStatus: message}
	inst := c.Installation
	switch {
	case c.Run != nil && len(core.Actions(c.Run)) > 0:
		caps.Actions = core.Actions(c.Run)
	case c.Run != nil && !c.Run.Completed("commit") && !c.Run.Completed("rollback"):
		caps.Blocker = core.Block("UNKNOWN_CHECKPOINT", "The last run has an unknown checkpoint.", "Inspect the run before making changes.")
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
		caps.Blocker = core.Block("UNKNOWN_MANAGER", "Installation ownership is unknown.", "Verify the installation owner and refresh discovery.")
	case len(Targets(inst)) == 0:
		caps.Blocker = core.Block("UNKNOWN_RELEASE", "The installed release is outside the mock catalog.", "Check the release and refresh discovery.")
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
func (c Cluster) DiagnosticProblem() *core.Problem {
	if c.Run != nil && c.Run.Fault != "" {
		if c.Run.Fault == "TARGET_APPLY_FAILED" {
			return core.Block(c.Run.Fault, "Target chart apply failed after ownership adoption.",
				"Resume after correcting the failure or roll back to restore OLM management.")
		}
		return core.Block(c.Run.Fault, "Run failed: "+c.Run.Fault, "rhai --demo status --context "+c.Context)
	}
	return c.Capabilities().Blocker
}

// A missing provider can be resolved with consent. Only a known conflict or
// insufficient access requires external action before selecting OpenShell.
func (c Cluster) AgentSandboxBlocker() *core.Problem {
	_, err := resolveAgentSandbox(c, "", "direct")
	problem, ok := err.(*core.Problem)
	if !ok || problem.Reason == "DEPENDENCY_PROVISIONING_REQUIRED" {
		return nil
	}
	problem.Dependency = AgentSandbox
	return problem
}

type BundleChoice struct {
	core.Bundle
	Installed  bool
	Selected   bool
	Included   bool
	RequiredBy string
	Blocked    bool
}

// Group by discovered state so toggling a checkbox never moves the cursor
// onto a different bundle. Effective selection includes transitive requirements.
func BundleChoices(c core.Cluster, catalog []core.Bundle, requested []string) []BundleChoice {
	var installed []string
	if c.Installation != nil {
		installed = core.Expand(catalog, c.Installation.Bundles)
	}
	effective := core.Expand(catalog, requested)
	blocked := c.ProviderBlocker != nil
	var current, adoption, available, attention []BundleChoice
	for _, b := range catalog {
		row := BundleChoice{
			Bundle: b, Installed: slices.Contains(installed, b.ID),
			Selected: slices.Contains(requested, b.ID), Included: slices.Contains(effective, b.ID),
			RequiredBy: core.RequiredBy(catalog, effective, b.ID),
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
