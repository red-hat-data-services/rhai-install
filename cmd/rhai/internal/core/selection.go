// Package core resolves installer requests independently of the terminal,
// cluster connection and source of release data.
package core

import "slices"

type Bundle struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Selection    string   `json:"selection"`
	SupportLevel string   `json:"supportLevel"`
	Requires     []string `json:"requiresFeatureBundles,omitempty"`
	Components   []string `json:"components"`
}

// SelectionConflict identifies a bundle with contradictory input flags.
type SelectionConflict string

func (id SelectionConflict) Error() string { return "conflicting selection for " + string(id) }

// Request carries installation intent. A nil Bundles slice inherits the
// defaults or current selection. An explicit empty slice selects no bundles.
type Request struct {
	Operation string
	Release   string
	Deployer  string
	Bundles   []string
	Enable    []string
	Disable   []string
	Provision string
	Registry  string
	OLMSource bool
	Pause     bool
}

// RequestedBundles resolves the reusable selection before adding transitive
// requirements or checking whether the cluster can provide dependencies.
func (r Request) RequestedBundles(current []string, catalog []Bundle) ([]string, error) {
	requested := r.Bundles
	if requested == nil {
		requested = current
		if r.Operation == "install" {
			requested = Defaults(catalog)
		}
	}
	selected := map[string]bool{}
	for _, id := range requested {
		selected[id] = true
	}
	for _, id := range r.Enable {
		if slices.Contains(r.Disable, id) || (r.Bundles != nil && !slices.Contains(r.Bundles, id)) {
			return nil, SelectionConflict(id)
		}
		selected[id] = true
	}
	for _, id := range r.Disable {
		if r.Bundles != nil && slices.Contains(r.Bundles, id) {
			return nil, SelectionConflict(id)
		}
		delete(selected, id)
	}
	ids := keys(selected)
	// Validate the whole dependency closure, including requirements which
	// were never listed explicitly by the caller.
	effective := Expand(catalog, ids)
	for _, id := range append(slices.Clone(r.Disable), effective...) {
		if !slices.ContainsFunc(catalog, func(bundle Bundle) bool { return bundle.ID == id }) {
			return nil, Block("FEATURE_BUNDLE_UNAVAILABLE", id+" is unavailable in "+r.Release, "Choose a qualified release or edit the selection.")
		}
	}
	for _, id := range r.Disable {
		if slices.Contains(effective, id) {
			return nil, Block("FEATURE_BUNDLE_REQUIRED", id+" is required by "+RequiredBy(catalog, effective, id), "Disable the dependent bundle first.")
		}
	}
	return ids, nil
}

func Defaults(bundles []Bundle) []string {
	var ids []string
	for _, b := range bundles {
		if b.Selection == "default" {
			ids = append(ids, b.ID)
		}
	}
	return ids
}

// Expand leaves the explicit selection intact for export and subsequent upgrades.
func Expand(bundles []Bundle, requested []string) []string {
	effective := make(map[string]bool)
	var include func(string)
	include = func(id string) {
		if effective[id] {
			return
		}
		effective[id] = true
		for _, b := range bundles {
			if b.ID == id {
				for _, requirement := range b.Requires {
					include(requirement)
				}
			}
		}
	}
	for _, id := range requested {
		include(id)
	}
	return keys(effective)
}

// BundleChanges compares expanded selections so a shared requirement is
// retained while any selected bundle still needs it.
func BundleChanges(previous, effective []string) (added, removed []string) {
	for _, id := range effective {
		if !slices.Contains(previous, id) {
			added = append(added, id)
		}
	}
	for _, id := range previous {
		if !slices.Contains(effective, id) {
			removed = append(removed, id)
		}
	}
	return added, removed
}

func RequiredBy(bundles []Bundle, effective []string, id string) string {
	for _, b := range bundles {
		if slices.Contains(effective, b.ID) && slices.Contains(b.Requires, id) {
			return b.ID
		}
	}
	return ""
}

func BundleComponents(catalog []Bundle, effective []string) map[string][]string {
	components := make(map[string][]string, len(effective))
	for _, bundle := range catalog {
		if slices.Contains(effective, bundle.ID) {
			components[bundle.ID] = bundle.Components
		}
	}
	return components
}

func keys(set map[string]bool) []string {
	values := make([]string, 0, len(set))
	for value := range set {
		values = append(values, value)
	}
	slices.Sort(values)
	return values
}
