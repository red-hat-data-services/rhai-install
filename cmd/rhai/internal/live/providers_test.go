package live_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/live"
)

func TestInferenceOrphanedProvider(t *testing.T) {
	api := responses(true)
	api["/api/v1/secrets"] = `{"kind":"PartialObjectMetadataList","items":[{"metadata":{"name":"sh.helm.release.v1.cert-manager.v1","labels":{"owner":"helm","name":"cert-manager"}}}]}`
	serve(t, api)
	r := (live.Client{}).Inspect(t.Context(), "", nil)
	p := core.PreviewInference(r)
	if p == nil || p.ManagedCertManager || r.CertManager.State != "Helm records found" {
		t.Fatal(r)
	}
}

func TestInferenceProviderDiscovery(t *testing.T) {
	const base = "/apis/gateway.networking.k8s.io/v1"
	const accepted = `{"type":"Accepted","status":"True","observedGeneration":2}`
	const programmed = accepted + `,{"type":"Programmed","status":"True","observedGeneration":2}`
	const gateway = `{"items":[{"metadata":{"name":"gw","generation":2},"spec":{"gatewayClassName":"edge","listeners":[{"name":"web","protocol":"HTTPS","port":443,"tls":{"certificateRefs":[{"name":"tls"}]}}]},"status":{"conditions":[` + programmed + `],"addresses":[{"value":"example.test"}],"listeners":[{"name":"web","supportedKinds":[{"group":"gateway.networking.k8s.io","kind":"HTTPRoute"}],"conditions":[` + programmed + `,{"type":"ResolvedRefs","status":"True","observedGeneration":2}]}]}}]}`
	const deployments = "/apis/apps/v1/deployments"
	const endpoints = "/apis/discovery.k8s.io/v1/namespaces/cm/endpointslices"
	for _, tc := range []struct{ name, cert, gw string }{
		{"healthy", "reuse candidate", "endpoint candidate"},
		{"stale class", "reuse candidate", "no accepted GatewayClass"},
		{"stale gateway", "reuse candidate", "no programmed Gateway"},
		{"class only", "reuse candidate", "accepted class only"},
		{"no address", "reuse candidate", "listener not ready"},
		{"no TLS", "reuse candidate", "listener not ready"},
		{"unresolved", "reuse candidate", "listener not ready"},
		{"stale controller", "controllers unverified", "endpoint candidate"},
		{"missing webhook", "webhook unverified", "endpoint candidate"},
		{"denied", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := responses(true)
			api[groupsPath] = strings.Replace(api[groupsPath], `"groups":[`, `"groups":[{"name":"cert-manager.io"},{"name":"gateway.networking.k8s.io"},`, 1)
			api["/apis/cert-manager.io/v1"] = `{"groupVersion":"cert-manager.io/v1","resources":[{"name":"issuers","namespaced":true},{"name":"clusterissuers"},{"name":"certificates","namespaced":true}]}`
			api[base] = `{"groupVersion":"gateway.networking.k8s.io/v1","resources":[{"name":"gatewayclasses"},{"name":"gateways","namespaced":true},{"name":"httproutes","namespaced":true}]}`
			api[base+"/gatewayclasses"] = `{"items":[{"metadata":{"name":"edge","generation":2},"spec":{"controllerName":"example.test/controller"},"status":{"conditions":[` + accepted + `]}}]}`
			api[base+"/gateways"] = gateway
			var parts []string
			for _, role := range []string{"cert-manager", "cainjector", "webhook"} {
				parts = append(parts, fmt.Sprintf(`{"metadata":{"name":"%s","namespace":"cm","generation":1,"labels":{"app.kubernetes.io/name":"%s","app.kubernetes.io/instance":"cert-manager","app.kubernetes.io/version":"v1.0.0"}},"status":{"observedGeneration":1,"availableReplicas":1,"conditions":[{"type":"Available","status":"True"}]}}`, role, role))
			}
			api[deployments] = `{"items":[` + strings.Join(parts, ",") + `]}`
			api[endpoints] = `{"items":[{"metadata":{"name":"ep"},"endpoints":[{"conditions":{"ready":true}}]}]}`
			switch tc.name {
			case "stale class":
				api[base+"/gatewayclasses"] = strings.ReplaceAll(api[base+"/gatewayclasses"], `"generation":2`, `"generation":3`)
			case "class only":
				api[base+"/gateways"] = `{"items":[]}`
			case "stale gateway":
				api[base+"/gateways"] = strings.ReplaceAll(gateway, `"generation":2`, `"generation":3`)
			case "no address":
				api[base+"/gateways"] = strings.ReplaceAll(gateway, "example.test", "")
			case "no TLS":
				api[base+"/gateways"] = strings.ReplaceAll(gateway, "HTTPS", "HTTP")
			case "unresolved":
				api[base+"/gateways"] = strings.ReplaceAll(gateway, "ResolvedRefs", "Other")
			case "stale controller":
				api[deployments] = strings.Replace(api[deployments], `"generation":1`, `"generation":2`, 1)
			case "missing webhook":
				api[endpoints] = `{"items":[]}`
			case "denied":
				api[deployments] = "denied"
			}
			serve(t, api)
			r := (live.Client{}).Inspect(t.Context(), "", nil)
			if p := core.PreviewInference(r); p != nil && p.ManagedCertManager {
				t.Fatal("managed provider offered for existing or unknown provider")
			}
			if tc.name == "denied" {
				if !r.Failed || r.Blockers[0].Reason != "ACCESS_DENIED" {
					t.Fatal(r)
				}
				return
			}
			if r.Failed || r.CertManager.State != tc.cert || r.Gateway.State != tc.gw || r.Eligibility() != "incomplete" {
				t.Fatal(r)
			}
		})
	}
}

func TestResidualCertManagerCRDs(t *testing.T) {
	for _, body := range []string{"denied", `{"kind":"PartialObjectMetadataList","items":[{"metadata":{"name":"issuers.cert-manager.io"}}]}`} {
		api := responses(true)
		api["/apis/apiextensions.k8s.io/v1/customresourcedefinitions"] = body
		serve(t, api)
		r := (live.Client{}).Inspect(t.Context(), "", nil)
		p := core.PreviewInference(r)
		if body == "denied" {
			if !r.Failed || p != nil {
				t.Fatal(r)
			}
		} else if p == nil || p.ManagedCertManager || p.CertManager.State != "orphaned CRDs" {
			t.Fatal(r)
		}
	}
}
