package cli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"k8s.io/apimachinery/pkg/api/resource"
)

func (a *app) mode() string {
	if a.demo {
		return "demo"
	}
	return "live"
}

func (a *app) inspectLive(cmd *cobra.Command) core.Inspection {
	var progress discoveryProgress
	stop := func() {}
	if stderr, ok := cmd.ErrOrStderr().(*os.File); ok && a.terminal && a.format == "text" && term.IsTerminal(int(stderr.Fd())) && os.Getenv("TERM") != "dumb" {
		stop = progress.animate(stderr)
	}
	defer stop()
	return a.reader.Inspect(cmd.Context(), a.context, progress.update)
}

func (a *app) liveStatus(cmd *cobra.Command) error {
	r := a.inspectLive(cmd)
	var err error
	if a.format == "json" {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		err = enc.Encode(struct {
			core.Inspection
			Mode        string                   `json:"mode"`
			Mock        bool                     `json:"mock"`
			Schema      int                      `json:"schemaVersion"`
			Eligibility string                   `json:"eligibility"`
			Readiness   *core.InferenceReadiness `json:"readiness,omitempty"`
		}{r, a.mode(), false, 1, r.Eligibility(), core.PreviewInference(r).Readiness()})
	} else {
		text := inspectionText(r, a.verbose)
		if p := core.PreviewInference(r); p != nil && r.ServedAPIs != nil && !a.verbose {
			text += "\n\nInstallation readiness · " + core.InferenceBundleLabel + " (required) · preview only\n" + prerequisites(p, 60, false, false)
			text += "\nNext          " + displayField(p.Readiness().NextAction)
			if displayField(r.Context) == r.Context && r.Context != "" {
				text += "\nReview        rhai install --context " + shellArgument(r.Context) + " --dry-run"
				if review := referenceReviewCommand(r); review != "" {
					text += "\nTest cluster  " + review
				}
			}
		}
		if a.verbose && core.PreviewInference(r) != nil {
			if _, guide := gatewayGuide(r); guide != "" {
				text += "\n\nGatewayClass guidance\n" + guide
			}
		}
		if !a.verbose && r.Context != "" {
			text += "\n\nDetails       rhai status --verbose"
			if a.context != "" {
				if displayField(a.context) == a.context {
					text += " --context " + shellArgument(a.context)
				} else {
					text += " --context NAME"
				}
			}
		}
		err = a.output(cmd, text, nil)
	}
	if err != nil {
		return err
	}
	if r.Failed {
		return Exit(1)
	}
	return nil
}

func targetNames(t core.Target) (string, string) {
	cluster := t.Cluster
	if u, err := url.Parse(t.Server); err == nil && strings.HasPrefix(u.Hostname(), "api.") {
		cluster, _, _ = strings.Cut(strings.TrimPrefix(u.Hostname(), "api."), ".")
	}
	if cluster == "" {
		cluster = t.Name
	}
	// oc commonly qualifies the user reference with the cluster key.
	user := t.User
	if t.Cluster != "" {
		user = strings.TrimSuffix(user, "/"+t.Cluster)
	}
	return displayField(cluster), displayField(user)
}

func targetLabel(r core.Inspection) string {
	t := r.LocalTarget
	if t.Cluster == "" {
		return displayField(r.Context)
	}
	cluster, user := targetNames(t)
	label := cluster + " · " + displayField(t.Namespace)
	if user != "" {
		label += " / " + user
	}
	return label
}

func memoryLabel(raw string) string {
	q, err := resource.ParseQuantity(raw)
	if err != nil {
		return raw
	}
	gib := q.AsApproximateFloat64() / (1 << 30)
	if gib >= 1 {
		return strings.TrimSuffix(fmt.Sprintf("%.1f", gib), ".0") + " GiB"
	}
	return raw
}

