// Package cli adapts the installer backend to the command line and terminal UI.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/live"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/version"
	"github.com/spf13/cobra"
)

var buildInfo = version.Current()

type Exit int

func (e Exit) Error() string { return fmt.Sprintf("exit %d", e) }

type app struct {
	reader   ClusterReader
	store    Backend
	demo     bool
	terminal bool
	context  string
	format   string
	verbose  bool
}

func New(store Backend, terminal bool) *cobra.Command {
	return newCommand(store, live.Client{}, terminal)
}

func newCommand(store Backend, reader ClusterReader, terminal bool) *cobra.Command {
	a := &app{store: store, reader: reader, terminal: terminal}
	root := &cobra.Command{
		Use:   "rhai",
		Short: "Red Hat AI · read-only cluster discovery",
		Long:  "Red Hat AI · read-only cluster discovery\nRun rhai to inspect a cluster and review a private test installation. Only Confirm and install starts changes. Run rhai status for read-only discovery.\nUse rhai install --context NAME --dry-run for the RHAI Inference preview. For a disposable OpenShift cluster, review the private experiment with rhai install --context NAME --reference DIR --dry-run. Use --demo for local fixtures.",
		Example: `  rhai status
  rhai status --context NAME --format json
  rhai install --context NAME --dry-run
  rhai --demo
  rhai --demo install --product rhai-inference
  rhai --demo status --context demo-helm --verbose
  rhai --demo install --context demo-direct --release 3.7.1 --dry-run --format json`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if a.format != "text" && a.format != "json" {
				return fmt.Errorf("--format must be text or json")
			}
			if cmd.Flags().Changed("context") && strings.TrimSpace(a.context) == "" {
				return errors.New("--context requires a nonempty context name")
			}
			if !a.demo && cmd.HasParent() {
				switch cmd.Name() {
				case "install", "status", "bundles", "help", "version", "completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
				default:
					return a.fail(cmd, core.Block("LIVE_UNAVAILABLE", "Live "+cmd.Name()+" is unavailable in this build.", "Use rhai status for read-only discovery or --demo for local fixtures."))
				}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !a.guided() {
				return cmd.Help()
			}
			return a.runUI(cmd, screenContext, flow{context: a.context, action: "manage"})
		},
	}
	root.PersistentFlags().BoolVar(&a.demo, "demo", false, "use local fixtures without reading kubeconfig")
	root.AddCommand(a.lifecycle("install"), a.lifecycle("upgrade"), a.lifecycle("convert"), a.applyCommand(),
		a.inspect("status"), a.inspect("doctor"), a.catalog(), a.version(), a.completion(root),
		a.images(), a.support())
	for _, action := range []string{"resume", "commit", "rollback"} {
		root.AddCommand(a.recovery(action))
	}
	a.configureCommands(root)
	root.CompletionOptions.DisableDefaultCmd = true
	return root
}

func (a *app) guided() bool { return a.terminal && a.format == "text" }

func (a *app) contextOrDefault() string {
	if a.context != "" {
		return a.context
	}
	return a.store.DefaultContext()
}

func matchesBundle(b core.Bundle, query string) bool {
	query = strings.ToLower(query)
	return strings.Contains(strings.ToLower(b.ID), query) ||
		strings.Contains(strings.ToLower(b.Label), query) ||
		strings.Contains(strings.ToLower(strings.Join(b.Components, " ")), query)
}

