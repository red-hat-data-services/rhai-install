---
title: Architecture Decision Records
status: draft
date: 2026-12-21
role: adr index
---

# Architecture decision records

Each record proposes one decision for review. All records remain drafts until ratified.

## Which decision applies?

Start with [Product composition and release metadata](../architecture/product-composition-and-release-metadata.md) for the four records, the release rules and worked examples. Follow the decision for the question you are implementing.

| Question | Decision |
| --- | --- |
| What does a product version pin, and which runtime choices can change? | [0009 · Product composition](0009-product-composition-and-release-model.md) |
| How do signed release rules make a platform or patch available? | [0006 · Promotion](0006-independent-variant-promotion.md) |
| Which deployments and integrations does an installation own? | [0004 · Installation scope and ownership](0004-product-scoped-installation.md) |
| How does the installer apply, verify and recover a change? | [0003 · Orchestration and journal](0003-helm-orchestration-and-journal.md) |
| What can change during an OLM management conversion? | [0005 · Conversion and return](0005-same-minor-olm-helm-conversion.md) |
| How do components obtain TLS certificates and distribute CA trust? | [0010 · Certificates and trust](0010-standardize-certificate-management.md) |

Start with fixed pins. A new predictor version is a [component in a runtime role](0009-product-composition-and-release-model.md#runtime-selection). Changing its product default requires a new product release. The publisher can add a qualified platform for the same pins in a new signed snapshot. The [pilot](../pilot-proposal.md#when-to-extend-the-release-model) defers optional runtime offers and installer-managed sharing across products. Their examples describe how to evaluate those extensions.

## Scope of future decisions

The [approval and recovery contract](../cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation) proposes when a run can start, pause or commit. Validate those boundaries in the [pilot](../pilot-proposal.md) before recording a durable cross-interface decision.

The [earlier 3.7 hybrid proposal](../architecture/rhoai-3.7-hybrid-management-decision.md) is historical. [ADR 0004](0004-product-scoped-installation.md#treat-migration-as-a-product-transition) leaves any temporary migration bridge to a separate release decision.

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
| [0004](0004-product-scoped-installation.md) | Define scope and ownership for product installations | Proposed | 2026-12-15 |
| [0005](0005-same-minor-olm-helm-conversion.md) | Separate OLM-to-Helm conversion from product upgrades | Proposed | 2026-12-16 |
| [0009](0009-product-composition-and-release-model.md) | Compose products from versioned features and components | Proposed | 2026-12-19 |
| [0010](0010-standardize-certificate-management.md) | Standardize component certificates and trust on cert-manager | Proposed | 2026-12-18 |
