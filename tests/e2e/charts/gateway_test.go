package e2e

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	jsonpatch "github.com/evanphx/json-patch/v5"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/cli-runtime/pkg/resource"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
	"sigs.k8s.io/yaml"

	"github.com/red-hat-data-services/rhai-install/tests/e2e/support/k8s"
)

func gatewayClient(t *testing.T, admin *k8s.Client, obj *unstructured.Unstructured) (*http.Client, string) {
	t.Helper()
	g := NewWithT(t)

	var gateway gatewayv1.Gateway
	g.Expect(runtime.DefaultUnstructuredConverter.FromUnstructured(obj.Object, &gateway)).To(Succeed())

	// Istio publishes the backing Service DNS name for the Kind ClusterIP Gateway.
	g.Expect(gateway.Status.Addresses).To(HaveLen(1))
	address := gateway.Status.Addresses[0]
	g.Expect(address.Type).To(HaveValue(Equal(gatewayv1.HostnameAddressType)))
	service, _, _ := strings.Cut(address.Value, ".")

	g.Expect(gateway.Spec.Listeners).To(HaveLen(1))
	listener := gateway.Spec.Listeners[0]
	g.Expect(listener.Protocol).To(Equal(gatewayv1.HTTPSProtocolType))
	g.Expect(listener.TLS).NotTo(BeNil())
	g.Expect(listener.TLS.CertificateRefs).To(HaveLen(1))
	host := address.Value
	if listener.Hostname != nil {
		host = string(*listener.Hostname)
	}

	secretName := string(listener.TLS.CertificateRefs[0].Name)
	secret, err := admin.CoreV1().Secrets(gateway.Namespace).Get(t.Context(), secretName, metav1.GetOptions{})
	g.Expect(err).NotTo(HaveOccurred())

	roots := x509.NewCertPool()
	g.Expect(roots.AppendCertsFromPEM(secret.Data["ca.crt"])).To(BeTrue(), "missing Gateway CA")

	addr, err := admin.ForwardService(t.Context(), gateway.Namespace, service, int(listener.Port))
	g.Expect(err).NotTo(HaveOccurred())

	// Keep the Gateway hostname for TLS and HTTP while connecting over loopback.
	var dialer net.Dialer
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots},
		DialContext: func(ctx context.Context, network string, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, addr)
		},
	}

	client := &http.Client{Timeout: 30 * time.Second, Transport: transport}
	t.Cleanup(client.CloseIdleConnections)
	return client, "https://" + host
}

func deployModel(t *testing.T, user *k8s.Client) *resource.Info {
	t.Helper()
	g := NewWithT(t)

	service, err := yaml.YAMLToJSON(readFile(t, "service.yaml"))
	g.Expect(err).NotTo(HaveOccurred())

	patch, err := yaml.YAMLToJSON(readFile(t, "router-patch.yaml"))
	g.Expect(err).NotTo(HaveOccurred())

	routed, err := jsonpatch.MergePatch(service, patch)
	g.Expect(err).NotTo(HaveOccurred())

	model := singleManifest(t, user, "service.yaml", routed)
	create(t, model)
	waitForCondition(t, model, "Ready", 15*time.Minute)

	return model
}

func checkCompletion(t *testing.T, admin *k8s.Client, gateway *unstructured.Unstructured, model *resource.Info) {
	t.Helper()
	g := NewWithT(t)

	client, endpoint := gatewayClient(t, admin, gateway)
	base := endpoint + "/" + model.Namespace + "/" + model.Name

	// The Gateway may still be learning the ready backend endpoints.
	t.Log("Waiting for the model through the Gateway at", base)
	g.Eventually(func() (int, error) {
		res, err := client.Get(base + "/health")
		if err != nil {
			return 0, StopTrying("reach the Gateway").Wrap(err)
		}
		return res.StatusCode, res.Body.Close()
	}, time.Minute, 2*time.Second).Should(Equal(http.StatusOK))

	t.Log("Checking HTTPS completion at", base)

	request := bytes.NewReader(readFile(t, "request.json"))
	res, err := client.Post(base+"/v1/completions", "application/json", request)
	g.Expect(err).NotTo(HaveOccurred())

	body, err := io.ReadAll(res.Body)
	g.Expect(res.Body.Close()).To(Succeed())
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(res.StatusCode).To(Equal(http.StatusOK), "%s", body)

	var result struct{ Choices []struct{ Text string } }
	g.Expect(json.Unmarshal(body, &result)).To(Succeed())
	g.Expect(result.Choices).NotTo(BeEmpty())
	g.Expect(strings.TrimSpace(result.Choices[0].Text)).NotTo(BeEmpty())
}
