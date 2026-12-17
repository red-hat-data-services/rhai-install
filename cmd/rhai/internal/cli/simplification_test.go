package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestCommandDiscovery(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	for _, tc := range []struct{ args, want string }{
		{"--help", "Getting started|Review and automation|Diagnostics and tools"},
		{"convert -h", "Common options|Automation|Advanced options|Disconnected environments|--pause"},
		{"help support collect", "--run|--output"},
		{"__complete upgrade --context demo-helm --release 3", "3.7.1|3.7.0"},
		{"__complete install --enable agent", "agent-ops|agent-sandboxing"},
		{"__complete status --context demo-o", "demo-olm|demo-openshell"},
		{"__complete rollback --context demo-olm-rollback --run mig", "mig-demo-03"},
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
		cmd.SetArgs(strings.Fields("__complete " + args + " --release 3"))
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
	status := invoke(t, store, 0, "status", "--context", "demo-helm")
	steps := status["nextCommands"].([]any)
	if len(steps) != 2 || steps[0].(map[string]any)["command"] != "rhai --context demo-helm" {
		t.Fatal(status)
	}
	args := strings.Fields(steps[1].(map[string]any)["command"].(string))[1:]
	out := invoke(t, store, 0, append(args, "--output", filepath.Join(dir, "plan.json"))...)
	if out["targetRelease"] != mock.LatestPatch {
		t.Fatal(out)
	}
	apply := strings.Fields(out["nextAction"].(string))[1:]
	if len(apply) != 4 || apply[3] != "demo-helm" {
		t.Fatal(apply)
	}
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
		var saved mock.Plan
		if err := decodeJSON(path, &saved); err != nil || mock.Verify(saved, m.plan.Digest) != nil {
			t.Fatal("saved plan differs from review", err)
		}
		if _, err := os.Stat(m.store.Path); !os.IsNotExist(err) {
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
	denied := invoke(t, store, 1, args...)
	if denied["reason"] != "PLAN_APPROVAL_REQUIRED" {
		t.Fatal(denied)
	}
	status := invoke(t, store, 0, "status", "--context", "demo-olm")
	if status["checkpoint"] != "committed" || status["runId"] != id {
		t.Fatal(status)
	}
	preview := invoke(t, store, 0, append(args, "--output", path, "--pause")...)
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
	replay := invoke(t, store, 0, append(apply, preview["planDigest"].(string))...)
	if replay["runId"] != started["runId"] || replay["checkpoint"] != "rolled_back" {
		t.Fatal("replayed approval started another rollback", replay)
	}
}
