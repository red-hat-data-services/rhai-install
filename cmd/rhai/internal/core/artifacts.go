package core

type Image struct {
	Component string `json:"component"`
	Reference string `json:"reference"`
	Purpose   string `json:"purpose"`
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
