package cli

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/rehearsal"
	"github.com/spf13/cobra"
)

// These synthetic observations exercise both review paths without ever
// opening a kubeconfig. Versions are examples, not qualification decisions.
type inferenceDemo struct{}

func (inferenceDemo) Contexts() ([]core.Target, *core.Problem) {
	return []core.Target{{Name: "demo-kind", Cluster: "demo-kind", Namespace: "default", Server: "https://kind.invalid"}, {Name: "demo-ocp", Cluster: "demo-ocp", Namespace: "default", Server: "https://ocp.invalid"}}, nil
}

func (d inferenceDemo) Inspect(_ context.Context, name string, _ func(string)) core.Inspection {
	targets, _ := d.Contexts()
	for _, target := range targets {
		if target.Name != name {
			continue
		}
		r := core.Inspection{
			CertManager: core.ProviderCheck{State: "reuse candidate", Action: "Verify provider ownership and bind a ready issuer."},
			Gateway:     core.ProviderCheck{State: "endpoint candidate", Action: "Confirm Gateway ownership, DNS and route access."},
			Context:     name, LocalTarget: target, APIServer: target.Server,
			IdentitySource: "synthetic", ClusterID: "fixture-" + name,
			Platform: "Kubernetes", Kubernetes: "v1.36.1", ReadyNodes: 1,
			TotalNodes: 1, TotalReadyNodes: 1, CPU: "8", Memory: "32Gi",
			ServedAPIs: map[string][]string{"cert-manager.io/v1": {"certificates", "issuers", "clusterissuers"}, "gateway.networking.k8s.io/v1": {"gatewayclasses", "gateways", "httproutes"}},
			Blockers:   []*core.Problem{core.Block("REQUIREMENTS_PENDING", "Synthetic discovery only.", "Review the proposed inventory.")}}
		if name == "demo-ocp" {
			r.CertManager = core.ProviderCheck{State: "missing", Action: "Review proposed cert-manager provisioning and verify the issuer binding."}
			r.ServedAPIs["cert-manager.io/v1"] = []string{}
			r.Gateway = core.ProviderCheck{State: "accepted class only", Action: "Rehearse a namespaced HTTPS Gateway using the external fixture class and TLS reference."}
			r.Platform = "OpenShift"
			r.OpenShift = "4.22.1"
		}
		return r
	}
	return core.Inspection{Context: name, Failed: true, Blockers: []*core.Problem{core.Block("CONTEXT_NOT_FOUND", "Unknown Inference fixture.", "Choose demo-kind or demo-ocp.")}}
}

func inferenceContext(name string) bool { return name == "demo-kind" || name == "demo-ocp" }

func (a *app) inferenceBundles(cmd *cobra.Command, release, filter string) error {
	version, bundle, err := core.InferenceCatalog()
	if err != nil {
		return a.fail(cmd, err)
	}
	if release != "" && release != version {
		return a.fail(cmd, core.Block("RELEASE_UNAVAILABLE", "Unknown Inference preview release.", "Use --release "+version+" or omit --release."))
	}
	lines := []string{"RHAI Inference · " + version + " · preview only"}
	matches := []core.Bundle{}
	if matchesBundle(bundle, filter) {
		matches = append(matches, bundle)
		lines = append(lines, bundle.Label+" · selected by default", "  Includes the CPU model runtime", "  Bundle ID · "+bundle.ID)
	}
	maas := core.Bundle{ID: "maas", Label: "Models as a Service", Selection: "unavailable", Components: []string{}}
	if matchesBundle(maas, filter) {
		matches = append(matches, maas)
		lines = append(lines, maas.Label+" · coming soon", "  Bundle ID · "+maas.ID)
	}
	if len(matches) == 0 {
		lines = append(lines, "No matching bundles. Try a different name or component.")
	}
	return a.output(cmd, strings.Join(lines, "\n"), map[string]any{
		"product": core.InferenceProduct, "productVersion": version, "featureBundles": matches,
	})
}

type inferenceStorage interface{ RehearsalPath(string) (string, error) }

func (a *app) runInferenceDemo(cmd *cobra.Command, approval, resume string) error {
	store, ok := a.store.(inferenceStorage)
	if !a.demo || !ok || !inferenceContext(a.context) {
		return a.fail(cmd, core.Block("CONTEXT_REQUIRED", "Choose an Inference fixture.", "Use --demo --context demo-kind or --demo --context demo-ocp."))
	}
	path, err := store.RehearsalPath(a.context)
	if err != nil {
		return a.fail(cmd, err)
	}
	var run rehearsal.Run
	if cmd.Name() == "status" || approval == "" && resume == "" {
		run, err = rehearsal.Load(path)
		if err == nil && run.Context != a.context {
			return a.fail(cmd, core.Block("CONTEXT_MISMATCH", "The recorded fixture differs from the requested target.", "Use a fresh RHAI_MOCK_STATE path."))
		}
		if resume != "" && (errors.Is(err, os.ErrNotExist) || err == nil && run.ID != resume) {
			return a.fail(cmd, core.Block("RUN_NOT_FOUND", "No matching simulation on "+a.context+".", demoCommand("status", "--context", a.context)))
		}
		if errors.Is(err, os.ErrNotExist) {
			return a.output(cmd, "No simulation recorded on "+a.context, map[string]any{"context": a.context, "result": "empty"})
		}
	} else {
		inspect := func() core.Inspection { return (inferenceDemo{}).Inspect(cmd.Context(), a.context, nil) }
		run, err = rehearsal.Execute(cmd.Context(), path, inspect, approval, resume)
	}
	if err != nil {
		next := demoCommand("status", "--context", a.context)
		if run.ID != "" && run.Phase != "verified" {
			next = demoCommand("resume", "--context", a.context, "--run", run.ID)
		}
		return a.fail(cmd, core.Block("SIMULATION_STOPPED", err.Error(), next))
	}
	lines := []string{"Offline Helm simulation · " + run.Context, "Run " + run.ID + " · " + run.Phase}
	lines = append(lines, inferenceBundleSummary()...)
	if a.verbose {
		for _, s := range run.Releases {
			lines = append(lines, "  "+s.Namespace+"/"+s.Name)
		}
	}
	fields := map[string]any{"result": run.Phase, "run": run, "context": run.Context, "runId": run.ID}
	if run.Prediction != "" {
		lines = append(lines, "Synthetic prediction · "+run.Prediction)
	}
	if run.Phase != "verified" {
		next := demoCommand("resume", "--context", run.Context, "--run", run.ID)
		fields["nextAction"] = next
		if run.Phase == "committed" {
			lines = append(lines, "Installation committed. Run the following command to verify a second prediction after exit.")
			fields["verification"] = "postCommitPending"
		} else {
			lines = append(lines, "Simulation interrupted. Resume from the last checkpoint.")
		}
		lines = append(lines, next)
	}
	return a.output(cmd, strings.Join(lines, "\n"), fields)
}
