---
component: kserve
title: KServe (model serving) operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# KServe (model serving) operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only — nothing was deployed, and nothing here
approves removing features. This is the survey's deliberately hard case:
the composite where the platform's own notes predicted a controller must
stay, and the source confirms it — at three levels at once.

## What this component does

KServe is how the platform serves models. A data scientist creates an
`InferenceService` (or the newer `LLMInferenceService`) in their namespace,
describing a model and a runtime; the platform turns that into running,
routed, monitored predictor pods they can call over the network. KServe
also serves inference graphs (chained models), keeps a registry of serving
runtimes (vLLM, OpenVINO, MLServer…), and — in this distribution — adds
platform features on top: OpenShift routes and monitoring, NVIDIA NIM
account handling, Model Registry synchronization, MaaS gateway
authorization policies, and optional local model caching on nodes (so huge
models download once per node instead of once per pod).

The moving parts, by role:

- **Module operator** (`kserve-module` subtree of the kserve fork) —
  installs everything below and reacts to the cluster's hardware.
- **KServe controllers** (upstream, in the same repository) — the serving
  engine: InferenceService, TrainedModel, InferenceGraph, LLM serving, and
  the local-model and kernel-cache node agents.
- **odh-model-controller** — the platform companion: OpenShift routes,
  metrics, KEDA autoscaling, NIM accounts, Ray TLS, Model Registry sync,
  MaaS AuthPolicy wiring, plus the model-serving-api (a small REST service
  the dashboard calls to discover usable gateways).
- **Optional components** — Model Express (catalog serving), WVA
  (autoscaling), observability dashboards, console dashboards.

## How it works

1. The platform enables the kserve module and deploys the module operator,
   handing it the platform version and image references.
2. The module operator renders and applies **seven component bundles** from
   prefetched manifests: the KServe controller, odh-model-controller, and
   the optional pieces — each with its own image map, cert-manager
   parameters, and per-component enablement gates read from the `Kserve`
   custom resource's spec.
3. A data scientist creates an `InferenceService`. The **KServe
   controller** reconciles it into predictor pods (or a raw Deployment),
   wires routing, and writes status; the **odh-model-controller** reacts to
   the same object and adds the OpenShift Route, metrics RoleBindings,
   KEDA scaling, and optionally syncs it to the Model Registry. Both
   controllers also watch Secrets and CA-bundle ConfigMaps and re-reconcile
   affected services when those change.
4. For LLM serving, the module ships **presets** — preconfigured
   `LLMInferenceServiceConfig` objects per accelerator. These are
   hardware-aware: a preset is only created when its accelerator actually
   exists in the cluster, detected from node `status.allocatable` **or**
   from DRA ResourceSlices (the dynamic-resource-allocation API), bridged
   by vendor domain. The module operator watches **Nodes and ResourceSlices
   live**, so plugging a GPU into the cluster re-renders the preset set.
   Presets are deliberately outside the owner-reference chain, and a
   dedicated watch **recreates them if deleted** (preset self-heal).
5. With local model caching enabled, node agents run on each labeled node
   and download models onto node storage via Jobs, tracked through
   `LocalModelNode`/`LocalModelNodeGroup` resources.
6. Admission webhooks run inside the operands: InferenceService
   defaulting/validation, pod mutation for Ray TLS injection, NIM account
   validation, and more.

## Why it has an operator

Because user-created resources and cluster hardware both change
continuously, and three separate layers must react:

- **The KServe controllers** exist to reconcile `InferenceService` objects
  that users create at any time after installation — the entire product
  surface. No chart or one-time installer can do this, and changing the
  API is not permitted (it is upstream KServe's).
- **odh-model-controller** is a live companion over the same user
  objects: it adds platform behaviors (routes, monitoring, autoscaling,
  registry sync) and reacts to credential/CA rotation by re-reconciling
  affected services. Its webhooks mutate user pods (Ray TLS) at admission
  time.
- **Even the module wrapper is not a pure installer here**, unlike MLflow
  and Feast. It watches Nodes, DRA ResourceSlices, RuntimeClasses, the
  platform ConfigMap, and its own installed CRDs; it re-renders
  hardware-aware presets when the cluster's accelerator inventory changes
  and self-heals deleted presets. Those are continuous, bespoke duties —
  the first wrapper in this survey that genuinely earns a reconcile loop.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| Deploy the seven bundles | module operator | chart + installer stages | no operand chart exists; bundles are prefetched kustomize |
| React to user InferenceServices | KServe controllers | none identified | must keep running — upstream product surface |
| Platform augmentation (routes, metrics, KEDA, registry sync) | odh-model-controller | none identified | must keep running — reacts to user CRs and rotations |
| Hardware-aware presets | module operator | none identified | needs live Node/DRA watches; bespoke logic |
| Preset self-heal | module operator | none identified | deliberate out-of-ownerRef design |
| Webhooks (ISVC defaulting, Ray TLS pod mutation, NIM validation) | operands | none | admission-time runtime integration |
| Gateway discovery for the dashboard | model-serving-api | none | a live REST service over cluster state |

Removing the module wrapper would not remove any of the controllers — and
here even the wrapper's own duties have no generic replacement.

## Conclusion and open questions

**Does a chart alone suffice today?** No — there is no operand chart at
all, and the serving surface is inherently dynamic.

**Verdict: component-specific controller remains** — with the note that
this composite retains controllers at *every* layer: the upstream serving
controllers (user CRs), the platform companion (same CRs plus rotations),
the node agents (per-node model caching), and unusually the module wrapper
itself (hardware reaction and preset self-heal). This is the strongest
retention case in the survey so far; it validates the method's prediction
that "the reconciliation bucket may contain genuinely bespoke convergence
logic" here. The module wrapper's install-time work (bundle rendering,
image maps, cert-manager parameters) could still move to a chart +
installer, but its live duties would need a home — there is no identified
generic mechanism for hardware-aware preset re-rendering. Confidence is
medium: the registration/watch surface is well established from source, but
the deep reconcile internals of the KServe controllers, the LLM serving
path, and odh-model-controller's sub-reconcilers were inspected at
contract level, not line by line — hence `assessment_status: partial`.
Open questions are in the appendix: the WVA component's current role, the
Model Express removal blockers, and the xKS webhook-only profile's
implications.

**Upstream relationship**: KServe controller: kserve/kserve ★6.3k (opendatahub-io/kserve is a fork).
odh-model-controller ★13; kserve-module wrapper (has bespoke hardware presets).
The upstream KServe controller (★6.3k) stays — high divergence cost. odh-model-controller is RHAI-only and stays (domain derivation). The module wrapper is also a fork of upstream but adds bespoke hardware-aware presets.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — latest-development sources, default profile

- Sources: KSERVE `red-hat-data-services/kserve@a106cad9…` (module subtree
  `kserve-module/` + upstream controllers under `pkg/controller/`,
  `cmd/`), observed 2026-12-16; OMC
  `red-hat-data-services/odh-model-controller@f1619fe…`, observed
  2026-12-16; PLATFORM `rhods-operator@5485e14…` (module handler) from the
  local frozen set.
- Capabilities/profile: KServe core + odh-model-controller always
  installed; WVA/ModelExpress conditional; ModelCache conditional
  (`spec.modelCache.managementState`); observability/console dashboards
  gated by postRender checks.
- Bounds: not a qualified release; mutable tags prove no bytes;
  `model-serving-api` has no standalone repository found — it ships as
  `server/` inside odh-model-controller (boundary resolved accordingly).
- Chart-only today: not-equivalent; Replacement: component-controller-
  remains; Confidence: medium.

Projection: the always-on serving capability contains proven necessary
domain controllers (user-CR reconciliation) ⇒ whole-scope
component-controller-remains; the wrapper's bespoke live duties reinforce
it.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| kserve-module | reconciler, setup/watches, components, hardware filter, presets, model cache, cert-manager, versioning | `pkg/kservemodule/*.go`, `pkg/apis/v1alpha1/types.go` |
| KServe core | controller registration, ISVC reconcile surface, webhooks | `cmd/{manager,llmisvc,localmodel,localmodelnode,kernelcachenode}/main.go`, `pkg/controller/**`, `pkg/webhook/admission/` |
| OMC | controller/webhook registration, structure, feature gates | `cmd/main.go`, `internal/controller/**`, `AGENTS.md` |
| PLATFORM | module handler wiring (GVK, controller image, related images) | `internal/controller/modules/kserve/handler.go` |

Boundary: one logical component `kserve` — module wrapper, upstream serving
controllers, odh-model-controller (including its embedded
model-serving-api), and the conditional components. Upstream `kserve/kserve`
is the network root; the ODH/RHAI fork carries both the module subtree and
the forked controllers. `opendatahub-io/model-serving-api` has no
repository: the REST API lives in OMC's `server/` (correcting the older
repo-map note that treated it as a sibling repo).

