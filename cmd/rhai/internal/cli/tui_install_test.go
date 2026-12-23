package cli

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/reference"
)

func TestGuidedInstall(t *testing.T) {
	for _, scenario := range []string{"success", "failure", "changed", "cancel", "warning", "preview"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("RHAI_REFERENCE_DIR", t.TempDir())
			r := (inferenceDemo{}).Inspect(t.Context(), "demo-ocp", nil)
			r.Context = "test"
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
				p := reference.Plan{Context: r.Context, Cluster: r.ClusterID, Server: r.APIServer, Digest: "sha256:test", Bundle: core.InferenceBundleID}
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
			chooseStatusAction(t, m, "Select feature bundles")
			chooseStatusAction(t, m, "Review proposed installation")
			if scenario == "warning" || scenario == "preview" {
				if m.canInstall() || m.startInstall(false) != nil {
					t.Fatal("offered write")
				}
				return
			}
			requireContent(t, m.View().Content, "> Install selected bundles")
			t.Log(m.View().Content)
			check := chooseStatusAction(t, m, "Install selected bundles")
			if scenario == "cancel" {
				m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
			}
			m.Update(check().(tea.BatchMsg)[0]())
			if scenario == "cancel" {
				if l.page != "proposal" || l.install.plan.Digest != "" {
					t.Fatal("stale confirmation")
				}
				return
			}
			t.Log(m.View().Content)
			requireContent(t, m.View().Content, "> Cancel", "Confirm and install", "no automatic rollback")
			assertFits(t, m)
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if writes != 0 || l.install.plan.Digest != "" || l.page != "proposal" {
				t.Fatal("default should cancel")
			}
			check = chooseStatusAction(t, m, "Install selected bundles")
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
