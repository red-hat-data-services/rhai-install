package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestDiscoveredActionsMatchStatus(t *testing.T) {
	for _, tc := range []struct {
		context, primary string
		targets          []string
	}{
		{"demo-direct", "install", nil},
		{"demo-gitops", "install", nil},
		{"demo-helm", "configure", []string{mock.LatestPatch}},
		{"demo-argocd", "configure", []string{mock.LatestPatch}},
		{"demo-olm", "convert", nil},
		{"demo-olm-earlier", "prerequisites", nil},
		{"demo-olm-drift", "prerequisites", nil},
		{"demo-return-expired", "configure", []string{mock.LatestPatch}},
		{"demo-olm-rollback", "resume", nil},
		{"demo-openshell", "upgrade", []string{mock.GA}},
		{"demo-openshell-reuse", "upgrade", []string{mock.GA}},
		{"demo-openshell-denied", "prerequisites", nil},
		{"demo-openshell-incompatible", "prerequisites", nil},
	} {
		t.Run(tc.context, func(t *testing.T) {
			m := taskUI(t, tc.context, "manage")
			status := invoke(t, m.store, 0, "status", "--context", tc.context)
			raw, _ := json.Marshal(status["capabilities"])
			var caps core.Capabilities
			if err := json.Unmarshal(raw, &caps); err != nil {
				t.Fatal(err)
			}
			var actions []string
			for _, item := range m.menu() {
				if item.key != "switch" {
					actions = append(actions, item.key)
				}
			}
			if !slices.Equal(caps.Actions, actions) || caps.Recommended != tc.primary || actions[0] != tc.primary || !slices.Equal(caps.Upgrades, tc.targets) {
				t.Fatalf("status %+v, menu %v", caps, actions)
			}
			if (tc.primary == "prerequisites" || tc.primary == "refresh") != (caps.Blocker != nil) {
				t.Fatalf("wrong blocker: %+v", caps.Blocker)
			}
			for _, size := range []tea.WindowSizeMsg{{Width: 36, Height: 14}, {Width: 60, Height: 18}, {Width: 80, Height: 24}} {
				m.Update(size)
				assertFits(t, m)
				requireContent(t, m.View().Content, tc.context, "> ")
			}
			if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
				t.Fatal("discovery changed state")
			}
		})
	}
}

