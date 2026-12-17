package core

import (
	"errors"
	"maps"
	"slices"
	"testing"
)

func TestRequestedBundles(t *testing.T) {
	catalog := []Bundle{{ID: "base", Selection: "default"}, {ID: "extra"}}
	current := []string{"extra"}
	for _, tc := range []struct {
		name    string
		request Request
		want    []string
	}{
		{"install uses defaults", Request{Operation: "install"}, []string{"base"}},
		{"upgrade keeps the selection", Request{Operation: "upgrade"}, []string{"extra"}},
		{"explicit empty overrides defaults", Request{Operation: "install", Bundles: []string{}}, []string{}},
		{"edits are sorted and unique", Request{Operation: "upgrade", Enable: []string{"extra", "base"}}, []string{"base", "extra"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.request.RequestedBundles(current, catalog)
			if err != nil || got == nil || !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestTransitiveBundleSelection(t *testing.T) {
	catalog := []Bundle{
		{ID: "app", Requires: []string{"service", "api"}, Components: []string{"client"}},
		{ID: "service", Requires: []string{"api"}, Components: []string{"server"}},
		{ID: "api", Components: []string{"crds"}},
		{ID: "unused", Components: []string{"other"}},
	}
	request := Request{Operation: "install", Bundles: []string{"app"}}
	requested, err := request.RequestedBundles(nil, catalog)
	if err != nil {
		t.Fatal(err)
	}
	effective := Expand(catalog, requested)
	if !slices.Equal(requested, []string{"app"}) || !slices.Equal(effective, []string{"api", "app", "service"}) {
		t.Fatalf("requested %v, effective %v", requested, effective)
	}
	added, removed := BundleChanges(effective, Expand(catalog, []string{"service", "unused"}))
	if !slices.Equal(added, []string{"unused"}) || !slices.Equal(removed, []string{"app"}) {
		t.Fatalf("shared requirements changed: added %v, removed %v", added, removed)
	}
	components := BundleComponents(catalog, effective)
	want := map[string][]string{"app": {"client"}, "service": {"server"}, "api": {"crds"}}
	if !maps.EqualFunc(components, want, slices.Equal[[]string]) {
		t.Fatalf("unexpected components: %v", components)
	}
}

func TestBundleSelectionErrors(t *testing.T) {
	catalog := []Bundle{{ID: "app", Requires: []string{"service"}}, {ID: "service", Requires: []string{"api"}}, {ID: "api"}}
	r := Request{Operation: "install", Bundles: []string{"app"}, Disable: []string{"api"}}
	_, err := r.RequestedBundles(nil, catalog)
	var problem *Problem
	if !errors.As(err, &problem) || problem.Reason != "FEATURE_BUNDLE_REQUIRED" || problem.Message != "api is required by service" {
		t.Fatalf("missing transitive dependency explanation: %v", err)
	}
	r.Disable = nil
	if _, err := r.RequestedBundles(nil, catalog[:2]); !errors.As(err, &problem) || problem.Reason != "FEATURE_BUNDLE_UNAVAILABLE" {
		t.Fatalf("accepted a missing transitive requirement: %v", err)
	}
	r.Disable = []string{"app"}
	_, err = r.RequestedBundles(nil, catalog)
	if !errors.Is(err, SelectionConflict("app")) {
		t.Fatalf("missing selection conflict: %v", err)
	}
	r.Disable = []string{"unknown"}
	_, err = r.RequestedBundles(nil, catalog)
	if !errors.As(err, &problem) || problem.Reason != "FEATURE_BUNDLE_UNAVAILABLE" {
		t.Fatalf("unknown bundle accepted: %v", err)
	}
}
