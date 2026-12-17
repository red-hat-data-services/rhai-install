---
component: monitoring
title: Monitoring (odh-observability) operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# Monitoring (odh-observability) operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

The monitoring module provides observability for the platform:
accelerator metrics collection (DCGM/NVIDIA), Prometheus/Grafana
monitoring stacks (via the Cluster Observability Operator), Perses
dashboards, and NetworkPolicy/PodMonitor management for the collectors.

## How it works

1. The platform enables the monitoring module; the operator deploys.
2. The monitoring reconciler manages a Monitoring CR, configuring
   accelerator collectors (DCGM exporters, NetworkPolicies, RBAC,
   ServiceMonitors) and integrating with the Cluster Observability
   Operator for Thanos/Perses.
3. The operator also manages consistency checks between accelerator
   collector configurations and the monitoring stack.

## Why it has an operator

- **Accelerator collector management** — collectors are configured per
  cluster GPU inventory; consistency between collectors and the
  monitoring stack is checked continuously.
- **Monitoring stack integration** — the operator creates MonitoringStack
  and Perses resources consumed by the Cluster Observability Operator.
- **Dependency on external operators** — cert-manager (required, for
  webhook serving certificates), COO (conditional), Loki/Tempo/OTel
  (conditional per the dependency catalog).

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| Accelerator collector management | operator | none identified | must keep running |
| Monitoring stack integration | operator | none identified | COO CRs must be managed |
| Consistency checks | operator | none identified | continuous |

## Conclusion and open questions

**Verdict: component-specific controller remains (unverified mechanism).** The retention is based on the accelerator collector management being tied to cluster GPU state, but the exact watches and collector-generation behavior have not been deep-read. If the controller only re-applies Monitoring CR-derived configuration without reacting to GPU topology changes, the verdict would change. Accelerator collector management tied to cluster GPU state — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. Accelerator
collector management and monitoring-stack integration are continuous
duties tied to cluster state. The module has required dependencies on
cert-manager and conditional dependencies on COO, Loki, Tempo, and
OpenTelemetry per the dependency catalog. Confidence medium: controller
surface established; collector internals and COO integration not
deep-read.

**Upstream relationship**: None.
odh-observability ★11 — RHAI-only.
RHAI-only with zero divergence cost. Accelerator collector management is tied to live cluster GPU state — genuinely bespoke continuous duty. The controller stays.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — MON `red-hat-data-services/odh-observability@
96e236f…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| React to Monitoring CR | reconciler | reconciliation | **genuine** |
| Accelerator collectors | reconciler | reconciliation | DCGM exporter config |
| Monitoring stack integration | reconciler | rendering | COO/Perses CRs |
| Consistency checks | reconciler | reconciliation | collector ↔ stack |

### Dependencies (from the inventory catalog, confirmed at surface level)

- cert-manager: **required** (webhook serving cert + TargetAllocator mTLS)
- cluster-observability-operator: conditional (MonitoringStack/Thanos)
- loki: conditional (logs storage)
- tempo: conditional (traces storage)
- opentelemetry-product: conditional (collector pipeline)

### Evidence gaps and next validation

- DCGM collector configuration details.
- COO integration and MonitoringStack creation logic.
- The consistency-check mechanism.
Performed checks: controller registration surface read from source.
