package cli

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"k8s.io/apimachinery/pkg/util/validation"
)

// Keep presentation separate from the discovery result and its eligibility rules.
type clusterWarning struct {
	key, title, impact, next string
	details                  statusLines
	command                  string
	blocked                  bool
}

func diagnosticCommand(context, command string) string {
	if context == "" || strings.IndexFunc(context, func(c rune) bool { return !unicode.IsPrint(c) }) >= 0 {
		return ""
	}
	return "oc " + command + " --context " + shellArgument(context)
}

func operatorWarning(context string, w core.OperatorWarning) clusterWarning {
	name := displayField(w.Name)
	f := clusterWarning{
		key:   "operator/" + w.Name,
		title: name + " operator " + displayField(w.State),
		next:  "Ask the cluster administrator to check the " + name + " operator.",
	}
	switch {
	case w.Name == "insights" && w.Reason == "NotAuthorized":
		f.title = "Insights reporting unavailable"
		f.impact = "Insights lacks permission to send diagnostics."
		f.next = "Ask your administrator to check remote support access for the Red Hat account."
	case w.State == "missing":
		f.title = name + " operator missing"
		f.next = "Ask your administrator to verify that the operator is installed."
	case w.State == "unknown":
		f.title = name + " operator health not verified"
		f.next = "Check the operator conditions and refresh status."
	case w.Reason == "NotAuthorized" || w.Reason == "Unauthorized" || w.Reason == "Forbidden":
		f.impact = "The operator was denied access."
		f.next = "Ask your administrator to check the operator's permissions."
	case w.State == "degraded":
		f.impact = "Some operator functions may be impaired."
	case w.State == "unavailable":
		f.impact = "The operator reports that its service is unavailable."
	}
	install := "Installation impact not verified."
	switch w.Requirement {
	case core.OperatorRequired:
		f.blocked = true
		install = "Fresh install blocked. This operator is required."
	case core.OperatorOptional:
		install = "This operator is optional for a fresh install."
	}
	if f.impact != "" {
		f.impact += "\n"
	}
	f.impact += install
	f.details.field("Operator", w.Name)
	f.details.field("State", w.State)
	f.details.field("Reason", w.Reason)
	f.details.field("Requirement", string(w.Requirement))
	if at, err := time.Parse(time.RFC3339, w.LastTransitionTime); err == nil {
		f.details.field("Changed", at.UTC().Format("2006-01-02 15:04 UTC"))
	}
	if len(validation.IsDNS1123Subdomain(w.Name)) == 0 {
		f.command = diagnosticCommand(context, "describe clusteroperator "+w.Name)
	}
	return f
}

func clusterWarnings(r core.Inspection) []clusterWarning {
	var findings []clusterWarning
	merged := false
	for _, w := range r.OperatorWarnings {
		f := operatorWarning(r.Context, w)
		// Only fold an aggregate condition into operators with matching evidence.
		if r.PlatformWarning == "ClusterOperatorNotAvailable" && w.State == "unavailable" ||
			r.PlatformWarning == "ClusterOperatorDegraded" && w.State == "degraded" {
			f.details.field("ClusterVersion", r.PlatformWarning)
			merged = true
		}
		findings = append(findings, f)
	}
	// Show confirmed blockers first, retaining the API order within each group.
	sort.SliceStable(findings, func(i, j int) bool { return findings[i].blocked && !findings[j].blocked })
	if (r.PlatformWarning != "" && !merged) || r.OperatorLookupError != nil {
		f := clusterWarning{
			key: "platform", title: "OpenShift reports a cluster failure",
			impact:  "Installation impact not verified.",
			next:    "Ask your administrator to check the cluster version conditions.",
			command: diagnosticCommand(r.Context, "describe clusterversion version"),
		}
		switch r.PlatformWarning {
		case "ClusterOperatorNotAvailable":
			f.title = "An OpenShift operator is unavailable"
		case "ClusterOperatorDegraded":
			f.title = "An OpenShift operator is degraded"
		}
		f.details.field("ClusterVersion", r.PlatformWarning)
		if p := r.OperatorLookupError; p != nil {
			f.key = "lookup"
			f.impact = "Operator health could not be verified."
			f.next = displayField(p.NextAction)
			f.details.field("Lookup", p.Reason)
			f.details.field("Message", p.Message)
			f.command = diagnosticCommand(r.Context, "get clusteroperators")
			if p.Reason == "ACCESS_DENIED" {
				f.impact = "You do not have permission to list operators."
				f.next = "Ask the cluster administrator for read access to cluster operators."
				f.command = diagnosticCommand(r.Context, "auth can-i list clusteroperators.config.openshift.io")
			}
		}
		findings = append(findings, f)
	}
	return findings
}

func (f clusterWarning) text(technical bool) string {
	if technical {
		return strings.Join(f.details, "\n")
	}
	return fmt.Sprintf("%s\n\nImpact\n%s\n\nRecommended action\n%s", f.title, f.impact, f.next)
}
