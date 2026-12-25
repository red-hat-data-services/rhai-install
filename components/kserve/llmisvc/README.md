# Stage the LLM APIs on Kind

The local chart includes the two schemas from
[KServe at f4d1724](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/charts/kserve-llmisvc-crd/templates).
After [checking the provider](../../cert-manager/README.md), inspect existing APIs and releases.

```sh
kubectl get -f charts/kserve-llmisvc/crds --ignore-not-found
helm list -n kserve
```

Helm installs missing definitions before the controller. Reuse retained
CRDs only with the API owner's approval. Confirm they are established and
compare their specs, conversion webhook and CA source with the chart.
The injected CA bundle can rotate. Leave upgrades to the API owner.
If the `kserve/kserve` release is deployed, resume verification.

Both definitions store v1alpha2. Retain them and their data on removal.
Before using v1alpha1, install the matching controller in `kserve` and wait for
`Certificate/llmisvc-serving-cert`. Verify CA injection for both definitions
and connectivity to `llmisvc-webhook-server-service` on port 443 at `/convert`.
Read back a disposable v1alpha2 preset via v1alpha1 and compare its image.
Keep conversion available while clients or stored data need it.

## Install the controller on disposable Kind

**This grants the controller read access to every Secret in the cluster.**
The cache filters by label and signing Secret name. Kubernetes authorizes
the underlying list and watch across all namespaces, including the test CA
private key. Do not use this profile on a shared cluster.

Use the [Kind test issuer](../../cert-manager/README.md#provide-an-issuer).
Prepare the `kserve` and `models` namespaces before installation. The
conversion webhook Service must be in `kserve`. Keep `models` separate and
enforce restricted pod security there.

```sh
kubectl config current-context
kubectl wait --for=condition=Ready clusterissuer/serving-issuer --timeout=90s
helm install kserve charts/kserve-llmisvc -n kserve --wait --timeout 3m
kubectl wait -n kserve --for=condition=Ready certificate/llmisvc-serving-cert --timeout=90s
kubectl logs -n kserve deployment/llmisvc-controller-manager | grep 'Starting workers'
```

Look for both LLMInferenceService and LLMInferenceServiceConfig workers.
If either is missing, inspect the first failed watch before retrying.
Deployment readiness can precede a cache timeout.

## How this follows xKS

The [xKS overlay](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/config/overlays/odh-xks)
selects the LLM controller, cert-manager and the SCC, monitoring and
authentication switches. Its ClusterRole grants Secret writes as well as
reads. The local ClusterRole grants only the two Secret verbs the
[controller cache](https://github.com/red-hat-data-services/kserve/blob/2b5db95afe46be730335da1bb6e4b102df4e32b7/cmd/llmisvc/manager_options_odh.go)
needs. A namespaced Role allows the controller to manage workload
certificates, Services, Deployments and NetworkPolicies in `models`.
Keep unrelated Secrets out of this namespace. The controller checks the
merged model specification with a server-side create dry run and watches
ClusterRoleBindings during cleanup. The leader lease belongs in `kserve`.

Refresh against the three renders in the [pilot plan](../../../docs/plans/gh-56-kind-llmisvc.md).
Use the shipped xKS controller and initializer digests. Keep the Kind CA
reference in the Deployment aligned with the test fixture. The issuerRef
value controls webhook issuance only. For [Gateway API routing](../../../examples/kind-llmisvc/GATEWAY.md),
set `gatewayRef` to an existing Gateway's namespace/name. Leave it empty
for loopback. KServe discovers Gateway API and Istio watches at startup
when their CRDs are present. Only the routed profile can write HTTPRoutes
in `models`. Scheduling and workload TLS remain outside this test.

## Verify preset reconciliation on ARM64

The Red Hat x86 CPU digest has no arm64 manifest. The test preset uses
the [upstream ARM64 image](https://docs.vllm.ai/en/stable/getting_started/installation/cpu/index.html)
`vllm/vllm-openai-cpu:v0.23.0-arm64` by digest. It stays outside the product
inventory. The container imported vLLM 0.23.0 on aarch64.

```sh
preset=examples/kind-llmisvc/cpu-arm64.yaml
kubectl create -f "$preset"
kubectl wait --for=condition=Ready --timeout=90s -f "$preset"
kubectl get llminferenceserviceconfigs.v1alpha1.serving.kserve.io vllm-cpu-arm64 \
  -n models -o jsonpath='{.spec.template.containers[0].image}'
kubectl delete -f "$preset" --timeout=45s
```

Check that the converted image matches the preset digest. This exercises
the controller and webhook without downloading model weights.

## Isolation on Kind

Keep the `models` namespace at the restricted Pod Security level. On
Kubernetes 1.35 the model user could create an LLMInferenceService with
`privileged: true` and `allowPrivilegeEscalation: true` on `main`.
The controller created a Deployment, but Pod admission rejected the
privileged container. Check ReplicaSet events for `FailedCreate` and
`violates PodSecurity`. Delete the rejected service as the model user.

We checked effective access with `kubectl auth can-i` for the controller,
model user and workload's default ServiceAccount. None could create Pods
directly, patch Deployments in `kserve` or `cert-manager`, or create
ClusterRoleBindings. Only the controller could create Deployments in
`models` or list Secrets cluster-wide. Use a disposable cluster with
no unrelated workloads or credentials.
