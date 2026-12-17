package mock

import (
	"errors"
	"slices"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func TestReleaseCompositions(t *testing.T) {
	if got := Releases(); !slices.Equal(got, []string{"3.7.1", "3.7.0", "3.7.0-ea.1"}) {
		t.Fatalf("unexpected installable releases: %v", got)
	}
	c, err := fixture("demo-direct")
	if err != nil {
		t.Fatal(err)
	}
	for _, release := range Releases() {
		bundles, err := Catalog(release)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]int{LatestPatch: 18, GA: 18, EarlyAccess: 16}
		if len(bundles) != want[release] {
			t.Fatalf("unexpected %s catalog size %d", release, len(bundles))
		}
		ids := []string{}
		for _, b := range bundles {
			if slices.Contains(ids, b.ID) || len(b.Components) == 0 || b.SupportLevel == "" {
				t.Fatalf("invalid bundle %+v", b)
			}
			if (b.ID == "agent-sandboxing" || b.ID == "agent-ops") && (release == EarlyAccess || b.SupportLevel != "GA" || b.Selection != "optional") {
				t.Fatalf("unexpected OpenShell policy %+v", b)
			}
			ids = append(ids, b.ID)
		}
		plan, err := Build(c, core.Request{Operation: "install", Release: release, Bundles: ids, Provision: "allow-install"})
		if err != nil {
			t.Fatal(err)
		}
		images, err := (Store{}).Images(release, "mirror.invalid", ids, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range bundles {
			if !slices.Contains(plan.Payload.Effective, b.ID) {
				t.Fatalf("plan omits %s", b.ID)
			}
			for _, name := range b.Components {
				if !slices.ContainsFunc(images, func(i core.Image) bool { return i.Component == name }) {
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
	req := core.Request{Operation: "install", Release: GA}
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
	req = core.Request{Operation: "install", Release: EarlyAccess, Enable: []string{"agent-ops"}}
	if _, err = Build(c, req); err == nil {
		t.Fatal("early access accepted a bundle from another release")
	}
}

func TestOpenShellConsumersShareOneProvider(t *testing.T) {
	c, err := fixture("demo-openshell")
	if err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][]string{{"agent-ops"}, {"agent-sandboxing"}, {"agent-ops", "agent-sandboxing"}} {
		req := core.Request{Operation: "upgrade", Release: GA, Bundles: ids}
		_, err := Build(c, req)
		var problem *core.Problem
		if !errors.As(err, &problem) || problem.Dependency != AgentSandbox || !slices.Equal(problem.Bundles, ids) {
			t.Fatalf("wrong provider decision for %v: %+v", ids, problem)
		}
		req.Provision = "allow-install"
		plan, err := Build(c, req)
		if err != nil {
			t.Fatal(err)
		}
		p := plan.Payload
		for _, id := range ids {
			if !slices.Equal(p.BundleComponents[id], []string{"openshell"}) {
				t.Fatalf("expected direct OpenShell for %s: %v", id, p.BundleComponents)
			}
		}
		if !slices.Equal(p.Requested, ids) || !slices.Equal(p.Effective, ids) || len(p.Dependencies) != 1 ||
			p.Dependencies[0].ID != AgentSandbox || p.Dependencies[0].Action != "install" {
			t.Fatalf("unexpected adoption plan for %v: %+v", ids, p)
		}
		images, err := (Store{}).Images(GA, "mirror.invalid", ids, false)
		if err != nil {
			t.Fatal(err)
		}
		counts := map[string]int{}
		for _, im := range images {
			counts[im.Component]++
		}
		if counts["openshell-companion"] != 0 {
			t.Fatalf("direct installation included a companion for %v", ids)
		}
		for _, component := range []string{"openshell", "agent-sandbox-operator"} {
			if counts[component] != 1 {
				t.Fatalf("expected a single %s image for %v: %v", component, ids, counts)
			}
		}
	}
}

func TestReleaseTargets(t *testing.T) {
	for _, name := range []string{"demo-olm", "demo-openshell"} {
		c, err := fixture(name)
		if err != nil {
			t.Fatal(err)
		}
		want := MigrationSource
		if name == "demo-olm" {
			want = GA
		}
		if c.Installation.Release != want || !slices.Equal(Targets(c.Installation), []string{GA}) {
			t.Fatalf("unexpected handoff for %s: %+v", name, c.Installation)
		}
		if _, err := Build(c, core.Request{Operation: "upgrade", Release: LatestPatch}); err == nil {
			t.Fatalf("%s skipped the handoff target", name)
		}
	}
	if _, err := (Store{}).Images(LatestPatch, "mirror.invalid", nil, true); err == nil {
		t.Fatal("accepted rollback inventory for an unavailable handoff")
	}
	c, err := fixture("demo-helm")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(Targets(c.Installation), []string{LatestPatch, GA}) {
		t.Fatal("expected a patch and same-release configuration")
	}
	for _, release := range []string{EarlyAccess, MigrationSource, "0.1.0-demo.1", "3.8.0"} {
		if _, err := Build(c, core.Request{Operation: "upgrade", Release: release}); err == nil {
			t.Fatalf("unexpected target %s", release)
		}
	}
}

func TestPatchInventoryOnlyUpdatesKServe(t *testing.T) {
	selection := []string{"model-serving", "optimized-inference", "agent-ops"}
	base, err := (Store{}).Images(GA, "mirror.invalid", selection, false)
	if err != nil {
		t.Fatal(err)
	}
	patch, err := (Store{}).Images(LatestPatch, "mirror.invalid", selection, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(base) != len(patch) {
		t.Fatalf("patch changed the component count from %d to %d", len(base), len(patch))
	}
	var changed []string
	for i, image := range patch {
		if image != base[i] {
			changed = append(changed, image.Component)
		}
	}
	if !slices.Equal(changed, []string{"kserve"}) {
		t.Fatalf("unexpected image changes: %v", changed)
	}
}
