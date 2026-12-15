package mock

import "slices"

// The two KServe pilot releases and the broader example compositions share
// these illustrative mappings. The catalog describes fixture capabilities only.
type Bundle struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Selection    string   `json:"selection"`
	SupportLevel string   `json:"supportLevel"`
	Requires     []string `json:"requiresFeatureBundles,omitempty"`
	Components   []string `json:"components"`
}

func Releases() []string {
	return []string{Base, Next, EarlyAccess, OpenShell}
}

func Catalog(release string) ([]Bundle, error) {
	bundles := []Bundle{
		{ID: "model-serving", Label: "Model serving", Components: []string{"kserve"}},
		{ID: "optimized-inference", Label: "Optimized inference", Requires: []string{"model-serving"}, Components: []string{"model-express"}, SupportLevel: "Technology Preview"},
	}
	switch release {
	case Base, Next:
	case EarlyAccess, OpenShell:
		bundles[0].Selection = "default"
		bundles = append(bundles,
			Bundle{ID: "data-science-workspaces", Label: "Data science workspaces", Selection: "default", Components: []string{"workbenches"}},
			Bundle{ID: "model-registry-catalog", Label: "Model registry and catalog", Selection: "default", Components: []string{"model-registry"}},
			Bundle{ID: "ai-pipelines", Label: "AI pipelines", Components: []string{"pipelines-components"}},
			Bundle{ID: "distributed-compute", Label: "Distributed compute", Components: []string{"ray"}},
			Bundle{ID: "distributed-training", Label: "Distributed training", Components: []string{"trainer", "jobset"}},
			Bundle{ID: "data-processing", Label: "Data processing", Components: []string{"spark-operator"}},
			Bundle{ID: "managed-model-access", Label: "Managed model access", Requires: []string{"model-serving"}, Components: []string{"aigateway", "maas"}},
			Bundle{ID: "data-feature-management", Label: "Data and feature management", Components: []string{"feast", "data-registry"}},
			Bundle{ID: "experiment-tracking", Label: "Experiment tracking", Components: []string{"mlflow"}},
			Bundle{ID: "ai-safety-evaluation", Label: "AI safety and evaluation", Components: []string{"trustyai", "evalhub"}},
			Bundle{ID: "agentic-ai", Label: "Agentic AI", Components: []string{"mcp-lifecycle", "autorag"}, SupportLevel: "Technology Preview"},
			Bundle{ID: "ai-observability", Label: "AI observability", Components: []string{"monitoring"}},
			Bundle{ID: "fleet-grid-operations", Label: "Fleet and grid operations", Components: []string{"ai-grid"}, SupportLevel: "Technology Preview"},
			Bundle{ID: "model-optimization", Label: "Model optimization", Components: []string{"automl"}},
		)
		if release == OpenShell {
			bundles = append(bundles, Bundle{ID: "agent-sandboxing", Label: "Agent sandboxing with OpenShell", Components: []string{"openshell", "openshell-companion"}})
		}
	default:
		return nil, Block("TRANSITION_PATH_UNAVAILABLE", "Unknown mock release "+release, "Choose a release from the mock catalog.")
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
