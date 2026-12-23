package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func invoke(t *testing.T, store Backend, wantExit int, args ...string) map[string]any {
	t.Helper()
	return invokeJSON(t, store, wantExit, append([]string{"--demo"}, args...)...)
}

func invokeJSON(t *testing.T, store Backend, wantExit int, args ...string) map[string]any {
	t.Helper()
	var out, progress bytes.Buffer
	cmd := New(store, false)
	cmd.SetOut(&out)
	cmd.SetErr(&progress)
	cmd.SetArgs(append([]string{"--format", "json"}, args...))
	err := cmd.Execute()
	if wantExit == 0 && err != nil || wantExit != 0 && !errors.Is(err, Exit(wantExit)) {
		t.Fatalf("rhai %v: exit %v, expected %d\n%s\n%s", args, err, wantExit, out.String(), progress.String())
	}
	var result map[string]any
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("rhai %v: invalid JSON: %v\n%s", args, err, out.String())
	}
	return result
}

func TestDemoMode(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KUBECONFIG", filepath.Join(dir, "missing-kubeconfig"))
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	args := []string{"install", "--context", "demo-direct", "--release", mock.LatestPatch, "--dry-run"}
	before := invoke(t, store, 0, args...)
	explicit := invokeJSON(t, store, 0, append(args, "--demo")...)
	if explicit["mock"] != true || explicit["target"] != "demo-direct" || explicit["planDigest"] == nil || explicit["planDigest"] != before["planDigest"] {
		t.Fatalf("demo mode changed the preview: %v", explicit)
	}
	unknown := invoke(t, store, 1, "status", "--demo", "--context", "not-a-fixture")
	if unknown["reason"] != "CONTEXT_NOT_FOUND" || unknown["mock"] != true {
		t.Fatalf("unexpected demo context result: %v", unknown)
	}
	if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
		t.Fatalf("demo preview wrote state: %v", err)
	}
}

func TestDemoStateIsolation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	cache, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(cache) || !strings.HasPrefix(cache, dir) {
		t.Fatalf("cannot isolate demo cache: %q, %v", cache, err)
	}
	store := mock.Store{}
	invoke(t, store, 0, "--demo", "install", "--context", "demo-direct", "--release", mock.LatestPatch, "--yes")
	status := []string{"--demo", "status", "--context", "demo-direct"}
	if got := invoke(t, store, 0, status...); got["checkpoint"] != "committed" {
		t.Fatalf("default demo state was lost: %v", got)
	}
	separate := mock.Store{Path: filepath.Join(dir, "separate.json")}
	if got := invoke(t, separate, 0, status...); got["installation"] != nil {
		t.Fatalf("custom demo state inherited the previous install: %v", got)
	}
}

func TestDemoOptOutStopsBeforePlanning(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	path := filepath.Join(dir, "plan.json")
	invoke(t, store, 0, "--demo", "install", "--context", "demo-direct", "--release", mock.GA, "--output", path)
	cmd := New(store, false)
	cmd.SetArgs([]string{"install", "--demo=false", "--context", "demo-direct", "--release", mock.GA, "--output", path})
	if err := cmd.Execute(); !errors.Is(err, Exit(1)) {
		t.Fatalf("expected demo opt-out to stop before accessing fixtures: %v", err)
	}
	if !verifiedPlan(store, path) {
		t.Fatal("opting out invalidated the existing demo plan")
	}
}

func TestStatusHintsKeepContext(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	for _, tc := range []struct{ command, hint string }{
		{"status --context demo-helm --installation missing", "rhai --demo status --context demo-helm --verbose"},
		{"doctor --context demo-olm-rollback --run missing", "rhai --demo status --context demo-olm-rollback"},
		{"resume --context demo-olm-rollback --run missing", "rhai --demo status --context demo-olm-rollback"},
		{"commit --context demo-olm-rollback --run mig-demo-03", "rhai --demo status --context demo-olm-rollback"},
		{"upgrade --context demo-olm-rollback --release 3.7.0 --dry-run", "rhai --demo status --context demo-olm-rollback"},
	} {
		blocked := invoke(t, store, 1, strings.Fields(tc.command)...)
		if blocked["nextAction"] != tc.hint {
			t.Fatalf("%s suggested %v", tc.command, blocked["nextAction"])
		}
		status := invoke(t, store, 0, strings.Fields(tc.hint)[1:]...)
		if status["context"] != blocked["context"] || status["installation"] == nil {
			t.Fatalf("hint lost the installation: %v", status)
		}
	}
}

