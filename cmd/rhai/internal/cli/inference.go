package cli

import (
	"fmt"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/rehearsal"
	"github.com/spf13/cobra"
)

func (a *app) previewInstall(cmd *cobra.Command, f flow, product string, yes bool) error {
	hint := "Use rhai install --context NAME --dry-run."
	if a.demo {
		name := a.context
		if name != "demo-ocp" && name != "demo-kind" {
			name = "demo-ocp"
		}
		hint = "Use " + demoCommand("install", "--product", core.InferenceProduct, "--context", name, "--dry-run") + "."
	}
	simulate := a.demo && !f.dryRun && !cmd.Flags().Changed("output")
	if !simulate && (!f.dryRun || yes) {
		return a.fail(cmd, core.Block("LIVE_UNAVAILABLE", "Inference execution is unavailable.", hint))
	}
	for _, flag := range []string{"config", "enable", "registry", "release", "save-config"} {
		if cmd.Flags().Changed(flag) {
			return a.fail(cmd, core.Block("PREVIEW_INPUT_UNSUPPORTED", "The Inference preview cannot resolve --"+flag+".", hint))
		}
	}
	wrongProduct := cmd.Flags().Changed("product") && product != core.InferenceProduct
	wrongDeployer := cmd.Flags().Changed("deployer") && f.request.Deployer != "direct"
	if wrongProduct || wrongDeployer {
		return a.fail(cmd, core.Block("PREVIEW_INPUT_UNSUPPORTED", "Only RHAI Inference with direct Helm is available for preview.", "Use --product rhai-inference --deployer direct."))
	}
	if cmd.Flags().Changed("output") && strings.TrimSpace(f.output) == "" {
		return a.fail(cmd, core.Block("OUTPUT_INVALID", "Missing review filename.", "Use --output review.json."))
	}
	if a.demo {
		a.reader = inferenceDemo{}
		if simulate {
			if a.guided() && !yes {
				f.context = a.context
				f.action = "simulate"
				return a.runUI(cmd, screenContext, f)
			}
			if !yes || !inferenceContext(a.context) {
				return a.fail(cmd, core.Block("APPROVAL_REQUIRED", "A simulation requires an explicit fixture and approval.", hint+" Replace --dry-run with --yes to simulate."))
			}
			plan, err := rehearsal.Resolve(cmd.Context(), a.inspectLive(cmd))
			if err != nil {
				return a.fail(cmd, err)
			}
			return a.runInferenceDemo(cmd, plan.Digest, "")
		}
		if a.context == "" && a.guided() && f.output == "" {
			return a.runUI(cmd, screenContext, f)
		}
		if a.context == "" {
			return a.fail(cmd, core.Block("CONTEXT_REQUIRED", "Choose an Inference fixture.", "Use --context demo-kind or --context demo-ocp."))
		}
	}
	if a.context == "" {
		return a.fail(cmd, core.Block("CONTEXT_REQUIRED", "A live install preview needs an explicit context.", "Use --context NAME or select a cluster in the picker."))
	}
	r := a.inspectLive(cmd)
	p := core.PreviewInference(r)
	fields := reviewFields(r, p, a.demo)
	text := inspectionText(r, a.verbose)
	if p != nil {
		text += "\n\n" + proposalSummary(p)
		if a.verbose {
			text += "\n\n" + previewText(p) + "\n\n" + inventoryText(p, true)
		} else {
			text += "\n\nUse --verbose for the proposed order, inventory and review digest."
		}
		if f.output != "" {
			if err := writeJSON(f.output, fields); err != nil {
				return a.fail(cmd, core.Block("OUTPUT_FAILED", "Could not save review. "+err.Error(), "Choose a new writable file."))
			}
			text += "\n\nSaved non-executable review  " + displayField(f.output)
		}
	} else if !r.Failed {
		text += "\n\n" + prerequisiteDetails(r)
	}
	if err := a.output(cmd, text, fields); err != nil {
		return err
	}
	// A candidate is never a successful dry run. Do not issue an approval
	// digest or save an executable plan until release verification lands.
	return Exit(1)
}

func reviewFields(r core.Inspection, p *core.InferencePreview, demo bool) map[string]any {
	mode := "live"
	if demo {
		mode = "demo"
	}
	fields := map[string]any{"schemaVersion": 1, "mock": demo, "mode": mode, "result": "blocked", "eligibility": r.Eligibility(), "inspection": r}
	if p != nil {
		fields["preview"] = p
		fields["readiness"] = p.Readiness()
		fields["result"] = "incomplete"
	}
	return fields
}

func previewText(p *core.InferencePreview) string {
	if p == nil {
		return "Refresh checks to review this target."
	}
	lines := statusLines{"RHAI Inference · incomplete preview · no executable plan"}
	if p.ManagedCertManager {
		lines.field("Proposed", "Install shared cert-manager and CRDs with RHAI Inference")
	}
	if p.Gateway.State != "" {
		lines.field("Gateway", p.Gateway.State)
	}
	lines.field("Selection", p.Bundle+" · "+p.Platform+" · direct Helm")
	lines.field("Proposal", p.Product+" "+p.Version+" · "+p.Bundle+" "+p.BundleVersion)
	lines.field("Endpoint", p.Endpoint)
	lines.field("Predictor", p.Predictor)
	lines.field("Source", p.Source)
	lines.field("Review only", p.ReviewDigest)
	for _, dep := range p.Providers {
		state := p.Gateway.State
		if dep.Name == "cert-manager" {
			state = p.CertManager.State
		}
		if state == "" {
			state = "reuse pending verification"
		}
		if len(dep.Missing) > 0 {
			state = "missing " + strings.Join(dep.Missing, ", ")
		}
		lines.field("External", dep.Name+" · "+state)
	}
	for i, step := range p.Steps {
		lines = append(lines, fmt.Sprintf("%d. %s after %s", i+1, step.Name, strings.Join(step.Requires, ", ")), "   "+step.Verify)
	}
	lines = append(lines, "", "Before planning")
	for _, check := range p.Pending {
		lines = append(lines, "  "+check)
	}
	return strings.Join(lines, "\n")
}

