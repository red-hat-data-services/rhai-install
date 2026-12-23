package cli

import (
	"fmt"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// Keep presentation independent of the API's stable readiness state names.
func checkLabel(state string) (string, string) {
	switch state {
	case "passed":
		return "✓", "Verified"
	case "proposed":
		return "+", "Proposed"
	case "missing":
		return "!", "Missing"
	case "blocked":
		return "!", "Action required"
	case "failed", "incompatible":
		return "✗", "Failed"
	default:
		return "○", "Pending"
	}
}

func prerequisiteText(c core.ReadinessCheck) (string, string) {
	switch c.Name {
	case "Release":
		return "Release verification", "This build has no verified release for this target."
	case "Permissions":
		return "Installation permissions", "Access checks require a verified installation plan."
	case "Gateway":
		switch c.Detail {
		case "no GatewayClass found":
			return "GatewayClass", "Configure a GatewayClass to expose inference endpoints."
		case "no accepted GatewayClass":
			return "GatewayClass", "Ask the administrator to check controller acceptance."
		case "incomplete APIs":
			return "Gateway API", "Ask the administrator to enable Gateway API v1."
		case "namespaced Gateway":
			return "Gateway", "The proposal includes a Gateway for inference."
		case "endpoint candidate":
			return "Gateway", "Confirm ownership and access before reuse."
		case "multiple candidates":
			return "Gateway", "Choose which existing Gateway to use."
		case "listener not ready":
			return "Gateway", "Ask the owner to check the listener and address."
		case "no programmed Gateway":
			return "Gateway", "Ask the administrator to check Gateway readiness."
		}
	case "cert-manager":
		switch c.State {
		case "proposed":
			return c.Name, "The proposal includes a shared installation."
		case "blocked":
			return c.Name, "Ask the provider owner to resolve the conflict."
		default:
			return c.Name, "Provider readiness and ownership need verification."
		}
	}
	return c.Name, displayField(c.Detail)
}

func prerequisites(p *core.InferencePreview, width int, compact, details bool) string {
	var urgent, rest []core.ReadinessCheck
	for _, c := range p.Readiness().Checks {
		switch c.State {
		case "passed":
			continue
		case "blocked", "missing", "failed", "incompatible":
			urgent = append(urgent, c)
		default:
			rest = append(rest, c)
		}
	}
	var lines []string
	if !details {
		switch len(urgent) {
		case 0:
			lines = append(lines, "This review cannot install. For a disposable OpenShift test cluster, see rhai install --help.")
		case 1:
			lines = append(lines, "1 prerequisite needs administrator action")
		default:
			lines = append(lines, fmt.Sprintf("%d prerequisites need administrator action", len(urgent)))
		}
	}
	for _, c := range append(urgent, rest...) {
		if len(lines) > 0 && (!compact || details) {
			lines = append(lines, "")
		}
		name, description := prerequisiteText(c)
		icon, status := checkLabel(c.State)
		space := max(1, min(64, width-4)-len(name)-len(status)-2)
		lines = append(lines, icon+" "+name+strings.Repeat(" ", space)+status)
		if details {
			if c.Name == "Gateway" || c.Name == "cert-manager" {
				lines = append(lines, "  "+displayField(c.Detail))
			}
			if c.Action != "" {
				lines = append(lines, "  "+displayField(c.Action))
			}
		} else {
			lines = append(lines, "  "+description)
		}
	}
	return strings.Join(lines, "\n")
}

// Only suggest creation when discovery positively established absence.
func gatewayGuide(r core.Inspection) (label, text string) {
	var steps []string
	switch r.Gateway.State {
	case "no GatewayClass found":
		label = "View GatewayClass setup instructions"
		steps = []string{"Ask the cluster administrator to configure a GatewayClass."}
		if r.Platform == "OpenShift" && strings.HasPrefix(r.OpenShift, "4.22.") {
			steps = append(steps, "Use this Ingress Operator controller name", "  openshift.io/gateway-controller/v1", "Creating the class provisions gateway infrastructure.")
		} else {
			steps = append(steps, "Use a controller supported by your platform.")
		}
	case "no accepted GatewayClass":
		label = "Check GatewayClass acceptance"
		steps = []string{"A GatewayClass exists, but none is accepted.", "Ask the administrator to check the existing class and its controller."}
	default:
		return "", ""
	}
	if command := diagnosticCommand(r.Context, "get gatewayclass"); command != "" && r.IdentitySource != "synthetic" {
		steps = append(steps, "", "Check the selected cluster", command)
	}
	steps = append(steps, "", "When ACCEPTED is True, return and refresh checks.")
	return label, strings.Join(steps, "\n")
}
