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
		if err != nil || c.Installation.Manager != "direct" || slices.Contains(c.Capabilities().Actions, "rollback") {
			t.Fatalf("unexpected state after expiry: %+v %v", c, err)
		}
	}
}

func TestLegacyConversionJournal(t *testing.T) {
	const context = "demo-olm"
	for _, scenario := range []string{"committed", "mismatched", "pending", "expired", "drift"} {
		t.Run(scenario, func(t *testing.T) {
			store := Store{Path: filepath.Join(t.TempDir(), "state.json")}
			c, err := store.Get(context)
			if err != nil {
				t.Fatal(err)
			}
			apply := func(request Request) {
				t.Helper()
				plan, err := Build(c, request)
				if err != nil {
					t.Fatal(err)
				}
				result, err := store.Apply(context, plan, plan.Digest, "interactive")
				if err != nil {
					t.Fatal(err)
				}
				c = result.Cluster
			}
			apply(Request{Operation: "convert", Release: GA})
			original := c.Run.ID
			if scenario != "committed" && scenario != "mismatched" {
				apply(Request{Operation: "return", Pause: true})
			}
			// Recreate the previous on-disk format, including its original digest.
			old, err := store.change(context, func(c *Cluster) (bool, error) {
				c.Return.RunID = ""
				c.Run.Plan.Payload.ConversionRunID = ""
				c.Run.Plan = newPlan(c.Run.Plan.Payload)
				switch scenario {
				case "mismatched":
					c.Return.Source.ID = "another-installation"
				case "expired":
					c.FixtureDate = supportEnd
				case "drift":
					c.Workloads[0].Digest = digest("drift")
				}
				return true, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			c, err = store.Get(context)
			if err != nil || c.Run.Plan.Digest != old.Run.Plan.Digest {
				t.Fatal("journal changed on read", err)
			}
			switch scenario {
			case "committed":
				plan, err := Build(c, Request{Operation: "return"})
				if err != nil || plan.Payload.ConversionRunID != original {
					t.Fatal(plan, err)
				}
			case "mismatched":
				if c.Return.RunID != "" {
					t.Fatal("inferred an unrelated conversion")
				}
			case "pending":
				if c.Return.RunID != "" || c.ReturnStatus() != "Restoration in progress · "+c.Run.ID {
					t.Fatal("inferred the reverse run as its own source")
				}
				for _, action := range []string{"resume", "commit"} {
					result, err := store.Recover(context, c.Run.ID, action)
					if err != nil || result.Cluster.Run.Plan.Digest != old.Run.Plan.Digest || result.Cluster.Run.ID != old.Run.ID {
						t.Fatal(action, err)
					}
					if action == "commit" && result.Cluster.Installation.Manager != "OLM" {
						t.Fatal(result)
					}
				}
			default:
				for _, action := range []string{"resume", "commit"} {
					if _, err := store.Recover(context, c.Run.ID, action); err == nil {
						t.Fatal("continued ineligible return")
					}
				}
			}
		})
	}
}