func (a *app) catalog() *cobra.Command {
	var release, product, filter string
	list := &cobra.Command{
		Use: "bundles", Short: "Explore feature bundles by release, name or component", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("product") {
				product = core.InferenceProduct
				if a.demo {
					product = mock.Product
				}
			}
			if !a.demo && product != core.InferenceProduct {
				return a.fail(cmd, core.Block("PRODUCT_UNAVAILABLE", "Only the Inference catalog is available.", "Use rhai bundles or choose --demo for fixtures."))
			}
			if product == core.InferenceProduct {
				return a.inferenceBundles(cmd, release, filter)
			}
			if product != mock.Product {
				return fmt.Errorf("unknown mock product %q", product)
			}
			if release == "" {
				release = a.store.DefaultRelease(core.State{}, "install")
			}
			bundles, err := a.store.Catalog(release)
			if err != nil {
				return a.fail(cmd, err)
			}
			const row = "%-26s %-10s %-8s %s"
			lines := []string{"OpenShift AI · " + release, fmt.Sprintf(row, "Bundle", "Selection", "Support", "Components")}
			matches := make([]core.Bundle, 0, len(bundles))
			for _, b := range bundles {
				if !matchesBundle(b, filter) {
					continue
				}
				matches = append(matches, b)
				support := b.SupportLevel
				if support == "Technology Preview" {
					support = "TP"
				}
				lines = append(lines, fmt.Sprintf(row, b.ID, b.Selection, support, strings.Join(b.Components, ", ")))
				if len(b.Requires) > 0 {
					lines = append(lines, "  Requires "+strings.Join(b.Requires, ", "))
				}
			}
			if slices.ContainsFunc(matches, func(b core.Bundle) bool { return b.SupportLevel == "Technology Preview" }) {
				lines = append(lines, "", "TP · Technology Preview")
			}
			if len(matches) == 0 {
				lines = append(lines[:1], "No matching bundles. Try a different name or component.")
			}
			return a.output(cmd, strings.Join(lines, "\n"), map[string]any{
				"product": product, "productVersion": release, "featureBundles": matches,
			})
		},
	}
	list.Flags().StringVar(&filter, "filter", "", "match a bundle ID, name, or component (case-insensitive)")
	list.Flags().StringVar(&release, "release", "", "fixture release")
	list.Example = "  rhai bundles\n  rhai --demo bundles --release 3.7.1 --filter serving\n  rhai --demo bundles --product rhai-inference"
	list.Flags().StringVar(&product, "product", "", "product ID (rhai-inference, or openshift-ai in --demo)")
	return list
}

func (a *app) version() *cobra.Command {
	return &cobra.Command{Use: "version", Short: "Show build version and platform", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			text := fmt.Sprintf("rhai %s · plan schema 1\nCommit     %s\nPlatform   %s", buildInfo.Version, buildInfo.Commit, buildInfo.Platform)
			return a.output(cmd, text, map[string]any{
				"version": buildInfo.Version, "commit": buildInfo.Commit,
				"platform": buildInfo.Platform, "planSchemaVersion": 1,
			})
		}}
}

func (a *app) completion(root *cobra.Command) *cobra.Command {
	return &cobra.Command{Use: "completion bash|zsh|fish|powershell", Short: "Generate a shell completion script",
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"}, Args: cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(out, true)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			default:
				return root.GenPowerShellCompletionWithDesc(out)
			}
		}}
}

func (a *app) output(cmd *cobra.Command, text string, fields map[string]any) error {
	if a.format == "json" {
		fields["schemaVersion"], fields["mock"] = 1, a.demo
		fields["mode"] = a.mode()
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		return encoder.Encode(fields)
	}
	if cmd.Name() != "version" {
		if a.demo {
			text = "RHAI mock · local fixtures\n" + text
		} else if cmd.Name() == "bundles" {
			text = "Local catalog · Read-only\n" + text
		} else if fields["referenceWrite"] == true {
			text = "Live · OpenShift reference installation\n" + text
		} else {
			text = "Live · Read-only\n" + text
		}
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), text)
	return err
}