func inventoryText(p *core.InferencePreview, details bool) string {
	if p == nil {
		return "No proposal for this target."
	}
	if !details {
		return inventorySummary(p)
	}
	lines := []string{"Provisional inventory · charts and permissions unverified"}
	for _, step := range p.Steps {
		if step.ChartSlot == "" && len(step.Resources) == 0 {
			continue
		}
		label := strings.TrimSpace(step.Name + " " + step.Version)
		if step.ChartSlot != "" {
			label += " · pending " + step.ChartSlot
		}
		lines = append(lines, "", label)
		for _, r := range step.Resources {
			lines = append(lines, fmt.Sprintf("  %s · %s · owner %s · %s", r.Kind, r.Scope, r.Owner, r.Permissions))
		}
		for _, im := range step.Images {
			lines = append(lines, "  "+im.Name+" · "+im.Phase)
			lines = append(lines, "    "+im.Source)
		}
	}
	return strings.Join(lines, "\n")
}

func inferenceBundleSummary() []string {
	return []string{"Feature bundles", "+ " + core.InferenceBundleLabel + " · required", "  Includes the CPU model runtime"}
}

func inferenceSelection(p *core.InferencePreview) []string {
	lines := inferenceBundleSummary()
	if p.ManagedCertManager {
		lines = append(lines, "Shared prerequisites", "+ Install cert-manager and its cluster-wide CRDs")
	}
	return lines
}

func proposalSummary(p *core.InferencePreview) string {
	if p == nil {
		return "Refresh checks before reviewing this cluster."
	}
	lines := []string{"Install RHAI Inference · preview only · release pending"}
	if p.Readiness().State != "blocked" {
		lines = []string{"Install RHAI Inference · preview only", "This review cannot install. See rhai install --help for the OpenShift experiment."}
	}
	lines = append(lines, inferenceSelection(p)...)
	if p.Gateway.State == "accepted class only" {
		if !p.ManagedCertManager {
			lines = append(lines, "Shared prerequisites")
		}
		lines = append(lines, "+ Configure a namespaced Gateway")
	}
	for _, c := range p.Readiness().Checks {
		if c.State == "missing" || c.State == "blocked" {
			lines = append(lines, "! "+c.Name+" · "+c.Detail, displayField(c.Action))
		}
	}
	return strings.Join(lines, "\n")
}

func inventorySummary(p *core.InferencePreview) string {
	var cluster, namespace, install, model []string
	for _, step := range p.Steps {
		var global, local []string
		for _, resource := range step.Resources {
			entry := resource.Kind
			if resource.Scope == "cluster" {
				global = append(global, entry)
			} else {
				local = append(local, entry)
			}
		}
		if len(global) > 0 {
			cluster = append(cluster, step.Name+" · "+strings.Join(global, ", "))
		}
		if len(local) > 0 {
			namespace = append(namespace, step.Name+" · "+strings.Join(local, ", "))
		}
		for _, im := range step.Images {
			if im.Phase == "model-start" {
				model = append(model, im.Name)
			} else {
				install = append(install, im.Name)
			}
		}
	}
	lines := []string{"Expected resources · final charts pending", "Cluster-wide"}
	for _, kind := range cluster {
		lines = append(lines, "  "+kind)
	}
	lines = append(lines, "Namespaced")
	for _, kind := range namespace {
		lines = append(lines, "  "+kind)
	}
	lines = append(lines, "", "Source images", "  Install       "+strings.Join(install, ", "), "  Model start   "+strings.Join(model, ", "))
	if p.ManagedCertManager {
		lines = append(lines, "  cert-manager images pending packaging")
	}
	return strings.Join(lines, "\n")
}

func simulationSummary(p *core.InferencePreview) string {
	lines := []string{"Simulate RHAI Inference · no cluster access"}
	lines = append(lines, inferenceSelection(p)...)
	if p.ManagedCertManager {
		lines = append(lines, "+ Configure a certificate issuer")
	} else {
		lines = append(lines, "Shared prerequisites", "  Reuse cert-manager")
	}
	if p.Gateway.State == "accepted class only" {
		lines = append(lines, "+ Configure an HTTPS Gateway")
	} else {
		lines = append(lines, "  Reuse the existing Gateway")
	}
	return strings.Join(append(lines, "Verify a synthetic CPU prediction and save local progress."), "\n")
}

func simulationDigests(plan *rehearsal.Plan) string {
	lines := []string{"Simulation digest " + plan.Digest}
	for _, s := range plan.Stages {
		lines = append(lines, s.Namespace+"/"+s.Name+" · "+s.Digest)
	}
	return strings.Join(lines, "\n")
}
