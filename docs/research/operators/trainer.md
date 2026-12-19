---
component: trainer
title: Trainer operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# Trainer operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

Trainer manages distributed training jobs. Users create `TrainJob`
custom resources describing a training workload; the trainer controller
reconciles them into running pods (using LeaderWorkerSets for multi-node
training), reports status, and handles job lifecycle.

## How it works

1. The platform enables the trainer module; the module wrapper (under
   `rhoai/operator/`) deploys the trainer controller from bundled
   manifests.
2. A user creates a TrainJob CR in any namespace. The trainer controller
   reconciles it: resolves the training runtime (from TrainingRuntime /
   ClusterTrainingRuntime CRs), creates the workload (LeaderWorkerSet or
   Deployment), and tracks status.
3. The controller also handles OptimizationJob CRs for hyperparameter
   optimization.

## Why it has an operator

- **React to user TrainJobs** — users create training jobs at any time
  post-install; the controller derives workloads and status per job.
  No chart or installer can do this.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to user TrainJobs | trainer controller | none identified | must keep running |
| React to OptimizationJobs | trainer controller | none identified | must keep running |
| Deploy the controller | module wrapper | chart + installer | no operand chart |

## Conclusion and open questions

**Verdict: component-specific controller remains.** Upstream TrainJob controller (the wrapper is chart-able) — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. TrainJobs are the
user-facing dynamic surface; the controller must stay. The module wrapper
could become chart + installer stages. Confidence medium: registration
surface established; TrainJob reconcile internals (runtime resolution,
LWS integration) not deep-read.

**Upstream relationship**: TrainJob controller: kubeflow/trainer ★2.3k (opendatahub-io/trainer IS a fork).
The module wrapper (rhoai/operator/ subtree inside the trainer fork).
The upstream TrainJob controller (★2.3k) stays — high divergence cost. The module wrapper inside the fork is chart-able; it is an installer, not a domain controller.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — TR `red-hat-data-services/trainer@20945dc…`, observed
2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| TR | module wrapper + TrainJob/OptimizationJob controller registration | `rhoai/operator/internal/controller/`, `pkg/controller/` |

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Deploy trainer controller | module wrapper | rendering | manifests |
| React to TrainJobs | trainer controller | reconciliation | **genuine** |
| React to OptimizationJobs | trainer controller | reconciliation | **genuine** |
| React to TrainingRuntimes | trainer controller | reconciliation | **genuine** |

### Evidence gaps and next validation

- TrainJob reconcile internals (runtime resolution, LWS creation).
- The module wrapper's dependency handling (LWS, cert-manager).
Performed checks: registration surface read from source.

The upstream survey counted 1.2k forks in addition to the reported stars.

[December 11 installation evidence](../../inventory/operators/trainer-module-operator.md)