Inventory soundness: the dependency catalog's kserve entry (16 components,
30+ image variables, conversion webhooks on
`llminferenceservice{s,configs}` plus ISVC/IG mutating webhooks) is
consistent at contract level with the source registration surface; the
older repo-map `controller-stays` replaceability verdict is **confirmed**
by current source rather than inherited. Not re-verified per-child here —
partial coverage noted.

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |
| `Kserve` CRD | cluster; singleton by CEL | one module per cluster |
| `InferenceService`/`LLMInferenceService` CRDs | cluster definitions; **namespaced, user-created** | the dynamic product surface |
| `TrainedModel`, `InferenceGraph`, `LocalModel*`, `KernelCache*` CRDs | cluster definitions; namespaced | user/agent-created |
| `Account` (NIM) CRD | cluster; OMC-owned | API-key validation via webhook |
| ClusterServingRuntime/ServingRuntime | cluster/namespaced | presets deliberately outside ownerRef chain |
| module operand Deployments | applications namespace | per-component image maps; cert-manager params for kserve + OMC |
| webhooks | MutatingWebhookConfiguration etc. | ISVC defaulting/validation, pod Ray-TLS mutation, NIM validation |

Notes: the module registers `Owns` watches across 12+ kinds and
metadata-only watches on ConfigMaps/Secrets (`setup.go:196-210`); dynamic
watches attach lazily once their backing CRDs exist
(`buildDynamicWatches`, LeaderWorkerSetOperator, LocalModelNodeGroup,
LLMISVCConfig presets, ClusterServingRuntime).

### Component interactions and lifecycle ordering

| From → to | What is exchanged | Why it matters |
| --- | --- | --- |
| platform handler → module CR | GVK, controller image, ~30 RELATED_IMAGE_* | module renders seven bundles with per-component image maps |
| Node watch → module → presets | allocatable/label changes | re-renders hardware-aware presets; `nodeAllocatableChangedPredicate` |
| DRA ResourceSlice watch → module → presets | accelerator inventory | vendor-domain bridging incl. MIG devices |
| preset deletion → dynamic watch → module | self-heal recreate | presets outside ownerRef chain by design |
| user ISVC → KServe controller → workloads | deployments, routing, status | the core serving loop |
| user ISVC + Secrets/CA → OMC | routes, metrics, KEDA, registry sync | re-reconciles on rotation |
| ISVC admission → webhooks | defaulting/validation; Ray TLS pod mutation | runtime integration, not install-time |
| module → ModelCache | namespace + LocalModelNodeGroup + cacheSize | node agents download models per node |
| OMC → MaaS gateway | AuthPolicy + EnvoyFilter bootstrap | LLMInferenceService authorization |

Protocol notes: preset self-heal requires the CRD watch predicate to match
the module's own dynamic watches so an externally recreated CRD
re-registers them (`setup.go:446`); Model Express carries removal blockers
(checked before component removal, `components.go:76`); WVA cleanup
force-deletes 3.5-era leftovers that lack owner references (`wva.go:38-54`).

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Render/apply 7 bundles | module | rendering | prefetched manifests, image maps, cert-manager params |
| Hardware-aware presets | module | reconciliation | Node/DRA/RuntimeClass watches → re-render preset set |
| Preset self-heal | module | reconciliation | recreate deleted shipped presets |
| Differential versioning/upgrade | module | lifecycle-procedure | version-prefixed renders, releases, upgrade hooks |
| Component gates + removal blockers | module | reconciliation | ModelExpress/ModelCache enablement; blocked removals |
| React to user ISVCs | KServe controllers | reconciliation | **genuine** — deployments, routing, status; ModelMesh-mode skip |
| LLMISVC reconcile + config presets | KServe llmisvc | reconciliation | **genuine** — LLM serving surface |
| Local model cache fleet | localmodel controllers + node agents | reconciliation | **genuine** — per-node download Jobs, LocalModelNode state |
| Platform augmentation | OMC | reconciliation | **genuine** — routes, metrics, KEDA, registry, MaaS policies |
| CA bundle aggregation + secret watches | OMC core | reconciliation | re-reconcile ISVCs on rotation |
| NIM account lifecycle | OMC | reconciliation | API keys, templates, pull secrets |
| Admission webhooks | operands | application-runtime | defaulting, validation, pod mutation |
| Gateway discovery | model-serving-api | application-runtime | REST over cluster state for the UI |
| Serving data planes | predictor/router/agent pods | application-runtime | inference traffic; internals uninspected |

