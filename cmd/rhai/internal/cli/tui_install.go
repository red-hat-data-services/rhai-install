package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/reference"
)

type guidedInstall struct {
	dir          string
	packageError string
	plan         reference.Plan
	message      string
	run          func(context.Context, core.Inspection, string, string, func(string)) (reference.Plan, error)
}

type installDone struct {
	generation int
	plan       reference.Plan
	err        error
	started    bool
}

func referenceDirectory() string {
	if dir := os.Getenv("RHAI_REFERENCE_DIR"); dir != "" {
		return dir
	}
	exe, _ := os.Executable()
	// Also support go run from the repository root or the CLI module.
	for _, dir := range []string{filepath.Join(filepath.Dir(exe), "reference"), "cmd/rhai/bin/reference", "bin/reference"} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return ""
}

func (m *ui) guidedMode() bool {
	return m.live != nil && !m.live.rehearsal && !m.flow.dryRun && m.flow.action == "manage"
}

func (m *ui) testTarget() bool {
	return m.guidedMode() && reference.Eligible(m.live.report) == nil
}

func (m *ui) canInstall() bool {
	return m.testTarget() && m.live.servingSelected() && m.live.install.dir != ""
}

func checkPackages() guidedInstall {
	dir := referenceDirectory()
	if dir == "" {
		return guidedInstall{packageError: "Missing test packages"}
	}
	if err := reference.CheckInputs(dir); err != nil {
		return guidedInstall{packageError: err.Error()}
	}
	return guidedInstall{dir: dir}
}

func (m *ui) readinessBody(p *core.InferencePreview) string {
	l := m.live
	status := ""
	switch {
	case l.simulation != nil:
		status = "Offline simulation · no cluster changes."
	case m.testTarget():
		status = "Ready for unsigned test install"
		if l.install.packageError != "" {
			status = "! Test packages · " + l.install.packageError
		} else if !l.servingSelected() {
			status = "Select a bundle to continue"
		}
		if m.width < 55 || m.height <= 18 {
			bundle := "No feature bundles selected"
			if l.servingSelected() {
				bundle = core.InferenceBundleLabel + " · CPU runtime"
			}
			return status + "\n" + bundle + "\n+ Shared cert-manager and CRDs\n+ Private HTTPS Gateway\n✓ OpenShift " + displayField(l.report.OpenShift)
		}
	case m.guidedMode() && !l.report.HasWarnings() && p.Readiness().State != "blocked":
		if err := reference.Eligible(l.report); err != nil {
			status = "Preview only · " + err.Error()
		}
	}
	return inferenceSummary(l.report, p, l.servingSelected(), status)
}

func (m *ui) testPrerequisites() string {
	if problem := m.live.install.packageError; problem != "" {
		return "! Test packages · " + problem + "\nPrepare the pinned files beside rhai in reference/ using cmd/rhai/packaging/reference.md. Then refresh checks."
	}
	body := "✓ Eligible OpenShift test cluster\n✓ External openshift-default GatewayClass\n✓ Pinned test packages verified\n+ Shared cert-manager and CRDs\n+ Private HTTPS Gateway\n\nReview checks the target and resource ownership.\nOnly Confirm and install changes the cluster."
	if m.details {
		body += "\n\nUnsigned test installation · no automatic rollback\nPackages  " + displayField(m.live.install.dir)
	}
	return body
}

func (l *liveSession) installing() bool { return l.page == "install-run" || l.page == "install-check" }

