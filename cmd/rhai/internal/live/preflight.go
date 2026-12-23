package live

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Requirements comes from the selected CPU product, never from demo fixtures.
// Production has no verified product yet (#44). An absent contract cannot pass.
type Requirements struct {
	Platform          string
	Versions          []string
	Providers         []Provider
	HelmReleases      []string
	RequiredOperators []string // OpenShift ClusterOperator names from the product contract.
}

type Provider struct {
	Package, Channel, Namespace string
	APIs                        []string // group/version/resource
}

// Only the discovery fields used below are decoded. No cluster objects are persisted.
type item struct {
	Metadata struct {
		Name, Namespace string
		Labels          map[string]string
	}
	Spec struct {
		Name, Channel, Version string
		Unschedulable          bool
	}
	Status struct {
		Phase, InstalledCSV string
		Conditions          []struct{ Type, Status, Reason, LastTransitionTime string }
		Allocatable         map[string]resource.Quantity
	}
}

// An empty PartialObjectMetadataList may encode items as null. Keep
// that distinct from an omitted field, which cannot establish absence.
type listItems struct {
	present bool
	values  []item
}

func (items *listItems) UnmarshalJSON(data []byte) error {
	items.present = true
	return json.Unmarshal(data, &items.values)
}

func (s scan) list(path, accept string, visit func(item)) *core.Problem {
	q := url.Values{"limit": {"200"}}
	if path == "/api/v1/secrets" {
		q.Set("labelSelector", "owner=helm")
	}
	for {
		var page struct {
			Kind     string
			Metadata struct{ Continue string }
			Items    listItems
		}
		if p := s.get(path+"?"+q.Encode(), accept, &page); p != nil {
			return p
		}
		if !page.Items.present || (accept == metadataOnly && page.Kind != "PartialObjectMetadataList") ||
			(accept != metadataOnly && page.Items.values == nil) {
			return incomplete(path)
		}
		for _, v := range page.Items.values {
			if v.Metadata.Name == "" {
				return incomplete(path)
			}
			visit(v)
		}
		if page.Metadata.Continue == "" {
			return nil
		}
		if q.Get("continue") == page.Metadata.Continue {
			return incomplete(path)
		}
		q.Set("continue", page.Metadata.Continue)
	}
}

const jsonType = "application/json"

func (s scan) inspect(req *Requirements) *core.Problem {
	r := s.report
	s.progress("Connecting to the API server")
	var version struct{ GitVersion string }
	if p := s.get("/version", jsonType, &version); p != nil {
		return p
	}
	r.Kubernetes = version.GitVersion
	if r.Kubernetes == "" {
		return incomplete("Kubernetes version")
	}
	s.progress("Identifying the cluster")
	var groups metav1.APIGroupList
	if p := s.get("/apis", jsonType, &groups); p != nil {
		return p
	}
	if !hasGroup(groups, "apps") {
		return incomplete("Kubernetes API groups")
	}
	if hasGroup(groups, "config.openshift.io") {
		r.Platform = "OpenShift"
		if p := s.openShiftIdentity(); p != nil {
			return p
		}
	} else {
		if slices.ContainsFunc(groups.Groups, func(g metav1.APIGroup) bool { return strings.HasSuffix(g.Name, ".openshift.io") }) {
			return incomplete("OpenShift identity API")
		}
		r.Platform = "Kubernetes"
		r.IdentitySource = "Namespace/kube-system.metadata.uid"
		var ns struct{ Metadata struct{ UID string } }
		if p := s.get("/api/v1/namespaces/kube-system", jsonType, &ns); p != nil {
			return p
		}
		if ns.Metadata.UID == "" {
			return incomplete("kube-system namespace UID")
		}
		r.ClusterID = ns.Metadata.UID
	}
	r.Checks = append(r.Checks, "Cluster identity and versions")
	s.progress("Checking node capacity")
	if p := s.nodes(); p != nil {
		return p
	}
	// Only look up product-specific providers on their intended platform.
	binding := req
	if binding != nil && binding.Platform != r.Platform {
		binding = nil
	}
	if r.Platform == "OpenShift" {
		if p := s.clusterOperators(binding); p != nil {
			return p
		}
	}
	s.progress("Checking existing installations")
	if p := s.ownership(groups, binding); p != nil {
		return p
	}
	if req == nil || len(req.Versions) == 0 {
		if len(r.Blockers) == 0 {
			s.progress("Checking inference provider APIs")
			if p := s.inferenceAPIs(groups); p != nil {
				return p
			}
		}
		r.Blockers = append(r.Blockers, core.Block("REQUIREMENTS_PENDING", "This preview cannot verify all product requirements.", "Use a build with verified prerequisites before installing."))
		return nil
	}
	versionToCheck := r.Kubernetes
	if r.Platform == "OpenShift" {
		versionToCheck = r.OpenShift
	}
	if req.Platform != r.Platform || !slices.Contains(req.Versions, versionToCheck) {
		r.Blockers = append(r.Blockers, core.Block("UNSUPPORTED_VERSION", "Platform or version is outside the CPU qualification.", "Use a qualified platform and version."))
	}
	return nil
}

