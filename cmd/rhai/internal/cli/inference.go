package cli

import (
	"fmt"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/spf13/cobra"
)

func (a *app) previewInstall(cmd *cobra.Command, f flow, product string, yes bool) error {
	if !f.dryRun || yes || cmd.Flags().Changed("output") {
		return a.fail(cmd, core.Block("LIVE_UNAVAILABLE", "Live execution and plan export are unavailable.", "Use rhai install --context NAME --dry-run for a read-only preview or --demo for local fixtures."))
	}
	for _, flag := range []string{"config", "enable", "registry", "release", "save-config"} {
		if cmd.Flags().Changed(flag) {
			return a.fail(cmd, core.Block("PREVIEW_INPUT_UNSUPPORTED", "The live preview cannot resolve --"+flag+".", "Use the default CPU selection or --demo for fixture options."))
		}
	}
	wrongProduct := cmd.Flags().Changed("product") && product != core.InferenceProduct
	wrongDeployer := cmd.Flags().Changed("deployer") && f.request.Deployer != "direct"
	if wrongProduct || wrongDeployer {
		return a.fail(cmd, core.Block("PREVIEW_INPUT_UNSUPPORTED", "Only RHAI Inference with direct Helm is available for preview.", "Use --product rhai-inference --deployer direct."))
	}
	if a.context == "" {
		return a.fail(cmd, core.Block("CONTEXT_REQUIRED", "A live install preview needs an explicit context.", "Use --context NAME or select a cluster in the picker."))
	}
	r := a.inspectLive(cmd)
	p := core.PreviewInference(r)
	fields := map[string]any{"result": "blocked", "eligibility": r.Eligibility(), "inspection": r}
	text := inspectionText(r, a.verbose)
	if p != nil {
		fields["preview"] = p
		fields["result"] = "incomplete"
		text += "\n\n" + previewText(p)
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

func previewText(p *core.InferencePreview) string {
	lines := statusLines{"RHAI Inference · incomplete preview · no executable plan"}
	lines.field("Selection", p.Bundle+" · "+p.Platform+" · direct Helm")
	lines.field("Endpoint", p.Endpoint)
	for _, dep := range p.Providers {
		lines.field("External", dep.Name)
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
