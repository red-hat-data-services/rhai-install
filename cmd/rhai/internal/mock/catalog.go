package mock

import "slices"

// These versions describe illustrative product fixtures, independent of the CLI build.
const (
	MigrationSource = "3.6.0"
	EarlyAccess     = "3.7.0-ea.1"
	GA              = "3.7.0"
	LatestPatch     = "3.7.1"
)

type Bundle struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Selection    string   `json:"selection"`
	SupportLevel string   `json:"supportLevel"`
	Requires     []string `json:"requiresFeatureBundles,omitempty"`
	Components   []string `json:"components"`
}

// Releases lists installable fixtures in preferred order, newest first.
func Releases() []string {
	return []string{LatestPatch, GA, EarlyAccess}
}

// Targets also includes the installed version for same-release configuration.
// A handoff must finish on GA before the installation can take a patch.
func Targets(inst *Installation) []string {
	releases := Releases()
	if inst == nil {
		return releases
	}
	if inst.Manager == "standalone Helm" || inst.Manager == "OLM" {
		return []string{GA}
	}
	if i := slices.Index(releases, inst.Release); i >= 0 {
		return releases[:i+1]
	}
	return nil
}

func Catalog(release string) ([]Bundle, error) {
	if !slices.Contains(Releases(), release) {
		return nil, Block("TRANSITION_PATH_UNAVAILABLE", "Unknown mock release "+release, "Choose a release from the mock catalog.")
	}
	bundles := []Bundle{
		{ID: "model-serving", Label: "Model serving", Selection: "default", Components: []string{"kserve"}},
		{ID: "optimized-inference", Label: "Optimized inference", Requires: []string{"model-serving"}, Components: []string{"model-express"}, SupportLevel: "Technology Preview"},
		{ID: "data-science-workspaces", Label: "Data science workspaces", Selection: "default", Components: []string{"workbenches"}},
		{ID: "model-registry-catalog", Label: "Model registry and catalog", Selection: "default", Components: []string{"model-registry"}},
		{ID: "ai-pipelines", Label: "AI pipelines", Components: []string{"pipelines-components"}},
		{ID: "distributed-compute", Label: "Distributed compute", Components: []string{"ray"}},
		{ID: "distributed-training", Label: "Distributed training", Components: []string{"trainer", "jobset"}},
		{ID: "data-processing", Label: "Data processing", Components: []string{"spark-operator"}},
		{ID: "managed-model-access", Label: "Managed model access", Requires: []string{"model-serving"}, Components: []string{"aigateway", "maas"}},
		{ID: "data-feature-management", Label: "Data and feature management", Components: []string{"feast", "data-registry"}},
		{ID: "experiment-tracking", Label: "Experiment tracking", Components: []string{"mlflow"}},
		{ID: "ai-safety-evaluation", Label: "AI safety and evaluation", Components: []string{"trustyai", "evalhub"}},
		{ID: "agentic-ai", Label: "Agentic AI", Components: []string{"mcp-lifecycle", "autorag"}, SupportLevel: "Technology Preview"},
		{ID: "ai-observability", Label: "AI observability", Components: []string{"monitoring"}},
		{ID: "fleet-grid-operations", Label: "Fleet and grid operations", Components: []string{"ai-grid"}, SupportLevel: "Technology Preview"},
		{ID: "model-optimization", Label: "Model optimization", Components: []string{"automl"}},
	}
	if release == GA || release == LatestPatch {
		bundles = append(bundles,
			Bundle{ID: "agent-sandboxing", Label: "Agent sandboxing with OpenShell", Components: []string{"openshell"}},
			Bundle{ID: "agent-ops", Label: "Agent Ops", Components: []string{"openshell"}},
		)
	}
	for i := range bundles {
		if bundles[i].Selection == "" {
			bundles[i].Selection = "optional"
		}
		if bundles[i].SupportLevel == "" {
			bundles[i].SupportLevel = "GA"
		}
	}
	return bundles, nil
}

func bundleComponents(catalog []Bundle, effective []string) map[string][]string {
	components := make(map[string][]string, len(effective))
	for _, bundle := range catalog {
		if slices.Contains(effective, bundle.ID) {
			components[bundle.ID] = bundle.Components
		}
	}
	return components
}

// OpenShellBundles identifies the consumers of a single shared OpenShell
// release, preserving the selection order for provider diagnostics.
func OpenShellBundles(catalog []Bundle, ids []string) []string {
	var consumers []string
	for _, id := range ids {
		if slices.ContainsFunc(catalog, func(b Bundle) bool {
			return b.ID == id && slices.Contains(b.Components, "openshell")
		}) {
			consumers = append(consumers, id)
		}
	}
	return consumers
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

func RequiredBy(bundles []Bundle, effective []string, id string) string {
	for _, b := range bundles {
		if slices.Contains(effective, b.ID) && slices.Contains(b.Requires, id) {
			return b.ID
		}
	}
	return ""
}
