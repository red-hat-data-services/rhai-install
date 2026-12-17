package core

import "fmt"

// ProvisioningAccess records the identity and permission reviewed for a write.
type ProvisioningAccess struct {
	ExecutionIdentity string `json:"executionIdentity"`
	Verb              string `json:"verb"`
	APIGroup          string `json:"apiGroup"`
	Resource          string `json:"resource"`
	Name              string `json:"name"`
	Namespace         string `json:"namespace"`
}

func (a ProvisioningAccess) Target() string {
	return fmt.Sprintf("%s.%s/%s (%s)", a.Resource, a.APIGroup, a.Name, a.Namespace)
}

type Provider struct {
	ID               string              `json:"id"`
	Action           string              `json:"action"`
	Owner            string              `json:"owner"`
	Resource         string              `json:"resource"`
	Readiness        string              `json:"readiness,omitempty"`
	Access           *ProvisioningAccess `json:"access,omitempty"`
	RemoveOnRollback bool                `json:"removeOnRollback,omitempty"`
}

type Payload struct {
	ConversionRunID  string              `json:"conversionRunId,omitempty"`
	Conversion       *Qualification      `json:"conversion,omitempty"`
	ClosesReturn     bool                `json:"closesReturn,omitempty"`
	Context          string              `json:"context"`
	ClusterID        string              `json:"clusterId"`
	SourceState      string              `json:"sourceState"`
	Product          string              `json:"product"`
	Installation     string              `json:"installation"`
	Operation        string              `json:"operation"`
	SourceRelease    string              `json:"sourceRelease,omitempty"`
	SourceManager    string              `json:"sourceManager,omitempty"`
	TargetRelease    string              `json:"targetRelease"`
	Deployer         string              `json:"deployer"`
	Requested        []string            `json:"requestedFeatureBundles"`
	Effective        []string            `json:"effectiveFeatureBundles"`
	BundleComponents map[string][]string `json:"bundleComponents,omitempty"`
	Provision        string              `json:"agentSandboxProvisioning,omitempty"`
	Registry         string              `json:"registry,omitempty"`
	OLMSource        bool                `json:"olmSourceInventory,omitempty"`
	Dependencies     []Provider          `json:"dependencies"`
	Changes          []string            `json:"changes"`
	RecoveryClass    string              `json:"recoveryClass"`
	Pause            bool                `json:"pauseBeforeCommit"`
}

type Plan struct {
	SchemaVersion int     `json:"schemaVersion"`
	Mock          bool    `json:"mock"`
	Payload       Payload `json:"payload"`
	Digest        string  `json:"planDigest"`
}

type Workload struct {
	Component string `json:"component"`
	Release   string `json:"release"`
	Digest    string `json:"digest"`
}

type Qualification struct {
	Source     string     `json:"sourceRelease"`
	Parent     string     `json:"targetParent"`
	Variant    string     `json:"variantManifest"`
	Promotion  string     `json:"promotionRecord"`
	Workloads  []Workload `json:"retainedWorkloads"`
	SupportEnd string     `json:"returnSupportEnd"`
}

func (p Payload) TargetManager() string {
	if p.Operation == "return" {
		return "OLM"
	}
	return p.Deployer
}
