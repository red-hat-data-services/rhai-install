package cli

import (
	"maps"
	"slices"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func configurationChange(p core.Payload) bool {
	return p.Operation == "upgrade" && p.SourceManager == p.Deployer && p.SourceRelease == p.TargetRelease
}

// Only a newly planned change is editable. Applying a saved plan must
// preserve its reviewed inputs and approval digest.
func (m *ui) reviewOptions() []menuItem {
	p := m.plan.Payload
	items := []menuItem{{"Back to review", "back"}}
	if p.Operation == "install" || p.Operation == "upgrade" {
		items = append(items, menuItem{"Edit feature bundles", "bundles"})
		if p.Operation == "install" || (m.flow.action != "configure" && len(m.cluster.Capabilities.Upgrades) > 1) {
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
	}
	// The path was supplied after preflight. Never replace an existing file.
	if err := exportPlan(path, m.flow.saveConfig, m.plan); err != nil {
		return err
	}
	m.savedPlan = path
	return nil
}

// Hold the reviewed inputs until preflight accepts a replacement. A cancelled
// edit must restore the plan, its output path and the previous provider choice.
type reviewEdit struct {
	flow     flow
	plan     core.Plan
	cluster  core.Cluster
	bundles  []core.Bundle
	selected map[string]bool
	releases []string
	cursor   int
}

func (m *ui) beginEdit() {
	m.editing = &reviewEdit{
		flow: m.flow, plan: m.plan, cluster: m.cluster,
		bundles: m.bundles, selected: maps.Clone(m.selected),
		releases: m.releases, cursor: m.cursor,
	}
}

func (m *ui) cancelEdit() {
	edit := m.editing
	m.editing, m.releaseChange = nil, nil
	m.flow, m.plan, m.cluster = edit.flow, edit.plan, edit.cluster
	m.bundles, m.selected, m.releases = edit.bundles, edit.selected, edit.releases
	m.problem, m.draft, m.preflightFailed = nil, nil, false
	m.set(screenOptions)
	m.cursor = edit.cursor
}

type releaseChange struct {
	target        string
	keep, missing []string
}

func (m *ui) selectRelease(target string) {
	var selected []string
	switch {
	case m.editing != nil:
		// A config retry can supersede the last picker selection.
		selected = m.editing.plan.Payload.Requested
	case m.bundles != nil:
		selected = m.selectedIDs()
	}
	change := &releaseChange{target: target}
	if selected != nil {
		catalog, err := m.store.Catalog(target)
		if err != nil {
			m.block(err)
			return
		}
		// An explicit foundation-only choice is different from release defaults.
		change.keep = []string{}
		for _, id := range selected {
			if slices.ContainsFunc(catalog, func(b core.Bundle) bool { return b.ID == id }) {
				change.keep = append(change.keep, id)
			} else {
				change.missing = append(change.missing, id)
			}
		}
	}
	if len(change.missing) > 0 {
		m.releaseChange = change
		m.set(screenUnavailable)
		return
	}
	m.changeRelease(change)
}

func (m *ui) changeRelease(change *releaseChange) {
	r := &m.flow.request
	r.Release = change.target
	if change.keep != nil {
		r.Bundles, r.Enable, r.Disable = change.keep, nil, nil
		if len(change.missing) > 0 {
			r.Provision = ""
		}
	}
	if m.flow.action == "images" || m.bundles != nil {
		m.editBundles()
	} else {
		m.chooseBundles()
	}
}
