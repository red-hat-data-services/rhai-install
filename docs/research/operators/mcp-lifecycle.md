---
component: mcp-lifecycle
title: MCP Lifecycle operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# MCP Lifecycle operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

The MCP Lifecycle module manages Model Context Protocol servers. The
module operator deploys an MCP lifecycle controller that reconciles
MCP server resources, manages storage-version migrations, and handles
TLS configuration with transient fallback requeues.

## How it works

1. The platform enables the mcplifecycleoperator module; the operator
   deploys the MCP lifecycle controller.
2. The controller reconciles MCP server resources (deployed via
   manifestival), manages storage-version migrations during upgrades,
   and handles TLS with a transient-fallback mechanism that requeues.
3. It watches MCPGatewayExtensions (dynamic watch registered once).

## Why it has an operator

- **MCP server reconciliation** — MCP server resources are managed
  post-install with deploy/cleanup logic.
- **Storage-version migration** — upgrade-time data migration that
  needs cluster access and ordered execution.
- **TLS management** — transient fallback with requeue-based retry;
  a genuinely continuous concern.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| MCP server reconciliation | controller | none identified | must keep running |
| Storage migration | controller | installer stages | proposal |
| TLS management | controller | install-time values | weaker; transient fallback needed |

## Conclusion and open questions

**Verdict: chart + shared runtime (proposed).** The controller is doing manifest rendering; storage migration is a CLI stage — the same pattern as MLflow. The "react to new user CRs" trigger needs a controller, but it could be a generic CR-to-Helm mechanism (a shared runtime companion) rather than a bespoke one. Health checks become CLI validation or Kubernetes probes; discovery becomes explicit config. MCP server
reconciliation and TLS management with transient fallback are ongoing
duties. Confidence medium: registration surface established; MCP server
reconcile internals and the storage-version migration mechanism not
deep-read.

**Upstream relationship**: None.
mcp-lifecycle-module-operator ★0 — RHAI-only.
RHAI-only with zero divergence cost. The MCP lifecycle controller manages multi-instance mcpservers; whether it is a Deployment wrapper or does genuine work needs deeper analysis.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — MCP `red-hat-data-services/mcp-lifecycle-module-operator@
b337911…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| MCP server reconciliation | controller | reconciliation | **genuine** |
| Storage-version migration | controller | lifecycle-procedure | upgrade-time |
| TLS management | controller | reconciliation | transient fallback |
| MCPGatewayExtension watch | controller | reconciliation | dynamic watch |

### Evidence gaps and next validation

- MCP server resource types and their lifecycle.
- Storage-version migration mechanics.
- TLS transient-fallback behavior.
Performed checks: controller registration surface read from source.
