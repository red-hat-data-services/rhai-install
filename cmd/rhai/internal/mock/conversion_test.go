package mock

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestConversionQualification(t *testing.T) {
	for _, tc := range []struct {
		context string
		request Request
		reason  string
	}{
		{"demo-olm-earlier", Request{Operation: "convert", Release: GA}, "OLM_UPGRADE_REQUIRED"},
		{"demo-olm-drift", Request{Operation: "convert", Release: GA}, "CONVERSION_UNQUALIFIED"},
		{"demo-olm", Request{Operation: "convert"}, "TARGET_RELEASE_REQUIRED"},
		{"demo-olm", Request{Operation: "convert", Release: LatestPatch}, "TRANSITION_PATH_UNAVAILABLE"},
		{"demo-olm", Request{Operation: "upgrade", Release: GA}, "CONVERSION_REQUIRED"},
		{"demo-olm", Request{Operation: "convert", Release: GA, Bundles: []string{}}, "CONVERSION_WORKLOAD_CHANGE"},
		{"demo-return-expired", Request{Operation: "return"}, "RETURN_UNAVAILABLE"},
		{"demo-helm", Request{Operation: "return"}, "RETURN_UNAVAILABLE"},
	} {
		c, err := fixture(tc.context)
		if err != nil {
			t.Fatal(err)
		}
		_, err = Build(c, tc.request)
		if p, ok := err.(*Problem); !ok || p.Reason != tc.reason {
			t.Fatalf("%s %+v: wanted %s, got %v", tc.context, tc.request, tc.reason, err)
		}
	}
	c, _ := fixture("demo-olm")
	c.Installation.Release = LatestPatch
	if c.conversionBlocker() == nil {
		t.Fatal("accepted an unqualified same-minor source")
	}
	c.Installation.Release = GA
	plan, err := Build(c, Request{Operation: "convert", Release: GA, Deployer: "argocd"})
	if err != nil {
		t.Fatal(err)
	}
	legacy := plan.Payload
	legacy.SourceRelease, legacy.Operation, legacy.Conversion = MigrationSource, "upgrade", nil
	old := newPlan(legacy)
	if Verify(old, old.Digest) == nil {
		t.Fatal("accepted combined upgrade and handoff for rendering")
	}
}

func TestReturnRechecksSupport(t *testing.T) {
	const context = "demo-olm"
	for _, pause := range []bool{false, true} {
		store := Store{Path: filepath.Join(t.TempDir(), "state.json")}
		c, err := store.Get(context)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := Build(c, Request{Operation: "convert", Release: GA})
		if err != nil {
			t.Fatal(err)
		}
		after, err := store.Apply(context, plan, plan.Digest, "interactive")
		if err != nil {
			t.Fatal(err)
		}
		reverse, err := Build(after.Cluster, Request{Operation: "return", Pause: pause})
		if err != nil {
			t.Fatal(err)
		}
		if pause {
			after, err = store.Apply(context, reverse, reverse.Digest, "interactive")
			if err != nil {
				t.Fatal(err)
			}
		}
		_, err = store.change(context, func(c *Cluster) (bool, error) { c.FixtureDate = supportEnd; return true, nil })
		if err != nil {
			t.Fatal(err)
		}
		if pause {
			id := after.Cluster.Run.ID
			if _, err = store.Recover(context, id, "commit"); err == nil {
				t.Fatal("committed expired return")
			}
			if _, err = store.Recover(context, id, "rollback"); err != nil {
				t.Fatal(err)
			}
		} else if _, err = store.Apply(context, reverse, reverse.Digest, "interactive"); err == nil {
			t.Fatal("applied expired return")
		}
		c, err = store.Get(context)
		if err != nil || c.Installation.Manager != "direct" || slices.Contains(c.Capabilities().Actions, "return") {
			t.Fatalf("unexpected state after expiry: %+v %v", c, err)
		}
	}
}
