---
component: model-registry
title: Model Registry (AIHub) operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: chart-with-lifecycle-automation
confidence: medium
evidence_basis: source-only
---

# Model Registry (AIHub) operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

The Model Registry catalogs trained models so they can be discovered,
versioned, and deployed. The AIHub module operator deploys and manages
model-registry instances; a Catalog resource defines a registry instance
with its own database and service endpoint.

## How it works

1. The platform enables the aihub module; the operator deploys the
   model-registry service (gRPC + REST) plus its PostgreSQL storage.
2. A user or administrator creates a Catalog CR; the catalog controller
   reconciles it into a running model-registry instance with its
   database, service, RBAC, and TLS certificates.
3. The operator also watches the cluster's APIServer TLS profile and
   re-renders certificates when it changes.
4. The AIHub module controller manages the singleton module CR with
   per-component releases, requeues for dependencies, and RBAC for
   multi-instance registry access.

## Why it has an operator

- **React to Catalog CRs** — users create registry instances post-install;
  the catalog controller derives the full stack per instance.
- **TLS profile reaction** — certificates must track the cluster's TLS
  profile.
- **Dependency management** — the AIHub controller waits for cert-manager
  and other dependencies with periodic requeues.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to Catalog CRs | catalog controller | Argo CD Application per instance (Catalog CR removed) | feasible (proposal) |
| TLS profile reaction | catalog controller | install-time values | cluster can change |
| Deploy module | AIHub wrapper | chart + installer | no operand chart |

## Conclusion and open questions

**Verdict: chart + lifecycle automation.** Static configs are Argo CD-managed; no shared companion needed. The controller is doing template rendering (params to model-registry + PostgreSQL per CR) — the same pattern as MLflow. In the target model the Catalog CR disappears: each registry instance gets one Argo CD Application created by the CLI, so no per-CR controller is needed — no shared CR-to-Helm companion is proposed. Health checks become CLI validation or Kubernetes probes; discovery becomes explicit config. Catalog CRs are the
user-facing multi-instance surface; moving instance creation to the
per-namespace CLI/Argo CD path changes that workflow, which is an open
product question. The catalog controller derives full
registry stacks per CR and reacts to TLS changes. Confidence medium:
registration surface established; catalog reconcile internals and
activation protocol not deep-read.

**Upstream relationship**: Model Registry service: kubeflow/hub ★190 (the service, not the operator).
model-registry-operator — NOT a fork; RHAI-only Catalog controller.
The Catalog controller is RHAI-only (zero divergence cost). The model-registry service it deploys is upstream but is a service, not a controller. The Catalog controller is a Deployment wrapper — replaceable.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — MR `red-hat-data-services/model-registry-operator@
2ef8daf…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: chart-with-lifecycle-
automation; Confidence: medium.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| MR | aihub + catalog controller registration | `internal/controller/{aihub,catalog}_controller.go` |

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |
| `AIHub` CRD | cluster; singleton | module wrapper |
| `Catalog` CRD | **namespaced, user-created** | multi-instance registry |
| model-registry service | per-Catalog | gRPC + REST |
| PostgreSQL | per-Catalog | user-provided or operator-managed |

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Module wrapper | AIHub controller | rendering + reconciliation | singleton, releases, deps |
| React to Catalog CRs | catalog controller | reconciliation | **genuine** |
| TLS profile reaction | catalog controller | reconciliation | re-renders certificates |
| Activation protocol | catalog controller | lifecycle-procedure | catalog activation handshake |

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| React to Catalogs | dissolves (Catalog CR removed; admin-created, static config) | Argo CD Application per instance | feasible |
| TLS reaction | genuine | install-time flag | weaker |

### Evidence gaps and next validation

- Catalog reconcile internals; activation protocol details.
- AIHub controller's dependency gating and RBAC.
Performed checks: registration surface read from source.
