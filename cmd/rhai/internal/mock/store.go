package mock

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type Store struct{ Path string }

var contexts = []string{
	"demo-direct", "demo-helm", "demo-olm", "demo-olm-rollback", "demo-gitops",
	"demo-openshell", "demo-openshell-reuse", "demo-openshell-denied", "demo-openshell-incompatible",
	"demo-argocd", "demo-olm-earlier", "demo-olm-drift", "demo-return-expired",
}

func fixture(name string) (Cluster, error) {
	index := slices.Index(contexts, name)
	if index < 0 {
		return Cluster{}, Block("CONTEXT_NOT_FOUND", "Unknown mock context "+name, "Select one of the demo contexts from rhai.")
	}
	c := Cluster{Context: name, ID: fmt.Sprintf("11111111-2222-4333-8444-%012d", index+1)}
	switch name {
	case "demo-argocd":
		c.Installation = &Installation{DefaultInstallationID, GA, "argocd", []string{"model-serving"}}
	case "demo-helm":
		c.Installation = &Installation{DefaultInstallationID, GA, "direct", []string{"model-serving"}}
	case "demo-olm-earlier":
		c.Installation = &Installation{DefaultInstallationID, MigrationSource, "OLM", []string{"model-serving"}}
	case "demo-olm", "demo-olm-rollback", "demo-olm-drift", "demo-return-expired":
		c.Installation = &Installation{DefaultInstallationID, GA, "OLM", []string{"model-serving"}}
		c.Workloads = qualifiedPair().Workloads
		c.FixtureDate = "2027-01-01"
		switch name {
		case "demo-olm-drift":
			c.Workloads[1].Digest = digest("unqualified")
		case "demo-return-expired":
			c.Return = &ReturnWindow{RunID: "mig-demo-01", Source: *c.Installation}
			c.Installation.Manager = "direct"
			c.FixtureDate = supportEnd
		case "demo-olm-rollback":
			plan, err := Build(c, Request{Operation: "convert", Release: GA, Pause: true})
			if err != nil {
				return Cluster{}, err
			}
			c.Sequence = 3
			c.Run = &Run{ID: "mig-demo-03", Checkpoint: "adopted", Approval: "interactive",
				Plan: plan, Source: c.Installation, Fault: "TARGET_APPLY_FAILED"}
		}
	case "demo-openshell", "demo-openshell-reuse", "demo-openshell-denied", "demo-openshell-incompatible":
		c.Installation = &Installation{DefaultInstallationID, MigrationSource, "standalone Helm", []string{"model-serving"}}
		c.Provider = map[string]string{
			"demo-openshell-reuse": "external", "demo-openshell-denied": "denied",
			"demo-openshell-incompatible": "incompatible",
		}[name]
	}
	return c, nil
}

func (s Store) load() (map[string]Cluster, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]Cluster{}, nil
	}
	if err != nil {
		return nil, err
	}
	var states map[string]Cluster
	if err := json.Unmarshal(data, &states); err != nil {
		return nil, fmt.Errorf("read mock state: %w", err)
	}
	if states == nil {
		return nil, fmt.Errorf("mock state must be a JSON object")
	}
	return states, nil
}

