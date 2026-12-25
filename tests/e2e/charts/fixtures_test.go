package e2e

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
	chartutil "helm.sh/helm/v4/pkg/chart/common/util"
	"helm.sh/helm/v4/pkg/chart/v2/loader"
	releaseutil "helm.sh/helm/v4/pkg/release/v1/util"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/yaml"

	"github.com/red-hat-data-services/rhai-install/tests/e2e/support/helm"
)

func fixtureNamespaces(t *testing.T) []string {
	t.Helper()
	g := NewWithT(t)

	namespaces := []string{metav1.NamespaceDefault}
	manifest := readFile(t, "examples/kind-llmisvc/namespaces.yaml")
	for _, doc := range releaseutil.SplitManifests(string(manifest)) {
		var ns metav1.PartialObjectMetadata
		g.Expect(yaml.Unmarshal([]byte(doc), &ns)).To(Succeed())
		g.Expect(ns.Kind).To(Equal("Namespace"))
		namespaces = append(namespaces, ns.Name)
	}
	return namespaces
}

func loadReleases(t *testing.T, dir string) map[string]helm.Release {
	t.Helper()
	g := NewWithT(t)

	var releases map[string]helm.Release
	g.Expect(yaml.UnmarshalStrict(readFile(t, "examples/kind-llmisvc/charts.yaml"), &releases)).To(Succeed())

	g.Expect(slices.Collect(maps.Keys(releases))).To(ConsistOf(
		"cert-manager-operator", "gateway-api-crds", "sail-operator", "inference-gateway", "kserve-llmisvc",
	))

	for name, release := range releases {
		files, err := filepath.Glob(filepath.Join(dir, name+"-*.tgz"))
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(files).To(HaveLen(1), "expected one package for %s in %s", name, dir)

		chart, err := loader.LoadFile(files[0])
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chart.Name()).To(Equal(name), files[0])

		release.Chart = chart
		t.Logf("Checking packaged release %s/%s", release.Namespace, release.Name)
		g.Expect(helm.DryRun(t.Context(), release)).To(Succeed(), name)
		releases[name] = release
	}

	return releases
}

func checkProfile(t *testing.T, releases map[string]helm.Release) string {
	t.Helper()
	g := NewWithT(t)

	namespaces := fixtureNamespaces(t)
	owners := make(map[string]string)
	for name, release := range releases {
		g.Expect(namespaces).To(ContainElement(release.Namespace), "missing namespace for %s", name)
		key := release.Namespace + "/" + release.Name
		g.Expect(owners).NotTo(HaveKey(key), "duplicate Helm release %s for %s and %s", key, owners[key], name)
		owners[key] = name
	}

	gateway := releases["inference-gateway"]
	kserve := releases["kserve-llmisvc"]
	listener, err := chartutil.CoalesceValues(gateway.Chart, gateway.Values)
	g.Expect(err).NotTo(HaveOccurred())
	serving, err := chartutil.CoalesceValues(kserve.Chart, kserve.Values)
	g.Expect(err).NotTo(HaveOccurred())

	var model metav1.PartialObjectMetadata
	g.Expect(yaml.Unmarshal(readFile(t, "examples/kind-llmisvc/service.yaml"), &model)).To(Succeed())

	g.Expect(namespaces).To(ContainElement(model.Namespace), "missing workload namespace")
	g.Expect(serving["gatewayRef"]).To(Equal(gateway.Namespace+"/"+gateway.Name), "gatewayRef")
	g.Expect(serving["routeNamespace"]).To(Equal(listener["routeNamespace"]), "routeNamespace must match across releases")
	g.Expect(serving["routeNamespace"]).To(Equal(model.Namespace), "workload namespace in service.yaml")
	g.Expect(listener["tls"]).To(HaveKeyWithValue("enabled", true), "the Kind smoke test requires HTTPS")
	g.Expect(serving["gatewayScheme"]).To(Equal("https"), "the Kind smoke test requires HTTPS")

	return model.Namespace
}

func checkLLMCRDs(t *testing.T, release helm.Release) {
	t.Helper()
	g := NewWithT(t)

	var names []string
	for _, crd := range release.Chart.CRDObjects() {
		var definition metav1.PartialObjectMetadata
		g.Expect(yaml.Unmarshal(crd.File.Data, &definition)).To(Succeed(), crd.Name)
		g.Expect(definition.Kind).To(Equal("CustomResourceDefinition"), crd.Name)
		names = append(names, definition.Name)
	}

	g.Expect(names).To(ConsistOf(
		"llminferenceservices.serving.kserve.io",
		"llminferenceserviceconfigs.serving.kserve.io",
	))
}

func projectRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("locate working directory: %v", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		} else if !os.IsNotExist(err) {
			t.Fatalf("check workspace in %s: %v", dir, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("cannot find project root containing go.work")
		}
		dir = parent
	}
}

func createCluster(t *testing.T) string {
	t.Helper()
	g := NewWithT(t)

	g.Expect(os.ExpandEnv("$HOME/tmp/auth.json")).To(BeAnExistingFile())

	arch, err := exec.CommandContext(t.Context(), "podman", "info", "--format", "{{.Host.Arch}}").Output()
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(strings.TrimSpace(string(arch))).To(Equal("arm64"))

	name := fmt.Sprintf("rhai-smoke-%x", rand.Uint64())
	dir := t.TempDir()
	kubeconfig := filepath.Join(dir, "config")
	t.Setenv("KIND_EXPERIMENTAL_PROVIDER", "podman")
	t.Setenv("KUBECONFIG", kubeconfig)

	config := filepath.Join(dir, "kind.yaml")
	manifest := os.ExpandEnv(string(readFile(t, "kind.yaml")))
	g.Expect(os.WriteFile(config, []byte(manifest), 0o600)).To(Succeed())

	t.Cleanup(func() {
		cmd := exec.Command("kind", "delete", "cluster", "--name", name)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			t.Errorf("delete cluster %s: %v", name, err)
		}
	})

	t.Log("Creating", name)
	create := exec.CommandContext(t.Context(), "kind", "create", "cluster", "--name", name, "--config", config, "--wait", "120s")
	create.Stderr = os.Stderr
	g.Expect(create.Run()).To(Succeed())

	raw, err := clientcmd.LoadFromFile(kubeconfig)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(raw.CurrentContext).To(Equal("kind-" + name))

	return kubeconfig
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}

	return data
}