func hasGroup(groups metav1.APIGroupList, name string) bool {
	return slices.ContainsFunc(groups.Groups, func(g metav1.APIGroup) bool { return g.Name == name })
}

func (s scan) openShiftIdentity() *core.Problem {
	r := s.report
	r.IdentitySource = "ClusterVersion/version.spec.clusterID"
	var cv struct {
		Spec   struct{ ClusterID string }
		Status struct {
			Conditions []struct{ Type, Status, Reason string }
			Desired    struct{ Version string }
			History    []struct{ State, Version string }
		}
	}
	if p := s.get("/apis/config.openshift.io/v1/clusterversions/version", jsonType, &cv); p != nil {
		return p
	}
	r.ClusterID = cv.Spec.ClusterID
	// Availability and failure are independent ClusterVersion conditions.
	// Report both without inventing an additional qualification policy.
	for _, condition := range cv.Status.Conditions {
		switch condition.Type {
		case "Available":
			switch condition.Status {
			case "True":
				r.PlatformStatus = "Available"
			case "False":
				r.PlatformStatus = "Unavailable"
			}
		case "Failing":
			if condition.Status == "True" {
				r.PlatformWarning = condition.Reason
				if r.PlatformWarning == "" {
					r.PlatformWarning = "ClusterVersion reports a failure"
				}
			}
		}
	}
	for _, h := range cv.Status.History {
		if h.State == "Completed" {
			r.OpenShift = h.Version
			break
		}
	}
	if r.ClusterID == "" || r.OpenShift == "" {
		return incomplete("OpenShift cluster ID or completed version")
	}
	if cv.Status.Desired.Version != r.OpenShift || len(cv.Status.History) == 0 || cv.Status.History[0].State != "Completed" {
		r.Blockers = append(r.Blockers, core.Block("CLUSTER_UPDATING", "OpenShift is changing versions.", "Wait for the cluster update to complete, then retry."))
	}
	return nil
}

func (s scan) nodes() *core.Problem {
	var cpu, memory resource.Quantity
	var missingCapacity bool
	r := s.report
	var total, ready, workers, readyWorkers, eligible int
	p := s.list("/api/v1/nodes", jsonType, func(n item) {
		total++
		_, worker := n.Metadata.Labels["node-role.kubernetes.io/worker"]
		if worker {
			workers++
		}
		isReady := false
		for _, c := range n.Status.Conditions {
			if c.Type == "Ready" {
				isReady = c.Status == "True"
				break
			}
		}
		if !isReady {
			return
		}
		ready++
		if worker {
			readyWorkers++
		}
		if n.Spec.Unschedulable || n.Metadata.Labels["kubernetes.io/os"] != "linux" || n.Metadata.Labels["kubernetes.io/arch"] != "amd64" {
			return
		}
		nodeCPU, nodeMemory := n.Status.Allocatable["cpu"], n.Status.Allocatable["memory"]
		if nodeCPU.Sign() <= 0 || nodeMemory.Sign() <= 0 {
			missingCapacity = true
			return
		}
		eligible++
		cpu.Add(nodeCPU)
		memory.Add(nodeMemory)
	})
	if p != nil {
		return p
	}
	r.TotalNodes, r.TotalReadyNodes, r.Workers, r.ReadyWorkers = total, ready, workers, readyWorkers
	if missingCapacity {
		return incomplete("allocatable CPU and memory")
	}
	r.ReadyNodes = eligible
	if r.ReadyNodes == 0 {
		r.Blockers = append(r.Blockers, core.Block("NO_CPU_NODES", "No Ready, uncordoned Linux amd64 nodes.", "Check node readiness and architecture, then retry."))
	} else {
		r.CPU, r.Memory = cpu.String(), memory.String()
		r.Checks = append(r.Checks, "Ready Linux amd64 nodes")
	}
	return nil
}

