# Red Hat AI Install

Red Hat AI Install is the home for work on installation, upgrade, and migration experiences across Red Hat AI products. Per [ADR 0002](docs/adr/0002-poc-monorepo.md), it is also the monorepo for the installer proof of concept (POC): the `rhai` CLI and its shared installer core, the Helm chart sources the installer project maintains, and the actual feature-bundle content. Component application code stays in its own repositories.

## Project status

This project is in its early architecture and prototyping stages. The current proposal uses a shared Go installer core with CLI and TUI adapters; implementation details remain subject to validation through the pilot.

All documents in this repository are **drafts under broader review**. Decision records describe the current proposed direction, not accepted architecture. Start with the [shared glossary](docs/glossary.md), then use the review path below.

## Run the CLI and TUI mock

Run `go -C cmd/rhai run .` from a terminal with Go 1.26 or later. The [mock walkthrough](cmd/rhai/README.md) covers local installation, saved plans, provider decisions, and recovery. All actions use local fixtures.

The [RHAI UX review skill](.agents/skills/rhai-ux-review/SKILL.md) covers command design, keyboard accessibility, usability walkthroughs and visual comparisons. In Codex, try `$rhai-ux-review Check how the CLI and TUI guide an administrator who starts an install on demo-helm.`

## Recommended review path

### Core design

1. [Product composition ADR](docs/adr/0004-product-scoped-installation.md) — current proposal: independent products composed from explicitly scoped lifecycle units, no shared RHAI platform control plane, customer-owned integrations, and product-specific status.
2. [Installer architecture](docs/architecture/installer-architecture.md) — integrated system design and important open questions.
3. [Feature bundles and product composition](docs/architecture/feature-bundles-and-product-composition.md) — product boundaries, bundle instantiation, managed-unit scope and sharing, component resolution, and chart boundaries.
4. [RHOAI 3.7 hybrid management](docs/architecture/rhoai-3.7-hybrid-management-decision.md) — earlier hybrid proposal retained as transition analysis; any bridge now requires a separate release decision.
5. [Operator migration options](docs/architecture/operator-migration-options.md) — analysis of retained module operators, direct components, and runtime companions. The options remain transition input; ADR 0004 replaces Option C as the default target proposal.
6. [Module operator inventory](docs/architecture/module-operator-inventory.md) — source-derived per-module analysis supporting the migration options: platform data consumed, installation logic, dependencies, duty classification, and replaceability verdicts, with its [machine-readable repository map](docs/architecture/module-operator-repos.yaml).
7. [Independent variant promotion](docs/architecture/independent-variant-promotion-decision.md) — parent, variant, and promotion model for CPU and accelerator availability.
8. [Modular-operator component migration](docs/architecture/modular-operator-component-migration.md) — component engineering and live customer handoff.

### User-visible behavior

9. [CLI interface](docs/cli/cli-interface.md) — command reference, with a [quickstart](docs/cli/cli-walkthrough.md#quickstart) and an [automation and recovery contract](docs/cli/cli-automation-and-recovery.md).
10. [TUI proposal](docs/cli/cli-tui.md) — proposed interactive adapter over the same core.
11. [CLI walkthrough](docs/cli/cli-walkthrough.md) — illustrative, non-normative lifecycle rehearsals.

### Delivery and validation

12. [Product and feature bundle pilot](docs/pilot-proposal.md) — validation plan for Model serving on OpenShift plus Inference serving and Agent sandboxing on portable xKS lanes.
13. [Feature bundle implementation guide](docs/feature-bundle-implementation-guide.md) — source map, schema and resolver guidance, reuse opportunities, and proposed work breakdown.
14. [Forge transition practices](docs/forge-practices-for-helm-transition.md) — supporting precedent and gap analysis.

### Implementation decision

15. [CLI implementation language](docs/architecture/cli-implementation-language-decision.md) — proposed Go, Cobra, and Bubble Tea choice.

### Component dependencies

16. [Component dependencies](docs/inventory/dependencies.md) — operator prerequisites and consumed external APIs per component, as research input for a future installer.

### Decision records

17. [Architecture decision records](docs/adr/README.md) — numbered decision records; ADR 0004 is the current product-composition target proposal, ADR 0003 defines compatible deployer-aware chart orchestration and journal machinery, ADR 0001 preserves the withdrawn companion-controller proposal, and ADR 0002 proposes using this repository as the installer POC monorepo.

## Document roles

- The installer architecture is the integration point for the overall proposal.
- The feature bundle and product composition proposal defines product boundaries, bundle instantiation, managed-unit scope and sharing, product selection, component and dependency resolution, and chart boundaries; names and memberships remain illustrative until product review.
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

## Review the installer with Codex

These repository skills adapt upstream guidance to the installer. Each guide links to its source revision and license. Try one of these prompts from a checkout of this repository.

| Skill | Example request |
| --- | --- |
| [Architecture](.agents/skills/rhai-architecture/SKILL.md) | `$rhai-architecture Compare ADR 0003 with an umbrella chart when only serving needs a patch.` |
| [Helm](.agents/skills/rhai-helm/SKILL.md) | `$rhai-helm Reproduce the shared-base conflict locally and check the standalone alternative.` |
| [Kubernetes](.agents/skills/rhai-kubernetes/SKILL.md) | `$rhai-kubernetes Check whether separate namespaces prevent the two releases from claiming one ClusterRole.` |
| [GitOps design](.agents/skills/rhai-argo-knowledge/SKILL.md) | `$rhai-argo-knowledge Map the two consumers and their shared provider to Argo CD Applications.` |
| [GitOps audit](.agents/skills/rhai-argo-repo-audit/SKILL.md) | `$rhai-argo-repo-audit Inventory the Argo CD manifests here and report missing evidence.` |

The [offline ownership check](.agents/skills/rhai-helm/scripts/check_ownership.py) uses Helm 4, Python 3 and PyYAML. It renders the local fixtures without starting Kind or publishing charts. Live release and rollback behavior still needs the [Helm experiment](examples/helm-feature-releases/README.md).

## License

This project is licensed under the [Apache License 2.0](LICENSE).