func TestUpgradePreviewRecovery(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	for _, tc := range []struct {
		context, release, boundary string
		pause                      bool
	}{
		{"demo-olm", mock.GA, "automatic-commit", false},
		{"demo-olm", mock.GA, "explicit-commit", true},
		{"demo-argocd", mock.LatestPatch, "gitops", false},
		{"demo-helm", mock.GA, "no-op", false},
	} {
		args := []string{"upgrade", "--context", tc.context, "--release", tc.release, "--dry-run"}
		if tc.context == "demo-olm" {
			args[0] = "convert"
		}
		if tc.pause {
			args = append(args, "--pause")
		}
		got := invoke(t, store, 0, args...)
		if got["recoveryClass"] != "in_place" || got["pauseBeforeCommit"] != tc.pause || got["rollbackBoundary"] != tc.boundary {
			t.Fatalf("%v returned unexpected recovery settings: %v", args, got)
		}
	}
}

func TestSavedPlanLifecycle(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	plan := filepath.Join(dir, "install.json")
	preview := invoke(t, store, 0, "install", "--context", "demo-direct", "--release", mock.GA,
		"--enable", "optimized-inference", "--dry-run", "--output", plan)
	if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
		t.Fatalf("preview touched fixture state: %v", err)
	}
	digest := preview["planDigest"].(string)
	alternatePath := filepath.Join(dir, "alternate.json")
	alternate := invoke(t, store, 0, "install", "--context", "demo-direct", "--release", mock.LatestPatch,
		"--enable", "model-serving", "--dry-run", "--output", alternatePath)
	for _, test := range []struct {
		context, approve, reason string
	}{
		{"demo-direct", "", "PLAN_APPROVAL_REQUIRED"},
		{"demo-direct", "sha256:wrong", "PLAN_DIGEST_MISMATCH"},
		{"demo-helm", digest, "CLUSTER_ID_MISMATCH"},
	} {
		args := []string{"apply", plan, "--context", test.context}
		if test.approve != "" {
			args = append(args, "--approved-digest", test.approve)
		}
		if result := invoke(t, store, 1, args...); result["reason"] != test.reason {
			t.Errorf("wrong blocker: %v", result)
		}
	}
	if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
		t.Fatalf("rejected apply touched fixture state: %v", err)
	}
	args := []string{"apply", plan, "--context", "demo-direct", "--approved-digest", digest}
	installed := invoke(t, store, 0, args...)
	if installed["checkpoint"] != "committed" || installed["approvalMode"] != "external" {
		t.Fatalf("unexpected committed result: %v", installed)
	}
	if repeated := invoke(t, store, 0, args...); repeated["runId"] != installed["runId"] {
		t.Fatalf("repeated apply created another run: %v", repeated)
	}
	stale := invoke(t, store, 1, "apply", alternatePath, "--context", "demo-direct",
		"--approved-digest", alternate["planDigest"].(string))
	if stale["reason"] != "PLAN_STALE" {
		t.Fatalf("expected stale plan blocker: %v", stale)
	}
}

func TestProvisioningIntentAndGitOpsPreview(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	args := []string{"upgrade", "--context", "demo-openshell", "--release", mock.GA, "--enable", "agent-ops"}
	blocked := invoke(t, store, 1, append(args, "--yes")...)
	if blocked["reason"] != "DEPENDENCY_PROVISIONING_REQUIRED" {
		t.Fatalf("--yes bypassed dependency choice: %v", blocked)
	}
	reuse := invoke(t, store, 0, "upgrade", "--context", "demo-openshell-reuse", "--release", mock.GA,
		"--enable", "agent-ops", "--dry-run")
	dependencies := reuse["dependencies"].([]any)
	provider := dependencies[len(dependencies)-1].(map[string]any)
	if provider["action"] != "reuse" || provider["owner"] != "external" || provider["access"] != nil {
		t.Fatalf("existing provider should retain its owner: %v", provider)
	}
	config := filepath.Join(dir, "selection.yaml")
	if err := os.WriteFile(config, []byte("dependencyProvisioning:\n  agent-sandbox-api: allow-install\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for context, reason := range map[string]string{
		"demo-openshell-denied":       "DEPENDENCY_PROVISIONING_BLOCKED",
		"demo-openshell-incompatible": "PROVIDER_CONFLICT",
	} {
		result := invoke(t, store, 1, "upgrade", "--context", context, "--release", mock.GA,
			"--enable", "agent-ops", "--config", config, "--dry-run")
		if result["reason"] != reason {
			t.Fatalf("%s: %v", context, result)
		}
	}
	planPath := filepath.Join(dir, "gitops-plan.json")
	renderedDir := filepath.Join(dir, "gitops")
	preview := invoke(t, store, 0, append(args, "--config", config, "--deployer", "argocd", "--dry-run", "--output", planPath)...)
	invoke(t, store, 0, "apply", planPath, "--approved-digest", preview["planDigest"].(string), "--render-to", renderedDir)
	description, err := os.ReadFile(filepath.Join(renderedDir, "stage-preview.json"))
	if err != nil || !strings.Contains(string(description), "verify-provider-ready") {
		t.Fatalf("missing provider readiness stage: %v\n%s", err, description)
	}
	var stages struct{ Plan core.Plan }
	if err := json.Unmarshal(description, &stages); err != nil {
		t.Fatal(err)
	}
	if err := mock.Verify(stages.Plan, preview["planDigest"].(string)); err != nil {
		t.Fatal(err)
	}
	var access *core.ProvisioningAccess
	for _, dep := range stages.Plan.Payload.Dependencies {
		if dep.ID == mock.AgentSandbox {
			access = dep.Access
		}
	}
	if access == nil || access.ExecutionIdentity != "stage service account rhai-dependency-provider" ||
		access.Verb != "create" || access.Namespace != "openshift-operators" ||
		access.Resource != "subscriptions" || access.APIGroup != "operators.coreos.com" || access.Name != "agent-sandbox-operator" {
		t.Fatalf("missing stage access details: %+v", access)
	}
	access.Verb = "update"
	if mock.Verify(stages.Plan, stages.Plan.Digest) == nil {
		t.Fatal("changing a permission must invalidate approval")
	}
	if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
		t.Fatalf("preview or render touched fixture state: %v", err)
	}
}

