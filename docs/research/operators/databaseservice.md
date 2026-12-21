---
component: databaseservice
title: Database Service operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# Database Service operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only.

## What this component does

The Database Service provides managed PostgreSQL databases for platform
components. It manages the full database engine lifecycle: provisioning,
credential rotation, backup, TLS, and claim-based access control with a
tenant firewall. Users (or services) create DatabaseClaim resources to
request a database; the operator provisions and manages it.

## How it works

1. The platform enables the databaseservice module; the operator deploys.
2. A DatabaseProvider CR defines a database provider (internal
   PostgreSQL, external, etc.). DatabaseClaim CRs reference a provider
   and request a database.
3. The operator reconciles: provisions the database engine, rotates
   credentials, manages TLS, enforces the claim-adaptive tenant firewall,
   and handles SchemaClaims for database schema management.
4. Continuous duties include engine health, credential rotation, and
   claim firewall adaptation.

## Why it has an operator

- **React to DatabaseClaims** — claims are created post-install by
  services or users; the operator provisions databases per claim.
- **Engine lifecycle** — provisioning, upgrade, backup, health of
  PostgreSQL instances is genuinely continuous.
- **Credential rotation** — database credentials rotate; the operator
  updates both the engine and the consuming services' secrets.
- **Claim-adaptive tenant firewall** — the firewall rules change as
  claims are created/deleted; a genuinely bespoke continuous duty.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to DatabaseClaims | operator | none identified | must keep running |
| Engine lifecycle | operator | none identified | must keep running |
| Credential rotation | operator | none identified | must keep running |
| Tenant firewall | operator | none identified | genuinely bespoke |

## Conclusion and open questions

**Verdict: component-specific controller remains.** Stateful engine lifecycle, credential rotation, tenant firewall — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. The database engine
lifecycle, claim-driven provisioning, credential rotation, and the
claim-adaptive tenant firewall are all genuinely continuous domain
duties. This is a platform service by nature — the December 11 review's
`controller-stays` verdict is confirmed. Confidence medium: registration
surface established; engine internals (CloudNativePG integration,
rotation mechanics, firewall rules) not deep-read.

**Upstream relationship**: opendatahub-io/opendatahub-db-operator ★1 (essentially RHAI-only).
rhai-db-operator — fork of a ★1-star repo; effectively RHAI-only.
Effectively RHAI-only (upstream has 1 star). Stateful engine lifecycle, credential rotation, and tenant firewall are genuinely complex — the controller stays with zero meaningful divergence cost.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — DB `red-hat-data-services/rhai-db-operator@
0405063…`, observed 2026-12-16.
Chart-only today: not-equivalent; Replacement: component-controller-
remains; Confidence: medium.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| React to DatabaseClaims | operator | reconciliation | **genuine** |
| React to DatabaseProviders | operator | reconciliation | **genuine** |
| Engine lifecycle | operator | reconciliation | **genuine** (provisioning, upgrade, health) |
| Credential rotation | operator | reconciliation | **genuine** |
| Tenant firewall | operator | reconciliation | **genuine** (claim-adaptive) |
| React to SchemaClaims | operator | reconciliation | **genuine** |

### Evidence gaps and next validation

- Engine internals (CloudNativePG or native PostgreSQL management).
- Credential rotation mechanics and secret distribution.
- Tenant firewall rule generation and adaptation.
Performed checks: controller registration surface read from source.

The survey characterized the downstream rhai-db-operator fork of opendatahub-io/opendatahub-db-operator as effectively platform-specific with negligible divergence cost.

[December 11 installation evidence](../../inventory/operators/database-service-module-operator.md)
