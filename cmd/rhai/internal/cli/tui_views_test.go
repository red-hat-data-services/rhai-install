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
	requireContent(t, plain, "Red Hat OpenShift AI", "Local demo · No cluster connected", "Choose a demo cluster", "> demo-direct", "demo-helm", "f Files")
	m.color = true
	styled := m.View().Content
	_, plainMenu, _ := strings.Cut(plain, "Choose a demo cluster")
	_, styledMenu, _ := strings.Cut(ansi.Strip(styled), "Choose a demo cluster")
	if styled == plain || styledMenu == "" {
		t.Fatal("missing styled picker")
	}
	normalize := func(menu string) string {
		lines := strings.Split(strings.ReplaceAll(menu, "\n\n", "\n"), "\n")
		for i, line := range lines {
			lines[i] = strings.TrimRight(line, " ")
		}
		return strings.Join(lines, "\n")
	}
	if normalize(styledMenu) != normalize(plainMenu) {
		t.Fatal("expected color to preserve the same labels and focus marker")
	}
	requireContent(t, ansi.Strip(styled), productName, buildInfo.Version, "Local demo · No cluster connected")
	m.Update(tea.WindowSizeMsg{Width: 36, Height: 14})
	compact := ansi.Strip(m.View().Content)
	requireContent(t, compact, "Red Hat OpenShift AI", "Choose a demo cluster", "f Files", "Esc Exit")
}

