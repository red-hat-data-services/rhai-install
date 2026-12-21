package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func TestInferencePreview(t *testing.T) {
	for _, platform := range []string{"OpenShift", "Kubernetes"} {
		t.Run(platform, func(t *testing.T) {
			r := core.Inspection{ClusterID: "cluster-a", Platform: platform, Kubernetes: "v1.36.1", ReadyNodes: 1,
				Blockers:   []*core.Problem{core.Block("REQUIREMENTS_PENDING", "Missing verified product.", "Check inputs.")},
				ServedAPIs: map[string][]string{"cert-manager.io/v1": {"issuers", "certificates", "clusterissuers"}, "gateway.networking.k8s.io/v1": {}}}
			if platform == "OpenShift" {
				r.OpenShift = "4.22.1"
			}
			run := func(format string) string {
				t.Helper()
				reader := &fakeReader{report: r}
				cmd := newCommand(nil, reader, false)
				var out bytes.Buffer
				cmd.SetOut(&out)
				cmd.SetArgs([]string{"install", "--dry-run", "--context", "demo-direct", "--format", format})
				if err := cmd.Execute(); !errors.Is(err, Exit(1)) || len(reader.calls) != 1 || reader.calls[0] != "demo-direct" {
					t.Fatal(err, reader.calls, out.String())
				}
				return out.String()
			}
			first := run("json")
			if first != run("json") || strings.Contains(first, "planDigest") {
				t.Fatal(first)
			}
			var got struct {
				Preview                   *core.InferencePreview
				Mode, Result, Eligibility string
				Mock                      bool
			}
			if err := json.Unmarshal([]byte(first), &got); err != nil || got.Preview == nil || got.Mode != "live" || got.Mock || got.Result != "incomplete" || got.Eligibility != "incomplete" {
				t.Fatal(err, first)
			}
			p := got.Preview
			if p.Product != "rhai-inference" || p.Bundle != "inference-serving" {
				t.Fatal(p.Product, p.Bundle)
			}
			if len(p.Steps) != 4 || p.Steps[1].Name != "kserve" || p.Steps[2].Name != "serving-runtimes" {
				t.Fatal(p.Steps)
			}
			if len(p.Providers) != 2 || len(p.Providers[0].Missing) != 0 || len(p.Providers[1].Missing) != 3 {
				t.Fatal(p.Providers)
			}
			if (platform == "OpenShift") != strings.Contains(p.Endpoint, "TLS") {
				t.Fatal(p.Endpoint)
			}
			if !strings.Contains(run("text"), previewText(p)) || !strings.Contains(prerequisiteDetails(r), previewText(p)) {
				t.Fatal("CLI and guided prerequisites disagree with JSON")
			}
			r.Blockers = append(r.Blockers, core.Block("EXISTING_INSTALLATION", "Already installed.", "Select a different cluster."))
			if strings.Contains(run("json"), `"preview"`) || !strings.Contains(run("text"), "Verify ownership of the detected records") {
				t.Fatal("existing installation must block preview")
			}
			r.Blockers = nil
			r.Failed = true
			if strings.Contains(run("json"), `"preview"`) {
				t.Fatal("failed read produced a preview")
			}
		})
	}
}

func TestInferencePreviewRejectsUnsupportedInputsBeforeDiscovery(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"--yes"}, {"--output", filepath.Join(dir, "plan.json")},
		{"--release", "3.7.0"}, {"--product", "openshift-ai"},
		{"--enable", "maas"}, {"--deployer", "argocd"},
		{"--config", "missing.yaml"}, {"--save-config", filepath.Join(dir, "selection.yaml")},
		{"--registry", "mirror.invalid"},
	} {
		reader := &fakeReader{}
		cmd := newCommand(nil, reader, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"install", "--context", "demo-direct", "--dry-run", "--format", "json"}, args...))
		if err := cmd.Execute(); !errors.Is(err, Exit(1)) || len(reader.calls) != 0 || !strings.Contains(out.String(), `"result": "blocked"`) {
			t.Fatal(args, err, reader.calls, out.String())
		}
	}
}
