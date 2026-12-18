package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestCommandDiscovery(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	for _, tc := range []struct{ args, want string }{
		{"--help", "Getting started|Review and automation|Diagnostics and tools|--demo"},
		{"convert -h", "Common options|Automation|Advanced options|Disconnected environments|--pause|--demo"},
		{"help support collect", "--run|--output|--demo"},
		{"__complete --demo upgrade --context demo-helm --release 3", "3.7.1|3.7.0"},
		{"__complete --demo install --enable agent", "agent-ops|agent-sandboxing"},
		{"__complete --demo status --context demo-o", "demo-olm|demo-openshell"},
		{"__complete --demo rollback --context demo-olm-rollback --run mig", "mig-demo-03"},
	} {
		cmd := New(store, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(strings.Fields(tc.args))
		if err := cmd.Execute(); err != nil {
			t.Fatal(tc.args, err)
		}
		requireContent(t, out.String(), strings.Split(tc.want, "|")...)
	}
	for _, args := range []string{"feature-bundle list", "support-bundle collect", "convert --to-olm", "upgrade --pause-before-commit", "status --watch", "bundles --context demo-helm", "version --verbose", "completion zsh --format json"} {
		cmd := New(store, false)
		cmd.SetArgs(strings.Fields(args))
		if cmd.Execute() == nil {
			t.Error("accepted retired or irrelevant option", args)
		}
	}
	if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
		t.Fatal("help or completion changed state")
	}
}

func TestCompletionSkipsUnavailableTransitions(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	for _, args := range []string{"upgrade --context demo-olm", "convert --context demo-olm-earlier", "upgrade --context demo-olm-rollback"} {
		cmd := New(store, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(strings.Fields("__complete --demo " + args + " --release 3"))
		if err := cmd.Execute(); err != nil {
			t.Fatal(args, err)
		}
		if strings.Contains(out.String(), "3.7.") {
			t.Errorf("%s suggested an unavailable release: %s", args, out.String())
		}
	}
}

func TestStatusAndApprovalHints(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	status := invoke(t, store, 0, "--demo", "status", "--context", "demo-helm")
	steps := status["nextCommands"].([]any)
	if len(steps) != 2 || steps[0].(map[string]any)["command"] != "rhai --demo --context demo-helm" {
		t.Fatal(status)
	}
	args := strings.Fields(steps[1].(map[string]any)["command"].(string))[1:]
	out := invoke(t, store, 0, append(args, "--output", filepath.Join(dir, "plan.json"))...)
	if out["targetRelease"] != mock.LatestPatch {
		t.Fatal(out)
	}
	next := out["nextAction"].(string)
	requireContent(t, next, "rhai --demo apply", "--context demo-helm", `--format json --approved-digest "$APPROVED_PLAN_DIGEST"`)
	apply := []string{"apply", filepath.Join(dir, "plan.json"), "--context", "demo-helm"}
	for _, invocation := range [][]string{apply, apply[:2]} {
		got := invoke(t, store, 1, invocation...)
		requireContent(t, got["nextAction"].(string), "--context demo-helm")
	}
	got := invoke(t, store, 0, append(apply, "--approved-digest", out["planDigest"].(string))...)
	if got["checkpoint"] != "committed" {
		t.Fatal(got)
	}
}

func TestReviewOptionsAndSave(t *testing.T) {
	for _, context := range []string{"demo-helm", "demo-argocd"} {
		m := taskUI(t, context, "manage")
		m.width, m.height = 60, 18
		m.activate("upgrade")
		if m.screen != screenReview {
			t.Fatal(m.View().Content)
		}
		requireContent(t, m.View().Content, "Edit options", "Save plan")
		before := m.plan.Digest
		m.activate("options")
		m.activate("bundles")
		m.key(tea.KeyPressMsg{Code: tea.KeySpace})
		enter := tea.KeyPressMsg{Code: tea.KeyEnter}
		m.key(enter)
		if m.screen != screenReview || m.plan.Digest == before || m.menu()[m.cursor].key != "back" {
			t.Fatal(m.View().Content)
		}
		m.activate("save-plan")
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		if m.screen != screenReview || m.cursor != 0 {
			t.Fatal(m.View().Content)
		}
		m.activate("save-plan")
		dir := t.TempDir()
		m.pathInput = []rune(dir)
		if m.key(enter) != nil || m.screen != screenSavePlan || m.feedback == "" {
			t.Fatal("invalid path left the save flow")
		}
		path := filepath.Join(dir, "saved plan.json")
		m.pathInput = []rune(path)
		if m.key(enter) == nil || m.savedPlan != path {
			t.Fatal(m.View().Content)
		}
		var saved core.Plan
		if err := decodeJSON(path, &saved); err != nil || mock.Verify(saved, m.plan.Digest) != nil {
			t.Fatal("saved plan differs from review", err)
		}
		if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
			t.Fatal("saving plan changed state")
		}
	}
}

