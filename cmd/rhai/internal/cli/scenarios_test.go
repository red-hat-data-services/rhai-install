package cli

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

const (
	servingOnly    = "../../testdata/serving-only.yaml"
	agentOpsOnly   = "../../testdata/agent-ops.yaml"
	pilotSelection = "../../examples/two-bundle-pilot.yaml"
	olmSource      = "../../testdata/olm-source.yaml"
)

// Each row starts with a clean fixture. Compare both interfaces against
// explicit expectations, not just against each other.
func TestPilotPreviews(t *testing.T) {
	for _, tc := range []struct {
		name, context, config, deployer string
		bundles                         []string
		provider                        string
	}{
		{"foundation", "demo-direct", "../../testdata/foundation.yaml", "direct", []string{}, ""},
		{"serving", "demo-direct", servingOnly, "direct", []string{"model-serving"}, ""},
		{"agent-ops", "demo-direct", agentOpsOnly, "direct", []string{"agent-ops"}, "install"},
		{"combined", "demo-direct", pilotSelection, "direct", []string{"agent-ops", "model-serving"}, "install"},
		{"gitops", "demo-gitops", pilotSelection, "argocd", []string{"agent-ops", "model-serving"}, "install"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := taskUI(t, tc.context, "install")
			m.flow.config = tc.config
			m.flow.request.Release = mock.GA
			m.flow.request.Deployer = tc.deployer
			m.loadContext()
			if m.screen != screenReview {
				t.Fatal(m.View().Content)
			}
			saved := filepath.Join(t.TempDir(), "plan.json")
			out := invoke(t, m.store, 0, "install", "--context", tc.context, "--config", tc.config,
				"--release", mock.GA, "--deployer", tc.deployer, "--dry-run", "--output", saved)
			var plan core.Plan
			if err := decodeJSON(saved, &plan); err != nil {
				t.Fatal(err)
			}
			p := plan.Payload
			if out["planDigest"] != m.plan.Digest || mock.Verify(plan, m.plan.Digest) != nil ||
				p.Deployer != tc.deployer || !slices.Equal(p.Requested, tc.bundles) || !slices.Equal(p.Effective, tc.bundles) {
				t.Fatalf("unexpected CLI or TUI plan: %+v / %+v", plan, m.plan)
			}
			var provider string
			for _, dep := range p.Dependencies {
				if dep.ID == mock.AgentSandbox {
					provider += dep.Action
				}
			}
			if provider != tc.provider {
				t.Fatalf("provider action %q, want %q", provider, tc.provider)
			}
			if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
				t.Fatalf("preview wrote fixture state: %v", err)
			}
			if tc.deployer == "direct" {
				result := invoke(t, m.store, 0, "apply", saved, "--context", tc.context, "--approved-digest", m.plan.Digest)
				if result["checkpoint"] != "committed" || result["planDigest"] != m.plan.Digest ||
					result["platformReadiness"] != "ready" || result["workloadVerification"] != "fixture-passed" {
					t.Fatalf("incomplete rehearsal: %v", result)
				}
				state, err := m.store.Get(tc.context)
				if err != nil || state.Installation == nil || !slices.Equal(state.Installation.Bundles, tc.bundles) {
					t.Fatalf("unexpected installed selection: %+v %v", state, err)
				}
			}
		})
	}
}

func TestHandoffNeedsExplicitTarget(t *testing.T) {
	for _, tc := range []struct{ context, bundle string }{
		{"demo-openshell-reuse", "agent-ops"},
	} {
		t.Run(tc.context, func(t *testing.T) {
			m := taskUI(t, tc.context, "upgrade")
			m.flow.request.Enable = []string{tc.bundle}
			m.loadContext()
			if m.screen != screenRelease {
				t.Fatalf("expected release choice before handoff, got %s", m.View().Content)
			}
			m.activate(mock.GA)
			if m.screen != screenReview || m.plan.Payload.TargetRelease != mock.GA {
				t.Fatalf("expected review after choosing the handoff target: %s", m.View().Content)
			}
			blocked := invoke(t, m.store, 1, "upgrade", "--context", tc.context, "--enable", tc.bundle, "--yes")
			if blocked["reason"] != "TARGET_RELEASE_REQUIRED" {
				t.Fatalf("unexpected blocker: %v", blocked)
			}
			if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
				t.Fatalf("implicit handoff changed state: %v", err)
			}
		})
	}
}

