// Package live provides read-only discovery for a fresh OpenShift or Kubernetes install.
package live

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

type Client struct {
	// Requirements is nil until the selected product supplies its prerequisites.
	Requirements *Requirements
}

const setup = "Log in with oc login or set KUBECONFIG, then retry."

func config() (*api.Config, *core.Problem) {
	cfg, err := clientcmd.NewDefaultClientConfigLoadingRules().Load()
	if err != nil {
		return nil, core.Block("KUBECONFIG_INVALID", "Cannot read kubeconfig.", setup)
	}
	if len(cfg.Contexts) == 0 {
		return nil, core.Block("NO_CONTEXTS", "No kubeconfig contexts found.", setup)
	}
	return cfg, nil
}

// Strip credentials, queries and fragments from display and diagnostic output.
func endpoint(server string) string {
	u, err := url.Parse(server)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

func localTarget(cfg *api.Config, name string) core.Target {
	ref := cfg.Contexts[name]
	t := core.Target{Name: name, Current: name == cfg.CurrentContext}
	if ref != nil {
		t.Cluster, t.Namespace, t.User = ref.Cluster, ref.Namespace, ref.AuthInfo
		if t.Namespace == "" {
			t.Namespace = "default"
		}
		if cluster := cfg.Clusters[ref.Cluster]; cluster != nil {
			t.Server = endpoint(cluster.Server)
		}
	}
	return t
}

func (Client) Contexts() ([]core.Target, *core.Problem) {
	cfg, p := config()
	if p != nil {
		return nil, p
	}
	targets := make([]core.Target, 0, len(cfg.Contexts))
	for name := range cfg.Contexts {
		targets = append(targets, localTarget(cfg, name))
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].Name < targets[j].Name })
	return targets, nil
}

func (c Client) Inspect(ctx context.Context, name string, progress func(string)) core.Inspection {
	r := core.Inspection{Context: name}
	cfg, p := config()
	if p != nil {
		return failure(r, p)
	}
	if name == "" {
		name = cfg.CurrentContext
		r.Context = name
	}
	ref := cfg.Contexts[name]
	if ref == nil || name == "" {
		return failure(r, core.Block("CONTEXT_NOT_FOUND", "No matching kubeconfig context.", "Select a context with --context NAME or set the current context."))
	}
	r.LocalTarget = localTarget(cfg, name)
	r.APIServer = r.LocalTarget.Server
	if r.APIServer == "" {
		return failure(r, core.Block("TARGET_INVALID", "This context has no usable API server.", setup))
	}
	cc := clientcmd.NewNonInteractiveClientConfig(*cfg, name, &clientcmd.ConfigOverrides{}, nil)
	rc, err := cc.ClientConfig()
	if err != nil {
		return failure(r, core.Block("KUBECONFIG_INVALID", "Cannot load the selected context.", setup))
	}
	rc.Timeout = 12 * time.Second
	rc.UserAgent = "rhai/discovery"
	client, err := rest.HTTPClientFor(rc)
	if err != nil {
		return failure(r, core.Block("CONNECTION_FAILED", "Cannot configure the cluster connection.", setup))
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if progress == nil {
		progress = func(string) {}
	}
	s := scan{progress: progress, ctx: ctx, client: client, base: strings.TrimRight(rc.Host, "/"), report: &r}
	if p := s.inspect(c.Requirements); p != nil {
		return failure(r, p)
	}
	return r
}

func failure(r core.Inspection, p *core.Problem) core.Inspection {
	r.Failed = true
	r.Blockers = append(r.Blockers, p)
	return r
}

type scan struct {
	progress func(string)
	ctx      context.Context
	client   *http.Client
	base     string
	report   *core.Inspection
}

// Only request metadata for Helm storage. Never fall back to Secret payloads.
const metadataOnly = "application/json;as=PartialObjectMetadataList;g=meta.k8s.io;v=v1"

func (s scan) get(path, accept string, into any) *core.Problem {
	req, err := http.NewRequestWithContext(s.ctx, http.MethodGet, s.base+path, nil)
	if err != nil {
		return core.Block("TARGET_INVALID", "Invalid API endpoint.", setup)
	}
	req.Header.Set("Accept", accept)
	resp, err := s.client.Do(req)
	if err != nil {
		return core.Block("CONNECTION_FAILED", "Cannot reach the API server.", "Check connectivity, credentials and the cluster certificate, then retry.")
	}
	defer func() { _ = resp.Body.Close() }()
	// Never include raw server bodies or transport errors in the report.
	resource := strings.SplitN(path, "?", 2)[0]
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return core.Block("UNAUTHENTICATED", "Credentials rejected for "+resource, setup)
	case http.StatusForbidden:
		return core.Block("ACCESS_DENIED", "Read access denied for "+resource, "Ask the cluster administrator for read access to this resource, then retry.")
	case http.StatusNotFound:
		return core.Block("API_UNAVAILABLE", "Required API or resource missing at "+resource, "Verify the target and required APIs, then retry.")
	case http.StatusOK:
		if json.NewDecoder(resp.Body).Decode(into) == nil {
			return nil
		}
	}
	return incomplete(resource)
}

func incomplete(path string) *core.Problem {
	return core.Block("DISCOVERY_INCOMPLETE", "Could not verify "+path, "Check API availability and access, then retry.")
}