func (a *app) fail(cmd *cobra.Command, err error) error {
	var problem *core.Problem
	if !errors.As(err, &problem) {
		problem = core.Block("MOCK_ERROR", err.Error(), "Check the local mock inputs and try again.")
	}
	fields := map[string]any{"result": "blocked", "reason": problem.Reason, "message": problem.Message, "nextAction": problem.NextAction}
	if a.context != "" {
		fields["context"] = a.context
	}
	if problem.Dependency != "" {
		fields["dependency"], fields["affectedBundles"] = problem.Dependency, problem.Bundles
	}
	if err := a.output(cmd, "Blocked       "+problem.Reason+" · "+problem.Message+"\nNext          "+problem.NextAction, fields); err != nil {
		return err
	}
	return Exit(1)
}

func (a *app) inspect(name string) *cobra.Command {
	var run, installation, product string
	cmd := &cobra.Command{
		Use: name, Short: "Check a live OpenShift or Kubernetes target, or inspect demo status", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !a.demo {
				if run != "" || installation != "" || product != "" {
					return a.fail(cmd, core.Block("LIVE_UNAVAILABLE", "Live discovery does not support installation, run or product filters.", "Run rhai status with just the target context."))
				}
				return a.liveStatus(cmd)
			}
			if name == "status" && inferenceContext(a.context) && installation == "" && (product == "" || product == core.InferenceProduct) {
				return a.runInferenceDemo(cmd, "", run)
			}
			c, err := a.store.Get(a.contextOrDefault())
			if err != nil {
				return a.fail(cmd, err)
			}
			if err := checkSelectors(c, installation, run, product); err != nil {
				return a.fail(cmd, err)
			}
			if err := a.clusterResult(cmd, c); err != nil {
				return err
			}
			if name == "doctor" && c.Diagnostic != nil {
				return Exit(1)
			}
			return nil
		},
	}
	if name == "doctor" {
		cmd.Short = "Explain a fixture fault and its recovery options"
		cmd.Example = "  rhai --demo doctor --context demo-olm-rollback"
	}
	cmd.Flags().StringVar(&run, "run", "", "inspect this fixture run")
	cmd.Flags().StringVar(&installation, "installation", "", "inspect this fixture installation")
	if name == "status" {
		cmd.Example = `  rhai status
  rhai status --context NAME --format json
  rhai --demo status --context demo-helm
  rhai --demo status --context demo-ocp`
		cmd.Flags().StringVar(&product, "product", "", "filter by demo product ID")
	}
	return cmd
}

func checkSelectors(c core.Cluster, installation, run, product string) error {
	if product != "" && product != mock.Product ||
		installation != "" && (c.Installation == nil || c.Installation.ID != installation) {
		return core.Block("INSTALLATION_NOT_FOUND", "No matching fixture installation in "+c.Context+".", demoCommand("status", "--context", c.Context, "--verbose"))
	}
	if run != "" && (c.Run == nil || c.Run.ID != run) {
		return core.Block("RUN_NOT_FOUND", "No matching run in "+c.Context, demoCommand("status", "--context", c.Context))
	}
	return nil
}

func (a *app) recovery(action string) *cobra.Command {
	var run string
	var f flow
	cmd := &cobra.Command{
		Use: action, Short: map[string]string{"resume": "Continue a run or refresh verification", "commit": "Finalize a verified run and close pre-commit rollback"}[action], Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !a.guided() && (a.context == "" || run == "") {
				return fmt.Errorf("unattended recovery requires --context and --run")
			}
			if action == "resume" && inferenceContext(a.context) && run != "" {
				return a.runInferenceDemo(cmd, "", run)
			}
			if action == "rollback" {
				f.context, f.run = a.contextOrDefault(), run
				return a.rollback(cmd, f)
			}
			if a.guided() {
				return a.runUI(cmd, screenRecovery, flow{context: a.contextOrDefault(), action: action, run: run})
			}
			result, err := a.store.Recover(a.context, run, action)
			if err != nil {
				return a.fail(cmd, err)
			}
			return a.clusterResult(cmd, result.Cluster)
		},
	}
	cmd.Flags().StringVar(&run, "run", "", "fixture run ID (required unattended)")
	if action == "resume" {
		cmd.Example = "  rhai --demo resume --context demo-ocp --run RUN_ID"
	}
	if action == "commit" {
		cmd.Example = "  rhai --demo commit --context demo-olm --run RUN_ID"
	}
	if action == "rollback" {
		cmd.Short = "Roll back a pending run or plan restoration of OLM management"
		cmd.Example = `  rhai --demo rollback --context demo-olm-rollback --run mig-demo-03 --dry-run
  rhai --demo rollback --context demo-olm --run mig-demo-01 --output restore.json`
		cmd.Flags().BoolVar(&f.dryRun, "dry-run", false, "preview recovery without writing fixture state")
		cmd.Flags().StringVar(&f.output, "output", "", "save a new post-commit recovery plan for independent approval")
		cmd.Flags().BoolVar(&f.request.Pause, "pause", false, "pause the new recovery run after verification")
	}
	return cmd
}

