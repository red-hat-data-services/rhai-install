package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/spf13/cobra"
)

func TestCommandHelpTree(t *testing.T) {
	reader := &fakeReader{}
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state")}
	var visit func(*cobra.Command)
	visit = func(node *cobra.Command) {
		if node.Hidden {
			return
		}
		path := strings.Fields(node.CommandPath())[1:]
		t.Run(node.CommandPath(), func(t *testing.T) {
			cmd := newCommand(store, reader, false)
			var out, stderr bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&stderr)
			cmd.SetArgs(append(path, "--help"))
			if err := cmd.Execute(); err != nil || stderr.Len() != 0 || !strings.Contains(out.String(), node.CommandPath()) {
				t.Fatal(err, out.String(), stderr.String())
			}
		})
		for _, child := range node.Commands() {
			visit(child)
		}
	}
	root := newCommand(store, reader, false)
	root.InitDefaultHelpCmd()
	visit(root)
	if len(reader.calls) > 0 {
		t.Fatal("help contacted discovery")
	}
}

// Resize each panel with an active target and check both plain text and
// styled rendering. Navigation and effects have separate journey tests.
func TestPanelMatrix(t *testing.T) {
	check := func(name string, m *ui) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 60, Height: 18}, {Width: 80, Height: 24}} {
				m.Update(size)
				for _, color := range []bool{false, true} {
					m.color, m.noColor = color, !color
					assertFits(t, m)
					text := m.View().Content
					if strings.TrimSpace(text) == "" || strings.Contains(text, "%!") || strings.Contains(text, "<nil>") {
						t.Fatal(text)
					}
					if m.screen == screenReading {
						title := strings.Index(text, "Reading cluster")
						target := strings.Index(text, "default/")
						user := strings.Index(text, "test-user")
						step := strings.Index(text, "Checking cert-manager availability")
						if title < 0 || target <= title || user <= target || step <= user {
							t.Fatal(text)
						}
					}
					if name == "proposal" && !color {
						requireContent(t, text, "Feature bundles", "GatewayClass.", "> Back to installation readiness")
					}
					if name == "fresh target" && !color {
						requireContent(t, text, "signed release pending", "no accepted GatewayClass", "cert-manager · shared installation", "> Resolve prerequisites")
					}
					if !color && size.Width == 60 {
						t.Log(text)
					}
				}
			}
		})
	}
	home := taskUI(t, "", "manage")
	check("contexts", home)
	home.help = true
	check("keyboard help", home)
	m := taskUI(t, "demo-direct", "install")
	check("bundles", m)
	m.selected["agent-ops"] = true
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	check("provider", m)
	m.activate("reuse-only")
	check("blocked", m)
	m.set(screenSaveSelection)
	check("save selection", m)
	m.set(screenBlocked)
	m.activate("reconsider")
	m.activate("allow-install")
	check("approval", m)
	m.activate("options")
	check("options", m)
	m.activate("release")
	check("releases", m)
	m.activate(mock.EarlyAccess)
	check("selection change", m)
	for _, row := range []struct {
		name   string
		screen screen
	}{{"deployer", screenDeployer}, {"save plan", screenSavePlan}, {"output", screenOutput}, {"files", screenFiles}, {"images", screenArtifact}, {"progress", screenProgress}, {"result", screenResult}} {
		m.set(row.screen)
		check(row.name, m)
	}
	m = taskUI(t, "demo-olm-rollback", "manage")
	check("cluster", m)
	m.activate("rollback")
	check("recovery", m)
	m = taskUI(t, "demo-helm", "manage")
	m.activate("status")
	check("status", m)
	m.flow.action = "doctor"
	check("doctor", m)
	m.flow.action = "collect"
	m.set(screenArtifact)
	check("evidence", m)
	d := inferenceDemo{}
	m = &ui{live: &liveSession{reader: d, ctx: t.Context(), rehearsal: true}}
	m.set(screenContext)
	check("inference picker", m)
	m.live.targetDetails = true
	check("context details", m)
	m.live.targetDetails = false
	m.set(screenReading)
	m.flow.context = "default/api-example-1234.long-cluster-name.s3.devshift.org:443/test-user"
	m.live.progress = &discoveryProgress{}
	m.live.progress.update("Checking cert-manager availability")
	check("reading", m)
	r := d.Inspect(t.Context(), "demo-ocp", nil)
	r.Gateway = core.ProviderCheck{State: "no accepted GatewayClass", Action: "Cluster administrator · configure an Ingress Operator GatewayClass."}
	m.live.rehearsal = false
	m.finishInspection(r)
	check("fresh target", m)
	for _, page := range []string{"remedies", "feature-bundles", "proposal", "inventory", "diagnostics", "cluster"} {
		if page == "inventory" {
			m.openStatusPage("proposal")
		}
		m.openStatusPage(page)
		check(page, m)
		if page == "inventory" && m.menu()[0].label != "Back to installation review" {
			t.Fatal("inventory must return to the proposal by default")
		}
		if page == "remedies" {
			m.openStatusPage("gateway-guide")
			check("gateway acceptance", m)
			m.backToStatus()
		}
		if page == "proposal" || page == "inventory" || page == "remedies" {
			m.details = true
			check(page+" details", m)
		}
		m.backToStatus()
		if page == "inventory" {
			m.backToStatus()
		}
	}
	m.liveAction("save-review")
	check("save review", m)
	m.finishInspection(occupiedCluster())
	for _, page := range []string{"installation", "resources", "ownership", "prerequisites", "warnings"} {
		m.openStatusPage(page)
		check(page, m)
		m.backToStatus()
	}
	m.finishInspection(core.Inspection{Failed: true, Blockers: []*core.Problem{core.Block("ACCESS_DENIED", "Read denied.", "Ask for read access.")}})
	check("failure", m)
	m.live.rehearsal = true
	m.flow.action = "simulate"
	m.finishInspection(d.Inspect(t.Context(), "demo-ocp", nil))
	m.openStatusPage("proposal")
	check("simulation approval", m)
	requireContent(t, m.View().Content, "Feature bundles", "Inference Serving · selected")
	if strings.Contains(strings.ToLower(m.View().Content), "kserve") {
		t.Fatal(m.View().Content)
	}
	if m.live.simulation == nil || m.menu()[0].key != "return" {
		t.Fatal("simulation must not be pre-approved")
	}
	m.details = true
	check("simulation release digests", m)
}
