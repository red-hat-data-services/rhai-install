package mock

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyFixtureRecovery(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "state.json")}
	helm, err := fixture("demo-helm")
	if err != nil {
		t.Fatal(err)
	}
	helm.Installation.ID = "serving-a"
	helm.Installation.Release = "0.1.0-demo.1"
	olm, err := fixture("demo-olm-rollback")
	if err != nil {
		t.Fatal(err)
	}
	payload := olm.Run.Plan.Payload
	payload.TargetRelease = "0.1.0-demo.2"
	plan := newPlan(payload)
	olm.Run.Plan = plan
	data, err := json.Marshal(map[string]Cluster{helm.Context: helm, olm.Context: olm})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.Path, data, 0600); err != nil {
		t.Fatal(err)
	}

	saved, err := store.Get(helm.Context)
	if err != nil || saved.Installation.Release != GA {
		t.Fatalf("stored base: %+v %v", saved, err)
	}
	if after, err := os.ReadFile(store.Path); err != nil || !bytes.Equal(after, data) {
		t.Fatal("read changed fixture state")
	}
	upgrade, err := Build(saved, Request{Operation: "upgrade", Release: LatestPatch})
	if err != nil {
		t.Fatal(err)
	}
	patched, err := store.Apply(saved.Context, upgrade, upgrade.Digest, "interactive")
	if err != nil || patched.Cluster.Installation.ID != "serving-a" {
		t.Fatalf("upgrade did not preserve the existing installation ID: %+v %v", patched, err)
	}
	var problem *Problem
	if err := Verify(plan, plan.Digest); !errors.As(err, &problem) || problem.Reason != "PLAN_STALE" {
		t.Fatalf("expected a new review for a saved plan, got %v", err)
	}
	if _, err := store.Recover(olm.Context, olm.Run.ID, "resume"); err != nil {
		t.Fatal(err)
	}
	result, err := store.Recover(olm.Context, olm.Run.ID, "commit")
	if err != nil {
		t.Fatal(err)
	}
	c := result.Cluster
	if c.Installation.Release != GA || len(c.Observed) == 0 || c.Observed[0].Release != GA || c.Run.Plan.Digest != plan.Digest || verifyDigest(c.Run.Plan, plan.Digest) != nil {
		t.Fatalf("recovery changed the journal or used the wrong release: %+v", c)
	}
	payload.SourceManager = "direct"
	payload.SourceRelease = helm.Installation.Release
	if source, target := payload.ProductVersions(); source != GA || target != LatestPatch {
		t.Fatalf("unexpected managed patch %s to %s", source, target)
	}
}

func TestProviderRollbackRequiresExclusiveReviewedCreation(t *testing.T) {
	c, err := fixture("demo-openshell")
	if err != nil {
		t.Fatal(err)
	}
	req := Request{Operation: "upgrade", Release: GA, Enable: []string{"agent-ops"}, Provision: "allow-install", Pause: true}
	plan, err := Build(c, req)
	if err != nil {
		t.Fatal(err)
	}
	applied := Cluster{Run: &Run{Plan: plan}, Provider: "external"}
	if applied.RollbackRemovesAgentSandbox() {
		t.Fatal("rollback must respect an ownership change")
	}
	applied.Provider = "installer"
	for i := range plan.Payload.Dependencies {
		plan.Payload.Dependencies[i].RemoveOnRollback = false
	}
	applied.Run.Plan = newPlan(plan.Payload)
	if applied.RollbackRemovesAgentSandbox() {
		t.Fatal("a journal without reviewed cleanup must retain the provider")
	}

	// The restored selection also needs the missing provider.
	c.Installation = &Installation{DefaultInstallationID, GA, "direct", []string{"agent-sandboxing"}}
	plan, err = Build(c, req)
	if err != nil {
		t.Fatal(err)
	}
	applied.Run.Plan = plan
	if applied.RollbackRemovesAgentSandbox() {
		t.Fatal("rollback would leave a restored bundle without its provider")
	}
}

func TestOpenShellComponentChangeRequiresReview(t *testing.T) {
	c, err := fixture("demo-openshell-reuse")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := Build(c, Request{Operation: "upgrade", Release: GA, Enable: []string{"agent-ops"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(plan, plan.Digest); err != nil {
		t.Fatal(err)
	}
	for _, previous := range []map[string][]string{
		nil,
		{"model-serving": {"kserve"}, "agent-ops": {"openshell", "openshell-companion"}},
	} {
		payload := plan.Payload
		payload.BundleComponents = previous
		old := newPlan(payload)
		var problem *Problem
		if err := Verify(old, old.Digest); !errors.As(err, &problem) || problem.Reason != "PLAN_STALE" {
			t.Fatalf("expected a new review for previous components %v, got %v", previous, err)
		}
	}
}

func TestLegacyServingPlanStillApplies(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "state.json")}
	c, err := store.Get("demo-direct")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := Build(c, Request{Operation: "install", Release: GA, Bundles: []string{"model-serving"}})
	if err != nil {
		t.Fatal(err)
	}
	plan.Payload.BundleComponents = nil
	old := newPlan(plan.Payload)
	if _, err := store.Apply(c.Context, old, old.Digest, "external"); err != nil {
		t.Fatal(err)
	}
}

func TestOldProvisioningPlanRequiresReview(t *testing.T) {
	c, err := fixture("demo-openshell")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := Build(c, Request{Operation: "upgrade", Release: GA, Deployer: "argocd", Enable: []string{"agent-ops"}, Provision: "allow-install"})
	if err != nil {
		t.Fatal(err)
	}
	for i := range plan.Payload.Dependencies {
		plan.Payload.Dependencies[i].Access = nil
	}
	old := newPlan(plan.Payload)
	var problem *Problem
	if err := Verify(old, old.Digest); !errors.As(err, &problem) || problem.Reason != "PLAN_STALE" {
		t.Fatalf("legacy provider plan should require a new review: %v", err)
	}
}
