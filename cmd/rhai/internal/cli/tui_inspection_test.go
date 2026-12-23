package cli

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func TestStatusPageNavigation(t *testing.T) {
	r := occupiedCluster()
	r.ClusterID = "test-cluster"
	r.Checks = []string{"Cluster identity and versions", "Ready Linux amd64 nodes"}
	m := &ui{width: 48, height: 16, live: &liveSession{report: r}}
	m.set(screenStatus)
	key := func(code rune) { m.key(tea.KeyPressMsg{Code: code}) }
	chooseStatusAction(t, m, "View cluster details")
	view := m.View().Content
	requireContent(t, view, "Cluster details", "Nodes", "Allocatable", "API server", "PgUp/PgDn", "Esc Back")
	key(tea.KeyPgDown)
	requireContent(t, m.View().Content, r.ClusterID, "14 nodes")
	offset := m.scroll
	chooseStatusAction(t, m, "View installation prerequisites")
	view = m.View().Content
	requireContent(t, view, "Fresh install Blocked", "Existing installation detected.", "Preview limitation")
	if strings.Contains(view, "REQUIREMENTS_PENDING") || strings.Contains(view, "EXISTING_INSTALLATION") {
		t.Fatal(view)
	}
	key(tea.KeyPgDown)
	requireContent(t, m.View().Content, "Passed checks", "Ready Linux amd64 nodes")
	key(tea.KeyEsc)
	requireContent(t, m.View().Content, "> View installation prerequisites")
	if m.scroll != offset {
		t.Fatal("cluster details scroll position lost")
	}
	chooseStatusAction(t, m, "View technical diagnostics")
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 48})
	requireContent(t, m.View().Content, "Technical diagnostics", "EXISTING_INSTALLATION", "REQUIREMENTS_PENDING", "ClusterOperatorNotAvailable", "Target details", r.ClusterID)
	chooseStatusAction(t, m, "Back to cluster details")
	requireContent(t, m.View().Content, "> View technical diagnostics")
	key(tea.KeyEsc)
	requireContent(t, m.View().Content, "> View cluster details")
	key('d')
	requireContent(t, m.View().Content, "Installation details")
	key(tea.KeyEsc)
	requireContent(t, m.View().Content, "> View cluster details")
}

func TestRefreshReplacesStaleInstallation(t *testing.T) {
	r := occupiedCluster()
	reader := &fakeReader{report: r}
	m := &ui{width: 80, height: 24, flow: flow{action: "manage", context: r.Context}, live: &liveSession{ctx: t.Context(), report: r, reader: reader}}
	m.set(screenStatus)
	chooseStatusAction(t, m, "View installation details")
	refresh := func() {
		cmd := chooseStatusAction(t, m, "Refresh status")
		m.Update(cmd().(tea.BatchMsg)[0]())
	}
	reader.report.Installation = &core.ObservedInstallation{Product: "OpenShift AI", Manager: "OLM", OperatorNamespace: "another-namespace", Readiness: "Not ready", DSCPhase: "Failed"}
	refresh()
	requireContent(t, m.View().Content, "Installation details", "Needs attention", "Failed", "Not verified", "another-namespace", "> Refresh status")
	reader.report = core.Inspection{}
	refresh()
	view := m.View().Content
	requireContent(t, view, "Cluster overview", "No installation detected", "> View installation prerequisites")
	if len(m.live.history) != 0 || strings.Contains(view, "another-namespace") {
		t.Fatal(view)
	}
}

func TestOwnershipRecordGrouping(t *testing.T) {
	r := core.Inspection{
		Records: []core.InstallationRecord{
			{Kind: "Installer record", Name: "rhai-installation-a", Namespace: "a"},
			{Kind: "Helm release metadata", Name: "release-1", Namespace: "b"},
			{Kind: "Installer record", Name: "rhai-run-1", Namespace: "a"},
		},
		Blockers: []*core.Problem{core.Block("EXISTING_INSTALLATION", "Unstructured message.", "Verify owner.")},
	}
	m := &ui{width: 80, height: 24, live: &liveSession{report: r}}
	m.set(screenStatus)
	chooseStatusAction(t, m, "View ownership records")
	view := m.View().Content
	requireContent(t, view, "Verify who owns", "b/release-1", "a/rhai-installation-a", "a/rhai-run-1")
	if strings.Count(view, "Installer records") != 1 || strings.Contains(view, "Unstructured message") || strings.Contains(view, "Managed resources") {
		t.Fatal(view)
	}
}
