package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

type selection struct {
	Product   string            `yaml:"product,omitempty"`
	Bundles   []string          `yaml:"featureBundles"`
	Provision map[string]string `yaml:"dependencyProvisioning,omitempty"`
}

func readSelection(path string) (selection, error) {
	if path == "" {
		return selection{}, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return selection{}, err
	}
	defer func() { _ = file.Close() }()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	var config selection
	if err := decoder.Decode(&config); err != nil {
		return selection{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return selection{}, fmt.Errorf("expected one selection document")
	}
	if config.Product != "" && config.Product != mock.Product {
		return selection{}, fmt.Errorf("unknown product %q", config.Product)
	}
	for id, value := range config.Provision {
		if id != mock.AgentSandbox || (value != "allow-install" && value != "reuse-only") {
			return selection{}, fmt.Errorf("unsupported dependencyProvisioning entry %s: %s", id, value)
		}
	}
	return config, nil
}

type flow struct {
	request      core.Request
	context      string
	installation string
	config       string
	lastConfig   *selection
	olmSource    string
	output       string
	previousPlan os.FileInfo
	saveConfig   string
	dryRun       bool
	action       string
	run          string
}

func (f *flow) inputs() (core.Request, error) {
	config, err := readSelection(f.config)
	if err != nil {
		return f.request, core.Block("CONFIG_INVALID", f.config+": "+err.Error(), "Correct the selection file and retry checks.")
	}
	// A retry rereads the file. Keep interactive choices for untouched fields.
	if previous := f.lastConfig; previous != nil {
		if (previous.Bundles == nil) != (config.Bundles == nil) || !slices.Equal(previous.Bundles, config.Bundles) {
			f.request.Bundles = nil
			f.request.Provision = ""
		}
		if previous.Provision[mock.AgentSandbox] != config.Provision[mock.AgentSandbox] {
			f.request.Provision = ""
		}
	}
	f.lastConfig = &config
	r := f.request
	if r.Bundles == nil {
		r.Bundles = config.Bundles
	}
	if r.Provision == "" {
		r.Provision = config.Provision[mock.AgentSandbox]
	}
	if f.olmSource != "" {
		if err := readOLMSource(f.olmSource); err != nil {
			return r, err
		}
		r.OLMSource = true
	}
	return r, nil
}

func (a *app) lifecycle(operation string) *cobra.Command {
	f := flow{request: core.Request{Operation: operation}}
	var product, referenceDir, approval string
	var yes bool
	cmd := &cobra.Command{
		Use: operation, Short: map[string]string{"upgrade": "Upgrade a release or change feature bundles", "install": "Preview Inference, install a private OpenShift reference or simulate with --demo"}[operation], Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if operation == "install" && (!a.demo || product == core.InferenceProduct) {
				if err := core.ValidateInferenceSelection(f.request.Enable); err != nil {
					return a.fail(cmd, err)
				}
			}
			if operation == "install" && (cmd.Flags().Changed("reference") || cmd.Flags().Changed("approve-reference")) {
				return a.referenceInstall(cmd, referenceDir, approval, f.dryRun)
			}
			if operation == "install" && (!a.demo || product == core.InferenceProduct) {
				preview := f
				if !a.demo && cmd.Flags().Changed("enable") && !cmd.Flags().Changed("dry-run") && !cmd.Flags().Changed("output") {
					preview.dryRun = true
				}
				return a.previewInstall(cmd, preview, product, yes)
			}
			if !cmd.Flags().Changed("product") && operation == "install" {
				product = mock.Product
			}
			if product != mock.Product {
				return fmt.Errorf("unknown mock product %q", product)
			}
			if cmd.Flags().Changed("output") {
				if f.output == "" {
					return fmt.Errorf("--output needs a plan file, for example --output plan.json")
				}
				if cmd.Flags().Changed("dry-run") && !f.dryRun {
					return fmt.Errorf("--output saves a preview. Remove --dry-run=false")
				}
				f.dryRun = true
			}
			if yes && (f.dryRun || f.request.Deployer == "argocd") {
				return fmt.Errorf("--yes requires a direct operation without --dry-run or --output")
			}
			if cmd.Flags().Changed("save-config") && f.saveConfig == "" {
				return fmt.Errorf("--save-config needs a selection file, for example --save-config selection.yaml")
			}
			f.context = a.context
			guided := a.guided() && !yes
			if !guided {
				if f.context == "" {
					return fmt.Errorf("unattended planning requires --context")
				}
				if f.request.Release == "" && (operation == "install" || operation == "convert" ||
					(f.config == "" && len(f.request.Enable)+len(f.request.Disable) == 0)) {
					return fmt.Errorf("supply --release for this operation")
				}
			}
			if f.output != "" {
				if f.saveConfig != "" {
					if err := checkPlanDestinations(f.output, f.saveConfig); err != nil {
						return err
					}
				}
				previous, err := inspectPlan(a.store, f.output)
				if err != nil {
					return a.fail(cmd, err)
				}
				f.previousPlan = previous
			}
			if guided {
				return a.runUI(cmd, screenContext, f)
			}
			if err := f.beginPreview(a.store); err != nil {
				return a.fail(cmd, err)
			}
			c, err := a.store.Get(f.context)
			if err != nil {
				return a.fail(cmd, err)
			}
			if err := checkSelectors(c, f.installation, "", ""); err != nil {
				return a.fail(cmd, err)
			}
			r, err := f.inputs()
			if err != nil {
				return a.fail(cmd, err)
			}
			plan, err := a.store.Plan(c, r)
			if err != nil {
				return a.fail(cmd, err)
			}
			if yes && plan.Payload.Deployer != "direct" {
				return fmt.Errorf("--yes requires a direct plan")
			}
			return a.finish(cmd, f, plan, yes, "cli-yes")
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&f.request.Release, "release", "", "target fixture release")
	flags.StringVar(&f.request.Deployer, "deployer", "", "owner for install or handoff (direct or argocd)")
	if operation != "convert" {
		flags.StringArrayVar(&f.request.Enable, "enable", nil, "add this feature bundle (repeatable)")
	}
	flags.StringVar(&f.config, "config", "", "read selection and dependency intent from YAML")
	flags.StringVar(&f.request.Registry, "registry", "", "fixture mirror prefix")
	flags.BoolVar(&f.dryRun, "dry-run", false, "preview without changing fixture state")
	flags.StringVar(&f.output, "output", "", "save a JSON plan for either deployer (implies --dry-run)")
	flags.BoolVar(&yes, "yes", false, "approve the resolved direct plan")
	if operation == "install" {
		flags.StringVar(&referenceDir, "reference", "", "directory of pinned unsigned OpenShift test inputs")
		flags.StringVar(&approval, "approve-reference", "", "install the reference on a clean test cluster using the reviewed digest")
		cmd.Example = `  rhai install --context NAME --dry-run
  rhai install --context NAME --enable inference-serving --dry-run
  rhai install --context NAME --reference DIR --dry-run
  rhai install --context NAME --reference DIR --approve-reference sha256:DIGEST
  rhai --demo install --product rhai-inference --context demo-kind --dry-run --output review.json
  rhai --demo install --product rhai-inference --context demo-ocp --yes
  rhai --demo install --context demo-direct --release 3.7.1 --dry-run --format json
  rhai --demo install --context demo-gitops --release 3.7.1 --output gitops-plan.json`
		flags.StringVar(&product, "product", "", "rhai-inference for preview or openshift-ai for the default demo")
		flags.Lookup("dry-run").Usage = "inspect live prerequisites and proposed order, or preview a demo install"
		flags.Lookup("output").Usage = "save a new Inference review with --dry-run or a demo plan"
		cmd.Long = "Use --context NAME --dry-run to inspect the default RHAI Inference CPU path. Inference Serving is selected by default. Use --enable inference-serving to choose it explicitly. With a live context, --enable alone previews the selection. Add --output FILE to save a non-executable review. Use --demo --product rhai-inference without --dry-run for an offline Helm simulation. Approve in the terminal or supply --context and --yes. Missing cert-manager is included in the proposal automatically. On a disposable OpenShift 4.22 cluster, use --reference DIR --dry-run to review the private experiment. Replace --dry-run with --approve-reference DIGEST to create shared resources and a CPU model. No automatic rollback."
		flags.StringVar(&f.saveConfig, "save-config", "", "export the reviewed bundle and dependency selection")
	} else {
		cmd.Example = `  rhai --demo upgrade --context demo-helm --release 3.7.1 --dry-run --format json
  rhai --demo upgrade --context demo-argocd --release 3.7.1 --output gitops-upgrade.json`
		product = mock.Product
		if operation == "convert" {
			cmd.Short = "Rehearse a management-only handoff between OLM and Helm"
			cmd.Example = `  rhai --demo convert --context demo-olm --release 3.7.0 --pause --output conversion.json`
			flags.StringVar(&f.olmSource, "from-olm", "", "fixture source inventory YAML")
		} else {
			flags.StringArrayVar(&f.request.Disable, "disable", nil, "remove this feature bundle (repeatable)")
		}
		flags.StringVar(&f.installation, "installation", "", "fixture installation ID")
		flags.BoolVar(&f.request.Pause, "pause", false, "leave the run verified for a separate commit")
	}
	return cmd
}

func providerDetails(dep core.Provider, indent string) []string {
	lines := []string{indent + dep.Resource}
	if a := dep.Access; a != nil {
		lines = []string{
			indent + "Run as       " + a.ExecutionIdentity,
			indent + "Permission   " + a.Verb + " " + a.Resource + "." + a.APIGroup,
			indent + "Target       " + a.Name + " in " + a.Namespace,
		}
	}
	if dep.Readiness != "" {
		lines = append(lines, indent+"Readiness    "+dep.Readiness)
	}
	if dep.RemoveOnRollback {
		lines = append(lines, indent+"Rollback     Remove provider created by this run")
	}
	return lines
}

// Keep the machine-readable boundary and the text explanation together.
func rollbackBoundary(p core.Payload) (code, description string) {
	switch {
	case len(p.Changes) == 0:
		return "no-op", "no changes to commit"
	case p.Deployer == "argocd":
		return "gitops", "advance stages through reviewed Git changes"
	case p.Pause:
		return "explicit-commit", "pause at verified · commit or roll back"
	case p.Operation == "convert":
		return "automatic-commit", "automatic after verification · OLM rollback requires a new plan"
	default:
		return "automatic-commit", "automatic after verification · closes rollback window"
	}
}

func preview(source releaseSource, plan core.Plan, details bool) string {
	p := plan.Payload
	target := p.TargetRelease
	if p.SourceRelease != "" && p.Conversion == nil && !configurationChange(p) {
		target = p.SourceRelease + " → " + target
	}
	lines := []string{
		"Target        " + productName + " · " + p.Context,
		"Cluster ID    " + p.ClusterID,
		"Release       " + target,
		"Management    " + deployerLabel(p.TargetManager()),
		"Bundles       " + strings.Join(p.Effective, ", "),
	}
	if p.ConversionRunID != "" {
		lines = append(lines, "Conversion    "+p.ConversionRunID+" · "+p.Installation)
	} else if details {
		lines = append(lines, "Installation ID  "+p.Installation)
	}
	if p.Registry != "" {
		lines = append(lines, "Mirror        "+p.Registry+" · fixture reference")
	}
	catalog, _ := source.Catalog(p.TargetRelease)
	for _, id := range p.Effective {
		if details && len(p.BundleComponents[id]) > 0 {
			lines = append(lines, "Components    "+id+" · "+strings.Join(p.BundleComponents[id], ", "))
		}
		if !slices.Contains(p.Requested, id) {
			lines = append(lines, "Required      "+id+" · required by "+core.RequiredBy(catalog, p.Effective, id))
		}
	}
	for _, dep := range p.Dependencies {
		lines = append(lines, fmt.Sprintf("Dependency    %s · %s · owner %s", dep.ID, dep.Action, dep.Owner))
		if details {
			lines = append(lines, providerDetails(dep, "              ")...)
		}
	}
	if len(p.Changes) == 0 {
		lines = append(lines, "Changes       none")
	}
	for _, change := range p.Changes {
		lines = append(lines, "Change        "+change)
	}
	if notice := mock.ReturnNotice(p); notice != "" {
		lines = append(lines, "Policy        "+notice)
	}
	if p.Conversion != nil {
		lines = append(lines, retainedWorkloads(p, details)...)
	}
	if p.Operation != "install" {
		_, boundary := rollbackBoundary(p)
		lines = append(lines, "Recovery      "+p.RecoveryClass+" · "+boundary)
	}
	return strings.Join(append(lines, "Blockers      none", "Plan digest   "+plan.Digest), "\n")
}

func (a *app) finish(cmd *cobra.Command, f flow, plan core.Plan, approved bool, mode string) error {
	p := plan.Payload
	if !approved && !f.dryRun {
		return a.fail(cmd, core.Block("PLAN_APPROVAL_REQUIRED", "The plan needs approval.", "Save a preview with --output plan.json and review it before running rhai --demo apply."))
	}
	fields := map[string]any{
		"target": p.Context, "clusterId": p.ClusterID, "installationId": p.Installation, "changes": p.Changes,
		"sourceRelease": p.SourceRelease, "targetRelease": p.TargetRelease, "deployer": p.Deployer,
		"requestedFeatureBundles": p.Requested, "effectiveFeatureBundles": p.Effective,
		"bundleComponents": p.BundleComponents,
		"dependencies":     p.Dependencies, "planDigest": plan.Digest, "result": "preview",
	}
	fields["operation"] = p.Operation
	if p.ConversionRunID != "" {
		fields["conversionRunId"] = p.ConversionRunID
	}
	if p.Conversion != nil {
		fields["conversion"], fields["targetManager"] = p.Conversion, p.TargetManager()
	}
	if notice := mock.ReturnNotice(p); notice != "" {
		fields["returnNotice"], fields["closesReturn"] = notice, p.ClosesReturn
	}
	if p.Operation != "install" {
		boundary, _ := rollbackBoundary(p)
		fields["recoveryClass"] = p.RecoveryClass
		fields["pauseBeforeCommit"] = p.Pause
		fields["rollbackBoundary"] = boundary
	}
	text := preview(a.store, plan, a.verbose)
	if f.saveConfig != "" {
		if f.output == "" {
			if err := writeSelection(f.saveConfig, plan); err != nil {
				return a.fail(cmd, err)
			}
		}
		text += "\nSelection     " + displayField(f.saveConfig)
	}
	switch {
	case f.output != "":
		if err := exportPlan(f.output, f.saveConfig, plan); err != nil {
			return a.fail(cmd, err)
		}
		text += "\nSaved plan    " + displayField(f.output)
		fields["output"] = f.output
		next := a.applyHint(plan, f.output, "", a.format == "json")
		fields["nextAction"] = next
		text += "\nNext          " + displayField(next)
	case approved && !f.dryRun:
		if a.format == "json" && mock.ReturnNotice(p) != "" {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), mock.ReturnNotice(p))
		}
		if a.format == "text" {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "RHAI mock · approving this fixture plan\n"+text)
		}
		return a.applyDirect(cmd, f.context, plan, plan.Digest, mode)
	}
	return a.output(cmd, text, fields)
}

