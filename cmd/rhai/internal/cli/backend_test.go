package cli

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func fixturePath(t *testing.T, m *ui) string {
	t.Helper()
	store, ok := m.store.(mock.Store)
	if !ok {
		t.Fatalf("expected a local fixture store, got %T", m.store)
	}
	return store.Path
}

// Only operations outside this test use the normal demo store. The context,
// release and bundle do not exist in any demo fixture.
type testBackend struct {
	mock.Store
	releases []string
	calls    []string
}

func (b *testBackend) DefaultContext() string { return "test-target" }

func (b *testBackend) Clusters() ([]core.Cluster, error) {
	c, err := b.Get(b.DefaultContext())
	return []core.Cluster{c}, err
}

func (b *testBackend) Get(context string) (core.Cluster, error) {
	if context != b.DefaultContext() {
		return core.Cluster{}, core.Block("ACCESS_DENIED", "Cannot read target.", "Check access.")
	}
	return core.Cluster{
		State:     core.State{ID: "test-id", Context: context},
		APIServer: "https://test.example.org", DefaultDeployer: "direct",
		Capabilities: core.Capabilities{Actions: []string{"install"}, Recommended: "install"},
	}, nil
}

func (b *testBackend) Releases() []string { return b.releases }

func (b *testBackend) DefaultRelease(core.State, string) string {
	if len(b.releases) == 0 {
		return ""
	}
	return b.releases[0]
}

func (b *testBackend) Catalog(release string) ([]core.Bundle, error) {
	if !slices.Contains(b.releases, release) {
		return nil, core.Block("UNAVAILABLE", "Unknown release.", "Check the catalog.")
	}
	return []core.Bundle{{ID: "test-bundle", Label: "Custom bundle", Selection: "default", Components: []string{"test-component"}}}, nil
}

func (b *testBackend) Plan(c core.Cluster, r core.Request) (core.Plan, error) {
	b.calls = append(b.calls, "plan")
	return core.Plan{}, core.Block("UNAVAILABLE", r.Operation+" "+r.Release+" on "+c.ID, "Retry later.")
}

func (b *testBackend) Apply(string, core.Plan, string, string) (core.Result, error) {
	b.calls = append(b.calls, "apply")
	return core.Result{}, core.Block("APPLY_BLOCKED", "Apply blocked.", "Retry later.")
}

func (b *testBackend) Recover(string, string, string) (core.Result, error) {
	b.calls = append(b.calls, "recover")
	return core.Result{}, core.Block("RECOVERY_BLOCKED", "Recovery blocked.", "Retry later.")
}

func TestInjectedDiscoveryAndCatalog(t *testing.T) {
	b := &testBackend{Store: mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}, releases: []string{"9.1.0"}}
	status := invoke(t, b, 0, "status")
	if status["context"] != b.DefaultContext() || status["apiServer"] != "https://test.example.org" {
		t.Fatal(status)
	}
	bundles := invoke(t, b, 0, "bundles")
	items, _ := bundles["featureBundles"].([]any)
	if bundles["productVersion"] != "9.1.0" || len(items) != 1 {
		t.Fatal(bundles)
	}
	if bundle, _ := items[0].(map[string]any); bundle["id"] != "test-bundle" {
		t.Fatal(bundles)
	}
	m := ui{store: b, width: 90, height: 24}
	m.startTask("", "manage")
	requireContent(t, m.View().Content, "test-target", "https://test.example.org")
	m.activate("test-target")
	m.activate("install")
	requireContent(t, m.View().Content, "9.1.0", "[x] Custom bundle")
	m.activate("test-bundle")
	out := invoke(t, b, 1, "install", "--context", b.DefaultContext(), "--release", "9.1.0", "--yes")
	if out["reason"] != "UNAVAILABLE" || out["message"] != "install 9.1.0 on test-id" ||
		m.screen != screenBlocked || m.problem == nil || m.problem.Reason != out["reason"] || m.problem.Message != out["message"] {
		t.Fatalf("CLI %v, TUI %v, blocker %+v", out, m.screen, m.problem)
	}
	if !slices.Equal(b.calls, []string{"plan", "plan"}) {
		t.Fatalf("blocked requests retried or executed: %v", b.calls)
	}
}

func TestDiscoveryFailureDoesNotUseDemo(t *testing.T) {
	b := &testBackend{}
	out := invoke(t, b, 1, "status", "--context", "demo-direct")
	m := ui{store: b}
	m.startTask("demo-direct", "install")
	if out["reason"] != "ACCESS_DENIED" || m.screen != screenBlocked || m.problem == nil || m.problem.Reason != out["reason"] {
		t.Fatal(out, m.problem)
	}
	m.startTask("test-target", "install")
	if m.screen != screenBlocked || m.problem == nil || m.problem.Reason != "TRANSITION_PATH_UNAVAILABLE" || len(b.calls) != 0 {
		t.Fatal(m.screen, m.problem, b.calls)
	}
}

func TestInjectedExecution(t *testing.T) {
	b := &testBackend{Store: mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}}
	m := taskUI(t, "demo-direct", "install")
	m.activate("model-serving")
	if m.screen != screenReview {
		t.Fatal(m.screen)
	}
	path := filepath.Join(t.TempDir(), "plan.json")
	if err := publishPlan(path, m.plan); err != nil {
		t.Fatal(err)
	}
	m.store = b
	out := invoke(t, b, 1, "apply", path, "--context", "demo-direct", "--approved-digest", m.plan.Digest)
	applied := m.execute().(operationDone)
	if out["reason"] != "APPLY_BLOCKED" || applied.err == nil || applied.err.Error() != out["message"] {
		t.Fatal(out, applied.err)
	}
	out = invoke(t, b, 1, "resume", "--context", "demo-olm-rollback", "--run", "mig-demo-03")
	m.flow = flow{context: "demo-olm-rollback", run: "mig-demo-03", action: "resume"}
	recovered := m.recover().(operationDone)
	if out["reason"] != "RECOVERY_BLOCKED" || recovered.err == nil || recovered.err.Error() != out["message"] {
		t.Fatal(out, recovered.err)
	}
	if !slices.Equal(b.calls, []string{"apply", "apply", "recover", "recover"}) {
		t.Fatal(b.calls)
	}
}
