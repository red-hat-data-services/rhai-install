---
component: model-registry
title: Model Registry (AIHub) operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: undetermined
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
- **Failed-activation containment** — the controller computes activation
  state from image resolution and its operator-owned init validator (the
  stock catalog process has no activation protocol of its own); when
  activation fails it sets `ActivationBlocked`, and the Deployment
  template renders zero replicas, so a registry whose images failed to
  import never runs.
- **Dependency management** — the AIHub controller waits for cert-manager
  and other dependencies with periodic requeues.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to Catalog CRs | catalog controller | Argo CD Application per instance (Catalog CR removed) | feasible (proposal) |
| TLS profile reaction | catalog controller | cert-manager re-issuer / Argo CD ConfigMap tracking (proposed) | open |
| Failed-activation containment | catalog controller | CLI post-install gate / init-container preflight (proposed) | open |
| Deploy module | AIHub wrapper | chart + installer | no operand chart |

## Conclusion and open questions

**Verdict: undetermined.** The rendering side is chart-able: the controller does template rendering (params to model-registry + PostgreSQL per CR), and in the target model the Catalog CR disappears — each registry instance gets one Argo CD Application created by the CLI, so no per-CR renderer is needed (no shared CR-to-Helm companion is proposed). But two duties have no established replacement, so the formal verdict stays undetermined with chart + lifecycle automation as the proposed target:

- **Failed-activation containment** — the controller computes activation
  state from image resolution and its operator-owned init validator (the
  stock catalog process has no activation protocol), and on failure sets
  `ActivationBlocked`, rendering the Deployment with zero replicas
  (`catalog_activation_protocol.go:73`, `catalog-deployment.yaml.tmpl:15`).
  A chart alone renders one replica for every selection, including one
  whose images failed to import. A CLI post-install gate or
  init-container preflight is the candidate — unverified.
- **TLS profile reaction** — the controller re-renders certificates when
  the cluster APIServer TLS profile changes; cert-manager does not watch
  that profile. An Argo CD ConfigMap-tracking mechanism is the
  candidate — unverified.

Health checks become CLI validation or Kubernetes probes; discovery
becomes explicit config. Catalog CRs are the
user-facing multi-instance surface; moving instance creation to the
per-namespace CLI/Argo CD path changes that workflow, which is an open
product question. Confidence medium:
registration surface established; activation containment verified at
the template level, catalog reconcile internals not deep-read.

**Upstream relationship**: Model Registry service: kubeflow/hub ★190 (the service, not the operator).
model-registry-operator — NOT a fork; RHAI-only Catalog controller.
The Catalog controller is RHAI-only (zero divergence cost). The model-registry service it deploys is upstream but is a service, not a controller. The Catalog controller's rendering is a Deployment wrapper — replaceable; its activation containment and TLS reaction are the unresolved duties that keep the verdict undetermined.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — MR `red-hat-data-services/model-registry-operator@
2ef8daf…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: undetermined;
Confidence: medium.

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
| Activation containment | catalog controller | lifecycle-procedure | computes activation state from image resolution + operator-owned init validator; `Failed` ⇒ Deployment renders 0 replicas |

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| React to Catalogs | dissolves (Catalog CR removed; admin-created, static config) | Argo CD Application per instance | feasible |
| TLS reaction | genuine (cluster-state reaction) | cert-manager re-issuer or Argo CD ConfigMap tracking (proposed) | open |
| Failed-activation containment | genuine (runtime image-resolution gate) | CLI post-install gate or init-container preflight (proposed) | open |

### Evidence gaps and next validation

- Catalog reconcile internals; activation protocol details.
- AIHub controller's dependency gating and RBAC.
Performed checks: registration surface read from source.

[December 11 installation evidence](../../inventory/operators/aihub-module-operator.md)