func (s scan) conflict(kind string, v item) {
	s.report.Records = append(s.report.Records, core.InstallationRecord{Kind: kind, Namespace: v.Metadata.Namespace, Name: v.Metadata.Name})
	name := v.Metadata.Name
	if ns := v.Metadata.Namespace; ns != "" {
		name = ns + "/" + name
	}
	s.report.Blockers = append(s.report.Blockers, core.Block("EXISTING_INSTALLATION", kind+" found: "+name, "Check the existing owner or choose a clean cluster."))
}

func (s scan) ownership(groups metav1.APIGroupList, req *Requirements) *core.Problem {
	before := len(s.report.Blockers)
	var evidence installationEvidence
	// A missing optional CRD is normal on a fresh cluster. If advertised,
	// a failed list (including 404) is inconclusive, never evidence of absence.
	for _, g := range groups.Groups {
		var plural string
		switch g.Name {
		case "datasciencecluster.opendatahub.io":
			plural = "datascienceclusters"
		case "dscinitialization.opendatahub.io":
			plural = "dscinitializations"
		default:
			continue
		}
		if g.PreferredVersion.Version == "" {
			return incomplete(g.Name)
		}
		path := "/apis/" + g.Name + "/" + g.PreferredVersion.Version + "/" + plural
		if p := s.list(path, jsonType, func(v item) {
			s.conflict(plural, v)
			if plural == "datascienceclusters" {
				evidence.dsc = append(evidence.dsc, v.Status.Phase)
			} else {
				evidence.dsci = append(evidence.dsci, v.Status.Phase)
			}
		}); p != nil {
			return p
		}
	}
	if hasGroup(groups, "operators.coreos.com") {
		if p := s.operators(req, &evidence); p != nil {
			return p
		}
	} else if req != nil {
		for _, dep := range req.Providers {
			s.missingProvider(dep)
		}
	}
	s.report.Installation = evidence.summary()
	s.progress("Checking Helm and installer records")
	reference := false
	seen := map[string]bool{}
	for _, path := range []string{"/api/v1/secrets", "/api/v1/configmaps"} {
		p := s.list(path, metadataOnly, func(v item) {
			l := v.Metadata.Labels
			name := v.Metadata.Name
			if path == "/api/v1/configmaps" && (strings.HasPrefix(name, "rhai-installation-") || strings.HasPrefix(name, "rhai-run-") || l["rhai.redhat.com/installation-id"] != "") {
				if name == "rhai-installation-reference" && v.Metadata.Namespace == "rhai-inference" && l["rhai.redhat.com/reference"] == "openshift-cpu" {
					s.report.ReferenceReceipt = true
				}
				s.conflict("Installer record", v)
				return
			}
			if l["owner"] != "helm" {
				return
			}
			release := l["name"]
			if release == "cert-manager" || strings.HasPrefix(release, "cert-manager-") {
				s.report.CertManager.State = "Helm records found"
			}
			key := v.Metadata.Namespace + "/" + release
			if key == "rhai-inference/kserve" && l["status"] == "deployed" {
				reference = true
			}
			if seen[key] {
				return
			}
			// Until #44 provides exact names, flag likely collisions, but
			// never infer a clean product graph from naming alone.
			if release == "" || release == "rhai" || strings.HasPrefix(release, "rhai-") || release == "kserve" || release == "rhods-operator" || release == "rhoai" || (req != nil && slices.Contains(req.HelmReleases, key)) {
				seen[key] = true
				s.conflict("Helm release metadata", v)
			}
		})
		if p != nil {
			return p
		}
	}
	if reference && hasGroup(groups, "serving.kserve.io") {
		s.referenceModel()
	}
	if before == len(s.report.Blockers) {
		s.report.Checks = append(s.report.Checks, "No known installation or ownership conflicts")
	}
	return nil
}