func TestCurrentReleaseAndEmptySelectionChange(t *testing.T) {
	m := taskUI(t, "demo-helm", "manage")
	invoke(t, m.store, 0, "upgrade", "--context", "demo-helm", "--release", mock.LatestPatch, "--yes")
	m.startTask("demo-helm", "manage")
	requireContent(t, m.View().Content, "Up to date", "Manage feature bundles")
	if !m.cluster.Capabilities.Current || strings.Contains(m.View().Content, "Upgrade installation") {
		t.Fatal(m.View().Content)
	}
	m.activate("configure")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	expectActions(t, m, "back", "manage")
	if len(m.menu()) != 3 || m.activate("approve") != nil || m.screen != screenReview {
		t.Fatal("offered empty apply")
	}
	requireContent(t, m.View().Content, "nothing to apply")
	m.key(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.plan.Payload.Pause {
		t.Fatal("pause changed a no-op")
	}
}

func TestBundleGroupsFollowSelection(t *testing.T) {
	m := taskUI(t, "demo-helm", "manage")
	m.activate("configure")
	requireContent(t, m.View().Content, "Installed", "Available", "> [x] Model serving")
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	requireContent(t, m.View().Content, "Will be removed", "+0 −1")
	m.key(tea.KeyPressMsg{Code: tea.KeyDown})
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	requireContent(t, m.View().Content, "[+] Model serving", "Required by optimized-inference", "> [x] Optimized inference", "+1 −0")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !slices.Equal(m.plan.Payload.Effective, []string{"model-serving", "optimized-inference"}) {
		t.Fatal(m.plan)
	}
}

func TestPrerequisiteRetryRechecksState(t *testing.T) {
	m := taskUI(t, "demo-openshell-denied", "manage")
	m.activate("prerequisites")
	expectActions(t, m, "retry")
	requireContent(t, m.View().Content, "Administrator action")
	// Simulate an administrator supplying the provider between retries.
	c := m.cluster
	c.Provider = "external"
	if err := writeJSON(fixturePath(t, m), map[string]core.State{c.Context: c.State}); err != nil {
		t.Fatal(err)
	}
	m.activate("retry")
	expectActions(t, m, "upgrade", "back")
	requireContent(t, m.View().Content, "reuse Agent Sandbox")
	m.activate("upgrade")
	m.activate(mock.GA)
	requireContent(t, m.View().Content, "> [x] Agent Ops", "Reuse Agent Sandbox")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenReview {
		t.Fatal(m.View().Content)
	}
	requireContent(t, m.View().Content, "Reuse agent-sandbox-api · owner external")
}

func TestManagedGitOpsOnlyRenders(t *testing.T) {
	m := taskUI(t, "demo-argocd", "manage")
	requireContent(t, m.View().Content, "Prepare GitOps bundle changes", "Prepare GitOps upgrade")
	m.activate("upgrade")
	expectActions(t, m, "back", "approve", "options", "save-plan")
	if m.plan.Payload.Deployer != "argocd" || m.screen != screenReview {
		t.Fatal(m.View().Content)
	}
	requireContent(t, m.View().Content, "Choose GitOps directory")
	m.activate("approve")
	if m.screen != screenOutput {
		t.Fatal("expected a stage directory")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.screen != screenReview || m.flow.output != "" {
		t.Fatal("cancel should return to review without a destination")
	}
	m.activate("approve")
	dir := filepath.Join(t.TempDir(), "gitops")
	m.pathInput = []rune(dir)
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenReview || m.flow.output != dir {
		t.Fatal("choosing a directory must return to review")
	}
	requireContent(t, m.View().Content, "Render GitOps stages")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("choosing a directory wrote files before approval")
	}
	m.Update(m.activate("approve")())
	if _, err := os.Stat(filepath.Join(dir, "stage-preview.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
		t.Fatal("directly applied a GitOps plan")
	}
}

func TestGitOpsRetryDirectory(t *testing.T) {
	for _, context := range []string{"demo-argocd", "demo-gitops"} {
		t.Run(context, func(t *testing.T) {
			dir := t.TempDir()
			used, fresh := filepath.Join(dir, "used"), filepath.Join(dir, "fresh")
			if err := os.Mkdir(used, 0700); err != nil {
				t.Fatal(err)
			}
			m := taskUI(t, context, "manage")
			if context == "demo-gitops" {
				m.activate("install")
				m.flow.saveConfig = filepath.Join(dir, "selection.yaml")
			} else {
				m.activate("upgrade")
			}
			enter := tea.KeyPressMsg{Code: tea.KeyEnter}
			if context == "demo-gitops" {
				m.key(enter)
			}
			digest, selectionPath := m.plan.Digest, m.flow.saveConfig
			m.activate("approve")
			m.pathInput = []rune(used)
			m.key(enter)
			m.Update(m.key(enter)())
			if m.screen != screenOutput || string(m.pathInput) != used || m.flow.output != "" || m.exitStatus() == nil {
				t.Fatal("render error must reopen the rejected path for editing")
			}
			requireContent(t, m.View().Content, context, "already exists")
			if files, err := os.ReadDir(used); err != nil || len(files) != 0 {
				t.Fatal("existing directory was modified")
			}
			if selectionPath != "" {
				if _, err := os.Stat(selectionPath); !os.IsNotExist(err) || m.flow.saveConfig != selectionPath {
					t.Fatal("rejected directory should leave the selection export pending")
				}
			}
			m.pathInput = []rune(fresh)
			if m.key(enter) != nil || m.screen != screenReview || m.plan.Digest != digest || m.flow.output != fresh {
				t.Fatal("correction must preserve the plan and return to review")
			}
			if _, err := os.Stat(fresh); !os.IsNotExist(err) {
				t.Fatal("wrote stages before reconfirmation")
			}
			m.Update(m.key(enter)())
			if selectionPath != "" {
				selection, err := readSelection(selectionPath)
				if err != nil || !slices.Equal(selection.Bundles, m.plan.Payload.Requested) {
					t.Fatalf("wrong selection after retry: %v, %v", selection, err)
				}
			}
			var result struct{ Plan core.Plan }
			data, err := os.ReadFile(filepath.Join(fresh, "stage-preview.json"))
			if err != nil || json.Unmarshal(data, &result) != nil || result.Plan.Digest != digest || m.exitStatus() != nil {
				t.Fatalf("retry failed: %v, %v", err, m.runError)
			}
			if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
				t.Fatal("render changed fixture state")
			}
		})
	}
}

func TestUncertainStateRequiresRefresh(t *testing.T) {
	m := taskUI(t, "demo-helm", "manage")
	refresh := func(manager, provider string) {
		t.Helper()
		state := m.cluster.State
		state.Installation.Manager, state.Provider = manager, provider
		contents, err := json.Marshal(map[string]core.State{state.Context: state})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fixturePath(t, m), contents, 0600); err != nil {
			t.Fatal(err)
		}
		m.startTask(state.Context, "manage")
	}
	refresh("unknown", "")
	expectActions(t, m, "refresh", "doctor")
	if _, err := m.store.Plan(m.cluster, core.Request{Operation: "upgrade", Release: mock.LatestPatch}); err == nil {
		t.Fatal("unknown owner allowed")
	}
	refresh("direct", "incompatible")
	m.editBundles()
	m.filter = "agent ops"
	m.color = true
	requireContent(t, ansi.Strip(m.View().Content), "Requires attention", "[-] Agent Ops", "admin required")
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	if m.selected["agent-ops"] {
		t.Fatal("blocked bundle was enabled")
	}
}