func (a *app) applyHint(plan core.Plan, path, renderTo string, unattended bool) string {
	// A positional filename starting with a dash would be parsed as a flag.
	if strings.HasPrefix(path, "-") {
		path = "./" + path
	}
	args := []string{"apply", path}
	if plan.Payload.Deployer == "direct" {
		target := plan.Payload.Context
		if unattended && a.context != "" {
			target = a.context
		}
		args = append(args, "--context", target)
	} else if unattended {
		if renderTo == "" {
			renderTo = "./gitops"
		}
		args = append(args, "--render-to", renderTo)
	}
	if !unattended {
		return demoCommand(args...)
	}
	if a.format == "json" {
		args = append(args, "--format", "json")
	}
	return demoCommand(args...) + ` --approved-digest "$APPROVED_PLAN_DIGEST"`
}

func newSelection(ids []string, provision string) selection {
	config := selection{Product: mock.Product, Bundles: ids}
	if provision != "" {
		config.Provision = map[string]string{mock.AgentSandbox: provision}
	}
	return config
}

func writeSelection(path string, plan core.Plan) error {
	return newSelection(plan.Payload.Requested, plan.Payload.Provision).save(path)
}

func (config selection) save(path string) error {
	_, err := config.create(path)
	return err
}

func (config selection) create(path string) (os.FileInfo, error) {
	data, err := yaml.Marshal(config)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err == nil {
		_, err = file.Write(data)
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, errors.Join(err, discardSelection(path, info))
	}
	return info, nil
}

