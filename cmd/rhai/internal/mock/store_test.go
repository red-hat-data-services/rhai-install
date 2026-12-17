package mock

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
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
	upgrade, err := store.Plan(saved, core.Request{Operation: "upgrade", Release: LatestPatch})
	if err != nil {
		t.Fatal(err)
	}
	patched, err := store.Apply(saved.Context, upgrade, upgrade.Digest, "interactive")
	if err != nil || patched.Cluster.Installation.ID != "serving-a" {
		t.Fatalf("upgrade did not preserve the existing installation ID: %+v %v", patched, err)
	}
	var problem *core.Problem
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
	if source, target := ProductVersions(payload); source != GA || target != LatestPatch {
		t.Fatalf("unexpected managed patch %s to %s", source, target)
	}
}

func TestProviderRollbackRequiresExclusiveReviewedCreation(t *testing.T) {
	c, err := fixture("demo-openshell")
	if err != nil {
		t.Fatal(err)
	}
	req := core.Request{Operation: "upgrade", Release: GA, Enable: []string{"agent-ops"}, Provision: "allow-install", Pause: true}
	plan, err := Build(c, req)
	if err != nil {
		t.Fatal(err)
	}
	applied := Cluster{State: core.State{Run: &core.Run{Plan: plan}, Provider: "external"}}
	if RollbackRemovesAgentSandbox(applied.State) {
		t.Fatal("rollback must respect an ownership change")
	}
	applied.Provider = "installer"
	for i := range plan.Payload.Dependencies {
		plan.Payload.Dependencies[i].RemoveOnRollback = false
	}
	applied.Run.Plan = newPlan(plan.Payload)
	if RollbackRemovesAgentSandbox(applied.State) {
		t.Fatal("a journal without reviewed cleanup must retain the provider")
	}

	// The restored selection also needs the missing provider.
	c.Installation = &core.Installation{ID: DefaultInstallationID, Release: GA, Manager: "direct", Bundles: []string{"agent-sandboxing"}}
	plan, err = Build(c, req)
	if err != nil {
		t.Fatal(err)
	}
	applied.Run.Plan = plan
	if RollbackRemovesAgentSandbox(applied.State) {
		t.Fatal("rollback would leave a restored bundle without its provider")
	}
}

func TestOpenShellComponentChangeRequiresReview(t *testing.T) {
	c, err := fixture("demo-openshell-reuse")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := Build(c, core.Request{Operation: "upgrade", Release: GA, Enable: []string{"agent-ops"}})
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
		var problem *core.Problem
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
	plan, err := store.Plan(c, core.Request{Operation: "install", Release: GA, Bundles: []string{"model-serving"}})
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
	plan, err := Build(c, core.Request{Operation: "upgrade", Release: GA, Deployer: "argocd", Enable: []string{"agent-ops"}, Provision: "allow-install"})
	if err != nil {
		t.Fatal(err)
	}
	for i := range plan.Payload.Dependencies {
		plan.Payload.Dependencies[i].Access = nil
	}
	old := newPlan(plan.Payload)
	var problem *core.Problem
	if err := Verify(old, old.Digest); !errors.As(err, &problem) || problem.Reason != "PLAN_STALE" {
		t.Fatalf("legacy provider plan should require a new review: %v", err)
	}
}

// These approvals come from the original demo at 4d2a6117346d. Compare
// against the baseline rather than recomputing both sides with the new types.
func TestBaselinePlanCompatibility(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "state.json")}
	for _, tc := range []struct{ operation, release, digest string }{
		{"install", "3.7.0", "sha256:744276c261388839e677a41d6030e2670ef11e8cea6e7c459a6c3a0046091d79"},
		{"upgrade", "3.7.1", "sha256:0d42d13174310ab70a5354a79d62a746d378edf1706b4752109f08c79272d790"},
	} {
		c, err := store.Get("demo-direct")
		if err != nil {
			t.Fatal(err)
		}
		plan, err := store.Plan(c, core.Request{Operation: tc.operation, Release: tc.release})
		if err != nil {
			t.Fatal(err)
		}
		if plan.Digest != tc.digest {
			t.Fatalf("%s digest %s, baseline %s", tc.operation, plan.Digest, tc.digest)
		}
		if _, err := store.Apply(c.Context, plan, tc.digest, "external"); err != nil {
			t.Fatal(err)
		}
		_, err = store.Plan(c, core.Request{Operation: tc.operation, Release: tc.release})
		var problem *core.Problem
		if !errors.As(err, &problem) || problem.Reason != "PLAN_STALE" {
			t.Fatalf("expected a stale snapshot after %s, got %v", tc.operation, err)
		}
	}

	const digest = "sha256:289857e31e5a507abe813abbb2158061a2a7a177212ff7fcf25fc3154eeae1cd"
	for _, action := range []string{"resume", "commit"} {
		result, err := store.Recover("demo-olm-rollback", "mig-demo-03", action)
		if err != nil {
			t.Fatal(err)
		}
		if run := result.Cluster.Run; run == nil || run.Plan.Digest != digest {
			t.Fatalf("%s changed the interrupted plan: %+v", action, run)
		}
	}
}