func TestConfigurationReview(t *testing.T) {
	m := taskUI(t, "demo-helm", "manage")
	m.activate("configure")
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	view := m.View().Content
	requireContent(t, view, "Review configuration", "Apply configuration on demo-helm")
	if strings.Contains(view, "3.7.0 → 3.7.0") {
		t.Fatal(view)
	}
}

func TestRollbackApprovalBoundary(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	result := invoke(t, store, 0, "convert", "--context", "demo-olm", "--release", mock.GA, "--pause", "--yes")
	id := result["runId"].(string)
	args := []string{"rollback", "--context", "demo-olm", "--run", id}
	out := invoke(t, store, 0, append(args, "--dry-run")...)
	if out["operation"] != "rollback" || out["checkpoint"] != "verified" {
		t.Fatal(out)
	}
	path := filepath.Join(dir, "reverse.json")
	invoke(t, store, 1, append(args, "--output", path)...)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("exported pending rollback")
	}
	invoke(t, store, 0, "commit", "--context", "demo-olm", "--run", id)
	denied := invoke(t, store, 1, append(args, "--pause")...)
	if denied["reason"] != "PLAN_APPROVAL_REQUIRED" {
		t.Fatal(denied)
	}
	status := invoke(t, store, 0, "status", "--context", "demo-olm")
	if status["checkpoint"] != "committed" || status["runId"] != id {
		t.Fatal(status)
	}
	retry := strings.Fields(denied["nextAction"].(string))[1:]
	for i, arg := range retry {
		if arg == "restore.json" {
			retry[i] = path
		}
	}
	preview := invoke(t, store, 0, retry...)
	if preview["pauseBeforeCommit"] != true || preview["conversionRunId"] != id {
		t.Fatal(preview)
	}
	if preview["planDigest"] == result["planDigest"] || preview["targetManager"] != "OLM" {
		t.Fatal(preview)
	}
	apply := []string{"apply", path, "--context", "demo-olm", "--approved-digest"}
	invoke(t, store, 1, append(apply, result["planDigest"].(string))...)
	started := invoke(t, store, 0, append(apply, preview["planDigest"].(string))...)
	if started["runId"] == id || started["checkpoint"] != "verified" {
		t.Fatal(started)
	}
	invoke(t, store, 0, "rollback", "--context", "demo-olm", "--run", started["runId"].(string))
	invoke(t, store, 0, append(args, "--dry-run")...)
	m := &ui{store: store, width: 60, height: 18}
	m.startTask("demo-olm", "manage")
	m.activate("rollback")
	requireContent(t, m.View().Content, id, m.plan.Payload.Installation)
	replay := invoke(t, store, 0, append(apply, preview["planDigest"].(string))...)
	if replay["runId"] != started["runId"] || replay["checkpoint"] != "rolled_back" {
		t.Fatal("replayed approval started another rollback", replay)
	}
}

func TestReleaseEditKeepsDeployer(t *testing.T) {
	for _, tc := range []struct{ context, deployer, label string }{
		{"demo-direct", "argocd", "Render GitOps stages"},
		{"demo-gitops", "direct", "Install on demo-gitops"},
	} {
		t.Run(tc.context, func(t *testing.T) {
			m := taskUI(t, tc.context, "install")
			enter := tea.KeyPressMsg{Code: tea.KeyEnter}
			m.key(enter)
			m.activate("options")
			m.activate("deployer")
			m.activate(tc.deployer)
			dir := filepath.Join(t.TempDir(), "stages")
			if tc.deployer == "argocd" {
				m.activate("approve")
				m.pathInput = []rune(dir)
				m.key(enter)
			}
			before := m.plan.Digest
			m.activate("options")
			m.activate("release")
			m.activate(mock.GA)
			m.key(enter)
			if m.screen != screenReview || m.plan.Payload.Deployer != tc.deployer ||
				m.plan.Digest == before || m.plan.Payload.TargetRelease != mock.GA || m.cursor != 0 {
				t.Fatal(m.View().Content)
			}
			requireContent(t, m.View().Content, tc.label)
			if tc.deployer == "argocd" {
				result, ok := m.execute().(operationDone)
				if !ok || result.err != nil {
					t.Fatal(result)
				}
				if _, err := os.Stat(filepath.Join(dir, "stage-preview.json")); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
					t.Fatal("render wrote fixture state")
				}
			} else if m.flow.output != "" {
				t.Fatal("direct installation retained a GitOps destination")
			}
		})
	}
}

