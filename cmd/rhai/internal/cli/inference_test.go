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
		{"--enable", "maas"}, {"--enable", "inference-serving", "--enable", "maas"}, {"--deployer", "argocd"},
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

func TestInferenceFeatureBundles(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "fixture")}
	args := []string{"bundles", "--product", core.InferenceProduct}
	p := core.PreviewInference((inferenceDemo{}).Inspect(t.Context(), "demo-ocp", nil))
	for _, filter := range []string{p.Bundle, "Inference Serving", "KServe", p.Predictor} {
		result := invoke(t, store, 0, append(args, "--filter", filter, "--release", p.Version)...)
		items := result["featureBundles"].([]any)
		if len(items) != 1 || result["productVersion"] != p.Version {
			t.Fatal(result)
		}
		b := items[0].(map[string]any)
		if b["id"] != p.Bundle || b["selection"] != "default" || b["label"] != "Inference Serving" {
			t.Fatal(b)
		}
	}
	if got := invoke(t, store, 0, append(args, "--filter", "cert-manager")...); len(got["featureBundles"].([]any)) != 0 {
		t.Fatal(got)
	}
	invoke(t, store, 1, append(args, "--release", "unknown")...)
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
			requireContent(t, m.View().Content, "RHAI Inference", "Preview only", "Resolve prerequisites")
			chooseStatusAction(t, m, "Select feature bundles")
			chooseStatusAction(t, m, "Review proposed installation")
			summary := m.View().Content
			plain := string(run("install", "--product", core.InferenceProduct, "--dry-run", "--context", name))
			if !strings.Contains(plain, proposalSummary(core.PreviewInference(m.live.report))) || strings.Contains(strings.ToLower(plain), "kserve") {
				t.Fatal(plain)
			}
			requireContent(t, summary, "Install RHAI Inference", "Feature bundles", "Inference Serving · selected", "Includes the CPU model runtime")
			if strings.Contains(summary, "sha256:") || strings.Contains(strings.ToLower(summary), "kserve") {
				t.Fatal("component names and review digest belong in Details", summary)
			}
			if strings.Contains(summary, "+ Install cert-manager") != (name == "demo-ocp") {
				t.Fatal(summary)
			}
			m.key(tea.KeyPressMsg{Code: 'd'})
			requireContent(t, m.View().Content, "kserve", core.PreviewInference(m.live.report).ReviewDigest)
			chooseStatusAction(t, m, "View resource and image inventory")
			m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
			if m.cursor != 0 || m.live.page != "proposal" {
				t.Fatal("inventory did not return to the primary action")
			}
			chooseStatusAction(t, m, "View resource and image inventory")
			requireContent(t, m.View().Content, "kserve", "vllm-cpu", "storage-initializer", "ClusterServingRuntime")
			chooseStatusAction(t, m, "Save review and exit")
			requireContent(t, m.View().Content, "Save installation review", "./rhai-review-", ".json", "Ctrl+U", "cannot be applied")
			m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
			if m.menu()[m.cursor].key != "save-review" || m.live.page != "inventory" {
				t.Fatal(m.View().Content)
			}
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			m.key(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			requireContent(t, m.View().Content, "Enter a new filename")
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

func TestSuggestedReviewPath(t *testing.T) {
	t.Chdir(t.TempDir())
	r := (inferenceDemo{}).Inspect(t.Context(), "demo-ocp", nil)
	m := &ui{live: &liveSession{report: r, rehearsal: true}}
	m.liveAction("save-review")
	if quit := m.key(tea.KeyPressMsg{Code: tea.KeyEnter}); quit == nil {
		t.Fatal(m.feedback)
	}
	path := m.live.savedReview
	if filepath.Dir(path) != "." || !strings.HasPrefix(path, "./rhai-review-") || filepath.Ext(path) != ".json" {
		t.Fatal(path)
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(data, []byte(`"executable": false`)) {
		t.Fatal(err, string(data))
	}
}

func TestBlockedInferenceReadiness(t *testing.T) {
	r := (inferenceDemo{}).Inspect(t.Context(), "demo-ocp", nil)
	r.IdentitySource = "ClusterVersion"
	r.Gateway = core.ProviderCheck{State: "no GatewayClass found", Action: "Ask the administrator to provide a GatewayClass."}
	reader := &fakeReader{report: r}
	for _, args := range [][]string{{"status"}, {"install", "--dry-run"}} {
		for _, format := range []string{"json", "text"} {
			var out bytes.Buffer
			cmd := newCommand(nil, reader, false)
			cmd.SetOut(&out)
			cmd.SetArgs(append(args, "--context", r.Context, "--format", format))
			err := cmd.Execute()
			if args[0] == "status" && err != nil || args[0] == "install" && !errors.Is(err, Exit(1)) {
				t.Fatal(err)
			}
			if format == "text" {
				requireContent(t, out.String(), "GatewayClass", r.Gateway.Action, "cert-manager")
				if args[0] == "status" {
					requireContent(t, out.String(), "! GatewayClass", "Missing", "○ Installation permissions", "preview only")
				}
				continue
			}
			var result struct{ Readiness core.InferenceReadiness }
			if json.Unmarshal(out.Bytes(), &result) != nil || result.Readiness.State != "blocked" || result.Readiness.NextAction != r.Gateway.Action {
				t.Fatal(out.String())
			}
		}
	}
	m := &ui{width: 60, height: 18, noColor: true, live: &liveSession{reader: reader, report: r, ctx: t.Context()}}
	m.set(screenStatus)
	requireContent(t, m.View().Content, "signed release pending", "no GatewayClass found", "> Resolve prerequisites")
	chooseStatusAction(t, m, "Resolve prerequisites")
	summary := m.View().Content
	requireContent(t, summary, "1 prerequisite needs administrator action", "! GatewayClass", "Missing", "+ cert-manager", "Proposed", "○ Release verification", "○ Installation permissions", "> View GatewayClass setup instructions")
	if strings.Contains(summary, "CRDs") || strings.Contains(summary, "PgUp") {
		t.Fatal(summary)
	}
	m.key(tea.KeyPressMsg{Code: 'd'})
	requireContent(t, m.View().Content, "Prerequisite details", r.Gateway.Action, "CRDs")
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.View().Content != summary {
		t.Fatal(m.View().Content)
	}
	chooseStatusAction(t, m, "View GatewayClass setup instructions")
	requireContent(t, m.View().Content, "openshift.io/gateway-controller/v1", "oc get gatewayclass", "ACCEPTED")
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.View().Content != summary {
		t.Fatal(m.View().Content)
	}
	reader.report.Gateway = core.ProviderCheck{State: "endpoint candidate"}
	cmd := chooseStatusAction(t, m, "Refresh checks")
	m.Update(cmd().(tea.BatchMsg)[0]())
	if m.live.page != "" || m.menu()[m.cursor].key != "feature-bundles" {
		t.Fatal(m.View().Content)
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
	requireContent(t, view, "RHAI Inference", "cert-manager · shared installation", "Preview only", "> Select feature bundles")
	if strings.Contains(view, "sha256:") || strings.Contains(view, "PR #") {
		t.Fatal(view)
	}
	p := core.PreviewInference(r)
	if !p.ManagedCertManager || p.Executable || p.Steps[0].Name != "cert-manager" || len(p.Providers) != 1 {
		t.Fatal(p)
	}
	chooseStatusAction(t, m, "Select feature bundles")
	chooseStatusAction(t, m, "Review proposed installation")
	if m.menu()[0].key != "save-review" {
		t.Fatal(m.View().Content)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	chooseStatusAction(t, m, "View prerequisites")
	requireContent(t, m.View().Content, "This review cannot install", "> Select feature bundles")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	chooseStatusAction(t, m, "Review proposed installation")
	requireContent(t, m.View().Content, "cannot install", "> Save review and exit")
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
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
		status := invoke(t, store, 0, "status", "--context", name, "--run", a["runId"].(string))
		if status["verification"] != "postCommitPending" {
			t.Fatal(status)
		}
		missing := invoke(t, store, 1, "status", "--context", name, "--run", "wrong")
		if missing["reason"] != "RUN_NOT_FOUND" {
			t.Fatal(missing)
		}
		invoke(t, store, 0, "resume", "--context", name, "--run", a["runId"].(string))
		if status := invoke(t, store, 0, "status", "--context", name); status["result"] != "verified" {
			t.Fatal(status)
		}
	}
}

func TestReferenceFlagsFailClosed(t *testing.T) {
	for _, args := range [][]string{
		{"--reference", "dir", "--dry-run"},
		{"--context", "target", "--approve-reference", "digest"},
		{"--context", "target", "--reference", "dir", "--yes"},
		{"--context", "target", "--reference", "dir", "--dry-run", "--approve-reference", "digest"},
		{"--context", "target", "--reference", "dir", "--dry-run", "--demo"},
		{"--context", "target", "--reference", "dir", "--approve-reference", "digest", "--registry", "other"},
	} {
		reader := &fakeReader{}
		cmd := newCommand(nil, reader, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"install", "--format", "json"}, args...))
		if err := cmd.Execute(); !errors.Is(err, Exit(1)) || len(reader.calls) != 0 || !json.Valid(out.Bytes()) || !strings.Contains(out.String(), "REFERENCE_INPUT_INVALID") {
			t.Fatal(args, err, out.String())
		}
	}
}

func TestInferenceBundlePicker(t *testing.T) {
	demo := inferenceDemo{}
	r := demo.Inspect(t.Context(), "demo-ocp", nil)
	m := &ui{width: 60, height: 18, noColor: true, live: &liveSession{report: r, reader: demo, rehearsal: true, ctx: t.Context()}}
	m.set(screenStatus)
	chooseStatusAction(t, m, "Select feature bundles")
	requireContent(t, m.View().Content, "[x] Inference Serving", "Models as a Service · Coming soon", "1 bundle selected", "Space Toggle")
	t.Log(m.View().Content)
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	requireContent(t, m.View().Content, "[ ] Inference Serving", "Select at least one bundle", "> [ ] Inference Serving")
	if strings.Contains(m.View().Content, "Review proposed installation") {
		t.Fatal("empty review offered")
	}
	m.liveAction("proposal")
	if m.live.page != "feature-bundles" {
		t.Fatal("empty selection accepted")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	chooseStatusAction(t, m, "Review proposed installation")
	requireContent(t, m.View().Content, "Inference Serving · selected", "Back to feature bundles")
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.finishInspection(demo.Inspect(t.Context(), "demo-kind", nil))
	if m.live.bundleChoice != nil {
		t.Fatal("carried selection across targets")
	}
}

func TestInferenceBundleCLI(t *testing.T) {
	r := (inferenceDemo{}).Inspect(t.Context(), "demo-ocp", nil)
	reader := &fakeReader{report: r}
	run := func(args ...string) string {
		t.Helper()
		cmd := newCommand(nil, reader, false)
		cmd.SetArgs(append(args, "--format", "json"))
		var out bytes.Buffer
		cmd.SetOut(&out)
		if err := cmd.Execute(); (args[0] == "install" && !errors.Is(err, Exit(1))) || (args[0] == "bundles" && err != nil) || !json.Valid(out.Bytes()) {
			t.Fatal(err, out.String())
		}
		return out.String()
	}
	requireContent(t, run("bundles"), "inference-serving", "default", "maas", "unavailable")
	for _, id := range []string{"", "maas", "unknown"} {
		requireContent(t, run("install", "--context", "test", "--enable", id), "FEATURE_BUNDLE_UNAVAILABLE")
	}
	if len(reader.calls) > 0 {
		t.Fatal(reader.calls)
	}
	implicit := run("install", "--context", "test", "--dry-run")
	explicit := run("install", "--context", "test", "--enable", "inference-serving")
	if implicit != explicit || !strings.Contains(explicit, "inference-serving") || len(reader.calls) != 2 {
		t.Fatal(explicit)
	}
}
