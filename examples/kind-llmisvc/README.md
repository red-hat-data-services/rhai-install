# Serve OPT-125m on ARM64 Kind

Run from the repository root with ARM64 Podman and Kind v0.33.0.
The example uses Linux ARM64, Kubernetes 1.35 and the upstream vLLM
0.23.0 CPU image. It downloads the pinned model from Hugging Face.
Allow at least 2 CPUs and 2600 MiB for the workload in addition to the
control plane and controllers.

**Use an isolated cluster.** The controller can list and watch Secrets in
all namespaces, including the disposable signing key. It can write workload
Secrets in `models`. The endpoint has no authentication. Use loopback only.

## Smoke test the packaged charts

Use Helm 4.3.3 and Go 1.27.5 or newer. The test creates a disposable
cluster with its own kubeconfig and mounts `$HOME/tmp/auth.json` read-only
for registry.redhat.io. The [Kind profile](charts.yaml) supplies release
names, namespaces and values. In a deployment, GitOps or the `rhai` CLI
should provision release and workload namespaces before installing charts.
The disposable Kind test applies [namespaces.yaml](namespaces.yaml) for
that step. Kind already provides `default`. Keep the profile and example
manifests in sync when changing namespaces.

The smoke test uses the installed Gateway's HTTPS listener, certificate
reference and published Service DNS name. To use `tls.existingSecret`,
provision the Secret in the Gateway namespace with `ca.crt`. For example,
add a cert-manager Certificate to [issuer.yaml](issuer.yaml) that covers
the configured hostname and writes the named Secret.

```sh
make chart/package
make chart/smoke
```

The smoke test uses the existing archives. To run it directly, use

```sh
CHART_DIR=dist/charts go test -count=1 -timeout=40m -v ./tests/e2e/charts
```

In an IDE, debug [TestKindInference](../../tests/e2e/charts/kind_test.go)
with `CHART_DIR` set to an absolute path or a path relative to the repository
root. An unset variable skips the test. An empty value fails. Use
`-timeout=0` for breakpoints.

The test starts with one established LLM CRD. Helm installs the other.
After uninstalling and reinstalling the serving chart, the test verifies
that both CRDs kept their original UIDs. The provider and issuer must remain
ready with their original UIDs. The Gateway must keep its UID, generation
and Helm owner.

The restricted model user creates OPT-125m once. The administrator opens
the loopback port forward and supplies the public CA from the Gateway TLS
Secret. The test verifies the Gateway hostname and certificate and waits
for the model’s `/health` endpoint through the Gateway. It sends one HTTPS
completion request and expects a successful response with nonempty text. The disposable cluster is deleted on exit.

If the run fails, check the last completed step before retrying.

