---
title: Target design for the RHAI Inference CPU POC
status: draft
date: 2026-12-18
role: consolidated design narrative for #55 (current-state decomposition, target selection, fork decision)
---

# Target design for the RHAI Inference CPU POC

This document holds the complete design narrative for [issue #55](https://github.com/red-hat-data-services/rhai-install/issues/55): the decomposition of the shipped 3.6 assembly, the selected target architecture with its evidence and rejected alternatives, and the fork decision. Machine-readable records: [sources.yaml](evidence/sources.yaml), [assembly-map.yaml](evidence/assembly-map.yaml), [prerequisites.yaml](contracts/prerequisites.yaml), [ownership.yaml](contracts/ownership.yaml), [composition.yaml](target/composition.yaml), [target-contract.yaml](target/target-contract.yaml). Nothing here is implemented; no cluster has run anything; every compatibility statement cites the pinned source that motivates it.

## Part I - Decomposition of the shipped assembly

This document explains the responsibility map in [assembly-map.yaml](evidence/assembly-map.yaml): what the shipped 3.6 assembly actually does, why packaging it unchanged cannot meet the target, and where every observed duty goes. It works from the verified inputs in [sources.yaml](evidence/sources.yaml) — the packaged chart, the platform operator and CCM at `rhods-operator@6c093610`, the serving module at `kserve@f4d1724`, and the CCM dependency charts at `odh-gitops@c197297`. Dispositions here are proposals that [task 004](https://github.com/red-hat-data-services/rhai-install/issues/55) must review; nothing is decided yet.

### The assembly being removed

An offline render of the shipped chart (Azure profile) produces 51 objects: 5 Namespaces, 2 CRDs, 3 Deployments, 1 `CertManager` CR, 5 hook Jobs, and their RBAC. The serving stack itself is **not** in the render — it is applied at runtime from manifests embedded in the operator image. The full chain is:

```text
helm install rhai-on-xks-chart
  └─ installs: rhai-operator (assembly), azure-cloud-manager (CCM),
     cert-manager-operator subchart, engine + platform CRDs, 5 hook Jobs
        └─ post-install-crs hook creates KubernetesEngine CR → Platform CR → Kserve CR
              └─ CCM reconciles engine CR → renders lws/sail/gateway-api/rhcl
                 charts (SSA), bootstraps PKI, monitors dependency health
              └─ platform operator reconciles Platform CR → deploys kserve
                 module operator from /opt/manifests
                    └─ module operator renders 7 component bundles
                       (KServe controllers, odh-model-controller, …)
                          └─ Kserve CR reconciles → serving stack runs
```

Each hop in this chain is an **operator installing an operator**, with wrapper CRs (`Platform`, `Kserve`, provider `KubernetesEngine`) whose own doc-comments describe them as reconcile triggers rather than user-facing state. That is precisely the pattern the [target architecture](https://github.com/red-hat-data-services/rhai-install/blob/main/docs/adr/0004-product-scoped-installation.md) removes, and why the chart README's warning that `helm install --wait` is unsupported is structural, not incidental: hooks wait on CRDs registered by operators the hooks themselves create, while the operator needs cert-manager before it can start.

### Where the duties go

### Finite install-time duties → charts and explicit stages

| Duty (map ID) | Target |
| --- | --- |
| Provider selection/validation (`CHART-PROVIDER-SELECT`) | Chart values schema; the POC targets do not fake a cloud identity |
| Namespace/secret creation, pull-secret wiring (`CHART-PULL-SECRET`) | Chart resources with explicit Secret references; credentials never committed |
| Wrapper-CR creation with CRD waits (`CHART-HOOK-CRS`, `CHART-PLATFORM-WRAPPER`, `KSM-MODULE-CR`, `CCM-ENGINE-API`) | Ordered chart releases plus bounded readiness stages; module enablement becomes product composition metadata; wrapper CRDs disappear |
| Post-render defaulting (`KSM-POST-RENDER-DEFAULTING`) and image maps (`KSM-IMAGE-MAPS`) | Charts render final configuration deterministically; every image digest-pinned in values, including model-start pulls |
| Uninstall/upgrade cleanup hooks (`CHART-HOOK-UNINSTALL`, `CHART-HOOK-UPGRADE-CLEANUP`) | Explicit removal stages; the 3.5→3.6 cert-manager migration is out of POC scope (fresh install only) |

### Continuous duties → only where genuinely needed

The assembly layer performs continuous work in three places. Each is resolved, not merely dropped:

1. **CCM dependency supervision** (`CCM-CHART-POLICY-STATE`, `CCM-RENDER-APPLY`, `CCM-DEPENDENCY-HEALTH`, `CCM-TWOPHASE-REMOVAL`, `CCM-GC`, `CCM-ISTIO-FINALIZER-ORDER`). The managed/cleaning/excluded state machine, SSA apply, drift GC and deferred two-phase removal exist because dependencies are owned by a controller. In the target, each dependency becomes either a customer-owned provider (external, with a conformance contract) or an installer-managed Helm release whose install/uninstall ordering is an explicit finite stage. The two-phase semantics — operand CR before controller, workloads before service-account/RBAC — must be preserved in those stages, and the Unmanaged-marks-healthy shortcut must not be copied: absence of a provider is a conformance question, not an automatic pass.
2. **Module hardware reaction** (`KSM-HARDWARE-PRESETS`). Presets are re-rendered when accelerator inventory changes and self-healed when deleted. The CPU graph has an empty accelerator set, so this duty is **excluded**, and the exclusion must be explicit: if any well-known CPU configuration still needs lifecycle management, task 004 must name an owner rather than retain the module for it.
3. **Domain serving reconciliation.** The upstream KServe controllers (InferenceService, LLMInferenceService, localmodel, …) and `odh-model-controller` reconcile user-created resources. These are genuine domain controllers that survive the decomposition — but *which* of them the CPU graph needs is task 004's decision, made from actual duties (routes, metrics, KEDA, registry sync), never from the xKS metadata switch (`KSM-OMC-METADATA-EXCLUSION`), which only changes reported release lists.

### Infrastructure → customer-owned by default

The inference gateway hook (`CHART-HOOK-GATEWAY`) builds a Gateway, CA bundle and config on top of APIs the CCM installed, waiting on `rhai-ca` and the `istio` GatewayClass. The [target binding](#gateway-ownership-and-replacement) separates the external Gateway API implementation from the optional chart that provisions one Gateway. The [certificate contract](#component-certificates-and-trust) separates the provider from the product's certificate requests.

### Excluded paths — inventory retained, nothing silently dropped

`xks-gateway` (`CHART-XKS-GATEWAY-SUBCHART`), MaaS and AI Grid (`CHART-MAAS-AIGRID`), LWS (`DEP-LWS`), RHCL/Kuadrant (`DEP-RHCL`), GPU/accelerator presets, ModelExpress, WVA, ModelCache, observability and console dashboards are all **inventoried with dispositions and follow-ups** rather than deleted from the analysis. They are not part of the CPU serving outcome; some (Sail/Istio, gateway-api) are *conditional* on task 004's endpoint and serving-mode choices.

### Post-install visibility: why render-only analysis fails

An offline render of the shipped chart yields 51 objects — and **none of the serving stack**. Everything that matters after `helm install` completes is produced by hook Jobs, operator-embedded manifests and continuous post-render enforcement: the wrapper-CR chain (PI-1), the entire serving deployment (PI-2), the CCM-managed dependency charts including Istio itself on xKS (PI-3), the runtime ConfigMap forcing that would revert chart-level settings (PI-4), accelerator presets (PI-5), the inference gateway (PI-6), the PKI chain and lifecycle machinery (PI-7) and versioned upgrade residue (PI-8). The full inventory with duty cross-references lives in `evidence/assembly-map.yaml` (`post_install_visibility_inventory`). This is both a finding about the shipped assembly — its real surface cannot be reviewed from templates — and a standing instruction for any future investigation of shipped RHAI artifacts: trace the operator image, the hooks and the post-render hooks, or the inventory is simply wrong.

### Boundaries and open questions carried forward

- **odh-model-controller inclusion** is undecided: its OpenShift-specific duties (routes, service-CA) are partially deleted by the xKS overlay, but its remaining behavior must be weighed against the native endpoint path. Decided in task 004.
- **vLLM CPU image source repository** remains unverified (from [sources.yaml](evidence/sources.yaml)); any fork decision must close that gap first.
- **Sail/Istio and gateway-api** are conditional dependencies; their inclusion depends on the serving mode and endpoint selected in task 004, and the Sail webhook workaround (`CCM-SAIL-WEBHOOK-WORKAROUND`) must not be inherited silently.
- **Effective authority**: the shipped operator ClusterRole (95 rules, `apiGroups:["*"]` over deployments/services/statefulsets) is a reminder that removing the *code* that installs controllers is not the same as removing the *authority*; task 003 defines the enforceable boundary the target must demonstrate.

### What this map is not

No duty here is "implemented", no runtime compatibility is claimed, and no bundle/component/provider selection is final. The map's job is to make the *complete* behavior of the shipped assembly visible so task 004 can compose the target graph without losing a responsibility — and so the five acceptance checks of [issue #55](https://github.com/red-hat-data-services/rhai-install/issues/55) can be audited against it.

## Part II - The selected target

This document records the recommended target graph for [issue #55](https://github.com/red-hat-data-services/rhai-install/issues/55), the evidence behind each selection, the rejected alternatives, and what remains open. The machine-readable selection is [composition.yaml](target/composition.yaml); the fork decision is Part III below. Nothing here is implemented, and no runtime claim is made — every compatibility statement cites the pinned source that motivates it.

### Selected serving API and mode: Standard `InferenceService`

**Decision:** `serving.kserve.io/v1beta1 InferenceService` in **Standard** (raw deployment) mode, with the chart's Knative default explicitly overridden.

At `kserve@f4d1724`, Standard mode supports HTTPRoute and Ingress reconciliation without Knative. The selected endpoint mode determines which APIs and infrastructure the installation needs.

### Endpoint standardization: HTTPRoute with a three-mode configuration

**Decision:** a typed `endpoint.mode` value — `httproute` (default) | `ingress` | `none` — mapped by the chart onto the two KServe booleans (`enableGatewayApi`, `disableIngressCreation`), never inherited from chart defaults:

| Mode | Config | Traffic path |
| --- | --- | --- |
| `httproute` | `enableGatewayApi: true`, `disableIngressCreation: false` | KServe creates one HTTPRoute per ISVC attached to the resolved Gateway |
| `ingress` | `enableGatewayApi: false`, `disableIngressCreation: false` | KServe creates a raw Ingress (recorded fallback) |
| `none` | `disableIngressCreation: true` | No route objects at all — port-forward, in-cluster calls, or customer-managed routing; this **is** the shipped 3.6 behavior |

**Evidence:** `factory.go` selects `NewRawHTTPRouteReconciler` when `EnableGatewayAPI`, else `NewRawIngressReconciler`; both skip when `DisableIngressCreation` (`kube_ingress_reconciler.go:110`, `httproute_reconciler.go:1120`); the distro build has no ODH fork in this path.

### Component certificates and trust

The certificate design follows [PR #61](https://github.com/red-hat-data-services/rhai-install/blob/7369b650f72c9872095ccbfe0e358d4090ab0fc1/docs/adr/0009-standardize-certificate-management.md). On both targets KServe uses cert-manager for component TLS. Its chart declares the Certificate, issuer reference and injection annotations. cert-manager issues and renews the serving Secret. cainjector writes the API webhook trust bundle. Customer ingress credentials remain under customer control.

A component that consumes an application trust store also requires trust-manager for distribution. The current CPU graph declares only webhook injection. Adding an application bundle requires an explicit list of public trust sources, targets, owners and reload behavior.

Each required provider defaults to compatible external reuse. Customers can explicitly enable a qualified provider chart using the [composition inputs](target/schema-spec.md#certificate-provider-selection). Helm and GitOps deploy each shared component once, independently of KServe. A missing external provider blocks the plan. Each advertised combination needs qualification on the selected target. Production use additionally requires supported provider versions. The POC makes no production support claim. Enabling a chart never adopts an existing customer deployment.

The [ownership contract](contracts/ownership.yaml) gives a managed provider one deployment within the owning installation. Features in that installation can share it. Block reuse by another installation, even at the same version. Multiple installations may use a compatible customer-owned provider. Disabling provisioning or removing the serving bundle cannot implicitly delete a provider. Preserve issuance and trust while any consumer depends on them, including consumers outside RHAI.

### Gateway ownership and replacement

In `httproute` mode the bundle needs a Gateway. Provisioning one is optional. The administrator chooses how to supply it. The Gateway API implementation and class stay with the platform in both cases. OpenShift uses the Ingress Operator class and Kind uses the pinned `cloud-provider-kind` class.

| Input | External (default) | Managed |
| --- | --- | --- |
| `gateway.enabled` | `false` | `true` |
| Administrator supplies | `endpoint.gatewayRef` with namespace and name | `gateway.gatewayClassName` and `gateway.listeners` |
| Gateway and listener owner | Customer, including their own chart, Kustomize overlay or manifests | Separate `inference-gateway` release or GitOps application |
| KServe input | Supplied reference | Reference derived from the rendered Gateway |

Both deployers resolve the same values. The KServe chart takes only the endpoint mode and resolved reference for routing. It maps the reference to `kserveIngressGateway` as `namespace/name`. It never renders the Gateway. The chart can also be used independently with those values. See the [input examples](target/schema-spec.md#gateway-selection).

The external path reads the existing Gateway and checks that its listener permits HTTPRoutes from the serving namespaces. Missing or incompatible resources block the plan. There is no automatic switch to managed mode. With provisioning enabled, render the optional chart on every plan, compare with the current deployment and apply changes through the normal deployer. A fresh install requires a free object identity. The chart cannot adopt a customer Gateway.

The customer controls DNS, ingress policy and TLS credentials. For HTTPS the selected listener terminates TLS using a customer Secret in the Gateway namespace. Check the hostname, listener and allowed route namespaces before binding. Keep the advertised hostname stable across a replacement or explicitly plan a DNS and client change with the customer.

**Replacing an existing Gateway** requires an ordered change. Validate the replacement, update the KServe reference, verify route attachment and a request through the new endpoint, then remove the old managed chart only when no consumers remain. In GitOps keep the old application in desired state until that check passes, then prune it in a separate change. On interruption or failed verification retain the old deployment and report the incomplete switch. An external Gateway always stays under customer control. The fresh-install POC defines this lifecycle boundary. Live switching and GitOps qualification remain follow-up work.

For fully custom routing choose `endpoint.mode: none` where qualified. Neither chart creates routing objects in this mode. `ingress` also skips the Gateway dependency and remains a design fallback.

**Deliberate divergence from the shipped assembly:** the shipped 3.6 system forces mode `none` plus headless (`ClusterIPNone`) predictor services on **both platforms** (`configmap.go:updateInferenceCM`, no cluster-type branch), with endpoints provided by its product-managed istio `inference-gateway` (xKS) and `odh-model-controller` Routes (OpenShift). This design instead exposes the mode explicitly, defaults to `httproute`, and fixes `serviceClusterIPNone: false` (Headed) in all modes — a headless Service backs neither port-forward nor customer routing well. Mode `none` reproduces the shipped bring-your-own-routing behavior for users who want it. The installed ConfigMap mapping and the Headed service are #59 verification points.

**Rejected alternatives:**

- *Knative/Serverless mode* (the chart's default): requires Knative Serving plus a networking layer — an entire hidden platform the CPU graph does not need, and the trap the assembly map flags (`kserve-resources` defaults must never be inherited silently).
- *`LLMInferenceService`*: the newer LLM-oriented API with preset machinery, router/gateway in its spec and Gateway API dependencies. The inspected smoke fixture uses it, but for this POC it adds surface (preset lifecycle, extra controller `llmisvc`) without adding outcome; the plain completions endpoint serves the fixture. Its presets are also the hardware-aware machinery excluded for CPU (`KSM-HARDWARE-PRESETS`).

### Selected runtime and model fixture

The CPU fixture explicitly sets `spec.predictor.model.runtime` to `csr-kserve-vllm-cpu-x86`. Several vLLM runtime resources advertise the same model format. Verify the resulting predictor runs the pinned `rhaii/vllm-cpu-rhel9@sha256:599229f8…` image. The [source lock](evidence/sources.yaml) records the image identity and the remaining gap in source provenance.

**Fixture:** `hf://facebook/opt-125m:27dcfa74d334bc871f3234de431e71c6eeba5dd6` — revision-pinned using the storage initializer's verified `hf://owner/model[:revision]` support (`kserve@f4d1724`, `python/storage/kserve_storage/kserve_storage.py`). The revision has been stable since 2023-09-15. Request: `/v1/completions`, prompt `"Hello, my name is"`, `max_tokens: 10`, `temperature: 0`, `seed: 0`. The oracle is an **exact normalized match** whose golden value is captured on the target environment at qualification — designed for determinism at temperature 0, never guessed in design. Content digests are recorded at harness preparation.

**Fixture placement:** the qualification workload is **validation scope, not composition** — its full definition (model pin, request, oracle policy, deadlines, capacity, scope and ownership split) lives in [`contracts/validation.yaml`](contracts/validation.yaml), owned by #59 as test data. Release metadata contains no fixture fields.

**Rejected alternative:** the Qwen-0.5B e2e path — it uses the `huggingfaceserver` wrapper image (not the shipped entitled vLLM CPU image) and a chat-completions oracle; it remains the documented fallback if the vLLM-CPU/OPT pairing fails qualification (recorded, not silently dropped).

### The selected graph

```text
Product: rhai-inference 0.1.0-poc (one Product, both platforms)
Bundle:  inference-serving (required)
         ├── serving-crds   (explicit CRD lifecycle stage; retained on uninstall)
         ├── kserve         (component: controllers + webhooks + config; own Helm release)
         └── serving-runtimes@0.1.0-poc (default runtime chart, depends on kserve)
TLS: cert-manager with cainjector → external by default or shared managed chart
     trust-manager → only for application CA bundles
External: Gateway API implementation and class for HTTPRoute
Endpoint: HTTPRoute → customer Gateway by default
                    → optional inference-gateway chart when enabled
          Kind also supports mode none with loopback port-forward
Regular user → verifies the workload before CLI commit and again after installer exit
```

**Excluded** (each with recorded follow-up in the assembly map): odh-model-controller (KServe manages the selected route; metrics/KEDA/registry-sync unused by the fixture), llmiscc/localmodel/kernelcache controllers, WVA, modelexpress, modelcache, observability, console dashboards, Sail/Istio, LWS, RHCL, xks-gateway, AI Grid, and the hardware-preset machinery (CPU accelerator set is empty).

### Serving runtime packaging

The proposed *Product composition and release metadata* model fixes the runtime defaults for each product version. The `inference-serving` bundle declares one role, `predictor`, with a dependency on KServe. The [product binding](target/schema-spec.md#serving-runtime-binding) pins `serving-runtimes@0.1.0-poc` as its default. This is an ordinary `Component`. One Helm release or GitOps application deploys the chart and owns its Kubernetes resources. The KServe chart owns the controllers.

The default chart packages all standard RHAI serving runtimes. The signed CPU scope controls the render. Changing the chart contents requires a new component version. Making that version the default requires a new product release.

The runtime binding leaves room for a separate, optional chart to ship between product releases. The product composition proposal defers that extension until the pilot demonstrates a delivery benefit and verifies coexistence and recovery. This POC resolves defaults exclusively from the product file and rejects additional offers.

The pinned [3.6 runtime sources](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/prefetched-manifests-rhoai/modelcontroller/runtimes) contain 11 ClusterServingRuntime definitions and 15 OpenShift Templates wrapping ServingRuntime objects. Several definitions describe the same runtime in both forms.

| Source family | `ClusterServingRuntime` resources | Additional template variants |
| --- | --- | --- |
| MLServer and OpenVINO Model Server | MLServer, MLServer CUDA, OVMS | Matching templates |
| vLLM | CPU x86, CPU, CUDA, ROCm, Gaudi, Spyre x86, Spyre ppc64le, Spyre s390x | Multinode and vLLM Omni CUDA |
| Other | None | AutoGluon and Hugging Face guardrails detector |

Use the [base definitions](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/prefetched-manifests-rhoai/modelcontroller/runtimes/kustomization.yaml) and [vLLM variants](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/prefetched-manifests-rhoai/modelcontroller/runtimes/vllm/kustomization.yaml) as packaging inputs. The [xKS overlay](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/prefetched-manifests-rhoai/modelcontroller/overlays/xks/kustomization.yaml) deletes both kinds from the model-controller output. Its rendered output alone cannot supply this chart. Preserve template-only variants as portable KServe definitions, without requiring the OpenShift Template API. Reconcile overlapping definitions by kind, scope and name. Record any differences in behavior. Check the release-specific overlays and image substitutions during packaging.

Keep discovery labels and descriptive annotations on each runtime resource. Preserve the supported model formats, container arguments and other execution settings in its spec. Pin image references by digest. Controlled values select which packaged definitions are rendered for each qualified target. The fresh Linux amd64 CPU run exercises `csr-kserve-vllm-cpu-x86`. Packaging accelerator variants grants no accelerator qualification and adds no accelerator images or permissions to that installation.

### Optional capability

The composition includes one explicitly inert **mock** bundle occupying the MaaS slot (`maas`, `selection: optional`, off by default, component `maas-mock` rendering a single ConfigMap, `maturity: mock`). Its purpose is to exercise the composition model's optional path for real — #46 planning must handle optional selection, per-bundle lifecycle independence and the not-selected default, and #59 can qualify select/deselect cheaply. It is *not* MaaS and grants no MaaS capability; the MaaS exclusion statement above is unchanged, and replacing the mock with a real capability is a future bundle proposal.

**Models as a Service (MaaS) is explicitly not included in this POC** — not in the graph, not qualified, not in any artifact slot. The shipped MaaS surface (the `aigateway` module with `modelsAsAService`/`aiGrid`/`batchGateway`, the MaaS gateway hooks and bootstrap secrets, RHCL/Kuadrant `AuthPolicy` enforcement, and odh-model-controller's EnvoyFilter wiring) is fully inventoried (`CHART-MAAS-AIGRID`, `DEP-RHCL` in the assembly map) and deliberately set aside: the POC outcome is a plain `InferenceService` with a CPU predictor through the qualified endpoint, which none of that machinery serves. Reintroducing MaaS is a future, independently selectable bundle/capability proposal with its own prerequisite contracts and qualification — until then, nothing in this package is MaaS-capable.

**Why odh-model-controller is excludable:** the endpoint path it owns on OpenShift (Routes per ISVC) is replaced by KServe's HTTPRoute reconciliation; its remaining duties are unused by the fixture. This is a graph decision, not a portability inference — the xKS metadata switch (`KSM-OMC-METADATA-EXCLUSION`) was never treated as evidence.

### Install ordering (design requirement)

Follow the `install_ordering` section of [the target contract](target/target-contract.yaml). Check external providers before writes. Deploy selected managed providers and verify the issuer before requesting a Certificate. Once foundations exist, apply the optional Gateway chart when selected and wait for the resolved Gateway before deploying KServe. Verify the issued certificate, injected CA and live webhook TLS before deploying the runtime chart. For the direct Helm reference, a regular user creates the InferenceService after Helm exits.

During CLI replay, run the [regular-user probe](contracts/validation.yaml) before commit. Verify route attachment when applicable, the prediction and the running image digest. On failure, keep the installation uncommitted and report recovery steps. After commit, CLI exit and the end of elevated access, the regular user deploys the same model in a fresh InferenceService and repeats the request. Record this result separately.

This ordering breaks the shipped bootstrap cycle (`CHART-RENDER-WAIT-CYCLE`): no hook waits on a CRD an operator it just created would register.

### Security boundary (summary)

The three identity classes and their positive/negative test requirements are in [security-and-recovery.md](contracts/security-and-recovery.md). The graph-level consequence: the serving component retains only the KServe manager (domain API group `serving.kserve.io`, workload creation in user namespaces, admission-checked denial of installer-namespace writes). Shared provider controllers use separate identities for issuance, injection and any application trust distribution. The 95-rule operator ClusterRole pattern from the shipped chart is not reproduced in any form.

### Deployment profiles

One portable component set; two value-level profiles. OpenShift supplies restricted-SCC values and each profile names its external Gateway implementation — the portable charts must not render or require any OpenShift object, service-CA annotation or OLM API at startup, watch or inference. Exact 4.22 patch and Kind node versions are packaging-time facts deliberately not invented here.

### Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| Gateway provider behaves differently than verified (Ingress Operator GA / cloud-provider-kind) | #59 verifies the real Gateway endpoint; mode `ingress` and mode `none` + port-forward are the recorded fallbacks; odh-model-controller remains a recorded design alternative, not implemented |
| vLLM CPU determinism across reruns | temperature 0 + seed 0 + exact-match-with-investigation policy; oracle captured per environment |
| Image digest churn breaks design references | every identity pinned by digest (evidence/sources.yaml); moving-tag risk documented; packaging re-verifies |
| opt-125m weights license (`license: other`) restricts redistribution | fixture downloads at run time; no weights enter Git or the published artifacts |
| Generated-chart import drift | Part III mandates a documented regeneration contract, not a bare copy |

### What this design does not claim

No chart exists yet, no cluster has run anything, and no image was executed. Every future artifact is a named slot with a producer (#56 packaging, #57 metadata, #58 release engineering, #59 qualification — per the gh-44 plan). Open blockers — exact platform versions, the oracle golden value, model content digests, and the unassigned #46 owner — are recorded as blockers, not papered over.

## Part III - Fork and source-change assessment

**Decision: no forks are required for the CPU POC graph.** The target is composed from verified, pinned sources consumed read-only, plus charts authored in this repository per the monorepo decision. This record shows the evidence per repository and names the conditions under which that decision would change.

### Per-repository assessment

### `red-hat-data-services/kserve@f4d1724` — reuse, no fork

| Needed | Source status at the pin | Change needed |
| --- | --- | --- |
| Standard-mode InferenceService reconciliation + raw Ingress | implemented (`reconcilers/factory.go`, `kube_ingress_reconciler.go`) | none |
| CRDs for the selected APIs | generated charts `charts/kserve-crd*` | none |
| Controller/webhook deployment + `inferenceservice-config` | generated chart `charts/kserve-resources` | none — the **values default** (`controller.deploymentMode: Knative`) is overridden by the maintained chart's controlled values, not by patching kserve source |
| `hf://` revision-pinned model download | implemented (`python/storage/kserve_storage/kserve_storage.py`) | none |
| Images | shipped entitled digests (`odh-kserve-controller-rhel9@sha256:29523ead…`, storage-initializer, agent, rbac-proxy) | none |

The generated charts are **vendored-imported** with a regeneration contract (below), not hand-copied: `charts/*` at the pin are `make precommit` output with deep-merge templates, and a bare copy would drift on the next upstream sync.

### `registry.redhat.io/rhaii/vllm-cpu-rhel9@sha256:599229f8…` — consume by digest, no fork

Consumed as the predictor image with the command and arguments from the shipped runtime resource. Its source repository is **not verified** (image labels carry revision `8f2b7b56…` without `git.url`); since the POC requires no change to the image, the unverified provenance is a recorded gap rather than a blocker. A fork would become necessary only if the image needed patching — explicitly out of POC scope.

### `red-hat-data-services/rhods-operator@6c093610` — not consumed

The platform operator and CCM are removed by the target architecture; none of their code is reused. The two-phase removal semantics and PKI bootstrap patterns are *design requirements* carried into the new charts/stages, not code imports.

### `RHOAI-Build-Config@250dc8a` / `odh-gitops@c197297` — not consumed

The shipped chart and CCM dependency charts are analysis inputs only. Their duties (dependency assembly, wrapper CRs, gateway hooks) are redistributed per the assembly map. Both Gateway paths consume the platform's installed APIs. The optional chart is authored in this repository.

### Generated-chart import contract (binding for #56)

1. The maintained `charts/kserve` in this repository imports content generated at `kserve@f4d1724` and records: source commit, generation command (`make precommit` scope), and the base/patch merge inputs (`charts/kserve-runtime-configs` pattern: base manifests + values-driven patches).
2. Regeneration or re-import at a newer kserve pin is a deliberate, reviewed change — never a silent refresh.
3. The import must not carry the Knative default, unused sub-controller deployments (llmisvc/localmodel), or image tags (all values become digest-pinned controlled values).
4. The chart renders no OpenShift-only object; platform differences live in profile values only.

### Conditions that would reopen this decision

- The selected HTTPRoute endpoint and supported alternatives fail on the exact OpenShift 4.22 patch → the recorded fallback (odh-model-controller on the OpenShift profile only) would *add* a component consuming `kserve@f4d1724` companion sources read-only — still no fork, but a graph change requiring task-005 re-approval.
- The vllm-cpu image needs a patch for the target environment → a fork task with named repo/pin/change/test/owner would be created; the unverified source repository must be identified first.
- A selected generated chart proves unimportable without source changes → a narrowly scoped change task against `red-hat-data-services/kserve` with maintainer review; the import contract above is attempted first.

### No catch-all permission

Nothing in this record authorizes "patch if needed" during packaging. Any source change discovered later reopens this assessment as a new, separately approved task with its own workstream.
