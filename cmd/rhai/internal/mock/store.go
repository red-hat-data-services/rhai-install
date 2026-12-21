package mock

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

type Store struct{ Path string }

// Resolve the default only when accessing fixtures. Help, version and
// command construction work without a home directory or a state file.
func (s Store) statePath() (string, error) {
	if s.Path != "" {
		return s.Path, nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("set RHAI_MOCK_STATE to a local state file: %w", err)
	}
	return filepath.Join(dir, "rhai-mock", "state.json"), nil
}

var contexts = []string{
	"demo-direct", "demo-helm", "demo-olm", "demo-olm-rollback", "demo-gitops",
	"demo-openshell", "demo-openshell-reuse", "demo-openshell-denied", "demo-openshell-incompatible",
	"demo-argocd", "demo-olm-earlier", "demo-olm-drift", "demo-return-expired",
}

func fixture(name string) (Cluster, error) {
	index := slices.Index(contexts, name)
	if index < 0 {
		return Cluster{}, core.Block("CONTEXT_NOT_FOUND", "Unknown mock context "+name, "Run rhai --demo to choose a fixture.")
	}
	c := Cluster{State: core.State{Context: name, ID: fmt.Sprintf("11111111-2222-4333-8444-%012d", index+1)}}
	switch name {
	case "demo-argocd":
		c.Installation = &core.Installation{ID: DefaultInstallationID, Release: GA, Manager: "argocd", Bundles: []string{"model-serving"}}
	case "demo-helm":
		c.Installation = &core.Installation{ID: DefaultInstallationID, Release: GA, Manager: "direct", Bundles: []string{"model-serving"}}
	case "demo-olm-earlier":
		c.Installation = &core.Installation{ID: DefaultInstallationID, Release: MigrationSource, Manager: "OLM", Bundles: []string{"model-serving"}}
	case "demo-olm", "demo-olm-rollback", "demo-olm-drift", "demo-return-expired":
		c.Installation = &core.Installation{ID: DefaultInstallationID, Release: GA, Manager: "OLM", Bundles: []string{"model-serving"}}
		c.Workloads = qualifiedPair().Workloads
		c.FixtureDate = "2027-01-01"
		switch name {
		case "demo-olm-drift":
			c.Workloads[1].Digest = digest("unqualified")
		case "demo-return-expired":
			c.Return = &core.ReturnWindow{RunID: "mig-demo-01", Source: *c.Installation}
			c.Installation.Manager = "direct"
			c.FixtureDate = supportEnd
		case "demo-olm-rollback":
			plan, err := Build(c, core.Request{Operation: "convert", Release: GA, Pause: true})
			if err != nil {
				return Cluster{}, err
			}
			c.Sequence = 3
			c.Run = &core.Run{ID: "mig-demo-03", Checkpoint: "adopted", Approval: "interactive",
				Plan: plan, Source: c.Installation, Fault: "TARGET_APPLY_FAILED"}
		}
	case "demo-openshell", "demo-openshell-reuse", "demo-openshell-denied", "demo-openshell-incompatible":
		c.Installation = &core.Installation{ID: DefaultInstallationID, Release: MigrationSource, Manager: "standalone Helm", Bundles: []string{"model-serving"}}
		c.Provider = map[string]string{
			"demo-openshell-reuse": "external", "demo-openshell-denied": "denied",
			"demo-openshell-incompatible": "incompatible",
		}[name]
	}
	return c, nil
}