func TestClusterPickerOpensBeforeActions(t *testing.T) {
	m := taskUI(t, "", "manage")
	for _, size := range []tea.WindowSizeMsg{{Width: 36, Height: 14}, {Width: 54, Height: 16}, {Width: 68, Height: 22}, {Width: 80, Height: 24}} {
		m.Update(size)
		assertFits(t, m)
		view := m.View().Content
		requireContent(t, view, "Choose a demo cluster", "> demo-direct", "f Files", "Esc Exit")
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
	requireContent(t, m.View().Content, "1 of 13", "> demo-direct")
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
		m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
		if len(m.View().Images) != 1 {
			t.Fatalf("missing welcome artwork at %v", size)
		}
		checkPlain := func() {
			t.Helper()
			assertFits(t, m)
			if len(m.View().Images) != 0 || hasBlockGraphic(m.View().Content) {
				t.Fatalf("welcome artwork on screen %v", m.screen)
			}
		}
		m.activate("demo-openshell-incompatible")
		checkPlain()
		requireContent(t, ansi.Strip(m.View().Content), m.cluster.Context, "Review prerequisites", "Switch cluster")
		m.activate("switch")
		checkPlain()
		requireContent(t, m.View().Content, "Choose a demo cluster")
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

func TestWelcomeStyleContinuesAfterSelection(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 36, Height: 14}, {Width: 48, Height: 16}, {Width: 60, Height: 18}, {Width: 80, Height: 24}} {
		m := taskUI(t, "", "manage")
		m.Update(size)
		m.color = true
		check := func(label string) {
			t.Helper()
			assertFits(t, m)
			v := m.View()
			plain := ansi.Strip(v.Content)
			requireContent(t, plain, label, "demo-direct")
			if size.Height >= 16 || m.screen == screenCluster || m.screen == screenRelease {
				requireContent(t, plain, productName, "Local demo", "────")
			}
			if len(v.Images) != 0 || hasBlockGraphic(plain) || strings.Count(v.Content, "48;2;") != 1 {
				t.Fatalf("expected one focused row without artwork at %v: %s", size, plain)
			}
			m.noColor = true
			if text := m.View().Content; strings.Contains(text, "\x1b") || !strings.Contains(text, label) {
				t.Fatalf("missing plain focus at %v: %s", size, text)
			}
			m.noColor = false
		}
		m.activate("demo-direct")
		check("> Start installation")
		if size.Width >= 66 {
			requireContent(t, ansi.Strip(m.View().Content), "Release and bundles", "Health and ownership")
		}
		m.activate("install")
		check("> " + mock.LatestPatch)
		m.activate(mock.GA)
		check("> [x] Model serving")
		m.activate("model-serving")
		check("> Back")
		requireContent(t, strings.ReplaceAll(ansi.Strip(m.View().Content), "\n", ""), m.plan.Digest)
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
	requireContent(t, m.View().Content, "[x] Agent Ops", "Components · openshell", "provider choice required")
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
		Operation: "convert", Release: mock.GA, Pause: true,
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
	if len(m.View().Images) != 0 || strings.Contains(view, "No cluster connected") {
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
	requireContent(t, statusView(m.cluster, false), "Red Hat OpenShift AI 3.7.0", "Management       OLM", "Source management restored", "model-serving · Unknown")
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
	request := mock.Request{Operation: "convert", Release: mock.GA, Pause: true}
	before, err := mock.Build(cluster, request)
	if err != nil {
		t.Fatal(err)
	}
	cluster.Observed = []mock.BundleObservation{{ID: "model-serving", Release: mock.MigrationSource, Condition: "Ready"}}
	requireContent(t, statusView(cluster, false), "model-serving · Unknown", "Workload verification · Unknown")
	after, err := mock.Build(cluster, request)
	if err != nil || before.Digest != after.Digest {
		t.Fatalf("runtime observation changed installation intent: %v", err)
	}
	result, err := store.Apply(cluster.Context, before, before.Digest, "interactive")
	if err != nil {
		t.Fatal(err)
	}
	requireContent(t, statusView(result.Cluster, false), "Last committed installation", "Red Hat OpenShift AI 3.7.0", "Management       OLM", "Active run",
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
	m.activate("convert")
	if m.flow.request.Provision != "" || m.screen != screenRelease || m.menu()[0].key != mock.GA {
		t.Fatalf("stale request after changing target: %+v", m.flow.request)
	}
	m.activate(mock.GA)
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

func hasBlockGraphic(content string) bool {
	return strings.IndexFunc(content, func(r rune) bool { return r >= 0x2580 && r <= 0x259f }) >= 0
}

func TestJetBrainsWelcomeSkipsImageProbe(t *testing.T) {
	t.Setenv("TERMINAL_EMULATOR", "JetBrains-JediTerm")
	m := taskUI(t, "", "manage")
	m.color = true
	if m.Init() != nil {
		t.Fatal("JediTerm must not receive a graphics query")
	}
	view := m.View()
	if len(view.Images) != 0 {
		t.Fatal("native images would trigger automatic graphics detection")
	}
	requireContent(t, ansi.Strip(view.Content), largeHat[0], "Choose a demo cluster", "> demo-direct")
	if m.key(tea.KeyPressMsg{Code: tea.KeyEsc}) == nil {
		t.Fatal("Esc should exit the welcome screen")
	}
}

func TestWelcomeGraphicsFallback(t *testing.T) {
	t.Setenv("TERMINAL_EMULATOR", "")
	m := taskUI(t, "", "manage")
	requireContent(t, m.View().Content, "Missing Agent Sandbox", "Reuse Agent Sandbox", "Access denied", "Provider conflict")
	m.color = true
	if m.Init() == nil || len(m.View().Images) != 0 || !hasBlockGraphic(m.View().Content) {
		t.Fatal("expected a Unicode hat before image detection")
	}
	for _, tc := range []struct {
		width, height, cols, top int
		mark                     []string
	}{
		{60, 18, 14, 0, smallHat}, {60, 19, 14, 1, smallHat},
		{65, 24, 14, 1, smallHat}, {80, 21, 14, 1, smallHat},
		{66, 22, 16, 1, mediumHat}, {79, 24, 16, 1, mediumHat},
		{80, 24, 19, 1, largeHat},
	} {
		m.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
		m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
		assertFits(t, m)
		fallback := m.View()
		text := ansi.Strip(fallback.Content)
		if len(fallback.Images) != 0 || strings.Contains(text, "…") || strings.HasPrefix(text, "\n") != (tc.top == 1) {
			t.Fatalf("unexpected image, spacing or truncation at %dx%d: %s", tc.width, tc.height, text)
		}
		if tc.width >= 66 && tc.height >= 22 {
			requireContent(t, text, wordmark[0])
		}
		lines := strings.Split(text, "\n")
		for i, row := range tc.mark {
			if !strings.HasSuffix(lines[tc.top+i], row) {
				t.Fatalf("missing hat row %d at %dx%d", i, tc.width, tc.height)
			}
		}
		for _, protocol := range []tea.ImageProtocol{tea.ImageProtocolKitty, tea.ImageProtocolSixel, tea.ImageProtocolITerm2} {
			m.Update(tea.ImageSupportMsg{Protocol: protocol})
			v := m.View()
			if len(v.Images) != 1 || v.Images[0].Image.Bounds().Empty() || v.Images[0].Height != len(tc.mark) || v.Images[0].Width != tc.cols || v.Images[0].Y != tc.top {
				t.Fatalf("unexpected artwork at %dx%d for %s", tc.width, tc.height, protocol)
			}
			native := strings.Split(ansi.Strip(v.Content), "\n")
			for i, row := range tc.mark {
				j := i + tc.top
				gap := v.Images[0].X - ansi.StringWidth(native[j])
				if gap <= 0 || lines[j] != native[j]+strings.Repeat(" ", gap)+row {
					t.Fatalf("overlapping or misaligned row %d at %dx%d", i, tc.width, tc.height)
				}
			}
			end := tc.top + len(tc.mark)
			if strings.Join(native[end:], "\n") != strings.Join(lines[end:], "\n") {
				t.Fatal("detection displaced the picker")
			}
		}
		m.noColor = true
		if m.Init() != nil || len(m.View().Images) > 0 || hasBlockGraphic(m.View().Content) || strings.Contains(m.View().Content, "\x1b") {
			t.Fatal("welcome art ignored NO_COLOR")
		}
		m.noColor = false
	}
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
	m.help = true
	if hasBlockGraphic(m.View().Content) {
		t.Fatal("graphic on help")
	}
	m.help = false
	m.width = 36
	if hasBlockGraphic(m.View().Content) {
		t.Fatal("graphic on narrow screen")
	}
	m.width = 80
	m.activate("demo-direct")
	m.back()
	if hasBlockGraphic(m.View().Content) {
		t.Fatal("graphic returned after first selection")
	}
}

func TestCriticalContentAtTerminalSizes(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 36, Height: 14}, {Width: 48, Height: 16}, {Width: 60, Height: 18}, {Width: 68, Height: 22}, {Width: 80, Height: 24}, {Width: 100, Height: 30}} {
		m := taskUI(t, "demo-direct", "install")
		m.Update(size)
		m.activate(mock.LatestPatch)
		assertFits(t, m)
		requireContent(t, m.View().Content, "/ Find", "of 18", "Reuse Gateway API")
		if size.Height < 30 {
			requireContent(t, m.View().Content, "more")
		}
		m.filter = "OpenShell"
		m.cursor = 1
		assertFits(t, m)
		view := m.View().Content
		requireContent(t, view, "> [ ] Agent Ops", "3 selected outside this filter", "Requires Agent Sandbox")
		if strings.Contains(view, "Gateway API") {
			t.Fatal(view)
		}
		m.key(tea.KeyPressMsg{Code: tea.KeySpace})
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		requireContent(t, m.View().Content, "Add Agent Sandbox to the plan", "I’ll ask my administrator", "OLM Subscription")
		m.activate("reuse-only")
		assertFits(t, m)
		expectActions(t, m, "reconsider", "retry", "edit", "save-selection")
		if len(m.menu()) != 4 {
			t.Fatal(m.menu())
		}
		requireContent(t, m.View().Content, "Agent Sandbox is missing", "No fixture changes", "Save selection and exit")
		m.key(tea.KeyPressMsg{Code: 'd', Text: "d"})
		requireContent(t, m.View().Content, "DEPENDENCY_PROVISIONING_BLOCKED")
		m.activate("reconsider")
		m.activate("allow-install")
		m.scroll = 999
		assertFits(t, m)
		view = strings.ReplaceAll(m.View().Content, "\n", "")
		requireContent(t, view, "demo-direct", "Agent Sandbox OLM Subscription", m.plan.Digest, "> Back", "Install on demo-direct")
		m.startTask("demo-olm-rollback", "manage")
		m.activate("rollback")
		for _, details := range []bool{false, true} {
			m.details = details
			m.scroll = 999
			assertFits(t, m)
			requireContent(t, m.View().Content, "demo-olm-rollback", "Run mig-demo-03", "Restore OLM on 3.7.0", "Cancel the handoff to 3.7.0", "> Back", "Roll back mig-demo-03")
		}
	}
}

func TestReplayShowsRecordedStepAndSkipsToResult(t *testing.T) {
	m := taskUI(t, "demo-direct", "install")
	m.activate(mock.GA)
	m.activate("model-serving")
	m.Update(m.activate("approve")())
	requireContent(t, m.View().Content, "Step 1 of", ">   Apply reviewed actions")
	m.Update(advanceStep{})
	requireContent(t, m.View().Content, "Step 2 of", "[x] Apply reviewed actions")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	requireContent(t, m.View().Content, "✓ Mock operation complete", "committed")
}

func TestWelcomeKeepsScenariosAndHighlightsFocus(t *testing.T) {
	m := taskUI(t, "", "manage")
	m.color = true
	for _, size := range []tea.WindowSizeMsg{{Width: 53, Height: 16}, {Width: 54, Height: 16}, {Width: 56, Height: 16}, {Width: 60, Height: 18}, {Width: 66, Height: 22}, {Width: 80, Height: 24}, {Width: 80, Height: 28}} {
		m.Update(size)
		for _, index := range []int{0, len(m.contexts) - 1} {
			m.cursor = index
			assertFits(t, m)
			view := m.View().Content
			plain := ansi.Strip(view)
			if size.Height < 24 {
				requireContent(t, plain, "/13")
			} else {
				for _, c := range m.contexts {
					requireContent(t, plain, " "+c.Context)
				}
			}
			requireContent(t, plain, "13 available", "> "+m.contexts[index].Context, m.contexts[index].API(), "Esc Exit")
			if size.Width >= 54 && index == 0 {
				requireContent(t, plain, "Fresh install", "Manage Helm · 3.7.0", "Convert OLM · 3.7.0", "Recover OLM handoff", "Rehearse GitOps", "Missing Agent Sandbox")
			}
			if strings.Contains(plain, "…") || strings.Count(view, "48;2;") != 1 {
				t.Fatalf("unexpected truncation or focus at %v: %s", size, plain)
			}
			if size.Height == 16 && hasBlockGraphic(plain) {
				t.Fatal("artwork crowds out cluster rows")
			}
		}
		m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
		requireContent(t, ansi.Strip(m.View().Content), "Esc Clear", "demo-openshell-incompatible")
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	}
}

func TestBundleFilterEscapeHint(t *testing.T) {
	for _, width := range []int{60, 80} {
		m := taskUI(t, "demo-direct", "install")
		m.width = width
		m.activate(mock.GA)
		for _, c := range "/openshell" {
			m.key(tea.KeyPressMsg{Code: c, Text: string(c)})
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		requireContent(t, m.View().Content, "Esc Clear", "/ openshell")
		m.key(tea.KeyPressMsg{Code: '?', Text: "?"})
		requireContent(t, m.View().Content, "Esc Clear", "Esc Close")
		esc := tea.KeyPressMsg{Code: tea.KeyEsc}
		m.key(esc)
		requireContent(t, m.View().Content, "/ openshell")
		m.key(esc)
		if m.screen != screenBundles || m.filter != "" {
			t.Fatal("Esc should clear the filter without leaving the picker")
		}
		m.key(esc)
		if m.screen != screenRelease {
			t.Fatal("Esc should leave the unfiltered picker")
		}
	}
}

func TestSavedGitOpsDirectoryCorrection(t *testing.T) {
	m := taskUI(t, "demo-argocd", "manage")
	path := filepath.Join(t.TempDir(), "saved.json")
	preview := invoke(t, m.store, 0, "upgrade", "--context", "demo-argocd", "--release", mock.LatestPatch, "--output", path)
	if err := decodeJSON(path, &m.plan); err != nil {
		t.Fatal(err)
	}
	m.flow = flow{action: "apply", context: m.plan.Payload.Context}
	m.set(screenReview)
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	down := tea.KeyPressMsg{Code: tea.KeyDown}
	m.key(down)
	m.key(enter)
	m.pathInput = []rune("gitopz")
	m.key(enter)
	for _, size := range []tea.WindowSizeMsg{{Width: 60, Height: 18}, {Width: 80, Height: 24}} {
		m.Update(size)
		assertFits(t, m)
		requireContent(t, strings.ReplaceAll(m.View().Content, "\n", ""), "demo-argocd", "Output  gitopz", "Change GitOps directory", m.plan.Digest)
	}
	m.key(down)
	m.key(enter)
	if m.screen != screenOutput || string(m.pathInput) != "gitopz" {
		t.Fatal("missing original path")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.flow.output != "gitopz" || m.menu()[m.cursor].key != "back" {
		t.Fatal("cancel changed the destination or focused approval")
	}
	m.activate("directory")
	m.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m.key(tea.KeyPressMsg{Code: 's', Text: "s"})
	if m.key(enter) != nil || m.screen != screenReview || m.flow.output != "gitops" || m.plan.Digest != preview["planDigest"] {
		t.Fatal("editing a directory must return to the same plan for confirmation")
	}
}

func TestGitOpsDestinationStaysVisible(t *testing.T) {
	m := taskUI(t, "demo-gitops", "install")
	m.activate(mock.LatestPatch)
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.activate("approve")
	if m.screen != screenOutput {
		t.Fatal("missing output prompt")
	}
	m.pathInput = []rune("git-demo")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	for _, size := range []tea.WindowSizeMsg{{Width: 60, Height: 18}, {Width: 80, Height: 24}} {
		m.Update(size)
		for _, offset := range []int{0, 999} {
			m.scroll = offset
			assertFits(t, m)
			view := strings.ReplaceAll(m.View().Content, "\n", "")
			requireContent(t, view, "demo-gitops", "Render GitOps stages only", "Output  git-demo", "> Render GitOps stages", m.plan.Digest)
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 18})
	m.flow.output = strings.Repeat("parent/", 40) + "git-demo"
	m.scroll = 0
	assertFits(t, m)
	requireContent(t, m.View().Content, "Output  …/git-demo", "parent/")
}

func TestClusterFilterEscapeHint(t *testing.T) {
	for _, width := range []int{36, 54, 60, 80} {
		m := taskUI(t, "", "manage")
		m.width = width
		m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
		for _, c := range "openshell" {
			m.key(tea.KeyPressMsg{Code: c, Text: string(c)})
		}
		requireContent(t, m.View().Content, "Esc Clear")
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		requireContent(t, m.View().Content, "Esc Clear", "/ openshell")
		m.key(tea.KeyPressMsg{Code: '?', Text: "?"})
		requireContent(t, m.View().Content, "Esc Clear")
		esc := tea.KeyPressMsg{Code: tea.KeyEsc}
		m.key(esc)
		if m.key(esc) != nil || m.filter != "" {
			t.Fatal("Esc should clear an applied filter")
		}
		requireContent(t, m.View().Content, "Esc Exit")
		if m.key(esc) == nil {
			t.Fatal("Esc should exit without a filter")
		}
	}
}
