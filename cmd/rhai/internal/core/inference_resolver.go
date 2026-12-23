package core

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
)

// This is a reduced design snapshot, never a release or a trust root.
// Keep source references distinct from qualified executable artifacts.
//
//go:embed inference-proposal.json
var proposal []byte

type inferenceProposal struct {
	Source        string
	Product       struct{ Name, Version, Bundle, Selection, Predictor string }
	FeatureBundle struct {
		Name, Version, Role string
		Required            []string
	}
	Components []proposalComponent
	Payload    struct {
		Platform string
		Targets  []proposalTarget
	}
}
type proposalTarget struct{ Platform, Endpoint string }
type proposalChart struct{ Platform, Slot string }
type proposalComponent struct {
	Name, Version, Verify string
	Requires              []string
	Charts                []proposalChart
	Resources             []PreviewResource
	Images                []PreviewImage
}
type PreviewResource struct {
	Kind        string `json:"kind"`
	Scope       string `json:"scope"`
	Owner       string `json:"owner"`
	Permissions string `json:"permissions"`
}
type PreviewImage struct {
	Name   string `json:"name"`
	Phase  string `json:"phase"`
	Source string `json:"source"`
}

func loadProposal(data []byte) (inferenceProposal, error) {
	var d inferenceProposal
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return d, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return d, fmt.Errorf("expected one proposal")
	}
	b, p := d.FeatureBundle, d.Product
	if d.Source == "" || p.Name != InferenceProduct || p.Version == "" || p.Selection != "default" || p.Bundle != InferenceBundleID || p.Bundle != b.Name || b.Version == "" || b.Role != "predictor" || p.Predictor != "serving-runtimes" || !slices.Equal(b.Required, []string{"kserve"}) || d.Payload.Platform != "linux/amd64" {
		return d, fmt.Errorf("invalid CPU product binding")
	}
	return d, nil
}

// A broken override must never silently fall back to a common chart.
func selectChart(charts []proposalChart, platform string) (string, error) {
	for _, scope := range []string{platform, ""} {
		var selected []string
		for _, c := range charts {
			if c.Platform == scope {
				selected = append(selected, c.Slot)
			}
		}
		if len(selected) == 1 && selected[0] != "" {
			return selected[0], nil
		}
		if len(selected) > 0 {
			break
		}
	}
	return "", fmt.Errorf("missing or ambiguous chart for %s", platform)
}

var sourceImage = regexp.MustCompile(`^registry\.redhat\.io/[a-z0-9./-]+@sha256:[a-f0-9]{64}$`)

func (d inferenceProposal) resolve(platform string) (*InferencePreview, error) {
	p := &InferencePreview{
		Source: d.Source, Product: d.Product.Name, Version: d.Product.Version,
		Bundle: d.FeatureBundle.Name, BundleVersion: d.FeatureBundle.Version,
		Platform: d.Payload.Platform, Providers: InferenceAPIs(), Deployer: "direct", Predictor: d.Product.Predictor,
	}
	var matches int
	for _, t := range d.Payload.Targets {
		if t.Platform == platform {
			matches++
			p.Endpoint = t.Endpoint
		}
	}
	if matches != 1 || p.Endpoint == "" {
		return nil, fmt.Errorf("expected one endpoint for %s", platform)
	}
	components := map[string]proposalComponent{}
	for _, c := range d.Components {
		if _, ok := components[c.Name]; ok || c.Name == "" || c.Version == "" {
			return nil, fmt.Errorf("invalid or duplicate component %q", c.Name)
		}
		components[c.Name] = c
	}
	p.Steps = []PreviewStep{{Name: "serving prerequisites", Requires: []string{"cert-manager", "gateway-api"}, Verify: "Check namespace, serving CRDs, issuer, external Gateway and route access."}}
	seen := map[string]bool{"serving prerequisites": true}
	resources := map[string]bool{}
	images := map[string]string{}
	var visit func(string) error
	visit = func(name string) error {
		if done, ok := seen[name]; ok {
			if !done {
				return fmt.Errorf("cycle at %s", name)
			}
			return nil
		}
		c, ok := components[name]
		if !ok || c.Verify == "" || len(c.Images) == 0 || len(c.Resources) == 0 {
			return fmt.Errorf("incomplete component %q", name)
		}
		seen[name] = false
		for _, dep := range c.Requires {
			if err := visit(dep); err != nil {
				return err
			}
		}
		chart, err := selectChart(c.Charts, platform)
		if err != nil {
			return err
		}
		for _, r := range c.Resources {
			if r.Kind == "" || resources[r.Kind] || (r.Scope != "namespace" && r.Scope != "cluster") || (r.Owner != name && r.Owner != "serving prerequisites") || r.Permissions == "" {
				return fmt.Errorf("invalid resource or conflicting owner for %s", r.Kind)
			}
			resources[r.Kind] = true
		}
		for _, im := range c.Images {
			if im.Name == "" || images[im.Name] != "" || !sourceImage.MatchString(im.Source) || (im.Phase != "install" && im.Phase != "model-start") {
				return fmt.Errorf("invalid source image %q", im.Name)
			}
			images[im.Name] = im.Phase
		}
		p.Steps = append(p.Steps, PreviewStep{Name: name, Version: c.Version, ChartSlot: chart, Requires: c.Requires, Verify: c.Verify, Resources: c.Resources, Images: c.Images})
		seen[name] = true
		return nil
	}
	for _, name := range append(slices.Clone(d.FeatureBundle.Required), p.Predictor) {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	if !slices.Contains(components[p.Predictor].Requires, "kserve") || !slices.Contains(components["kserve"].Requires, "serving prerequisites") {
		return nil, fmt.Errorf("missing CPU serving dependency")
	}
	for name, phase := range map[string]string{
		"vllm-cpu": "model-start", "storage-initializer": "model-start", "kserve-agent": "model-start",
		"kserve-controller": "install", "kube-rbac-proxy": "install",
	} {
		if images[name] != phase {
			return nil, fmt.Errorf("missing %s image %s", phase, name)
		}
	}
	p.Steps = append(p.Steps, PreviewStep{Name: "workload check", Requires: []string{p.Predictor}, Verify: "Regular user verifies opt-125m prediction and running digest before commit. After CLI exit repeat with a new InferenceService."})
	return p, nil
}

// Fingerprint only the review inputs. Context aliases, credentials and
// presentation details are excluded. This value is never an approval.
func (p *InferencePreview) fingerprint(r Inspection) string {
	review := *p
	review.ReviewDigest = ""
	apis := map[string][]string{}
	for _, dep := range p.Providers {
		if found, ok := r.ServedAPIs[dep.GroupVersion]; ok {
			names := slices.Clone(found)
			slices.Sort(names)
			apis[dep.GroupVersion] = slices.Compact(names)
		}
	}
	data, _ := json.Marshal(struct {
		Review                                                            *InferencePreview
		ClusterID, Identity, Platform, Kubernetes, OpenShift, CPU, Memory string
		Nodes                                                             int
		APIs                                                              map[string][]string
	}{&review, r.ClusterID, r.IdentitySource, r.Platform, r.Kubernetes, r.OpenShift, r.CPU, r.Memory, r.ReadyNodes, apis})
	return fmt.Sprintf("sha256:%x", sha256.Sum256(data))
}
