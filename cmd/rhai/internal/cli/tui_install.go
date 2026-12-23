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
	dir     string
	plan    reference.Plan
	message string
	run     func(context.Context, core.Inspection, string, string, func(string)) (reference.Plan, error)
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

func (m *ui) canInstall() bool {
	l := m.live
	return l != nil && !l.rehearsal && !m.flow.dryRun && m.flow.action == "manage" && l.servingSelected() && reference.Eligible(l.report) == nil
}

func (l *liveSession) installing() bool { return l.page == "install-run" || l.page == "install-check" }

func (m *ui) startInstall(apply bool) tea.Cmd {
	l := m.live
	if !m.canInstall() || core.ValidateInferenceSelection(l.bundleChoice) != nil {
		return nil
	}
	approval := ""
	if apply {
		if l.page != "install-confirm" || l.install.plan.Digest == "" || l.install.plan.Context != l.report.Context || l.install.plan.Cluster != l.report.ClusterID || l.install.plan.Bundle != core.InferenceBundleID {
			return nil
		}
		approval = l.install.plan.Digest
		l.install.plan = reference.Plan{}
		l.page = "install-run"
	} else {
		if l.page != "proposal" {
			return nil
		}
		l.install.dir = referenceDirectory()
		l.install.plan = reference.Plan{}
		m.openStatusPage("install-check")
		if l.install.dir == "" {
			l.page = "install-error"
			l.install.message = "Missing test packages. Prepare the reference directory beside rhai using cmd/rhai/packaging/reference.md."
			return nil
		}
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
			return "Installation inventory", "Context    " + displayField(p.Context) + "\nUser       " + displayField(p.User) + "\nApproval digest\n" + p.Digest + "\n\n" + strings.Join(p.Resources, "\n")
		}
		return "Confirm installation", fmt.Sprintf("Unsigned test install · no automatic rollback\n%s\nCluster ID    %s\nInference Serving · %d resources\n+ Shared cert-manager, CRDs, RBAC and webhooks\n+ Private TLS Gateway, KServe and vLLM CPU\n+ Download OPT-125m from Hugging Face", displayField(p.Server), displayField(p.Cluster), len(p.Resources))
	case "install-error":
		return "Installation blocked", l.install.message + "\nNo changes made."
	case "install-incomplete":
		return "Installation incomplete", l.install.message + "\nPartial resources may remain. Inspect Helm releases and cluster events before retrying."
	default:
		return "Installation complete", "Inference Serving · rhai-models/opt-125m · Ready\nPrivate HTTPS and cluster DNS configured.\nPrediction not tested."
	}
}
