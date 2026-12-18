package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/spf13/cobra"
)

func (a *app) mode() string {
	if a.demo {
		return "demo"
	}
	return "live"
}

func (a *app) liveStatus(cmd *cobra.Command) error {
	r := a.reader.Inspect(cmd.Context(), a.context)
	var err error
	if a.format == "json" {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		err = enc.Encode(struct {
			core.Inspection
			Mode        string `json:"mode"`
			Mock        bool   `json:"mock"`
			Schema      int    `json:"schemaVersion"`
			Eligibility string `json:"eligibility"`
		}{r, a.mode(), false, 1, r.Eligibility()})
	} else {
		err = a.output(cmd, inspectionText(r, a.verbose), nil)
	}
	if err != nil {
		return err
	}
	if r.Failed {
		return Exit(1)
	}
	return nil
}

func inspectionText(r core.Inspection, details bool) string {
	var lines []string
	add := func(label, value string) {
		if value != "" {
			lines = append(lines, fmt.Sprintf("%-13s %s", label, displayField(value)))
		}
	}
	add("Context", r.Context)
	add("API server", r.APIServer)
	add("Platform", r.Platform)
	add("OpenShift", r.OpenShift)
	add("Kubernetes", r.Kubernetes)
	if r.CPU != "" {
		add("Linux amd64", fmt.Sprintf("%d Ready · %s CPU · %s memory allocatable", r.ReadyNodes, r.CPU, r.Memory))
	}
	if details {
		add("Cluster ID", r.ClusterID)
		add("ID source", r.IdentitySource)
		for _, check := range r.Checks {
			add("Passed", check)
		}
	}
	lines = append(lines, "", "Fresh RHAI Inference install · "+r.Eligibility())
	for _, b := range r.Blockers {
		if details {
			add("Reason", b.Reason)
		}
		lines = append(lines, displayField(b.Message), displayField(b.NextAction))
	}
	return strings.Join(lines, "\n")
}
