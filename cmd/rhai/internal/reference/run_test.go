package reference

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"helm.sh/helm/v4/pkg/action"
	u "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
)

func TestPinnedInputs(t *testing.T) {
	dir := os.Getenv("RHAI_TEST_REFERENCE")
	if dir == "" {
		t.Skip("set RHAI_TEST_REFERENCE to the rendered reference directory")
	}
	files, err := readInputs(dir)
	if err != nil {
		t.Fatal(err)
	}
	var digest string
	for range 2 {
		x := execution{files: files}
		if err = x.build(context.Background()); err != nil {
			t.Fatal(err)
		}
		for _, s := range x.stages {
			t.Log(s.name, len(s.objects))
			if (s.name == "serving-crds" || s.name == "serving-webhooks") && len(s.objects) != 6 {
				t.Fatal(s.name)
			}
		}
		if digest != "" && digest != x.digest() {
			t.Fatal("unstable plan")
		}
		digest = x.digest()
	}
}

func TestTargetAndApproval(t *testing.T) {
	r := core.Inspection{IdentitySource: "ClusterVersion/version.spec.clusterID", Platform: "OpenShift", OpenShift: "4.22.26", PlatformStatus: "Available", Kubernetes: "v1.35.11", Context: "test", ClusterID: "cluster", ReadyNodes: 1,
		Gateway: core.ProviderCheck{State: "accepted class only", ClassName: "openshift-default"}, CertManager: core.ProviderCheck{State: "missing"}, Blockers: []*core.Problem{core.Block("REQUIREMENTS_PENDING", "", "")}}
	if err := Eligible(r); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*core.Inspection){
		func(r *core.Inspection) { r.Gateway.ClassName = "other" },
		func(r *core.Inspection) { r.CertManager.State = "reuse candidate" },
		func(r *core.Inspection) { r.Blockers = append(r.Blockers, core.Block("EXISTING_INSTALLATION", "", "")) },
		func(r *core.Inspection) { r.Failed = true },
		func(r *core.Inspection) { r.Platform = "Kubernetes" },
	} {
		bad := r
		change(&bad)
		if Eligible(bad) == nil {
			t.Fatal("accepted unsafe target")
		}
	}
	x := execution{plan: Plan{Cluster: "one"}}
	approved := x.digest()
	x.plan.Cluster = "two"
	x.plan.Digest = x.digest()
	if err := x.execute(t.Context(), approved, nil, nil); err == nil {
		t.Fatal("stale approval")
	}
}

func TestReadiness(t *testing.T) {
	o := object("serving.kserve.io/v1beta1", "InferenceService", models, "opt-125m")
	o.Object["status"] = map[string]any{"conditions": []any{map[string]any{"type": "Ready", "status": "True"}}}
	if ready(o) {
		t.Fatal("missing URL")
	}
	o.Object["status"].(map[string]any)["url"] = address
	if !ready(o) {
		t.Fatal("model not recognized")
	}
	hook := object("admissionregistration.k8s.io/v1", "ValidatingWebhookConfiguration", "", "example")
	hook.Object["webhooks"] = []any{map[string]any{"clientConfig": map[string]any{}}}
	if ready(hook) {
		t.Fatal("missing webhook CA accepted")
	}
}

// Exercise the real dynamic client against a local API. A failed stage must
// stop before further writes, even after successful server dry runs.
func TestStageFailure(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		if len(calls) == 2 {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","message":"private detail","reason":"Forbidden","code":403}`)
			return
		}
		_, _ = io.Copy(w, r.Body)
	}))
	defer server.Close()
	client, err := dynamic.NewForConfig(&rest.Config{Host: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	x := execution{client: client, stages: []stage{
		{name: "namespaces", objects: []*u.Unstructured{object("v1", "Namespace", "", namespace)}},
		{name: "quota", objects: []*u.Unstructured{object("v1", "ResourceQuota", namespace, "test")}},
	}}
	x.plan.Digest = x.digest()
	err = x.execute(t.Context(), x.plan.Digest, func(string) {}, nil)
	if err == nil || err.Error() != "namespaces · access denied" || len(calls) != 2 || calls[0] != "POST /api/v1/namespaces?dryRun=All" || calls[1] != "POST /api/v1/namespaces" {
		t.Fatal(err, calls)
	}
}

// Exercise all stages with real chart rendering and local API responses.
// No kubeconfig, release storage or cluster is used.
func TestReferenceSequence(t *testing.T) {
	dir := os.Getenv("RHAI_TEST_REFERENCE")
	if dir == "" {
		t.Skip("set RHAI_TEST_REFERENCE to the rendered reference directory")
	}
	files, err := readInputs(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	x := execution{files: files}
	if err = x.build(ctx); err != nil {
		t.Fatal(err)
	}
	x.plan.Digest = x.digest()
	var created []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			if r.URL.Query().Get("dryRun") == "" {
				created = append(created, r.URL.Path)
				if strings.HasSuffix(r.URL.Path, "/configmaps") && !bytes.Contains(body, []byte(x.plan.Digest)) {
					t.Error("missing digest")
				}
			}
			_, _ = w.Write(body)
			return
		}
		kind := ""
		for resource, k := range map[string]string{"certificates": "Certificate", "gateways": "Gateway", "services": "Service", "inferenceservices": "InferenceService", "customresourcedefinitions": "CustomResourceDefinition", "validatingwebhookconfigurations": "ValidatingWebhookConfiguration", "mutatingwebhookconfigurations": "MutatingWebhookConfiguration"} {
			if strings.Contains(r.URL.Path, "/"+resource+"/") {
				kind = k
			}
		}
		if kind == "" {
			t.Errorf("unexpected GET %s", r.URL.Path)
			w.WriteHeader(400)
			return
		}
		obj := object("v1", kind, "", "sample")
		obj.Object["spec"] = map[string]any{"type": "ClusterIP"}
		obj.Object["webhooks"] = []any{map[string]any{"clientConfig": map[string]any{"caBundle": "test"}}}
		var conditions []any
		for _, name := range []string{"Accepted", "Programmed", "Ready", "Established"} {
			conditions = append(conditions, map[string]any{"type": name, "status": "True"})
		}
		obj.Object["status"] = map[string]any{"conditions": conditions, "url": address}
		_ = json.NewEncoder(w).Encode(obj)
	}))
	defer server.Close()
	x.client, err = dynamic.NewForConfig(&rest.Config{Host: server.URL, QPS: 100, Burst: 100})
	if err != nil {
		t.Fatal(err)
	}
	var releases []string
	render := func(ctx context.Context, name string, mode action.DryRunStrategy) (string, error) {
		if mode == action.DryRunNone {
			releases = append(releases, name)
		}
		return x.helm(ctx, name, action.DryRunClient)
	}
	if err = x.execute(ctx, x.plan.Digest, func(string) {}, render); err != nil {
		t.Fatal(err)
	}
	if strings.Join(releases, ",") != "cert-manager,serving-issuer,inference-gateway,kserve,serving-runtimes" || len(created) != 23 || created[len(created)-1] != "/api/v1/namespaces/rhai-inference/configmaps" {
		t.Fatal(releases, created)
	}
}
