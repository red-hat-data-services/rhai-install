package cli

import (
	"context"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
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
			Context: name, LocalTarget: target, APIServer: target.Server,
			IdentitySource: "synthetic", ClusterID: "fixture-" + name,
			Platform: "Kubernetes", Kubernetes: "v1.36.1", ReadyNodes: 1,
			TotalNodes: 1, TotalReadyNodes: 1, CPU: "8", Memory: "32Gi",
			ServedAPIs: map[string][]string{"cert-manager.io/v1": {"certificates", "issuers", "clusterissuers"}, "gateway.networking.k8s.io/v1": {"gatewayclasses", "gateways", "httproutes"}},
			Blockers:   []*core.Problem{core.Block("REQUIREMENTS_PENDING", "Synthetic discovery only.", "Review the proposed inventory.")}}
		if name == "demo-ocp" {
			r.Platform = "OpenShift"
			r.OpenShift = "4.22.1"
		}
		return r
	}
	return core.Inspection{Context: name, Failed: true, Blockers: []*core.Problem{core.Block("CONTEXT_NOT_FOUND", "Unknown Inference fixture.", "Choose demo-kind or demo-ocp.")}}
}
