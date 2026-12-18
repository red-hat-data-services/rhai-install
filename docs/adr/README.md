---
title: Architecture Decision Records
status: draft
date: 2026-12-17
role: adr index
---

# Architecture decision records

Each record proposes one decision for review. All records remain drafts until ratified. [ADR 0004](0004-product-scoped-installation.md) defines immutable product bindings and [ADR 0006](0006-independent-variant-promotion.md) defines how signed snapshots publish qualified platforms and runtime offers. [ADR 0005](0005-same-minor-olm-helm-conversion.md) separates same-minor management conversion from product upgrades and describes a qualified return to OLM. [ADR 0009](0009-standardize-certificate-management.md) standardizes component-managed certificates and trust on cert-manager and trust-manager.

## Scope of future decisions

The [approval and recovery contract](../cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation) proposes when a run can start, pause or commit. Validate those boundaries in the [pilot](../pilot-proposal.md) before recording a durable cross-interface decision.

The [earlier 3.7 hybrid proposal](../architecture/rhoai-3.7-hybrid-management-decision.md) is historical. [ADR 0004](0004-product-scoped-installation.md#deferred-decisions) leaves any temporary migration bridge to a separate release decision.

## Index

### Repository, tooling and releases

| ADR | Title | Status | Date |
| --- | --- | --- | --- |
| [0002](0002-poc-monorepo.md) | Use this repository as the installer POC monorepo | Proposed | 2026-12-15 |
| [0006](0006-independent-variant-promotion.md) | Promote architecture and accelerator variants independently | Proposed | 2026-12-16 |
| [0007](0007-cli-implementation-language.md) | Use Go for the installer core, CLI and TUI | Proposed | 2026-12-16 |
| [0008](0008-monorepo-layout.md) | Organize the installer monorepo by ownership | Proposed | 2026-12-17 |

### Installation and migration

| ADR | Title | Status | Date |
| --- | --- | --- | --- |
| [0001](0001-migration-options.md) | Install components directly with bounded runtime companions | Withdrawn | 2026-12-15 |
| [0003](0003-helm-orchestration-and-journal.md) | Orchestrate component chart deployments and derive live status | Proposed | 2026-12-15 |
| [0004](0004-product-scoped-installation.md) | Compose products from independently scoped lifecycle units | Proposed | 2026-12-15 |
| [0005](0005-same-minor-olm-helm-conversion.md) | Separate OLM-to-Helm conversion from product upgrades | Proposed | 2026-12-16 |
| [0009](0009-standardize-certificate-management.md) | Standardize component certificates and trust on cert-manager | Proposed | 2026-12-18 |
