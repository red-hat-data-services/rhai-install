package mock

import "slices"

type Image struct {
	Component string `json:"component"`
	Reference string `json:"reference"`
	Purpose   string `json:"purpose"`
}

func Images(release, registry string, bundles []string, includeRollback bool) ([]Image, error) {
	catalog, err := Catalog(release)
	if err != nil {
		return nil, err
	}
	if includeRollback && release != GA {
		return nil, Block("TRANSITION_PATH_UNAVAILABLE", "The OLM fixture qualifies only "+GA+" for handoff.", "Use --release "+GA+" to include rollback images.")
	}
	if bundles == nil {
		bundles = Defaults(catalog)
	}
	components := []string{"foundation"}
	for _, id := range Expand(catalog, bundles) {
		index := slices.IndexFunc(catalog, func(b Bundle) bool { return b.ID == id })
		if index < 0 {
			return nil, Block("FEATURE_BUNDLE_UNAVAILABLE", id+" is unavailable in "+release, "Edit the selection or choose a qualified release.")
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
	images := make([]Image, 0, len(components)+1)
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

func fixtureImage(registry, component, version, purpose string) Image {
	sum := digest([]string{component, version})
	return Image{component, registry + "/rhai-mock/" + component + "@" + sum, purpose}
}

type Evidence struct {
	Variant          string              `json:"variantManifest,omitempty"`
	Workloads        []Workload          `json:"retainedWorkloads,omitempty"`
	BundleComponents map[string][]string `json:"bundleComponents,omitempty"`
	SchemaVersion    int                 `json:"schemaVersion"`
	Mock             bool                `json:"mock"`
	Context          string              `json:"context"`
	RunID            string              `json:"runId,omitempty"`
	Release          string              `json:"release,omitempty"`
	Checkpoint       string              `json:"checkpoint,omitempty"`
	Reason           string              `json:"reason,omitempty"`
	Dependency       string              `json:"dependency,omitempty"`
	NextAction       string              `json:"nextAction,omitempty"`
	PlanDigest       string              `json:"planDigest,omitempty"`
}

func SupportEvidence(c Cluster) Evidence {
	evidence := Evidence{SchemaVersion: 1, Mock: true, Context: c.Context}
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
	if problem := c.DiagnosticProblem(); problem != nil {
		evidence.Reason, evidence.Dependency = problem.Reason, problem.Dependency
		evidence.NextAction = problem.NextAction
	}
	return evidence
}
