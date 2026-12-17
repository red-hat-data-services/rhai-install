package cli

import (
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func configurationChange(p mock.Payload) bool {
	return p.Operation == "upgrade" && p.SourceManager == p.Deployer && p.SourceRelease == p.TargetRelease && len(p.Changes) > 0
}

// Only a newly planned change is editable. Applying a saved plan must
// preserve its reviewed inputs and approval digest.
func (m *ui) reviewOptions() []menuItem {
	p := m.plan.Payload
	items := []menuItem{{"Back to review", "back"}}
	if p.Operation == "install" || p.Operation == "upgrade" {
		items = append(items, menuItem{"Edit feature bundles", "bundles"})
		if p.Operation == "install" || len(m.cluster.Capabilities().Upgrades) > 1 {
			items = append(items, menuItem{"Change release", "release"})
		}
	}
	if p.Operation == "install" || p.SourceManager == "OLM" || p.SourceManager == "standalone Helm" {
		items = append(items, menuItem{"Change deployer", "deployer"})
	}
	if p.Operation != "install" && p.Deployer == "direct" {
		label := "Pause before commit"
		if p.Pause {
			label = "Auto-commit after verification"
		}
		items = append(items, menuItem{label, "pause"})
	}
	return items
}

func (m *ui) saveReviewedPlan(path string) error {
	if m.flow.saveConfig != "" {
		if err := checkPlanDestinations(path, m.flow.saveConfig); err != nil {
			return err
		}
		if err := writeSelection(m.flow.saveConfig, m.plan); err != nil {
			return err
		}
		m.flow.saveConfig = ""
	}
	// The path was supplied after preflight. Never replace an existing file.
	if err := publishPlan(path, m.plan); err != nil {
		return err
	}
	m.savedPlan = path
	return nil
}
