package live_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/cli"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/live"
)

const (
	clusterVersion = "/apis/config.openshift.io/v1/clusterversions/version"
	namespace      = "/api/v1/namespaces/kube-system"
	olm            = "/apis/operators.coreos.com/v1alpha1/"
	nodes          = "/api/v1/nodes"
	groupsPath     = "/apis"
)

func responses(openshift bool) map[string]string {
	api := map[string]string{
		"/apis/apiextensions.k8s.io/v1/customresourcedefinitions": `{"kind":"PartialObjectMetadataList","items":[]}`,
		"/apis/apps/v1/deployments":                               `{"items":[]}`,
		"/apis/gateway.networking.k8s.io/v1/gatewayclasses":       `{"items":[]}`,
		"/version":           `{"gitVersion":"v1.36.1"}`,
		groupsPath:           `{"groups":[{"name":"apps"}]}`,
		nodes:                `{"items":[{"metadata":{"name":"n","labels":{"kubernetes.io/os":"linux","kubernetes.io/arch":"amd64"}},"status":{"conditions":[{"type":"Ready","status":"True"}],"allocatable":{"cpu":"3500m","memory":"8Gi"}}}]}`,
		"/api/v1/secrets":    `{"kind":"PartialObjectMetadataList","items":[]}`,
		"/api/v1/configmaps": `{"kind":"PartialObjectMetadataList","items":[]}`,
	}
	if openshift {
		api[clusterVersion] = `{"spec":{"clusterID":"ocp-test"},"status":{"desired":{"version":"4.22.1"},"history":[{"state":"Completed","version":"4.22.1"}]}}`
		api[groupsPath] = `{"groups":[{"name":"apps"},{"name":"config.openshift.io"},{"name":"operators.coreos.com"}]}`
		api[olm+"subscriptions"] = `{"items":[]}`
		api[olm+"clusterserviceversions"] = `{"items":[]}`
	} else {
		api[namespace] = `{"metadata":{"uid":"namespace-uid"}}`
	}
	return api
}

func serve(t *testing.T, endpoints map[string]string) *atomic.Int32 {
	t.Helper()
	count := &atomic.Int32{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer test-only" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Path == "/api/v1/secrets" || r.URL.Path == "/api/v1/configmaps" {
			if r.Header.Get("Accept") != "application/json;as=PartialObjectMetadataList;g=meta.k8s.io;v=v1" {
				t.Error("requested object contents")
			}
			if r.URL.Path == "/api/v1/secrets" && r.URL.Query().Get("labelSelector") != "owner=helm" {
				t.Error("missing Helm filter")
			}
		}
		key := r.URL.Path
		if page := r.URL.Query().Get("continue"); page != "" {
			key += "/" + page
		}
		body, ok := endpoints[key]
		if !ok {
			t.Errorf("unexpected API %s", key)
			w.WriteHeader(500)
			return
		}
		switch body {
		case "denied":
			http.Error(w, "sensitive server text", http.StatusForbidden)
		case "missing":
			http.Error(w, "missing", http.StatusNotFound)
		case "unavailable":
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		}
	}))
	t.Cleanup(server.Close)
	cfg := fmt.Sprintf(`apiVersion: v1
kind: Config
current-context: demo-helm
clusters:
- name: test
  cluster:
    server: %s
    insecure-skip-tls-verify: true
users:
- name: tester
  user:
    token: test-only
contexts:
- name: demo-helm
  context: {cluster: test, user: tester}
- name: alternate
  context: {cluster: test, user: tester, namespace: sandbox}
`, server.URL)
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBECONFIG", path)
	return count
}

