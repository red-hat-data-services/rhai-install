package cli

import (
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func pendingRun(c core.Cluster) bool {
	return c.Run != nil && len(core.Actions(c.Run)) > 0
}

func wrongOperation(operation string, c core.Cluster) bool {
	return operation == "install" && c.Installation != nil ||
		operation == "upgrade" && (c.Installation == nil || c.Installation.Manager == "OLM") ||
		operation == "convert" && (c.Installation == nil || c.Installation.Manager != "OLM")
}

func (m *ui) gitOps() bool {
	return m.cluster.ResolveDeployer(m.flow.request.Deployer) == "argocd"
}

func (m *ui) recoveryMenu() []menuItem {
	var items []menuItem
	if !m.flow.dryRun {
		for _, action := range core.Actions(m.cluster.Run) {
			items = append(items, menuItem{recoveryLabel(action), action})
		}
	}
	return items
}

// Starting another task discards operation-specific flags, paths and consent.
// Preserve preview-only intent even when the user changes operation or cluster.
func (m *ui) startTask(context, task string) {
	m.editing, m.releaseChange = nil, nil
	m.flow = flow{context: context, dryRun: m.flow.dryRun}
	if task == "return" && m.cluster.Return != nil {
		m.flow.run = m.cluster.Return.RunID
	}
	m.bundles, m.releases, m.selected = nil, nil, nil
	m.plan, m.problem, m.draft = core.Plan{}, nil, nil
	m.progress, m.runError = "", nil
	m.details = false
	switch task {
	case "install", "upgrade", "convert", "return":
		m.flow.request.Operation = task
	case "configure":
		m.flow.action = task
		m.flow.request.Operation = "upgrade"
	default:
		m.flow.action = task
	}
	m.cluster = core.Cluster{}
	switch task {
	case "images":
		m.releases = m.store.Releases()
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
	return m.screen == screenContext && (m.flow.action == "manage" || m.live != nil && m.live.rehearsal)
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

func actionLabel(c core.Cluster, action string) string {
	switch action {
	case "install":
		return "Start installation"
	case "configure":
		if c.Installation.Manager == "argocd" {
			return "Prepare GitOps bundle changes"
		}
		return "Manage feature bundles"
	case "convert":
		return "Convert OLM to Helm"
	case "upgrade":
		switch c.Installation.Manager {
		case "standalone Helm":
			return "Preview OpenShell adoption"
		case "argocd":
			return "Prepare GitOps upgrade"
		}
		return "Upgrade installation"
	case "prerequisites":
		if c.Installation != nil && c.Installation.Manager == "OLM" {
			if c.Installation.Release == mock.MigrationSource {
				return "Review OLM upgrade steps"
			}
			return "Review conversion blocker"
		}
		return "Review prerequisites"
	case "refresh":
		return "Refresh cluster state"
	case "status":
		return "View installation status"
	case "doctor":
		return "Run diagnostics"
	case "collect":
		return "Collect a support bundle"
	case "commit", "resume", "rollback":
		if action == "rollback" && !pendingRun(c) {
			return "Roll back to OLM"
		}
		return recoveryLabel(action)
	}
	return action
}

func (m *ui) clusterMenu() []menuItem {
	c := m.cluster
	caps := c.Capabilities
	var items []menuItem
	for _, action := range caps.Actions {
		if m.flow.dryRun && (action == "resume" || action == "commit" || action == "rollback") {
			continue
		}
		items = append(items, menuItem{actionLabel(c, action), action})
	}
	return append(items, menuItem{"Switch cluster", "switch"})
}

func (m *ui) clusterView() (string, string, string) {
	c := m.cluster
	title := "Cluster actions"
	lines := []string{"No installation found."}
	if c.Installation == nil && c.ResolveDeployer("") == "argocd" {
		lines = append(lines, "Argo CD by default · Edit options → Change deployer.")
	}
	if inst := c.Installation; inst != nil {
		lines = []string{"Product        " + productName + " " + inst.Release, "Management     " + deployerLabel(inst.Manager)}
		if m.width > 0 && m.width < 48 {
			lines = []string{inst.Release + " · " + deployerLabel(inst.Manager)}
		}
		if m.flow.request.Operation == "install" {
			title = "Existing installation detected"
		}
	}
	caps := c.Capabilities
	switch {
	case caps.Blocker != nil:
		message := caps.Blocker.Message
		switch caps.Blocker.Reason {
		case "DEPENDENCY_PROVISIONING_BLOCKED":
			message = "Agent Sandbox · admin required"
		case "PROVIDER_CONFLICT":
			message = "Agent Sandbox · incompatible"
		}
		lines = append(lines, message)
		if caps.Blocker.Reason == "OLM_UPGRADE_REQUIRED" || caps.Blocker.Reason == "CONVERSION_UNQUALIFIED" {
			lines = append(lines, caps.Blocker.NextAction)
		}
	case caps.Current:
		lines = append(lines, "Up to date · no newer release")
	case len(caps.Upgrades) > 0 && !c.NeedsHandoff():
		target := "Upgrade available · " + caps.Upgrades[0]
		if c.Installation.Release == mock.GA && caps.Upgrades[0] == mock.LatestPatch {
			catalog, _ := m.store.Catalog(c.Installation.Release)
			if slices.Contains(core.Expand(catalog, c.Installation.Bundles), "model-serving") {
				target += " · KServe patch"
			}
		}
		lines = append(lines, target)
	}
	if caps.ReturnStatus != "" {
		lines = append(lines, "OLM rollback · "+caps.ReturnStatus)
	}
	if pendingRun(c) {
		title = "Review pending operation"
		finding, next := diagnosis(c)
		lines = append(lines, "Run            "+c.Run.ID+" · "+c.Run.Checkpoint, "", finding, next)
	}
	if m.flow.dryRun {
		lines = append(lines, "Preview only")
	}
	return title, c.Context, strings.Join(lines, "\n")
}

func (m *ui) blockedMenu() []menuItem {
	var items []menuItem
	switch m.problem.Reason {
	case "DEPENDENCY_PROVISIONING_BLOCKED", "PROVIDER_CONFLICT":
		reconsider := m.flow.request.Provision == "reuse-only" && m.cluster.Provider == ""
		if reconsider {
			items = append(items, menuItem{"Revisit provider choice", "reconsider"})
		}
		retry := "Retry after administrator action"
		if m.flow.config != "" {
			retry = "Retry checks"
		}
		items = append(items, menuItem{retry, "retry"})
		// For config-backed requests with all four actions available, edit
		// the source selection directly in the configured editor.
		adoption := m.cluster.Installation != nil && m.cluster.Installation.Manager == "standalone Helm"
		if !adoption && (!reconsider || len(m.editor) == 0) {
			items = append(items, menuItem{"Edit selection", "edit"})
		}
	case "FEATURE_BUNDLE_UNAVAILABLE", "FEATURE_BUNDLE_REQUIRED", "SELECTION_CONFLICT":
		items = append(items, menuItem{"Edit selection", "edit"})
	case "DEPLOYER_CONFLICT":
		label := "Use the existing deployer"
		if m.gitOps() && m.flow.request.Pause {
			label = "Continue with GitOps stage review"
		}
		items = append(items, menuItem{label, "fix-deployer"})
	case "TARGET_RELEASE_REQUIRED", "TRANSITION_PATH_UNAVAILABLE":
		if m.flow.olmSource == "" {
			items = append(items, menuItem{"Choose a supported release", "release"})
		} else {
			items = append(items, menuItem{"Retry after correcting inventory", "retry"})
		}
	case "INSTALLATION_NOT_FOUND", "RUN_NOT_FOUND", "STAGE_BLOCKED":
		items = append(items, menuItem{"View installation status", "status"})
	case "SOURCE_INVENTORY_CONFLICT":
		items = append(items, menuItem{"Continue without OLM inventory", "clear-source"})
	case "CONTEXT_NOT_FOUND", "SOURCE_INVENTORY_REQUIRED", "UNKNOWN_RELEASE",
		"OLM_UPGRADE_REQUIRED", "CONVERSION_UNQUALIFIED", "RETURN_UNAVAILABLE":
		// Offer the cluster or context picker below.
	default:
		items = append(items, menuItem{"Retry checks", "retry"})
	}
	if m.flow.config != "" && m.flow.request.Operation != "" {
		if len(m.editor) > 0 {
			items = append(items, menuItem{"Edit config", "edit-config"})
		}
		if !slices.ContainsFunc(items, func(item menuItem) bool { return item.key == "retry" }) {
			items = append(items, menuItem{"Retry checks", "retry"})
		}
	}
	if m.draft != nil {
		items = append(items, menuItem{"Save selection and exit", "save-selection"})
	}
	if len(items) == 0 {
		if m.cluster.ID != "" {
			items = append(items, menuItem{"Review cluster actions", "manage"})
		} else {
			items = append(items, menuItem{"Choose a cluster", "switch"})
		}
	}
	// Esc always returns to navigation. Keep the primary choices about the blocker.
	if len(items) < 4 {
		items = append(items, menuItem{"Exit", "exit"})
	}
	return items
}

func (m *ui) clusterAction(key string) {
	switch key {
	case "refresh":
		m.startTask(m.cluster.Context, "manage")
	case "switch":
		m.chooseCluster()
	case "files":
		m.startTask("", "files")
	case "resume", "rollback", "commit":
		if key == "rollback" && !pendingRun(m.cluster) && m.cluster.Return != nil {
			m.startTask(m.cluster.Context, "return")
			return
		}
		m.flow.action, m.flow.run = key, m.cluster.Run.ID
		m.set(screenRecovery)
	default:
		m.startTask(m.cluster.Context, key)
	}
}