func inspectionText(r core.Inspection, details bool) string {
	lines := []string{"Cluster overview"}
	if label := targetLabel(r); label != "" {
		lines = append(lines, fmt.Sprintf("%-13s %s", "Target", label))
	}
	lines = append(lines, inspectionBody(r, false))
	if details {
		lines = append(lines, "", inspectionDetails(r))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

type statusLines []string

func (lines *statusLines) field(label, value string) {
	if value != "" {
		*lines = append(*lines, fmt.Sprintf("%-13s %s", label, displayField(value)))
	}
}

// Helm and installer records can exist without a matched OLM installation.
func hasInstallationRecords(r core.Inspection) bool {
	return r.Installation != nil || slices.ContainsFunc(r.Blockers, func(b *core.Problem) bool {
		return b.Reason == "EXISTING_INSTALLATION"
	})
}

func identifiedInstallation(r core.Inspection) bool {
	return r.Installation != nil && r.Installation.Product != "" && r.Installation.Manager != ""
}

func installationSummary(r core.Inspection, compact bool) statusLines {
	inst := r.Installation
	if !hasInstallationRecords(r) {
		return statusLines{"No installation detected"}
	}
	if !identifiedInstallation(r) {
		if r.ReferenceModel != "" {
			var lines statusLines
			source := "External Helm records · no CLI receipt"
			if r.ReferenceReceipt {
				source = "Helm · CLI reference receipt found"
			}
			lines.field("Source", source)
			lines.field("Test model", "rhai-models/opt-125m · "+r.ReferenceModel)
			lines.field("Prediction", "Not checked by this CLI")
			lines.field("Fresh install", "Blocked · existing Helm records")
			return lines
		}
		return statusLines{"Ownership verification required"}
	}
	status := installationStatus(inst)
	product := strings.TrimSpace(inst.Product + " " + inst.OperatorVersion)
	var lines statusLines
	if compact {
		lines.field("Installation", product+" · "+inst.Manager+" · "+status)
		return lines
	}
	lines = append(lines, "Existing installation")
	lines.field("Product", product)
	lines.field("Managed by", inst.Manager)
	lines.field("Status", status)
	return lines
}

func installationStatus(inst *core.ObservedInstallation) string {
	switch inst.Readiness {
	case "Ready":
		return "Ready"
	case "Not ready":
		return "Needs attention"
	default:
		return "Not verified"
	}
}

func nodeCount(n int) string {
	if n == 1 {
		return "1 node"
	}
	return fmt.Sprintf("%d nodes", n)
}

// The overview describes the observed cluster. A healthy installation can
// still block a fresh install, so eligibility belongs in the detailed checks.
func inspectionBody(r core.Inspection, compact bool) string {
	var lines statusLines
	section := func() {
		if !compact && len(lines) > 0 {
			lines = append(lines, "")
		}
	}
	if r.Failed && len(r.Blockers) > 0 {
		failure := r.Blockers[len(r.Blockers)-1]
		lines = append(lines, displayField(failure.Message), displayField(failure.NextAction))
		section()
	}
	platform := r.OpenShift
	if r.Platform == "Kubernetes" {
		platform = r.Kubernetes
	}
	if r.PlatformStatus != "" {
		platform += " · " + r.PlatformStatus
		if r.PlatformStatus == "Available" && r.HasWarnings() {
			platform += " with warnings"
		}
	}
	lines.field(r.Platform, platform)
	if r.Platform != "Kubernetes" {
		lines.field("Kubernetes", r.Kubernetes)
	}
	if r.Workers > 0 {
		lines.field("Workers", fmt.Sprintf("%d/%d Ready", r.ReadyWorkers, r.Workers))
	} else if r.TotalNodes > 0 {
		lines.field("Nodes", fmt.Sprintf("%d/%d Ready", r.TotalReadyNodes, r.TotalNodes))
	}
	if r.CPU != "" {
		capacity := r.CPU + " CPU · " + memoryLabel(r.Memory)
		if r.TotalNodes != r.Workers || r.ReadyNodes != r.Workers {
			capacity += " · " + nodeCount(r.ReadyNodes)
		}
		lines.field("Allocatable", capacity)
	}
	if !r.Failed {
		for _, b := range r.Blockers {
			if b.Reason == "CLUSTER_UPDATING" || b.Reason == "NO_CPU_NODES" {
				lines = append(lines, displayField(b.Message))
			}
		}
		section()
		lines = append(lines, installationSummary(r, compact)...)
	}
	if warnings := clusterWarnings(r); len(warnings) > 0 {
		section()
		summary := warnings[0].title
		if len(warnings) > 1 {
			summary += fmt.Sprintf(" (+%d more)", len(warnings)-1)
		}
		if compact {
			lines = append(lines, "Warning · "+summary)
		} else {
			lines.field("Warning", summary)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// Keep the full diagnostic report available for verbose CLI output.
func inspectionDetails(r core.Inspection) string {
	var lines statusLines
	if inst := r.Installation; inst != nil && !r.Failed {
		lines.field("DSC phase", inst.DSCPhase)
		lines.field("DSCI phase", inst.DSCIPhase)
		lines.field("Operator", inst.OperatorPhase)
	}
	if !r.Failed {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines.field("Fresh install", eligibilityLabel(r))
	}
	preview := core.PreviewInference(r)
	if preview != nil {
		if preview.Gateway.State != "" {
			lines.field("Gateway", preview.Gateway.State)
			lines = append(lines, displayField(preview.Gateway.Action))
		}
		if preview.ManagedCertManager {
			lines.field("cert-manager", "Missing · included in the proposed installation")
		} else if preview.CertManager.State != "" {
			lines.field("cert-manager", preview.CertManager.State)
			lines = append(lines, displayField(preview.CertManager.Action))
		}
		lines = append(lines, "", "Release verification")
	}
	conflict := false
	for _, b := range r.Blockers {
		if b.Reason != "EXISTING_INSTALLATION" {
			continue
		}
		if !conflict {
			if identifiedInstallation(r) {
				lines = append(lines, "Existing installation detected.")
			} else {
				lines = append(lines, "Verify ownership of the detected records.")
			}
			lines.field("Reason", b.Reason)
			conflict = true
		}
		lines.field("Evidence", b.Message)
	}
	for _, b := range r.Blockers {
		if b.Reason == "EXISTING_INSTALLATION" {
			continue
		}
		lines.field("Reason", b.Reason)
		if preview != nil && b.Reason == "REQUIREMENTS_PENDING" {
			lines = append(lines, "Signed charts and target qualification are pending.", "You can review the proposal. Refreshing only repeats cluster checks.")
		} else if !r.Failed {
			lines = append(lines, displayField(b.Message), displayField(b.NextAction))
		}
	}
	if r.HasWarnings() {
		warnings := clusterWarnings(r)
		lines = append(lines, "", fmt.Sprintf("Cluster warnings (%d)", len(warnings)))
		for _, w := range warnings {
			lines = append(lines, "", w.text(false), "", "Technical details", w.text(true))
			if w.command != "" {
				lines = append(lines, w.command)
			}
		}
	}
	lines = append(lines, "", "Target details")
	lines = append(lines, targetDetails(r)...)
	for _, check := range r.Checks {
		lines.field("Passed", check)
	}
	return strings.Join(lines, "\n")
}

func targetDetails(r core.Inspection) statusLines {
	var lines statusLines
	lines.field("API server", r.APIServer)
	lines.field("Cluster ID", r.ClusterID)
	lines.field("ID source", r.IdentitySource)
	lines.field("Context", r.Context)
	if r.CPU != "" {
		lines = append(lines, fmt.Sprintf("Allocatable totals cover %s (Ready, uncordoned Linux amd64).", nodeCount(r.ReadyNodes)), "Existing workloads may already use this capacity.")
	}
	return lines
}