func TestPlatforms(t *testing.T) {
	for _, test := range []struct{ platform, version, id string }{{"OpenShift", "4.22.1", "ocp-test"}, {"Kubernetes", "v1.36.1", "namespace-uid"}} {
		t.Run(test.platform, func(t *testing.T) {
			calls := serve(t, responses(test.platform == "OpenShift"))
			c := live.Client{}
			targets, p := c.Contexts()
			if p != nil || len(targets) != 2 || !targets[1].Current || targets[0].Name != "alternate" || calls.Load() != 0 {
				t.Fatal(targets, p)
			}
			if targets[0].Namespace != "sandbox" || targets[1].Namespace != "default" || targets[0].Cluster != "test" || targets[0].User != "tester" {
				t.Fatal(targets)
			}
			if r := c.Inspect(t.Context(), "absent", nil); !r.Failed || calls.Load() != 0 {
				t.Fatal(r)
			}
			r := c.Inspect(t.Context(), "", nil)
			if r.Eligibility() != "incomplete" || r.Context != "demo-helm" || r.ClusterID != test.id || r.Platform != test.platform || r.ReadyNodes != 1 || r.CPU != "3500m" || r.Memory != "8Gi" {
				t.Fatalf("%+v", r)
			}
			c.Requirements = &live.Requirements{Platform: test.platform, Versions: []string{test.version}}
			if got := c.Inspect(t.Context(), "alternate", nil); got.Eligibility() != "eligible" || got.Context != "alternate" {
				t.Fatalf("%+v", got)
			}
			c.Requirements.Versions = []string{"different"}
			if got := c.Inspect(t.Context(), "", nil); got.Eligibility() != "blocked" {
				t.Fatal(got)
			}
		})
	}
}

func TestEmptyMetadataList(t *testing.T) {
	api := responses(true)
	api["/api/v1/secrets"] = `{"kind":"PartialObjectMetadataList","apiVersion":"meta.k8s.io/v1","metadata":{"resourceVersion":"123"},"items":null}`
	serve(t, api)
	r := (live.Client{}).Inspect(t.Context(), "", nil)
	if r.Failed || r.Eligibility() != "incomplete" || len(r.Blockers) != 1 || r.Blockers[0].Reason != "REQUIREMENTS_PENDING" {
		t.Fatal(r)
	}
}

func TestDiscoveryFailures(t *testing.T) {
	for _, tc := range []struct{ path, body, reason string }{
		{clusterVersion, "denied", "ACCESS_DENIED"}, {clusterVersion, "missing", "API_UNAVAILABLE"},
		{clusterVersion, "{}", "DISCOVERY_INCOMPLETE"}, {groupsPath, "unavailable", "DISCOVERY_INCOMPLETE"},
		{groupsPath, `{"groups":[{"name":"apps"},{"name":"route.openshift.io"}]}`, "DISCOVERY_INCOMPLETE"},
		{nodes, "{}", "DISCOVERY_INCOMPLETE"},
		{nodes, `{"items":null}`, "DISCOVERY_INCOMPLETE"},
		{"/api/v1/secrets", `{"kind":"PartialObjectMetadataList"}`, "DISCOVERY_INCOMPLETE"},
		{"/api/v1/secrets", `{"kind":"SecretList","items":null}`, "DISCOVERY_INCOMPLETE"},
		{"/api/v1/secrets", `{"kind":"PartialObjectMetadataList","items":{}}`, "DISCOVERY_INCOMPLETE"},
		{nodes, strings.Replace(responses(true)[nodes], "allocatable", "capacity", 1), "DISCOVERY_INCOMPLETE"}, {"/api/v1/secrets", "denied", "ACCESS_DENIED"},
		{"/api/v1/secrets", `{"kind":"SecretList","items":[]}`, "DISCOVERY_INCOMPLETE"},
		{olm + "subscriptions", "missing", "API_UNAVAILABLE"},
		{namespace, "denied", "ACCESS_DENIED"},
	} {
		t.Run(tc.path+"-"+tc.reason, func(t *testing.T) {
			api := responses(tc.path != namespace)
			api[tc.path] = tc.body
			serve(t, api)
			r := (live.Client{}).Inspect(t.Context(), "", nil)
			data, _ := json.Marshal(r)
			if !r.Failed || r.Eligibility() != "unknown" || r.Blockers[0].Reason != tc.reason || strings.Contains(string(data), "sensitive") || strings.Contains(string(data), "test-only") {
				t.Fatal(string(data))
			}
		})
	}
}

