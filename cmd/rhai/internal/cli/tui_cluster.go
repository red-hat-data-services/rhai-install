package cli

import (
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func pendingRun(c mock.Cluster) bool {
	return c.Run != nil && len(mock.Actions(c.Run)) > 0
}

func wrongOperation(operation string, c mock.Cluster) bool {
	return operation == "install" && c.Installation != nil ||
		operation == "upgrade" && c.Installation == nil
}

func (m *ui) previewOnly() bool {
	return m.flow.dryRun || (m.flow.request.Operation != "" && m.flow.output != "" && m.flow.request.Deployer != "argocd")
}

func (m *ui) recoveryMenu() []menuItem {
	var items []menuItem
	if !m.previewOnly() {
		for _, action := range mock.Actions(m.cluster.Run) {
			items = append(items, menuItem{recoveryLabel(action), action})
		}
	}
	return items
}

// Starting another task discards operation-specific flags, paths and consent.
// Preserve preview-only intent even when the user changes operation or cluster.
func (m *ui) startTask(context, task string) {
	m.flow = flow{context: context, dryRun: m.previewOnly()}
	m.bundles, m.releases, m.selected = nil, nil, nil
	m.plan, m.problem = mock.Plan{}, nil
	m.progress, m.runError = "", nil
	m.details = false
	switch task {
	case "install", "upgrade":
		m.flow.request.Operation = task
	case "configure":
		m.flow.request.Operation = "upgrade"
		m.flow.request.Release = m.cluster.Installation.Release
	default:
		m.flow.action = task
	}
	m.initial = m.flow.request
	m.cluster = mock.Cluster{}
	switch task {
	case "images":
		m.releases = mock.Releases()
		m.set(screenRelease)
		return
	case "files":
		m.set(screenFiles)
		return
	}
	if context == "" {
		m.set(screenContext)
		return
	}
	m.loadContext()
}

func (m *ui) atHome() bool {
	return m.screen == screenContext && m.flow.action == "manage"
}

// Reload fixture state on return, keeping the previous cluster in focus.
func (m *ui) chooseCluster() {
	previous := m.flow.context
	m.startTask("", "manage")
	for i, c := range m.contexts {
		if c.Context == previous {
			m.cursor = i
			break
		}
	}
}

func (m *ui) clusterMenu() []menuItem {
	c := m.cluster
	inst := c.Installation
	var items []menuItem
	switch {
	case pendingRun(c):
		items = m.recoveryMenu()
	case inst == nil:
		items = append(items, menuItem{"Start installation", "install"})
	case inst.Manager == "OLM":
		items = append(items, menuItem{"Upgrade and hand off OLM management", "upgrade"})
	case inst.Manager == "standalone Helm":
		items = append(items, menuItem{"Upgrade and adopt OpenShell", "upgrade"})
	case m.flow.request.Operation == "install":
		items = append(items, menuItem{"Upgrade or configure installation", "upgrade"})
	default:
		items = append(items, menuItem{"Manage feature bundles", "configure"})
		if len(mock.Targets(inst)) > 1 {
			items = append(items, menuItem{"Upgrade installation", "upgrade"})
		}
	}
	return append(items, menuItem{"View installation status", "status"}, menuItem{"Run diagnostics", "doctor"},
		menuItem{"Collect a support bundle", "collect"}, menuItem{"Switch cluster", "switch"})
}

func (m *ui) clusterView() (string, string, string) {
	c := m.cluster
	title := "Manage OpenShift AI"
	lines := []string{"No installation found."}
	if inst := c.Installation; inst != nil {
		lines = []string{"Product        " + productName + " " + inst.Release, "Management     " + deployerLabel(inst.Manager)}
		if m.flow.request.Operation == "install" {
			title = "Existing installation detected"
		}
	}
	if pendingRun(c) {
		title = "Review pending operation"
		finding, next := diagnosis(c)
		lines = append(lines, "Run            "+c.Run.ID+" · "+c.Run.Checkpoint, "", finding, next)
	}
	if m.previewOnly() {
		lines = append(lines, "Preview only")
	}
	return title, "Cluster        " + c.Context, strings.Join(lines, "\n")
}

func (m *ui) blockedMenu() []menuItem {
	var items []menuItem
	switch m.problem.Reason {
	case "DEPENDENCY_PROVISIONING_BLOCKED", "PROVIDER_CONFLICT":
		if m.flow.request.Provision == "reuse-only" && m.cluster.Provider != "denied" {
			items = append(items, menuItem{"Revisit provider choice", "reconsider"})
		}
		items = append(items, menuItem{"Retry after administrator action", "retry"})
		if m.cluster.Installation == nil || m.cluster.Installation.Manager != "standalone Helm" {
			items = append(items, menuItem{"Edit selection", "edit"})
		}
	case "FEATURE_BUNDLE_UNAVAILABLE", "FEATURE_BUNDLE_REQUIRED", "SELECTION_CONFLICT":
		items = append(items, menuItem{"Edit selection", "edit"})
	case "DEPLOYER_CONFLICT":
		label := "Use the existing deployer"
		if m.flow.request.Deployer == "argocd" && m.flow.request.Pause {
			label = "Continue with GitOps stage review"
		}
		items = append(items, menuItem{label, "fix-deployer"})
	case "TRANSITION_PATH_UNAVAILABLE":
		if m.flow.olmSource == "" {
			items = append(items, menuItem{"Choose a supported release", "release"})
		} else {
			items = append(items, menuItem{"Retry after correcting inventory", "retry"})
		}
	case "INSTALLATION_NOT_FOUND", "RUN_NOT_FOUND", "STAGE_BLOCKED":
		items = append(items, menuItem{"View installation status", "status"})
	case "SOURCE_INVENTORY_CONFLICT":
		items = append(items, menuItem{"Continue without OLM inventory", "clear-source"})
	case "CONTEXT_NOT_FOUND", "SOURCE_INVENTORY_REQUIRED", "UNKNOWN_RELEASE":
		// Offer the cluster or context picker below.
	default:
		items = append(items, menuItem{"Retry checks", "retry"})
	}
	if m.cluster.ID != "" {
		items = append(items, menuItem{"Review cluster actions", "manage"})
	}
	return append(items, menuItem{"Choose a cluster", "switch"}, menuItem{"File tools", "files"})
}

func (m *ui) clusterAction(key string) {
	switch key {
	case "switch":
		m.chooseCluster()
	case "files":
		m.startTask("", "files")
	case "resume", "rollback", "commit":
		m.flow.action, m.flow.run = key, m.cluster.Run.ID
		m.set(screenRecovery)
	default:
		m.startTask(m.cluster.Context, key)
	}
}
