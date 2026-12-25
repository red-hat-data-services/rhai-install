# Serve one model with LLMInferenceService on Kind

Prioritize a regular user getting a completion from one CPU replica over
loopback. Keep the standard InferenceService release out of this installation.
OpenShift, public routing and distributed scheduling follow separately.

## Acceptance for the Kind preview

The review covers a disposable Linux ARM64 cluster, an LLMInferenceService
and a loopback HTTPS connection to the Gateway. The model uses an upstream
ARM64 CPU image for testing. Keep #56 open for the broader qualification plan.

| Area | Evidence and limits |
| --- | --- |
| Chart inputs | [Source mappings](../../charts/sources.yaml) identify upstream revisions. The [Kind profile](../../examples/kind-llmisvc/charts.yaml) configures five releases. |
| Ownership | Confirm [provider ownership](../../components/cert-manager/README.md) and [CRD compatibility](../../components/kserve/llmisvc/README.md) manually before reuse. |
| Recovery | The [lifecycle test](../../tests/e2e/charts/kind_test.go) starts with one established CRD, preserves it and installs the missing API. Recovery from failed Helm release records remains manual. |
| Shared resources | On reinstall the test checks the original operator and issuer UIDs and the separately installed Gateway's UID, generation and Helm owner. Customer-managed Gateway implementations and other certificate providers remain unqualified. |
| Packaging | [Helm](../../examples/kind-llmisvc/README.md#package-the-charts) lints and renders six charts and packages the five used on ARM64. |

The [CI workflow](../../.github/workflows/kind-charts.yml) builds the preview
on pull requests. Live verification requires a trusted main-branch run with
registry credentials. The model user creates the workload after reinstall.
The test administrator opens the Gateway port forward and reads the CA. A fully unprivileged probe after installer exit remains open.

Defer OpenShift and shipped amd64 qualification. The isolated Kind profile
grants the controller cluster-wide Secret reads. See the [permission review](../../components/kserve/llmisvc/README.md#install-the-controller-on-disposable-kind)
before using it. The [release handoff](gh-56-inference-packaging.md#acceptance-and-handoff)
still calls for independent reviews and qualification evidence. Keep the
preview unsigned until the release checks are complete.

## Follow the module operator

The [shipped xKS hook](https://github.com/red-hat-data-services/RHOAI-Build-Config/blob/250dc8a62d0b3bf2b842550530205d74c9e0cbeb/helm/rhai-on-xks-chart/templates/hooks/_crs-definitions.tpl)
enables KServe on the Platform resource. The [module operator](https://github.com/red-hat-data-services/kserve/blob/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/pkg/kservemodule/components.go)
selects the [xKS overlay](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/config/overlays/odh-xks),
substitutes image and CA parameters, configures ingress, filters hardware
and fast variants and versions the presets.

Compare these outputs from that KServe revision before each import.

```sh
kustomize build config/overlays/odh-xks
helm template llmisvc charts/kserve-llmisvc-crd -n kserve
helm template llmisvc charts/kserve-llmisvc-resources -n kserve
```

The upstream Helm inputs already exist. KServe regenerates them with
`make generate-chart-manifests`. Maintain the Kind adaptation here.
The raw overlay renders one Deployment and 42 presets before filtering.
It drops the standard controller and ClusterStorageContainer. Its seven
CRDs have different owners in the pilot.

| API | Kind decision |
| --- | --- |
| LLMInferenceService and LLMInferenceServiceConfig | Stage both before the controller. Write v1alpha2 and verify v1alpha1 conversion. |
| ClusterServingRuntime | Retain a compatible existing definition. Verify whether the CPU preset requires an instance. |
| InferencePool in both API groups, InferenceModelRewrite and InferenceObjective | Leave out of the initial test. Verify discovery and reconciliation without a scheduler. |

## Verify one task per commit

1. **Stage the two LLM APIs.** Check ownership and schema compatibility.
   Bundle both pinned definitions in the controller chart under `crds/`.
   Retain them and their data on removal. Stop on any ownership conflict.
2. **Install the LLM controller.** Use the shipped
   `RELATED_IMAGE_ODH_KSERVE_LLMISVC_CONTROLLER_IMAGE`. Configure cert-manager
   for the webhook Service and both conversion endpoints. Verify injected CA
   bundles, real admission and a cross-version read. Check that the workers
   stay active beyond the two-minute cache timeout. Keep a single owner for
   `inferenceservice-config` and the webhook resources.
3. **Prove isolation.** Follow the xKS switches for SCC and monitoring.
   Limit the auth-disabled experiment to an isolated cluster and loopback.
   The Kind controller has cluster-wide Secret list and watch access,
   including the disposable signing key. Keep this grant away from model
   identities. Restrict workload writes to the model namespace and prove
   a privileged workload is rejected.
4. **Serve OPT-125m.** Start from the [CPU example](https://github.com/red-hat-data-services/kserve/blob/f4d172447ecc578535743eab64bb582ff0fae6de/docs/samples/llmisvc/opt-125m-cpu/llm-inference-service-facebook-opt-125m-cpu-no-scheduler.yaml).
   Omit the router entirely for loopback. Keep the CPU preset and required
   base configs only. Use non-root containers and the shipped x86 CPU digest.
   Pin model revision `27dcfa74d334bc871f3234de431e71c6eeba5dd6`.
   On Linux amd64 with AVX2, verify the running main container digest,
   send the [shared request](gh-56-inference-packaging.md#package-and-verify-the-serving-workload)
   and compare the normalized answer with the frozen reference. Allow 900s
   for readiness and 30s for the request. Repeat as a regular user after
   installer exit. Delete the test service and check provider retention.

## Kind observations

The shipped standard controller image identifies source revision
[2b5db95](https://github.com/red-hat-data-services/kserve/blob/2b5db95afe46be730335da1bb6e4b102df4e32b7/pkg/controller/v1beta1/inferenceservice/controller_setup_odh.go).
On Kubernetes 1.35 it admitted a runtime, then exited waiting for the
OpenShift APIServer cache. The xKS overlay removes that controller.
The [Kind chart](../../components/kserve/llmisvc/README.md) started both
LLM workers on arm64. A v1alpha2 preset reached Ready, converted to v1alpha1
and was deleted successfully. The [ARM64 example](../../examples/kind-llmisvc/README.md)
served OPT-125m with upstream vLLM 0.23.0. A fresh service created as the
restricted model user returned the same completion. The shipped amd64
runtime still needs separate qualification.

## ARM64 handoff

The local run used Kind v0.33.0, Kubernetes v1.35.0 and Helm 4.3.3.
Follow the [walkthrough](../../examples/kind-llmisvc/README.md) using the
local charts and bundled CRDs.

- **Recovery and reuse**. After a node restart, the existing service
  recovered. We removed the service, presets and KServe release, then
  reinstalled KServe against the same provider. The provider Helm revision
  stayed at one. Provider Deployments, issuer resources and all ten CRDs
  kept their UIDs and generations. This tested reuse of the existing Red Hat
  installation on Kind. Other provider distributions remain unverified.
- **Prediction**. With model-user permissions the fresh service returned
  `J.C. and I am a student at` after trimming whitespace. The v1alpha1
  preset read and the running container matched the ARM64 digest.
- **Failure cases**. [Pod admission](../../components/kserve/llmisvc/README.md#isolation-on-kind)
  blocked a privileged workload. A [scheduled renewal](../../components/cert-manager/README.md#recover-a-stalled-renewal)
  recovered after the disposable issuer was restored.
- **Review**. Separate admission and conversion CA waits address the fresh
  installation race. Retry instructions preserve existing namespaces.

The Gateway terminates HTTPS using a cert-manager certificate. The smoke
test waits for `/health` through the Gateway and sends one completion
request. It checks for nonempty text. Checksums, SBOMs and signing remain
release work.
