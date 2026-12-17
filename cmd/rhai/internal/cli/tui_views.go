package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func deployerLabel(id string) string {
	switch id {
	case "direct":
		return "Helm (rhai)"
	case "argocd":
		return "Argo CD (GitOps)"
	default:
		return id
	}
}

func prerequisiteSummary(c core.Cluster) string {
	lines := []string{c.Context, "Model serving · reuse Gateway API"}
	switch c.Provider {
	case "external", "installer":
		lines = append(lines, "Agent Ops · reuse Agent Sandbox · "+c.Provider)
	default:
		if problem := c.ProviderBlocker; problem != nil {
			lines = append(lines, problem.Message, problem.NextAction)
		} else {
			lines = append(lines, "Agent Ops · Agent Sandbox is missing", "  Choose provisioning or ask an administrator.")
		}
	}
	if c.NeedsHandoff() && c.Capabilities.Blocker == nil {
		lines = append(lines, "Handoff · "+c.Installation.Manager+" "+c.Installation.Release+" → "+mock.GA)
	}
	return strings.Join(lines, "\n")
}

func releaseLine(p core.Payload) string {
	source, target := mock.ProductVersions(p)
	if source == "" || p.Conversion != nil || configurationChange(p) {
		return target
	}
	return source + " → " + target
}

// Keep the decision visible alongside the full digest and scrollable changes.
func approvalSummary(p core.Payload, compact bool) string {
	owner := deployerLabel(p.TargetManager())
	if p.SourceManager != "" && p.SourceManager != p.TargetManager() {
		owner = deployerLabel(p.SourceManager) + " → " + owner
	}
	lines := []string{p.Context + " · " + productName + " " + releaseLine(p), "Management   " + owner}
	if compact {
		lines = []string{p.Context, releaseLine(p) + " · " + owner}
	}
	if p.ConversionRunID != "" {
		lines = append(lines, "Conversion   "+p.ConversionRunID+" · "+p.Installation)
	}
	switch {
	case len(p.Changes) == 0:
		return strings.Join(lines, "\n")
	case p.Deployer == "argocd":
		const effect = "Render GitOps stages only."
		if compact && p.ConversionRunID == "" {
			lines = []string{p.Context + " · " + releaseLine(p), owner + " · " + effect}
		} else {
			lines = append(lines, effect)
		}
	case p.Operation != "install":
		effect := "Commit after verification closes the rollback window"
		if compact {
			effect = "Auto-commit closes rollback."
		}
		if p.Pause {
			effect = "Pause after verification for commit or rollback"
			if compact {
				effect = "Pause before commit."
			}
		}
		if p.Operation == "convert" && !p.Pause {
			effect = "Commit after verification"
		}
		lines = append(lines, effect)
	}
	if notice := mock.ReturnNotice(p); notice != "" {
		lines = append(lines, notice)
	}
	if removals := removalSummary(p); removals != "" {
		lines = append(lines, removals)
	}
	for _, dep := range p.Dependencies {
		if dep.ID == mock.AgentSandbox && dep.Action == "install" {
			lines = append(lines, "+ Agent Sandbox OLM Subscription")
		}
	}
	return strings.Join(lines, "\n")
}

// Keep a removal visible even when only one line of evidence fits.
func removalSummary(p core.Payload) string {
	var removed []string
	for _, change := range p.Changes {
		if strings.HasPrefix(change, "Remove ") {
			removed = append(removed, change)
		}
	}
	switch len(removed) {
	case 0:
		return ""
	case 1:
		return "− " + removed[0]
	default:
		return fmt.Sprintf("− Remove %d bundles · retain customer data", len(removed))
	}
}

func retainedWorkloads(p core.Payload, details bool) []string {
	var lines []string
	for _, w := range p.Conversion.Workloads {
		line := "Retain        " + w.Component + " " + w.Release
		if details {
			line += " " + w.Digest
		}
		lines = append(lines, line)
	}
	return lines
}

