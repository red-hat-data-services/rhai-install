package live

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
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
			if r.Header.Get("Accept") != metadataOnly {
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
  context: {cluster: test, user: tester}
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
			c := Client{}
			targets, p := c.Contexts()
			if p != nil || len(targets) != 2 || !targets[1].Current || targets[0].Name != "alternate" || calls.Load() != 0 {
				t.Fatal(targets, p)
			}
			if r := c.Inspect(t.Context(), "absent"); !r.Failed || calls.Load() != 0 {
				t.Fatal(r)
			}
			r := c.Inspect(t.Context(), "")
			if r.Eligibility() != "incomplete" || r.Context != "demo-helm" || r.ClusterID != test.id || r.Platform != test.platform || r.ReadyNodes != 1 || r.CPU != "3500m" || r.Memory != "8Gi" {
				t.Fatalf("%+v", r)
			}
			c.Requirements = &Requirements{Platform: test.platform, Versions: []string{test.version}}
			if got := c.Inspect(t.Context(), "alternate"); got.Eligibility() != "eligible" || got.Context != "alternate" {
				t.Fatalf("%+v", got)
			}
			c.Requirements.Versions = []string{"different"}
			if got := c.Inspect(t.Context(), ""); got.Eligibility() != "blocked" {
				t.Fatal(got)
			}
		})
	}
}

func TestDiscoveryFailures(t *testing.T) {
	for _, tc := range []struct{ path, body, reason string }{
		{clusterVersion, "denied", "ACCESS_DENIED"}, {clusterVersion, "missing", "API_UNAVAILABLE"},
		{clusterVersion, "{}", "DISCOVERY_INCOMPLETE"}, {groupsPath, "unavailable", "DISCOVERY_INCOMPLETE"},
		{groupsPath, `{"groups":[{"name":"apps"},{"name":"route.openshift.io"}]}`, "DISCOVERY_INCOMPLETE"},
		{nodes, "{}", "DISCOVERY_INCOMPLETE"},
		{nodes, strings.Replace(responses(true)[nodes], "allocatable", "capacity", 1), "DISCOVERY_INCOMPLETE"}, {"/api/v1/secrets", "denied", "ACCESS_DENIED"},
		{"/api/v1/secrets", `{"kind":"SecretList","items":[]}`, "DISCOVERY_INCOMPLETE"},
		{olm + "subscriptions", "missing", "API_UNAVAILABLE"},
		{namespace, "denied", "ACCESS_DENIED"},
	} {
		t.Run(tc.path+"-"+tc.reason, func(t *testing.T) {
			api := responses(tc.path != namespace)
			api[tc.path] = tc.body
			serve(t, api)
			r := (Client{}).Inspect(t.Context(), "")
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
					api[key] = `{"kind":"PartialObjectMetadataList","metadata":{"continue":"more"},"items":[]}`
					key += "/more"
				}
				api[key] = `{"kind":"PartialObjectMetadataList","items":[{"metadata":{"name":"rhai-run-abc"}}]}`
			}
			serve(t, api)
			r := (Client{}).Inspect(t.Context(), "")
			if r.Eligibility() != "blocked" || len(r.Blockers) != 2 {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestCustomerOwnedOperator(t *testing.T) {
	dep := Provider{Package: "test-operator", Namespace: "test-ns", Channel: "stable", APIs: []string{"test.io/v1/widgets"}}
	client := Client{Requirements: &Requirements{Platform: "OpenShift", Versions: []string{"4.22.1"}, Providers: []Provider{dep}}}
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
		got := client.Inspect(t.Context(), "alternate")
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
	c := Client{Requirements: &Requirements{Platform: "OpenShift", Versions: []string{"4.22.1"}, Providers: []Provider{{Package: "ocp-only"}}}}
	got := c.Inspect(t.Context(), "")
	if got.Eligibility() != "blocked" || len(got.Blockers) != 1 || got.Blockers[0].Reason != "UNSUPPORTED_VERSION" {
		t.Fatal(got)
	}
}
