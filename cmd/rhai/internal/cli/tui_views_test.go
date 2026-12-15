package cli

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestHomeColorPreservesPlainTextAndCompactLayout(t *testing.T) {
	m := ui{screen: screenHome, width: 80, height: 24, baseContext: "demo-olm"}
	plain := m.View().Content
	requireContent(t, plain, "Red Hat OpenShift AI", "█▀▀▀▄", "Local fixture mode", "Context   demo-olm", "Manage installation",
		"> Manage a cluster", "Inspect and recover", "Work with files")
	m.color = true
	styled := m.View().Content
	if styled == plain || ansi.Strip(styled) != plain {
		t.Fatalf("expected color to preserve the same labels and focus marker")
	}
	m.Update(tea.WindowSizeMsg{Width: 36, Height: 14})
	compact := ansi.Strip(m.View().Content)
	requireContent(t, compact, "Red Hat OpenShift AI", "Collect or inspect", "Esc Exit")
}

func TestWatermarkFitsUnusedHeaderSpace(t *testing.T) {
	m := taskUI(t, "demo-openshell-incompatible", "manage")
	m.color = true
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 60, Height: 24}, {Width: 80, Height: 14}, {Width: 100, Height: 24}} {
		m.Update(size)
		assertFits(t, m)
		content := ansi.Strip(m.View().Content)
		requireContent(t, content, m.cluster.Context, "Upgrade and adopt OpenShell", "Switch cluster", "Esc Back")
		visible := size.Width >= 80 && size.Height >= 16
		for _, row := range []string{"█▀▀▀▄", "█▄▄▄▀", "█  ▀▄"} {
			if strings.Contains(content, row) != visible {
				t.Fatalf("partial or misplaced wordmark at %v:\n%s", size, content)
			}
		}
	}
	m.startTask("demo-olm-rollback", "manage")
	if strings.Contains(m.View().Content, "█▀▀▀▄") {
		t.Fatal("recovery actions should stay free of artwork")
	}
	m.set(screenHome)
	m.baseContext = strings.Repeat("x", 48)
	content := ansi.Strip(m.View().Content)
	requireContent(t, content, m.baseContext)
	if strings.Contains(content, "█▀▀▀▄") {
		t.Fatal("wordmark crowds long context")
	}
}

func assertFits(t *testing.T, m *ui) {
	t.Helper()
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) > m.height {
		t.Fatalf("height exceeded: %s", m.View().Content)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > m.width {
			t.Fatalf("width exceeded: %q", line)
		}
	}
}

func TestHandoffReviewKeepsTargetAndApprovalVisible(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	m := ui{store: store, flow: flow{context: "demo-olm", request: mock.Request{
		Operation: "upgrade", Release: mock.Next, Enable: []string{"model-serving"}, Pause: true,
	}}}
	m.loadContext()
	if m.screen != screenReview || m.menu()[m.cursor].key != "back" {
		t.Fatalf("expected review with Back focused, got screen %v", m.screen)
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := m.View().Content
	requireContent(t, view, "demo-olm · serving-a", "OLM → rhai direct (Helm)",
		"Pause after verification for commit or rollback", "Preserve CRDs", m.plan.Digest,
		"Start handoff on demo-olm")
	if strings.Contains(view, "█▀▀▀▄") {
		t.Fatal("Home branding should stay out of the approval screen")
	}
	m.scroll = 5
	requireContent(t, m.View().Content, "demo-olm · serving-a", m.plan.Digest, "Start handoff on demo-olm")
	m.details = true
	_, details := reviewView(m.plan, true)
	requireContent(t, details, "Gateway API", m.plan.Payload.ClusterID)

	progress := m.activate("approve")
	if m.screen != screenProgress {
		t.Fatalf("expected progress screen, got %v", m.screen)
	}
	requireContent(t, m.View().Content, "[ ] Handoff OLM", "[ ] Verify workload", "[ ] Commit installation")
	m.Update(progress())
	for m.completed != nil {
		m.Update(advanceStep{})
	}
	requireContent(t, m.View().Content, "[x] Handoff OLM", "[x] Verify workload", "[ ] Commit installation",
		"Rollback available until commit", "Roll back installation")
	m.activate("rollback")
	m.Update(m.activate("recover")())
	requireContent(t, statusView(m.cluster, false), "3.6.0 · OLM", "Source management restored", "model-serving · Unknown")
}

func TestRuntimeObservationMatchesRelease(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	cluster, err := store.Get("demo-olm")
	if err != nil {
		t.Fatal(err)
	}
	request := mock.Request{Operation: "upgrade", Release: mock.Next, Pause: true}
	before, err := mock.Build(cluster, request)
	if err != nil {
		t.Fatal(err)
	}
	cluster.Observed = []mock.BundleObservation{{ID: "model-serving", Release: mock.Next, Condition: "Ready"}}
	requireContent(t, statusView(cluster, false), "model-serving · Unknown", "Workload verification · Unknown")
	after, err := mock.Build(cluster, request)
	if err != nil || before.Digest != after.Digest {
		t.Fatalf("runtime observation changed installation intent: %v", err)
	}
	result, err := store.Apply(cluster.Context, before, before.Digest, "interactive")
	if err != nil {
		t.Fatal(err)
	}
	requireContent(t, statusView(result.Cluster, false), "Last committed installation", "3.6.0 · OLM", "Active run",
		"Observed bundle conditions · "+mock.Next, "model-serving · Ready", "Workload verification · Fixture checks passed")
}

func requireContent(t *testing.T, content string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(content, part) {
			t.Errorf("missing %q in\n%s", part, content)
		}
	}
}