func TestPreviewDestination(t *testing.T) {
	for _, context := range []string{"demo-helm", "demo-argocd"} {
		t.Run(context, func(t *testing.T) {
			dir := t.TempDir()
			store := mock.Store{Path: filepath.Join(dir, "state.json")}
			path := filepath.Join(dir, "plan.json")
			args := []string{"upgrade", "--context", context, "--dry-run", "--output", path}
			first := invoke(t, store, 0, append(args, "--release", mock.LatestPatch)...)
			blocked := invoke(t, store, 1, append(args, "--release", mock.EarlyAccess)...)
			if blocked["reason"] != "TRANSITION_PATH_UNAVAILABLE" {
				t.Fatal(blocked)
			}
			invoke(t, store, 1, "apply", path, "--context", "demo-helm", "--approved-digest", first["planDigest"].(string))
			if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
				t.Fatal("blocked preview left an executable plan")
			}
			if err := os.WriteFile(path, []byte("unrelated"), 0600); err != nil {
				t.Fatal(err)
			}
			if got := invoke(t, store, 1, append(args, "--release", mock.LatestPatch)...); got["reason"] != "OUTPUT_CONFLICT" {
				t.Fatal(got)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != "unrelated" {
				t.Fatal("planning replaced an unrelated file")
			}
		})
	}
}

func TestEmptyPlanAfterPatch(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	path := filepath.Join(dir, "upgrade.json")
	args := []string{"upgrade", "--context", "demo-helm", "--release", mock.LatestPatch, "--dry-run", "--output", path}
	apply := []string{"apply", path, "--context", "demo-helm", "--approved-digest"}
	first := invoke(t, store, 0, args...)
	invoke(t, store, 0, append(apply, first["planDigest"].(string))...)
	before, err := os.ReadFile(store.Path)
	if err != nil {
		t.Fatal(err)
	}
	second := invoke(t, store, 0, args...)
	if second["planDigest"] == first["planDigest"] || len(second["changes"].([]any)) != 0 {
		t.Fatal(second)
	}
	invoke(t, store, 1, append(apply, first["planDigest"].(string))...)
	result := invoke(t, store, 0, append(apply, second["planDigest"].(string))...)
	if result["planDigest"] != second["planDigest"] || result["runId"] != nil || result["result"] != "no-op" {
		t.Fatalf("no-op returned another run's evidence: %v", result)
	}
	if after, err := os.ReadFile(store.Path); err != nil || !bytes.Equal(after, before) {
		t.Fatal("empty plan modified the journal")
	}
}

func TestEmptyGitOpsPlan(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	path, stages := filepath.Join(dir, "plan.json"), filepath.Join(dir, "stages")
	preview := invoke(t, store, 0, "upgrade", "--context", "demo-argocd", "--release", mock.GA, "--dry-run", "--output", path)
	args := []string{"apply", path, "--render-to", stages, "--approved-digest"}
	if blocked := invoke(t, store, 1, append(args, "wrong")...); blocked["reason"] != "PLAN_DIGEST_MISMATCH" {
		t.Fatal(blocked)
	}
	result := invoke(t, store, 0, append(args, preview["planDigest"].(string))...)
	if result["result"] != "no-op" || result["planDigest"] != preview["planDigest"] ||
		result["context"] != "demo-argocd" || result["output"] != nil || len(result["changes"].([]any)) != 0 {
		t.Fatal(result)
	}
	for _, destination := range []string{stages, store.Path} {
		if _, err := os.Stat(destination); !os.IsNotExist(err) {
			t.Fatalf("empty plan wrote %s", destination)
		}
	}
}

