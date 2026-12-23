package cli

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func TestWarningEvidence(t *testing.T) {
	r := occupiedCluster()
	r.OperatorWarnings[0].LastTransitionTime = "2026-12-12T14:32:51+01:00"
	if got := len(clusterWarnings(r)); got != 1 {
		t.Fatalf("got %d warnings", got)
	}
	brief := inspectionText(r, false)
	requireContent(t, brief, "Insights reporting unavailable", "Available with warnings", "Status        Ready")
	if strings.Contains(brief, "NotAuthorized") || strings.Contains(brief, "ClusterOperatorNotAvailable") {
		t.Fatal(brief)
	}
	requireContent(t, inspectionText(r, true), "Cluster warnings (1)", "remote support", "Installation impact not verified", "NotAuthorized", "ClusterOperatorNotAvailable", "2026-12-12 13:32 UTC", "oc describe clusteroperator insights --context")
	r.PlatformWarning = "UpdatePayloadFailed"
	warnings := clusterWarnings(r)
	if len(warnings) != 2 || !strings.Contains(warnings[1].command, "describe clusterversion version") {
		t.Fatal(warnings)
	}
	requireContent(t, warnings[1].text(true), "UpdatePayloadFailed")
	r.PlatformWarning = "ClusterOperatorNotAvailable"
	r.OperatorWarnings = nil
	r.OperatorLookupError = core.Block("ACCESS_DENIED", "Access denied.", "Get help.")
	warnings = clusterWarnings(r)
	if len(warnings) != 1 {
		t.Fatal(warnings)
	}
	requireContent(t, warnings[0].text(false), "permission to list operators", "read access")
	requireContent(t, warnings[0].text(true), "ACCESS_DENIED", "ClusterOperatorNotAvailable")
	requireContent(t, warnings[0].command, "oc auth can-i list clusteroperators.config.openshift.io", "--context")
}

func TestWarningNavigationAndRefresh(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {60, 18}, {48, 16}} {
		r := occupiedCluster()
		r.OperatorWarnings = append(r.OperatorWarnings, core.OperatorWarning{Name: "network", State: "degraded", Requirement: core.OperatorOptional})
		reader := &fakeReader{report: r}
		m := &ui{width: size[0], height: size[1], noColor: true, flow: flow{action: "manage", context: r.Context}, live: &liveSession{reader: reader, ctx: t.Context(), report: r}}
		m.set(screenStatus)
		press := func(code rune) tea.Cmd { return m.key(tea.KeyPressMsg{Code: code}) }
		refresh := func() {
			t.Helper()
			for m.menu()[m.cursor].key != "retry" {
				if m.cursor+1 >= len(m.menu()) {
					t.Fatal(m.View().Content)
				}
				press(tea.KeyDown)
			}
			read := press(tea.KeyEnter)
			m.Update(read().(tea.BatchMsg)[0]())
		}
		requireContent(t, m.View().Content, "View cluster warnings (2)")
		press(tea.KeyDown)
		press(tea.KeyEnter)
		view := m.View().Content
		requireContent(t, view, "1 of 2", "←→", "Impact", "Recommended action", "Installation impact not verified", "Esc Back")
		if strings.Contains(view, "NotAuthorized") || strings.Contains(view, "ClusterOperatorNotAvailable") {
			t.Fatal(view)
		}
		press('d')
		requireContent(t, m.View().Content, "Technical details", "NotAuthorized", "ClusterOperatorNotAvailable")
		press(tea.KeyEsc)
		requireContent(t, m.View().Content, "Recommended action")
		press(tea.KeyLeft)
		requireContent(t, m.View().Content, "2 of 2", "network operator degraded", "optional")
		press(tea.KeyDown)
		copyCmd := press(tea.KeyEnter)
		if copyCmd == nil || copyCmd() != tea.SetClipboard("oc describe clusteroperator network --context "+shellArgument(r.Context))() {
			t.Fatal("wrong operator or context")
		}
		press(tea.KeyRight)
		requireContent(t, m.View().Content, "1 of 2", "> Back to overview")
		reader.report.OperatorWarnings = []core.OperatorWarning{r.OperatorWarnings[1], r.OperatorWarnings[0]}
		refresh()
		requireContent(t, m.View().Content, "2 of 2", "Insights reporting unavailable", "> Refresh status")
		reader.report.OperatorWarnings = reader.report.OperatorWarnings[:1]
		reader.report.PlatformWarning = ""
		refresh()
		requireContent(t, m.View().Content, "Cluster overview", "> View cluster warnings (1)")
		press(tea.KeyEnter)
		reader.report.OperatorWarnings = nil
		refresh()
		view = m.View().Content
		requireContent(t, view, "Cluster overview", "> View installation details")
		if strings.Contains(view, "warning") || strings.Contains(view, "network") {
			t.Fatal(view)
		}
	}
}

func TestRequiredOperatorWarningFirst(t *testing.T) {
	r := occupiedCluster()
	r.OperatorWarnings = append(r.OperatorWarnings, core.OperatorWarning{Name: "storage", State: "missing", Requirement: core.OperatorRequired})
	warnings := clusterWarnings(r)
	if !warnings[0].blocked || warnings[1].blocked {
		t.Fatal(warnings)
	}
	requireContent(t, warnings[0].text(false), "storage operator missing", "Fresh install blocked")
	if f := operatorWarning(r.Context, core.OperatorWarning{Name: "--help", State: "unknown"}); f.command != "" {
		t.Fatal(f.command)
	}
}

func TestWarningVisibleWhenRequirementsPending(t *testing.T) {
	r := occupiedCluster()
	r.Installation = nil
	r.Blockers = []*core.Problem{core.Block("REQUIREMENTS_PENDING", "This preview cannot verify all product requirements.", "Use a build with verified prerequisites before installing.")}
	r.ReadyNodes = 1
	m := &ui{width: 48, height: 16, live: &liveSession{report: r}}
	m.set(screenStatus)
	requireContent(t, m.View().Content, "No installation detected", "Insights reporting unavailable", "1 node")
	if _, bounds := m.layout(); bounds.end != 0 || strings.Contains(m.View().Content, "1 nodes") {
		t.Fatal(m.View().Content)
	}
}