// Clusters uses a single state snapshot for all context picker rows.
func (s Store) Clusters() ([]Cluster, error) {
	states, err := s.load()
	if err != nil {
		return nil, err
	}
	var result []Cluster
	for _, name := range contexts {
		c, err := findCluster(states, name)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, nil
}

func (s Store) Get(name string) (Cluster, error) {
	states, err := s.load()
	if err != nil {
		return Cluster{}, err
	}
	return findCluster(states, name)
}

// The second pilot ID represented both the Helm patch and the OLM handoff.
// Map stored fixtures on read without rewriting any approved plan or digest.
func productVersion(version, sourceManager string) string {
	switch version {
	case "0.1.0-demo.1":
		return GA
	case "0.1.0-demo.2":
		if sourceManager == "OLM" {
			return GA
		}
		return LatestPatch
	}
	return version
}

func (p Payload) ProductVersions() (source, target string) {
	return productVersion(p.SourceRelease, ""), productVersion(p.TargetRelease, p.SourceManager)
}

func normalizeVersions(c *Cluster) {
	manager := ""
	if c.Run != nil {
		manager = c.Run.Plan.Payload.SourceManager
	}
	if c.Installation != nil {
		c.Installation.Release = productVersion(c.Installation.Release, manager)
	}
	for i, observation := range c.Observed {
		c.Observed[i].Release = productVersion(observation.Release, manager)
	}
}

func findCluster(states map[string]Cluster, name string) (Cluster, error) {
	c, err := fixture(name)
	if err != nil {
		return Cluster{}, err
	}
	if saved, ok := states[name]; ok {
		if saved.ID != c.ID || saved.Context != name {
			return Cluster{}, fmt.Errorf("invalid mock state for %s", name)
		}
		normalizeVersions(&saved)
		saved.restoreConversionID()
		return saved, nil
	}
	return c, nil
}

func (s Store) change(name string, update func(*Cluster) (bool, error)) (Cluster, error) {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0700); err != nil {
		return Cluster{}, err
	}
	lockPath := s.Path + ".lock"
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return Cluster{}, Block("OPERATION_IN_PROGRESS", "The mock state is locked by another process.", "Retry after the other mock command exits.")
	}
	if err != nil {
		return Cluster{}, err
	}
	defer func() { _ = os.Remove(lockPath) }()
	if err := lock.Close(); err != nil {
		return Cluster{}, err
	}
	states, err := s.load()
	if err != nil {
		return Cluster{}, err
	}
	c, err := findCluster(states, name)
	if err != nil {
		return Cluster{}, err
	}
	changed, err := update(&c)
	if err != nil || !changed {
		return c, err
	}
	normalizeVersions(&c)
	states[name] = c

	file, err := os.CreateTemp(filepath.Dir(s.Path), ".rhai-state-*")
	if err != nil {
		return Cluster{}, err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	writeErr := json.NewEncoder(file).Encode(states)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return Cluster{}, err
	}
	if err := os.Rename(file.Name(), s.Path); err != nil {
		return Cluster{}, err
	}
	return c, nil
}

type Result struct {
	Cluster Cluster
	Events  []string
}

func (s Store) Apply(context string, plan Plan, approvedDigest, approval string) (Result, error) {
	if err := Verify(plan, approvedDigest); err != nil {
		return Result{}, err
	}
	p := plan.Payload
	if p.Deployer != "direct" {
		return Result{}, Block("DEPLOYER_CONFLICT", "This plan belongs to Argo CD.", "Render its stage previews using rhai apply PLAN --render-to DIR.")
	}
	current, err := s.Get(context)
	if err != nil {
		return Result{}, err
	}
	if current.ID != p.ClusterID {
		return Result{}, Block("CLUSTER_ID_MISMATCH", "Plan cluster "+p.ClusterID+" differs from "+current.ID, "Use the plan's fixture context.")
	}
	events := []string{}
	c, err := s.change(context, func(c *Cluster) (bool, error) {
		if c.ID != p.ClusterID {
			return false, Block("CLUSTER_ID_MISMATCH", "The plan and fixture cluster IDs differ.", "Use the plan's fixture context.")
		}
		if c.Run != nil && c.Run.Plan.Digest == plan.Digest {
			events = append(events, "Reviewed plan already has run "+c.Run.ID)
			return false, nil
		}
		if p.SourceState != c.planningDigest() {
			return false, Block("PLAN_STALE", "Fixture state changed since review.", "Generate and review a new plan.")
		}
		// Rebuild from the recorded choices before executing any saved action.
		rebuilt, err := Build(*c, Request{Operation: p.Operation, Release: p.TargetRelease,
			Deployer: p.Deployer, Bundles: p.Requested, Provision: p.Provision,
			Registry: p.Registry, OLMSource: p.OLMSource, Pause: p.Pause})
		// Verify has already excluded legacy plans affected by catalog changes.
		if err == nil && p.BundleComponents == nil {
			rebuilt.Payload.BundleComponents = nil
			rebuilt = newPlan(rebuilt.Payload)
		}
		if err != nil || rebuilt.Digest != plan.Digest {
			return false, Block("PLAN_STALE", "The reviewed actions cannot be reproduced.", "Generate and review a new plan.")
		}
		if len(p.Changes) == 0 {
			events = append(events, "No changes to apply")
			return false, nil
		}
		prefix := p.Operation
		if p.SourceManager == "OLM" || p.SourceManager == "standalone Helm" {
			prefix = "mig"
		} else if prefix == "upgrade" {
			prefix = "upg"
		}
		if p.Operation == "upgrade" && c.Return != nil {
			c.Return.Closed = true
			c.Workloads = nil
		}
		c.Sequence++
		c.Run = &Run{ID: fmt.Sprintf("%s-demo-%02d", prefix, c.Sequence),
			Checkpoint: "verified", Approval: approval, Plan: plan, Source: c.Installation, SourceObserved: c.Observed}
		for _, dep := range p.Dependencies {
			if dep.ID == AgentSandbox && dep.Action == "install" {
				c.Provider = "installer"
				events = append(events, "Provision Agent Sandbox Subscription", "Wait for Agent Sandbox API readiness")
			}
		}
		observeVerified(c)
		action, _ := p.Handoff()
		if action == "" {
			action = "Apply reviewed actions"
		}
		events = append(events, action, "Platform readiness verified", "Fixture workload checks passed")
		if !p.Pause {
			commit(c)
			events = append(events, "Commit complete")
		}
		return true, nil
	})
	return Result{Cluster: c, Events: events}, err
}

