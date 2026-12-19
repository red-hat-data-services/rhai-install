---
kind: operator
name: spark-module-operator
role: module
module: sparkoperator
---

# Spark module operator

The following source notes describe the [operator snapshot](spark-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/spark-operator` @ `main@1ca80c0` (fresh clone) — the repo is both the wrapped workload operator (Kubeflow spark-operator v2, `sparkoperator.k8s.io/v1beta2`) **and** the module operator (`spark-operator-module/` subtree, hand-rolled controller, not the framework).

## Operator identity

`SparkOperatorModuleReconciler` for the singleton `SparkOperator` CR (`default-sparkoperator`); deploys two operands — `spark-operator-controller` and `spark-operator-webhook` (`SparkApplication`, `ScheduledSparkApplication`, `SparkConnect` CRDs). No webhooks of its own.

## Platform data consumed — the only module of the three that honors the full env contract

- `APPLICATIONS_NAMESPACE` — read (`pkg/sparkoperatormodule/platform.go:13`) as the namespace for **all** operand resources, default `opendatahub`; explicitly documented ("does not probe OLM; the platform operator already knows").
- `ODH_MODULE_OPERATOR_PLATFORM_TYPE` (legacy alias `ODH_PLATFORM_TYPE`) — parsed into a platform enum selecting the `config/overlays/odh` vs `config/overlays/rhoai` overlay. Documented in `docs/odh-integration-contract.md` — the clearest statement of the env contract in any module repo.
- `RELATED_IMAGE_ODH_SPARK_OPERATOR_IMAGE` — single var overrides both controller and webhook image params.
- `MONITORING_NAMESPACE` — not read; monitoring is PodMonitors in the applications namespace with an OpenShift **service-CA** bundle ConfigMap (`spark-operator-metrics-ca-bundle`, CNO-injected) — a local OpenShift-native mechanism, not the platform trusted-CA ConfigMap.
- Platform ConfigMap `odh-sparkoperator-config` (`platformVersion`) — watched; gates advancing `status.releases.platform` until full readiness (the upgrade checkpoint).
- No sibling CRs, no Kueue/LWS.

## Installation logic performed

Workdir copy → params overrides → overlay render with namespace override → post-render fixes (PodMonitor `tlsConfig.serverName` to the rendered namespace; **webhook `namespaceSelector` set to `spec.spark.jobNamespaces`** on all Spark webhooks, default `["default"]`; controller resource/configuration CLI args → controller Deployment), `part-of: spark-operator` stamping, SSA with field owner `spark-operator-module-controller`, readiness polling (requeue 15s) on the two Deployments. **No finalizer** — removal is via `Removed` management state, re-render + delete everything **except CRDs**. Legacy 3.4/3.5→3.6 Deployment selector labels preserved for in-place upgrade; cert-manager is a required dependency.

## Install flow

```mermaid
flowchart TD
    ENV["read env contract: APPLICATIONS_NAMESPACE <br/>+ ODH_MODULE_OPERATOR_PLATFORM_TYPE"] --> SEL["select overlay odh / rhoai by platform type"]
    SEL --> CR["SparkOperator CR default-sparkoperator"]
    CR --> WD["copy /opt/manifests-template to writable workdir"]
    WD --> PR["params: one RELATED_IMAGE var <br/>to controller + webhook image"]
    PR --> RN["kustomize render with namespace override"]
    RN --> FIX["post-render: PodMonitor serverName fix, <br/>webhook namespaceSelector = spec.spark.jobNamespaces, <br/>controller resources + config args"]
    FIX --> SSA["SSA deploy, field owner spark-operator-module-controller"]
    SSA --> OPS["spark-operator-controller + spark-operator-webhook <br/>+ Spark CRDs + cert-manager certs + secure metrics"]
    OPS --> RDY["readiness poll, requeue 15s until settled"]
    RDY --> REL["advance status.releases.platform only after all-ready"]
```

## Dependencies

- **Hard:** cert-manager (webhook + metrics serving certs; RBAC-declared and render-required).
- **Sibling:** none (no Kueue/LWS; scheduler integrations live in the wrapped operator).
- **Platform:** the **fullest env-contract implementer** — `APPLICATIONS_NAMESPACE` as deploy namespace, platform-type env as overlay selector, both documented in `docs/odh-integration-contract.md`; `odh-sparkoperator-config` platformVersion watched. Metrics TLS via OpenShift service-CA bundle ConfigMap, not the platform trusted-CA.
- **Operational:** no finalizer — removal is `Removed` management state; CRDs survive.

## Deployed operands

spark-operator-controller + spark-operator-webhook (`quay.io/opendatahub/spark-operator:v2.5.1`); Spark driver/executor base `docker.io/apache/spark:4.2.1` (repo builds a customized variant). ⚠️ `component_metadata.yaml` still records v2.4.0/Spark 4.0.1 — the `status.releases` report is stale relative to the deployed v2.5.1.

## Duty classification

- **Finite:** workdir copy, params, render, webhook-namespace/resource/configuration rewrites, apply, cleanup on `Removed`.
- **Continuous:** standing drift correction (own + owned watches + platform ConfigMap, 15s requeue while unsettled), readiness tracking. SparkApplication lifecycle is the wrapped controller's continuous duty; a migration hook comment marks where future upgrade work goes — none executed today.

## Migration rationale at this snapshot

The original chart-direct recommendation treated the custom render and apply loop as replaceable. The wrapper still repairs drift and polls readiness. The wrapped Spark controller owns the continuous SparkApplication lifecycle.
