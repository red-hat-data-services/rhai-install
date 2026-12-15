package mock

import (
	"slices"
	"testing"
)

func TestReleaseCompositions(t *testing.T) {
	c, err := fixture("demo-direct")
	if err != nil {
		t.Fatal(err)
	}
	for _, release := range Releases() {
		bundles, err := Catalog(release)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]int{Base: 2, Next: 2, EarlyAccess: 16, OpenShell: 17}
		if len(bundles) != want[release] {
			t.Fatalf("unexpected %s catalog size %d", release, len(bundles))
		}
		ids := []string{}
		for _, b := range bundles {
			if slices.Contains(ids, b.ID) || len(b.Components) == 0 || b.SupportLevel == "" {
				t.Fatalf("invalid bundle %+v", b)
			}
			if b.ID == "agent-sandboxing" && (release != OpenShell || b.SupportLevel != "GA" || b.Selection != "optional") {
				t.Fatalf("unexpected OpenShell policy %+v", b)
			}
			ids = append(ids, b.ID)
		}
		plan, err := Build(c, Request{Operation: "install", Release: release, Bundles: ids, Provision: "allow-install"})
		if err != nil {
			t.Fatal(err)
		}
		images, err := Images(release, "mirror.invalid", ids, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range bundles {
			if !slices.Contains(plan.Payload.Effective, b.ID) {
				t.Fatalf("plan omits %s", b.ID)
			}
			for _, name := range b.Components {
				if !slices.ContainsFunc(images, func(i Image) bool { return i.Component == name }) {
					t.Fatalf("inventory omits %s", name)
				}
			}
		}
	}
}

func TestSelectionRules(t *testing.T) {
	c, err := fixture("demo-direct")
	if err != nil {
		t.Fatal(err)
	}
	req := Request{Operation: "install", Release: OpenShell}
	plan, err := Build(c, req)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(plan.Payload.Requested, []string{"data-science-workspaces", "model-registry-catalog", "model-serving"}) {
		t.Fatalf("unexpected defaults %v", plan.Payload.Requested)
	}
	req.Bundles = []string{}
	plan, err = Build(c, req)
	if err != nil || len(plan.Payload.Effective) != 0 {
		t.Fatalf("empty selection: %v %v", plan, err)
	}
	req.Bundles = []string{"managed-model-access", "optimized-inference"}
	plan, err = Build(c, req)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(plan.Payload.Requested, req.Bundles) || len(plan.Payload.Effective) != 3 || len(plan.Payload.Dependencies) != 1 {
		t.Fatalf("transitive selection or shared provider mismatch: %+v", plan.Payload)
	}
	req.Disable = []string{"model-serving"}
	if _, err = Build(c, req); err == nil {
		t.Fatal("expected a conflict disabling a required bundle")
	}
	req = Request{Operation: "install", Release: Next, Enable: []string{"ai-pipelines"}}
	if _, err = Build(c, req); err == nil {
		t.Fatal("pilot accepted a bundle from another release")
	}
}
