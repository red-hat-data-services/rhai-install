---
component: aigateway
title: AI Gateway operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# AI Gateway operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

The AI Gateway is the platform's LLM inference gateway: it routes requests
from applications to model serving endpoints with authentication,
rate-limiting, metering, and multi-tenant management. It is one of the
most complex composites in the platform — a singleton module wrapper that
installs **five sub-controllers**, each managing its own user-facing CRs:

- **MaaS controller** — Models-as-a-Service: manages AI tenants
  (`tenants.maas.opendatahub.io`), their API keys, quotas, model
  subscriptions, and auth policies. Users create tenants post-install.
- **Batch-gateway operator** — manages `llmbatchgateways.batch.llm-d.ai`
  for batch LLM inference workloads. Users create batch gateways
  post-install.
- **AI Grid operator** — manages `gridnetworks`, `gridsites`, and
  `inferenceproviders` (all `grid.praxis.fast`) for multi-site inference
  routing across clusters.
- **AI Gateway controller** — the Envoy-based gateway infrastructure with
  AI guardrails (`aiguardrails.aigateway.opendatahub.io`), Gateway API
  HTTPRoutes, Kuadrant AuthPolicies, and Istio integration.
- **Metering service** — usage tracking and reporting.

The module wrapper reconciles a singleton cluster-scoped `AIGateway` CR
and deploys all five sub-controllers from vendored kustomize manifests,
each with its own enablement gate in the CR spec.

## How it works

1. The platform enables the aigateway module; the module operator deploys
   all five sub-controllers from vendored manifests in
   `config/manifests/{maascontroller,batchgateway,aigrid,
   aigatewaycontroller,metering}/`, with per-component image maps and
   enablement gates (`spec.batchGateway`, `spec.modelsAsAService`,
   `spec.aiGrid`, `spec.metering`).
2. An administrator creates a MaaS tenant; the MaaS controller
   provisions API keys, quotas, and auth policies. A data scientist
   creates a batch gateway; the batch-gateway operator derives batch
   inference workloads. A platform operator configures grid networks and
   inference providers for multi-site routing.
3. The AI Gateway controller deploys the Envoy proxy infrastructure with
   Gateway API HTTPRoutes, Kuadrant AuthPolicies for authz, and Istio
   integration for traffic management. AI guardrails watch for content
   safety.
4. The metering service tracks LLM token usage and API call metrics.
5. The module wrapper watches the cluster TLS profile and the MaaS
   Config singleton for status (e.g. `TenantsHealthy`), reconfiguring on
   changes.

## Why it has an operator

Each subcomponent has its own reason:

- **MaaS controller** — reacts to user-created tenant CRs post-install;
  manages API keys, subscriptions, and auth policies per tenant. Genuinely
  dynamic multi-instance domain reconciliation.
- **Batch-gateway operator** — reacts to user-created batch gateway CRs;
  derives batch inference workloads. Multi-instance domain reconciliation.
- **AI Grid operator** — reacts to user-created grid network, site, and
  inference-provider CRs. Multi-instance domain reconciliation.
- **AI Gateway controller** — manages Envoy infrastructure, HTTPRoutes,
  AuthPolicies, and Istio resources. Reacts to guardrail CRs and gateway
  configuration.
- **Metering** — usage tracking service (application-runtime).
- **Module wrapper** — installs all of the above; watches TLS profile and
  MaaS status; performs selector/PodMonitor migrations on upgrades.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to tenants | MaaS controller | none identified | must keep running |
| React to batch gateways | batch-gateway operator | Argo CD Application per CR (proposed) | replaceable only if reconcile is pure rendering — internals not deep-read |
| React to grid CRs | AI Grid operator | none identified | must keep running |
| Envoy/AuthPolicy infra | AI Gateway controller | none identified | must keep running |
| Guardrails | AI Gateway controller | none identified | must keep running |
| Metering | metering service | stays as-is | application |
| Deploy sub-controllers | module wrapper | chart + installer | feasible |
| TLS profile reaction | module wrapper | install-time value | weaker |

## Conclusion and open questions

**Verdict: component-specific controller remains.** This is a composite
where the singleton module wrapper is chart-able, but the five
sub-controllers it installs all manage user-facing multi-instance CRs
(tenants, batch gateways, grid networks, guardrails) across 38+ API
groups including Istio, Kuadrant, and Gateway API integration. None of
these is a simple template-renderer — they do domain derivation over
tenant management, batch workload orchestration, and multi-site routing.
Confidence medium: the RBAC surface and manifest structure are
established; each sub-controller's reconcile internals need deeper reads.

