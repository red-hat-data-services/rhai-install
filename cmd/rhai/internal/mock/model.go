// Package mock provides the fixture-backed planner and lifecycle used by both interfaces.
package mock

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
)

const (
	Product      = "openshift-ai"
	Base         = "0.1.0-demo.1"
	Next         = "0.1.0-demo.2"
	EarlyAccess  = "3.7.0-ea.1"
	OpenShell    = "3.7.0"
	AgentSandbox = "agent-sandbox-api"
)

type Problem struct {
	Reason     string   `json:"reason"`
	Message    string   `json:"message"`
	NextAction string   `json:"nextAction"`
	Choices    []string `json:"choices,omitempty"`
	Dependency string   `json:"dependency,omitempty"`
	Bundles    []string `json:"affectedBundles,omitempty"`
}

func (p *Problem) Error() string { return p.Message }

func Block(reason, message, next string) *Problem {
	return &Problem{Reason: reason, Message: message, NextAction: next}
}

type Cluster struct {
	Context      string              `json:"context"`
	ID           string              `json:"clusterId"`
	Installation *Installation       `json:"installation,omitempty"`
	Provider     string              `json:"agentSandboxProvider,omitempty"`
	Run          *Run                `json:"run,omitempty"`
	Sequence     int                 `json:"sequence,omitempty"`
	Observed     []BundleObservation `json:"observedBundles,omitempty"`
}

func (c Cluster) API() string { return "https://api." + c.Context + ".invalid" }

func (c Cluster) planningDigest() string {
	// Runtime observations are displayed as evidence. They do not select actions.
	c.Observed = nil
	if c.Run != nil && len(c.Run.SourceObserved) > 0 {
		run := *c.Run
		run.SourceObserved = nil
		c.Run = &run
	}
	return digest(c)
}

type BundleObservation struct {
	ID        string `json:"id"`
	Release   string `json:"release"`
	Condition string `json:"condition"`
}

type Installation struct {
	ID      string   `json:"id"`
	Release string   `json:"productVersion"`
	Manager string   `json:"manager"`
	Bundles []string `json:"requestedFeatureBundles"`
}

type Run struct {
	ID             string              `json:"runId"`
	Checkpoint     string              `json:"checkpoint"`
	Approval       string              `json:"approvalMode,omitempty"`
	Plan           Plan                `json:"plan"`
	Source         *Installation       `json:"source,omitempty"`
	Fault          string              `json:"reason,omitempty"`
	SourceObserved []BundleObservation `json:"sourceObservedBundles,omitempty"`
}

// SelectionConflict identifies a bundle with contradictory input flags.
type SelectionConflict string

func (id SelectionConflict) Error() string { return "conflicting selection for " + string(id) }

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

type Provider struct {
	ID        string `json:"id"`
	Action    string `json:"action"`
	Owner     string `json:"owner"`
	Resource  string `json:"resource"`
	Readiness string `json:"readiness,omitempty"`
}

type Payload struct {
	Context       string     `json:"context"`
	ClusterID     string     `json:"clusterId"`
	SourceState   string     `json:"sourceState"`
	Product       string     `json:"product"`
	Installation  string     `json:"installation"`
	Operation     string     `json:"operation"`
	SourceRelease string     `json:"sourceRelease,omitempty"`
	SourceManager string     `json:"sourceManager,omitempty"`
	TargetRelease string     `json:"targetRelease"`
	Deployer      string     `json:"deployer"`
	Requested     []string   `json:"requestedFeatureBundles"`
	Effective     []string   `json:"effectiveFeatureBundles"`
	Provision     string     `json:"agentSandboxProvisioning,omitempty"`
	Registry      string     `json:"registry,omitempty"`
	OLMSource     bool       `json:"olmSourceInventory,omitempty"`
	Dependencies  []Provider `json:"dependencies"`
	Changes       []string   `json:"changes"`
	RecoveryClass string     `json:"recoveryClass"`
	Pause         bool       `json:"pauseBeforeCommit"`
}

type Plan struct {
	SchemaVersion int     `json:"schemaVersion"`
	Mock          bool    `json:"mock"`
	Payload       Payload `json:"payload"`
	Digest        string  `json:"planDigest"`
}

func (p Payload) Handoff() (action, preserves string) {
	switch p.SourceManager {
	case "OLM":
		return "Handoff OLM → " + p.Deployer, "CRDs, customer resources, model data, and shared services"
	case "standalone Helm":
		return "Adopt Helm release openshell in openshell-system", "values and customer resources"
	default:
		return "", ""
	}
}

func digest(value any) string {
	// These callers pass typed, JSON-serializable fixture and plan data.
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("sha256:%x", sum)
}

func newPlan(payload Payload) Plan {
	return Plan{SchemaVersion: 1, Mock: true, Payload: payload, Digest: digest(payload)}
}

func Verify(plan Plan, approval string) error {
	if plan.SchemaVersion != 1 || !plan.Mock || plan.Digest != digest(plan.Payload) || approval != plan.Digest {
		return Block("PLAN_DIGEST_MISMATCH", "The saved or approved digest does not match this mock plan.", "Review a new plan and supply its full digest.")
	}
	return nil
}

