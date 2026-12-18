package live

import (
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// A Subscription and its installed CSV must agree. Stale, missing or
// ambiguous records still block installation, but cannot establish readiness.
type installationEvidence struct {
	dsc, dsci  []string
	subs, csvs []item
}

func (e installationEvidence) summary() *core.ObservedInstallation {
	if len(e.dsc)+len(e.dsci)+len(e.subs)+len(e.csvs) == 0 {
		return nil
	}
	obs := &core.ObservedInstallation{Readiness: "Unknown"}
	if len(e.dsc) == 1 {
		obs.DSCPhase = e.dsc[0]
	}
	if len(e.dsci) == 1 {
		obs.DSCIPhase = e.dsci[0]
	}
	if len(e.subs) != 1 || len(e.csvs) != 1 {
		return obs
	}
	sub, csv := e.subs[0], e.csvs[0]
	if sub.Metadata.Namespace == "" || sub.Metadata.Namespace != csv.Metadata.Namespace || sub.Status.InstalledCSV != csv.Metadata.Name || !strings.HasPrefix(csv.Metadata.Name, sub.Spec.Name+".") {
		return obs
	}
	obs.Manager = "OLM"
	obs.OperatorNamespace = sub.Metadata.Namespace
	obs.Product = "OpenShift AI"
	if sub.Spec.Name == "opendatahub-operator" {
		obs.Product = "Open Data Hub"
	}
	obs.OperatorVersion = csv.Spec.Version
	obs.OperatorPhase = csv.Status.Phase
	if obs.DSCPhase != "" && obs.DSCIPhase != "" && obs.OperatorPhase != "" {
		obs.Readiness = "Not ready"
		if obs.DSCPhase == "Ready" && obs.DSCIPhase == "Ready" && obs.OperatorPhase == "Succeeded" {
			obs.Readiness = "Ready"
		}
	}
	return obs
}
