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
	m := taskUI(t, "", "manage")
	plain := m.View().Content
	requireContent(t, plain, "Red Hat OpenShift AI", "██████▄", "Local fixture mode", "Choose a cluster", "> demo-direct", "demo-helm", "f Files")
	m.color = true
	styled := m.View().Content
	if styled == plain || ansi.Strip(styled) != plain {
		t.Fatalf("expected color to preserve the same labels and focus marker")
	}
	m.Update(tea.WindowSizeMsg{Width: 36, Height: 14})
	compact := ansi.Strip(m.View().Content)
	requireContent(t, compact, "Red Hat OpenShift AI", "Choose a cluster", "f Files", "Esc Exit")
}

func TestClusterPickerOpensBeforeActions(t *testing.T) {
	m := taskUI(t, "", "manage")
	for _, size := range []tea.WindowSizeMsg{{Width: 36, Height: 14}, {Width: 54, Height: 16}, {Width: 68, Height: 22}, {Width: 80, Height: 24}} {
		m.Update(size)
		assertFits(t, m)
		view := m.View().Content
		requireContent(t, view, "Choose a cluster", "> demo-direct", "f Files", "Esc Exit")
		for _, label := range []string{"Choose a cluster to begin", "Manage a cluster", "Run diagnostics", "Start installation", "View installation status"} {
			if strings.Contains(view, label) {
				t.Fatalf("unexpected action or placeholder: %s", view)
			}
		}
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyDown})
	requireContent(t, m.View().Content, "> demo-helm", "https://api.demo-helm.invalid")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	expectActions(t, m, "configure", "upgrade", "status", "doctor", "collect", "switch")
	m.activate("collect")
	if m.screen != screenArtifact || m.flow.context != "demo-helm" {
		t.Fatal("collection lost the selected cluster")
	}
	m.back()
	m.activate("switch")
	if !m.atHome() || m.menu()[m.cursor].key != "demo-helm" {
		t.Fatal("expected the picker to remember its last selection")
	}
	m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	for _, r := range "demo-direct" {
		m.key(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	requireContent(t, m.View().Content, "1 of 9", "> demo-direct")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	expectActions(t, m, "install", "switch")
	m.back()
	if !m.atHome() || m.key(tea.KeyPressMsg{Code: tea.KeyEsc}) == nil {
		t.Fatal("Esc should exit the root picker")
	}
}

func TestOfflineToolsWithoutSelectingCluster(t *testing.T) {
	m := taskUI(t, "", "manage")
	m.key(tea.KeyPressMsg{Code: 'f', Text: "f"})
	expectActions(t, m, "images", "analyze")
	requireContent(t, m.View().Content, "Prepare an image inventory", "Inspect a support bundle")
	m.activate("images")
	if m.screen != screenRelease || m.flow.context != "" {
		t.Fatal("inventory should start with a release")
	}
	m.back()
	m.activate("analyze")
	if m.screen != screenOutput || m.flow.context != "" {
		t.Fatal("inspection should only ask for a file")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.back()
	if !m.atHome() {
		t.Fatal("expected the cluster list")
	}
}

func TestWelcomeArtworkOnlyOnFirstPicker(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 60, Height: 18}} {
		m := taskUI(t, "", "manage")
		m.color = true
		m.Update(size)
		if !strings.Contains(m.View().Content, "█") {
			t.Fatalf("missing welcome artwork at %v", size)
		}
		checkPlain := func() {
			t.Helper()
			assertFits(t, m)
			if strings.Contains(m.View().Content, "█") {
				t.Fatalf("welcome artwork on screen %v", m.screen)
			}
		}
		m.activate("demo-openshell-incompatible")
		checkPlain()
		requireContent(t, ansi.Strip(m.View().Content), m.cluster.Context, "Upgrade and adopt OpenShell", "Switch cluster")
		m.activate("switch")
		checkPlain()
		requireContent(t, m.View().Content, "Choose a cluster")
		m.activate("demo-olm-rollback")
		checkPlain()
		m.back()
		m.key(tea.KeyPressMsg{Code: 'f', Text: "f"})
		checkPlain()
		m.back()
		checkPlain()
		m = taskUI(t, "demo-helm", "manage")
		checkPlain()
		m.back()
		checkPlain()
	}
}