func TestConfigureCannotChangeRelease(t *testing.T) {
	m := taskUI(t, "demo-direct", "manage")
	invoke(t, m.store, 0, "install", "--context", "demo-direct", "--release", mock.EarlyAccess, "--yes")
	m.startTask("demo-direct", "configure")
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.activate("options")
	expectActions(t, m, "back", "bundles")
	for _, item := range m.menu() {
		if item.key == "release" {
			t.Fatal("configuration offered an upgrade")
		}
	}
	m.startTask("demo-direct", "upgrade")
	m.activate(mock.GA)
	m.key(tea.KeyPressMsg{Code: 'p', Text: "p"})
	m.activate("options")
	expectActions(t, m, "back", "release")
	m.activate("release")
	m.activate(mock.LatestPatch)
	if m.screen != screenReview || !m.plan.Payload.Pause || m.plan.Payload.TargetRelease != mock.LatestPatch {
		t.Fatal(m.View().Content)
	}
}

func TestRetryPlanWithEditedSelection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing.json")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "selection.yaml")
	m := taskUI(t, "demo-direct", "install")
	m.flow.saveConfig = config
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m.key(enter)
	m.activate("save-plan")
	m.pathInput = []rune(path)
	if m.key(enter) != nil || m.screen != screenSavePlan || m.flow.saveConfig != config {
		t.Fatal(m.View().Content)
	}
	if _, err := os.Stat(config); !os.IsNotExist(err) {
		t.Fatal("selection published after a failed plan save")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.activate("options")
	m.activate("bundles")
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.key(enter)
	m.activate("save-plan")
	next := filepath.Join(dir, "new.json")
	m.pathInput = []rune(next)
	if m.key(enter) == nil || m.savedPlan != next {
		t.Fatal(m.View().Content)
	}
	var plan core.Plan
	if err := decodeJSON(next, &plan); err != nil || plan.Digest != m.plan.Digest {
		t.Fatal("wrong plan", err)
	}
	got, err := readSelection(config)
	if err != nil || !slices.Equal(got.Bundles, plan.Payload.Requested) || got.Provision[mock.AgentSandbox] != plan.Payload.Provision {
		t.Fatalf("mismatched exports: %+v %+v %v", got, plan.Payload, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
		t.Fatal("original output modified")
	}
}

func TestRecoveryRunCompletion(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	check := func(action, want string) {
		t.Helper()
		cmd := New(store, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"__complete", "--demo", action, "--context", "demo-olm", "--run", ""})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		// Cobra prints a colon-prefixed directive after the suggestions.
		got, _, _ := strings.Cut(out.String(), ":")
		if strings.TrimSpace(got) != want {
			t.Errorf("%s suggested %q, want %q", action, out.String(), want)
		}
	}
	conversion := invoke(t, store, 0, "convert", "--context", "demo-olm", "--release", mock.GA, "--yes", "--pause")
	id := conversion["runId"].(string)
	check("commit", id)
	check("resume", id)
	check("rollback", id)
	invoke(t, store, 0, "commit", "--context", "demo-olm", "--run", id)
	check("resume", "")
	check("commit", "")
	check("rollback", id)
	upgrade := invoke(t, store, 0, "upgrade", "--context", "demo-olm", "--release", mock.LatestPatch, "--yes")
	check("rollback", "")
	check("status", upgrade["runId"].(string))
}

func TestSavedPlanHintsWithLeadingDash(t *testing.T) {
	t.Chdir(t.TempDir())
	store := mock.Store{Path: "state.json"}
	for _, ctx := range []string{"demo-direct", "demo-gitops"} {
		path := "-" + ctx + ".json"
		out := invoke(t, store, 0, "install", "--context", ctx, "--release", mock.GA, "--output", path)
		var plan core.Plan
		if err := decodeJSON(path, &plan); err != nil {
			t.Fatal(err)
		}
		interactive := (&app{}).applyHint(plan, path, "", false)
		want := "rhai --demo apply ./" + path
		if ctx == "demo-direct" {
			want += " --context demo-direct"
		}
		if interactive != want {
			t.Fatalf("reopen command %q, want %q", interactive, want)
		}
		next := out["nextAction"].(string)
		requireContent(t, next, "rhai --demo apply ./"+path, "--format json", `--approved-digest "$APPROVED_PLAN_DIGEST"`)
		if strings.Contains(next, out["planDigest"].(string)) {
			t.Fatal("approval must come from an independent review")
		}
		args := strings.Fields(next)[1:]
		args[len(args)-1] = out["planDigest"].(string)
		if ctx == "demo-gitops" {
			requireContent(t, next, "--render-to ./gitops")
		} else {
			requireContent(t, next, "--context demo-direct")
		}
		invoke(t, store, 0, args...)
	}
}
