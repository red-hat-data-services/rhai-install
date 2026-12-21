---
component: ogx
title: OGX operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# OGX operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

OGX (OpenGenX) provides a generative-AI application server. Users create
OGXServer custom resources; the operator reconciles them into running
OGX instances with network resources, exposure, and configuration
management.

## How it works

1. The platform enables the ogx module; the operator deploys.
2. A user creates an OGXServer CR; the controller reconciles it into
   a running OGX instance, managing network resources, external
   exposure (Routes), ConfigMaps, and legacy adoption from earlier
   versions.
3. The operator also handles migration jobs for upgrades and
   network-resource lifecycle.

## Why it has an operator

- **React to user OGXServer CRs** — users create OGX instances
  post-install; the controller derives workloads, networking, and
  configuration per instance.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to OGXServer CRs | ogx controller | Helm + Argo CD (proposed) | replaceable in principle; divergence cost is a product decision |
| Network/exposure management | ogx controller | none identified | per-instance |
| Legacy adoption | ogx controller | lifecycle-procedure | upgrade-time |

## Conclusion and open questions

**Verdict: upstream — replaceable with divergence cost.** The OGXServer controller is from ogx-ai/ogx-k8s-operator (★29, 62 forks) — a small upstream community. The controller is a Deployment wrapper (renders manifests per CR), so it is technically replaceable by Helm + Argo CD. But doing so means diverging from the upstream project: missed bug fixes, fork maintenance, lost community testing. Whether the divergence cost is acceptable for a ★29-star project is a product decision. The assessment records both findings so the decision-maker has the full picture. The formal verdict is `component-controller-remains`: the upstream controller stays deployed unless that product decision goes the other way. The controller is doing manifest rendering per CR with ConfigMap/CA management — the same pattern as MLflow. New user OGXServer CRs would be covered by one Argo CD Application per instance — no shared CR-to-Helm companion is proposed. Health checks become CLI validation or Kubernetes probes; discovery becomes explicit config. OGXServer CRs are
the user-facing dynamic surface. Confidence medium: registration surface
established; OGX server internals and network-resource management not
deep-read.

**Upstream relationship**: ogx-ai/ogx-k8s-operator ★29, 62 forks (opendatahub-io IS a fork).
The module wrapper (inside the ogx fork).
The upstream OGX controller (★29) is a small community — modest divergence cost. The controller is a Deployment wrapper (renders manifests per CR). Whether the divergence cost is acceptable for a ★29-star project is a product decision.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — OGX `red-hat-data-services/ogx-k8s-operator@
f8eda5f…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| React to OGXServer CRs | ogx controller | reconciliation | **genuine** |
| Network resources | ogx controller | reconciliation | per-instance networking |
| External exposure | ogx controller | rendering | Routes |
| Legacy adoption | ogx controller | lifecycle-procedure | migration |
| Migration jobs | ogx controller | lifecycle-procedure | upgrade |

### Evidence gaps and next validation

- OGXServer reconcile internals.
- Network-resource and exposure management details.
Performed checks: controller registration surface read from source.

The survey classified the ODH fork (★9) as platform-specific. The later comparison identified the ogx-ai upstream and a modest divergence cost.

[December 11 installation evidence](../../inventory/operators/ogx-module-operator.md)
