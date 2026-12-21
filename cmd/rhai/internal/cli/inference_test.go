package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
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
				cmd.SetArgs([]string{"install", "--dry-run", "--context", "demo-direct", "--format", format, "--verbose"})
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
			if !strings.Contains(run("text"), previewText(p)) || strings.Contains(prerequisiteDetails(r), p.ReviewDigest) {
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
		{"--yes"}, {"--output", ""},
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

func TestInferenceRehearsal(t *testing.T) {
	for _, name := range []string{"demo-kind", "demo-ocp"} {
		t.Run(name, func(t *testing.T) {
			reader := &fakeReader{}
			run := func(args ...string) []byte {
				t.Helper()
				cmd := newCommand(nil, reader, false)
				var out bytes.Buffer
				cmd.SetOut(&out)
				cmd.SetArgs(append([]string{"--demo"}, args...))
				if err := cmd.Execute(); !errors.Is(err, Exit(1)) || len(reader.calls) > 0 {
					t.Fatal(err, reader.calls, out.String())
				}
				return out.Bytes()
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "review.json")
			args := []string{"install", "--product", "rhai-inference", "--dry-run", "--context", name, "--format", "json", "--output", path}
			output := run(args...)
			saved, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(output, saved) || !bytes.Contains(output, []byte(`"mock": true`)) || bytes.Contains(output, []byte("planDigest")) {
				t.Fatal(err, string(output))
			}
			if !bytes.Contains(run(args...), []byte("OUTPUT_FAILED")) {
				t.Fatal("overwrote review")
			}
			if !bytes.Contains(run("apply", path, "--format", "json"), []byte(`"reason": "REVIEW_ONLY"`)) {
				t.Fatal("accepted review")
			}
			demo := inferenceDemo{}
			m := &ui{width: 130, height: 60, live: &liveSession{reader: demo, rehearsal: true, ctx: t.Context()}}
			m.set(screenContext)
			if len(m.menu()) != 2 || strings.Contains(m.View().Content, "Live ·") {
				t.Fatal(m.View().Content)
			}
			cmd := m.inspectTarget(name)
			m.Update(cmd().(tea.BatchMsg)[0]())
			requireContent(t, m.View().Content, "RHAI Inference", "Preview only", "What needs attention")
			chooseStatusAction(t, m, "Review proposed installation")
			if strings.Contains(m.View().Content, "sha256:") {
				t.Fatal("review digest should be in Details")
			}
			m.key(tea.KeyPressMsg{Code: 'd'})
			requireContent(t, m.View().Content, core.PreviewInference(m.live.report).ReviewDigest)
			chooseStatusAction(t, m, "View resource and image inventory")
			requireContent(t, m.View().Content, "vllm-cpu", "storage-initializer", "ClusterServingRuntime")
			chooseStatusAction(t, m, "Save review and exit")
			requireContent(t, m.View().Content, "Save non-executable review")
			m.pathInput = []rune(path)
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			requireContent(t, m.View().Content, "Choose a new file")
			guided := filepath.Join(dir, "guided.json")
			m.pathInput = []rune(guided)
			if quit := m.key(tea.KeyPressMsg{Code: tea.KeyEnter}); quit == nil || m.live.savedReview != guided {
				t.Fatal("save did not finish")
			}
			got, err := os.ReadFile(guided)
			if err != nil || !bytes.Equal(got, output) {
				t.Fatal(err, string(got))
			}
		})
	}
}

func TestInferenceProviderChoice(t *testing.T) {
	demo := inferenceDemo{}
	r := demo.Inspect(t.Context(), "demo-ocp", nil)
	reader := &fakeReader{report: r}
	m := &ui{width: 60, height: 18, noColor: true, flow: flow{context: r.Context}, live: &liveSession{reader: reader, report: r, ctx: t.Context()}}
	m.set(screenStatus)
	view := m.View().Content
	t.Log(view)
	requireContent(t, view, "RHAI Inference", "Install missing cert-manager", "Preview only", "> Review proposed installation")
	if strings.Contains(view, "sha256:") || strings.Contains(view, "PR #") {
		t.Fatal(view)
	}
	p := core.PreviewInference(r)
	if !p.ManagedCertManager || p.Executable || p.Steps[0].Name != "cert-manager" || len(p.Providers) != 1 {
		t.Fatal(p)
	}
	chooseStatusAction(t, m, "Review proposed installation")
	if m.menu()[0].key != "save-review" {
		t.Fatal(m.View().Content)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	reader.report.CertManager = core.ProviderCheck{State: "controllers unverified"}
	cmd := chooseStatusAction(t, m, "Refresh checks")
	m.Update(cmd().(tea.BatchMsg)[0]())
	if len(reader.calls) != 1 || reader.calls[0] != r.Context || core.PreviewInference(m.live.report).ManagedCertManager {
		t.Fatal("stale managed proposal")
	}
	m.set(screenContext)
	m.live.rehearsal = true
	if cmd := m.key(tea.KeyPressMsg{Code: tea.KeyEsc}); cmd == nil {
		t.Fatal("picker did not exit")
	}
}

func TestHelmSimulationCommands(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "fixture")}
	for name, count := range map[string]int{"demo-kind": 2, "demo-ocp": 5} {
		args := []string{"install", "--product", core.InferenceProduct, "--context", name}
		invoke(t, store, 1, args...)
		a := invoke(t, store, 0, append(args, "--yes")...)
		if a["result"] != "committed" || len(a["run"].(map[string]any)["releases"].([]any)) != count {
			t.Fatal(a)
		}
		invoke(t, store, 1, append(args, "--yes")...)
		invoke(t, store, 0, "resume", "--context", name, "--run", a["runId"].(string))
		if status := invoke(t, store, 0, "status", "--context", name); status["result"] != "verified" {
			t.Fatal(status)
		}
	}
}
