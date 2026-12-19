---
component: trustyai
title: TrustyAI operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# TrustyAI operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

TrustyAI provides AI safety and evaluation services: TAS (TrustyAI
Service), LMES (LLM Evaluation Service), EvalHub (evaluation hub), and
NemoGuardrails. Users create EvalHub CRs to run evaluations against
models; TAS and LMES are deployed as platform services. The module
operator (a separate binary) installs these multi-service workloads.

## How it works

1. The platform enables the trustyai module; the module operator deploys
   TAS, LMES, and optionally the EvalHub controller + NemoGuardrails.
2. A user creates an EvalHub CR in their namespace. The EvalHub
   controller reconciles it: provisions evaluation jobs through kueue,
   connects to MLflow for tracking, builds CA bundles, and manages
   RBAC for MLflow access.
3. The [December 11 review](../../inventory/operators/trustyai-module-operator.md#duty-classification)
   reports that TAS patches sibling serving and ModelMesh deployments every
   30 seconds. Its [cross-cutting findings](../../inventory/operators/opendatahub-operator.md#cross-cutting-findings-from-the-december-11-review)
   describe TAS as a "live integration shell".
4. LMES provides LLM evaluation as a service.

## Why it has an operator

- **React to user EvalHub CRs** — users create evaluation instances
  post-install; the controller derives the full evaluation stack.
- **TAS sibling reconciliation** — This survey tentatively classifies
  the work as bespoke. We checked controller registration but did not
  verify which changes TAS detects and repairs. Reapplying static
  configuration alone would weaken that classification.
- **MLflow integration** — the EvalHub controller wires MLflow tracking
   (URI, CA bundle, token) into evaluation pods.
- **Kueue integration** — evaluation jobs are submitted through kueue
  with failure translation.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to EvalHub CRs | EvalHub controller | none identified | must keep running |
| TAS sibling reconciliation | TAS controller | none identified | repair logic unverified |
| MLflow wiring | EvalHub controller | explicit config | feasible alternative |
| Kueue job management | EvalHub controller | none identified | must keep running |
| Deploy services | module wrapper | chart + installer | multi-binary |

## Conclusion and open questions

**Verdict: component-specific controller remains.** A chart could replace
the module wrapper. EvalHub's ongoing reconciliation of user CRs is the
strongest reason to retain the domain controller. TAS sibling patching
provides further evidence, subject to the limits above. The module wrapper
installs two binaries (module operator + service operator). Confidence medium:
registration surface established; TAS/LMES/EvalHub reconcile internals
and the kueue job-manager integration not deep-read.

**Upstream relationship**: trustyai-explainability/trustyai-service-operator ★16 (opendatahub-io IS a fork).
EvalHub controller, TAS, LMES (inside the fork; RHAI-specific additions).
The upstream project has a small community and modest divergence cost.
This survey proposes retaining both EvalHub and TAS. EvalHub's Kueue
integration and user-facing CRs are the clearer case for bespoke work.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — TI `red-hat-data-services/trustyai-service-operator@
9e11cdb…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| React to EvalHub CRs | EvalHub controller | reconciliation | **genuine** |
| TAS sibling reconciliation | TAS controller | reconciliation | Provisionally bespoke (repair logic unverified) |
| LMES service | LMES | application-runtime | LLM evaluation |
| MLflow integration | EvalHub controller | rendering-adjacent | CA bundle, token, URI wiring |
| Kueue job management | EvalHub controller | reconciliation | job submission + failure translation |
| Deploy services | module wrapper | rendering | two binaries |

### Evidence gaps and next validation

- TAS sibling-reconciliation internals (what it checks, what it repairs).
- EvalHub kueue job-manager details.
- LMES and NemoGuardrails service behavior.
Performed checks: controller registration surface read from source.

The earlier survey classified divergence cost as low and identified TAS and EvalHub as platform additions.

[December 11 installation evidence](../../inventory/operators/trustyai-module-operator.md)