func DefaultRelease(c Cluster, operation string) string {
	if operation == "install" || c.Installation == nil {
		return Base
	}
	switch c.Installation.Manager {
	case "standalone Helm":
		return OpenShell
	case "OLM":
		return Next
	default:
		return c.Installation.Release
	}
}

func Build(c Cluster, r Request) (Plan, error) {
	p := Payload{Context: c.Context, ClusterID: c.ID, SourceState: c.planningDigest(),
		Product: Product, Installation: "serving-a", Operation: r.Operation,
		Requested: []string{}, Effective: []string{}, Dependencies: []Provider{},
		Changes: []string{}, RecoveryClass: "in_place", Pause: r.Pause}
	if c.Run != nil && len(Actions(c.Run)) > 0 {
		return Plan{}, Block("OPERATION_IN_PROGRESS", "A run is waiting for recovery or commit.", "Inspect its checkpoint with rhai status.")
	}
	if r.Operation == "install" && c.Installation != nil {
		return Plan{}, Block("DEPLOYER_CONFLICT", "An installation already exists under "+c.Installation.Manager, "Use rhai upgrade on that installation.")
	}
	if r.Operation == "upgrade" && c.Installation == nil {
		return Plan{}, Block("TRANSITION_PATH_UNAVAILABLE", "No installation to upgrade.", "Choose an installed fixture or use rhai install.")
	}
	if !slices.Contains([]string{"install", "upgrade"}, r.Operation) {
		return Plan{}, fmt.Errorf("unsupported operation %q", r.Operation)
	}
	p.TargetRelease = r.Release
	if p.TargetRelease == "" {
		p.TargetRelease = DefaultRelease(c, r.Operation)
	}
	bundles, err := Catalog(p.TargetRelease)
	if err != nil {
		return Plan{}, err
	}
	p.Deployer = r.Deployer
	if p.Deployer == "" {
		p.Deployer = "direct"
		if c.Installation != nil && c.Installation.Manager == "argocd" {
			p.Deployer = "argocd"
		}
	}
	if p.Deployer != "direct" && p.Deployer != "argocd" {
		return Plan{}, fmt.Errorf("unsupported deployer %q", p.Deployer)
	}
	if p.Deployer == "argocd" && p.Pause {
		return Plan{}, Block("DEPLOYER_CONFLICT", "Argo CD commit requires a reviewed stage change.", "Remove --pause-before-commit for a GitOps plan.")
	}
	if c.Installation != nil {
		p.SourceRelease, p.SourceManager = c.Installation.Release, c.Installation.Manager
		switch p.SourceManager {
		case "OLM":
			if p.TargetRelease != Next {
				return Plan{}, Block("TRANSITION_PATH_UNAVAILABLE", "The OLM fixture qualifies only "+Next, "Select the qualified target.")
			}
		case "standalone Helm":
			if p.TargetRelease != OpenShell {
				return Plan{}, Block("TRANSITION_PATH_UNAVAILABLE", "The standalone OpenShell fixture qualifies only "+OpenShell, "Select the qualified target.")
			}
		default:
			if p.SourceManager != p.Deployer {
				return Plan{}, Block("DEPLOYER_CONFLICT", "The installation is owned by "+p.SourceManager, "Use the existing deployer.")
			}
			releases := Releases()
			if slices.Index(releases, p.TargetRelease) < slices.Index(releases, p.SourceRelease) {
				return Plan{}, Block("TRANSITION_PATH_UNAVAILABLE", "The mock catalog has no downgrade path.", "Select the installed release or a qualified newer release.")
			}
		}
	}
	if action, preserves := p.Handoff(); action != "" {
		p.Changes = append(p.Changes, action+" · preserve "+preserves)
	}
	if r.OLMSource && p.SourceManager != "OLM" {
		return Plan{}, Block("SOURCE_INVENTORY_CONFLICT", "No OLM handoff applies to this fixture.", "Remove --from-olm and preview again.")
	}
	if r.Registry != "" && p.SourceManager == "OLM" && !r.OLMSource {
		return Plan{}, Block("SOURCE_INVENTORY_REQUIRED", "The disconnected OLM handoff requires the matching mock source inventory.", "Supply --from-olm FILE and preview again.")
	}
	p.Registry, p.OLMSource = r.Registry, r.OLMSource
	current := []string{}
	if c.Installation != nil {
		current = c.Installation.Bundles
	}
	requested := r.Bundles
	if requested == nil {
		requested = current
		if r.Operation == "install" {
			requested = Defaults(bundles)
		}
	}
	selected := map[string]bool{}
	for _, id := range requested {
		selected[id] = true
	}
	for _, id := range r.Enable {
		if slices.Contains(r.Disable, id) || (r.Bundles != nil && !slices.Contains(r.Bundles, id)) {
			return Plan{}, SelectionConflict(id)
		}
		selected[id] = true
	}
	for _, id := range r.Disable {
		if r.Bundles != nil && slices.Contains(r.Bundles, id) {
			return Plan{}, SelectionConflict(id)
		}
		delete(selected, id)
	}
	for _, id := range append(slices.Clone(r.Disable), keys(selected)...) {
		if !slices.ContainsFunc(bundles, func(bundle Bundle) bool { return bundle.ID == id }) {
			return Plan{}, Block("FEATURE_BUNDLE_UNAVAILABLE", id+" is unavailable in "+p.TargetRelease, "Choose a qualified release or edit the selection.")
		}
	}
	p.Requested = keys(selected)
	if p.SourceManager == p.Deployer && !slices.Equal(p.Requested, current) {
		p.Changes = append(p.Changes, "Update the requested feature bundle selection")
	}
	if p.SourceManager == "standalone Helm" && !selected["agent-sandboxing"] {
		return Plan{}, Block("FEATURE_BUNDLE_UNAVAILABLE", "Select agent-sandboxing to adopt the standalone OpenShell release.", "Enable the feature bundle and preview again.")
	}
	p.Effective = Expand(bundles, p.Requested)
	for _, id := range r.Disable {
		if slices.Contains(p.Effective, id) {
			return Plan{}, Block("FEATURE_BUNDLE_REQUIRED", id+" is required by "+RequiredBy(bundles, p.Effective, id), "Disable the dependent bundle first.")
		}
	}
	if p.SourceManager == "" {
		p.Changes = append(p.Changes, "Install OpenShift AI foundation")
	} else if p.SourceRelease != p.TargetRelease && p.SourceManager == p.Deployer {
		change := "Advance the product release to " + p.TargetRelease
		if p.SourceRelease == Base && p.TargetRelease == Next && slices.Contains(p.Effective, "model-serving") {
			change = "Update KServe · retain other selected components"
		}
		p.Changes = append(p.Changes, change)
	}
	previous := Expand(bundles, current)
	for _, id := range p.Effective {
		if !slices.Contains(previous, id) {
			p.Changes = append(p.Changes, "Enable "+id)
		}
	}
	for _, id := range previous {
		if !slices.Contains(p.Effective, id) {
			p.Changes = append(p.Changes, "Remove "+id+" · retain customer data")
		}
	}
	if slices.Contains(p.Effective, "model-serving") {
		p.Dependencies = append(p.Dependencies, Provider{"gateway-api", "reuse", "platform", "Gateway API", ""})
	}
	if selected["distributed-training"] {
		p.Dependencies = append(p.Dependencies, Provider{"kueue", "reuse", "external", "Kueue operator", ""})
	}
	if selected["agent-sandboxing"] {
		p.Provision = r.Provision
		provider, err := resolveAgentSandbox(c, r.Provision, p.Deployer)
		if err != nil {
			if problem, ok := err.(*Problem); ok {
				problem.Dependency = AgentSandbox
				problem.Bundles = []string{"agent-sandboxing"}
			}
			return Plan{}, err
		}
		p.Dependencies = append(p.Dependencies, provider)
		if provider.Action == "install" {
			p.Changes = append(p.Changes, "Create Agent Sandbox Subscription and wait for readiness")
		}
	}
	return newPlan(p), nil
}

