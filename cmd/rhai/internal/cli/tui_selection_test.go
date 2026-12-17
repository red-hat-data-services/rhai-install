package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestBlockedSelectionSaveAndReopen(t *testing.T) {
	m := taskUI(t, "demo-openshell", "upgrade")
	m.flow.dryRun = true
	m.flow.request.Enable = []string{"agent-ops"}
	m.flow.request.Release = mock.GA
	m.prepare()
	m.activate("reuse-only")
	expectActions(t, m, "reconsider", "retry", "save-selection", "exit")
	m.activate("save-selection")
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.screen != screenBlocked {
		t.Fatal("cancel lost the blocker")
	}
	m.activate("save-selection")
	dir := t.TempDir()
	path := filepath.Join(dir, "selected bundles.yaml")
	m.pathInput = []rune(path)
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	if m.key(enter) != nil || m.screen != screenSaveSelection || m.feedback == "" {
		t.Fatal("save must allow a new destination on failure")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "existing" {
		t.Fatal("overwrote existing file")
	}
	path = filepath.Join(dir, "my selection.yaml")
	m.pathInput = nil
	m.Update(tea.PasteMsg{Content: path + "\n"})
	if m.key(enter) == nil || m.exitStatus() != Exit(1) {
		t.Fatal("save should exit with the unresolved blocker")
	}
	requireContent(t, m.reopen, "rhai --demo upgrade --context demo-openshell", "--release "+mock.GA, "--config '"+path+"'", "--dry-run")
	saved, err := readSelection(path)
	if err != nil || !slices.Equal(saved.Bundles, []string{"agent-ops", "model-serving"}) || saved.Provision[mock.AgentSandbox] != "reuse-only" {
		t.Fatalf("unexpected saved selection %+v: %v", saved, err)
	}
	got := invoke(t, m.store, 1, "upgrade", "--context", "demo-openshell", "--release", mock.GA, "--config", path, "--dry-run")
	if got["reason"] != "DEPENDENCY_PROVISIONING_BLOCKED" {
		t.Fatal(got)
	}
	if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
		t.Fatal("saving a selection changed fixture state")
	}
}

func TestConfigEditorAndRetry(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	path := filepath.Join(t.TempDir(), "selection.yaml")
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("unknownKey: value\n")
	m := taskUI(t, "demo-direct", "install")
	m.flow.config = path
	m.back()
	m.activate(mock.GA)
	expectActions(t, m, "retry", "exit")
	if m.draft != nil || strings.Contains(m.View().Content, "Edit config") {
		t.Fatal("invalid config should have no draft or unavailable editor")
	}
	requireContent(t, m.View().Content, "Edit the file externally")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", executable)
	m.activate("retry")
	expectActions(t, m, "retry", "edit-config")
	if m.activate("edit-config") == nil {
		t.Fatal("missing editor command")
	}
	m.Update(configEdited{err: errors.New("canceled")})
	if m.screen != screenBlocked || m.feedback == "" {
		t.Fatal("failed editor lost the config blocker")
	}
	write("featureBundles: [agent-ops]\ndependencyProvisioning:\n  agent-sandbox-api: reuse-only\n")
	m.Update(configEdited{})
	if m.problem == nil || m.problem.Reason != "DEPENDENCY_PROVISIONING_BLOCKED" {
		t.Fatal(m.View().Content)
	}
	m.activate("edit")
	m.selected["model-serving"] = true
	m.activate("agent-ops")
	write("featureBundles: [agent-ops]\ndependencyProvisioning:\n  agent-sandbox-api: allow-install\n")
	m.activate("retry")
	if m.screen != screenReview || m.exitStatus() != nil || !slices.Equal(m.plan.Payload.Requested, []string{"agent-ops", "model-serving"}) || m.plan.Payload.Provision != "allow-install" {
		t.Fatal(m.View().Content)
	}
	if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
		t.Fatal("retry applied a change")
	}
}

func TestProviderReviewAccess(t *testing.T) {
	m := taskUI(t, "demo-openshell", "upgrade")
	for _, tc := range []struct{ deployer, identity string }{{"argocd", "stage service account rhai-dependency-provider"}, {"direct", "fixture operator"}} {
		plan, err := m.store.Plan(m.cluster, core.Request{Operation: "upgrade", Release: mock.GA, Enable: []string{"agent-ops"}, Provision: "allow-install", Deployer: tc.deployer})
		if err != nil {
			t.Fatal(err)
		}
		_, detail := reviewView(m.store, plan, true)
		for _, view := range []string{preview(m.store, plan, true), detail} {
			requireContent(t, view, tc.identity, "create subscriptions.operators.coreos.com", "agent-sandbox-operator in openshift-operators", "Agent Sandbox API available")
		}
	}
}

func TestReleaseEditAfterConfigRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "selection.yaml")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("featureBundles: [agent-ops]\ndependencyProvisioning:\n  agent-sandbox-api: reuse-only\n")
	m := taskUI(t, "demo-direct", "install")
	m.flow.config = path
	m.loadContext()
	expectActions(t, m, "retry", "edit")
	m.activate("edit")
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m.key(enter)
	expectActions(t, m, "retry")
	write("featureBundles: [ai-pipelines]\n")
	m.activate("retry")
	want := []string{"ai-pipelines"}
	if m.screen != screenReview || !slices.Equal(m.plan.Payload.Requested, want) {
		t.Fatal(m.View().Content)
	}
	m.activate("options")
	m.activate("release")
	m.activate(mock.GA)
	if !slices.Equal(m.selectedIDs(), want) {
		t.Fatalf("release change restored stale picker choices: %v", m.selectedIDs())
	}
	m.key(enter)
	if m.screen != screenReview || m.plan.Payload.TargetRelease != mock.GA || !slices.Equal(m.plan.Payload.Requested, want) {
		t.Fatal(m.View().Content)
	}
}
