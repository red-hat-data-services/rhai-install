package core

import (
	"bytes"
	"slices"
	"testing"
)

func TestInferenceResolver(t *testing.T) {
	for _, data := range [][]byte{append(slices.Clone(proposal), '[', ']'), bytes.Replace(proposal, []byte("predictor"), []byte("unknown"), 1), bytes.Replace(proposal, []byte("rhai-inference"), []byte("unbound"), 1)} {
		if _, err := loadProposal(data); err == nil {
			t.Fatal("accepted invalid proposal")
		}
	}
	for name, change := range map[string]func(*inferenceProposal){
		"ambiguous target":   func(d *inferenceProposal) { d.Payload.Targets = append(d.Payload.Targets, d.Payload.Targets[0]) },
		"missing target":     func(d *inferenceProposal) { d.Payload.Targets = nil },
		"unavailable chart":  func(d *inferenceProposal) { d.Components[0].Charts = nil },
		"missing dependency": func(d *inferenceProposal) { d.Components = d.Components[1:] },
		"cycle":              func(d *inferenceProposal) { d.Components[0].Requires = []string{"serving-runtimes"} },
		"conflicting owner":  func(d *inferenceProposal) { d.Components[1].Resources[0].Owner = "kserve" },
		"unknown scope":      func(d *inferenceProposal) { d.Components[0].Resources[0].Scope = "unknown" },
		"missing late pull":  func(d *inferenceProposal) { d.Components[0].Images = d.Components[0].Images[:2] },
		"unpinned image":     func(d *inferenceProposal) { d.Components[1].Images[0].Source = "latest" },
	} {
		t.Run(name, func(t *testing.T) {
			d, err := loadProposal(proposal)
			if err != nil {
				t.Fatal(err)
			}
			change(&d)
			if p, err := d.resolve("OpenShift"); err == nil || p != nil {
				t.Fatal("accepted invalid inputs")
			}
		})
	}
	common := proposalChart{Slot: "common"}
	override := proposalChart{Platform: "OpenShift", Slot: "override"}
	charts := []proposalChart{common, override}
	for platform, want := range map[string]string{"Kubernetes": "common", "OpenShift": "override"} {
		if got, err := selectChart(charts, platform); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	for _, bad := range [][]proposalChart{{common, override, override}, {common, {Platform: "OpenShift"}}, {common, common}} {
		if _, err := selectChart(bad, "OpenShift"); err == nil {
			t.Fatal("invalid override or ambiguous fallback accepted")
		}
	}
}

func TestInferenceReviewIdentity(t *testing.T) {
	r := Inspection{ClusterID: "a", Platform: "Kubernetes", Kubernetes: "v1.36.1", ReadyNodes: 1, ServedAPIs: map[string][]string{"cert-manager.io/v1": {"certificates", "issuers"}}}
	p := PreviewInference(r)
	if p == nil || p.ReviewDigest == "" || p.Executable || len(p.Steps) != 4 || len(p.Steps[1].Images) != 4 || p.Steps[2].Images[0].Phase != "model-start" {
		t.Fatal(p)
	}
	r.Context = "alias"
	slices.Reverse(r.ServedAPIs["cert-manager.io/v1"])
	if PreviewInference(r).ReviewDigest != p.ReviewDigest {
		t.Fatal("alias or discovery order changed digest")
	}
	for _, change := range []func(*Inspection){
		func(v *Inspection) { v.ClusterID = "b" }, func(v *Inspection) { v.Kubernetes = "v1.36.2" }, func(v *Inspection) { v.ReadyNodes = 2 }, func(v *Inspection) { v.ServedAPIs = nil },
	} {
		changed := r
		change(&changed)
		if PreviewInference(changed).ReviewDigest == p.ReviewDigest {
			t.Fatal("stale digest")
		}
	}
	p.Steps[2].ChartSlot = "other"
	if p.fingerprint(r) == p.ReviewDigest {
		t.Fatal("inventory was omitted")
	}
}
