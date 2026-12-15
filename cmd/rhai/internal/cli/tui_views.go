package cli

import (
	"fmt"
	"slices"
	"strings"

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

func releaseLine(p mock.Payload) string {
	source, target := p.ProductVersions()
	if source == "" {
		return target
	}
	return source + " → " + target
}

func reviewView(plan mock.Plan, details bool) (header, body string) {
	p := plan.Payload
	targetOwner := deployerLabel(p.Deployer)
	if p.SourceManager != "" && p.SourceManager != p.Deployer {
		targetOwner = deployerLabel(p.SourceManager) + " → " + targetOwner
	}
	headerLines := []string{
		p.Context + " · " + productName + " " + releaseLine(p),
		"Management   " + targetOwner,
	}
	if p.Operation == "upgrade" {
		recovery := "Commit after verification closes the rollback window"
		switch {
		case p.Deployer == "argocd":
			recovery = "Reviewed Git changes advance stages and commit"
		case p.Pause:
			recovery = "Pause after verification for commit or rollback"
		}
		headerLines = append(headerLines, recovery)
	}
	header = strings.Join(headerLines, "\n")

	var lines []string
	action, preserves := p.Handoff()
	if action != "" {
		lines = append(lines, "↗ "+action, "  Preserve "+preserves)
	}
	for _, dep := range p.Dependencies {
		if dep.Action == "install" {
			lines = append(lines, "+ Install "+dep.ID+" · owner "+dep.Owner, "  Create Agent Sandbox Subscription and wait for API readiness")
		} else {
			lines = append(lines, "= Reuse "+dep.ID+" · owner "+dep.Owner)
		}
	}
	for _, change := range p.Changes {
		if change == action+" · preserve "+preserves || change == "Create Agent Sandbox Subscription and wait for readiness" {
			continue
		}
		marker := "↗ "
		switch {
		case strings.HasPrefix(change, "Enable "), strings.HasPrefix(change, "Install "):
			marker = "+ "
		case strings.HasPrefix(change, "Remove "):
			marker = "− "
		}
		lines = append(lines, marker+change)
	}
	if len(p.Changes) == 0 {
		lines = append(lines, "No changes")
	}
	_, target := p.ProductVersions()
	catalog, _ := mock.Catalog(target)
	for _, id := range p.Effective {
		if !slices.Contains(p.Requested, id) {
			lines = append(lines, "  "+id+" required by "+mock.RequiredBy(catalog, p.Effective, id))
		}
	}
	if details {
		lines = append(lines, "", "Target details", "  Installation ID "+p.Installation, "  Cluster ID "+p.ClusterID, "  Recovery class "+p.RecoveryClass)
		if p.Registry != "" {
			lines = append(lines, "  Mirror "+p.Registry)
		}
		for _, dep := range p.Dependencies {
			lines = append(lines, "  "+dep.Resource)
		}
		for _, bundle := range catalog {
			if slices.Contains(p.Effective, bundle.ID) {
				lines = append(lines, "  "+bundle.ID+" · "+strings.Join(bundle.Components, ", "))
			}
		}
	}
	return header, strings.Join(lines, "\n")
}

func statusView(c mock.Cluster, details bool) string {
	lines := []string{c.Context + " · " + c.API(), "", "Last committed installation"}
	var bundles []string
	var release string
	if inst := c.Installation; inst != nil {
		lines = append(lines, "  "+productName+" "+inst.Release, "  Management       "+deployerLabel(inst.Manager))
		if details {
			lines = append(lines, "  Installation ID  "+inst.ID)
		}
		release = inst.Release
		catalog, _ := mock.Catalog(release)
		bundles = mock.Expand(catalog, inst.Bundles)
	} else {
		lines = append(lines, "  None")
	}
	run := c.Run
	if run != nil {
		header := "Last run"
		if len(mock.Actions(run)) > 0 {
			header = "Active run"
			bundles = run.Plan.Payload.Effective
			_, release = run.Plan.Payload.ProductVersions()
		}
		lines = append(lines, "", header, "  "+run.ID+" · "+run.Checkpoint,
			"  Target "+releaseLine(run.Plan.Payload)+" · "+deployerLabel(run.Plan.Payload.Deployer))
		switch run.Checkpoint {
		case "verified":
			lines = append(lines, "  Rollback available until commit")
		case "adopted":
			lines = append(lines, "  Rollback available · restores source management")
		case "committed":
			if run.Plan.Payload.Operation == "upgrade" {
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
			for _, action := range mock.Actions(run) {
				lines = append(lines, fmt.Sprintf("rhai %s --context %s --run %s", action, c.Context, run.ID))
			}
		}
	}
	return strings.Join(lines, "\n")
}

func runChecklist(plan mock.Plan, checkpoint string) string {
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
	if action, _ := p.Handoff(); action != "" {
		label = action
	}
	step(label, verified)
	step("Check platform readiness", verified)
	step("Verify workload", verified)
	step("Commit installation", checkpoint == "committed")
	if checkpoint == "verified" {
		lines = append(lines, "", "Rollback available until commit")
	}
	if checkpoint == "committed" && p.Operation == "upgrade" {
		lines = append(lines, "", "Rollback window closed")
	}
	return strings.Join(lines, "\n")
}

func diagnosis(c mock.Cluster) (finding, next string) {
	switch {
	case c.Run != nil && c.Run.Fault == "TARGET_APPLY_FAILED":
		return "Target chart apply failed after ownership adoption.", "Resume after correcting the failure or roll back to restore OLM management."
	case c.Run != nil && c.Run.Checkpoint == "verified":
		return "Verification passed and commit is paused.", "Commit the target or roll back to the previous installation."
	case c.Installation == nil:
		return "No installation found.", "Use Install a product on this fixture."
	default:
		return "No recorded fixture fault.", "Review observed conditions and workload evidence in status."
	}
}
