---
component: dashboard
title: Dashboard operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: chart-with-lifecycle-automation
confidence: medium
evidence_basis: source-only
---

# Dashboard operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only — nothing deployed, nothing approved.

## What this component does

The dashboard is the web console for the platform: data scientists use it
to manage projects, notebooks, models, pipelines, and settings. It has a
React frontend, a Node.js backend that proxies Kubernetes APIs, and a
core-BFF service. The dashboard operator deploys this workload and
projects platform configuration into it.

## How it works

1. The platform enables the dashboard module; the operator (packaged as a
   Helm chart) deploys the frontend, backend, and BFF workloads plus
   their ConfigMaps, routes, and RBAC.
2. At runtime, the backend reads the cluster directly: DSC/DSCI status,
   the Auth singleton, OdhDashboardConfig, ConsoleLinks, InferenceServices,
   DSPAs, FeatureStores, kueue, Ray, HardwareProfiles, Routes, Gateways,
   and more — to build its REST API for the frontend. It also creates
   model-registry DB secrets and certificates.
3. The operator manages the `ENABLED_APPS` ConfigMap that tells the
   frontend which modules are available, projecting the DSC component
   demand snapshot into it.

## Why it has an operator

- **Install the workload** — chart-able today (already Helm-packaged).
- **Demand snapshot** — read DSC `spec.components` to gate which modules
  appear in the UI. This dies with DSC; if the platform module goes,
  this becomes static config.
- **Gateway/OAuth projection** — the operator receives the gateway domain
  and OAuth settings from the platform handler and renders them into the
  backend's configuration.

The backend's deep API reads are application-runtime behavior — they stay
regardless of how the operator is packaged.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| Deploy the workload | operator (Helm chart) | chart alone | already Helm-packaged |
| ENABLED_APPS ConfigMap | operator | static values | loses live module gating |
| Gateway/OAuth projection | operator | install-time values | already a plan-time resolution |
| Backend's runtime reads | application | stays as-is | not an operator duty |

## Conclusion and open questions

**Verdict: chart + lifecycle automation.** The operator is an installer
whose unique duties (demand snapshot, gateway projection) move to plan-
time values or die with the platform module. The backend's runtime
coupling is application behavior, not controller reconciliation. The
December 11 review's `chart-with-rehoming` verdict is confirmed. Confidence
medium: the operator surface is an installer; the re-homing needs
(demand snapshot → static config; namespaced RBAC consent) are known but
not designed.

**Upstream relationship**: None.
odh-dashboard ★63 — RHAI-only application.
RHAI-only with zero divergence cost. The operator is a Helm-packaged installer; the backend is application-runtime.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — latest-development sources (DASH
`red-hat-data-services/odh-dashboard@8f8eff4…`, observed 2026-12-16;
PLATFORM handler from the local frozen set).
Chart-only today: not-equivalent (the operator exists and is Helm-packaged
but the demand snapshot is a live duty while DSC exists); Replacement:
chart-with-lifecycle-automation; Confidence: medium.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| DASH | operator structure, workload, backend API surface | `dashboard-operator/`, `backend/` |
| PLATFORM | module handler wiring | `internal/controller/modules/dashboard/` |

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |
| `Dashboard` CRD | cluster; singleton | one per cluster |
| frontend/backend/BFF | applications namespace | operator-rendered |
| `ENABLED_APPS` ConfigMap | applications namespace | demand snapshot |

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Deploy workload | operator | rendering | Helm chart |
| ENABLED_APPS | operator | rendering | demand snapshot from DSC |
| Gateway/OAuth projection | operator | rendering | plan-time values |
| Backend runtime reads | application | application-runtime | reads 20+ kinds live |
| Model registry DB secrets | backend | application-runtime | creates secrets/certs |

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| ENABLED_APPS | contingent on DSC | static config | dies with platform |
| Gateway projection | plan-time | install-time values | feasible |
| Backend reads | genuine (application) | stays as-is | not an operator duty |

### Lifecycle, security and integration contracts

- No migration/rotation machinery at operator level.
- Authorization: backend uses SSAR for admin checks; dashboard admin
  ClusterRole for group PATCHes (the Auth-CR writer).

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |
| ConsoleLinks | none on vanilla | drop | dashboard owns the link |
| Routes | Gateway API | preserve semantics | — |

### Namespace version independence and ownership handoff

Singleton CR; one dashboard per cluster. Takeover: Helm-chart packaged
already — the transition is simpler than kustomize-bundle modules.

### Residual machinery and required changes

Retained: the workload (application). Movable: operator → chart + values.
Re-homing needs: demand snapshot → static config (product decision on
live module gating); namespaced-RBAC consent handling → Git-rendered.

### Evidence gaps and next validation

- Deep read of the backend's API surface (which kinds, which verbs).
- The namespaced-RBAC consent mechanism (not read).
- The dashboard-operator's reconciliation pipeline (lifecycle_rhoai.go).
Performed checks: structure and packaging surface read from source.

[December 11 installation evidence](../../inventory/operators/dashboard-module-operator.md)
