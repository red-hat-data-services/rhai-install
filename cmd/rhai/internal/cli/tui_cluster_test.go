package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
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
		{"demo-helm", "install", "upgrade", "DEPLOYER_CONFLICT", mock.Next},
		{"demo-direct", "upgrade", "install", "TRANSITION_PATH_UNAVAILABLE", mock.Base},
	} {
		t.Run(tc.operation, func(t *testing.T) {
			m := taskUI(t, tc.context, tc.operation)
			expectActions(t, m, tc.alternative, "status", "switch", "home")
			if m.screen != screenCluster || strings.Contains(m.View().Content, "Retry checks") {
				t.Fatal(m.View().Content)
			}
			if tc.operation == "install" {
				requireContent(t, m.View().Content, "Existing installation detected", "demo-helm", "serving-a", mock.Base, "Upgrade or configure")
			}
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if m.screen != screenRelease || m.flow.context != tc.context {
				t.Fatal("lost target")
			}
			m.activate(tc.release)
			if m.screen != screenBundles || m.selected["model-serving"] != (tc.operation == "install") {
				t.Fatal("unexpected starting selection")
			}
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if m.screen != screenReview || m.plan.Payload.Operation != tc.alternative {
				t.Fatal(m.View().Content)
			}
			expectActions(t, m, "back", "approve")
			result := invoke(t, m.store, 1, tc.operation, "--context", tc.context, "--release", tc.release, "--dry-run")
			if result["reason"] != tc.reason {
				t.Fatalf("headless behavior changed: %v", result)
			}
			if _, err := os.Stat(m.store.Path); !os.IsNotExist(err) {
				t.Fatal("navigation wrote fixture state")
			}
		})
	}
}

func TestClusterActionsFollowFixture(t *testing.T) {
	m := taskUI(t, "demo-helm", "manage")
	expectActions(t, m, "configure", "upgrade", "doctor")
	m.activate("configure")
	if m.screen != screenBundles || m.flow.request.Release != mock.Base || !m.selected["model-serving"] {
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
	plan, err := mock.Build(m.cluster, mock.Request{Operation: "upgrade", Release: mock.Next, Pause: true})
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
		if slices.Contains(mock.Actions(m.cluster.Run), item.key) {
			t.Fatal("preview offered recovery mutation")
		}
	}
	m.activate("switch")
	m.activate("demo-helm")
	m.activate("configure")
	m.activate("model-serving")
	if !m.exitPreview || !m.flow.dryRun {
		t.Fatal("lost preview intent")
	}
}

func TestGuidedRemediation(t *testing.T) {
	m := taskUI(t, "demo-olm", "upgrade")
	m.flow.request.Release = mock.OpenShell
	m.prepare()
	expectActions(t, m, "release")
	m.activate("release")
	expectActions(t, m, mock.Next)
	m.activate(mock.Next)
	m.flow.request.Enable = []string{"agent-sandboxing"}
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
	m.activate(mock.OpenShell)
	m.activate("agent-sandboxing")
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
