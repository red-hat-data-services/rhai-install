# Red Hat AI Install

Red Hat AI Install is the home for work on installation, upgrade, and migration experiences across Red Hat AI products. Per [ADR 0002](docs/adr/0002-poc-monorepo.md), it is also the monorepo for the installer proof of concept (POC): the `rhai` CLI and its shared installer core, the Helm chart sources the installer project maintains, and the actual feature-bundle content. Component application code stays in its own repositories.

## Project status

This project is in its early architecture and prototyping stages. The current proposal uses a shared Go installer core with CLI and TUI adapters; implementation details remain subject to validation through the pilot.

All documents in this repository are **drafts under broader review**. Decision records describe the current proposed direction, not accepted architecture. Start with the [shared glossary](docs/glossary.md), then use the review path below.

## Run the CLI and TUI mock

Run `go -C cmd/rhai run .` from a terminal with Go 1.26 or later. The [mock walkthrough](cmd/rhai/README.md) covers local installation, saved plans, provider decisions, and recovery. All actions use local fixtures.

## Recommended review path

### Core design

1. [Installer architecture](docs/architecture/installer-architecture.md) — integrated system design and important open questions.
2. [Feature bundles and product composition](docs/architecture/feature-bundles-and-product-composition.md) — proposed customer feature bundles, component and dependency resolution, chart boundaries, and cross-product composition.
3. [RHOAI 3.7 hybrid management](docs/architecture/rhoai-3.7-hybrid-management-decision.md) — the supported transition profile: component groups migrate release by release behind one product interface. The migration-options draft proposes superseding its end state only, subject to working-group ratification; its transition mechanics remain the path to any chosen option.
4. [Operator migration options](docs/architecture/operator-migration-options.md) — proposed removal of the OLM installation path, the platform operator, DSC, and DSCI, with an honest assessment of what removing module operators loses and three installation/runtime options: retained module operators, direct individual components, and direct components with a runtime companion controller.
5. [Module operator inventory](docs/architecture/module-operator-inventory.md) — source-derived per-module analysis supporting the migration options: platform data consumed, installation logic, dependencies, duty classification, and replaceability verdicts, with its [machine-readable repository map](docs/architecture/module-operator-repos.yaml).
6. [Independent variant promotion](docs/architecture/independent-variant-promotion-decision.md) — parent, variant, and promotion model for CPU and accelerator availability.
7. [Modular-operator component migration](docs/architecture/modular-operator-component-migration.md) — component engineering and live customer handoff.

### User-visible behavior

8. [CLI interface](docs/cli/cli-interface.md) — command reference, with a [quickstart](docs/cli/cli-walkthrough.md#quickstart) and an [automation and recovery contract](docs/cli/cli-automation-and-recovery.md).
9. [TUI proposal](docs/cli/cli-tui.md) — proposed interactive adapter over the same core.
10. [CLI walkthrough](docs/cli/cli-walkthrough.md) — illustrative, non-normative lifecycle rehearsals.

### Delivery and validation

11. [Helm transition pilot](docs/pilot-proposal.md) — proposed validation scope and evidence.
12. [Feature bundle implementation guide](docs/feature-bundle-implementation-guide.md) — source map, schema and resolver guidance, reuse opportunities, and proposed work breakdown.
13. [Forge transition practices](docs/forge-practices-for-helm-transition.md) — supporting precedent and gap analysis.

### Implementation decision

14. [CLI implementation language](docs/architecture/cli-implementation-language-decision.md) — proposed Go, Cobra, and Bubble Tea choice.

### Component dependencies

15. [Component dependencies](docs/inventory/dependencies.md) — operator prerequisites and consumed external APIs per component, as research input for a future installer.

### Decision records

16. [Architecture decision records](docs/adr/README.md) — numbered decision records; ADR 0001 proposes installing the individual components directly through Helm with bounded runtime companions, ADR 0002 proposes using this repository as the monorepo for the installer POC — the CLI, the project-maintained Helm charts, and the feature-bundle content — and ADR 0003 proposes the installation machinery those charts run through: one orchestrated Helm release per component, dependency-ordered by the CLI, with current status derived from the live cluster instead of the run journal and no `FeatureBundle` custom resource.

## Document roles

- The installer architecture is the integration point for the overall proposal.
- The feature bundle and product composition proposal defines customer selection, component and dependency resolution, and chart boundaries; its product groupings remain illustrative until product review.
- The feature bundle implementation guide is supporting background and an engineering handoff, not a normative schema or interface.
- The automation contract covers GitOps ownership, stage progression, and recovery through Argo CD.
- Proposed decision records preserve the current choice, alternatives, rationale, consequences, and reconsideration conditions while review remains open.
- The CLI interface, automation contract, and TUI proposal define proposed user-visible behavior.
- The migration design expands the component and customer-handoff model.
- The walkthrough, including its quickstart, is illustrative and non-normative. Its commands, values, and output do not override the architecture or interface proposals.
- The pilot proposes validation scope and evidence; Forge material is supporting analysis.

Because every document is a draft, reviewers should report conflicts rather than infer final precedence. Until a conflict is resolved, illustrative walkthroughs and fixtures never override an explicit architecture or interface statement.

## Runnable examples

- Run `make -C examples/helm-feature-releases run` for the full Helm packaging experiment or `make -C examples/helm-feature-releases run/feature-same-base` to test two releases that share a base chart. Subsequent runs reuse the local Kind cluster and OCI registry. Use `make -C examples/helm-feature-releases run-once` for an isolated run with automatic cleanup. [Helm feature packaging experiment](examples/helm-feature-releases/README.md)

## Current scope

Use this repository to:

- Report installation, upgrade, and migration use cases or problems.
- Discuss requirements and proposed behavior.
- Capture architectural proposals, decisions, and design notes.
- Develop the installer POC — the CLI and its shared core, the project-maintained Helm charts, and the feature-bundle content — per [ADR 0002](docs/adr/0002-poc-monorepo.md).

## Contributing

Start with a GitHub issue before proposing a substantial change. Describe the use case, expected outcome, and any constraints that should influence the design.

Contribution guidelines and development instructions will be added as the project takes shape.

## License

This project is licensed under the [Apache License 2.0](LICENSE).