func resolveAgentSandbox(c Cluster, choice, deployer string) (Provider, error) {
	provider := Provider{ID: AgentSandbox, Resource: "subscriptions.operators.coreos.com/agent-sandbox-operator (openshift-operators)"}
	switch c.Provider {
	case "external", "installer":
		provider.Action, provider.Owner = "reuse", c.Provider
	case "incompatible":
		return Provider{}, Block("PROVIDER_CONFLICT", "Existing Agent Sandbox provider is incompatible.", "Ask the administrator for a qualified provider.")
	default:
		next := "Have an administrator install a qualified provider, then retry checks."
		switch {
		case choice == "reuse-only":
			return Provider{}, Block("DEPENDENCY_PROVISIONING_BLOCKED", "Agent Sandbox is missing and reuse-only is selected.", next)
		case c.Provider == "denied":
			identity := "fixture operator"
			if deployer == "argocd" {
				identity = "stage service account rhai-dependency-provider"
			}
			return Provider{}, Block("DEPENDENCY_PROVISIONING_BLOCKED", identity+" cannot create subscriptions.operators.coreos.com in openshift-operators.", next)
		case choice == "":
			problem := Block("DEPENDENCY_PROVISIONING_REQUIRED", "Agent sandboxing with OpenShell requires Agent Sandbox.", "Set dependencyProvisioning.agent-sandbox-api to allow-install, or ask an administrator to install the provider.")
			problem.Choices = []string{"Install the required provider", "Have an administrator install it"}
			return Provider{}, problem
		case choice == "allow-install":
			provider.Action, provider.Owner, provider.Readiness = "install", "installer", "Agent Sandbox API available"
		default:
			return Provider{}, fmt.Errorf("invalid provisioning choice %q", choice)
		}
	}
	return provider, nil
}

func keys(set map[string]bool) []string {
	values := make([]string, 0, len(set))
	for value := range set {
		values = append(values, value)
	}
	slices.Sort(values)
	return values
}
