---
kind: operator
name: monitoring-module-operator
role: module
module: monitoring
---

# Monitoring (odh-observability) module operator

The following source notes describe the [operator snapshot](monitoring-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/odh-observability` @ `main@0979eb5`. Correction to a common assumption: the chart is **not** "dashboards with no controller" — `charts/odh-observability` is the *module-operator distribution chart* that deploys the odh-observability **operator**, and the operator deploys the monitoring subsystems.

## Operator identity

The operator manages the singleton `Monitoring` CR (`services.platform.opendatahub.io/v1alpha1`, `default-monitoring` — the module CR, `ConfigFromDSCI`) and dynamically detects which prerequisite operators are installed, then provisions: MonitoringStack + ThanosQuerier (Cluster Observability Operator), TempoMonolithic/TempoStack (traces), OTel Collector, the usage-logs stack (ClusterLogForwarder + Loki), **Perses** dashboards/datasources, korrel8r, accelerator recording rules (including Kueue queue attribution), plus a **mutating webhook that injects labels on ServiceMonitors/PodMonitors**. Grafana is *not* deployed — dashboarding is Perses-based.

## Platform data consumed

The platform handler passes Helm values `operatorNamespace` (= applications namespace) and `monitoringNamespace` (= DSCI monitoring namespace, `redhat-ods-monitoring` on RHOAI) — one of the few direct consumers of the monitoring-namespace plumbing — and always `otelOperatorNamespace` for cert-manager RBAC scoping. `BuildModuleCR` translates the full DSCI `spec.monitoring` stanza (metrics/traces/logs/usageLogs, stripped when storage+exporters absent, TLS nulled when disabled, default 2 collector replicas / 1 on single-node). Related images: the operator itself, kube-rbac-proxy, prom-label-proxy, perses, korrel8r.

## Install flow

```mermaid
flowchart TD
    DSCI["DSCI spec.monitoring"] --> BF["platform handler BuildModuleCR:<br/>Monitoring CR with metrics/traces/logs/usageLogs,<br/>chart values operatorNamespace + monitoringNamespace,<br/>always otelOperatorNamespace"]
    BF --> CH["Helm render odh-observability chart -><br/>SSA deploy the odh-observability operator"]
    CH --> CR["Monitoring CR default-monitoring, ConfigFromDSCI"]
    CR --> OP["odh-observability operator:<br/>dynamically detect prerequisite operators"]
    OP --> SYS["provision subsystems: MonitoringStack + ThanosQuerier via COO,<br/>Tempo monolithic or TempoStack, OTel Collector,<br/>Loki + ClusterLogForwarder for usage logs,<br/>Perses dashboards + datasources, korrel8r,<br/>accelerator recording rules incl Kueue attribution"]
    OP --> WHK["mutating webhook injects labels<br/>on ServiceMonitors / PodMonitors"]
    SYS --> ST["conditions -> module status -> platform"]
```

## Reconcile machinery (deep dive)

**Chart → operator split.** The chart ships the **Monitoring CRD**, the operator Deployment, the manager ClusterRole (incl. the Tempo write-ACL resource **named by the monitoring namespace** — rendered into RBAC at chart time — and a per-namespace **OTel-operator cert-manager ClusterRole** rendered only when `otelOperatorNamespace` is set: that is why the platform must pass it, for TargetAllocator mTLS provisioning), the cert-manager-bootstrapped mutating webhook, the metrics Service + reader RBAC bound to the MonitoringStack Prometheus SA, a hardened NetworkPolicy (webhook port restricted to apiserver CIDRs — `webhookIngressCIDRs` is a required value), and a canary probe namespace. `env` chart values are the `RELATED_IMAGE_*` injection point.

**Stanza → subsystem mapping** (CEL-gated: metrics needs storage and/or exporters; `spec.namespace` immutable): `metrics.storage` → MonitoringStack + ThanosQuerier (COO v1.5.x line validated by CSV probing) plus the secure-metrics chain below; `metrics` always → the OTel collector `data-science-collector` (**confirmed as kserve's tracing endpoint**: the OTel operator derives `data-science-collector-collector.<ns>.svc:4317` from the instance name); `traces.storage` → TempoMonolithic (pv) or TempoStack (s3/gcs) + the Perses traces datasource; `logs` → LokiStack + ClusterLogForwarder in `openshift-logging`; `usageLogs` → a **second** collector + separate LokiStack with optional remote fan-out (bearer-token secret, stamped attributes, ACM hub/spoke support); any of them → korrel8r. High-value OCP series (`kube_pod_labels`/`kube_pod_owner` — the Kueue-attribution join inputs) are **federated from the platform Prometheus** into the DS stack. A **storage-isolation gate** refuses to render both Loki pipelines when their (endpoint, bucket) overlap and shields them from GC (`StorageConflict`).

**The webhook and the secure-metrics chain.** The mutating webhook injects exactly one label — `monitoring.opendatahub.io/scrape: "true"` — on ServiceMonitors/PodMonitors in both API groups, only in already-enrolled namespaces, only while `default-monitoring` exists: it makes scrape enrollment for the central DS stack automatic (modules' monitors work without knowing the selector convention), while ValidatingAdmissionPolicies keep enrollment admin-only. `failurePolicy: Fail`, self-probed every 5 minutes with canary PodMonitors feeding a critical alert. Read lanes are **caller-token chains, no shared SAs**: namespace lane = kube-rbac-proxy (TokenReview + per-namespace SAR) → **method-gate sidecar** (the operator's own image; GET/HEAD only — a POST body can never merge into prom-label-proxy's form parsing) → prom-label-proxy → Prometheus; a Thanos proxy adds a multi-namespace lane and an RBAC'd cluster-wide admin lane; four Perses datasources pin these lanes by exact CR name (`data-science-prometheus-datasource` is the mandatory-`namespace=` default — a documented breaking change from the old cluster default).

**Shipped rules/dashboards.** Operator-self alerts (incl. webhook-down), accelerator recording rules and the **Kueue attribution tier**: `accelerator_gpu_hours_allocated_kueue` joins DCGM attribution against federated `kube_pod_labels` with the `cluster:` identity label, plus billing shapes per namespace/cluster/model/device/queue — with anti-forgery relabel drops that reject workload-supplied `accelerator_*` names and `odh_*` provenance markers at scrape time. PersesDashboards: GPU-health admin (best-effort-rendered) and traces; the six Observe UI dashboards belong to other modules and coexist as separate CRs in the same namespace — this operator never lists or deletes objects it does not own.

```mermaid
flowchart TD
    P["platform handler renders chart: operator, RBAC, Monitoring CRD,<br/>webhook + probe ns, networkpolicies"] --> CR["Monitoring CR default-monitoring from DSCI spec"]
    CR --> NG{"spec.namespace equals MONITORING_NAMESPACE?"}
    NG -->|"no, no retry"| STOP["MonitoringNamespaceMismatch"]
    NG -->|"yes"| DEP{"OLM detection gate: COO, OTel, cert-manager,<br/>tempo, loki, cluster-logging per stanza"}
    DEP -->|"missing, event-driven wait"| WAIT["MonitoringDependenciesReady False, named operators"]
    DEP -->|"present"| TD["template data: SNO replicas, cluster identity,<br/>TLS profile, images, validated exporters"]
    TD --> ACT["14 ordered stanza and CRD-gated render actions:<br/>MonitoringStack, collector, traces, logs, usageLogs, korrel8r, perses"]
    ACT --> ISO{"Loki storage isolation gate"}
    ISO -->|"bucket overlap"| WITH["withhold both pipelines, StorageConflict, GC-shielded"]
    ISO -->|"disjoint"| CA{"Prometheus web TLS CA ready?"}
    CA -->|"not ready, requeue 15s"| ACT
    CA -->|"ready"| SSA["SSA desired set, deterministic apply order"]
    SSA --> GC["GC stale owned resources, component shielding"]
    GC --> ST["status: url, Loki endpoints, 18 feature conditions,<br/>release handshake gated on clean apply"]
    ST --> LOOP["continuous: watches plus bounded requeues,<br/>webhook 5-min canary probe"]
    LOOP --> ACT
```

## Dependencies

- **Per-stanza hard, all OLM-detected at runtime:** Cluster Observability Operator (`metrics.storage`; v1.5.x compatibility line; **also provides Perses — no separate operator**), OTel operator (metrics/traces/usageLogs), cert-manager (metrics — TargetAllocator mTLS), tempo-operator (`traces.storage`), loki-operator (`logs`/`usageLogs.storage`), Cluster Logging (`logs`). Optional, never required: NVIDIA GPU operator (DCGM verdict is Warning-severity, never degrades).
- **Sibling:** every module that ships dashboards/rules into the monitoring namespace (kserve llmisvc PersesDashboards, DSP PrometheusRule/ServiceMonitor + metrics-reader RBAC, dashboard PersesDashboards + Perses access policy) — they own their objects; this operator enforces only the scrape-label and anti-forgery conventions.
- **Platform:** DSCI `spec.monitoring` stanza is the whole configuration channel; `spec.namespace` must equal the chart's `MONITORING_NAMESPACE` (a hard gate); `otelOperatorNamespace` (OTel cert scoping) and `gatewayNamespace` (proxy NetworkPolicy source) chart values; unresolvable APIServer TLS profile **aborts reconcile before applying any workload**.

## Duty classification

Platform handler side is finite per DSCI (render chart → SSA → create CR → conditions). The odh-observability operator is **continuous**: watches the Monitoring CR and all subsystem CRs, runs the admission webhook, maintains alert rules. Subsystem operators (COO, Tempo, OTel, Loki, Perses) are continuous *dependents*.

## Migration rationale at this snapshot

The chart already packages the controller. Scrape-label admission, subsystem detection and rule management still require a running platform service.
