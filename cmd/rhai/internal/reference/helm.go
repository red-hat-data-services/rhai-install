// Package reference installs only the fixed, unsigned OpenShift CPU experiment.
// It never consumes demo fixtures, saved reviews or arbitrary Helm charts.
package reference

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart/common"
	"helm.sh/helm/v4/pkg/chart/v2/loader"
	"helm.sh/helm/v4/pkg/kube"
	release "helm.sh/helm/v4/pkg/release/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

//go:embed pins.txt
var pins string

type inputs map[string][]byte

// Keep the verified bytes in memory through execution.
// CheckInputs verifies the pinned local files without contacting a cluster.
// Preparation reads and verifies them again before constructing the plan.
func CheckInputs(dir string) error {
	_, err := readInputs(dir)
	return err
}

func readInputs(dir string) (inputs, error) {
	files := inputs{}
	for _, line := range strings.Split(strings.TrimSpace(pins), "\n") {
		sum, name, _ := strings.Cut(line, "  ")
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
			return nil, fmt.Errorf("missing or invalid %s", name)
		}
		body, err := os.ReadFile(path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != sum {
			return nil, fmt.Errorf("digest mismatch for %s", name)
		}
		files[name] = body
	}
	return files, nil
}

func decode(body []byte) ([]*unstructured.Unstructured, error) {
	d := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(body), 4096)
	var objects []*unstructured.Unstructured
	for {
		obj := new(unstructured.Unstructured)
		err := d.Decode(obj)
		if err == io.EOF {
			return objects, nil
		}
		if err != nil {
			return nil, err
		}
		if len(obj.Object) == 0 {
			continue
		}
		if obj.GetName() == "" || obj.GetKind() == "" {
			return nil, fmt.Errorf("missing resource identity")
		}
		objects = append(objects, obj)
	}
}

// Bind Helm and the direct resource client to a single kubeconfig snapshot.
// Each release gets fresh discovery after earlier stages establish CRDs.
type getter struct {
	raw    clientcmd.ClientConfig
	config *rest.Config
	cache  discovery.CachedDiscoveryInterface
}

func (g getter) ToRawKubeConfigLoader() clientcmd.ClientConfig                  { return g.raw }
func (g getter) ToRESTConfig() (*rest.Config, error)                            { return rest.CopyConfig(g.config), nil }
func (g getter) ToDiscoveryClient() (discovery.CachedDiscoveryInterface, error) { return g.cache, nil }
func (g getter) ToRESTMapper() (meta.RESTMapper, error) {
	return restmapper.NewDeferredDiscoveryRESTMapper(g.cache), nil
}

func (x *execution) helm(ctx context.Context, name string, mode action.DryRunStrategy) (string, error) {
	ns, file := namespace, name+"-0.1.0-poc.tgz"
	vals := map[string]any{}
	if name == "cert-manager" {
		ns, file = name, "cert-manager-v1.21.4.tgz"
		if err := json.Unmarshal(x.files["cert-values.json"], &vals); err != nil {
			return "", err
		}
	}
	chart, err := loader.LoadArchive(bytes.NewReader(x.files[file]))
	if err != nil {
		return "", err
	}
	cfg := action.NewConfiguration(action.ConfigurationSetLogger(slog.DiscardHandler))
	if mode != action.DryRunClient {
		raw := clientcmd.NewNonInteractiveClientConfig(*x.raw, x.plan.Context, &clientcmd.ConfigOverrides{Context: api.Context{Namespace: ns}}, nil)
		dc, err := discovery.NewDiscoveryClientForConfig(x.config)
		if err != nil {
			return "", err
		}
		if err = cfg.Init(getter{raw, x.config, memory.NewMemCacheClient(dc)}, ns, "secret"); err != nil {
			return "", err
		}
	}
	op := action.NewInstall(cfg)
	if mode == action.DryRunClient {
		op.KubeVersion = &common.KubeVersion{Version: "v1.35.11", Major: "1", Minor: "35"}
	}
	op.ReleaseName, op.Namespace = name, ns
	op.Timeout = 4 * time.Minute
	op.WaitStrategy = kube.LegacyStrategy
	op.DryRunStrategy = mode
	op.ServerSideApply = false // create only, never force conflicts on existing objects
	result, err := op.RunWithContext(ctx, chart, vals)
	if err != nil {
		return "", err
	}
	rel, ok := result.(*release.Release)
	if !ok || rel.Namespace != ns || rel.Name != name || rel.Manifest == "" {
		return "", fmt.Errorf("invalid release result")
	}
	return rel.Manifest, nil
}
