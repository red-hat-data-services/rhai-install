package reference

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"helm.sh/helm/v4/pkg/action"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	u "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

const namespace = "rhai-inference"
const models = "rhai-models"
const gatewayService = "inference-gateway-openshift-default"
const modelHost = "opt-125m-rhai-models"
const address = "https://" + modelHost + ".rhai-models.svc.cluster.local"

type Plan struct {
	Bundle     string   `json:"featureBundle"`
	Context    string   `json:"context"`
	Server     string   `json:"apiServer"`
	Cluster    string   `json:"clusterId"`
	User       string   `json:"kubeconfigUser"`
	Platform   string   `json:"platform"`
	GatewayUID string   `json:"gatewayClassUid"`
	Resources  []string `json:"resources"`
	Digest     string   `json:"approvalDigest"`
}

type execution struct {
	plan   Plan
	raw    *api.Config
	config *rest.Config
	client dynamic.Interface
	files  inputs
	stages []stage
}

type stage struct {
	name    string
	helm    bool
	objects []*u.Unstructured
}

// Eligible checks the discovery results before opening any reference inputs.
func Eligible(r core.Inspection) error {
	switch {
	case len(r.Records) > 0 || r.Installation != nil:
		return fmt.Errorf("existing installation records found, use a fresh test cluster")
	case r.Failed || r.IdentitySource != "ClusterVersion/version.spec.clusterID" || r.ClusterID == "" || r.Context == "" || r.Eligibility() != "incomplete" || len(r.Blockers) != 1 || r.HasWarnings():
		return fmt.Errorf("discovery must find a clean cluster without warnings or ownership conflicts")
	case r.Platform != "OpenShift" || !strings.HasPrefix(r.OpenShift, "4.22.") || !strings.HasPrefix(r.Kubernetes, "v1.35.") || r.PlatformStatus != "Available" || r.ReadyNodes == 0:
		return fmt.Errorf("requires available OpenShift 4.22, Kubernetes 1.35 and ready Linux amd64 nodes")
	case r.CertManager.State != "missing":
		return fmt.Errorf("requires a clean cluster without cert-manager")
	case r.Gateway.State != "accepted class only" || r.Gateway.ClassName != "openshift-default":
		return fmt.Errorf("requires the external openshift-default GatewayClass and no existing Gateway")
	}
	return nil
}

func prepare(ctx context.Context, r core.Inspection, dir string) (*execution, error) {
	if err := Eligible(r); err != nil {
		return nil, err
	}
	files, err := readInputs(dir)
	if err != nil {
		return nil, err
	}
	raw, err := clientcmd.NewDefaultClientConfigLoadingRules().Load()
	if err != nil || raw.Contexts[r.Context] == nil || raw.Contexts[r.Context].AuthInfo != r.LocalTarget.User {
		return nil, fmt.Errorf("context changed")
	}
	cc := clientcmd.NewNonInteractiveClientConfig(*raw, r.Context, &clientcmd.ConfigOverrides{}, nil)
	cfg, err := cc.ClientConfig()
	if err != nil || cfg.Host != r.APIServer || !strings.HasPrefix(cfg.Host, "https://") || cfg.Insecure || cfg.Impersonate.UserName != "" {
		return nil, fmt.Errorf("requires the same verified HTTPS connection without impersonation")
	}
	cfg.Timeout = 30 * time.Second
	cfg.QPS, cfg.Burst = 20, 30
	client, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("cannot configure API client")
	}
	x := &execution{files: files, raw: raw, config: cfg, client: client, plan: Plan{Bundle: core.InferenceBundleID, Context: r.Context, Cluster: r.ClusterID, Server: r.APIServer, User: r.LocalTarget.User, Platform: r.OpenShift + " / " + r.Kubernetes}}
	if err = x.build(ctx); err != nil {
		return nil, fmt.Errorf("cannot render the pinned reference inventory")
	}
	if err = x.preflight(ctx); err != nil {
		return nil, err
	}
	x.plan.Digest = x.digest()
	return x, nil
}

func (x *execution) digest() string {
	p := x.plan
	p.Digest = ""
	h := sha256.New()
	_, _ = fmt.Fprint(h, "rhai-private-cpu-v1\n", pins)
	_ = json.NewEncoder(h).Encode(p)
	for _, s := range x.stages {
		_ = json.NewEncoder(h).Encode(s.objects)
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil))
}

func object(version, kind, ns, name string) *u.Unstructured {
	o := new(u.Unstructured)
	o.SetAPIVersion(version)
	o.SetKind(kind)
	o.SetName(name)
	if ns != "" {
		o.SetNamespace(ns)
	}
	return o
}