func reviewView(source releaseSource, plan core.Plan, details bool) (header, body string) {
	p := plan.Payload
	header = approvalSummary(p, false)
	var lines []string
	action, preserves := mock.Handoff(p)
	if action != "" {
		lines = append(lines, "↗ "+action, "  Preserve "+preserves)
	}
	if p.Conversion != nil {
		lines = append(lines, retainedWorkloads(p, details)...)
	}
	selectionChange := ""
	var removals, additions, other []string
	for _, change := range p.Changes {
		if change == action+" · preserve "+preserves || change == "Create Agent Sandbox Subscription and wait for readiness" {
			continue
		}
		switch {
		case strings.HasPrefix(change, "Enable "), strings.HasPrefix(change, "Install "):
			additions = append(additions, "+ "+change)
		case strings.HasPrefix(change, "Remove "):
			removals = append(removals, "− "+change)
		case change == "Update the requested feature bundle selection":
			selectionChange = "↗ " + change
		default:
			other = append(other, "↗ "+change)
		}
	}
	// A single removal is named in the pinned summary. A change to a
	// requested bundle can also leave the effective set unchanged.
	if len(removals) > 1 {
		lines = append(lines, removals...)
	}
	if selectionChange != "" && len(removals)+len(additions) == 0 {
		lines = append(lines, selectionChange)
	}
	lines = append(lines, additions...)
	lines = append(lines, other...)
	for _, dep := range p.Dependencies {
		if dep.Action == "install" {
			lines = append(lines, "+ Install "+dep.ID+" · owner "+dep.Owner, "  Wait for Agent Sandbox API readiness")
			if details {
				lines = append(lines, providerDetails(dep, "  ")...)
			}
		} else {
			lines = append(lines, "= Reuse "+dep.ID+" · owner "+dep.Owner)
		}
	}
	if len(p.Changes) == 0 {
		lines = append(lines, "No changes · nothing to apply")
	}
	_, target := mock.ProductVersions(p)
	catalog, _ := source.Catalog(target)
	if consumers := mock.OpenShellBundles(catalog, p.Effective); len(consumers) > 1 {
		lines = append(lines, "Shared OpenShell release · "+strings.Join(consumers, ", "))
	}
	for _, id := range p.Effective {
		if !slices.Contains(p.Requested, id) {
			lines = append(lines, "  "+id+" required by "+core.RequiredBy(catalog, p.Effective, id))
		}
	}
	if details {
		lines = append(lines, "", "Target details", "  Installation ID "+p.Installation, "  Cluster ID "+p.ClusterID, "  Recovery class "+p.RecoveryClass)
		if p.Registry != "" {
			lines = append(lines, "  Mirror "+p.Registry)
		}
		for _, dep := range p.Dependencies {
			if dep.Action != "install" {
				lines = append(lines, providerDetails(dep, "  ")...)
			}
		}
		for _, id := range p.Effective {
			if components := p.BundleComponents[id]; len(components) > 0 {
				lines = append(lines, "  "+id+" · "+strings.Join(components, ", "))
			}
		}
	}
	return header, strings.Join(lines, "\n")
}

func recoveryAction(action string) string {
	switch action {
	case "rollback":
		return "Roll back"
	case "commit":
		return "Commit"
	default:
		return "Resume"
	}
}

func recoverySummary(c core.Cluster, action string) string {
	run := c.Run
	p := run.Plan.Payload
	source, target := mock.ProductVersions(p)
	lines := []string{c.Context, "Run " + run.ID + " · " + run.Checkpoint}
	if run.Completed(action) {
		return strings.Join(append(lines, "Already completed. No changes."), "\n")
	}
	if run.Fault == "TARGET_APPLY_FAILED" {
		lines = append(lines, "Target apply failed.")
	}
	switch action {
	case "rollback":
		lines = append(lines, "Restore "+deployerLabel(p.SourceManager)+" on "+source+".")
		switch {
		case p.SourceManager != p.TargetManager():
			lines = append(lines, "Cancel the handoff to "+target+".")
		case source == target:
			lines = append(lines, "Restore the previous selection.")
		default:
			lines = append(lines, "Cancel the upgrade to "+target+".")
		}
		for _, dep := range rollbackDependencies(c) {
			if dep.Action == "remove" {
				lines = append(lines, "Remove Agent Sandbox created by this run.")
			} else {
				lines = append(lines, "Keep Agent Sandbox installed.")
			}
		}
	case "commit":
		lines = append(lines, "Commit "+target+" · "+deployerLabel(p.TargetManager()))
		if p.Operation != "convert" {
			lines = append(lines, "Rollback closes on commit.")
		}
	case "resume":
		lines = append(lines, "Verify "+target+" · "+deployerLabel(p.TargetManager()))
		if p.Pause {
			lines = append(lines, "Pause before commit.")
		} else {
			lines = append(lines, "Commit on success.", "Rollback closes on commit.")
		}
	}
	if action != "rollback" && mock.ReturnNotice(p) != "" {
		lines = append(lines, mock.ReturnNotice(p))
	}
	return strings.Join(lines, "\n")
}

