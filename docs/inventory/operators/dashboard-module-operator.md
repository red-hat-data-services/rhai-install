---
kind: operator
name: dashboard-module-operator
role: module
module: dashboard
---

# Dashboard module operator

The following source notes describe the [operator snapshot](dashboard-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/odh-dashboard` @ `RHAI-60105-kube-linter@508c95392` — operand (backend/frontend/core-bff) **and** `dashboard-operator/` in one repo. Helm-chart packaged (`dashboard-operator/charts/dashboard`).

## Operator identity

Single `DashboardReconciler` for the singleton `Dashboard` CR (`default-dashboard`), with label-scoped cache (`part-of in {dashboard, maas-portal}`) and a validating webhook (singleton enforcement, orchestrator-only writes to cross-namespace RBAC fields, RBAC-state ConfigMap protection). Deploys the dashboard + core-bff + a per-module federation architecture (11 module pods).

## Platform data consumed — the widest surface of any module

- Module CR projection is the main channel: `managementState`, `spec.components` (**a snapshot of DSC component availability** that gates the mlflow/modelregistry/evalhub/automl/autorag/dataRegistry module demand), `gateway.domain`, `legacyRedirects`, `observability` (Perses target), `maasPortal`, `notebooksNamespace`/`modelRegistryNamespace`, module overrides.
- `APPLICATIONS_NAMESPACE` — operand namespace; `RELATED_IMAGE_*` — ~20 keys (incl. the `MOD_ARCH_*` module images).
- **`MONITORING_NAMESPACE` and `ODH_MODULE_OPERATOR_PLATFORM_TYPE` are not read**: monitoring namespace is **hardcoded** (`redhat-ods-monitoring` for RHOAI) and platform identity comes from cluster probing (CatalogSource/OperatorCondition/ClusterExtension detection). Alignment finding — same class as trustyai's.
- Platform ConfigMaps: `odh-dashboard-config` (distribution + platformVersion handshake, platform annotations take precedence); the operand mounts **`odh-trusted-ca-bundle`** (+service-ca bundles) into both containers.
- **Operand runtime consumption (the deepest platform coupling in the product):** backend watchers poll DSC v2 status, DSCI, the `Auth` singleton (frontend patches `spec.adminGroups/allowedGroups`), `AIHub` (`spec.instancesNamespace` = model registry ns), `OdhDashboardConfig`, operator subscription status, ConsoleLinks; frontend user-token watches over Projects/Notebooks/InferenceServices/LLMInferenceService(Config)s/ModelRegistries/DSPAs/FeatureStores/kueue/Ray/HardwareProfiles/Routes/Gateways/GatewayConfig; backend service pass-throughs to DS Pipeline, Prometheus/Thanos, MLflow, trustyai, mlmd, model registry (including **creating model-registry DB password Secrets, certificates, role bindings**); route/URL discovery of sibling components' services (writes the `ENABLED_APPS` ConfigMap). The dashboard backend also **reads sibling `ModelRegistry` instance CRs directly** and the frontend lists DSC v1 — the platform handler mirrors `status.components.workbenches.workbenchNamespace` into DSC status specifically for this operand.

## Installation logic performed

Kustomize payloads baked into the image with platform roots (`/odh`, `/rhoai`, XKS short-circuits URL). Core set: 3-container Deployment, Service, HTTPRoute on `data-science-gateway`, CRDs (`OdhDashboardConfig`, `OdhApplication`, `OdhDocument`, `QuickStart`), user RBAC grants. **Module federation:** deploys 11 standalone module UI pods per demand derived from the projected `spec.components`, maintains the `federation-config` ConfigMap the operand mounts as `MODULE_FEDERATION_CONFIG` (hash-annotation rollouts). Observability: renders PersesDashboards + NetworkPolicies into the monitoring namespace (5-min retry while the Perses CRD is absent). MaaS Portal: separate core-bff Deployment + `/maas-portal/` HTTPRoute with a rename migration from the legacy name. `spec.legacyRedirects`: adopts **GatewayConfig-owned** redirect objects via `WithLegacyOwners` (handover from the gateway service). Namespaced RBAC into notebooks/model-registry namespaces gated on per-namespace opt-in labels with a durable grant inventory + monotonic consent. Finalizer `cleanup` with ordered teardown (namespaced RBAC → redirects → MaaS → label sweep), skipping chart-owned operator resources.

## Install flow

```mermaid
flowchart TD
    P["platform renders dashboard-operator helm chart,<br/>injects env + images, creates Dashboard CR"] --> CR["Dashboard CR default-dashboard"]
    CR --> CORE["core set from image-baked platform root:<br/>3-container Deployment + Service<br/>+ HTTPRoute on data-science-gateway + CRDs + user RBAC"]
    CR --> FED["module federation: 11 module UI pods on demand<br/>from projected spec.components,<br/>federation-config CM, hash rollouts"]
    CR --> OBS["observability: PersesDashboards + NetworkPolicies<br/>into monitoring ns, 5-min retry while Perses CRD absent"]
    CR --> MAAS["MaaS portal: core-bff Deployment + /maas-portal/ HTTPRoute,<br/>rename migration from legacy name"]
    CR --> LR["legacyRedirects Managed:<br/>adopt GatewayConfig-owned objects, WithLegacyOwners"]
    CR --> NRB["namespaced RBAC into notebooks + model-registry ns,<br/>opt-in labels, consent + durable grant inventory"]
    CORE --> ST["per cycle: module demand, federation recompute,<br/>RBAC GC, drift repair -> conditions to platform"]
    FED --> ST
    OBS --> ST
    MAAS --> ST
    DEL["finalizer cleanup"] -.-> TEAR["ordered teardown: namespaced RBAC -><br/>redirects -> MaaS -> label sweep"]
```

## Dependencies

- **Hard:** the shared gateway (`data-science-gateway`) for its HTTPRoutes; platform ConfigMap for the distribution handshake.
- **Operand runtime (the deepest coupling in the product):** DSC v2 status + DSCI status + AIHub (registry namespace) + Auth singleton (frontend **writes** admin/allowed groups) + OdhDashboardConfig + OdhApplication/Document/QuickStart + ConsoleLinks + subscription status; pass-throughs to DSP (DSPA service proxy), MLflow, trustyai, mlmd, model registry (backend **creates** registry DB secrets/certificates/role bindings); user-token watches over Projects/Notebooks/InferenceServices/ModelRegistries/DSPAs/FeatureStores/kueue/Ray/HardwareProfiles/Routes/Gateways/GatewayConfig.
- **Conditional:** module demand gated on the projected `spec.components` snapshot (mlflow/modelregistry/trustyai/aipipelines/dataRegistry); Perses CRD for observability; `workbenchNamespace` mirrored into DSC status specifically for this operand.

## Deployed operands

odh-dashboard, core-bff, kube-rbac-proxy, 11 module UIs (`mod-arch-*` family), maas-portal (reuses core-bff), model-registry async-upload Job image (run by the BFF), nginx legacy redirect.

## Duty classification

- **Continuous:** `Owns()`-watch drift over ~14 kinds; watch-driven ConfigMaps/namespaces; periodic requeues (MaaS 1m, route admission 10s, observability detect 5m, configurable heartbeat); per-cycle module-demand evaluation, federation ConfigMap recompute, namespaced-RBAC reconcile+GC, drift repair (Service port, stale containers).
- **Finite:** legacy cleanups, RBAC inventory migration, legacy-redirect/MaaS-portal handovers, consent bootstrap.
- **The operand is a continuous platform integrator by construction** (polling watchers + user-token pass-throughs + sibling-CR reads) — the migration doc's `DSCLegacyStatusFieldsWriter` TODO exists precisely because this operand still reads DSC status fields instead of module CRs.

## Migration rationale at this snapshot

Installable, but module-federation demand, namespaced-RBAC consent enforcement, and its operand-as-runtime-identity-surface need real re-homing, not deletion.