func (x *execution) build(ctx context.Context) error {
	quota := object("v1", "ResourceQuota", namespace, "private-reference")
	quota.Object["spec"] = map[string]any{"hard": map[string]any{"services.loadbalancers": "0"}}
	dns := object("v1", "Service", models, modelHost)
	dns.Object["spec"] = map[string]any{"type": "ExternalName", "externalName": gatewayService + ".rhai-inference.svc.cluster.local"}
	receipt := object("v1", "ConfigMap", namespace, "rhai-installation-reference")
	receipt.SetLabels(map[string]string{"rhai.redhat.com/reference": "openshift-cpu"})
	receipt.Object["immutable"] = true
	receipt.Object["data"] = map[string]any{"clusterID": x.plan.Cluster, "model": "rhai-models/opt-125m", "endpoint": address}
	x.stages = []stage{
		{name: "namespaces", objects: []*u.Unstructured{object("v1", "Namespace", "", namespace), object("v1", "Namespace", "", models), object("v1", "Namespace", "", "cert-manager")}},
		{name: "private-quota", objects: []*u.Unstructured{quota}},
		{name: "cert-manager", helm: true}, {name: "serving-issuer", helm: true}, {name: "inference-gateway", helm: true},
		{name: "serving-crds"}, {name: "openshift-tls"}, {name: "model-cleanup"},
		{name: "kserve", helm: true}, {name: "serving-webhooks"}, {name: "serving-runtimes", helm: true},
		{name: "opt-125m"}, {name: "private-dns", objects: []*u.Unstructured{dns}},
		{name: "installation-record", objects: []*u.Unstructured{receipt}},
	}
	for i := range x.stages {
		s := &x.stages[i]
		body := x.files[s.name+".yaml"]
		if s.helm {
			manifest, err := x.helm(ctx, s.name, action.DryRunClient)
			if err != nil {
				return err
			}
			body = []byte(manifest)
		}
		if s.objects == nil {
			objects, err := decode(body)
			if err != nil || len(objects) == 0 {
				return fmt.Errorf("invalid stage %s: %v", s.name, err)
			}
			s.objects = objects
		}
		for _, o := range s.objects {
			x.plan.Resources = append(x.plan.Resources, s.name+" "+o.GetKind()+" "+o.GetNamespace()+"/"+o.GetName())
		}
	}
	return nil
}

func (x *execution) resource(o *u.Unstructured) dynamic.ResourceInterface {
	// Only fixed, digest-checked kinds with regular plurals are used here.
	gvr, _ := meta.UnsafeGuessKindToResource(o.GroupVersionKind())
	if o.GetKind() == "Gateway" {
		gvr.Resource = "gateways"
	}
	return x.client.Resource(gvr).Namespace(o.GetNamespace())
}

func field(o *u.Unstructured, keys ...string) string {
	v, _, _ := u.NestedString(o.Object, keys...)
	return v
}

func (x *execution) preflight(ctx context.Context) error {
	v, err := x.resource(object("config.openshift.io/v1", "ClusterVersion", "", "version")).Get(ctx, "version", metav1.GetOptions{})
	if err != nil || field(v, "spec", "clusterID") != x.plan.Cluster {
		return fmt.Errorf("cluster identity changed")
	}
	c, err := x.resource(object("gateway.networking.k8s.io/v1", "GatewayClass", "", "openshift-default")).Get(ctx, "openshift-default", metav1.GetOptions{})
	if err != nil || c.GetUID() == "" || field(c, "spec", "controllerName") != "openshift.io/gateway-controller/v1" || !condition(c, "Accepted") {
		return fmt.Errorf("cannot verify the Ingress Operator GatewayClass")
	}
	x.plan.GatewayUID = string(c.GetUID())
	for _, s := range x.stages {
		for _, o := range s.objects {
			// All three namespaces must be absent. Check shared resources separately.
			switch o.GetNamespace() {
			case namespace, models, "cert-manager":
				continue
			}
			if o.GetNamespace() == "" && s.helm {
				switch o.GetKind() {
				case "ClusterRole", "ClusterRoleBinding", "CustomResourceDefinition", "ValidatingWebhookConfiguration", "MutatingWebhookConfiguration", "ClusterServingRuntime", "ClusterStorageContainer":
				default:
					continue
				}
			}
			// No serving resources can exist while their CRDs are absent.
			if o.GroupVersionKind().Group == "serving.kserve.io" {
				continue
			}
			_, err := x.resource(o).Get(ctx, o.GetName(), metav1.GetOptions{})
			if !apierrors.IsNotFound(err) {
				return fmt.Errorf("existing or unreadable %s %s", o.GetKind(), o.GetName())
			}
		}
	}
	return nil
}