func statusView(source releaseSource, c core.Cluster, details bool) string {
	lines := []string{c.Context + " · " + c.APIServer, "", "Last committed installation"}
	var bundles []string
	var release string
	if inst := c.Installation; inst != nil {
		lines = append(lines, "  "+productName+" "+inst.Release, "  Management       "+deployerLabel(inst.Manager))
		if details {
			lines = append(lines, "  Installation ID  "+inst.ID)
		}
		release = inst.Release
		catalog, _ := source.Catalog(release)
		bundles = core.Expand(catalog, inst.Bundles)
	} else {
		lines = append(lines, "  None")
	}
	if status := c.Capabilities.ReturnStatus; status != "" {
		lines = append(lines, "  Roll back to OLM  "+status)
	}
	run := c.Run
	if run != nil {
		header := "Last run"
		if len(core.Actions(run)) > 0 {
			header = "Active run"
			bundles = run.Plan.Payload.Effective
			_, release = mock.ProductVersions(run.Plan.Payload)
		}
		lines = append(lines, "", header, "  "+run.ID+" · "+run.Checkpoint,
			"  Target "+releaseLine(run.Plan.Payload)+" · "+deployerLabel(run.Plan.Payload.TargetManager()))
		switch run.Checkpoint {
		case "verified":
			lines = append(lines, "  Rollback available until commit")
		case "adopted":
			lines = append(lines, "  Rollback available · restores source management")
		case "committed":
			if run.Plan.Payload.Operation != "install" && run.Plan.Payload.Operation != "convert" {
				lines = append(lines, "  Rollback window closed")
			}
		case "rolled_back":
			lines = append(lines, "  Source management restored")
		}
		if run.Fault != "" {
			lines = append(lines, "  Fault "+run.Fault)
		}
	}
	if len(bundles) > 0 {
		lines = append(lines, "", "Observed bundle conditions · "+release)
		for _, id := range bundles {
			condition := "Unknown"
			for _, observation := range c.Observed {
				if observation.ID == id && observation.Release == release {
					condition = observation.Condition
					break
				}
			}
			lines = append(lines, "  "+id+" · "+condition)
		}
	}
	platform, workload := "Unknown", "Unknown"
	if run != nil && (run.Checkpoint == "verified" || run.Checkpoint == "committed") {
		platform, workload = "Ready", "Fixture checks passed"
	}
	lines = append(lines, "", "Verification", "  Platform readiness · "+platform, "  Workload verification · "+workload)
	if details {
		lines = append(lines, "", "Cluster ID "+c.ID)
		if run != nil {
			lines = append(lines, "Plan digest "+run.Plan.Digest)
			for _, action := range core.Actions(run) {
				lines = append(lines, fmt.Sprintf("rhai %s --context %s --run %s", action, c.Context, run.ID))
			}
		}
	}
	return strings.Join(lines, "\n")
}

func runChecklist(plan core.Plan, checkpoint string) string {
	p := plan.Payload
	if p.Deployer == "argocd" {
		return "Rendering reviewed GitOps stages for " + p.Context
	}
	verified := checkpoint == "verified" || checkpoint == "committed"
	lines := []string{p.Context + " · " + releaseLine(p), ""}
	step := func(label string, done bool) {
		mark := "[ ]"
		if done {
			mark = "[x]"
		}
		lines = append(lines, mark+" "+label)
	}
	for _, dep := range p.Dependencies {
		if dep.Action == "install" {
			step("Provision "+dep.ID, verified)
			step("Verify readiness · "+dep.Readiness, verified)
		}
	}
	label := "Apply reviewed changes"
	if action, _ := mock.Handoff(p); action != "" {
		label = action
	}
	step(label, verified)
	step("Check platform readiness", verified)
	step("Verify workload", verified)
	step("Commit installation", checkpoint == "committed")
	if checkpoint == "verified" {
		lines = append(lines, "", "Rollback available until commit")
	}
	if checkpoint == "committed" && p.Operation == "convert" {
		lines = append(lines, "", mock.ReturnNotice(p))
	} else if checkpoint == "committed" && p.Operation != "install" {
		lines = append(lines, "", "Rollback window closed")
	}
	return strings.Join(lines, "\n")
}

func diagnosis(c core.Cluster) (finding, next string) {
	if problem := c.Diagnostic; problem != nil {
		return problem.Message, problem.NextAction
	}
	switch {
	case c.Run != nil && c.Run.Checkpoint == "verified":
		return "Verification passed and commit is paused.", "Commit the target or roll back to the previous installation."
	case c.Installation == nil:
		return "No installation found.", "Use Install a product on this fixture."
	default:
		return "No recorded fixture fault.", "Review observed conditions and workload evidence in status."
	}
}