func (a *app) clusterResult(cmd *cobra.Command, c core.Cluster) error {
	text := statusView(a.store, c, a.verbose)
	fields := map[string]any{"context": c.Context, "clusterId": c.ID, "apiServer": c.APIServer, "installation": c.Installation}
	fields["observedBundles"] = c.Observed
	if cmd.Name() == "status" {
		caps := c.Capabilities
		fields["capabilities"] = caps
		next := a.nextCommands(c, caps)
		fields["nextCommands"] = next
		if caps.Blocker == nil {
			text += "\nRecommended   " + actionLabel(c, caps.Recommended)
		}
		if caps.Blocker != nil {
			text += "\n" + caps.Blocker.Message + "\n" + caps.Blocker.NextAction
		}
		if pendingRun(c) && c.Run.Fault != "" {
			text += "\n" + c.Diagnostic.NextAction
		}
		if len(next) > 0 && !pendingRun(c) {
			text += "\n\nNext actions"
			for _, step := range next {
				text += "\n  " + step.Command
			}
		}
	}
	if cmd.Name() == "doctor" {
		finding, next := diagnosis(c)
		fields["finding"], fields["nextAction"] = finding, next
		if problem := c.Diagnostic; problem != nil {
			fields["reason"] = problem.Reason
			if problem.Dependency != "" {
				fields["dependency"] = problem.Dependency
			}
		}
		text += "\n\n" + finding + "\n" + next
	}
	if c.Run != nil {
		_, fields["targetRelease"] = mock.ProductVersions(c.Run.Plan.Payload)
		fields["runId"], fields["checkpoint"] = c.Run.ID, c.Run.Checkpoint
		fields["planDigest"], fields["approvalMode"] = c.Run.Plan.Digest, c.Run.Approval
		fields["eligibleActions"] = core.Actions(c.Run)
		if notice := mock.ReturnNotice(c.Run.Plan.Payload); notice != "" && cmd.Name() != "status" && cmd.Name() != "doctor" && c.Run.Checkpoint != "rolled_back" {
			fields["returnNotice"], fields["closesReturn"] = notice, c.Run.Plan.Payload.ClosesReturn
		}
		if !a.verbose {
			text += "\nPlan digest   " + c.Run.Plan.Digest
			for _, action := range core.Actions(c.Run) {
				text += "\n" + demoCommand(action, "--context", c.Context, "--run", c.Run.ID)
			}
		}
		if c.Run.Checkpoint == "verified" || c.Run.Checkpoint == "committed" {
			fields["platformReadiness"] = "ready"
			fields["workloadVerification"] = "fixture-passed"
		}
		if c.Run.Fault != "" {
			fields["reason"] = c.Run.Fault
		}
	}
	return a.output(cmd, text, fields)
}

func writeJSON(path string, data any) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := errors.Join(encoder.Encode(data), file.Close()); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

func decodeJSON(path string, data any) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(data); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("%s must contain exactly one JSON value", path)
	}
	return nil
}
