---
kind: operator
name: workbenches-module-operator
role: module
module: workbenches
---

# Workbenches module operator

The following source notes describe the [operator snapshot](workbenches-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/workbenches-operator` @ `main@2a03966` (fresh clone). Helm-chart packaged. **Is** the notebooks platform — does not merely wrap it.

## Operator identity

Single `WorkbenchesReconciler` for the singleton `Workbenches` CR (`default-workbenches`); **two operational mutating webhooks on `kubeflow.org/v1 Notebooks`** (connection-Secret injection from the `opendatahub.io/connections` annotation with SSAR permission checks; HardwareProfile injection — tolerations/resources/GPU, kueue queue-name label, DRA ResourceClaim `hwp-dra`). Deploys **three** notebook-controller stacks: upstream `kf-notebook-controller`, the ODH notebook-controller (culling, proxy, pipeline RBAC, kube-rbac-proxy sidecar injection on Notebook pods), and the v2 `workspaces-controller` (Kubeflow Workspaces gateway-mode + jupyterlab/codeserver WorkspaceKinds, gated by `spec.workbenchesV2`).

## Platform data consumed

- `APPLICATIONS_NAMESPACE` — deploy namespace, ConfigMap watch scope, CRD-watcher scoping (falls back to `spec.platform` defaults); recorded to `status.applicationsNamespace`.
- `RELATED_IMAGE_*` — ~30 keys: the three controllers + ~14 notebook ImageStreams (jupyter/codeserver variants) + 6 pipeline-runtime images.
- **`MONITORING_NAMESPACE` and `ODH_MODULE_OPERATOR_PLATFORM_TYPE` are not read** — metrics NetworkPolicy enumerates monitoring namespaces **statically** in chart values; platform identity comes from the projected **`spec.platform`** field (written by the platform handler from the release identity). Same alignment finding class as dashboard/trustyai.
- Platform ConfigMap `odh-workbenches-config` — `distribution.name/version` + `platformVersion` handshake that **gates Ready** (missing ConfigMap ⇒ "Standalone", no handshake requirement).
- Gateway data arrives **projected**: `spec.gatewayDomain` → `gateway-url` param (odh-notebook-controller `GATEWAY_URL` env), `spec.ingresses` (Gateway assignments) serialized into the `odh-notebook-controller-config` ConfigMap the notebook controller consumes dynamically; `spec.mlflowEnabled` mirrors the DSC MLflow state as a param.
- Cluster data: OpenShift `APIServer` TLS profile (cipher posture + restart-on-change), managed-label `ImageStream` watch (drift + informational condition).
- No DSC/Auth/GatewayConfig CR reads.

## Installation logic performed

Render (baked `opt/manifests/workbenches` tree, per-platform groups, image/param injection) → SSA `ForceOwnership` (field owner `workbenches-operator`), **merging** live Deployment resources/replicas unless `opendatahub.io/managed=true`, stripping `.rules` from aggregated ClusterRoles to avoid fighting the aggregation controller. CRDs applied but **never deleted**. Namespace ensure with label-only ownership so **user Notebooks survive CR deletion**. Continuous per-reconcile GC of labeled resources absent from the render; finalizer `workbenches-cleanup` + `Removed` label sweeps. Status machine gates `Ready` on distribution alignment + platform-version handshake. No Jobs/migrations.

## Install flow

```mermaid
flowchart TD
    CR["Workbenches CR default-workbenches"] --> RN["render baked opt/manifests/workbenches per platform group,<br/>images + section-title + gateway-url + mlflow-enabled params"]
    RN --> NCFG["odh-notebook-controller-config:<br/>spec.ingresses JSON, GATEWAY_URL from spec.gatewayDomain"]
    NCFG --> SSA["SSA ForceOwnership, merge live Deployment fields,<br/>strip rules from aggregated ClusterRoles"]
    SSA --> S1["kf-notebook-controller"]
    SSA --> S2["odh-notebook-controller,<br/>kube-rbac-proxy sidecar injection on Notebook pods"]
    SSA --> S3["workspaces-controller + jupyterlab/codeserver WorkspaceKinds,<br/>gated by spec.workbenchesV2"]
    SSA --> IMS["~14 notebook ImageStreams + 6 pipeline-runtime ImageStreams"]
    S1 --> HS["distribution + platformVersion handshake gates Ready,<br/>30s requeues until settled"]
    S2 --> HS
    S3 --> HS
    NB["Notebook create/update, cluster-wide"] -.-> WHK["two mutating webhooks:<br/>connection Secret injection via opendatahub.io/connections,<br/>HardwareProfile + tolerations + DRA claim + kueue queue label"]
```

## Dependencies

- **Hard:** kubeflow `Notebooks` CRD (packaged); Gateway API CRDs (vendored externals) for Notebook HTTPRoutes; the shared gateway via projected `spec.gatewayDomain`/`spec.ingresses`.
- **Sibling:** `spec.mlflowEnabled` mirrors the mlflowoperator module state; the dashboard consumes `status.applicationsNamespace` (workbenchNamespace) via DSC status; hardware-profile injection reads `infrastructure.opendatahub.io HardwareProfile`.
- **Platform:** `odh-workbenches-config` handshake **gates Ready** (missing ConfigMap ⇒ Standalone, no gate); `APIServer` TLS profile with restart-on-change; ImageStream watch.
- **Notably not consumed:** `MONITORING_NAMESPACE` (static chart list), platform-type env (uses projected `spec.platform`).

## Duty classification

- **Continuous:** generation-driven reconcile + `Owns()` over 13 kinds; deployment-availability watch; platform-config watch + 30s requeues until handshake; ImageStream drift; per-reconcile GC; and the **two runtime admission webhooks on Notebooks are themselves continuous duties** (every Notebook create/update in the cluster passes through this operator).
- **Finite:** namespace bootstrap, initial apply, webhook TLS bootstrap, release metadata handshake per version, sweeps.

## Migration rationale at this snapshot

Per-Notebook **admission webhooks with live user authority** (SSAR at request time).