func TestGuidedProvisioningMatchesHeadlessPlan(t *testing.T) {
	m := taskUI(t, "demo-openshell", "upgrade")
	m.activate(mock.GA)
	if !m.selected["agent-ops"] || m.selected["agent-sandboxing"] {
		t.Fatalf("unexpected adoption defaults: %v", m.selected)
	}
	m.activate("agent-ops")
	if m.screen != screenProvision {
		t.Fatalf("expected the provider choice, got screen %v", m.screen)
	}
	m.activate("reuse-only")
	if m.screen != screenBlocked {
		t.Fatalf("expected the administrator prerequisite, got screen %v", m.screen)
	}
	m.activate("reconsider")
	m.activate("allow-install")
	if m.screen != screenReview {
		t.Fatalf("expected plan review, got screen %v", m.screen)
	}
	config := filepath.Join(t.TempDir(), "adoption.yaml")
	if err := os.WriteFile(config, []byte("dependencyProvisioning:\n  agent-sandbox-api: allow-install\n"), 0600); err != nil {
		t.Fatal(err)
	}
	preview := invoke(t, m.store, 0, "upgrade", "--context", "demo-openshell", "--release", mock.GA,
		"--enable", "agent-ops", "--config", config, "--dry-run")
	if preview["planDigest"] != m.plan.Digest {
		t.Fatalf("headless and guided plans differ: %v vs %s", preview, m.plan.Digest)
	}
	if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
		t.Fatal("planning touched fixture state")
	}
}

func TestOpenShellRollback(t *testing.T) {
	for _, tc := range []struct{ context, summary, owner string }{
		{"demo-openshell", "Remove Agent Sandbox created by this run", ""},
		{"demo-openshell-reuse", "Keep Agent Sandbox installed", "external"},
	} {
		t.Run(tc.context, func(t *testing.T) {
			store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
			paused := invoke(t, store, 0, "upgrade", "--context", tc.context, "--release", mock.GA,
				"--config", "../../examples/two-bundle-pilot.yaml", "--pause", "--yes")
			c, err := store.Get(tc.context)
			if err != nil || c.Provider == "" || paused["checkpoint"] != "verified" {
				t.Fatalf("expected verified adoption with provider: %+v %v", c, err)
			}
			requireContent(t, recoverySummary(c, "rollback"), tc.summary)
			preview := invoke(t, store, 0, "rollback", "--context", tc.context, "--run", c.Run.ID, "--dry-run")
			deps := preview["dependencies"].([]any)
			want := "retain"
			if tc.owner == "" {
				want = "remove"
			}
			if len(deps) != 1 || deps[0].(map[string]any)["id"] != mock.AgentSandbox || deps[0].(map[string]any)["action"] != want {
				t.Fatal(preview)
			}
			after, err := store.Get(tc.context)
			if err != nil || after.Provider != c.Provider || after.Run.Checkpoint != "verified" {
				t.Fatal("preview changed the pending run", err)
			}
			invoke(t, store, 0, "rollback", "--context", tc.context, "--run", paused["runId"].(string))
			c, err = store.Get(tc.context)
			if err != nil || c.Provider != tc.owner || c.Installation == nil || c.Installation.Manager != "standalone Helm" {
				t.Fatalf("unexpected state after rollback: %+v %v", c, err)
			}
			if tc.owner == "" {
				retry := invoke(t, store, 1, "upgrade", "--context", tc.context, "--release", mock.GA, "--enable", "agent-ops", "--dry-run")
				if retry["reason"] != "DEPENDENCY_PROVISIONING_REQUIRED" {
					t.Fatalf("retry should require provisioning consent: %v", retry)
				}
			}
		})
	}
}