func TestDisconnectedMigration(t *testing.T) {
	const registry = "mirror.demo.invalid"
	for _, tc := range []struct {
		name, config string
		targets      []string
	}{
		{"serving", servingOnly, []string{"foundation", "kserve"}},
		{"combined", pilotSelection, []string{"foundation", "kserve", "openshell", "agent-sandbox-operator"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store := mock.Store{Path: filepath.Join(dir, "state.json")}
			inputs := []string{"--release", mock.GA, "--registry", registry, "--config", tc.config}
			args := append([]string{"convert", "--context", "demo-olm", "--dry-run"}, inputs...)
			if got := invoke(t, store, 1, args...); got["reason"] != "SOURCE_INVENTORY_REQUIRED" {
				t.Fatal(got)
			}
			if tc.config == pilotSelection {
				got := invoke(t, store, 1, append(args, "--from-olm", olmSource)...)
				if got["reason"] != "CONVERSION_WORKLOAD_CHANGE" {
					t.Fatal(got)
				}
			} else {
				preview := invoke(t, store, 0, append(args, "--from-olm", olmSource)...)
				if preview["sourceRelease"] != mock.GA || preview["targetRelease"] != mock.GA {
					t.Fatal(preview)
				}
			}
			path := filepath.Join(dir, "images.json")
			invoke(t, store, 0, append([]string{"images", "--from-olm", olmSource, "--output", path}, inputs...)...)
			var inventory struct {
				Images        []core.Image
				Registry      string
				Release       string
				SchemaVersion int
				Mock          bool
			}
			if err := decodeJSON(path, &inventory); err != nil {
				t.Fatal(err)
			}
			if !inventory.Mock || inventory.SchemaVersion != 1 || inventory.Registry != registry || inventory.Release != mock.GA {
				t.Fatal(inventory)
			}
			want := map[string]string{"rhods-operator": "rollback"}
			for _, component := range tc.targets {
				want[component] = "target"
			}
			for _, image := range inventory.Images {
				version := mock.GA
				input := fmt.Sprintf(`["%s","%s"]`, image.Component, version)
				ref := fmt.Sprintf("%s/rhai-mock/%s@sha256:%x", registry, image.Component, sha256.Sum256([]byte(input)))
				if purpose, ok := want[image.Component]; !ok || purpose != image.Purpose || image.Reference != ref {
					t.Fatalf("unexpected or duplicate mirror entry: %+v", image)
				}
				delete(want, image.Component)
			}
			if len(want) > 0 {
				t.Fatalf("missing images: %v", want)
			}
			if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
				t.Fatal("preview wrote state")
			}
		})
	}
}

func TestInterruptedHandoff(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	const context = "demo-olm-rollback"
	fault := invoke(t, store, 1, "doctor", "--context", context)
	if fault["reason"] != "TARGET_APPLY_FAILED" {
		t.Fatal(fault)
	}
	run := []string{"--context", context, "--run", fault["runId"].(string)}
	if got := invoke(t, store, 1, append([]string{"commit"}, run...)...); got["reason"] != "STAGE_BLOCKED" {
		t.Fatal(got)
	}
	for _, step := range []struct{ action, checkpoint string }{
		{"resume", "verified"}, {"commit", "committed"}, {"commit", "committed"},
	} {
		got := invoke(t, store, 0, append([]string{step.action}, run...)...)
		if got["checkpoint"] != step.checkpoint || got["planDigest"] != fault["planDigest"] || got["reason"] != nil {
			t.Fatalf("%s did not preserve the reviewed run: %v", step.action, got)
		}
	}
	if got := invoke(t, store, 1, append([]string{"rollback"}, run...)...); got["reason"] != "PLAN_APPROVAL_REQUIRED" {
		t.Fatal(got)
	}
}

func TestExternalProviderLifecycle(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	args := []string{"upgrade", "--release", mock.GA, "--enable", "agent-ops", "--config", "../../testdata/reuse-only.yaml", "--yes", "--context"}
	if got := invoke(t, store, 1, append(args, "demo-openshell")...); got["reason"] != "DEPENDENCY_PROVISIONING_BLOCKED" {
		t.Fatal(got)
	}
	const context = "demo-openshell-reuse"
	invoke(t, store, 0, append(args, context)...)
	invoke(t, store, 0, "upgrade", "--context", context, "--disable", "agent-ops", "--yes")
	c, err := store.Get(context)
	if err != nil || c.Provider != "external" || c.Installation == nil || !slices.Equal(c.Installation.Bundles, []string{"model-serving"}) {
		t.Fatalf("disabling Agent Ops affected another owner: %+v %v", c, err)
	}
}

