---
kind: operator
name: ai-pipelines-module-operator
role: module
module: aipipelines
---

# Data Science Pipelines module operator

The following source notes describe the [operator snapshot](ai-pipelines-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/data-science-pipelines-operator` @ `main@028ea04` (fresh clone). One binary, **two modes**: standalone (per-namespace `DataSciencePipelinesApplication`/DSPA reconciliation only, the historical mode) and **modular** (platform module controller active), gated by `DSPO_ENABLEAIPIPELINESMODULECONTROLLER` — which the platform sets via the overlay it renders (`modules/aipipelines/handler.go`).

## Operator identity

- **`DSPAReconciler`** — reconciles user/dashboard-created per-namespace `DataSciencePipelinesApplication` CRs (`datasciencepipelinesapplications.opendatahub.io`) into a full KFP v2 stack.
- **`AIPipelinesReconciler`** — the module-CR controller (singleton `default-aipipelines`); sole writer of module status.
- **`AIPipelinesArgoReconciler`** — manages cluster-shared Argo assets (ClusterRoles, `ds-pipeline-argo-binding`, shared configmap, `argo` SA/Role) owner-referenced to the module CR, with per-asset field-level drift repair; holds the module finalizer.
- No admission webhooks of its own, but it deploys a shared `ds-pipelines-webhook` operand (pipeline-version immutability) **ref-counted across all DSPAs** when any uses `pipelineStore: kubernetes`.

## Platform data consumed

- `APPLICATIONS_NAMESPACE` — handshake ConfigMap location, RHOAI ServiceMonitor selection, MLflow CR lookup namespace, egress-scoped NetworkPolicies.
- **`MONITORING_NAMESPACE` — a meaningful consumer:** when set, the module reconciles the RHOAI/COO monitoring stack — a `PrometheusRule`, a RHOAI `ServiceMonitor`, and a metrics-reader RoleBinding in the monitoring namespace (packaged defaults hardcode `redhat-ods-monitoring`).
- `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read**; platform identity/version comes from the `odh-aipipelines-config` handshake ConfigMap (`platformVersion`), read on every DSPA reconcile and re-enqueueing all DSPAs on change; the version flows into managed-pipeline upload tags (`rhoai-version=<ver>`) and the module status.
- `RELATED_IMAGE_*` — resolved for ~12 operand images, **plus all operator-process env vars are forwarded verbatim** into the managed-pipelines init container (config-hash rolls pods on change).
- **`odh-trusted-ca-bundle` — watched**: any change rebuilds the concatenated `dsp-trusted-ca-<dspa>` bundle (platform CA + user CA + service CA + system) mounted by API server and workflow pods. Service-ca-owned Secrets are watched too (cert rotation re-reconciles).
- **Sibling `MLflow` CR** (`mlflow.opendatahub.io/v1`, name `mlflow`) — GET each reconcile (cache-bypassed, 45s TTL): `status.address.url` feeds the MLflow plugin config, RBAC, egress NetworkPolicies and NO_PROXY.
- **Legacy handoff:** deletes the DSC-owned in-tree `DataSciencePipelines` component CR (only if its owner is a DataScienceCluster) once the module is Ready, and on module deletion — the completed DSPA component→module handoff.
- OpenShift `APIServer` TLS profile — operand TLS args re-resolved; operator self-restarts on change.
- **No DatabaseService, no Auth/GatewayConfig consumption** (zero matches). UI direction is inverted: the operator creates the API server Route and an MLMD envoy URL "used by the dashboard"; the RHOAI pipelines UI is the dashboard's, not a deployed operand (no ds-pipeline-ui Deployment in v2).

## Installation logic performed

Per-DSPA manifestival render in strict order (Database → ObjectStorage → health checks → Common → conditional Webhook → managed-pipeline validation → APIServer → PersistenceAgent → ScheduledWorkflow → WorkflowController → MLMD), owner-injected and `dsp-version=v2` labeled. **Self-managed storage per DSPA:** default in-namespace MariaDB Deployment+PVC+generated secret, or external DB; default MinIO (no image default — must be spec-supplied, steering to external storage), or external S3 with IRSA/Workload Identity support. **The operator performs connectivity health checks itself** (raw SQL `SELECT 1`, S3 listing) gating operand deployment. Managed pipelines: an init container imports pipeline YAMLs from the OCI `odh-pipelines-components` image, with names validated by the operator against the live image manifest (registry allowlist, digest cache). Module-level: shared Argo assets, monitoring objects, legacy cleanup. **No schema-migration Jobs** — the KFP API server operand manages its own schema; DSPO rolls pods via config hashes. Argo CRDs are expected pre-installed; the reconciler maintains their `spec` fields only, never create/delete. Finalizers: DSPA cleanup (metrics scrape resources, shared webhook refcount) and module `argo-cleanup` (requeue until gone, CRDs retained).

## Install flow

```mermaid
flowchart TD
    DSPA["DSPA CR per namespace"] --> PRM["ExtractParams: images, trusted-CA concat,<br/>KFPBaseURL from own Route, MLflow plugin config"]
    PRM --> SEQ["manifestival render in strict order:<br/>Database -> ObjectStorage -> health checks -> Common<br/>-> Webhook conditional -> managed-pipeline validation<br/>-> APIServer -> PersistenceAgent -> ScheduledWorkflow<br/>-> WorkflowController -> MLMD"]
    SEQ --> HC{"DB + S3 reachable?<br/>raw SQL SELECT 1 + S3 list"}
    HC -->|"no, requeue 20s"| HC
    HC -->|"yes"| SSA["SSA apply, dsp-version=v2 labels"]
    SEQ --> DB["MariaDB Deployment + PVC + generated secret,<br/>or external DB"]
    SEQ --> S3["MinIO image must be spec-supplied,<br/>or external S3 with IRSA support"]
    SSA --> OPS["KFP v2 API server + 2 kube-rbac-proxy,<br/>persistence agent, scheduled workflow,<br/>per-DSPA Argo controller + argoexec, MLMD + envoy,<br/>shared webhook refcounted"]
    AIP["AIPipelines CR default-aipipelines"] --> ARG["shared Argo assets owner-refed to module CR,<br/>per-asset field drift repair,<br/>Argo CRDs pre-installed, spec fields only"]
    AIP --> MON["RHOAI PrometheusRule + ServiceMonitor<br/>+ metrics-reader RBAC into MONITORING_NAMESPACE"]
    AIP --> LEG["delete legacy DSC-owned DataSciencePipelines CR<br/>once module Ready"]
    OPS --> ST["per-DSPA conditions -> AIPipelines status -> platform"]
```

## Dependencies

- **Hard:** Argo `workflows.argoproj.io` CRDs (packaged with the operator, expected installed, spec-maintained only); a database (self-managed MariaDB or external) and object storage (spec-supplied MinIO or external S3) — both health-probed by the operator itself every reconcile.
- **Sibling:** the **`MLflow` CR** — GET each reconcile for `status.address.url` (plugin config, RBAC, egress NP, NO_PROXY); the legacy `DataSciencePipelines` component CR (deleted once on handoff).
- **Reverse:** creates the `kueue-manager-config` ConfigMap that the **kueue in-tree component** translates into the external operator's Kueue CR; the dashboard discovers DSPA CRs and proxies the API server Route.
- **Platform:** `odh-trusted-ca-bundle` watched (rebuild + roll); `odh-aipipelines-config` handshake; `MONITORING_NAMESPACE` for the RHOAI monitoring objects; `APIServer` TLS profile. Not consumed: platform-type env, Auth, GatewayConfig, DatabaseService.

## Deployed operands

KFP v2 API server (+2 kube-rbac-proxy sidecars), persistence agent, scheduled workflow, per-DSPA Argo workflow-controller (+argoexec), MLMD gRPC + envoy (OSSM proxyv2), MariaDB, MinIO (spec-supplied), shared webhook, managed-pipelines init, sample pipeline. Cubeflow Pipelines 2.16.0 release metadata.

## Duty classification

- **Continuous:** level-triggered drift repair over ~10 owned kinds; **periodic DB/S3 health probes** (default 20s requeue) gating readiness; platform-CA and service-CA rotation reaction; handshake-version reaction; MLflow-endpoint reaction; module-CR drift repair with fixed requeue on Ready; per-asset Argo field comparison; webhook ref-counting; managed-pipeline validation against live OCI images.
- **Finite:** per-CR install orchestration; credentials generation; CA synthesis; legacy component-CR deletion (once); ServiceMonitor UID adoption; module-state flips.
- **Delegated to operands (the pipeline runtime):** Argo workflow execution, metadata persistence, recurring scheduling, the pipeline API + schema lifecycle, artifact storage.

**Net:** the archetype of the proposal's "standalone module operator" class — a continuously reconciling workload operator layered on install-time orchestration, with a thin module-CR supervisor on top.

## Migration rationale at this snapshot

User-CR-driven (DSPA) instance rendering unknown at install time, with operator-run DB/S3 health probes gating readiness.
