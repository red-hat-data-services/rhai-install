package mock

import (
	"slices"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func (Store) Images(release, registry string, bundles []string, includeRollback bool) ([]core.Image, error) {
	catalog, err := Catalog(release)
	if err != nil {
		return nil, err
	}
	if includeRollback && release != GA {
		return nil, core.Block("TRANSITION_PATH_UNAVAILABLE", "The OLM fixture qualifies only "+GA+" for handoff.", "Use --release "+GA+" to include rollback images.")
	}
	if bundles == nil {
		bundles = core.Defaults(catalog)
	}
	components := []string{"foundation"}
	for _, id := range core.Expand(catalog, bundles) {
		index := slices.IndexFunc(catalog, func(b core.Bundle) bool { return b.ID == id })
		if index < 0 {
			return nil, core.Block("FEATURE_BUNDLE_UNAVAILABLE", id+" is unavailable in "+release, "Edit the selection or choose a qualified release.")
		}
		for _, name := range catalog[index].Components {
			if !slices.Contains(components, name) {
				components = append(components, name)
			}
		}
	}
	if slices.Contains(components, "openshell") {
		components = append(components, "agent-sandbox-operator")
	}
	images := make([]core.Image, 0, len(components)+1)
	for _, component := range components {
		// The KServe patch carries forward every other image from GA.
		version := release
		if release == LatestPatch && component != "kserve" {
			version = GA
		}
		images = append(images, fixtureImage(registry, component, version, "target"))
	}
	if includeRollback {
		images = append(images, fixtureImage(registry, "rhods-operator", GA, "rollback"))
	}
	return images, nil
}

func fixtureImage(registry, component, version, purpose string) core.Image {
	sum := digest([]string{component, version})
	return core.Image{Component: component, Reference: registry + "/rhai-mock/" + component + "@" + sum, Purpose: purpose}
}

func (Store) SupportEvidence(c core.Cluster) core.Evidence {
	evidence := core.Evidence{SchemaVersion: 1, Mock: true, Context: c.Context}
	if c.Installation != nil {
		evidence.Release = c.Installation.Release
	}
	if c.Run != nil {
		evidence.RunID, evidence.Checkpoint = c.Run.ID, c.Run.Checkpoint
		evidence.PlanDigest = c.Run.Plan.Digest
		p := c.Run.Plan.Payload
		evidence.BundleComponents = p.BundleComponents
		if p.Conversion != nil {
			evidence.Variant = p.Conversion.Variant
			evidence.Workloads = p.Conversion.Workloads
		}
	}
	if problem := c.Diagnostic; problem != nil {
		evidence.Reason, evidence.Dependency = problem.Reason, problem.Dependency
		evidence.NextAction = problem.NextAction
	}
	return evidence
}