func TestOLMHandoffRecovery(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	paused := invoke(t, store, 0, "convert", "--context", "demo-olm", "--release", mock.GA,
		"--pause", "--yes")
	if paused["checkpoint"] != "verified" {
		t.Fatalf("wanted verified checkpoint: %v", paused)
	}
	id := paused["runId"].(string)
	committed := invoke(t, store, 0, "commit", "--context", "demo-olm", "--run", id)
	if committed["checkpoint"] != "committed" {
		t.Fatalf("commit did not advance checkpoint: %v", committed)
	}
	invoke(t, store, 1, "rollback", "--context", "demo-olm", "--run", id)
	patch := invoke(t, store, 0, "upgrade", "--context", "demo-olm", "--release", mock.LatestPatch, "--dry-run")
	if patch["sourceRelease"] != mock.GA || patch["targetRelease"] != mock.LatestPatch {
		t.Fatalf("unexpected patch after OLM handoff: %v", patch)
	}
	fault := invoke(t, store, 1, "doctor", "--context", "demo-olm-rollback", "--run", "mig-demo-03")
	if fault["reason"] != "TARGET_APPLY_FAILED" {
		t.Fatalf("unexpected diagnosis: %v", fault)
	}
	rollback := invoke(t, store, 0, "rollback", "--context", "demo-olm-rollback", "--run", "mig-demo-03")
	if rollback["checkpoint"] != "rolled_back" {
		t.Fatalf("rollback did not restore the checkpoint: %v", rollback)
	}
}

func TestKServePatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		want []any
	}{
		{"kserve.yaml", []any{"model-serving", "optimized-inference"}},
		{"two-bundle-pilot.yaml", []any{"agent-ops", "model-serving"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
			invoke(t, store, 0, "install", "--context", "demo-direct", "--release", mock.GA, "--config", "../../examples/"+tc.name, "--yes")
			preview := invoke(t, store, 0, "upgrade", "--context", "demo-direct", "--release", mock.LatestPatch, "--dry-run")
			if preview["sourceRelease"] != mock.GA || preview["targetRelease"] != mock.LatestPatch ||
				!slices.Equal(preview["requestedFeatureBundles"].([]any), tc.want) ||
				!slices.Equal(preview["changes"].([]any), []any{"Update KServe · retain other selected components"}) {
				t.Fatalf("unexpected KServe patch plan: %v", preview)
			}
		})
	}
}

func TestInstallationIDForAutomation(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	invoke(t, store, 0, "install", "--context", "demo-direct", "--release", mock.GA, "--yes")
	for _, context := range []string{"demo-direct", "demo-helm"} {
		status := invoke(t, store, 0, "status", "--context", context, "--installation", "rhoai-default")
		if status["installation"].(map[string]any)["id"] != "rhoai-default" {
			t.Fatalf("missing installation ID for %s: %v", context, status)
		}
		plan := invoke(t, store, 0, "upgrade", "--context", context, "--installation", "rhoai-default", "--release", mock.LatestPatch, "--dry-run")
		if plan["installationId"] != "rhoai-default" {
			t.Fatalf("missing plan installation ID: %v", plan)
		}
	}
	if result := invoke(t, store, 1, "status", "--context", "demo-helm", "--installation", "unknown"); result["reason"] != "INSTALLATION_NOT_FOUND" {
		t.Fatalf("unexpected selector result: %v", result)
	}
}

func TestFeatureBundleDiscovery(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	for _, tc := range []struct {
		filter string
		count  int
	}{{"", 18}, {"OpEnShElL", 2}, {"Agent Ops", 1}, {"agent-ops", 1}, {"missing", 0}} {
		args := []string{"bundles", "--filter", tc.filter}
		got := invoke(t, store, 0, args...)
		matches, ok := got["featureBundles"].([]any)
		if !ok || len(matches) != tc.count {
			t.Fatalf("filter %q returned %v", tc.filter, got)
		}
		cmd := New(store, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"--demo"}, args...))
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		switch tc.count {
		case 0:
			requireContent(t, out.String(), "No matching bundles")
		case 18:
			requireContent(t, out.String(), "Requires model-serving", "Technology Preview")
		default:
			requireContent(t, out.String(), "agent-ops", "openshell")
			if strings.Contains(out.String(), "model-serving") || strings.Contains(out.String(), "openshell-companion") {
				t.Fatal(out.String())
			}
		}
	}
}

func TestVersionReportsBuildAndPlanSchema(t *testing.T) {
	store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
	got := invoke(t, store, 0, "version")
	if got["version"] != buildInfo.Version || got["commit"] != buildInfo.Commit || got["platform"] != buildInfo.Platform ||
		got["planSchemaVersion"] != float64(1) || got["mock"] != true {
		t.Fatalf("unexpected version response: %v", got)
	}
}