func (a *app) applyCommand() *cobra.Command {
	var approved, renderTo string
	cmd := &cobra.Command{
		Use: "apply PLAN", Short: "Apply or render an approved mock plan", Args: cobra.ExactArgs(1),
		Example: `  rhai --demo apply install-plan.json --context demo-direct
  rhai --demo apply gitops-plan.json
  rhai --demo apply gitops-plan.json --render-to ./gitops --approved-digest "$APPROVED_PLAN_DIGEST"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var plan core.Plan
			if err := decodeJSON(args[0], &plan); err != nil {
				var review map[string]json.RawMessage
				if decodeJSON(args[0], &review) == nil && review["preview"] != nil {
					return a.fail(cmd, core.Block("REVIEW_ONLY", "This file is a non-executable review.", "Use a reviewed demo plan for simulated apply."))
				}
				return a.fail(cmd, err)
			}
			if cmd.Flags().Changed("approved-digest") && approved == "" {
				return fmt.Errorf("--approved-digest needs the digest from the reviewed plan")
			}
			gitops := plan.Payload.Deployer == "argocd"
			if gitops && a.context != "" && a.context != plan.Payload.Context {
				return a.fail(cmd, core.Block("CLUSTER_ID_MISMATCH", "The GitOps plan targets "+plan.Payload.Context+".", "Omit --context for offline rendering or select the recorded context."))
			}
			guided := approved == "" && a.guided()
			if gitops && renderTo == "" && (!guided || cmd.Flags().Changed("render-to")) {
				return fmt.Errorf("choose a new GitOps directory with --render-to DIR, for example %s", a.applyHint(plan, args[0], "", true))
			}
			if !gitops && cmd.Flags().Changed("render-to") {
				return fmt.Errorf("--render-to is only for Argo CD plans. Review the direct plan before applying it without --render-to")
			}
			if !guided && approved == "" {
				next := a.applyHint(plan, args[0], renderTo, true)
				return a.fail(cmd, core.Block("PLAN_APPROVAL_REQUIRED", "A reviewed digest is required.", next))
			}
			context := a.contextOrDefault()
			if guided {
				if err := a.store.Verify(plan, plan.Digest); err != nil {
					return a.fail(cmd, err)
				}
				if gitops {
					context = plan.Payload.Context
				} else {
					cluster, err := a.store.Get(context)
					if err != nil {
						return a.fail(cmd, err)
					}
					if cluster.ID != plan.Payload.ClusterID {
						return a.fail(cmd, core.Block("CLUSTER_ID_MISMATCH", "The plan targets "+plan.Payload.Context+" rather than "+context, "Select the plan's fixture context using --context."))
					}
				}
				return a.runUI(cmd, screenReview, flow{context: context, output: renderTo, action: "apply", request: core.Request{
					Operation: plan.Payload.Operation,
				}}, plan)
			}
			if gitops {
				if err := renderStages(a.store, renderTo, plan, approved, "external", ""); err != nil {
					return a.fail(cmd, err)
				}
				if len(plan.Payload.Changes) == 0 {
					return a.noChanges(cmd, plan, nil)
				}
				return a.output(cmd, "Rendered      "+renderTo, map[string]any{"result": "rendered", "output": renderTo, "planDigest": plan.Digest})
			}
			return a.applyDirect(cmd, context, plan, approved, "external")
		},
	}
	cmd.Flags().StringVar(&approved, "approved-digest", "", "full digest from plan review")
	cmd.Flags().StringVar(&renderTo, "render-to", "", "new local directory for Argo CD stages (required unattended)")
	return cmd
}

func (a *app) applyDirect(cmd *cobra.Command, context string, plan core.Plan, approved, mode string) error {
	result, err := a.store.Apply(context, plan, approved, mode)
	if err != nil {
		return a.fail(cmd, err)
	}
	if len(plan.Payload.Changes) == 0 {
		return a.noChanges(cmd, plan, result.Cluster.Installation)
	}
	for _, event := range result.Events {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Mock · "+event)
	}
	return a.clusterResult(cmd, result.Cluster)
}

func (a *app) noChanges(cmd *cobra.Command, plan core.Plan, installation *core.Installation) error {
	fields := map[string]any{
		"result": "no-op", "context": plan.Payload.Context, "clusterId": plan.Payload.ClusterID,
		"planDigest": plan.Digest, "changes": plan.Payload.Changes,
	}
	if installation != nil {
		fields["installation"] = installation
	}
	return a.output(cmd, "No changes to apply\nPlan digest   "+plan.Digest, fields)
}

func renderStages(backend planVerifier, dir string, plan core.Plan, approved, mode, configPath string) error {
	if err := backend.Verify(plan, approved); err != nil {
		return err
	}
	if plan.Payload.Deployer != "argocd" {
		return fmt.Errorf("stage previews require an argocd plan")
	}
	// Empty plans still require a matching approval, but have no stages.
	if len(plan.Payload.Changes) == 0 {
		return nil
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	stages := []string{"preflight", "apply", "verify", "commit"}
	for _, dep := range plan.Payload.Dependencies {
		if dep.Action == "install" {
			stages = []string{"preflight", "provision-provider", "verify-provider-ready", "apply", "verify", "commit"}
			break
		}
	}
	data := map[string]any{"schemaVersion": 1, "mock": true, "deployable": false,
		"plan": plan, "approvalMode": mode, "desiredStage": "preflight", "stages": stages}
	// Reserve the directory first. A rejected destination must leave the
	// selection available for editing and a later, explicitly approved retry.
	err := withSelection(configPath, plan, func() error {
		return writeJSON(filepath.Join(dir, "stage-preview.json"), data)
	})
	if err != nil {
		_ = os.Remove(dir)
		return err
	}
	return nil
}
