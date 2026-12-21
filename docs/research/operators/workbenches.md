---
component: workbenches
title: Workbenches operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# Workbenches operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

Workbenches provides Jupyter notebook environments for data scientists.
Users create notebooks through the dashboard or directly; the platform
runs them as pods with configurable images, sizes, and GPU access. The
module operator deploys the notebook controller stack, including admission
webhooks that enforce resource settings.

## How it works

1. The platform enables the workbenches module; the operator (Helm-chart
   packaged) deploys the notebook controller, its admission webhooks
   (mutating and validating), and the workbench image set.
2. A user creates a Notebook CR (through the dashboard or kubectl). The
   notebook controller reconciles it into a running pod with the
   configured image, resources, and environment.
3. Admission webhooks enforce resource settings per notebook — the
   December 11 review notes "per-Notebook admission webhooks with live user
   authority", claimed to mean the webhooks check the user's permissions
   at admission time. The webhook logic was not deep-read (see evidence
   gaps), so this attribution rests on the inventory note.
4. The operator also manages ImageStreams (platform-specific workbench
   images) and projects the gateway URL and MLflow-enabled state into the
   notebook controller's ConfigMap.

## Why it has an operator

- **The notebook controller** must react to user-created Notebook CRs —
  genuine post-install domain reconciliation with admission webhooks.
- **ImageStream management** — the operator maintains the platform's
  workbench image set, reacting to platform configuration.
- **Gateway/MLflow projection** — the operator receives gateway domain
  and MLflow state and projects them into the notebook controller
  configuration.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| Deploy notebook controller | operator (Helm chart) | chart alone | wrapper is Helm-packaged, but a standalone chart covering the controller operands would be new work |
| React to user Notebooks | notebook controller | none identified | must keep running |
| Admission webhooks | notebook controller | none | live user authority (per inventory; logic not deep-read) |
| ImageStreams | operator | Git-managed | feasible |
| Gateway/MLflow projection | operator | install-time values | feasible |

## Conclusion and open questions

**Verdict: component-specific controller remains.** Upstream notebook-controller (the wrapper is Helm-packaged, chart-able) — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. The notebook
controller is a genuine domain controller over user Notebooks with
admission webhooks claimed to check live user authority (per the module
inventory; webhook logic not read). The module wrapper is
Helm-chart packaged and could retire, but the notebook controller itself
must stay. Confidence medium: controller registration and webhook surface
established; deep reconcile internals and webhook logic not read.

**Upstream relationship**: Notebook controller: kubeflow ecosystem (notebook-controller).
workbenches-operator — NOT a fork; RHAI-only installer.
The upstream notebook-controller stays (part of the Kubeflow ecosystem). The RHAI module wrapper is already Helm-packaged and chart-able with zero divergence cost.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — latest-development sources (WB
`red-hat-data-services/workbenches-operator@b1a81ce…`, observed
2026-12-16; PLATFORM handler from the local frozen set).
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| WB | controller, webhooks, ImageStreams, probes | `internal/controller/workbenches_controller.go` |

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |
| `Workbenches` CRD | cluster; singleton | one module per cluster |
| Notebook CRs | **namespaced, user-created** | the dynamic user surface |
| admission webhooks | MutatingWebhookConfiguration | per-Notebook enforcement |
| ImageStreams | applications namespace | platform image set |

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Deploy notebook controller | module wrapper | rendering | Helm chart |
| React to user Notebooks | notebook controller | reconciliation | **genuine** |
| Admission webhooks | notebook controller | application-runtime | live user authority |
| ImageStreams | module wrapper | rendering | platform image set |
| Gateway/MLflow projection | module wrapper | rendering | plan-time values |

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| React to user Notebooks | genuine | none identified | must remain |
| Webhooks | genuine | none | must remain |
| ImageStreams | rendering | Git | feasible |
| Projections | rendering | install-time values | feasible |

### Lifecycle, security and integration contracts

- Authorization: webhooks check user authority at admission time.
- Deletion/retention: owner references on notebook-controller resources.

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |
| ImageStreams | vanilla images | replace with image references | OCP-specific |
| Routes | Gateway API | preserve semantics | — |

### Namespace version independence and ownership handoff

Singleton module; Notebooks are namespaced and user-created (already
multi-instance at the user level). Helm-chart packaging simplifies
takeover.

### Residual machinery and required changes

Retained: notebook controller + webhooks. Movable: module wrapper →
chart + values (already Helm-packaged).

### Evidence gaps and next validation

- Notebook controller reconcile internals (image selection, GPU handling).
- Webhook logic (what authority is checked, what is enforced).
Performed checks: registration and webhook surface read from source.

The earlier survey described the Kubeflow notebook deployment as a fork or overlay. The workbenches operator itself wraps the controller.

[December 11 installation evidence](../../inventory/operators/workbenches-module-operator.md)
