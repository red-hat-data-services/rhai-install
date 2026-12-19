---
kind: operator
name: kserve-module-operator
role: module
module: kserve
---

# KServe module operator

The module operator runs `kserve-module-controller`. It reconciles `default-kserve`,
installs serving controllers and updates runtime presets as hardware changes. Follow the relevant operand for workload behavior.

- [KServe controller](kserve-controller.md) and [LLMInferenceService controller](llmisvc-controller.md) reconcile serving workloads.
- [ODH model controller](odh-model-controller.md) integrates workloads with platform services.
- [Local model controller](localmodel-controller.md) and [Model Express operator](modelexpress-operator.md) run when enabled.

The following source notes describe the [operator snapshot](kserve-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline. Later review located the model-serving API inside the model controller.

**Repo:** `opendatahub-io/kserve` (`kserve-module/` subtree), checkout `RHAI-136813-kube-linter@797ba3a99`; sibling operand operator repo `opendatahub-io/odh-model-controller` at `RHAI-136818-kube-linter@d1db193`.

## Operator identity

- Reconciles the singleton `Kserve` CR (`components.platform.opendatahub.io/v1alpha1`, name `default-kserve`, CEL-enforced singleton) with **one controller** (`kserve-module`, MaxConcurrentReconciles=1). Entry: `kserve-module/cmd/kserve-module/main.go`; logic over `pkg/kservemodule/` (reconciler, components table, status, upgrades, per-topic files).
- Deploys webhook infrastructure for its operands (kserve/llmisvc/localmodel/model-controller webhook configs + services + certs) but registers no webhook of its own.
- **odh-model-controller is an operand, not a separate module operator.** The module renders odh-model-controller's own packaged overlays (`config/overlays/odh|xks`) from manifests vendored into the module image (`hack/get_kserve_manifests.sh`); readiness surfaces as `ModelControllerReady`. The deployer adopts resources previously owned by the platform operator's in-tree `ModelController` CR (`WithLegacyOwners`) — live re-homing precedent. odh-model-controller resolves runtimes for InferenceServices by `spec.predictor.model.runtime` (not label-driven).

## Platform data consumed

| Input | Where / how used |
|---|---|
| `APPLICATIONS_NAMESPACE` | `pkg/kservemodule/reconciler.go:564` — component namespace, platform ConfigMap location, upgrade-runnable namespace, watch setup, gateway-ref read; watched for changes |
| `MONITORING_NAMESPACE` | `reconciler.go:551` — Perses dashboards re-namespace, OTLP tracing endpoint (`data-science-collector-collector.<ns>.svc:4317`), `inferenceservice-config` llmisvc key |
| `ODH_MODULE_OPERATOR_PLATFORM_TYPE` | **Not read.** The module detects OCP vs vanilla Kubernetes itself via `config.openshift.io/ClusterVersion` (`reconciler.go:536`) |
| `RELATED_IMAGE_*` (~68 scoped vars) | Overridden into each component overlay's `params.env` before kustomize render (`params.go:84`, `images.go`); must stay in sync with the platform handler's list |
| `odh-kserve-config` platform ConfigMap | `platformVersion` prefix versions LLMInferenceServiceConfig presets and ClusterServingRuntimes each release; XKS `CERT_MANAGER_*` keys feed the XKS cert-manager params. **Watches** the ConfigMap (`setup.go:207`) |
| `odh-trusted-ca-bundle` | Mounted into the module pod (`/etc/pki/tls/custom`); aggregated at runtime into `odh-kserve-custom-ca-bundle` (see duties below) |
| `Monitoring default-monitoring` CR | Dynamic watch; `spec.traces.sampleRatio` patches the tracing preset (`tracing_platform_config.go`) |
| `spec.modelRegistry.managementState` (sibling state from the DSC's AIHub stanza, put there by the platform handler) | Forwarded into odh-model-controller's `params.env` as `modelregistry-state` |
| Gateway | **Not via `GatewayConfig`.** The gateway identity `ingress.kserveIngressGateway` is baked into the shipped `inferenceservice-config` overlay (`openshift-ingress/openshift-ai-inference` on OCP, `$(NAMESPACE)/inference-gateway` on XKS). odh-model-controller skips Gateways owned by `GatewayConfig` when creating EnvoyFilters (owner-ref check) |
| Dependencies probed read-only | OLM Subscriptions / OLMv1 ClusterExtensions (RHCL, cert-manager, LWS, custom-metrics-autoscaler), `LeaderWorkerSetOperator` health, istio/cert-manager/LWS/Authorino/Perses CRDs, `RuntimeClass` (kata/ccruntime), `TelemetryPolicy` schema, `ModelExpressServer` list |

## Installation logic performed

- **CRD bootstrap:** renders `kserve/config/overlays/odh-crds` and SSA-applies all KServe-family CRDs, owned by the Kserve CR; CRDs are never deleted on removal. Manifests are copied to a writable dir from the image's read-only `/opt/manifests-template`.
- **Component model:** a static table of 7 components with per-component overlays (OCP vs XKS), image params, post-render hooks, enable predicates, and removal-blocker detection: `kserve`, `modelcontroller`, `modelexpress` (opt-in), `modelcache` (opt-in; namespace `model-serving-cache`, PV/PVC, node labeling, namespace cutover from the old apps-ns install), `observability` (dashboards, CRD-gated), `console-dashboards` (ConfigMaps into `openshift-config-managed`), and `wva` (product-removed in 3.6; kept only for teardown).
- **CR → ConfigMap → controller:** the `Kserve` spec is realized by mutating the `inferenceservice-config` ConfigMap that the kserve controllers consume (ingress, TLS, OAuth-proxy resources, local model config, audit logging profile, llmisvc feature gates), with a `config-hash` annotation stamped on the controller Deployment so config changes roll pods. LLMInferenceServiceConfig presets and `csr-kserve-*` ClusterServingRuntimes are rendered from templates plus the platform version prefix, hardware-fit-filtered (Nodes/DRA ResourceSlices), and applied deliberately **unowned** so they self-heal.
- **Trust wiring:** XKS carries cert-manager Certificates/issuers (defaults `opendatahub-ca-issuer`, `opendatahub-ca`); OCP uses service-CA; the s3 CA-bundle ConfigMap is `odh-kserve-custom-ca-bundle` — see odh-model-controller's rotation duty.
- **Finalizer/deletion:** `kserve-module.opendatahub.io/finalizer`; deletion computes per-component removal blockers (reports `RemovalBlocked`), deletes well-known presets only when unreferenced (temporarily lifting the config webhook's DELETE rule for the window), tears down per-component extras and label-matched (`part-of=kserve`) re-rendered resources.
- **One-time upgrade work** (`upgrade.go`, leader-elected): teardown of in-tree-operator leftovers (legacy deployments/daemonsets by selector, legacy webhook services), stale-condition pruning, HardwareProfile annotation migration over all InferenceServices (reads `OdhDashboardConfig`, ServingRuntime accelerator annotations — legacy-API consumption at upgrade time).
- **Conditions back to platform:** `Ready`, `ProvisioningSucceeded`, `Degraded`, per-component readiness, `DependenciesAvailable`, plus mirrored group conditions `KserveLLMInferenceServiceDependencies`, `KserveLLMInferenceServiceWideEPDependencies`, `KserveConfidentialContainerDependencies` — the platform handler copies these onto the DSC.

## Install flow

```mermaid
flowchart TD
    P["platform renders kserve-module bundle,<br/>injects RELATED_IMAGE + namespaces,<br/>creates Kserve CR"] --> CR["Kserve CR default-kserve"]
    CR --> PE["resolve APPLICATIONS_NAMESPACE + odh-kserve-config platformVersion"]
    PE --> CT{"component enable predicates"}
    CT -->|"always"| K["kserve overlay, OCP vs XKS"]
    CT -->|"always"| MC["odh-model-controller overlay + model-serving-api"]
    CT -->|"modelExpress Managed"| MX["model express operator"]
    CT -->|"modelCache Managed"| MCH["modelcache into ns model-serving-cache:<br/>PV + PVC, node labels, cutover from old ns"]
    CT -->|"Perses CRD present"| OB["llmisvc dashboards into MONITORING_NAMESPACE"]
    K --> PR["post-render: preset versioning by platform version,<br/>hardware filter from Nodes + DRA slices,<br/>inferenceservice-config from Kserve spec"]
    MC --> S2["nim / kserve / modelregistry states into params.env"]
    PR --> SSA["SSA deploy, field owner kserve-module-controller,<br/>presets + ClusterServingRuntimes applied unowned for self-heal"]
    S2 --> SSA
    MCH --> SSA
    MX --> SSA
    OB --> SSA
    SSA --> OPS["kserve-controller, llmisvc-controller, localmodel ctr + node agent,<br/>odh-model-controller, model-serving-api, model express"]
    OPS --> ST["Ready + per-component + mirrored group conditions to DSC"]
```

## Dependencies

- **Hard:** none at module level. On XKS: cert-manager (webhook/conversion certs). OCP uses service-CA.
- **Probed read-only (condition-generating):** OLM Subscriptions / ClusterExtensions — RHCL, cert-manager, LWS, custom-metrics-autoscaler; `LeaderWorkerSetOperator` health; istio/cert-manager/LWS/Authorino/Perses CRDs; `RuntimeClass` kata/ccruntime (confidential-container gates); `TelemetryPolicy` + Authorino schema (OCSF audit); `ModelExpressServer` list (removal blocker); `Monitoring default-monitoring` (tracing sampling).
- **Sibling:** AIHub managementState — arrives projected in this CR's spec, forwarded to odh-model-controller; odh-model-controller skips Gateways owned by `GatewayConfig` (owner-ref check) and reads the gateway identity from the baked `inferenceservice-config` value — **no GatewayConfig read**.
- **Platform:** `odh-trusted-ca-bundle` mount + runtime aggregation into `odh-kserve-custom-ca-bundle`; `odh-kserve-config` version stamp watched all upgrades.

## Deployed operands (image pillars)

kserve-controller-manager, llmisvc-controller-manager (XKS deploys llmisvc only), localmodel controller + node-agent DaemonSet (modelcache), odh-model-controller, model-serving-api, model-express operator; runtime templates/ClusterServingRuntimes: vLLM family (CUDA/ROCm/Gaudi/Spyre/CPU + fast variants), openvino-model-server, mlserver(+cuda), autogluon, guardrails detector, kserve agent/router/storage-initializer/osc-storage-helper; llm-d sidecars (endpoint picker, disagg sidecar, kv-pvc evictor); kube-rbac-proxy.

## Duty classification

**Finite:** CRD bootstrap and per-version rollout; manifests copy; all `upgradeRunnable` one-time migrations (legacy teardown, annotation migration); modelcache namespace cutover choreography; the whole deletion path (blockers, webhook-window cleanup, label-matched teardown).

**Continuous:**

- Preset self-heal — unowned presets/ClusterServingRuntimes watched and recreated on deletion or drift, with a `PresetsMissing` readiness gate.
- Node/DRA lifecycle — Node and ResourceSlice events re-render hardware-aware presets and re-label nodes for modelcache (stale-label correction).
- Platform-version tracking — watch on `odh-kserve-config` re-stamps versioned presets on upgrade.
- Tracing/monitoring reaction — watch on `Monitoring` re-patches the OTLP sampling.
- OCSF audit drift — owned TelemetryPolicies diff-updated and orphans deleted, status tracked continuously.
- Dependency capability conditions re-evaluated on dependency-operator events and new RuntimeClasses.

Continuous duties inside odh-model-controller (an operand, itself reconciling runtime state): InferenceService routes/monitoring/KEDA auth context (rotation-sensitive), ServingRuntime Ray TLS CA generation/sync (rotation), LLMISVC AuthPolicies, EnvoyFilters (skipping platform-owned Gateways), the **CA-trust aggregation** of `odh-trusted-ca-bundle` + `openshift-service-ca.crt` into `odh-kserve-custom-ca-bundle` (continuous trust rotation), NIM account sync, ModelRegistry metadata sync.

**Migration-relevant reading:** the module already performs live adoption of in-tree-operator resources (`WithLegacyOwners` for the old `ModelController` CR) — direct precedent for the platform→envelope handoff. Its gateway coupling is *not* through `GatewayConfig` but through baked overlay values plus owner-ref checks — a platform-service rename would be a manifest patch, not an API change.

## Migration rationale at this snapshot

Preset self-heal of deliberately-unowned CRs, and the **live GPU topology reaction**: the Node watch with the `nodeAllocatableChangedPredicate` (`setup.go:381`, "a GPU device plugin registering nvidia.com/gpu"), DRA ResourceSlice re-render (`hardware_filter.go`), modelcache node labeling with stale-label correction (`modelcache.go:262`); plus odh-model-controller's runtime integration surface (rotations, EnvoyFilters, CA aggregation).
