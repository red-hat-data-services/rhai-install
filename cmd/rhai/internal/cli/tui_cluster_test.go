package cli

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func taskUI(t *testing.T, context, operation string) *ui {
	t.Helper()
	m := &ui{store: mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}, width: 80, height: 24}
	m.startTask(context, operation)
	return m
}

func expectActions(t *testing.T, m *ui, primary string, others ...string) {
	t.Helper()
	var keys []string
	for _, item := range m.menu() {
		keys = append(keys, item.key)
	}
	if len(keys) == 0 || keys[0] != primary {
		t.Fatalf("wanted primary action %s, got %v", primary, keys)
	}
	for _, key := range others {
		if !slices.Contains(keys, key) {
			t.Fatalf("missing %s in %v", key, keys)
		}
	}
}

func TestGuidedOperationMismatch(t *testing.T) {
	for _, tc := range []struct{ context, operation, alternative, reason, release string }{
		{"demo-helm", "install", "upgrade", "DEPLOYER_CONFLICT", mock.LatestPatch},
		{"demo-direct", "upgrade", "install", "TRANSITION_PATH_UNAVAILABLE", mock.GA},
	} {
		t.Run(tc.operation, func(t *testing.T) {
			m := taskUI(t, tc.context, tc.operation)
			if tc.operation == "install" {
				expectActions(t, m, "configure", "upgrade", "status", "switch", "collect")
				m.key(tea.KeyPressMsg{Code: tea.KeyDown})
			} else {
				expectActions(t, m, tc.alternative, "status", "switch", "collect")
			}
			if m.screen != screenCluster || strings.Contains(m.View().Content, "Retry checks") {
				t.Fatal(m.View().Content)
			}
			if m.exitStatus() != Exit(1) {
				t.Fatal("rejected operation should exit nonzero")
			}
			if tc.operation == "install" {
				requireContent(t, m.View().Content, "Existing installation detected", "demo-helm", "Red Hat OpenShift AI "+mock.GA, "Helm (rhai)", "Manage feature bundles", "> Upgrade installation")
			}
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if m.flow.context != tc.context {
				t.Fatal("lost target")
			}
			if tc.alternative == "install" {
				m.back()
				m.activate(tc.release)
			} else {
				if m.screen != screenReview {
					t.Fatal(m.View().Content)
				}
				m.activate("options")
				m.activate("bundles")
			}
			if m.flow.request.Release != tc.release {
				t.Fatal("wrong release")
			}
			if m.screen != screenBundles || !m.selected["model-serving"] || m.selected["data-science-workspaces"] != (tc.alternative == "install") {
				t.Fatal("unexpected starting selection")
			}
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if m.screen != screenReview || m.plan.Payload.Operation != tc.alternative || m.exitStatus() != nil {
				t.Fatal(m.View().Content)
			}
			expectActions(t, m, "back", "approve")
			result := invoke(t, m.store, 1, tc.operation, "--context", tc.context, "--release", tc.release, "--dry-run")
			if result["reason"] != tc.reason {
				t.Fatalf("headless behavior changed: %v", result)
			}
			if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
				t.Fatal("navigation wrote fixture state")
			}
		})
	}
}

func TestClusterActionsFollowFixture(t *testing.T) {
	m := taskUI(t, "demo-helm", "manage")
	expectActions(t, m, "configure", "upgrade", "doctor")
	m.activate("configure")
	if m.screen != screenBundles || m.flow.request.Release != mock.GA || !m.selected["model-serving"] {
		t.Fatal(m.View().Content)
	}
	m.back()
	m.activate("switch")
	m.activate("demo-olm-rollback")
	expectActions(t, m, "resume", "rollback")
	requireContent(t, m.View().Content, "mig-demo-03", "Target chart apply failed")
	m.activate("rollback")
	if m.screen != screenRecovery || m.flow.run != "mig-demo-03" {
		t.Fatal("expected a review of the selected run")
	}
	expectActions(t, m, "back", "recover")
	m.back()
	m.back()
	m.activate("switch")
	m.activate("demo-direct")
	expectActions(t, m, "install", "status", "switch")
	if strings.Contains(m.View().Content, "Upgrade") {
		t.Fatal("empty cluster offers upgrade")
	}
}