func (s Store) load() (map[string]Cluster, error) {
	path, err := s.statePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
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

func (Store) DefaultContext() string { return contexts[0] }

// Clusters uses a single state snapshot for all context picker rows.
func (s Store) Clusters() ([]core.Cluster, error) {
	states, err := s.load()
	if err != nil {
		return nil, err
	}
	var result []core.Cluster
	for _, name := range contexts {
		c, err := findCluster(states, name)
		if err != nil {
			return nil, err
		}
		result = append(result, c.snapshot())
	}
	return result, nil
}

func (c Cluster) snapshot() core.Cluster {
	return core.Cluster{
		State: c.State, Observed: c.Observed, APIServer: c.API(),
		DefaultDeployer: c.ResolveDeployer(""), Capabilities: c.Capabilities(),
		ProviderBlocker: c.AgentSandboxBlocker(), Diagnostic: c.DiagnosticProblem(),
		SourceState: c.planningDigest(),
	}
}

func (s Store) Get(name string) (core.Cluster, error) {
	c, err := s.lookup(name)
	if err != nil {
		return core.Cluster{}, err
	}
	return c.snapshot(), nil
}

func (s Store) lookup(name string) (Cluster, error) {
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

func ProductVersions(p core.Payload) (source, target string) {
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
	path, err := s.statePath()
	if err != nil {
		return Cluster{}, err
	}
	s.Path = path
	if err := os.MkdirAll(filepath.Dir(s.Path), 0700); err != nil {
		return Cluster{}, err
	}
	lockPath := s.Path + ".lock"
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return Cluster{}, core.Block("OPERATION_IN_PROGRESS", "The mock state is locked by another process.", "Retry after the other mock command exits.")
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

// Plan checks that the selected snapshot still identifies the same local
// fixture. Only the store needs its simulated clock and sequence counter.
func (s Store) Plan(snapshot core.Cluster, r core.Request) (core.Plan, error) {
	c, err := s.lookup(snapshot.Context)
	if err != nil {
		return core.Plan{}, err
	}
	if c.ID != snapshot.ID || c.planningDigest() != snapshot.SourceState {
		return core.Plan{}, core.Block("PLAN_STALE", "Fixture state changed since discovery.", "Refresh the cluster and review the new plan.")
	}
	return Build(c, r)
}

func (Store) Verify(plan core.Plan, approval string) error {
	return Verify(plan, approval)
}

func (s Store) Apply(context string, plan core.Plan, approvedDigest, approval string) (core.Result, error) {
	if err := s.Verify(plan, approvedDigest); err != nil {
		return core.Result{}, err
	}
	p := plan.Payload
	if p.Deployer != "direct" {
		return core.Result{}, core.Block("DEPLOYER_CONFLICT", "This plan belongs to Argo CD.", "Render its stage previews using rhai --demo apply PLAN --render-to DIR.")
	}
	current, err := s.lookup(context)
	if err != nil {
		return core.Result{}, err
	}
	if current.ID != p.ClusterID {
		return core.Result{}, core.Block("CLUSTER_ID_MISMATCH", "Plan cluster "+p.ClusterID+" differs from "+current.ID, "Use the plan's fixture context.")
	}
	events := []string{}
	c, err := s.change(context, func(c *Cluster) (bool, error) {
		if c.ID != p.ClusterID {
			return false, core.Block("CLUSTER_ID_MISMATCH", "The plan and fixture cluster IDs differ.", "Use the plan's fixture context.")
		}
		if c.Run != nil && c.Run.Plan.Digest == plan.Digest {
			events = append(events, "Reviewed plan already has run "+c.Run.ID)
			return false, nil
		}
		if p.SourceState != c.planningDigest() {
			return false, core.Block("PLAN_STALE", "Fixture state changed since review.", "Generate and review a new plan.")
		}
		// Rebuild from the recorded choices before executing any saved action.
		rebuilt, err := Build(*c, core.Request{Operation: p.Operation, Release: p.TargetRelease,
			Deployer: p.Deployer, Bundles: p.Requested, Provision: p.Provision,
			Registry: p.Registry, OLMSource: p.OLMSource, Pause: p.Pause})
		// Verify has already excluded legacy plans affected by catalog changes.
		if err == nil && p.BundleComponents == nil {
			rebuilt.Payload.BundleComponents = nil
			rebuilt = newPlan(rebuilt.Payload)
		}
		if err != nil || rebuilt.Digest != plan.Digest {
			return false, core.Block("PLAN_STALE", "The reviewed actions cannot be reproduced.", "Generate and review a new plan.")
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
		c.Run = &core.Run{ID: fmt.Sprintf("%s-demo-%02d", prefix, c.Sequence),
			Checkpoint: "verified", Approval: approval, Plan: plan, Source: c.Installation, SourceObserved: c.Observed}
		for _, dep := range p.Dependencies {
			if dep.ID == AgentSandbox && dep.Action == "install" {
				c.Provider = "installer"
				events = append(events, "Provision Agent Sandbox Subscription", "Wait for Agent Sandbox API readiness")
			}
		}
		observeVerified(c)
		action, _ := Handoff(p)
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
	return core.Result{Cluster: c.snapshot(), Events: events}, err
}

func observeVerified(c *Cluster) {
	p := c.Run.Plan.Payload
	c.Observed = make([]core.BundleObservation, 0, len(p.Effective))
	for _, bundle := range p.Effective {
		c.Observed = append(c.Observed, core.BundleObservation{ID: bundle, Release: p.TargetRelease, Condition: "Ready"})
	}
}

func commit(c *Cluster) {
	p := c.Run.Plan.Payload
	c.Installation = &core.Installation{ID: p.Installation, Release: p.TargetRelease, Manager: p.Deployer, Bundles: p.Requested}
	switch p.Operation {
	case "convert":
		c.Return = &core.ReturnWindow{RunID: c.Run.ID, Source: *c.Run.Source}
	case "return":
		c.Installation = &c.Return.Source
		c.Return = nil
	}
	c.Run.Checkpoint = "committed"
}

// RollbackRemovesAgentSandbox follows the reviewed action. Older journals
// without a cleanup decision retain the provider.
func RollbackRemovesAgentSandbox(c core.State) bool {
	return c.Provider == "installer" && c.Run != nil && slices.ContainsFunc(c.Run.Plan.Payload.Dependencies, func(dep core.Provider) bool {
		return dep.ID == AgentSandbox && dep.Action == "install" && dep.Owner == "installer" && dep.RemoveOnRollback
	})
}

func (s Store) Recover(context, id, action string) (core.Result, error) {
	c, err := s.change(context, func(c *Cluster) (bool, error) {
		run := c.Run
		if run == nil || run.ID != id {
			return false, core.Block("RUN_NOT_FOUND", "No matching run in "+context, "rhai --demo status --context "+context)
		}
		if run.Plan.Payload.ClusterID != c.ID {
			return false, core.Block("CLUSTER_ID_MISMATCH", "The run and fixture cluster IDs differ.", "Use the context recorded in the run.")
		}
		// Recovery must verify the original journal even for a retired pilot release.
		if err := verifyDigest(run.Plan, run.Plan.Digest); err != nil {
			return false, err
		}
		if run.Completed(action) {
			return false, nil
		}
		if !slices.Contains(core.Actions(run), action) {
			return false, core.Block("STAGE_BLOCKED", "Cannot "+action+" at "+run.Checkpoint, "rhai --demo status --context "+context)
		}
		p := run.Plan.Payload
		if action != "rollback" && p.Conversion != nil {
			if p.Operation == "return" {
				if ok, reason := c.returnConditions(); !ok {
					return false, core.Block("RETURN_UNAVAILABLE", "Cannot continue OLM restoration. "+reason, "Inspect conversion eligibility in status.")
				}
				if p.Installation != c.Return.Source.ID || p.Context != c.Context ||
					(p.ConversionRunID != "" && p.ConversionRunID != c.Return.RunID) {
					return false, core.Block("PLAN_STALE", "The pinned conversion changed.", "Review the run in status.")
				}
			} else if err := c.checkOperation(core.Request{Operation: p.Operation}); err != nil {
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
			if RollbackRemovesAgentSandbox(c.State) {
				c.Provider = ""
			}
			c.Installation = run.Source
			c.Observed = run.SourceObserved
			run.Fault = ""
			run.Checkpoint = "rolled_back"
		}
		return true, nil
	})
	return core.Result{Cluster: c.snapshot()}, err
}

// RehearsalPath keeps Helm simulations separate from the legacy fixture map.
func (s Store) RehearsalPath(name string) (string, error) {
	if name != "demo-ocp" && name != "demo-kind" {
		return "", fmt.Errorf("unknown Inference fixture")
	}
	path, err := s.statePath()
	if err != nil {
		return "", err
	}
	return path + "." + name + ".json", nil
}