func TestChangeClusterResetsTargetAndConsent(t *testing.T) {
	m := ui{store: mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}}
	m.activate("manage")
	m.activate("demo-openshell")
	m.activate("upgrade")
	m.activate(mock.OpenShell)
	m.activate("model-serving")
	m.activate("allow-install")
	if m.screen != screenReview {
		t.Fatalf("wanted OpenShell review, got %v", m.screen)
	}
	m.back()
	m.back()
	if m.screen != screenRelease {
		t.Fatal("Back skipped target release")
	}
	m.back()
	m.activate("switch")
	m.activate("demo-olm")
	m.activate("upgrade")
	if m.flow.request.Provision != "" || m.screen != screenRelease || m.menu()[0].key != mock.Next {
		t.Fatalf("stale request after changing target: %+v", m.flow.request)
	}
	m.activate(mock.Next)
	m.activate("model-serving")
	if m.screen != screenReview || m.plan.Payload.TargetRelease != mock.Next {
		t.Fatal("expected qualified OLM handoff")
	}
}

func TestResponsiveReviewAndBundleFilter(t *testing.T) {
	m := ui{store: mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}, width: 48, height: 16}
	m.activate("manage")
	m.activate("demo-direct")
	m.activate("install")
	m.activate(mock.OpenShell)
	m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	for _, letter := range "sandbox" {
		m.key(tea.KeyPressMsg{Code: letter, Text: string(letter)})
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(m.menu()) != 1 || m.menu()[0].key != "agent-sandboxing" {
		t.Fatal("filter should match exactly one bundle")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenProvision {
		t.Fatal("expected dependency decision")
	}
	m.activate("allow-install")
	if m.screen != screenReview {
		t.Fatal("expected plan review")
	}
	digest := m.plan.Digest
	for _, size := range []tea.WindowSizeMsg{{Width: 48, Height: 16}, {Width: 80, Height: 24}, {Width: 110, Height: 24}} {
		m.Update(size)
		assertFits(t, &m)
		content := strings.ReplaceAll(m.View().Content, "\n", "")
		requireContent(t, content, digest, "Install on demo-direct")
		if m.width == 48 {
			for range 15 {
				m.key(tea.KeyPressMsg{Code: tea.KeyPgDown})
			}
			requireContent(t, m.View().Content, "demo-direct · serving-a", "Install on demo-direct")
			bottom := m.View().Content
			m.key(tea.KeyPressMsg{Code: tea.KeyPgUp})
			if bottom == m.View().Content {
				t.Fatal("Page Up should scroll immediately from the end")
			}
			m.scroll = 0
		}
		if m.width >= 80 {
			requireContent(t, content, "Install agent-sandbox-api · owner installer", "Reuse gateway-api")
		}
		m.key(tea.KeyPressMsg{Code: '?', Text: "?"})
		requireContent(t, m.View().Content, "Keyboard shortcuts")
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		if m.plan.Digest != digest || m.screen != screenReview {
			t.Fatal("help changed the plan")
		}
	}
}