func TestPendingAndPreviewOnlyActions(t *testing.T) {
	m := taskUI(t, "demo-olm", "manage")
	plan, err := m.store.Plan(m.cluster, core.Request{Operation: "convert", Release: mock.GA, Pause: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = m.store.Apply("demo-olm", plan, plan.Digest, "interactive"); err != nil {
		t.Fatal(err)
	}
	m.activate("upgrade")
	expectActions(t, m, "commit", "rollback")
	m.activate("commit")
	if m.screen != screenRecovery {
		t.Fatal("commit skipped review")
	}
	m.flow.dryRun = true
	m.startTask("demo-olm", "upgrade")
	expectActions(t, m, "status", "doctor")
	for _, item := range m.menu() {
		if slices.Contains(core.Actions(m.cluster.Run), item.key) {
			t.Fatal("preview offered recovery mutation")
		}
	}
	m.activate("switch")
	m.activate("demo-helm")
	m.activate("configure")
	m.activate("model-serving")
	if m.screen != screenPreviewDone || !m.flow.dryRun {
		t.Fatal("lost preview intent")
	}
}

func TestGuidedRemediation(t *testing.T) {
	m := taskUI(t, "demo-olm", "convert")
	m.flow.request.Release = mock.LatestPatch
	m.prepare()
	expectActions(t, m, "release")
	m.activate("release")
	if m.screen != screenReview {
		t.Fatal(m.View().Content)
	}
	m.startTask("demo-helm", "upgrade")
	m.flow.request.Enable = []string{"unknown-bundle"}
	m.prepare()
	expectActions(t, m, "edit")
	m.activate("edit")
	if m.screen != screenBundles {
		t.Fatal(m.View().Content)
	}
	m.activate("model-serving")
	if m.screen != screenReview {
		t.Fatal(m.View().Content)
	}
	m.startTask("demo-helm", "upgrade")
	m.flow.request.Enable = []string{"model-serving"}
	m.flow.request.Disable = []string{"model-serving"}
	m.prepare()
	expectActions(t, m, "edit")
	m.activate("edit")
	m.activate("model-serving")
	if m.screen != screenReview {
		t.Fatal(m.View().Content)
	}
	m.startTask("demo-openshell-denied", "upgrade")
	expectActions(t, m, "prerequisites", "status")
	m.activate("prerequisites")
	requireContent(t, m.View().Content, "Administrator action", "openshift-operators", "Retry after administrator action")
	m.startTask("demo-helm", "upgrade")
	m.flow.request.Deployer = "argocd"
	m.prepare()
	expectActions(t, m, "fix-deployer")
	m.activate("fix-deployer")
	if m.screen != screenReview || m.plan.Payload.Deployer != "direct" {
		t.Fatal(m.View().Content)
	}
}

func TestGuidedReleaseChoices(t *testing.T) {
	m := taskUI(t, "demo-direct", "install")
	if m.screen != screenBundles || m.flow.request.Release != mock.LatestPatch {
		t.Fatal(m.View().Content)
	}
	m.back()
	expectActions(t, m, mock.LatestPatch, mock.GA, mock.EarlyAccess)
	requireContent(t, m.View().Content, "Latest patch", "GA", "Early Access", "18 feature bundles", "16 feature bundles")
	m.width = 36
	requireContent(t, m.View().Content, "3.7.0-ea.1 · EA · 16 bundles", "3.7.1 · Patch · 18 bundles")
	m = taskUI(t, "demo-helm", "manage")
	requireContent(t, m.View().Content, "Upgrade available · 3.7.1", "KServe patch")
	m.activate("upgrade")
	if m.screen != screenReview || m.flow.request.Release != mock.LatestPatch {
		t.Fatalf("expected the only eligible patch at review: %s", m.View().Content)
	}
	requireContent(t, m.View().Content, mock.LatestPatch)
	m.back()
	if m.screen != screenCluster {
		t.Fatal("back should skip the redundant release picker")
	}
}

func TestGuidedPreflightExitStatus(t *testing.T) {
	m := taskUI(t, "demo-openshell", "upgrade")
	m.activate(mock.GA)
	m.activate("agent-ops")
	if m.screen != screenProvision || m.exitStatus() != nil {
		t.Fatal("a normal provider prompt should allow cancellation")
	}
	m.activate("reuse-only")
	if m.screen != screenBlocked || m.exitStatus() != Exit(1) {
		t.Fatal("an unresolved provider blocker should exit 1")
	}
	m.activate("reconsider")
	if m.exitStatus() != Exit(1) {
		t.Fatal("reconsidering alone did not resolve the blocker")
	}
	m.activate("allow-install")
	if m.screen != screenReview || m.problem != nil || m.exitStatus() != nil {
		t.Fatal("successful preflight retained a previous error")
	}

	m.startTask("demo-olm-rollback", "commit")
	if m.screen != screenBlocked || m.problem.Reason != "STAGE_BLOCKED" || m.exitStatus() != Exit(1) {
		t.Fatal("commit before verification must fail")
	}
	m.back()
	if m.exitStatus() != Exit(1) {
		t.Fatal("navigation erased a preflight failure")
	}
}

func TestExplicitRecoveryRetry(t *testing.T) {
	for _, action := range []string{"rollback", "commit"} {
		t.Run(action, func(t *testing.T) {
			m := taskUI(t, "demo-olm-rollback", "manage")
			context, id := m.cluster.Context, m.cluster.Run.ID
			if action == "commit" {
				invoke(t, m.store, 0, "resume", "--context", context, "--run", id)
			}
			invoke(t, m.store, 0, action, "--context", context, "--run", id)
			before, err := os.ReadFile(fixturePath(t, m))
			if err != nil {
				t.Fatal(err)
			}
			m.startTask(context, action)
			if m.screen != screenBlocked || m.exitStatus() != Exit(1) {
				t.Fatal("discovery offered a completed action")
			}
			m.flow.run = id
			m.loadContext()
			if m.screen != screenRecovery || m.exitStatus() != nil {
				t.Fatal("explicit retry should be eligible for review")
			}
			m.Update(m.activate("recover")())
			after, err := os.ReadFile(fixturePath(t, m))
			if err != nil || m.exitStatus() != nil || !slices.Equal(before, after) {
				t.Fatalf("completed retry was not a no-op: %v", err)
			}
		})
	}
}

func TestFilteredMenuResizeAndStaleCursor(t *testing.T) {
	m := taskUI(t, "", "manage")
	m.filter = "demo-direct ·"
	for _, width := range []int{48, 100} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		if items := m.menu(); len(items) != 1 || items[0].key != "demo-direct" {
			t.Fatalf("filter changed at width %d: %v", width, items)
		}
	}
	m.cursor = 2
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenContext || m.cursor != 0 {
		t.Fatal("stale cursor selected a different cluster")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.activate("install")
	m.filter = "agent ops"
	m.cursor = 3
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	if m.selected["agent-ops"] || m.cursor != 0 {
		t.Fatal("stale cursor toggled a different bundle")
	}
	m.filter = "no results"
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 20})
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenBundles {
		t.Fatal("empty selection advanced the workflow")
	}
}

