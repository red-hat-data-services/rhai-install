package cli

import (
	"fmt"
	"slices"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/spf13/cobra"
)

// Only an explicit review of a new plan may reverse a committed conversion.
// Never retry a pre-commit recovery as a new operation.
func (a *app) rollback(cmd *cobra.Command, f flow) error {
	if cmd.Flags().Changed("output") && (f.output == "" || cmd.Flags().Changed("dry-run") && !f.dryRun) {
		return fmt.Errorf("--output needs a recovery plan file and implies --dry-run")
	}
	c, err := a.store.Get(f.context)
	if err != nil {
		return a.fail(cmd, err)
	}
	if c.Return != nil && !pendingRun(c) && (f.run == c.Return.RunID || f.run == "" && !c.Return.Closed) {
		f.run, f.request.Operation = c.Return.RunID, "return"
		if f.output != "" {
			f.dryRun = true
			f.previousPlan, err = inspectPlan(f.output)
			if err != nil {
				return a.fail(cmd, err)
			}
		}
		if a.guided() {
			return a.runUI(cmd, screenContext, f)
		}
		if err = f.beginPreview(); err != nil {
			return a.fail(cmd, err)
		}
		plan, err := mock.Build(c, f.request)
		if err != nil {
			return a.fail(cmd, err)
		}
		if !f.dryRun {
			next := commandLine("rhai", "rollback", "--context", c.Context, "--run", f.run, "--output", "restore.json")
			return a.fail(cmd, mock.Block("PLAN_APPROVAL_REQUIRED", "Conversion committed. Restoring OLM management requires separate approval.", next))
		}
		return a.finish(cmd, f, plan, false, "")
	}
	if err = checkSelectors(c, "", f.run, ""); err != nil {
		return a.fail(cmd, err)
	}
	if f.output != "" || f.request.Pause {
		return a.fail(cmd, mock.Block("STAGE_BLOCKED", "Only a committed conversion can create a new recovery plan.", "rhai status --context "+c.Context))
	}
	if f.dryRun {
		if !pendingRun(c) || !slices.Contains(mock.Actions(c.Run), "rollback") {
			return a.fail(cmd, mock.Block("STAGE_BLOCKED", "No pending rollback.", "rhai status --context "+c.Context))
		}
		return a.output(cmd, recoverySummary(c, "rollback"), map[string]any{"result": "preview", "operation": "rollback", "context": c.Context, "runId": c.Run.ID, "checkpoint": c.Run.Checkpoint, "restore": c.Run.Source})
	}
	if a.guided() {
		f.action = "rollback"
		return a.runUI(cmd, screenRecovery, f)
	}
	result, err := a.store.Recover(f.context, f.run, "rollback")
	if err != nil {
		return a.fail(cmd, err)
	}
	return a.clusterResult(cmd, result.Cluster)
}