func TestGitOpsRehearsal(t *testing.T) {
	m := taskUI(t, "demo-gitops", "manage")
	requireContent(t, m.View().Content, "Change deployer", "Argo CD")
	m.activate("install")
	m.back()
	m.activate(mock.GA)
	m.activate("model-serving")
	if m.screen != screenReview || m.plan.Payload.Deployer != "argocd" {
		t.Fatal(m.View().Content)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "gitops.json")
	out := invoke(t, m.store, 0, "install", "--context", "demo-gitops", "--release", mock.GA, "--dry-run", "--output", path)
	if out["planDigest"] != m.plan.Digest {
		t.Fatal("deployer selection differs between TUI and CLI")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// An unapproved render must leave the existing plan intact.
	invoke(t, m.store, 1, "apply", path, "--render-to", path)
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, data) {
		t.Fatal("GitOps preview touched existing output")
	}
	stages := filepath.Join(dir, "stages")
	invoke(t, m.store, 0, "apply", path, "--approved-digest", m.plan.Digest, "--render-to", stages)
	if _, err := os.Stat(filepath.Join(stages, "stage-preview.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
		t.Fatal("render changed fixture state")
	}

	m.activate("options")
	m.activate("deployer")
	if m.menu()[m.cursor].key != "argocd" {
		t.Fatal("deployer picker lost the current choice")
	}
	m.activate("direct")
	direct := invoke(t, m.store, 0, "install", "--context", "demo-gitops", "--deployer", "direct", "--release", mock.GA, "--dry-run")
	if direct["deployer"] != "direct" || direct["planDigest"] != m.plan.Digest {
		t.Fatal("explicit direct deployment did not override the fixture default")
	}
	invoke(t, m.store, 0, "install", "--context", "demo-gitops", "--deployer", "direct", "--release", mock.GA, "--yes")
	upgrade := invoke(t, m.store, 0, "upgrade", "--context", "demo-gitops", "--release", mock.LatestPatch, "--dry-run")
	if upgrade["deployer"] != "direct" {
		t.Fatal("GitOps default overrode the installed owner")
	}
}

func TestOutputImpliesPreview(t *testing.T) {
	for _, tc := range []struct{ operation, context, owner string }{
		{"install", "demo-direct", "direct"},
		{"install", "demo-gitops", "argocd"},
		{"upgrade", "demo-helm", "direct"},
		{"upgrade", "demo-argocd", "argocd"},
	} {
		t.Run(tc.context, func(t *testing.T) {
			dir := t.TempDir()
			store := mock.Store{Path: filepath.Join(dir, "state.json")}
			path := filepath.Join(dir, "review.json")
			args := []string{tc.operation, "--context", tc.context, "--release", mock.LatestPatch, "--output", path}
			explicit := invoke(t, store, 0, append(args, "--dry-run")...)
			saved := invoke(t, store, 0, args...)
			var plan core.Plan
			if err := decodeJSON(path, &plan); err != nil {
				t.Fatal(err)
			}
			if saved["result"] != "preview" || saved["output"] != path || plan.Payload.Deployer != tc.owner ||
				saved["planDigest"] != plan.Digest || plan.Digest != explicit["planDigest"] {
				t.Fatalf("preview changed with implicit --dry-run: %v", saved)
			}
			if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
				t.Fatal("saving a plan changed fixture state")
			}
		})
	}
}