func (s scan) operators(req *Requirements, evidence *installationEvidence) *core.Problem {
	const olm = "/apis/operators.coreos.com/v1alpha1/"
	subs := map[string]item{}
	csv := map[string]string{}
	if p := s.list(olm+"subscriptions", jsonType, func(v item) {
		pkg := v.Spec.Name
		if pkg == "rhods-operator" || pkg == "opendatahub-operator" || pkg == "rhoai-operator" {
			s.conflict("OLM Subscription", v)
			evidence.subs = append(evidence.subs, v)
		}
		subs[v.Metadata.Namespace+"/"+pkg] = v
	}); p != nil {
		return p
	}
	if p := s.list(olm+"clusterserviceversions", jsonType, func(v item) {
		name := v.Metadata.Name
		if v.Metadata.Labels["olm.copiedFrom"] == "" && (strings.HasPrefix(name, "rhods-operator.") || strings.HasPrefix(name, "opendatahub-operator.") || strings.HasPrefix(name, "rhoai-operator.")) {
			s.conflict("ClusterServiceVersion", v)
			evidence.csvs = append(evidence.csvs, v)
		}
		csv[v.Metadata.Namespace+"/"+name] = v.Status.Phase
	}); p != nil {
		return p
	}
	if req == nil {
		return nil
	}
	for _, dep := range req.Providers {
		s.progress("Checking required providers")
		sub := subs[dep.Namespace+"/"+dep.Package]
		ready := sub.Spec.Channel == dep.Channel && csv[dep.Namespace+"/"+sub.Status.InstalledCSV] == "Succeeded"
		for _, api := range dep.APIs {
			group, res, ok := strings.Cut(api, "/")
			version, resourceName, valid := strings.Cut(res, "/")
			if !ok || !valid || resourceName == "" {
				return incomplete("provider contract")
			}
			var resources metav1.APIResourceList
			p := s.get("/apis/"+group+"/"+version, jsonType, &resources)
			if p != nil && p.Reason != "API_UNAVAILABLE" {
				return p
			}
			if p != nil || !slices.ContainsFunc(resources.APIResources, func(a metav1.APIResource) bool { return a.Name == resourceName }) {
				ready = false
			}
		}
		if !ready {
			s.missingProvider(dep)
		} else {
			s.report.Checks = append(s.report.Checks, "Reuse customer-managed "+dep.Package)
		}
	}
	return nil
}

func (s scan) missingProvider(dep Provider) {
	s.report.Blockers = append(s.report.Blockers, core.Block("PROVIDER_NOT_READY", dep.Package+" is missing or incompatible.", fmt.Sprintf("Ask the administrator to verify package %s, channel %s in %s and APIs %s, then retry.", dep.Package, dep.Channel, dep.Namespace, strings.Join(dep.APIs, ", "))))
}

// Check resource discovery only. Serving a CRD does not demonstrate a
// working controller or permission to adopt the provider.
func (s scan) inferenceAPIs(groups metav1.APIGroupList) *core.Problem {
	s.report.ServedAPIs = make(map[string][]string)
	for _, dep := range core.InferenceAPIs() {
		group, _, _ := strings.Cut(dep.GroupVersion, "/")
		found := []string{}
		if hasGroup(groups, group) {
			var resources metav1.APIResourceList
			if p := s.get("/apis/"+dep.GroupVersion, jsonType, &resources); p != nil {
				return p
			}
			if resources.GroupVersion != dep.GroupVersion || resources.APIResources == nil {
				return incomplete(dep.GroupVersion)
			}
			for _, name := range dep.Resources {
				if slices.ContainsFunc(resources.APIResources, func(a metav1.APIResource) bool {
					return a.Name == name && a.Namespaced == (name != "gatewayclasses" && name != "clusterissuers")
				}) {
					found = append(found, name)
				}
			}
		}
		s.report.ServedAPIs[dep.GroupVersion] = found
	}
	s.progress("Checking cert-manager availability")
	if p := s.certificates(hasGroup(groups, "cert-manager.io")); p != nil {
		return p
	}
	s.progress("Checking Gateway classes and listeners")
	return s.gateways()
}

// An optional workload observation never clears a Helm collision or establishes ownership.
func (s scan) referenceModel() {
	var model struct {
		Metadata struct {
			Annotations map[string]string
		}
		Status struct {
			Conditions []struct{ Type, Status string }
		}
	}
	const path = "/apis/serving.kserve.io/v1beta1/namespaces/rhai-models/inferenceservices/opt-125m"
	if s.get(path, jsonType, &model) != nil || model.Metadata.Annotations["rhai.redhat.com/reference"] != "openshift-cpu" {
		return
	}
	s.report.ReferenceModel = "Unknown"
	// KServe Standard copies observedGeneration from the predictor Deployment.
	// It cannot be compared with the InferenceService generation.
	for _, c := range model.Status.Conditions {
		if c.Type == "Ready" {
			switch c.Status {
			case "True":
				s.report.ReferenceModel = "Ready"
			case "False":
				s.report.ReferenceModel = "Not ready"
			}
			return
		}
	}
}
