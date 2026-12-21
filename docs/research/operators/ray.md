---
component: ray
title: Ray module operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# Ray module operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

Ray is a distributed computing framework for Python AI/ML workloads. The
module operator deploys the upstream Kubeflow Ray operator (kuberay),
which reconciles user-created RayCluster and RayJob custom resources
into running Ray clusters.

## How it works

1. The platform enables the ray module; the module operator deploys the
   kuberay-operator from bundled manifests with the platform's
   applications namespace projected into it.
2. A user creates a RayCluster or RayJob CR in any namespace. The
   kuberay-operator reconciles it into head + worker pods, services, and
   ingress configuration.
3. The module operator manages the singleton Ray module CR and reports
   status to the platform.

## Why it has an operator

- **The kuberay operator** reacts to user-created RayClusters/RayJobs —
  genuine domain reconciliation.
- **The module wrapper** is an installer; its unique duty is projecting
  the applications namespace for cache/RBAC scope.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to RayClusters | kuberay operator | none identified | must keep running |
| Deploy kuberay | module wrapper | chart + installer | kuberay ships charts upstream |

## Conclusion and open questions

**Verdict: component-specific controller remains.** Upstream kuberay operator (the wrapper is a thin installer, chart-able) — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. The kuberay operator
is a genuine domain controller over user CRs. The module wrapper is a
thin installer that could become a chart (kuberay already ships one
upstream). Confidence medium: wrapper surface established; kuberay
internals not deep-read (it's an upstream project).

**Upstream relationship**: kuberay: kuberay-project/kuberay ★2.8k.
ray-module-operator — NOT a fork; RHAI-only thin installer.
The upstream kuberay (★2.8k) stays. The RHAI module wrapper is a thin installer with zero divergence cost — kuberay already ships its own Helm chart.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — RAY `red-hat-data-services/ray-module-operator@
030d48c…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Deploy kuberay | module wrapper | rendering | manifests |
| React to RayClusters/RayJobs | kuberay operator | reconciliation | **genuine** (upstream) |

### Evidence gaps and next validation

- kuberay operator internals (upstream, not deep-read here).
- Module wrapper's namespace projection and RBAC grants.
Performed checks: wrapper controller registration read from source.

The inventory index originally called the upstream google/kuberay. The later repository lineage identifies kuberay-project/kuberay, while the Go metadata still uses ray-project/kuberay.

[December 11 installation evidence](../../inventory/operators/ray-module-operator.md)
