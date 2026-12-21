package cli

import (
	"fmt"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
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
	if !f.dryRun || yes {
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
		text += "\n\n" + inferenceSummary(r, p) + "\n\n" + previewText(p) + "\n\n" + inventoryText(p, true)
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
	lines := []string{"Expected resources and source images", "Chart slots, lifecycle ownership and permissions need verification."}
	for _, step := range p.Steps {
		if step.ChartSlot == "" {
			continue
		}
		lines = append(lines, "", step.Name+" "+step.Version+" · unresolved "+step.ChartSlot)
		for _, r := range step.Resources {
			lines = append(lines, fmt.Sprintf("  %s · %s · owner %s · %s", r.Kind, r.Scope, r.Owner, r.Permissions))
		}
		for _, im := range step.Images {
			lines = append(lines, "  "+im.Name+" · "+im.Phase)
			if details {
				lines = append(lines, "    "+im.Source)
			}
		}
	}
	return strings.Join(lines, "\n")
}