func TestPlanAndRenderFlagBoundaries(t *testing.T) {
	for _, context := range []string{"demo-direct", "demo-gitops"} {
		t.Run(context, func(t *testing.T) {
			dir := t.TempDir()
			store := mock.Store{Path: filepath.Join(dir, "state.json")}
			plan := filepath.Join(dir, "review.json")
			stages := filepath.Join(dir, "stages")
			args := []string{"install", "--context", context, "--release", mock.GA}
			preview := invoke(t, store, 0, append(args, "--dry-run", "--output", plan)...)
			digest := preview["planDigest"].(string)
			original, err := os.ReadFile(plan)
			if err != nil {
				t.Fatal(err)
			}
			reject := func(hint string, args ...string) {
				t.Helper()
				cmd := New(store, false)
				cmd.SetArgs(append([]string{"--demo"}, args...))
				var stdout bytes.Buffer
				cmd.SetOut(&stdout)
				err := cmd.Execute()
				if err == nil || !strings.Contains(err.Error(), hint) || stdout.Len() != 0 {
					t.Fatalf("expected usage error containing %q for %v, got %v and %q", hint, args, err, stdout.String())
				}
			}
			reject("--context", "install", "--release", mock.GA, "--dry-run", "--output", plan)
			reject("--release", "install", "--context", context, "--dry-run", "--output", plan)
			reject("--release", "upgrade", "--context", context, "--dry-run", "--output", plan)
			reject("--dry-run", append(args, "--dry-run=false", "--output", plan)...)
			reject("--output", append(args, "--output=")...)
			reject("--save-config", append(args, "--output", plan, "--save-config=")...)
			reject("--save-config", append(args, "--output", plan, "--save-config", dir+"/./review.json")...)
			reject("--save-config", append(args, "--output", stages, "--save-config", stages)...)
			alias := filepath.Join(dir, "alias")
			if err := os.Symlink(dir, alias); err != nil {
				t.Fatal(err)
			}
			reject("--save-config", append(args, "--output", stages, "--save-config", filepath.Join(alias, "stages"))...)
			reject("--yes", append(args, "--yes", "--output", plan)...)
			reject("--yes", append(args, "--yes", "--dry-run", "--output", plan)...)
			reject("--render-to", append(args, "--render-to", stages)...)
			apply := []string{"apply", plan, "--approved-digest", digest}
			reject("--output", append(apply, "--output", stages)...)
			if context == "demo-direct" {
				reject("--render-to", append(apply, "--render-to", stages)...)
				reject("--render-to", append(apply, "--render-to=")...)
			} else {
				reject("--render-to", "apply", plan)
				reject("--approved-digest", "apply", plan, "--render-to", stages, "--approved-digest=")
				reject("--render-to", apply...)
				reject("--render-to", append(apply, "--render-to=")...)
				blocked := invoke(t, store, 1, "apply", plan, "--render-to", stages)
				if blocked["reason"] != "PLAN_APPROVAL_REQUIRED" || !strings.Contains(blocked["nextAction"].(string), "--render-to "+stages) {
					t.Fatal(blocked)
				}
				invoke(t, store, 1, "apply", plan, "--approved-digest", "wrong", "--render-to", stages)
			}
			if data, err := os.ReadFile(plan); err != nil || !bytes.Equal(original, data) {
				t.Fatal("invalid arguments changed the saved plan")
			}
			for _, path := range []string{stages, store.Path} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("unexpected write to %s", path)
				}
			}
			config := filepath.Join(dir, "selection.yaml")
			invoke(t, store, 0, append(args, "--output", plan, "--save-config", config)...)
			if _, err := readSelection(config); err != nil {
				t.Fatal(err)
			}
			if !verifiedPlan(mock.Store{}, plan) {
				t.Fatal("saving the selection corrupted the plan")
			}
		})
	}
}

func TestDiscoveryBlockerDiagnostics(t *testing.T) {
	for context, reason := range map[string]string{
		"demo-openshell-denied":       "DEPENDENCY_PROVISIONING_BLOCKED",
		"demo-openshell-incompatible": "PROVIDER_CONFLICT",
	} {
		t.Run(context, func(t *testing.T) {
			m := taskUI(t, context, "manage")
			blocker := m.cluster.Capabilities.Blocker
			diagnostic := invoke(t, m.store, 1, "doctor", "--context", context)
			if diagnostic["reason"] != reason || diagnostic["dependency"] != mock.AgentSandbox ||
				diagnostic["finding"] != blocker.Message || diagnostic["nextAction"] != blocker.NextAction {
				t.Fatal(diagnostic)
			}
			m.activate("doctor")
			requireContent(t, strings.Join(strings.Fields(m.View().Content), " "), blocker.NextAction)
			path := filepath.Join(t.TempDir(), "evidence.tar.gz")
			invoke(t, m.store, 0, "support", "collect", "--context", context, "--output", path)
			evidence := invoke(t, m.store, 0, "support", "analyze", path)["evidence"].(map[string]any)
			if evidence["reason"] != reason || evidence["dependency"] != mock.AgentSandbox || evidence["nextAction"] != blocker.NextAction {
				t.Fatal(evidence)
			}
		})
	}
}