func TestFreshInstallBlockers(t *testing.T) {
	for _, kind := range []string{"cordoned", "arm64", "unready", "dsc", "dsci", "subscription", "csv", "helm", "journal", "metadata-page"} {
		t.Run(kind, func(t *testing.T) {
			api := responses(true)
			switch kind {
			case "cordoned":
				api[nodes] = strings.Replace(api[nodes], `"status":{`, `"spec":{"unschedulable":true},"status":{`, 1)
			case "arm64":
				api[nodes] = strings.ReplaceAll(api[nodes], "amd64", "arm64")
			case "unready":
				api[nodes] = strings.ReplaceAll(api[nodes], "True", "False")
			case "dsc", "dsci":
				group, plural := "datasciencecluster.opendatahub.io", "datascienceclusters"
				if kind == "dsci" {
					group, plural = "dscinitialization.opendatahub.io", "dscinitializations"
				}
				api[groupsPath] = strings.Replace(api[groupsPath], "]}", `,{"name":"`+group+`","preferredVersion":{"version":"v1"}}]}`, 1)
				api["/apis/"+group+"/v1/"+plural] = `{"items":[{"metadata":{"name":"existing"}}]}`
			case "subscription":
				api[olm+"subscriptions"] = `{"items":[{"metadata":{"name":"test"},"spec":{"name":"rhods-operator"}}]}`
			case "csv":
				api[olm+"clusterserviceversions"] = `{"items":[{"metadata":{"name":"rhods-operator.v3.6.1"}}]}`
			case "helm":
				api["/api/v1/secrets"] = `{"kind":"PartialObjectMetadataList","items":[{"metadata":{"name":"sh.helm.release.v1.kserve.v1","labels":{"owner":"helm","name":"kserve"}}}]}`
			case "journal", "metadata-page":
				key := "/api/v1/configmaps"
				if kind == "metadata-page" {
					api[key] = `{"kind":"PartialObjectMetadataList","metadata":{"continue":"more"},"items":null}`
					key += "/more"
				}
				api[key] = `{"kind":"PartialObjectMetadataList","items":[{"metadata":{"name":"rhai-run-abc"}}]}`
			}
			serve(t, api)
			r := (live.Client{}).Inspect(t.Context(), "", nil)
			if r.Eligibility() != "blocked" || len(r.Blockers) != 2 {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestCustomerOwnedOperator(t *testing.T) {
	dep := live.Provider{Package: "test-operator", Namespace: "test-ns", Channel: "stable", APIs: []string{"test.io/v1/widgets"}}
	client := live.Client{Requirements: &live.Requirements{Platform: "OpenShift", Versions: []string{"4.22.1"}, Providers: []live.Provider{dep}}}
	for _, state := range []string{"missing", "no-olm", "ready"} {
		ready := state == "ready"
		api := responses(true)
		if state == "no-olm" {
			api[groupsPath] = `{"groups":[{"name":"apps"},{"name":"config.openshift.io"}]}`
			delete(api, olm+"subscriptions")
			delete(api, olm+"clusterserviceversions")
		}
		api["/apis/test.io/v1"] = "missing"
		if ready {
			api[olm+"subscriptions"] = `{"items":[{"metadata":{"name":"test","namespace":"test-ns"},"spec":{"name":"test-operator","channel":"stable"},"status":{"installedCSV":"installed"}}]}`
			api[olm+"clusterserviceversions"] = `{"items":[{"metadata":{"name":"installed","namespace":"test-ns"},"status":{"phase":"Succeeded"}}]}`
			api["/apis/test.io/v1"] = `{"resources":[{"name":"widgets"}]}`
		}
		serve(t, api)
		got := client.Inspect(t.Context(), "alternate", nil)
		if ready {
			if got.Eligibility() != "eligible" {
				t.Fatal(got)
			}
			continue
		}
		if got.Eligibility() != "blocked" {
			t.Fatal(got)
		}
		for _, s := range []string{dep.Package, dep.Channel, dep.Namespace, dep.APIs[0]} {
			if !strings.Contains(got.Blockers[0].NextAction, s) {
				t.Fatal(got)
			}
		}
	}
}

func TestNativeTargetSkipsOpenShiftBindings(t *testing.T) {
	serve(t, responses(false))
	c := live.Client{Requirements: &live.Requirements{Platform: "OpenShift", Versions: []string{"4.22.1"}, Providers: []live.Provider{{Package: "ocp-only"}}}}
	got := c.Inspect(t.Context(), "", nil)
	if got.Eligibility() != "blocked" || len(got.Blockers) != 1 || got.Blockers[0].Reason != "UNSUPPORTED_VERSION" {
		t.Fatal(got)
	}
}

const operatorPath = "/apis/config.openshift.io/v1/clusteroperators"

const insightsWarning = `{"items":[{"metadata":{"name":"insights"},"status":{"conditions":[{"type":"Available","status":"False","reason":"NotAuthorized","lastTransitionTime":"2026-12-12T13:32:51Z"},{"type":"Degraded","status":"True","reason":"NotAuthorized"}]}},{"metadata":{"name":"network"},"status":{"conditions":[{"type":"Available","status":"True"},{"type":"Degraded","status":"False"}]}}]}`

func TestInstallationEvidence(t *testing.T) {
	for _, tc := range []struct{ state, want string }{
		{"installed", "Ready"}, {"wrong namespace", "Unknown"}, {"wrong CSV", "Unknown"}, {"missing DSC", "Unknown"}, {"unready DSC", "Not ready"}, {"failed operator", "Not ready"}, {"ambiguous", "Unknown"}, {"copied", "Unknown"},
	} {
		t.Run(tc.state, func(t *testing.T) {
			api := responses(true)
			api[operatorPath] = insightsWarning
			api[clusterVersion] = strings.Replace(api[clusterVersion], `"desired":`, `"conditions":[{"type":"Failing","status":"True","reason":"ClusterOperatorNotAvailable"},{"type":"Available","status":"True"}],"desired":`, 1)
			for group, plural := range map[string]string{"datasciencecluster.opendatahub.io": "datascienceclusters", "dscinitialization.opendatahub.io": "dscinitializations"} {
				api[groupsPath] = strings.Replace(api[groupsPath], "]}", `,{"name":"`+group+`","preferredVersion":{"version":"v1"}}]}`, 1)
				path := "/apis/" + group + "/v1/" + plural
				api[path] = `{"items":[{"metadata":{"name":"existing"},"status":{"phase":"Ready"}}]}`
				if plural == "datascienceclusters" {
					switch tc.state {
					case "missing DSC":
						api[path] = `{"items":[]}`
					case "unready DSC":
						api[path] = strings.ReplaceAll(api[path], "Ready", "Failed")
					}
				}
			}
			sub := `{"metadata":{"name":"operator","namespace":"ns"},"spec":{"name":"rhods-operator"},"status":{"installedCSV":"rhods-operator.v3.6.0"}}`
			csv := `{"metadata":{"name":"rhods-operator.v3.6.0","namespace":"ns"},"spec":{"version":"3.6.0"},"status":{"phase":"Succeeded"}}`
			switch tc.state {
			case "wrong namespace":
				csv = strings.ReplaceAll(csv, `"ns"`, `"other"`)
			case "wrong CSV":
				sub = strings.ReplaceAll(sub, "3.6.0", "3.7.0")
			case "failed operator":
				csv = strings.ReplaceAll(csv, "Succeeded", "Failed")
			case "ambiguous":
				sub += "," + sub
			case "copied":
				csv = strings.Replace(csv, `"metadata":{`, `"metadata":{"labels":{"olm.copiedFrom":"another"},`, 1)
			}
			api[olm+"subscriptions"] = `{"items":[` + sub + `]}`
			api[olm+"clusterserviceversions"] = `{"items":[` + csv + `]}`
			serve(t, api)
			var stages []string
			r := (live.Client{}).Inspect(t.Context(), "", func(s string) { stages = append(stages, s) })
			if r.Eligibility() != "blocked" || r.Installation == nil || r.Installation.Readiness != tc.want || r.PlatformStatus != "Available" || r.PlatformWarning != "ClusterOperatorNotAvailable" {
				t.Fatalf("incorrect observation %+v %+v", r, r.Installation)
			}
			if len(r.OperatorWarnings) != 1 || r.OperatorWarnings[0].Requirement != "unknown" {
				t.Fatal(r.OperatorWarnings)
			}
			if tc.state == "installed" && (r.Installation.Manager != "OLM" || r.Installation.OperatorVersion != "3.6.0" || r.Installation.Product != "OpenShift AI" || len(r.Blockers) != 5) {
				t.Fatalf("%+v", r.Installation)
			}
			if tc.state == "installed" {
				if r.Installation.OperatorNamespace != "ns" || len(r.Records) != 4 {
					t.Fatalf("unexpected installation metadata %+v, %+v", r.Installation, r.Records)
				}
				for _, rec := range r.Records {
					switch rec.Kind {
					case "dscinitializations", "datascienceclusters":
						if rec.Name != "existing" || rec.Namespace != "" {
							t.Fatal(rec)
						}
					case "OLM Subscription", "ClusterServiceVersion":
						if rec.Namespace != "ns" || rec.Name == "" {
							t.Fatal(rec)
						}
					default:
						t.Fatal(rec)
					}
				}
			}
			if r.Installation.Manager == "" && r.Installation.OperatorNamespace != "" {
				t.Fatal("unverified operator namespace")
			}
			if len(stages) != 6 || stages[0] != "Connecting to the API server" || stages[5] != "Checking Helm and installer records" {
				t.Fatal(stages)
			}
		})
	}
}

func TestOperatorWarningImpact(t *testing.T) {
	for _, tc := range []struct {
		name, body, required, eligibility string
		failing                           bool
	}{
		{"advisory", insightsWarning, "", "eligible", true},
		{"unrelated", insightsWarning, "network", "eligible", false},
		{"required", insightsWarning, "insights", "blocked", false},
		{"missing", insightsWarning, "storage", "blocked", false},
		{"unknown", `{"items":[{"metadata":{"name":"network"}}]}`, "network", "blocked", false},
		{"optional denied", "denied", "", "eligible", true},
		{"required denied", "denied", "network", "unknown", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := responses(true)
			if tc.failing {
				api[clusterVersion] = strings.Replace(api[clusterVersion], `"desired":`, `"conditions":[{"type":"Failing","status":"True","reason":"ClusterOperatorNotAvailable"}],"desired":`, 1)
			}
			api[operatorPath] = tc.body
			serve(t, api)
			req := &live.Requirements{Platform: "OpenShift", Versions: []string{"4.22.1"}}
			if tc.required != "" {
				req.RequiredOperators = []string{tc.required}
			}
			r := (live.Client{Requirements: req}).Inspect(t.Context(), "", nil)
			if r.Eligibility() != tc.eligibility || !r.HasWarnings() {
				t.Fatalf("%+v", r)
			}
			if tc.body == insightsWarning {
				w := r.OperatorWarnings[0]
				want := "optional"
				if tc.required == "insights" {
					want = "required"
				}
				if w.Name != "insights" || w.State != "unavailable" || w.Reason != "NotAuthorized" || w.LastTransitionTime != "2026-12-12T13:32:51Z" || string(w.Requirement) != want {
					t.Fatal(w)
				}
			}
			if tc.name == "optional denied" && (r.OperatorLookupError == nil || r.OperatorLookupError.Reason != "ACCESS_DENIED") {
				t.Fatal(r)
			}
			if tc.eligibility == "blocked" && r.Blockers[0].Reason != "REQUIRED_OPERATOR_NOT_READY" {
				t.Fatal(r)
			}
		})
	}
}

func TestWorkerReadinessAndCapacity(t *testing.T) {
	api := responses(false)
	api[nodes] = `{"items":[
        {"metadata":{"name":"worker","labels":{"node-role.kubernetes.io/worker":"","kubernetes.io/os":"linux","kubernetes.io/arch":"amd64"}},"status":{"conditions":[{"type":"Ready","status":"True"}],"allocatable":{"cpu":"2","memory":"4Gi"}}},
        {"metadata":{"name":"offline","labels":{"node-role.kubernetes.io/worker":""}},"status":{"conditions":[{"type":"Ready","status":"False"}]}},
        {"metadata":{"name":"cordoned","labels":{"node-role.kubernetes.io/worker":"","kubernetes.io/os":"linux","kubernetes.io/arch":"amd64"}},"spec":{"unschedulable":true},"status":{"conditions":[{"type":"Ready","status":"True"}]}},
        {"metadata":{"name":"control-plane","labels":{"node-role.kubernetes.io/control-plane":"","kubernetes.io/os":"linux","kubernetes.io/arch":"amd64"}},"status":{"conditions":[{"type":"Ready","status":"True"}],"allocatable":{"cpu":"3","memory":"8Gi"}}}
    ]}`
	serve(t, api)
	r := (live.Client{}).Inspect(t.Context(), "", nil)
	if r.Failed || r.Workers != 3 || r.ReadyWorkers != 2 || r.TotalNodes != 4 || r.TotalReadyNodes != 3 || r.ReadyNodes != 2 || r.CPU != "5" || r.Memory != "12Gi" {
		t.Fatalf("%+v", r)
	}
}

func TestInferenceAPIDiscovery(t *testing.T) {
	const path = "/apis/cert-manager.io/v1"
	const partial = `{"groupVersion":"cert-manager.io/v1","resources":[{"name":"issuers","namespaced":true},{"name":"clusterissuers","namespaced":true},{"name":"certificates","namespaced":true}]}`
	for _, tc := range []struct{ name, reply, reason string }{
		{"wrong scope", partial, ""},
		{"denied", "denied", "ACCESS_DENIED"},
		{"disappeared", "missing", "API_UNAVAILABLE"},
		{"malformed", `{}`, "DISCOVERY_INCOMPLETE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := responses(false)
			api[groupsPath] = `{"groups":[{"name":"apps"},{"name":"cert-manager.io"},{"name":"gateway.networking.k8s.io"}]}`
			api[path] = tc.reply
			api["/apis/gateway.networking.k8s.io/v1"] = `{"groupVersion":"gateway.networking.k8s.io/v1","resources":[{"name":"httproutes","namespaced":true},{"name":"gatewayclasses","namespaced":false},{"name":"gateways","namespaced":true}]}`
			serve(t, api)
			r := (live.Client{}).Inspect(t.Context(), "", nil)
			if tc.reason != "" {
				if !r.Failed || r.Eligibility() != "unknown" || r.Blockers[0].Reason != tc.reason {
					t.Fatalf("%+v", r)
				}
				return
			}
			if r.Eligibility() != "incomplete" || strings.Join(r.ServedAPIs["cert-manager.io/v1"], ",") != "certificates,issuers" || strings.Join(r.ServedAPIs["gateway.networking.k8s.io/v1"], ",") != "gatewayclasses,gateways,httproutes" {
				t.Fatalf("%+v", r)
			}
		})
	}
}

// Exercise Cobra, kubeconfig selection, GET-only discovery and the shared
// preview together. No demo backend or external cluster is available here.
func TestInferenceWorkflow(t *testing.T) {
	for _, platform := range []string{"OpenShift", "Kubernetes"} {
		t.Run(platform, func(t *testing.T) {
			api := responses(platform == "OpenShift")
			api[groupsPath] = strings.Replace(api[groupsPath], `"groups":[`, `"groups":[{"name":"cert-manager.io"},{"name":"gateway.networking.k8s.io"},`, 1)
			api["/apis/cert-manager.io/v1"] = `{"groupVersion":"cert-manager.io/v1","resources":[{"name":"issuers","namespaced":true},{"name":"clusterissuers"},{"name":"certificates","namespaced":true}]}`
			api["/apis/gateway.networking.k8s.io/v1"] = `{"groupVersion":"gateway.networking.k8s.io/v1","resources":[{"name":"gatewayclasses"},{"name":"gateways","namespaced":true},{"name":"httproutes","namespaced":true}]}`
			serve(t, api)
			run := func(args ...string) []byte {
				t.Helper()
				cmd := cli.New(nil, false)
				cmd.SetArgs(append(args, "--context", "alternate", "--format", "json"))
				var out bytes.Buffer
				cmd.SetOut(&out)
				err := cmd.Execute()
				if args[0] == "status" && err != nil || args[0] == "install" && !errors.Is(err, cli.Exit(1)) {
					t.Fatal(err, out.String())
				}
				return out.Bytes()
			}
			var status core.Inspection
			if err := json.Unmarshal(run("status"), &status); err != nil || status.Platform != platform || status.Context != "alternate" || status.Eligibility() != "incomplete" {
				t.Fatal(err, status)
			}
			var result struct {
				Inspection core.Inspection
				Preview    *core.InferencePreview
			}
			path := filepath.Join(t.TempDir(), "review.json")
			data := run("install", "--dry-run", "--output", path)
			saved, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, saved) || !bytes.Contains(data, []byte(`"mode": "live"`)) || bytes.Contains(data, []byte("planDigest")) {
				t.Fatal(err, string(data))
			}
			if err := json.Unmarshal(data, &result); err != nil || result.Preview == nil || result.Inspection.ClusterID != status.ClusterID || result.Inspection.ClusterID == "" {
				t.Fatal(err, string(data))
			}
			if len(result.Preview.Providers) != 2 || len(result.Preview.Pending) == 0 {
				t.Fatal(string(data))
			}
			for _, dep := range result.Preview.Providers {
				if len(dep.Missing) > 0 || len(result.Inspection.ServedAPIs[dep.GroupVersion]) != 3 {
					t.Fatal(dep)
				}
			}
			if !bytes.Equal(data, run("install", "--dry-run")) {
				t.Fatal("same target and inputs produced a different review")
			}
			t.Logf("%s: %s / %s, %d external API groups, %d proposed steps, no approved plan", platform, result.Preview.Product, result.Preview.Bundle, len(result.Preview.Providers), len(result.Preview.Steps))
		})
	}
}

func TestReferenceObservationRetainsCollision(t *testing.T) {
	for _, marker := range []string{"openshift-cpu", "other"} {
		t.Run(marker, func(t *testing.T) {
			api := responses(true)
			api[groupsPath] = strings.Replace(api[groupsPath], "apps", `apps"},{"name":"serving.kserve.io`, 1)
			api["/api/v1/secrets"] = `{"kind":"PartialObjectMetadataList","items":[{"metadata":{"name":"release","namespace":"rhai-inference","labels":{"owner":"helm","name":"kserve","status":"deployed"}}}]}`
			api["/apis/serving.kserve.io/v1beta1/namespaces/rhai-models/inferenceservices/opt-125m"] = `{"metadata":{"generation":2,"annotations":{"rhai.redhat.com/reference":"` + marker + `"}},"status":{"observedGeneration":3,"conditions":[{"type":"Ready","status":"True"}]}}`
			serve(t, api)
			r := (live.Client{}).Inspect(t.Context(), "", nil)
			if r.Failed || r.Eligibility() != "blocked" || (r.ReferenceModel == "Ready") != (marker == "openshift-cpu") {
				t.Fatal(r)
			}
		})
	}
}