Per-duty notes: triggers and evidence cited per row above;
`reconciler.go:181-334` is the module's reconcile core with per-component
error maps; `components.go:43-105` is the component registry.

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| User-CR serving (ISVC/LLMISVC/graphs) | genuine — post-install user CRs, upstream API | none identified | must remain |
| OMC augmentation + rotation reaction | genuine — same CRs plus Secrets/CAs | none identified | must remain |
| Node-agent model caching | genuine — per-node state | none identified | must remain |
| Hardware-aware presets | genuine — cluster hardware changes post-install | none identified (bespoke vendor-domain logic) | must remain |
| Preset self-heal | genuine — deliberate design | none identified | must remain |
| Bundle rendering/versioning | install/upgrade window | chart + installer stages | proposal; no operand chart exists |

### Lifecycle, security and integration contracts

- Migration/failure/recovery: differential versioning renders
  version-prefixed resources; upgrade path retained per component;
  removal blockers guard Model Express; WVA legacy cleanup force-deletes
  ownerless leftovers. No DB-schema orchestration at module level.
- Secrets/trust: cert-manager parameters for kserve + OMC serving certs;
  OMC aggregates CA-bundle ConfigMaps into the KServe trust bundle and
  watches managed Secrets → ISVC re-reconcile.
- Authorization: webhooks validate/default at admission; MaaS AuthPolicy
  and EnvoyFilter bootstrap wire LLM serving to the platform gateway; NIM
  accounts validated against API keys.
- Status/discovery: the dashboard reads ISVCs directly and calls
  model-serving-api for gateway discovery; the module publishes releases
  and per-component conditions to the platform.
- Deletion/retention: preset objects intentionally survive ownerRef GC
  (self-heal recreates); ModelCache namespace validated/created by the
  module; user CRs never touched.

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |
| OMC OpenShift Routes | Gateway API HTTPRoute | route semantics (TLS, host) must be preserved | OMC exists precisely to add OCP behavior |
| Console dashboards component | none on vanilla | gated by postRender namespace check | drops cleanly |
| ServiceMonitor/Perses | kube-prometheus-stack | already gated | monitoring namespace discovery |
| DRA ResourceSlices | vanilla (resource.k8s.io) | GVK discovery already RESTMapper-driven | served version varies |
| cert-manager params | cert-manager on both | already parameterized | issuer refs from platform config |
| xKS webhook-only profile (OMC) | exists | ConnectionsAPI/HardwareProfile gate | profile semantics not deep-read |

### Namespace version independence and ownership handoff

One module per cluster (singleton CRD); the user surface (InferenceServices
in any namespace) is inherently multi-tenant. Shared cluster-scoped state
(ClusterServingRuntimes, presets in the applications namespace,
cluster-wide RBAC for OMC) couples instances to the platform layout; the
module's Node/DRA watches are cluster-global by nature, so per-namespace
module instances would double-react to hardware changes. Takeover: same
SSA/ownerRef considerations as the other modules; presets' deliberate
ownerRef exemption means a Helm migration must handle them explicitly or
rely on the self-heal watch.

### Residual machinery and required changes

Retained: KServe controllers, OMC (+ model-serving-api), node agents, and
the module wrapper's live duties (hardware presets, self-heal). Movable in
principle: bundle rendering and versioning → chart + installer (no operand
chart exists today). Product decisions none identified at this level;
the Model Express and WVA roles need deeper reads before any wrapper
retirement proposal.

### Evidence gaps and next validation

Unexecuted checks and named gaps, each with its settling stimulus:

- Deep read of ISVC/LLMISVC reconcile internals (component reconcilers,
  status semantics) — the largest coverage gap behind `partial`.
- OMC sub-reconcilers (route, metrics, KEDA, registry) line-level.
- WVA component's current function; Model Express removal blockers list.
- xKS webhook-only profile behavior (OMC `cmd/main.go:135`).
- Live POC: add a GPU node → preset re-render; delete a shipped preset →
  self-heal recreate; rotate a CA ConfigMap → OMC re-reconcile of
  affected ISVCs.

Performed checks (static only): source reads of the module subtree's
registration/watch/component surface, the controller-registration files of
all five KServe binaries, OMC's structure/feature gates, and the platform
handler wiring.