**Upstream relationship**: None.
ai-gateway-operator ★14 — all 5 subcomponents are RHAI-only.
RHAI-only with zero divergence cost. MaaS, Grid, and gateway controllers do domain work and stay. The batch-gateway operator looks like a Deployment wrapper — Argo CD (one Application per CR) is the candidate replacement, but its reconcile internals were not deep-read, so that is a proposal, not an established replacement.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — AG `red-hat-data-services/ai-gateway-operator@
6f84bd0…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| AG | module wrapper, sub-controller RBAC, manifest dirs | `internal/controller/aigateway/`, `api/components/v1alpha1/`, `config/manifests/` |

Subcomponents with cardinality:

| Subcomponent | CRs managed | Cardinality | Trigger |
| --- | --- | --- | --- |
| MaaS controller | `tenants`, `aitenants`, `configs`, `externalmodels`, `maasauthpolicies`, `maasmodelrefs`, `maassubscriptions`, `maastenantconfigs` | **multi-instance, user-created** | runtime CR-watching |
| Batch-gateway operator | `llmbatchgateways.batch.llm-d.ai` | **multi-instance, user-created** | runtime CR-watching |
| AI Grid operator | `gridnetworks`, `gridsites`, `inferenceproviders`, `agenttoolproviders` (all `grid.praxis.fast`) | **multi-instance, user-created** | runtime CR-watching |
| AI Gateway controller | `aiguardrails.aigateway.opendatahub.io` + Envoy/Kuadrant/Istio infra | multi-instance | runtime CR-watching |
| Metering service | (no CRs; usage tracking) | n/a | application |
| Module wrapper | singleton `AIGateway` CR (cluster-scoped) | **singleton** | plan-time installer |

### Current deployment and scope

The module wrapper deploys five sub-controller bundles from
`config/manifests/`. RBAC spans 38+ API groups including:
`maas.opendatahub.io`, `batch.llm-d.ai`, `grid.praxis.fast`,
`aigateway.opendatahub.io`, `llm-d.ai`, `serving.kserve.io` (reads),
`extensions.istio.io`, `networking.istio.io`, `telemetry.istio.io`,
`kuadrant.io`, `operator.authorino.kuadrant.io`,
`gateway.networking.k8s.io`, `cert-manager.io`, `oauth.openshift.io`,
`inference.opendatahub.io`, and more.

The AIGateway CR spec gates each sub-component:
`spec.batchGateway`, `spec.modelsAsAService`, `spec.aiGrid`,
`spec.metering`.

### Component interactions and lifecycle ordering

| From → to | What is exchanged | Why it matters |
| --- | --- | --- |
| module wrapper → sub-controllers | vendored manifests + image maps | per-component enablement |
| MaaS controller → tenants | API keys, quotas, auth policies | multi-tenant management |
| batch-gateway operator → workloads | batch LLM inference derivation | per-user-request |
| AI Grid operator → grid infra | multi-site routing, networks | per-user config |
| AI Gateway controller → Envoy/Kuadrant/Istio | HTTPRoutes, AuthPolicies, filters | gateway infrastructure |
| module wrapper → MaaS Config | status (TenantsHealthy) | readiness aggregation |
| module wrapper → APIServer | TLS profile | reconfiguration on change |

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| React to tenants | MaaS controller | reconciliation | **genuine** — API keys, quotas, policies |
| React to batch gateways | batch-gateway operator | reconciliation | **genuine** — batch workload derivation |
| React to grid CRs | AI Grid operator | reconciliation | **genuine** — multi-site routing |
| Guardrails + Envoy infra | AI Gateway controller | reconciliation | **genuine** — gateway infrastructure |
| Metering | metering service | application-runtime | usage tracking |
| Deploy sub-controllers | module wrapper | rendering | vendored manifests |
| TLS profile reaction | module wrapper | reconciliation | watches APIServer |
| Upgrade migrations | module wrapper | lifecycle-procedure | selector + PodMonitor |
| MaaS status watch | module wrapper | reconciliation | TenantsHealthy aggregation |

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| Tenant management | genuine (multi-instance user CRs) | none identified | must remain |
| Batch gateway reconciliation | genuine (multi-instance user CRs) | Argo CD Application per CR (proposed) | candidate; reconcile internals not deep-read |
| Grid reconciliation | genuine (multi-instance user CRs) | none identified | must remain |
| Envoy/guardrails management | genuine (gateway infrastructure) | none identified | must remain |
| Deploy sub-controllers | install-time | chart + installer | feasible |
| TLS reaction | genuine (cluster state) | install-time flag | weaker |

### Lifecycle, security and integration contracts

- TLS: module wrapper watches APIServer TLS profile; cert-manager
  integration for serving certificates.
- Authorization: MaaS controller manages auth policies; Kuadrant
  AuthPolicy integration; OAuth integration for gateway auth.
- Istio: EnvoyFilter, telemetry, and networking resources deployed by
  the AI Gateway controller.
- Status: module wrapper aggregates MaaS status (TenantsHealthy) into
  the AIGateway CR.

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |
| Routes | Gateway API HTTPRoute | already used | — |
| OAuth | OIDC/other | replace OAuth-specific integration | — |
| Istio | any Istio implementation | already parameterized | — |
| Kuadrant | Kuadrant on vanilla | required dependency | — |
| cert-manager | cert-manager on both | already parameterized | — |

### Namespace version independence and ownership handoff

One module per cluster (singleton wrapper CR). Sub-controller CRs
(tenants, batch gateways, grid resources) are namespaced and
multi-instance by design. The wrapper is chart-able but the
sub-controllers are not.

### Residual machinery and required changes

Retained: all five sub-controllers. Movable: the module wrapper →
chart + installer stages (feasible but not the constraint).

### Evidence gaps and next validation

- MaaS controller reconcile internals (tenant lifecycle, API key
  management, subscription handling).
- Batch-gateway operator internals (workload derivation from
  llmbatchgateways).
- AI Grid operator internals (multi-site routing logic).
- AI Gateway controller internals (Envoy configuration, AuthPolicy
  generation, guardrail enforcement).
- Metering service implementation.
- Kuadrant/Istio integration details.

Performed checks: RBAC surface and manifest structure read from source;
sub-component CR types identified from RBAC markers and API types.

The survey counted five parts, including metering and the Envoy/Kuadrant/Istio integration. The controllers managed user resources across more than 38 API groups.

[December 11 installation evidence](../../inventory/operators/ai-gateway-module-operator.md)
