---
title: Architecture Decision Records
status: draft
date: 2026-12-15
role: adr index
---

# Architecture decision records

This directory holds the repository's numbered architecture decision records. An ADR records one decision — its context, the options considered, the choice, and its consequences — in a short, self-contained document. It does not replace the architecture proposals; it references them and records which end state the review is asked to accept. Every ADR starts as `proposed`, and like all documents in this repository it is a draft under broader review until ratified.

## Index

| ADR | Title | Status | Date |
| --- | --- | --- | --- |
| [0001](0001-migration-options.md) | Install components directly with bounded runtime companions | Withdrawn | 2026-12-15 |
| [0002](0002-poc-monorepo.md) | Use this repository as the installer POC monorepo | Proposed | 2026-12-15 |
| [0003](0003-helm-orchestration-and-journal.md) | Orchestrate component chart deployments and derive live status | Proposed | 2026-12-15 |
| [0004](0004-product-scoped-installation.md) | Compose products from independently scoped lifecycle units | Proposed | 2026-12-15 |

## Related proposals

Two design documents also record proposed decisions. They have no ADR number yet.

- [CLI implementation language](../architecture/cli-implementation-language-decision.md) compares Go and Rust for the shared installer core, CLI and TUI.
- [Independent variant promotion](../architecture/independent-variant-promotion-decision.md) explains how to qualify new architecture and accelerator variants without changing the signed parent release.

The [earlier 3.7 hybrid proposal](../architecture/rhoai-3.7-hybrid-management-decision.md) is historical. [ADR 0004](0004-product-scoped-installation.md#deferred-decisions) leaves any temporary migration bridge to a separate release decision.
