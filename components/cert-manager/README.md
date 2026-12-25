# Certificate services on Kind

## Reuse an existing provider

Use `helm list -A` to identify the release. Confirm permission with the
provider and issuer owners. Check the cert-manager v1 APIs, controller,
webhook and cainjector. For xKS, also check the operator and its managed
`CertManager/cluster`. Confirm that `serving-issuer` is Ready and references
the approved signing Secret `serving-ca`.
Skip provider and issuer installation on success. If ownership is unclear
or resources conflict, resolve that with the owner before proceeding.

## Install on a fresh cluster

Run from the repository root with Helm 4.3.3 and Kubernetes 1.35.
The xKS chart creates both namespaces and installs its eight CRDs.
Confirm the context, registry access and absence of an existing provider.
Stop on unknown ownership or missing read access. For a retry, follow the
recovery steps below before writing.
The operator can manage cluster RBAC and signing permissions for its operands.
Only a cluster administrator should opt in.

```sh
set -eu
kubectl config current-context
helm list -A
kubectl get namespaces cert-manager cert-manager-operator --ignore-not-found
kubectl get -f charts/cert-manager-operator/crds --ignore-not-found
```

If provider resources already exist, confirm ownership before proceeding.
Helm skips existing CRDs.

```sh
helm install cert-manager charts/cert-manager-operator -n default \
  --set-json 'imagePullSecrets=[]' --wait --timeout 3m
for deployment in cert-manager cert-manager-webhook cert-manager-cainjector; do
  kubectl -n cert-manager wait --for=create "deployment/$deployment" --timeout=3m
  kubectl -n cert-manager wait --for=condition=Available "deployment/$deployment" --timeout=3m
done
kubectl describe certmanager cluster
```

Check for degraded conditions even when all three deployments are ready.
On failure inspect the operator events and fix the reported permission or
image pull.

## Resume an interrupted installation

Check `helm list -A`, namespace ownership and the live CRDs before retrying.
The release lives in `default`. The chart retains both namespaces on removal.
Stop on unknown ownership or a schema mismatch. Never adopt retained objects
automatically. For a deployed release you own, resume at the deployment waits.
For a failed release inspect `helm history cert-manager -n default` first.

Kind supplies registry access through the node. To use the chart's default
`rhai-pull-secret` instead, omit the override and ensure the Secret is available
in both namespaces. Verify the four ServiceAccounts after reconciliation.

## Provide an issuer

The administrator supplies a Ready ClusterIssuer named `serving-issuer`.
Only on disposable Kind clusters, create a private test CA with the fixture.

```sh
kubectl wait --for=jsonpath='{.webhooks[0].clientConfig.caBundle}' \
  validatingwebhookconfiguration/cert-manager-webhook --timeout=90s
kubectl create --dry-run=server -f examples/kind-llmisvc/issuer.yaml
kubectl create -f examples/kind-llmisvc/issuer.yaml
kubectl wait --for=condition=Ready clusterissuer/serving-issuer --timeout=90s
```

If the dry run fails, check webhook endpoints and CA injection before
retrying. For an existing fixture, verify its owner and resume at the Ready wait.
Retain the provider, namespaces, CRDs and issuer when removing serving.

## Source and verification

Refresh from [odh-gitops](https://github.com/red-hat-data-services/odh-gitops/tree/c1972976822cfd5348415131048cb9deb270676d/charts/dependencies/cert-manager-operator)
chart 1.1.0, bundle 1.18.1, operand 1.18.4. Review all eight CRDs before updating
[the source mapping](../../charts/sources.yaml).
Copy `Chart.yaml`, `values.yaml`, `templates/` and `crds/` unchanged.
Review signing, RBAC and OpenShift permissions before opting in.
Include the upstream repository license in the chart directory.
ACME solver and IstioCSR images are optional.

On Kind v0.33.0 arm64 the operator reconciled without API stubs.
The webhook received its CA bundle and a test certificate reached revision
two after a DNS change.

## Recover a stalled renewal

A valid certificate can stay Ready while renewal is blocked. Inspect the
Certificate's `status.renewalTime`, `status.revision`, the Issuing condition
and the newest CertificateRequest in the same namespace. If it reports a
missing issuer, have its owner restore it. Verify the issuer becomes Ready,
the request succeeds and the certificate revision advances.

We tested this in a disposable namespace on ARM64 Kind with a self-signed
Issuer and a Certificate using `duration: 1h` and `renewBefore: 59m`.
Removing that test issuer after revision one left the certificate Ready
and Issuing at the scheduled renewal. Restoring it completed the pending
request at revision two without replacing the Certificate. Leave the
serving issuer and its signing key untouched.
