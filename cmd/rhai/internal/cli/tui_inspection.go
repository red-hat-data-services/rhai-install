package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func eligibilityLabel(r core.Inspection) string {
	switch r.Eligibility() {
	case "eligible":
		return "Ready"
	case "blocked":
		return "Blocked"
	default:
		return "Not verified"
	}
}

func installationDetails(inst *core.ObservedInstallation, compact bool) string {
	field := func(label, value string) string {
		if value == "" {
			value = "Not verified"
		}
		return fmt.Sprintf("%-24s %s", label, displayField(value))
	}
	lines := []string{
		displayField(inst.Product) + " · " + installationStatus(inst),
		field("Operator version", inst.OperatorVersion),
		field("Managed by", inst.Manager),
		field("Operator namespace", inst.OperatorNamespace),
	}
	if !compact {
		lines = append(lines, "")
	}
	lines = append(lines, "Control plane health",
		field("Data Science Cluster", inst.DSCPhase),
		field("Cluster initialization", inst.DSCIPhase),
		field("Operator installation", inst.OperatorPhase))
	return strings.Join(lines, "\n")
}

// Render observed names from metadata, never by splitting a diagnostic message.
// Installer and Helm name collisions do not prove that OLM manages those objects.
func installationRecords(r core.Inspection, compact bool) string {
	groups := map[string][]string{}
	for _, rec := range r.Records {
		name := rec.Name
		if rec.Namespace != "" {
			name = rec.Namespace + "/" + name
		}
		groups[rec.Kind] = append(groups[rec.Kind], displayField(name))
	}
	var lines []string
	if !identifiedInstallation(r) {
		lines = append(lines, "Verify who owns these records before installing.")
	}
	for _, group := range []struct{ kind, title string }{
		{"datascienceclusters", "DataScienceCluster"},
		{"dscinitializations", "DSCInitialization"},
		{"OLM Subscription", "Subscription"},
		{"ClusterServiceVersion", "ClusterServiceVersion"},
		{"Helm release metadata", "Helm records · verify ownership"},
		{"Installer record", "Installer records · verify ownership"},
	} {
		names := groups[group.kind]
		if len(names) == 0 {
			continue
		}
		if !compact && len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, group.title)
		slices.Sort(names)
		for _, name := range names {
			lines = append(lines, "  "+name)
		}
	}
	if len(r.Records) == 0 {
		for _, b := range r.Blockers {
			if b.Reason == "EXISTING_INSTALLATION" {
				lines = append(lines, displayField(b.Message))
			}
		}
		if len(lines) == 0 {
			return "No resource names were reported."
		}
	}
	return strings.Join(lines, "\n")
}

func prerequisiteDetails(r core.Inspection) string {
	if p := core.PreviewInference(r); p != nil {
		return inferenceSummary(r, p)
	}
	var lines statusLines
	lines.field("Fresh install", eligibilityLabel(r))
	if hasInstallationRecords(r) {
		if identifiedInstallation(r) {
			lines = append(lines, "Existing installation detected.")
		} else {
			lines = append(lines, "Verify ownership of the detected records.")
		}
	}
	for _, b := range r.Blockers {
		switch b.Reason {
		case "EXISTING_INSTALLATION":
			continue
		case "REQUIREMENTS_PENDING":
			lines = append(lines, "", "Preview limitation", "This build cannot verify all product requirements.")
		default:
			lines = append(lines, "", displayField(b.Message), displayField(b.NextAction))
		}
	}
	if len(r.Checks) > 0 {
		lines = append(lines, "", "Passed checks")
		for _, check := range r.Checks {
			lines = append(lines, "  "+displayField(check))
		}
	}
	return strings.Join(lines, "\n")
}

func clusterDetails(r core.Inspection) string {
	var lines statusLines
	lines.field("OpenShift", r.OpenShift)
	lines.field("Kubernetes", r.Kubernetes)
	if r.TotalNodes > 0 {
		lines.field("Nodes", fmt.Sprintf("%d/%d Ready", r.TotalReadyNodes, r.TotalNodes))
	}
	if r.CPU != "" {
		lines.field("Allocatable", r.CPU+" CPU · "+memoryLabel(r.Memory))
	}
	lines = append(lines, "", "Target details")
	lines = append(lines, targetDetails(r)...)
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func inferenceSummary(r core.Inspection, p *core.InferencePreview) string {
	platform := r.Platform + " " + r.Kubernetes
	if r.Platform == "OpenShift" {
		platform = r.Platform + " " + r.OpenShift
	}
	lines := []string{"✓ Cluster accessible · " + displayField(platform)}
	if r.ReadyNodes > 0 {
		lines = append(lines, "✓ Ready Linux amd64 nodes")
	}
	lines = append(lines, "✓ No known installation conflicts")
	for _, dep := range p.Providers {
		check := p.CertManager
		label := dep.Name
		if dep.Name == "gateway-api" {
			check = p.Gateway
			label = "Gateway"
		}
		state := check.State
		if state == "" {
			state = "readiness unverified"
		}
		marker := "! "
		if strings.Contains(state, "candidate") || strings.Contains(state, "unverified") {
			marker = "? "
		}
		lines = append(lines, marker+label+" · "+state)
	}
	if p.ManagedCertManager {
		lines = append(lines, "+ Install missing cert-manager with Inference")
	}
	return strings.Join(append(lines, "Preview only · installation unavailable."), "\n")
}

func inferenceRemedies(p *core.InferencePreview) string {
	var lines []string
	if p.ManagedCertManager {
		lines = append(lines, "cert-manager · proposed shared installation", "Verify the shared chart, permissions, ownership and issuer before installation.")
	} else {
		lines = append(lines, "cert-manager "+displayField(p.CertManager.Version), p.CertManager.Action)
	}
	lines = append(lines, "", "Gateway", p.Gateway.Action)
	for _, dep := range p.Providers {
		if len(dep.Missing) > 0 {
			lines = append(lines, "", dep.GroupVersion+" missing "+strings.Join(dep.Missing, ", "))
		}
	}
	return strings.Join(append(lines, "", "Release verification", "A signed release for this exact platform with pinned charts and images is still required."), "\n")
}
