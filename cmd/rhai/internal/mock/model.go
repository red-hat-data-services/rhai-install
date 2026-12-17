// Package mock provides the fixture-backed planner and lifecycle used by both interfaces.
package mock

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

const (
	Product               = "openshift-ai"
	DefaultInstallationID = "rhoai-default"
	AgentSandbox          = "agent-sandbox-api"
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
	FixtureDate  string              `json:"fixtureDate,omitempty"`
	Workloads    []Workload          `json:"workloads,omitempty"`
	Return       *ReturnWindow       `json:"returnWindow,omitempty"`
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

func (p Payload) Handoff() (action, preserves string) {
	if p.Operation == "return" {
		return "Return Helm → pinned OLM", "workloads, configuration and accepted writes"
	}
	switch p.SourceManager {
	case "OLM":
		return "Handoff OLM → " + p.Deployer, "CRDs, workloads, configuration, data and endpoints"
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
	if err := verifyDigest(plan, approval); err != nil {
		return err
	}
	p := plan.Payload
	if source, target := p.ProductVersions(); source != p.SourceRelease || target != p.TargetRelease {
		return Block("PLAN_STALE", "This saved plan uses retired pilot versions.", "Generate and review a new plan for a supported product release.")
	}
	if p.SourceManager == "OLM" || p.Operation == "convert" || p.Operation == "return" {
		q := qualifiedPair()
		if (p.Operation != "convert" && p.Operation != "return") || p.SourceRelease != q.Source || p.TargetRelease != q.Parent ||
			p.Conversion == nil || digest(p.Conversion) != digest(q) || !slices.Equal(p.Requested, []string{"model-serving"}) {
			return Block("PLAN_STALE", "The conversion qualification has changed.", "Review a new management-only plan.")
		}
	}
	catalog, err := Catalog(p.TargetRelease)
	if err != nil {
		return err
	}
	// The earlier OpenShell fixtures included a companion under the same
	// release IDs. An unpinned approval cannot authorize that change.
	changed := len(OpenShellBundles(catalog, p.Effective)) > 0
	if p.BundleComponents != nil {
		changed = !maps.EqualFunc(p.BundleComponents, bundleComponents(catalog, p.Effective), slices.Equal[[]string])
	}
	if changed {
		return Block("PLAN_STALE", "The selected bundle components have changed.", "Generate and review a new plan.")
	}
	for _, dep := range p.Dependencies {
		if dep.ID == AgentSandbox && dep.Action == "install" && (dep.Access == nil || *dep.Access != agentSandboxAccess(p.Deployer)) {
			return Block("PLAN_STALE", "Agent Sandbox installation permissions need review.", "Generate and review a new plan.")
		}
	}
	return nil
}

func verifyDigest(plan Plan, approval string) error {
	if plan.SchemaVersion != 1 || !plan.Mock || plan.Digest != digest(plan.Payload) || approval != plan.Digest {
		return Block("PLAN_DIGEST_MISMATCH", "The saved or approved digest does not match this mock plan.", "Review a new plan and supply its full digest.")
	}
	return nil
}

func (c Cluster) NeedsHandoff() bool {
	return c.Installation != nil && (c.Installation.Manager == "OLM" || c.Installation.Manager == "standalone Helm")
}

func DefaultRelease(c Cluster, operation string) string {
	if operation == "install" || c.Installation == nil {
		return LatestPatch
	}
	switch c.Installation.Manager {
	case "standalone Helm", "OLM":
		return GA
	default:
		return c.Installation.Release
	}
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
	for _, id := range append(slices.Clone(r.Disable), ids...) {
		if !slices.ContainsFunc(catalog, func(bundle Bundle) bool { return bundle.ID == id }) {
			return nil, Block("FEATURE_BUNDLE_UNAVAILABLE", id+" is unavailable in "+r.Release, "Choose a qualified release or edit the selection.")
		}
	}
	if len(r.Disable) > 0 {
		effective := Expand(catalog, ids)
		for _, id := range r.Disable {
			if slices.Contains(effective, id) {
				return nil, Block("FEATURE_BUNDLE_REQUIRED", id+" is required by "+RequiredBy(catalog, effective, id), "Disable the dependent bundle first.")
			}
		}
	}
	return ids, nil
}

// ResolveDeployer uses the requested owner, installed owner or fixture default.
// Build checks whether a requested ownership change is supported.
func (c Cluster) ResolveDeployer(requested string) string {
	if requested != "" {
		return requested
	}
	if c.Installation == nil && c.Context == "demo-gitops" ||
		c.Installation != nil && c.Installation.Manager == "argocd" {
		return "argocd"
	}
	return "direct"
}

func Build(c Cluster, r Request) (Plan, error) {
	p := Payload{Context: c.Context, ClusterID: c.ID, SourceState: c.planningDigest(),
		Product: Product, Installation: DefaultInstallationID, Operation: r.Operation,
		Requested: []string{}, Effective: []string{}, Dependencies: []Provider{},
		Changes: []string{}, RecoveryClass: "in_place", Pause: r.Pause}
	if c.Run != nil && len(Actions(c.Run)) > 0 {
		return Plan{}, Block("OPERATION_IN_PROGRESS", "A run is waiting for recovery or commit.", "rhai status --context "+c.Context)
	}
	if blocker := c.Capabilities().Blocker; blocker != nil && blocker.Dependency == "" {
		return Plan{}, blocker
	}
	if err := c.checkOperation(r); err != nil {
		return Plan{}, err
	}
	p.TargetRelease = r.Release
	if p.TargetRelease == "" {
		if c.NeedsHandoff() {
			return Plan{}, Block("TARGET_RELEASE_REQUIRED", "Changing managers requires an explicit target release.",
				"Preview the handoff with --release "+GA+" --dry-run.")
		}
		p.TargetRelease = DefaultRelease(c, r.Operation)
	}
	bundles, err := Catalog(p.TargetRelease)
	if err != nil {
		return Plan{}, err
	}
	p.Deployer = c.ResolveDeployer(r.Deployer)
	if p.Deployer != "direct" && p.Deployer != "argocd" {
		return Plan{}, fmt.Errorf("unsupported deployer %q", p.Deployer)
	}
	if p.Deployer == "argocd" && p.Pause {
		return Plan{}, Block("DEPLOYER_CONFLICT", "Argo CD commit requires a reviewed stage change.", "Remove --pause for a GitOps plan.")
	}
	if c.Installation != nil {
		p.Installation = c.Installation.ID
		p.SourceRelease, p.SourceManager = c.Installation.Release, c.Installation.Manager
		if !slices.Contains(Targets(c.Installation), p.TargetRelease) {
			if p.SourceManager == "OLM" || p.SourceManager == "standalone Helm" {
				return Plan{}, Block("TRANSITION_PATH_UNAVAILABLE", "The "+p.SourceManager+" fixture qualifies only "+GA+" for handoff.", "Complete the handoff before applying a patch.")
			}
			return Plan{}, Block("TRANSITION_PATH_UNAVAILABLE", "The mock catalog has no downgrade path.", "Select the installed release or a qualified newer release.")
		}
		if p.SourceManager != "OLM" && p.SourceManager != "standalone Helm" && p.SourceManager != p.Deployer {
			return Plan{}, Block("DEPLOYER_CONFLICT", "The installation is owned by "+p.SourceManager, "Use the existing deployer.")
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
	r.Release = p.TargetRelease
	p.Requested, err = r.RequestedBundles(current, bundles)
	if err != nil {
		return Plan{}, err
	}
	if r.Operation == "convert" || r.Operation == "return" {
		q := qualifiedPair()
		if p.TargetRelease != q.Parent || !slices.Equal(p.Requested, current) || r.Provision != "" {
			return Plan{}, Block("CONVERSION_WORKLOAD_CHANGE", "Conversion must retain the installed release and workloads.", "Plan bundle or product changes separately after conversion.")
		}
		p.Conversion = &q
		if r.Operation == "return" {
			p.ConversionRunID = c.Return.RunID
		}
	}
	if p.SourceManager == p.Deployer && !slices.Equal(p.Requested, current) {
		p.Changes = append(p.Changes, "Update the requested feature bundle selection")
	}
	p.Effective = Expand(bundles, p.Requested)
	p.BundleComponents = bundleComponents(bundles, p.Effective)
	consumers := OpenShellBundles(bundles, p.Effective)
	if p.SourceManager == "standalone Helm" && len(consumers) == 0 {
		return Plan{}, Block("FEATURE_BUNDLE_UNAVAILABLE", "OpenShell adoption requires an OpenShell feature bundle.", "Select agent-ops or agent-sandboxing and preview again.")
	}
	if p.SourceManager == "" {
		p.Changes = append(p.Changes, "Install OpenShift AI foundation")
	} else if p.SourceRelease != p.TargetRelease && p.SourceManager == p.Deployer {
		change := "Advance the product release to " + p.TargetRelease
		if p.SourceRelease == GA && p.TargetRelease == LatestPatch && slices.Contains(p.Effective, "model-serving") {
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
		p.Dependencies = append(p.Dependencies, Provider{ID: "gateway-api", Action: "reuse", Owner: "platform", Resource: "Gateway API"})
	}
	if slices.Contains(p.Requested, "distributed-training") {
		p.Dependencies = append(p.Dependencies, Provider{ID: "kueue", Action: "reuse", Owner: "external", Resource: "Kueue operator"})
	}
	if len(consumers) == 0 && len(OpenShellBundles(bundles, previous)) > 0 && (c.Provider == "external" || c.Provider == "installer") {
		p.Changes = append(p.Changes, "Retain Agent Sandbox · owner "+c.Provider)
	}
	if len(consumers) > 0 {
		p.Provision = r.Provision
		provider, err := resolveAgentSandbox(c, r.Provision, p.Deployer)
		if err != nil {
			if problem, ok := err.(*Problem); ok {
				problem.Dependency = AgentSandbox
				problem.Bundles = consumers
			}
			return Plan{}, err
		}
		if provider.Action == "install" {
			// Each fixture has one installation. Restoring a selection that still
			// uses OpenShell must retain its provider.
			provider.RemoveOnRollback = p.Pause && len(OpenShellBundles(bundles, previous)) == 0
			p.Changes = append(p.Changes, "Create Agent Sandbox Subscription and wait for readiness")
		}
		p.Dependencies = append(p.Dependencies, provider)
	}
	if r.Operation == "upgrade" && len(p.Changes) > 0 {
		p.ClosesReturn, _ = c.returnEligibility()
	}
	return newPlan(p), nil
}

func agentSandboxAccess(deployer string) ProvisioningAccess {
	identity := "fixture operator"
	if deployer == "argocd" {
		identity = "stage service account rhai-dependency-provider"
	}
	return ProvisioningAccess{
		ExecutionIdentity: identity, Verb: "create", APIGroup: "operators.coreos.com",
		Resource: "subscriptions", Name: "agent-sandbox-operator", Namespace: "openshift-operators",
	}
}

func resolveAgentSandbox(c Cluster, choice, deployer string) (Provider, error) {
	access := agentSandboxAccess(deployer)
	provider := Provider{ID: AgentSandbox, Resource: access.Target()}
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
			return Provider{}, Block("DEPENDENCY_PROVISIONING_BLOCKED",
				access.ExecutionIdentity+" cannot "+access.Verb+" "+access.Target()+".", next)
		case choice == "":
			problem := Block("DEPENDENCY_PROVISIONING_REQUIRED", "OpenShell requires the Agent Sandbox operator.", "Set dependencyProvisioning.agent-sandbox-api to allow-install, or ask an administrator to install the provider.")
			problem.Choices = []string{"Add Agent Sandbox to the plan", "I’ll ask my administrator"}
			return Provider{}, problem
		case choice == "allow-install":
			provider.Access = &access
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
