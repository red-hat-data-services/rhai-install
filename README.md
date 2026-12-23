# Red Hat AI Install

`rhai` is a prototype for installing, upgrading and recovering Red Hat AI products. The command line and guided terminal UI share a Go installer core. By default, the CLI and TUI inspect a real OpenShift or Kubernetes cluster with read-only requests. For a disposable OpenShift 4.22 cluster, the [private CPU experiment](cmd/rhai/packaging/reference.md) supports a live install with explicit digest approval. Upgrades and recovery remain offline simulations.

## Check a cluster

From this checkout, open the context picker or inspect your current kubeconfig context.

```bash
go -C cmd/rhai run .
go -C cmd/rhai run . status
go -C cmd/rhai run . status --context NAME --format json
```

The picker loads local context names. Select a target to start discovery or choose **Try the demo**. The [live status guide](cmd/rhai/README.md#live-discovery) covers access requirements, blockers and incomplete verification while the [RHAI Inference product inputs](https://github.com/red-hat-data-services/rhai-install/issues/44) are being defined.

For a fresh target, try the [RHAI Inference preview](cmd/rhai/README.md#preview-a-fresh-inference-install). It shows the proposed CPU installation order, resource and image inventory, and outstanding checks. Run `rhai --demo install --product rhai-inference --dry-run` in a terminal to review and save either synthetic target offline. It exits 1 while verification is incomplete and never writes cluster resources.

```bash
go -C cmd/rhai run . install --context NAME --dry-run
```

To inspect the CPU charts without cluster access, [build the offline review packages](cmd/rhai/packaging/README.md). To try approval and recovery with synthetic charts, [rehearse Helm installation offline](cmd/rhai/README.md#rehearse-helm-installation-offline).

## Run the CLI and TUI mock

With Go 1.26 or later, open the guided demo from `main` in a terminal without cloning the repository or installing `rhai`.

```bash
go run github.com/red-hat-data-services/rhai-install/cmd/rhai@main --demo
```

Append `install --help` to see installation options. The [CLI guide](cmd/rhai/README.md#install-and-verify-the-cli) shows how to preview an install, try a specific commit, install with `go install` or download a prebuilt binary.

From a checkout, inspect an existing installation and preview its next patch. A fresh state path keeps the example separate from previous rehearsals.

```bash
demo_dir="$(mktemp -d)"
export RHAI_MOCK_STATE="$demo_dir/state.json"
go -C cmd/rhai run . --demo status --context demo-helm
go -C cmd/rhai run . --demo upgrade --context demo-helm --release 3.7.1 --dry-run
```

Look for OpenShift AI `3.7.0` managed by Helm, then a preview of `3.7.1` with the planned changes and a plan digest. Neither command applies the upgrade.

For a guided rehearsal, run `go -C cmd/rhai run . --demo` in a terminal. Choose **demo-direct** for a fresh install, **demo-helm** for an existing installation, **demo-olm** to convert management or **demo-olm-rollback** for an interrupted handoff. Check the target before confirming any change.

[Mock walkthrough](cmd/rhai/README.md) · [Generated command and bundle reference](cmd/rhai/reference.md) · [Codex UX review skill](.agents/skills/rhai-ux-review/SKILL.md)

## Recommended review path

| I want to… | Start here | Use when needed |
| --- | --- | --- |
| Understand the customer problem | [Initiative brief](docs/initiative-brief.md) | [Shared glossary](docs/glossary.md) |
| Review the proposed installer experience | [Choose the next action](docs/cli/cli-interface.md#execution-modes) | [Guided screens](docs/cli/cli-tui.md#start-at-home) · [Example workflows](docs/cli/cli-walkthrough.md#quickstart) |
| Automate a change or recover a run | [Plans and approval](docs/cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation) | [GitOps](docs/cli/cli-automation-and-recovery.md#gitops-execution) · [Recovery](docs/cli/cli-automation-and-recovery.md#compatibility-and-recovery-contracts) |
| Start the live CLI POC | [Fresh RHAI Inference install](docs/pilot-proposal.md#first-live-poc) | [Product inputs](https://github.com/red-hat-data-services/rhai-install/issues/44) · [Installation plan](https://github.com/red-hat-data-services/rhai-install/issues/46) |
| Plan a live pilot | [Three customer outcomes](docs/pilot-proposal.md#selected-pilot-bundles) | [Milestones](docs/pilot-proposal.md#pilot-milestones) · [Acceptance evidence](docs/pilot-proposal.md#evidence-and-acceptance) |
| Explore incremental releases | [Build and promotion pipeline](docs/research/build-and-promotion-pipeline.md) | [Worked examples](docs/research/build-and-promotion-examples.md) · [Konflux and GitHub Actions](docs/research/build-and-promotion-pipeline.md#which-implementation-should-we-try) · [Promotion pilot](docs/research/build-and-promotion-pipeline.md#pilot-and-acceptance) |
| Review the architecture | [Product composition](docs/adr/0009-product-composition-and-release-model.md) · [Installation ownership](docs/adr/0004-product-scoped-installation.md) · [Chart orchestration and journal](docs/adr/0003-helm-orchestration-and-journal.md) | [Integrated design](docs/architecture/installer-architecture.md) · [All ADRs and their status](docs/adr/README.md) |
| Implement a feature bundle | [Product composition](docs/architecture/product-composition-and-release-metadata.md) | [Implementation guide](docs/feature-bundle-implementation-guide.md) · [Component dependencies](docs/inventory/modules/README.md) · [Variant promotion](docs/architecture/variant-promotion.md) |
| Plan an operator handoff | [Component migration](docs/architecture/modular-operator-component-migration.md) | [Operator inventory](docs/inventory/operators/README.md) · [Forge practices](docs/forge-practices-for-helm-transition.md) |

[ADR 0004](docs/adr/0004-product-scoped-installation.md) defines installation and infrastructure ownership. [ADR 0009](docs/adr/0009-product-composition-and-release-model.md) proposes immutable product bindings. [ADR 0006](docs/adr/0006-independent-variant-promotion.md) proposes signed scope rules, independent platform qualification and explicit upgrade paths. Start with fixed pins. Additional runtime offers and installer-managed sharing across products are [deferred experiments](docs/pilot-proposal.md#when-to-extend-the-release-model). See the [worked examples](docs/architecture/product-composition-and-release-metadata.md#metadata-and-worked-examples), [runtime delivery comparison and pilot evidence](docs/research/runtime-delivery-comparison.md) and [operator assessments](docs/research/operators.md).

<a id="project-status"></a>

## Document roles

The CLI guide and generated reference describe what runs today. The interface and automation contracts describe proposed behavior. Walkthroughs illustrate it. Only live evidence counts toward pilot acceptance. Flag conflicting requirements for review.

The current proposal uses independently managed products. [ADR 0005](docs/adr/0005-same-minor-olm-helm-conversion.md) separates an upgrade through OLM, management conversion within one product minor and a later Helm upgrade. Try the [local conversion and return rehearsal](cmd/rhai/README.md#rehearse-olm-handoff-and-recovery). The [operator migration options](docs/architecture/operator-migration-options.md) and [earlier 3.7 hybrid proposal](docs/architecture/rhoai-3.7-hybrid-management-decision.md) preserve transition analysis. Any temporary bridge needs a separate release decision.

## Runnable examples

The [Helm packaging experiment](examples/helm-feature-releases/README.md) creates a local Kind cluster and OCI registry. Use `make -C examples/helm-feature-releases run-once` for an isolated run with automatic cleanup. Use `make -C examples/helm-feature-releases run` to reuse the environment across runs.

<a id="current-scope"></a>

## Contributing

Start with a GitHub issue for a substantial change. Describe the use case, expected outcome and constraints. [ADR 0002](docs/adr/0002-poc-monorepo.md) describes the scope of this monorepo. The [proposed directory map](docs/adr/0008-monorepo-layout.md#where-changes-belong) lists the paths and owners for new work. Add each directory with its first working example or implementation.

- **CLI and TUI** — Work in [`cmd/rhai`](cmd/rhai/README.md). Run `make lint` and `make test` from the repository root. If commands, flags or the demo catalog change, [regenerate the reference](cmd/rhai/README.md#update-the-reference) before testing. See the [Go implementation proposal](docs/adr/0007-cli-implementation-language.md).
- **Charts and releases** — Keep component applications in their own repositories. The [Model serving example](docs/adr/0008-monorepo-layout.md#trace-a-model-serving-change) shows where to change a reusable bundle, a component or a product default. Identify affected products in the PR, include the checks you ran and link any [pilot evidence](docs/pilot-proposal.md).
- **Experiments** — Put isolated rehearsals in [`examples/`](examples/). Explain how to run and clean up each experiment, and which assumptions still need live validation.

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