func TestAgentOpsPickerAndConsent(t *testing.T) {
	m := taskUI(t, "demo-direct", "install")
	m.activate(mock.GA)
	m.filter = "openshell"
	expectActions(t, m, "agent-sandboxing", "agent-ops")
	m.filter = "agent ops"
	expectActions(t, m, "agent-ops")
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	requireContent(t, m.View().Content, "[x] Agent Ops", "openshell, openshell-companion", "provider choice required")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenProvision {
		t.Fatal(m.View().Content)
	}
	requireContent(t, m.View().Content, "agent-ops", "OpenShell requires the Agent Sandbox operator")
	m.activate("allow-install")
	if m.screen != screenReview {
		t.Fatal(m.View().Content)
	}
	requireContent(t, m.View().Content, "Enable agent-ops", "Install agent-sandbox-api")
	m.back()
	m.filter = "agent ops"
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	if m.flow.request.Provision != "" {
		t.Fatal("provider consent survived deselection")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenProvision {
		t.Fatal("expected a new provider decision")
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
		Operation: "upgrade", Release: mock.GA, Enable: []string{"model-serving"}, Pause: true,
	}}}
	m.loadContext()
	if m.screen != screenReview || m.menu()[m.cursor].key != "back" {
		t.Fatalf("expected review with Back focused, got screen %v", m.screen)
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := m.View().Content
	requireContent(t, view, "demo-olm · Red Hat OpenShift AI", "OLM → Helm (rhai)",
		"Pause after verification for commit or rollback", "Preserve CRDs", m.plan.Digest,
		"Start handoff on demo-olm")
	if strings.Contains(view, m.plan.Payload.Installation) {
		t.Fatal("review summary exposed the installation ID")
	}
	if strings.Contains(view, "█▀▀▀▄") {
		t.Fatal("Home branding should stay out of the approval screen")
	}
	m.scroll = 5
	requireContent(t, m.View().Content, "demo-olm · Red Hat OpenShift AI", m.plan.Digest, "Start handoff on demo-olm")
	m.details = true
	_, details := reviewView(m.plan, true)
	requireContent(t, details, "Gateway API", m.plan.Payload.ClusterID, "Installation ID "+mock.DefaultInstallationID)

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
	requireContent(t, statusView(m.cluster, false), "Red Hat OpenShift AI 3.6.0", "Management       OLM", "Source management restored", "model-serving · Unknown")
}

func TestSingleInstallationDetails(t *testing.T) {
	m := taskUI(t, "demo-helm", "manage")
	if strings.Contains(m.View().Content, mock.DefaultInstallationID) {
		t.Fatal("cluster summary exposed the installation ID")
	}
	m.activate("status")
	toggle := tea.KeyPressMsg{Code: 'd', Text: "d"}
	for _, width := range []int{80, 36} {
		m.width = width
		view := m.View().Content
		requireContent(t, view, "Red Hat OpenShift AI "+mock.GA, "Management       Helm (rhai)", "d Details")
		if strings.Contains(view, mock.DefaultInstallationID) {
			t.Fatal("status summary exposed the installation ID")
		}
		m.key(toggle)
		requireContent(t, m.View().Content, "Installation ID  rhoai-default", "d Summary")
		assertFits(t, m)
		m.key(toggle)
	}
}

func TestRuntimeObservationMatchesRelease(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	cluster, err := store.Get("demo-olm")
	if err != nil {
		t.Fatal(err)
	}
	request := mock.Request{Operation: "upgrade", Release: mock.GA, Pause: true}
	before, err := mock.Build(cluster, request)
	if err != nil {
		t.Fatal(err)
	}
	cluster.Observed = []mock.BundleObservation{{ID: "model-serving", Release: mock.GA, Condition: "Ready"}}
	requireContent(t, statusView(cluster, false), "model-serving · Unknown", "Workload verification · Unknown")
	after, err := mock.Build(cluster, request)
	if err != nil || before.Digest != after.Digest {
		t.Fatalf("runtime observation changed installation intent: %v", err)
	}
	result, err := store.Apply(cluster.Context, before, before.Digest, "interactive")
	if err != nil {
		t.Fatal(err)
	}
	requireContent(t, statusView(result.Cluster, false), "Last committed installation", "Red Hat OpenShift AI 3.6.0", "Management       OLM", "Active run",
		"Observed bundle conditions · "+mock.GA, "model-serving · Ready", "Workload verification · Fixture checks passed")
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
	m.chooseCluster()
	m.activate("demo-openshell")
	m.activate("upgrade")
	m.activate(mock.GA)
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
	if m.flow.request.Provision != "" || m.screen != screenRelease || m.menu()[0].key != mock.GA {
		t.Fatalf("stale request after changing target: %+v", m.flow.request)
	}
	m.activate(mock.GA)
	m.activate("model-serving")
	if m.screen != screenReview || m.plan.Payload.TargetRelease != mock.GA {
		t.Fatal("expected qualified OLM handoff")
	}
}

func TestResponsiveReviewAndBundleFilter(t *testing.T) {
	m := ui{store: mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}, width: 48, height: 16}
	m.chooseCluster()
	m.activate("demo-direct")
	m.activate("install")
	m.activate(mock.GA)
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
			requireContent(t, m.View().Content, "demo-direct · Red Hat OpenShift AI", "Install on demo-direct")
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
