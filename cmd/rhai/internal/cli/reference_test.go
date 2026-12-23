package cli

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

func TestReferenceApprovalBoundary(t *testing.T) {
	dir := os.Getenv("RHAI_TEST_REFERENCE")
	if dir == "" {
		t.Skip("set RHAI_TEST_REFERENCE to the rendered directory")
	}
	var writes atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != "GET" {
			writes.Add(1)
			if r.Method != "POST" || r.URL.Path != "/api/v1/namespaces" {
				t.Errorf("unexpected write %s", r.URL)
			}
			if r.URL.Query().Get("dryRun") == "All" {
				_, _ = io.Copy(w, r.Body)
				return
			}
			w.WriteHeader(403)
			_, _ = io.WriteString(w, `{"kind":"Status","apiVersion":"v1","reason":"Forbidden","code":403,"message":"private diagnostics"}`)
			return
		}
		switch r.URL.Path {
		case "/apis/config.openshift.io/v1/clusterversions/version":
			_, _ = io.WriteString(w, `{"apiVersion":"config.openshift.io/v1","kind":"ClusterVersion","spec":{"clusterID":"test-cluster"}}`)
		case "/apis/gateway.networking.k8s.io/v1/gatewayclasses/openshift-default":
			_, _ = io.WriteString(w, `{"apiVersion":"gateway.networking.k8s.io/v1","kind":"GatewayClass","metadata":{"uid":"class-uid","generation":1},"spec":{"controllerName":"openshift.io/gateway-controller/v1"},"status":{"conditions":[{"type":"Accepted","status":"True","observedGeneration":1}]}}`)
		default:
			w.WriteHeader(404)
			_, _ = io.WriteString(w, `{"kind":"Status","apiVersion":"v1","reason":"NotFound","code":404}`)
		}
	}))
	defer server.Close()
	cfg := api.NewConfig()
	cfg.Clusters["fixture"] = &api.Cluster{Server: server.URL, CertificateAuthorityData: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})}
	cfg.Contexts["clean"] = &api.Context{Cluster: "fixture", AuthInfo: "admin"}
	cfg.AuthInfos["admin"] = &api.AuthInfo{}
	path := filepath.Join(t.TempDir(), "config")
	if err := clientcmd.WriteToFile(*cfg, path); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBECONFIG", path)
	r := core.Inspection{IdentitySource: "ClusterVersion/version.spec.clusterID", APIServer: server.URL, LocalTarget: core.Target{User: "admin"}, ClusterID: "test-cluster", Platform: "OpenShift", OpenShift: "4.22.26", Kubernetes: "v1.35.11", ReadyNodes: 1, PlatformStatus: "Available", CertManager: core.ProviderCheck{State: "missing"}, Gateway: core.ProviderCheck{State: "accepted class only", ClassName: "openshift-default"}, Blockers: []*core.Problem{core.Block("REQUIREMENTS_PENDING", "", "")}}
	run := func(want string, args ...string) string {
		t.Helper()
		cmd := newCommand(nil, &fakeReader{report: r}, false)
		cmd.SetArgs(append([]string{"install", "--reference", dir, "--context", "clean", "--format", "json"}, args...))
		var out bytes.Buffer
		cmd.SetOut(&out)
		err := cmd.Execute()
		var response struct {
			Result    string
			Reference struct{ ApprovalDigest string }
		}
		if json.Unmarshal(out.Bytes(), &response) != nil || response.Result != want || strings.Contains(out.String(), "private diagnostics") || (want == "review" && err != nil) || (want != "review" && !errors.Is(err, Exit(1))) {
			t.Fatal(err, out.String())
		}
		return response.Reference.ApprovalDigest
	}
	digest := run("review", "--dry-run")
	if !strings.HasPrefix(digest, "sha256:") {
		t.Fatal(digest)
	}
	run("blocked", "--approve-reference", "wrong")
	if writes.Load() != 0 {
		t.Fatal("unapproved requests")
	}
	run("interrupted", "--enable", core.InferenceBundleID, "--approve-reference", digest)
	if writes.Load() != 4 {
		t.Fatal("expected three dry runs and one create", writes.Load())
	}
}

func TestGuidedReferenceCommand(t *testing.T) {
	r := (inferenceDemo{}).Inspect(t.Context(), "demo-ocp", nil)
	if referenceReviewCommand(r) != "" {
		t.Fatal("demo offered live execution")
	}
	r.IdentitySource = "ClusterVersion/version.spec.clusterID"
	r.Context = "test target"
	r.Kubernetes = "v1.35.11"
	r.Gateway.ClassName = "openshift-default"
	r.PlatformStatus = "Available"
	m := &ui{width: 80, height: 24, noColor: true, flow: flow{context: r.Context}, live: &liveSession{report: r, ctx: t.Context()}}
	m.set(screenStatus)
	chooseStatusAction(t, m, "Select feature bundles")
	chooseStatusAction(t, m, "Review proposed installation")
	chooseStatusAction(t, m, "Print test install review command and exit")
	if m.live.printCommand != "rhai install --context='test target' --reference DIR --enable inference-serving --dry-run" {
		t.Fatal(m.live.printCommand)
	}
}
