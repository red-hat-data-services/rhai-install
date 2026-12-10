# Red Hat AI Install

Red Hat AI Install is the home for work on installation, upgrade, and migration experiences across Red Hat AI products.

## Project status

This project is in its early architecture and prototyping stages. The current proposal uses a shared Go installer core with CLI and TUI adapters; implementation details remain subject to validation through the pilot.

All documents in this repository are **drafts appearing in this pull request for broader review**. Decision records describe the current proposed direction, not accepted architecture. Start with the [shared glossary](docs/glossary.md), then use the review path below.

## Recommended review path

### Core design

1. [Installer architecture](docs/architecture/installer-architecture.md) — integrated system design and important open questions.
2. [RHOAI 3.7 hybrid management](docs/architecture/rhoai-3.7-hybrid-management-decision.md) — proposed first transition release and OLM boundary.
3. [Independent variant promotion](docs/architecture/independent-variant-promotion-decision.md) — parent, variant, and promotion model for CPU and accelerator availability.
4. [Modular-operator component migration](docs/architecture/modular-operator-component-migration.md) — component engineering and live customer handoff.

### Data architecture

5. [Installer data overview](docs/data-architecture/installer-data-overview.md) — data families, existing-versus-new origin, producers, ownership boundaries, and evidence.
6. [Installer data format selection](docs/data-architecture/installer-data-format-selection.md) — proposed open-format choices separated from artifact origin and current availability.
7. [Installer data storage design](docs/data-architecture/installer-data-storage-design.md) — cluster control records, external artifacts, durability, retention, and recovery.
8. [Illustrative KServe data artifacts](docs/data-architecture/examples/kserve/README.md) — non-normative, end-to-end fixtures for release, runtime, cluster, and GitOps data.

### User-visible behavior

5. [CLI interface](docs/cli/cli-interface.md) — command reference, with a [quickstart](docs/cli/cli-walkthrough.md#quickstart) and an [automation and recovery contract](docs/cli/cli-automation-and-recovery.md).
6. [TUI proposal](docs/cli/cli-tui.md) — proposed interactive adapter over the same core.
7. [CLI walkthrough](docs/cli/cli-walkthrough.md) — illustrative, non-normative lifecycle rehearsals.

### Delivery and validation

12. [Helm transition pilot](docs/pilot-proposal.md) — proposed validation scope and evidence.
13. [Forge transition practices](docs/forge-practices-for-helm-transition.md) — supporting precedent and gap analysis.

### Implementation decision

14. [CLI implementation language](docs/architecture/cli-implementation-language-decision.md) — proposed Go, Cobra, and Bubble Tea choice.

## Document roles

- The installer architecture is the integration point for the overall proposal.
- The automation contract covers GitOps ownership, stage progression, and recovery through Argo CD.
- Proposed decision records preserve the current choice, alternatives, rationale, consequences, and reconsideration conditions while review remains open.
- The data overview inventories information, authority, and existing-versus-new origin; the format selection proposes representations; the storage design defines physical placement and durability boundaries. The KServe fixtures are illustrative and non-normative tests of those proposals.
- The CLI and TUI documents define proposed user-visible contracts.
- The migration design expands the component and customer-handoff model.
- The walkthrough, including its quickstart, is illustrative and non-normative. Its commands, values, and output do not override the architecture or interface proposals.
- The pilot proposes validation scope and evidence; Forge material is supporting analysis.

Because every document is a draft, reviewers should report conflicts rather than infer final precedence. Until a conflict is resolved, illustrative walkthroughs and fixtures never override an explicit architecture or interface statement.

## Current scope

Use this repository to:

- Report installation, upgrade, and migration use cases or problems.
- Discuss requirements and proposed behavior.
- Capture architectural proposals, decisions, and design notes.
- Coordinate work that may later become part of a CLI or UI.

## Contributing

Start with a GitHub issue before proposing a substantial change. Describe the use case, expected outcome, and any constraints that should influence the design.

Contribution guidelines and development instructions will be added as the project takes shape.

## License

This project is licensed under the [Apache License 2.0](LICENSE).
