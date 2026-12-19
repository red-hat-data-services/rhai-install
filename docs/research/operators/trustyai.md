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
3. TAS reconciles sibling deployments on a 30-second periodic requeue
   (the "sibling-deployment reconciliation" the December 11 review
   flagged as genuinely bespoke).
4. LMES provides LLM evaluation as a service.

## Why it has an operator

- **React to user EvalHub CRs** — users create evaluation instances
  post-install; the controller derives the full evaluation stack.
- **TAS sibling reconciliation** — TAS reconciles sibling deployments on a
  30-second periodic requeue (per the December 11 review). What it checks
  and repairs was not deep-read; if it only re-applies static
  configuration, the bespoke classification weakens.
- **MLflow integration** — the EvalHub controller wires MLflow tracking
   (URI, CA bundle, token) into evaluation pods.
- **Kueue integration** — evaluation jobs are submitted through kueue
  with failure translation.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to EvalHub CRs | EvalHub controller | none identified | must keep running |
| TAS sibling reconciliation | TAS controller | none identified | claimed 30s requeue; internals not deep-read |
| MLflow wiring | EvalHub controller | explicit config | feasible alternative |
| Kueue job management | EvalHub controller | none identified | must keep running |
| Deploy services | module wrapper | chart + installer | multi-binary |

## Conclusion and open questions

**Verdict: component-specific controller remains.** EvalHub controller with kueue integration + TAS reconciliation (the wrapper is chart-able) — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. EvalHub is a user-
facing dynamic surface; TAS carries a claimed 30-second
sibling-deployment reconciliation (per the December 11 review; internals
not deep-read — the EvalHub user-CR reconciliation is the firmer ground
for retention). The module wrapper installs two
binaries (module operator + service operator). Confidence medium:
registration surface established; TAS/LMES/EvalHub reconcile internals
and the kueue job-manager integration not deep-read.

**Upstream relationship**: trustyai-explainability/trustyai-service-operator ★16 (opendatahub-io IS a fork).
EvalHub controller, TAS, LMES (inside the fork; RHAI-specific additions).
The upstream trustyai-service-operator (★16) is a small community — modest divergence cost. EvalHub does genuinely bespoke work (kueue integration, user-facing CRs); TAS carries a claimed 30s sibling reconciliation (internals not deep-read). Both stay regardless.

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
| TAS sibling reconciliation | TAS controller | reconciliation | **genuine** (claimed 30s requeue; internals not deep-read) |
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
