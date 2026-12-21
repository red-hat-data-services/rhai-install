package core

import (
	"slices"
	"strings"
)

const InferenceProduct = "rhai-inference"

// InferencePreview is deliberately separate from Plan. It describes the
// proposed CPU graph, never an approval or a verified release inventory.
type InferencePreview struct {
	Source        string           `json:"proposalSource"`
	Version       string           `json:"productVersion"`
	BundleVersion string           `json:"featureBundleVersion"`
	Predictor     string           `json:"predictor"`
	Deployer      string           `json:"deployer"`
	ReviewDigest  string           `json:"reviewDigest,omitempty"`
	Executable    bool             `json:"executable"`
	Product       string           `json:"product"`
	Bundle        string           `json:"featureBundle"`
	Platform      string           `json:"platform"`
	Endpoint      string           `json:"endpoint"`
	Providers     []APIRequirement `json:"externalProviders"`
	Steps         []PreviewStep    `json:"steps"`
	Pending       []string         `json:"pending"`
}

type APIRequirement struct {
	Name         string   `json:"name"`
	GroupVersion string   `json:"groupVersion"`
	Resources    []string `json:"resources"`
	Missing      []string `json:"missing,omitempty"`
}

type PreviewStep struct {
	Version   string            `json:"version,omitempty"`
	ChartSlot string            `json:"unresolvedChartSlot,omitempty"`
	Resources []PreviewResource `json:"expectedResources,omitempty"`
	Images    []PreviewImage    `json:"sourceImages,omitempty"`
	Name      string            `json:"name"`
	Requires  []string          `json:"requires"`
	Verify    string            `json:"verify"`
}

// InferenceAPIs describes the default external-provider HTTPRoute path
// proposed in #63. It does not require OLM or an application trust bundle.
func InferenceAPIs() []APIRequirement {
	return []APIRequirement{
		{Name: "cert-manager", GroupVersion: "cert-manager.io/v1", Resources: []string{"certificates", "issuers", "clusterissuers"}},
		{Name: "gateway-api", GroupVersion: "gateway.networking.k8s.io/v1", Resources: []string{"gatewayclasses", "gateways", "httproutes"}},
	}
}

// PreviewInference uses only observed facts. Missing APIs are specific to
// this candidate path, not evidence that another binding is unsupported.
func PreviewInference(r Inspection) *InferencePreview {
	if r.Failed || r.ClusterID == "" || r.Installation != nil || len(r.Records) != 0 || r.Eligibility() == "blocked" {
		return nil
	}
	d, err := loadProposal(proposal)
	if err != nil {
		return nil
	}
	p, err := d.resolve(r.Platform)
	if err != nil {
		return nil
	}
	if r.Platform == "OpenShift" && !strings.HasPrefix(r.OpenShift, "4.22.") {
		p.Pending = append(p.Pending, "Select an OpenShift 4.22 target for this pilot.")
	}
	if r.Platform == "Kubernetes" {
		p.Pending = append(p.Pending, "Confirm the pinned Kind environment independently of the server version.")
	}
	for i, dep := range p.Providers {
		found, observed := r.ServedAPIs[dep.GroupVersion]
		if !observed {
			p.Pending = append(p.Pending, "Check API discovery for "+dep.Name+".")
			continue
		}
		for _, resource := range dep.Resources {
			if !slices.Contains(found, resource) {
				p.Providers[i].Missing = append(p.Providers[i].Missing, resource)
			}
		}
		if len(p.Providers[i].Missing) > 0 {
			p.Pending = append(p.Pending, "Ask the administrator to verify "+dep.GroupVersion+" for "+strings.Join(p.Providers[i].Missing, ", ")+".")
		}
	}
	p.Pending = append(p.Pending,
		"Verify provider ownership, readiness, permissions and endpoint configuration.",
		"Match the exact target to a signed release with pinned chart and image digests.")
	p.ReviewDigest = p.fingerprint(r)
	return p
}
