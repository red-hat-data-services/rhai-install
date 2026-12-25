package e2e

import (
	"os"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/red-hat-data-services/rhai-install/tests/e2e/support/helm"
	"github.com/red-hat-data-services/rhai-install/tests/e2e/support/k8s"
)

func TestKindInference(t *testing.T) {
	dir, set := os.LookupEnv("CHART_DIR")
	if !set {
		t.Skip("set CHART_DIR to the directory of packaged charts")
	}

	if dir == "" {
		t.Fatal("CHART_DIR must name a directory of packaged charts")
	}

	t.Chdir(projectRoot(t))
	profile := loadReleases(t, dir)
	checkLLMCRDs(t, profile["kserve-llmisvc"])
	workloadNamespace := checkProfile(t, profile)
	if testing.Short() {
		return
	}

	t.Chdir("examples/kind-llmisvc")
	kubeconfig := createCluster(t)

	g := NewWithT(t)
	admin, err := k8s.NewClient(kubeconfig, "")
	g.Expect(err).NotTo(HaveOccurred())

	releases := helm.NewClient(kubeconfig)

	install := func(release helm.Release) {
		t.Helper()

		t.Logf("Installing %s/%s", release.Namespace, release.Name)
		g.Expect(releases.Install(t.Context(), release)).To(Succeed())
	}

	createFromFile(t, admin, "namespaces.yaml")

	install(profile["cert-manager-operator"])

	const operatorRef = "deployment/cert-manager-operator-controller-manager"
	const issuerRef = "clusterissuer/serving-issuer"
	operator := waitFor(t, admin, "cert-manager-operator", operatorRef, "Available")
	waitForIssuerAdmission(t, admin)
	createFromFile(t, admin, "issuer.yaml")
	issuer := waitFor(t, admin, "", issuerRef, "Ready")

	install(profile["gateway-api-crds"])
	install(profile["sail-operator"])

	waitFor(t, admin, "", "istio.sailoperator.io/default", "Ready")
	excludeIstioWebhooks(t, admin)

	gateway := profile["inference-gateway"]
	install(gateway)

	gatewayRef := "gateway.gateway.networking.k8s.io/" + gateway.Name
	original := waitFor(t, admin, gateway.Namespace, gatewayRef, "Programmed")

	checkKServeReinstall(t, admin, releases, profile["kserve-llmisvc"])

	// A serving chart reinstall must preserve the shared infrastructure.
	current := waitFor(t, admin, gateway.Namespace, gatewayRef, "Programmed")
	g.Expect(current.GetUID()).To(Equal(original.GetUID()))
	g.Expect(current.GetGeneration()).To(Equal(original.GetGeneration()))
	g.Expect(current.GetAnnotations()).To(HaveKeyWithValue("meta.helm.sh/release-name", gateway.Name))
	g.Expect(current.GetAnnotations()).To(HaveKeyWithValue("meta.helm.sh/release-namespace", gateway.Namespace))

	currentOperator := waitFor(t, admin, "cert-manager-operator", operatorRef, "Available")
	currentIssuer := waitFor(t, admin, "", issuerRef, "Ready")
	g.Expect(currentOperator.GetUID()).To(Equal(operator.GetUID()))
	g.Expect(currentIssuer.GetUID()).To(Equal(issuer.GetUID()))

	for _, file := range []string{"base.yaml", "cpu-arm64.yaml", "route.yaml"} {
		preset := singleManifest(t, admin, file, readFile(t, file))
		create(t, preset)
		waitForCondition(t, preset, "Ready", 2*time.Minute)
	}

	createFromFile(t, admin, "user.yaml")

	user, err := k8s.NewClient(kubeconfig, "system:serviceaccount:"+workloadNamespace+":model-user")
	g.Expect(err).NotTo(HaveOccurred())

	model := deployModel(t, user)
	checkCompletion(t, admin, current, model)
}

func waitForIssuerAdmission(t *testing.T, admin *k8s.Client) {
	t.Helper()

	// The operator can be available before cert-manager injects the webhook CA.
	t.Log("Waiting for the cert-manager admission CA")
	webhooks := admin.AdmissionregistrationV1().ValidatingWebhookConfigurations()
	NewWithT(t).Eventually(func(g Gomega) {
		config, err := webhooks.Get(t.Context(), "cert-manager-webhook", metav1.GetOptions{})
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(config.Webhooks).NotTo(BeEmpty())
		g.Expect(config.Webhooks[0].ClientConfig.CABundle).NotTo(BeEmpty())
	}, 3*time.Minute, 2*time.Second).Should(Succeed())
}

func checkKServeReinstall(t *testing.T, admin *k8s.Client, releases *helm.Client, kserve helm.Release) {
	t.Helper()
	g := NewWithT(t)

	// An interrupted install can leave one CRD without a Helm release.
	crds := kserve.Chart.CRDObjects()
	retained := singleManifest(t, admin, crds[0].Name, crds[0].File.Data)
	installed := singleManifest(t, admin, crds[1].Name, crds[1].File.Data)

	create(t, retained)
	retainedUID := waitForCondition(t, retained, "Established", time.Minute).GetUID()

	t.Log("Installing", kserve.Name, "with one existing CRD")
	g.Expect(releases.Install(t.Context(), kserve)).To(Succeed())
	installedUID := waitForCondition(t, installed, "Established", time.Minute).GetUID()

	t.Log("Reinstalling", kserve.Name)
	g.Expect(releases.Uninstall(kserve)).To(Succeed())
	g.Expect(releases.Install(t.Context(), kserve)).To(Succeed())

	g.Expect(retained.Get()).To(Succeed())
	g.Expect(retained.Object.(metav1.Object).GetUID()).To(Equal(retainedUID), retained.Name)
	g.Expect(installed.Get()).To(Succeed())
	g.Expect(installed.Object.(metav1.Object).GetUID()).To(Equal(installedUID), installed.Name)
}

// Follow the xKS cloud manager workaround for repeated Sail reconciliation on Kind.
func excludeIstioWebhooks(t *testing.T, admin *k8s.Client) {
	t.Helper()
	g := NewWithT(t)

	webhooks := admin.AdmissionregistrationV1()
	patch := []byte(`{"metadata":{"annotations":{"sailoperator.io/ignore":"true"}}}`)

	_, err := webhooks.MutatingWebhookConfigurations().Patch(
		t.Context(), "istio-sidecar-injector", types.MergePatchType, patch, metav1.PatchOptions{},
	)
	g.Expect(err).NotTo(HaveOccurred())

	_, err = webhooks.ValidatingWebhookConfigurations().Patch(
		t.Context(), "istio-validator-istio-system", types.MergePatchType, patch, metav1.PatchOptions{},
	)
	g.Expect(err).NotTo(HaveOccurred())
}
