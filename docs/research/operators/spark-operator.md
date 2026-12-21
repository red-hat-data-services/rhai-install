---
component: spark-operator
title: Spark operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# Spark operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

The Spark operator lets users run Apache Spark applications on
Kubernetes. Users create SparkApplication, ScheduledSparkApplication, or
SparkConnect custom resources; the operator reconciles them into driver
and executor pods with the Spark runtime.

## How it works

1. The platform enables the spark module; the operator deploys the
   Spark operator (from the Kubeflow spark-operator fork) with its
   admission webhooks.
2. A user creates a SparkApplication CR. The operator reconciles it into
   a running Spark driver + executors, manages the submission lifecycle,
   and reports status.
3. Admission webhooks (mutating + validating) handle defaulting and
   validation of Spark CRs.

## Why it has an operator

- **React to user Spark CRs** — users create Spark applications at any
  time; the controller derives pods and manages the Spark submission
  lifecycle.
- **Webhooks** — admission-time defaulting and validation.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to SparkApplications | spark controller | none identified | must keep running |
| Admission webhooks | spark controller | none | must remain |
| Deploy the operator | module wrapper | chart + installer | upstream charts exist |

## Conclusion and open questions

**Verdict: component-specific controller remains.** Upstream SparkApplication controllers (the wrapper is chart-able) — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. The Spark controllers
are genuine domain controllers over user CRs with webhooks. The module
wrapper is an installer. Confidence medium: controller surface
established; Spark submission internals not deep-read.

**Upstream relationship**: Spark operator: kubeflow/spark-operator ★3.2k (opendatahub-io/spark-operator IS a fork).
The module wrapper inside the spark-operator fork.
The upstream spark-operator (★3.2k) stays — high divergence cost. The module wrapper inside the fork is chart-able; it is an installer.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — SPARK `red-hat-data-services/spark-operator@
c6fc43d…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| React to SparkApplications | spark controller | reconciliation | **genuine** |
| React to ScheduledSparkApplications | spark controller | reconciliation | **genuine** |
| React to SparkConnect | spark controller | reconciliation | **genuine** |
| Webhooks | spark controller | application-runtime | admission-time |

### Evidence gaps and next validation

- Spark submission internals (driver/executor lifecycle, REST submission).
- Webhook defaulting/validation details.
Performed checks: controller registration surface read from source.

The community snapshot counted 1.6k forks.

[December 11 installation evidence](../../inventory/operators/spark-module-operator.md)
