package cli

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/reference"
)

func TestGuidedInstall(t *testing.T) {
	for _, scenario := range []string{"success", "failure", "changed", "cancel", "warning", "preview", "packages", "edit"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("RHAI_REFERENCE_DIR", t.TempDir())
			r := (inferenceDemo{}).Inspect(t.Context(), "demo-ocp", nil)
			r.Context = "default/api-test-1234:443/admin"
			r.APIServer = "https://api.caas-example-1234.csxy.s3.devshift.org:443"
			r.LocalTarget = core.Target{Server: r.APIServer, Cluster: "caas-example-1234", User: "admin", Namespace: "default", Name: r.Context, Current: true}
			r.ClusterID = "e5f83bcd-189b-422b-a7e1-830eef862223"
			r.IdentitySource = "ClusterVersion/version.spec.clusterID"
			r.Kubernetes = "v1.35.11"
			r.Gateway.ClassName = "openshift-default"
			r.PlatformStatus = "Available"
			if scenario == "warning" {
				r.PlatformWarning = "ClusterOperatorDegraded"
			}
			reader := &fakeReader{report: r}
			l := &liveSession{reader: reader, ctx: t.Context(), report: r}
			m := &ui{width: 60, height: 18, noColor: true, flow: flow{context: r.Context, action: "manage", dryRun: scenario == "preview"}, live: l}
			writes := 0
			l.install.run = func(_ context.Context, target core.Inspection, dir, approval string, progress func(string)) (reference.Plan, error) {
				p := reference.Plan{Context: r.Context, Cluster: r.ClusterID, Server: r.APIServer, Digest: "sha256:test", Resources: []string{"Deployment/test-controller"}, Bundle: core.InferenceBundleID}
				if approval != "" {
					if approval != p.Digest {
						t.Fatal("wrong digest")
					}
					writes++
					progress("opt-125m")
					if scenario == "failure" {
						return p, errors.New("opt-125m failed")
					}
				}
				return p, nil
			}
			m.set(screenStatus)
			if scenario == "packages" {
				read := m.inspectTarget(r.Context)
				m.Update(read().(tea.BatchMsg)[0]())
				requireContent(t, m.View().Content, "missing or invalid", "> Resolve test packages")
				chooseStatusAction(t, m, "Resolve test packages")
				requireContent(t, m.View().Content, "packaging/reference.md", "Refresh checks")
				if m.canInstall() || m.startInstall(false) != nil {
					t.Fatal("missing packages accepted")
				}
				if dir := os.Getenv("RHAI_TEST_REFERENCE"); dir != "" {
					t.Setenv("RHAI_REFERENCE_DIR", dir)
					refresh := chooseStatusAction(t, m, "Refresh checks")
					m.Update(refresh().(tea.BatchMsg)[0]())
					requireContent(t, m.View().Content, "> Review and install")
				}
				return
			}
			l.install.dir = t.TempDir()
			if scenario == "warning" || scenario == "preview" {
				if m.canInstall() || m.startInstall(false) != nil || strings.Contains(m.View().Content, "Review and install") {
					t.Fatal("offered write")
				}
				return
			}
			for _, size := range [][2]int{{80, 24}, {36, 14}, {60, 18}} {
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				requireContent(t, m.View().Content, "> Review and install", "Change feature bundles", "Inference Serving", "Ready for unsigned test install")
				assertFits(t, m)
				t.Log(m.View().Content)
			}
			if scenario == "edit" {
				chooseStatusAction(t, m, "Change feature bundles")
				requireContent(t, m.View().Content, "> [x] Inference Serving")
				m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
				if m.canInstall() || strings.Contains(m.View().Content, "Review and install") {
					t.Fatal("empty selection")
				}
				m.key(tea.KeyPressMsg{Code: tea.KeyDown})
				m.key(tea.KeyPressMsg{Code: tea.KeySpace})
				if l.servingSelected() {
					t.Fatal("Space on Back changed selection")
				}
				m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
				requireContent(t, m.View().Content, "No feature bundles selected")
				chooseStatusAction(t, m, "Select feature bundles")
				m.key(tea.KeyPressMsg{Code: tea.KeySpace})
				check := chooseStatusAction(t, m, "Review and install")
				m.Update(check().(tea.BatchMsg)[0]())
				requireContent(t, m.View().Content, "Confirm installation")
				m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
				if l.install.plan.Digest != "" || l.page != "feature-bundles" {
					t.Fatal("stale approval")
				}
				return
			}
			chooseStatusAction(t, m, "View prerequisites")
			requireContent(t, m.View().Content, "Pinned test packages verified", "> Review and install")
			m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
			requireContent(t, m.View().Content, "> Review and install")
			check := m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if scenario == "cancel" {
				m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
			}
			m.Update(check().(tea.BatchMsg)[0]())
			if scenario == "cancel" {
				if l.page != "" || l.install.plan.Digest != "" {
					t.Fatal("stale confirmation")
				}
				return
			}
			t.Log(m.View().Content)
			for _, size := range [][2]int{{80, 24}, {36, 14}, {60, 18}} {
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				t.Log(m.View().Content)
				requireContent(t, strings.ToLower(m.View().Content), "> back", "confirm and install", "no automatic rollback", "opt-125m", "cert-manager", "gateway", "kserve")
				assertFits(t, m)
			}
			chooseStatusAction(t, m, "View resource inventory")
			requireContent(t, m.View().Content, "Deployment/test-controller", "sha256:test", "Back to confirmation")
			if strings.Contains(m.View().Content, "Confirm and install") || m.startInstall(true) != nil {
				t.Fatal("approval in details")
			}
			m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
			requireContent(t, m.View().Content, "> Back", "Confirm and install")
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if writes != 0 || l.install.plan.Digest != "" || l.page != "" {
				t.Fatal("default should cancel")
			}
			check = chooseStatusAction(t, m, "Review and install")
			m.Update(check().(tea.BatchMsg)[0]())
			if scenario == "changed" {
				reader.report.ClusterID = "different"
			}
			apply := chooseStatusAction(t, m, "Confirm and install")
			if m.key(tea.KeyPressMsg{Code: tea.KeyEnter}) != nil {
				t.Fatal("repeated approval")
			}
			requireContent(t, m.View().Content, "Installing Inference Serving")
			m.Update(apply().(tea.BatchMsg)[0]())
			if scenario == "changed" {
				if writes != 0 {
					t.Fatal("changed target accepted")
				}
				requireContent(t, m.View().Content, "Installation blocked", "No changes made")
				return
			}
			if writes != 1 {
				t.Fatal(writes)
			}
			if scenario == "failure" {
				requireContent(t, m.View().Content, "Installation incomplete", "Partial resources")
			} else {
				requireContent(t, m.View().Content, "Installation complete", "Prediction not tested")
			}
		})
	}
}
