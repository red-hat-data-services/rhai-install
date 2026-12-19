---
kind: operator
name: mlflow-module-operator
role: module
module: mlflowoperator
---

# MLflow module operator

The following source notes describe the [operator snapshot](mlflow-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline. The later assessment found runtime watches in `SetupWithManager`, superseding the earlier claim about event handling.

**Repo:** `opendatahub-io/mlflow-operator` @ `RHAI-136829-kube-linter@60a4aae`. Directly relevant to the migration proposal, which names MLflow as an illustrative retirement candidate.

## Operator identity

Three controllers, no webhooks: `MLflowOperatorReconciler` (module CR singleton `default-mlflowoperator`, feature-gated), `MLflowReconciler` (per-instance `mlflow.opendatahub.io/v1 MLflow`, cluster-scoped singleton named `mlflow` — the supported deployment model is one shared instance; **no per-run CRs** — runs/experiments live in the backend DB), and `NamespaceRBACReconciler` (watches Namespaces labeled `opendatahub.io/global-mlflow-workspace`). The module CR is a **dependency/gate**: the MLflow reconciler refuses to run until the module CR exists and is Ready; the module CR carries a protection finalizer that blocks its deletion while MLflow instances exist.

## Platform data consumed

- `APPLICATIONS_NAMESPACE` — the deployment target namespace for all operands.
- `RELATED_IMAGE_ODH_MLFLOW_IMAGE` — one image family used by **every** workload (tracking server, artifacts server, CA init/sidecar, GC/rollups/archival CronJobs, migration Job).
- `MONITORING_NAMESPACE` / `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read**; OpenShift is detected via ConsoleLink CRD presence.
- Gateway — module CR projection only: `spec.gateway.domain` → `MLflow_URL`; `GATEWAY_NAME` default `data-science-gateway`; **no GatewayConfig/Dashboard/DatabaseService CR reads**. `sectionTitle` from the release identity (platform handler).
- Platform ConfigMap `odh-mlflowoperator-config` (`platformVersion`) — release handshake.
- **`odh-trusted-ca-bundle`** — existence-watch toggles a mounted CA volume + init-container/watcher sidecar merging system + platform + user CA bundles.
- **`Auth` service CR** — `NamespaceRBACReconciler` reads `spec.allowedGroups`/`adminGroups` and maintains per-workspace-namespace `odh-group-mlflow-view/edit` RoleBindings.
- User-referenced Secrets/ConfigMaps — rotation rollout via resourceVersion pod annotations (see duties).

## Installation logic performed — far beyond "deploy a tracking server"

1. Helm render (embedded `charts/mlflow`) + SSA with ownerRefs.
2. Operands: tracking server (TLS via service-CA; kubernetes-auth workspaces mode — `--workspace-store-uri=kubernetes://`, `self_subject_access_review` authorization; job execution deliberately disabled), optional **dedicated metadata-aware artifacts server**, PVC, shared ClusterRole/Binding (workspace provider RBAC), NetworkPolicies, ServiceMonitor.
3. Gateway wiring: tracking HTTPRoute `/mlflow`; **artifacts HTTPRoute with ~12 URL-rewrite rule families** redirecting MLflow artifact API families to the artifacts service; ConsoleLink.
4. **DB migration orchestration** (`internal/controller/migration.go`, 1143 lines): bootstrap/version/force triggers, scales servers to 0, suspends+drains the trace-rollups CronJob first, builds a migration Job from the server container with typed exit-code classification, records success only after post-migration rollout is Ready.
5. **Scheduled maintenance CronJobs** rendered from the chart: `mlflow gc` (weekly), SQL trace-rollups (daily), trace-archival (6-hourly) — declarative CronJob outputs the operator creates/suspends/quiesces.
6. Status contract: `status.address` (in-cluster URL), `status.url`, `status.artifactsUrl`, migration/rollups conditions.

## Install flow

```mermaid
flowchart TD
    MOD["MLflowOperator CR default-mlflowoperator"] --> GATE{"module Ready?"}
    GATE -->|"no, requeue 10s"| GATE
    GATE -->|"yes"| CR["MLflow CR mlflow, singleton"]
    CR --> CFG["module spec -> operator config:<br/>spec.gateway.domain -> MLflow_URL, gatewayName, sectionTitle"]
    CFG --> HR["Helm render embedded charts/mlflow from MLflow CR spec"]
    HR --> SSA["SSA with owner refs"]
    SSA --> OPS["tracking server + kube-rbac-proxy + CA init/sidecar,<br/>optional artifacts server, optional PVC,<br/>NetworkPolicies, ServiceMonitor"]
    SSA --> GW["HTTPRoute /mlflow on data-science-gateway,<br/>artifacts HTTPRoute with ~12 rewrite families,<br/>ConsoleLink"]
    SSA --> CRON["CronJobs: mlflow gc weekly, trace-rollups daily,<br/>trace-archival 6-hourly"]
    MIG["version change or force annotation"] -.-> WIN["migration window: scale servers to 0,<br/>drain trace-rollups CronJob first, run migration Job,<br/>success only after post-migration rollout Ready"]
    OPS --> ST["status.address + status.url + conditions -> platform:<br/>the contract DSP and feast-operator consume<br/>(EvalHub reads the deployment, not the CR)"]
    LNS["Namespace labeled global-mlflow-workspace"] -.-> NRB["namespace-RBAC loop + Auth CR groups -><br/>odh-group-mlflow-view/edit RoleBindings"]
```

## Dependencies

- **Hard:** none beyond the platform gateway route (`data-science-gateway`) and the module gate.
- **External (user-supplied via spec):** backend DB (postgres/mysql URI + secret refs) and artifact object storage.
- **Sibling — consumed by (reverse dependencies):** DSP reads `status.address.url` each reconcile; deployed feast-operator lists MLflow CRs for tracking-URI discovery; TrustyAI-EvalHub consumes the deployment — MLflow tracking env, a merged CA bundle, and SA-token auth against `mlflow.kubeflow.org` pseudo-resources — and reads no MLflow CR; workbenches mirrors its management state.
- **Platform:** `spec.gateway.domain` projection; `odh-mlflowoperator-config` handshake; `odh-trusted-ca-bundle` existence watch + CA sidecar; `Auth` CR groups for the namespace-RBAC reconciler.

## Duty classification — the re-homing evidence

The operator's own loop does **no polling and no runtime-event handling** of MLflow workloads: on a converged cluster it returns with no RequeueAfter; Requeues exist only for unsettled Deployments, the module gate, or in-flight migrations. Continuous duties that *do* exist: Secret/ConfigMap/CA rotation rollouts (watch + re-render with resourceVersion annotations), the `odh-trusted-ca-bundle` existence watch, and **NamespaceRBACReconciler** (true continuous RBAC enforcement driven by Namespace labels + the Auth CR). The data-lifecycle jobs run continuously in the cluster but as CronJob outputs, identical in kind to the Deployment.

**Downstream couplings to the MLflow CR contract (found in sibling repos, not here):** the deployed feast-operator lists `MLflow` CRs and takes `status.address.url`/`status.url` (feast fork `infra/feast-operator/internal/controller/services/mlflow_discover.go`); EvalHub carries a full MLflow tracking integration but reads no MLflow CR — its operator wires the endpoint by deployment convention (in-cluster Service hostname or public Route), a merged CA bundle, and SA-token auth through `mlflow.kubeflow.org/experiments` pseudo-resources (authorization checks for MLflow's Kubernetes auth plugin, not CRDs). Retiring this operator removes the `status.address/url` discovery contract, the gateway rewrite rules, migration orchestration with quiescing, and the namespace-RBAC/Auth integration — the tracking-server *Deployment* is the easy part.

**Verdict for the proposal:** MLflow qualifies as the chart-only workload class *only after* these named consumables move elsewhere — the operator's contribution is a platform integration surface, not schedulable nothing.

## Migration rationale at this snapshot

Chart-deployable once its **status contract consumers** (DSP reads `status.address.url` each reconcile; feast-operator lists `MLflow` CRs — EvalHub reads no CR and consumes the deployment's endpoint, CA, and token-auth conventions), Auth-driven workspace RBAC, migration-orchestration windows, **rotation-triggered rollouts** (referenced Secret/ConfigMap/CA changes roll into workloads via resourceVersion pod annotations), and the **`odh-trusted-ca-bundle` existence watch** (mounted CA volume + merging init/sidecar) move to plan-time outputs, installer stages, or a named runtime owner — otherwise workloads keep stale credentials and trust configuration after a later change. The operator binary ships three reconcilers: the module wrapper, the `MLflow` domain controller (embedded-Helm deploy of the tracking server, writes the status contract), and the namespace-RBAC loop. Under the initiative goal the domain controller is legitimate — retaining it chart-installed, with the installer creating the `MLflow` CR plan-time, preserves the status contract untouched; the consumers move to plan-time outputs only if the domain controller is dropped too.
