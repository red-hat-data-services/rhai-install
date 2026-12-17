---
title: "ADR 0008: Organize the installer monorepo by ownership"
status: proposed
date: 2026-12-17
role: architecture decision record
---

# ADR 0008: Organize the installer monorepo by ownership

## Context

[ADR 0002](0002-poc-monorepo.md) proposes keeping the installer, project-maintained charts and product composition in one repository. The first Model serving install needs all three. A contributor changing a KServe image needs to know who supplies the component release, where the selected image digest belongs and how to verify the result without rebuilding the CLI.

## Proposed decision

Keep the CLI and its installer core in the existing Go module. Organize chart sources, component releases and product composition by the team responsible for each input. A single PR can update related inputs together. Each artifact keeps its own version and publication process.

### Where changes belong

The repository already contains `cmd/rhai/`, `examples/`, `docs/` and CI workflows. The other paths below are proposed. Introduce them with the first implementation that uses them.

| Path | Responsible contributors | Contents |
| --- | --- | --- |
| `cmd/rhai/` | CLI maintainers | Executable, shared installer core, CLI and TUI, demo fixtures, package tests, generated reference and CLI build configuration |
| `charts/<chart>/` | Installer chart maintainers | Helm sources, values, schemas and rendering tests for charts maintained here |
| `components/<component>/` | Component owners | Component release definitions with build inputs, output slots and contracts for dependencies, ownership, health and recovery |
| `products/<product>/releases/<version>/` | Product and release teams | Parent release, variant manifests and promotion records |
| `schemas/` | Metadata producers and consumers | Shared schemas for validating the release records across components and products |
| `tests/integration/` | Installer and packaging contributors | Checks that combine release resolution, chart rendering and plan comparison |
| `tests/e2e/<scenario>/` | Pilot contributors | Repeatable cluster setup, workload checks, expected results and cleanup |
| `examples/` | Experiment authors | Isolated experiments such as the [Helm packaging rehearsal](../../examples/helm-feature-releases/README.md) |
| `docs/` | Design and documentation contributors | Proposals, decisions, research inventories and runbooks |
| `scripts/` and `.github/` | Repository maintainers | Shared developer tools in `scripts/`, CI workflows and CI-specific helpers in `.github/` |

Keep component application code and externally maintained charts at their sources. Reference their releases from the installer metadata. Publish executable artifacts to registries and pin them by digest. Keep credentials, local state, live installation records and run journals out of Git.

### Follow a Model serving release

For the first Linux AMD64 CPU pilot, the proposed product directory contains three records.

```text
products/openshift-ai/releases/<version>/
├── release.yaml
├── variants/linux-amd64-cpu.yaml
└── promotions/linux-amd64-cpu.yaml
```

1. The product team defines the `model-serving` bundle and its dependencies in `release.yaml`. The parent selects component releases, including the KServe release described under `components/kserve/`. A bundle has no separate publication step or umbrella chart.
2. The release team maps the selected component output slots to exact chart and image digests in the variant manifest. The manifest references the parent digest.
3. Qualification produces a signed promotion record binding the parent digest, variant slot and verified manifest digest. The installer uses these identities to reproduce a plan even if the checkout changes.

If a KServe image needs correction after promotion, follow [ADR 0006](0006-independent-variant-promotion.md) and issue a new patch release. Keep the original records available so an interrupted run can still identify its approved inputs. The [metadata guide](../feature-bundle-implementation-guide.md#4-suggested-metadata-split) defines the fields and ownership of each record.

### Go module and build boundaries

Keep [`cmd/rhai/go.mod`](../../cmd/rhai/go.mod) as the single Go module. Under `cmd/rhai/internal/`, use `cli` for Cobra and Bubble Tea, `core` for shared installer rules and `mock` for the offline demo. Introduce `live` for cluster discovery, `release` for release loading and verification, and `helm` for Helm execution as those capabilities land. Keep the core independent of terminal code and fixtures as proposed in [ADR 0007](0007-cli-implementation-language.md).

An installed CLI must work outside this checkout. Supply live release inputs through explicit files or published references. Avoid runtime lookups relative to the source tree. Keep the existing Go module path, [module-prefixed tags](../../cmd/rhai/README.md#release-a-cli-version) and [CLI build workflow](../../.github/workflows/cli-build.yml).

The [root Makefile](../../Makefile) currently delegates `build`, `install`, `snapshot`, `fmt`, `lint` and `test` to the CLI. Preserve those entry points. Introduce the following targets with their checks and document the required inputs in the same change.

| Proposed target | What it verifies |
| --- | --- |
| `make validate-charts` | Lint and render maintained charts with representative values. |
| `make validate-products` | Validate schemas, component references, bundle dependencies and variant bindings. |
| `make test-integration` | Compare a resolved plan with the reference chart render for the same inputs. |
| `make test-e2e` | Run an explicitly selected live scenario on a designated test cluster and verify the workload outcome. |

Run relevant offline checks in PR CI, including product and integration checks when a shared schema changes. Keep live cluster runs explicit and separate from `make test`. For the [pilot](../pilot-proposal.md), record the CLI build and release digests alongside the observed prediction.

## Alternatives and consequences

| Option | Benefit | Cost |
| --- | --- | --- |
| Keep the nested CLI module and separate release inputs | Preserves existing Go commands and allows packaging changes without a CLI release | Cross-directory changes need integration checks. Go packages outside `cmd/rhai` cannot import its internal core. |
| Move Go code to a root module | Multiple executables could share internal packages | Changes the module and tag conventions for the only current executable. |
| Split the core into its own module and add a Go workspace | Independent Go consumers could version the core separately | Adds dependency and release coordination before a second consumer exists. |

Revisit the Go boundary when a second executable needs the core. Revisit the content layout if a component team takes over a chart or already publishes the authoritative component release. In that case, retain a reference here and avoid maintaining two copies.
