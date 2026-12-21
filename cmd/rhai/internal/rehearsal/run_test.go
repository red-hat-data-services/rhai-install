package rehearsal

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofrs/flock"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func TestApprovalAndRecovery(t *testing.T) {
	ctx := t.Context()
	r := core.Inspection{Context: "demo-ocp", ClusterID: "fixture-demo-ocp", IdentitySource: "synthetic", OpenShift: "4.22.1", Platform: "OpenShift", Gateway: core.ProviderCheck{State: "accepted class only"}, CertManager: core.ProviderCheck{State: "missing"}, ServedAPIs: map[string][]string{"cert-manager.io/v1": {}}}
	inspect := func() core.Inspection { return r }
	path := filepath.Join(t.TempDir(), "journal.json")
	plan, err := Resolve(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"", "stale", core.PreviewInference(r).ReviewDigest} {
		if _, err := Execute(ctx, path, inspect, invalid, ""); err == nil {
			t.Fatal("accepted invalid approval")
		}
	}
	r.ReadyNodes++
	if _, err := Execute(ctx, path, inspect, plan.Digest, ""); err == nil {
		t.Fatal("accepted changed observations")
	}
	r.ReadyNodes--
	lock := flock.New(path + ".lock")
	if err := lock.Lock(); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(ctx, path, inspect, plan.Digest, ""); err == nil {
		t.Fatal("ignored lock")
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("journal created before approval")
	}
	run, err := execute(ctx, path, inspect, plan.Digest, "", func(string) observation { return observation{} })
	if err == nil || run.Phase != "checking prediction" || len(run.Releases) != 5 {
		t.Fatal(run, err)
	}
	if _, err := Execute(ctx, path, inspect, plan.Digest, ""); err == nil {
		t.Fatal("replaced interrupted run")
	}
	if _, err := Execute(ctx, path, inspect, "", "wrong"); err == nil {
		t.Fatal("wrong run resumed")
	}
	run, err = Execute(ctx, path, inspect, "", run.ID)
	if err != nil || run.Phase != "committed" || len(run.Releases) != 5 {
		t.Fatal(run, err)
	}
	for _, change := range []func(*observation){func(o *observation) { o.Image = "other" }, func(o *observation) { o.Response = `{"choices":[{"text":"wrong"}]}` }} {
		_, err := execute(ctx, path, inspect, "", run.ID, func(phase string) observation {
			o := fixtureObservation(phase)
			change(&o)
			return o
		})
		if err == nil {
			t.Fatal("accepted bad evidence")
		}
	}
	run, err = Execute(ctx, path, inspect, "", run.ID)
	if err != nil || run.Phase != "verified" {
		t.Fatal(run, err)
	}
	r.IdentitySource = "OpenShift"
	if _, err := Resolve(ctx, r); err == nil {
		t.Fatal("accepted live observations")
	}
}