func (m *ui) startInstall(apply bool) tea.Cmd {
	l := m.live
	if !m.canInstall() || core.ValidateInferenceSelection(l.bundleChoice) != nil {
		return nil
	}
	approval := ""
	if apply {
		if m.details || l.page != "install-confirm" || l.install.plan.Digest == "" || l.install.plan.Context != l.report.Context || l.install.plan.Cluster != l.report.ClusterID || l.install.plan.Bundle != core.InferenceBundleID {
			return nil
		}
		approval = l.install.plan.Digest
		l.install.plan = reference.Plan{}
		l.page = "install-run"
	} else {
		if l.page != "" && l.page != "feature-bundles" && l.page != "remedies" {
			return nil
		}
		l.install.plan = reference.Plan{}
		m.openStatusPage("install-check")
	}
	m.details, m.cursor, m.scroll, m.feedback = false, 0, 0, ""
	l.generation++
	id := l.generation
	ctx, cancel := context.WithCancel(l.ctx)
	l.cancel = cancel
	progress := &discoveryProgress{}
	progress.update("Rechecking target and prerequisites")
	l.progress, l.frame = progress, 0
	target, reader, dir, run := l.report, l.reader, l.install.dir, l.install.run
	if run == nil {
		run = reference.Run
	}
	return tea.Batch(func() tea.Msg {
		defer cancel()
		done := installDone{generation: id}
		r := reader.Inspect(ctx, target.Context, progress.update)
		if r.Failed || r.Context != target.Context || r.ClusterID != target.ClusterID || r.APIServer != target.APIServer || r.LocalTarget.User != target.LocalTarget.User {
			done.err = fmt.Errorf("target changed or discovery failed, refresh cluster checks")
			return done
		}
		progress.update("Checking pinned packages and resource ownership")
		done.plan, done.err = run(ctx, r, dir, approval, func(stage string) {
			done.started = true
			if stage == "opt-125m" {
				progress.update("Deploying OPT-125m and waiting for readiness (up to 15 min)")
			} else {
				progress.update("Installing " + stage)
			}
		})
		return done
	}, nextLiveFrame(id))
}

func (m *ui) finishInstall(done installDone) {
	l := m.live
	if l == nil || !l.installing() || l.generation != done.generation {
		return
	}
	l.cancel = nil
	m.cursor, m.scroll, m.details = 0, 0, false
	if done.err != nil {
		l.install.message = displayField(done.err.Error())
		if done.started {
			m.runError = done.err
			l.page = "install-incomplete"
		} else {
			l.page = "install-error"
		}
		return
	}
	if l.page == "install-check" {
		l.install.plan = done.plan
		l.page = "install-confirm"
		return
	}
	l.page = "install-complete"
}

func (m *ui) installPanel() (string, string) {
	l := m.live
	switch l.page {
	case "install-check":
		return "Checking installation", l.progress.line(l.frame) + "\nNo changes made."
	case "install-run":
		return "Installing Inference Serving", l.progress.line(l.frame) + "\nKeep this terminal open. No automatic rollback."
	case "install-confirm":
		p := l.install.plan
		if m.details {
			return "Installation inventory", "API server  " + displayField(p.Server) + "\nCluster ID  " + displayField(p.Cluster) + "\nContext     " + displayField(p.Context) + "\nUser        " + displayField(p.User) + "\nApproval digest\n" + p.Digest + "\n\n" + strings.Join(p.Resources, "\n")
		}
		body := fmt.Sprintf("Unsigned test installation\nNo automatic rollback\nInference Serving · %d resources\n+ Shared cert-manager and CRDs\n+ RBAC and webhooks\n+ Private HTTPS Gateway\n+ KServe and vLLM CPU\n+ Download OPT-125m (Hugging Face)", len(p.Resources))
		if m.width >= 55 && m.height >= 18 {
			body = fmt.Sprintf("Unsigned test install · no automatic rollback\nInference Serving · %d resources\n+ Shared cert-manager, CRDs, RBAC and webhooks\n+ Private HTTPS Gateway, KServe and vLLM CPU\n+ Download OPT-125m from Hugging Face\n%s\nCluster ID    %s", len(p.Resources), displayField(p.Server), displayField(p.Cluster))
		}
		return "Confirm installation", body
	case "install-error":
		return "Installation blocked", l.install.message + "\nNo changes made."
	case "install-incomplete":
		return "Installation incomplete", l.install.message + "\nPartial resources may remain. Inspect Helm releases and cluster events before retrying."
	default:
		return "Installation complete", "Inference Serving · rhai-models/opt-125m · Ready\nPrivate HTTPS and cluster DNS configured.\nPrediction not tested."
	}
}