func TestGuidedDryRunFinalRedraw(t *testing.T) {
	for _, tc := range []struct {
		context, release, bundle, requested, owner, action string
	}{
		{"demo-openshell", mock.GA, "agent-ops", "", "direct", "allow-install"},
		{"demo-argocd", mock.LatestPatch, "", "direct", "argocd", "fix-deployer"},
		{"demo-argocd", mock.LatestPatch, "model-serving", "direct", "argocd", "fix-deployer"},
		{"demo-helm", mock.LatestPatch, "model-serving", "argocd", "direct", "fix-deployer"},
	} {
		t.Run(tc.context+"/"+tc.bundle, func(t *testing.T) {
			m := taskUI(t, tc.context, "manage")
			path := filepath.Join(t.TempDir(), "plan.json")
			m.flow = flow{context: tc.context, dryRun: true, output: path, request: core.Request{
				Operation: "upgrade", Release: tc.release, Deployer: tc.requested,
			}}
			if tc.bundle != "" {
				m.flow.request.Enable = []string{tc.bundle}
			}
			m.loadContext()
			if m.screen == screenBundles {
				m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			expectActions(t, m, tc.action)
			_, quit := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if quit == nil || m.screen != screenPreviewDone || m.exitStatus() != nil {
				t.Fatal("expected to exit with the corrected preview")
			}
			// The event loop redraws the model before it receives the quit message.
			if view := m.View(); !view.AltScreen || view.Content != "" {
				t.Fatal("a completed preview must not redraw stale choices")
			}
			if m.flow.output != path || !m.flow.dryRun || m.plan.Payload.Deployer != tc.owner {
				t.Fatalf("lost preview intent or corrected owner: %+v", m.flow)
			}
			cmd := New(m.store, false)
			cmd.SetOut(io.Discard)
			a := app{store: m.store, format: "text"}
			if err := a.finish(cmd, m.flow, m.plan, false, ""); err != nil {
				t.Fatal(err)
			}
			var saved core.Plan
			if err := decodeJSON(path, &saved); err != nil || saved.Payload.Deployer != tc.owner || mock.Verify(saved, m.plan.Digest) != nil {
				t.Fatalf("missing or invalid saved preview: %v", err)
			}
			if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
				t.Fatal("preview changed fixture state")
			}
		})
	}
}
