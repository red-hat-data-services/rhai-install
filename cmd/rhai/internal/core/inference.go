package core

import (
	"slices"
	"strings"
)

const InferenceProduct = "rhai-inference"

const InferenceBundleID = "inference-serving"
const InferenceBundleLabel = "Inference Serving"

// InferenceCatalog reads the same CPU proposal as the installation review.
// It makes no support or platform qualification claims.
func InferenceCatalog() (string, Bundle, error) {
	d, err := loadProposal(proposal)
	if err != nil {
		return "", Bundle{}, err
	}
	return d.Product.Version, Bundle{
		ID: d.FeatureBundle.Name, Label: InferenceBundleLabel, Selection: d.Product.Selection,
		Components: append(d.FeatureBundle.Required, d.Product.Predictor),
	}, nil
}

// A nil choice uses the product default. An explicit empty choice must
// never restore the default or produce a provider-only install.
func ValidateInferenceSelection(choice []string) error {
	version, bundle, err := InferenceCatalog()
	if err != nil {
		return Block("INVALID_PRODUCT", "Cannot read the Inference catalog.", "Check the product inputs.")
	}
	for _, id := range choice {
		if id != bundle.ID {
			return Block("FEATURE_BUNDLE_UNAVAILABLE", "Only Inference Serving is available in this prototype.", "Use --enable "+bundle.ID+".")
		}
	}
	req := Request{Operation: "install", Release: version, Bundles: choice}
	ids, err := req.RequestedBundles(nil, []Bundle{bundle})
	if err != nil {
		return err
	}
	if !slices.Equal(ids, []string{bundle.ID}) {
		return Block("FEATURE_BUNDLE_EMPTY", "Select at least one feature bundle.", "Select Inference Serving to continue.")
	}
	return nil
}

type ProviderCheck struct {
	ClassName string `json:"className,omitempty"`
	State     string `json:"state"`
	Version   string `json:"version,omitempty"`
	Action    string `json:"nextAction"`
}

// InferencePreview is deliberately separate from Plan. It describes the
// proposed CPU graph, never an approval or a verified release inventory.
type InferencePreview struct {
	CertManager        ProviderCheck    `json:"certManager"`
	Gateway            ProviderCheck    `json:"gateway"`
	ManagedCertManager bool             `json:"proposedManagedCertManager,omitempty"`
	Source             string           `json:"proposalSource"`
	Version            string           `json:"productVersion"`
	BundleVersion      string           `json:"featureBundleVersion"`
	Predictor          string           `json:"predictor"`
	Deployer           string           `json:"deployer"`
	ReviewDigest       string           `json:"reviewDigest,omitempty"`
	Executable         bool             `json:"executable"`
	Product            string           `json:"product"`
	Bundle             string           `json:"featureBundle"`
	Platform           string           `json:"platform"`
	Endpoint           string           `json:"endpoint"`
	Providers          []APIRequirement `json:"externalProviders"`
	Steps              []PreviewStep    `json:"steps"`
	Pending            []string         `json:"pending"`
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

func providerResources() []PreviewResource {
	resources := []PreviewResource{{Kind: "CustomResourceDefinition", Scope: "cluster", Owner: "cert-manager prerequisites", Permissions: "get, create, patch"}}
	for _, kind := range []string{"ClusterRole", "ClusterRoleBinding", "ValidatingWebhookConfiguration", "MutatingWebhookConfiguration"} {
		resources = append(resources, PreviewResource{Kind: kind, Scope: "cluster", Owner: "cert-manager", Permissions: "get, create, patch"})
	}
	for _, kind := range []string{"Deployment", "Service", "ServiceAccount", "Role", "RoleBinding"} {
		resources = append(resources, PreviewResource{Kind: kind, Scope: "namespace", Owner: "cert-manager", Permissions: "get, create, patch"})
	}
	return resources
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
	found, observed := r.ServedAPIs["cert-manager.io/v1"]
	managed := observed && len(found) == 0 && r.CertManager.State == "missing"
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
	p.CertManager, p.Gateway = r.CertManager, r.Gateway
	if managed {
		p.ManagedCertManager = true
		p.Providers = slices.DeleteFunc(p.Providers, func(dep APIRequirement) bool { return dep.Name == "cert-manager" })
		p.CertManager.Action = "Verify the shared cert-manager chart, CRDs, owners, consumers, permissions and issuer binding. Include the shared provider in the installation approval."
		p.Steps = append([]PreviewStep{{Name: "cert-manager", ChartSlot: "providers/cert-manager",
			Resources: providerResources(), Requires: []string{"provider preflight"}, Verify: "Check CRDs, controller, CA injector and webhook before serving prerequisites."}}, p.Steps...)
	}
	for i := range p.Steps {
		step := &p.Steps[i]
		if step.Name != "serving prerequisites" {
			continue
		}
		var kinds []string
		if managed {
			kinds = append(kinds, "Issuer", "Certificate")
		}
		if p.Gateway.State == "accepted class only" {
			kinds = append(kinds, "Gateway")
			step.Verify = "Check namespace, CRDs, issuer, GatewayClass, DNS, listener credentials and route access before creating the namespaced Gateway."
		}
		for _, kind := range kinds {
			step.Resources = append(step.Resources, PreviewResource{Kind: kind, Scope: "namespace", Owner: step.Name, Permissions: "get, create, patch"})
		}
	}
	for _, check := range []ProviderCheck{p.CertManager, p.Gateway} {
		if check.Action != "" {
			p.Pending = append(p.Pending, check.Action)
		}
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
