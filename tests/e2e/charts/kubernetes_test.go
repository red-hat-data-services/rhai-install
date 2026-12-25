package e2e

import (
	"testing"
	"time"

	k8scondition "github.com/lburgazzoli/gomega-matchers/pkg/matchers/k8s/condition"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/cli-runtime/pkg/resource"

	"github.com/red-hat-data-services/rhai-install/tests/e2e/support/k8s"
)

func createFromFile(t *testing.T, c *k8s.Client, file string) {
	t.Helper()
	g := NewWithT(t)

	infos, err := c.Manifests(file, readFile(t, file))
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(infos).NotTo(BeEmpty(), file)

	for _, info := range infos {
		create(t, info)
	}
}

func singleManifest(t *testing.T, c *k8s.Client, file string, data []byte) *resource.Info {
	t.Helper()
	g := NewWithT(t)

	infos, err := c.Manifests(file, data)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(infos).To(HaveLen(1), file)

	return infos[0]
}

func create(t *testing.T, info *resource.Info) {
	t.Helper()

	helper := resource.NewHelper(info.Client, info.Mapping)

	// A newly installed admission webhook may still be starting.
	NewWithT(t).Eventually(func() error {
		_, err := helper.Create(info.Namespace, false, info.Object)
		if err == nil {
			return nil
		}
		if apierrors.IsInternalError(err) || apierrors.IsServiceUnavailable(err) || apierrors.IsTooManyRequests(err) {
			return err
		}

		return StopTrying("create resource").Wrap(err)
	}, time.Minute, 2*time.Second).Should(Succeed(), "%s/%s", info.Mapping.Resource.Resource, info.Name)
}

func waitFor(t *testing.T, c *k8s.Client, namespace string, ref string, condition string) *unstructured.Unstructured {
	t.Helper()
	g := NewWithT(t)

	info, err := c.Resource(namespace, ref)
	g.Expect(err).NotTo(HaveOccurred())

	return waitForCondition(t, info, condition, 3*time.Minute)
}

func waitForCondition(t *testing.T, info *resource.Info, condition string, timeout time.Duration) *unstructured.Unstructured {
	t.Helper()

	t.Logf("Waiting for %s/%s to be %s", info.Mapping.Resource.Resource, info.Name, condition)

	NewWithT(t).Eventually(func(g Gomega) {
		g.Expect(info.Get()).To(Succeed())

		obj := info.Object.(*unstructured.Unstructured)
		conditions, _, err := unstructured.NestedSlice(obj.Object, "status", "conditions")
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(conditions).To(ContainElement(k8scondition.Is(condition, "True")))
	}, timeout, 2*time.Second).Should(Succeed(), info.Name)

	return info.Object.(*unstructured.Unstructured)
}