| Symptom | First check |
| --- | --- |
| Missing or duplicate chart archive | Package into an empty directory and pass the same `CHART_DIR` to both targets. |
| Operator image pull fails | Confirm the node has read-only access to the registry auth file and the account can pull the pinned image. |
| Model pod stays unready | Check available memory and access to Hugging Face. |
| HTTPS verification fails | Check the CA, listener hostname and [Gateway certificate](GATEWAY.md#choose-a-gateway). |

For an interactive investigation use the persistent cluster below.

## Continuous integration

The [Kind workflow](../../.github/workflows/kind-charts.yml) packages charts
and dry-runs each release with the [Kind profile](charts.yaml) on pull requests.
It checks both LLM API definitions, unique Helm release names per namespace,
the Gateway reference, HTTPS and matching workload namespaces.
Run `CHART_DIR=dist/charts go test -short -count=1 -v ./tests/e2e/...` after
packaging to repeat this check without a cluster or credentials.

Relevant pushes to `main` and manual runs on `main` also run the lifecycle
test against that build on ARM64.

Set the Actions secret `KIND_REGISTRY_AUTH_JSON` to a registry auth file
with pull-only access to the required images. The live job writes it to
`$HOME/tmp/auth.json`, mounts it read-only into Kind and removes it during
cleanup. Pull requests never receive this secret.

## Create the cluster

The manual walkthrough also uses kubectl, Helm 4.3.3, envsubst and curl.

Set `KUBECONFIG` to a dedicated file.
The node mounts `$HOME/tmp/auth.json` read-only for registry.redhat.io.
The file stays outside the example and Helm values.

```sh
export KIND_EXPERIMENTAL_PROVIDER=podman
d=examples/kind-llmisvc
test -r "$HOME/tmp/auth.json"
envsubst '${HOME}' < "$d/kind.yaml" | kind create cluster --name rhai-gh56 --config=- --wait 120s
```

## Install as administrator

Confirm the context is `kind-rhai-gh56`. Choose one provider path.

- **Existing provider**. Confirm its owner and permission to use the
  disposable CA. Leave its namespaces, CRDs, release and issuer untouched.
  This example expects the signing Secret `cert-manager/serving-ca` and
  the Ready ClusterIssuer `serving-issuer`. Stop if either is missing or
  the provider is incompatible. For another installation, set the KServe
  chart's `componentTLS.signingSecret` for workload signing and
  `componentTLS.issuerRef` for webhook certificates.
- **Fresh cluster**. Follow the [provider installation](../../components/cert-manager/README.md#install-on-a-fresh-cluster)
  and [create the test issuer](../../components/cert-manager/README.md#provide-an-issuer).
  For an interrupted installation, check [ownership](../../components/cert-manager/README.md#resume-an-interrupted-installation)
  before resuming.

For retained APIs, follow the [CRD reuse instructions](../../components/kserve/llmisvc/README.md)
before proceeding.

```sh
set -eu
d=examples/kind-llmisvc
test "$(kubectl config current-context)" = kind-rhai-gh56
kubectl wait --for=condition=Ready clusterissuer/serving-issuer --timeout=90s
kubectl create -f "$d/namespaces.yaml"
```

Run the admission check separately so you can retry it without recreating
the namespaces.

```sh
helm template kserve charts/kserve-llmisvc -n kserve --show-only templates/webhooks.yaml |
  kubectl create --dry-run=server -f -
```

If admission fails, check webhook endpoints and CA injection. Retry the
dry run after recovery.
Check [serving API ownership](../../components/kserve/llmisvc/README.md)
before resuming an interrupted API installation.

The next step installs the LLM controller,
its webhook and the two presets used by the example. The base supplies
restricted pod settings for both the initializer and the main container.
The ARM64 preset selects the image and node architecture.

```sh
set -eu
d=examples/kind-llmisvc
test "$(kubectl config current-context)" = kind-rhai-gh56
src=charts/kserve-llmisvc/crds
configs="$src/serving.kserve.io_llminferenceserviceconfigs.yaml"
services="$src/serving.kserve.io_llminferenceservices.yaml"
helm install kserve charts/kserve-llmisvc -n kserve --wait --timeout 3m
kubectl wait --for=condition=Ready -n kserve certificate/llmisvc-serving-cert --timeout=90s
kubectl wait --for=jsonpath='{.spec.conversion.webhook.clientConfig.caBundle}' -f "$configs" -f "$services" --timeout=90s
for index in 0 1; do
  kubectl wait --for=jsonpath="{.webhooks[$index].clientConfig.caBundle}" --timeout=90s \
    mutatingwebhookconfiguration/llminferenceservice.serving.kserve.io \
    validatingwebhookconfiguration/llminferenceservice.serving.kserve.io \
    validatingwebhookconfiguration/llminferenceserviceconfig.serving.kserve.io
done
kubectl create -f "$d/base.yaml" -f "$d/cpu-arm64.yaml"
kubectl wait --for=condition=Ready --timeout=90s -f "$d/base.yaml" -f "$d/cpu-arm64.yaml"
kubectl create -f "$d/user.yaml"
```

For [Gateway API routing](GATEWAY.md), continue there now. The remaining
steps here use a direct loopback connection.

## Run as the model user

Use kubectl impersonation to exercise the permissions in `user.yaml`.
The service runs one replica without a Gateway or scheduler. Expect
`Ready` and the digest from `cpu-arm64.yaml`. A timeout warrants inspection
of the service conditions, pod events and storage initializer logs.

```sh
d=examples/kind-llmisvc
model_user() {
  kubectl --context kind-rhai-gh56 --as=system:serviceaccount:models:model-user -n models "$@"
}
model_user create -f "$d/service.yaml"
model_user wait --for=condition=Ready --timeout=900s -f "$d/service.yaml"
model_user get pods -l app.kubernetes.io/name=opt-125m \
  -o jsonpath='{.items[*].status.containerStatuses[*].imageID}'
model_user port-forward --address 127.0.0.1 service/opt-125m-kserve-workload-svc 18056:8000
```

From another terminal at the repository root, send one completion request.

```sh
curl --fail-with-body --max-time 30 --json @examples/kind-llmisvc/request.json \
  http://127.0.0.1:18056/v1/completions
```

The observed ARM64 completion after trimming whitespace was
`J.C. and I am a student at`.

## Clean up

Stop port forwarding with Ctrl-C. In the first terminal delete the service.
The presets, provider, issuer and APIs remain available for another run.

```sh
model_user delete -f "$d/service.yaml" --timeout=90s
```

To remove the entire disposable cluster and all its data, use
`KIND_EXPERIMENTAL_PROVIDER=podman kind delete cluster --name rhai-gh56`.

## Package the charts

`make chart/lint` runs strict Helm lint. `make chart/template` renders all
six local charts with their default values. `make chart/package` runs both checks and writes the five
ARM64 Kind archives to `dist/charts`. Override `CHART_DIR` to change the
destination. See [source mappings](../../charts/sources.yaml) for upstream
revisions and paths.

Local chart directories, Helm chart names and package names share the
same lowercase component and role. Reserve `-crds` for API definitions.
Keep release names stable across chart renames.

| Local chart | Helm release | Release namespace |
| --- | --- | --- |
| [`cert-manager-operator`](../../charts/cert-manager-operator/values.yaml) | `cert-manager` | `default` |
| [`gateway-api-crds`](../../charts/gateway-api-crds/values.yaml) | `gateway-api` | `gateway-system` |
| [`sail-operator`](../../charts/sail-operator/values.yaml) | `sail-operator` | `default` |
| [`inference-gateway`](../../charts/inference-gateway/values.yaml) | `inference-gateway` | `kserve` |
| [`kserve-llmisvc`](../../charts/kserve-llmisvc/values.yaml) | `kserve` | `kserve` |

Use `helm show values dist/charts/kserve-llmisvc-*.tgz` to see the defaults
in the packaged chart. The [controller example](../../charts/kserve-llmisvc/README.md)
shows how to configure pull Secrets and resource limits.

The separate [kserve-runtimes](../../charts/kserve-runtimes/values.yaml) chart targets amd64 and stays outside the ARM64 preview.

Both xKS charts retain the upstream metadata, values, templates and CRDs.
They create their own namespaces, so store their releases in `default`. On Kind pass `--set-json 'imagePullSecrets=[]'`
to use node credentials. Reuse existing providers under their original owners.
Helm installs both KServe APIs from `crds/` on fresh clusters.
Check ownership before installing. Helm retains existing definitions on
upgrade and uninstall.
