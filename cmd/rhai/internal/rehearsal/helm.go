// Package rehearsal executes synthetic Inference releases using Helm's in-memory
// storage and a fake Kubernetes client. It never constructs a REST client.
package rehearsal

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart/common"
	chart "helm.sh/helm/v4/pkg/chart/v2"
	"helm.sh/helm/v4/pkg/kube"
	"helm.sh/helm/v4/pkg/kube/fake"
	release "helm.sh/helm/v4/pkg/release/v1"
	"helm.sh/helm/v4/pkg/storage"
	"helm.sh/helm/v4/pkg/storage/driver"
)

//go:embed templates/*.yaml
var templates embed.FS

type stage struct {
	Name      string `json:"release"`
	Namespace string `json:"namespace"`
	Digest    string `json:"manifestDigest"`
}

func memoryHelm() *action.Configuration {
	cfg := action.NewConfiguration(action.ConfigurationSetLogger(slog.DiscardHandler))
	cfg.Releases = storage.Init(driver.NewMemory())
	cfg.KubeClient = &fake.PrintingKubeClient{Out: io.Discard}
	cfg.Capabilities = common.DefaultCapabilities.Copy()
	return cfg
}

func runHelm(ctx context.Context, cfg *action.Configuration, s stage, values map[string]any, preview bool) (string, error) {
	body, err := templates.ReadFile("templates/" + s.Name + ".yaml")
	if err != nil {
		return "", err
	}
	c := &chart.Chart{
		Metadata:  &chart.Metadata{APIVersion: "v2", Name: s.Name, Version: "0.1.0-demo"},
		Templates: []*common.File{{Name: "templates/resources.yaml", Data: body}},
	}
	op := action.NewInstall(cfg)
	op.ReleaseName, op.Namespace = s.Name, s.Namespace
	op.Timeout = 180 * time.Second
	op.WaitStrategy = kube.StatusWatcherStrategy
	op.SkipCRDs = true
	if preview {
		op.DryRunStrategy = action.DryRunClient
	}
	result, err := op.RunWithContext(ctx, c, values)
	if err != nil {
		return "", err
	}
	rel, ok := result.(*release.Release)
	if !ok || rel.Manifest == "" || rel.Name != s.Name || rel.Namespace != s.Namespace {
		return "", fmt.Errorf("unexpected Helm release for %s", s.Name)
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(rel.Manifest))), nil
}

func prepare(ctx context.Context, r core.Inspection) ([]stage, map[string]any, error) {
	p := core.PreviewInference(r)
	if p == nil || r.IdentitySource != "synthetic" || r.ClusterID != "fixture-"+r.Context || (r.Context != "demo-ocp" && r.Context != "demo-kind") {
		return nil, nil, fmt.Errorf("expected an isolated Inference fixture")
	}
	images := map[string]any{}
	for _, step := range p.Steps {
		for _, image := range step.Images {
			images[image.Name] = image.Source
		}
	}
	values := map[string]any{"images": images, "gateway": "external/gateway"}
	var stages []stage
	add := func(name, ns string) { stages = append(stages, stage{Name: name, Namespace: ns}) }
	if p.ManagedCertManager {
		add("cert-manager", "cert-manager")
		add("serving-issuer", "rhai-inference")
	} else if r.CertManager.State != "reuse candidate" {
		return nil, nil, fmt.Errorf("cert-manager is unavailable")
	}
	switch r.Gateway.State {
	case "accepted class only":
		values["class"] = "fixture-edge"
		values["gateway"] = "rhai-inference/inference-gateway"
		add("inference-gateway", "rhai-inference")
	case "endpoint candidate":
	default:
		return nil, nil, fmt.Errorf("a compatible GatewayClass is required")
	}
	add("kserve", "rhai-inference")
	add("serving-runtimes", "rhai-inference")
	for i, s := range stages {
		digest, err := runHelm(ctx, memoryHelm(), s, values, true)
		if err != nil {
			return nil, nil, err
		}
		stages[i].Digest = digest
	}
	return stages, values, nil
}
