package live

import (
	"net/url"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// Read only the status and identity fields needed for candidate checks.
// No candidate is automatically selected or adopted.
type providerObject struct {
	Metadata struct {
		Name, Namespace   string
		Generation        int64
		Labels            map[string]string
		DeletionTimestamp *string
	}
	Spec struct {
		GatewayClassName, ControllerName string
		Listeners                        []struct {
			Name, Protocol string
			Port           int
			TLS            *struct{ CertificateRefs []struct{ Name string } }
		}
	}
	Status struct {
		ObservedGeneration int64
		AvailableReplicas  int
		Conditions         []providerCondition
		Addresses          []struct{ Value string }
		Listeners          []struct {
			Name           string
			Conditions     []providerCondition
			SupportedKinds []struct{ Group, Kind string }
		}
	}
	Endpoints []struct{ Conditions struct{ Ready *bool } }
}

type providerCondition struct {
	Type, Status       string
	ObservedGeneration int64
}

func current(conditions []providerCondition, generation int64, checks ...string) bool {
	for _, check := range checks {
		if generation <= 0 || !slices.ContainsFunc(conditions, func(c providerCondition) bool {
			return c.Type == check && c.Status == "True" && c.ObservedGeneration == generation
		}) {
			return false
		}
	}
	return true
}

func (s scan) providerList(path, selector string, visit func(providerObject)) *core.Problem {
	q := url.Values{"limit": {"200"}}
	if selector != "" {
		q.Set("labelSelector", selector)
	}
	for {
		var page struct {
			Metadata struct{ Continue string }
			Items    []providerObject
		}
		if p := s.get(path+"?"+q.Encode(), jsonType, &page); p != nil {
			return p
		}
		if page.Items == nil {
			return incomplete(path)
		}
		for _, obj := range page.Items {
			if obj.Metadata.Name == "" {
				return incomplete(path)
			}
			visit(obj)
		}
		next := page.Metadata.Continue
		if next == "" {
			return nil
		}
		if next == q.Get("continue") {
			return incomplete(path)
		}
		q.Set("continue", next)
	}
}

func (s scan) certificates(groupPresent bool) *core.Problem {
	r := s.report
	check := &r.CertManager
	const name = "app.kubernetes.io/name"
	var count, available int
	components := map[string]bool{}
	var namespace, version string
	consistent := true
	p := s.providerList("/apis/apps/v1/deployments", name+" in (cert-manager,webhook,cainjector,cert-manager-webhook,cert-manager-cainjector)", func(d providerObject) {
		labels := d.Metadata.Labels
		role := labels[name]
		if role != "cert-manager" && !strings.HasPrefix(role, "cert-manager-") && labels["app.kubernetes.io/instance"] != "cert-manager" && !strings.HasPrefix(d.Metadata.Name, "cert-manager-") {
			return
		}
		role = strings.TrimPrefix(role, "cert-manager-")
		v := labels["app.kubernetes.io/version"]
		if count == 0 {
			namespace, version = d.Metadata.Namespace, v
		}
		count++
		if namespace == "" || namespace != d.Metadata.Namespace || version != v || components[role] {
			consistent = false
		}
		components[role] = true
		if d.Metadata.DeletionTimestamp == nil && d.Metadata.Generation > 0 && d.Status.ObservedGeneration == d.Metadata.Generation && d.Status.AvailableReplicas > 0 && slices.ContainsFunc(d.Status.Conditions, func(c providerCondition) bool { return c.Type == "Available" && c.Status == "True" }) {
			available++
		}
	})
	if p != nil {
		return p
	}
	switch {
	case !groupPresent && check.State == "Helm records found":
		check.Action = "Ask the owner to reconcile existing cert-manager Helm records before provisioning."
	case !groupPresent && count == 0:
		if problem := s.list("/apis/apiextensions.k8s.io/v1/customresourcedefinitions", metadataOnly, func(v item) {
			if strings.HasSuffix(v.Metadata.Name, ".cert-manager.io") {
				check.State = "orphaned CRDs"
				check.Action = "Ask the provider owner to reconcile cert-manager CRDs before provisioning."
			}
		}); problem != nil || check.State != "" {
			return problem
		}
		check.State = "missing"
		check.Action = "Review the proposed shared cert-manager installation and verify the issuer binding."
	case len(r.ServedAPIs["cert-manager.io/v1"]) != 3:
		check.State = "incomplete APIs"
		check.Action = "Ask the provider owner to repair the v1 APIs before reuse."
	case !consistent || !components["cert-manager"] || !components["webhook"] || !components["cainjector"] || available != 3:
		check.State = "controllers unverified"
		check.Action = "Verify one available cert-manager controller, webhook and CA injector in the same namespace."
	default:
		check.State = "webhook unverified"
		check.Action = "Check the cert-manager webhook service and its ready endpoints."
		ready := false
		if p := s.providerList("/apis/discovery.k8s.io/v1/namespaces/"+url.PathEscape(namespace)+"/endpointslices", "kubernetes.io/service-name=cert-manager-webhook", func(o providerObject) {
			if o.Metadata.DeletionTimestamp != nil {
				return
			}
			for _, ep := range o.Endpoints {
				if ep.Conditions.Ready != nil && *ep.Conditions.Ready {
					ready = true
				}
			}
		}); p != nil {
			return p
		}
		if ready {
			check.State = "reuse candidate"
			check.Version = version
			check.Action = "Verify the provider version and owner, then bind a ready Issuer or ClusterIssuer."
		}
	}
	return nil
}

const gatewayBase = "/apis/gateway.networking.k8s.io/v1/"

func (s scan) gateways() *core.Problem {
	r := s.report
	check := &r.Gateway
	if len(r.ServedAPIs["gateway.networking.k8s.io/v1"]) != 3 {
		check.State = "incomplete APIs"
		check.Action = "Ask the administrator to provide Gateway API v1 and a compatible controller."
		return nil
	}
	classes := map[string]bool{}
	classCount := 0
	if p := s.providerList(gatewayBase+"gatewayclasses", "", func(c providerObject) {
		classCount++
		if c.Metadata.DeletionTimestamp == nil && c.Spec.ControllerName != "" && current(c.Status.Conditions, c.Metadata.Generation, "Accepted") {
			classes[c.Metadata.Name] = true
		}
	}); p != nil {
		return p
	}
	if len(classes) == 0 {
		check.State = "no accepted GatewayClass"
		check.Action = "Cluster administrator · check GatewayClass acceptance and controller health."
		if classCount == 0 {
			check.State = "no GatewayClass found"
			check.Action = "Cluster administrator · provide a controller and GatewayClass."
			if r.Platform == "OpenShift" {
				check.Action = "Cluster administrator · configure an Ingress Operator GatewayClass."
			}
		}
		return nil
	}
	var total, programmed, candidates int
	if p := s.providerList(gatewayBase+"gateways", "", func(g providerObject) {
		total++
		if g.Metadata.DeletionTimestamp != nil || !classes[g.Spec.GatewayClassName] || !current(g.Status.Conditions, g.Metadata.Generation, "Accepted", "Programmed") {
			return
		}
		programmed++
		if endpointCandidate(g, r.Platform == "OpenShift") {
			candidates++
		}
	}); p != nil {
		return p
	}
	switch {
	case total == 0 && len(classes) == 1:
		check.State = "accepted class only"
		check.Action = "Verify the external controller, DNS, listener credentials and route access before approving a namespaced Gateway."
		for class := range classes {
			check.ClassName = class
		}
	case programmed == 0:
		check.State = "no programmed Gateway"
		check.Action = "Provide an accepted, programmed Gateway using an accepted GatewayClass."
	case candidates == 0:
		check.State = "listener not ready"
		check.Action = "Verify the address, HTTPRoute listener, TLS settings and resolved references."
	case candidates == 1:
		check.State = "endpoint candidate"
		check.Action = "Confirm Gateway ownership, hostname, DNS, TLS and route access from the serving namespace."
	default:
		check.State = "multiple candidates"
		check.Action = "Choose a Gateway and verify its hostname and namespace access before reuse."
	}
	return nil
}

func endpointCandidate(g providerObject, requireTLS bool) bool {
	if !slices.ContainsFunc(g.Status.Addresses, func(a struct{ Value string }) bool { return strings.TrimSpace(a.Value) != "" }) {
		return false
	}
	for _, l := range g.Spec.Listeners {
		if l.Name == "" || l.Port <= 0 {
			continue
		}
		if l.Protocol == "HTTPS" {
			if l.TLS == nil || len(l.TLS.CertificateRefs) == 0 || l.TLS.CertificateRefs[0].Name == "" {
				continue
			}
		} else if requireTLS || l.Protocol != "HTTP" {
			continue
		}
		for _, status := range g.Status.Listeners {
			if l.Name != status.Name || !current(status.Conditions, g.Metadata.Generation, "Accepted", "Programmed", "ResolvedRefs") {
				continue
			}
			for _, kind := range status.SupportedKinds {
				if kind.Group == "gateway.networking.k8s.io" && kind.Kind == "HTTPRoute" {
					return true
				}
			}
		}
	}
	return false
}
