package cli

import (
	"fmt"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/reference"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func (a *app) referenceInstall(cmd *cobra.Command, dir, approval string, dry bool) error {
	const hint = "Review a disposable OpenShift cluster with rhai install --context NAME --reference DIR --dry-run. Replace --dry-run with --approve-reference DIGEST only after review."
	invalid := a.demo || strings.TrimSpace(dir) == "" || a.context == "" || dry == (approval != "") || (cmd.Flags().Changed("approve-reference") && approval == "")
	cmd.Flags().Visit(func(f *pflag.Flag) {
		switch f.Name {
		case "reference", "approve-reference", "enable", "context", "format", "verbose":
		case "dry-run":
			invalid = invalid || !dry
		case "product":
			invalid = invalid || f.Value.String() != core.InferenceProduct
		default:
			invalid = true
		}
	})
	if invalid {
		return a.fail(cmd, core.Block("REFERENCE_INPUT_INVALID", "Choose either reference review or explicit digest approval. Demo, --yes and overrides cannot authorize a reference install.", hint))
	}
	r := a.inspectLive(cmd)
	if r.Failed && len(r.Blockers) > 0 {
		return a.fail(cmd, r.Blockers[len(r.Blockers)-1])
	}
	var currentStage string
	plan, err := reference.Run(cmd.Context(), r, dir, approval, func(stage string) {
		currentStage = stage
		if a.format == "text" {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Installing · "+stage)
		}
	})
	if err != nil && currentStage == "" {
		return a.fail(cmd, core.Block("REFERENCE_BLOCKED", err.Error(), "Check rhai status --verbose for the target and verify the inputs in cmd/rhai/packaging/reference.md."))
	}
	fields := map[string]any{"reference": plan, "referenceWrite": !dry, "result": "review", "signed": false, "predictionChecked": false}
	text := fmt.Sprintf("Unsigned CPU experiment · disposable clusters only\nContext       %s\nAPI server    %s\nCluster ID    %s\nUser          %s\nPlatform      %s\n", displayField(plan.Context), displayField(plan.Server), displayField(plan.Cluster), displayField(plan.User), displayField(plan.Platform))
	if dry {
		text += `
Create namespaces cert-manager, rhai-inference and rhai-models.
Install shared cert-manager, CRDs, RBAC and admission webhooks.
Use openshift-default for a private TLS Gateway with internal DNS.
Install Inference Serving with KServe, vLLM CPU and OPT-125m.
Download facebook/opt-125m from Hugging Face. Review its license.
No automatic rollback. Partial resources remain on failure.
`
		if a.verbose {
			text += "\n" + strings.Join(plan.Resources, "\n") + "\n"
		}
		text += "\nApproval      " + plan.Digest
		if displayField(a.context) == a.context && displayField(dir) == dir {
			text += "\nTo install    rhai install --context=" + shellArgument(a.context) + " --reference=" + shellArgument(dir) + " --enable " + core.InferenceBundleID + " --approve-reference " + plan.Digest
		}
	} else if err != nil {
		fields["result"], fields["stage"], fields["reason"] = "interrupted", currentStage, "REFERENCE_INCOMPLETE"
		fields["message"] = err.Error()
		const recovery = "Inspect namespaces, Helm releases and events before recovery. No automatic rollback."
		fields["nextAction"] = recovery
		text += "\nInstallation incomplete · " + err.Error() + "\n" + recovery
	} else {
		fields["result"] = "installed"
		text += "\nReference model ready · rhai-models/opt-125m\nPrivate HTTPS · prediction not checked. See cmd/rhai/packaging/reference.md."
	}
	if e := a.output(cmd, text, fields); e != nil {
		return e
	}
	if err != nil {
		return Exit(1)
	}
	return nil
}
