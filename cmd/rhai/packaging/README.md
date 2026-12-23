# Offline RHAI Inference packages

Use these packages for resource review only. They are unsigned and have no live apply path. The CLI demo still uses its isolated in-memory fixtures.

## Get the inputs once

From the repository root, use Helm 4, Python 3 with PyYAML, GitHub CLI with read access to the KServe fork, and curl. The [architecture source list](https://github.com/red-hat-data-services/rhai-install/blob/4861af8/docs/design/rhai-inference-poc/evidence/sources.yaml) identifies the KServe revision. The [Jetstack index](https://charts.jetstack.io/index.yaml) supplies the chart checksum. Version v1.21.4 is an offline sample pending provider qualification.

```bash
work="$(mktemp -d)"
gh api repos/red-hat-data-services/kserve/tarball/f4d172447ecc578535743eab64bb582ff0fae6de > "$work/source.tar.gz"
curl -fsSL https://charts.jetstack.io/charts/cert-manager-v1.21.4.tgz -o "$work/cert-manager-v1.21.4.tgz"
make build
```

## Render and check without a cluster

```bash
python3 cmd/rhai/packaging/render.py "$work" "$work/packages"
python3 cmd/rhai/packaging/check.py "$work" cmd/rhai/bin/rhai
```

Use a new output directory for each run. The renderer verifies the selected source tree and provider archive, then produces fixed Helm packages, separate CRD and KServe admission stages, rendered YAML and an inventory for each target. Each inventory records resource identities, chart and manifest digests and image references. The checker compares two builds byte for byte, exercises invalid overrides and compares resource kinds, scopes and source images with the corresponding CLI fixture.

| Sample | Provider assumptions | Endpoint |
| --- | --- | --- |
| OpenShift, Kubernetes 1.35.11 | Proposed shared cert-manager, namespaced issuer and Gateway | External GatewayClass, wildcard DNS and TLS credential placeholders |
| Kind, Kubernetes 1.36.1 | Reuse cert-manager, a namespaced serving-issuer and an external Gateway | HTTPRoute over HTTP |

Both use the source KServe controller chart in Standard mode, the full serving CRDs and the CPU runtime manifest. The renderer replaces source image defaults, removes unused example and optional image settings, and separates admission registration from controller deployment. Certificate generation owns the webhook Secret. The managed sample uses a bootstrap CA for webhook TLS. Endpoint TLS stays under platform ownership. Review the cert-manager RBAC in kube-system as well as both product and provider namespaces.

## Optional live authorization check

Review the inventory and select the intended context explicitly. The following check uses non-persistent `oc auth can-i` queries for get, create and patch. It does not run those operations against the listed objects.

```bash
python3 cmd/rhai/packaging/access.py "$work/packages/openshift/inventory.json" --context NAME
```

Denied or inconclusive checks exit 1. Missing APIs can remain unverified until the relevant CRDs exist. This is a preliminary resource check. It does not establish effective RBAC delegation, admission, namespace ownership, Helm storage permissions or runtime access. Live discovery remains GET-only and reports installation access as unverified.

## Remaining qualification

The package inputs are examples, independent of the user's current cluster. Namespace creation, external provider bindings, exact listener and route access, support for the target versions, image provenance, webhook readiness, workload evidence, signing and recovery require separate validation. Never use these review packages as approved releases.

## Private OpenShift experiment

For a real test deployment, use the [separate reference procedure](reference.md). It generates different charts for a digest-approved CLI install or a manual walkthrough. The offline review inventory cannot authorize those actions.