func observeVerified(c *Cluster) {
	p := c.Run.Plan.Payload
	c.Observed = make([]BundleObservation, 0, len(p.Effective))
	for _, bundle := range p.Effective {
		c.Observed = append(c.Observed, BundleObservation{bundle, p.TargetRelease, "Ready"})
	}
}

func commit(c *Cluster) {
	p := c.Run.Plan.Payload
	c.Installation = &Installation{p.Installation, p.TargetRelease, p.Deployer, p.Requested}
	switch p.Operation {
	case "convert":
		c.Return = &ReturnWindow{RunID: c.Run.ID, Source: *c.Run.Source}
	case "return":
		c.Installation = &c.Return.Source
		c.Return = nil
	}
	c.Run.Checkpoint = "committed"
}

// Completed permits an explicit retry without offering finished actions in discovery.
func (run *Run) Completed(action string) bool {
	return (action == "commit" && run.Checkpoint == "committed") ||
		(action == "rollback" && run.Checkpoint == "rolled_back")
}

func Actions(run *Run) []string {
	switch run.Checkpoint {
	case "adopted":
		return []string{"resume", "rollback"}
	case "verified":
		return []string{"commit", "rollback", "resume"}
	default:
		return nil
	}
}

// RollbackRemovesAgentSandbox follows the reviewed action. Older journals
// without a cleanup decision retain the provider.
func (c Cluster) RollbackRemovesAgentSandbox() bool {
	return c.Provider == "installer" && c.Run != nil && slices.ContainsFunc(c.Run.Plan.Payload.Dependencies, func(dep Provider) bool {
		return dep.ID == AgentSandbox && dep.Action == "install" && dep.Owner == "installer" && dep.RemoveOnRollback
	})
}

func (s Store) Recover(context, id, action string) (Result, error) {
	c, err := s.change(context, func(c *Cluster) (bool, error) {
		run := c.Run
		if run == nil || run.ID != id {
			return false, Block("RUN_NOT_FOUND", "No matching run in "+context, "rhai status --context "+context)
		}
		if run.Plan.Payload.ClusterID != c.ID {
			return false, Block("CLUSTER_ID_MISMATCH", "The run and fixture cluster IDs differ.", "Use the context recorded in the run.")
		}
		// Recovery must verify the original journal even for a retired pilot release.
		if err := verifyDigest(run.Plan, run.Plan.Digest); err != nil {
			return false, err
		}
		if run.Completed(action) {
			return false, nil
		}
		if !slices.Contains(Actions(run), action) {
			return false, Block("STAGE_BLOCKED", "Cannot "+action+" at "+run.Checkpoint, "rhai status --context "+context)
		}
		p := run.Plan.Payload
		if action != "rollback" && p.Conversion != nil {
			if p.Operation == "return" {
				if ok, reason := c.returnConditions(); !ok {
					return false, Block("RETURN_UNAVAILABLE", "Cannot continue OLM restoration. "+reason, "Inspect conversion eligibility in status.")
				}
				if p.Installation != c.Return.Source.ID || p.Context != c.Context ||
					(p.ConversionRunID != "" && p.ConversionRunID != c.Return.RunID) {
					return false, Block("PLAN_STALE", "The pinned conversion changed.", "Review the run in status.")
				}
			} else if err := c.checkOperation(Request{Operation: p.Operation}); err != nil {
				return false, err
			}
		}
		switch action {
		case "resume":
			run.Fault = ""
			run.Checkpoint = "verified"
			observeVerified(c)
			if !run.Plan.Payload.Pause {
				commit(c)
			}
		case "commit":
			commit(c)
		case "rollback":
			if c.RollbackRemovesAgentSandbox() {
				c.Provider = ""
			}
			c.Installation = run.Source
			c.Observed = run.SourceObserved
			run.Fault = ""
			run.Checkpoint = "rolled_back"
		}
		return true, nil
	})
	return Result{Cluster: c}, err
}
