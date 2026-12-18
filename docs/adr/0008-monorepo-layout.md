---
title: "ADR 0008: Organize the installer monorepo by ownership"
status: proposed
date: 2026-12-17
role: architecture decision record
---

# ADR 0008: Organize the installer monorepo by ownership

## Context

[ADR 0002](0002-poc-monorepo.md) proposes keeping the installer, project-maintained charts and product composition in one repository. The first Model serving install needs all three. A contributor should be able to trace a selected runtime back to its source definition and identify which products need testing when that definition changes.

## Proposed decision

Keep the CLI and its installer core in the existing Go module. Give each version of a reusable definition one authoritative source and organize those sources by ownership. A single PR can change several related inputs.

This decision covers source paths, module boundaries and build conventions. Release metadata formats, signing authority and publication schedules remain separate decisions. One published artifact can combine inputs from several directories, and several products can use the same source definition.

### Where changes belong

The repository already contains `cmd/rhai/`, `examples/`, `docs/` and CI workflows. The other paths below are proposed. Introduce them with the first implementation that uses them.

| Path | Responsible contributors | Contents |
| --- | --- | --- |
| `cmd/rhai/` | CLI maintainers | Executable, shared installer core, CLI and TUI, demo fixtures, package tests, generated reference and CLI build configuration |
| `charts/<chart>/` | Installer chart maintainers | Helm sources, values, schemas and rendering tests for charts maintained here |
| `components/<component>/` | Component owners | Component release definitions, chart references and contracts for dependencies, ownership, health and recovery. Runtimes use the same structure. |
| `feature-bundles/<bundle>/` | Capability maintainers | Reusable requirements for a capability, including required and optional components, external prerequisites and runtime roles |
| `products/<product>/releases/<version>/` | Product teams | Bundle selections, component version bindings, runtime defaults and product support policy |
| `payloads/` (optional) | Release engineering | Hand-authored inputs for assembling runtime offers or qualification rules, if these need to be maintained separately from product releases |
| `schemas/` | Metadata producers and consumers | Shared schemas for validating the release records across components and products |
| `tests/integration/` | Installer and packaging contributors | Checks that combine release resolution, chart rendering and plan comparison |
| `tests/e2e/<scenario>/` | Pilot contributors | Repeatable cluster setup, workload checks, expected results and cleanup |
| `examples/` | Experiment authors | Isolated experiments such as the [Helm packaging rehearsal](../../examples/helm-feature-releases/README.md) |
| `docs/` | Design and documentation contributors | Proposals, decisions, research inventories and runbooks |
| `scripts/` and `.github/` | Repository maintainers | Shared developer tools in `scripts/`, CI workflows and CI-specific helpers in `.github/` |

Reference component applications and externally maintained charts at their sources. Publish executable artifacts, generated distribution snapshots and signed qualification attachments to registries and pin them by digest. Keep credentials, local state, live installation records and run journals out of Git.

### Trace a Model serving change

The first CPU-only Model serving install would use the following source directories. The pilot still needs to select a runtime and release versions.

```text
feature-bundles/model-serving/
components/kserve/
components/<cpu-runtime>/
products/openshift-ai/releases/<version>/
```

1. **Define the capability.** The bundle author declares the KServe requirement and predictor role. Component owners supply the implementation contracts and chart references. The product team selects the bundle, binds KServe and chooses the default CPU runtime.
2. **Assemble the release.** The publisher resolves those inputs and verifies the chart and image inventory for the target. It can package copies of the same bundle definition with several products. Each product qualifies its own bindings. Contributors edit the shared source once.
3. **Verify the result.** The installer resolves the published records by digest. The pilot compares the resulting plan with the reference Helm deployment and checks a prediction after installation.

The [product composition and release metadata](../architecture/product-composition-and-release-metadata.md#what-triggers-a-release) design, accepted as [ADR 0009](0009-product-composition-and-release-metadata.md), illustrates a later change. A component owner supplies a new runtime version. If the existing product supports it, the publisher can qualify an optional offer and issue a new signed payload. The product source and its defaults stay fixed. Changing a pinned default requires a product release. An interrupted run still needs its approved source and target artifacts, even after an offer is retired.

The same source layout can also supply the superseded parent, variant and promotion records described in [ADR 0006](0006-independent-variant-promotion.md), which [ADR 0009](0009-product-composition-and-release-metadata.md) replaced with product releases, payload snapshots and qualification attachments. Neither packaging choice requires a directory per published artifact.

### Go module and build boundaries

Keep [`cmd/rhai/go.mod`](../../cmd/rhai/go.mod) as the single Go module. Under `cmd/rhai/internal/`, use `cli` for Cobra and Bubble Tea, `core` for shared installer rules and `mock` for the offline demo. Introduce `live` for cluster discovery, `release` for release loading and verification, and `helm` for Helm execution as those capabilities land. Keep the core independent of terminal code and fixtures as proposed in [ADR 0007](0007-cli-implementation-language.md).

An installed CLI must work outside this checkout. Supply live release inputs through explicit files or published references. Avoid runtime lookups relative to the source tree. Keep the existing Go module path, [module-prefixed tags](../../cmd/rhai/README.md#release-a-cli-version) and [CLI build workflow](../../.github/workflows/cli-build.yml).

The [root Makefile](../../Makefile) currently delegates `build`, `install`, `snapshot`, `fmt`, `lint` and `test` to the CLI. Preserve those entry points. Introduce the following targets with their checks and document the required inputs in the same change.

| Proposed target | What it verifies |
| --- | --- |
| `make validate-charts` | Lint and render maintained charts with representative values. |
| `make validate-products` | Check schemas, bundle requirements, product bindings, artifact references and the applicable qualification records. |
| `make test-integration` | Resolve packaged inputs outside the checkout and compare the plan and image inventory with the reference chart render and declared workload images. |
| `make test-e2e` | Run an explicitly selected live scenario on a designated test cluster and verify the workload outcome. |

Run offline checks for every product that consumes a changed bundle, component or schema. For example, if two products bind the same bundle to different KServe versions, validate both bindings when the bundle changes. Keep live cluster runs explicit and separate from `make test`. For the [pilot](../pilot-proposal.md), record the CLI build and release digests alongside the observed prediction.

## Alternatives and consequences

Keeping bundle definitions inside each product directory would simplify the first single-product checkout. It would also give contributors multiple places to edit a shared capability. A shared source requires assembly and validation across products, but lets each product team change its own version bindings independently.

| Option | Benefit | Cost |
| --- | --- | --- |
| Keep the nested CLI module and separate release inputs | Preserves existing Go commands and allows packaging changes without a CLI release | Cross-directory changes need integration checks. Go packages outside `cmd/rhai` cannot import its internal core. |
| Move Go code to a root module | Multiple executables could share internal packages | Changes the module and tag conventions for the only current executable. |
| Split the core into its own module and add a Go workspace | Independent Go consumers could version the core separately | Adds dependency and release coordination before a second consumer exists. |

Revisit the Go boundary when a second executable needs the core. Revisit the content layout if a component team takes over a chart or already publishes the authoritative component release. In that case, retain a reference here and avoid maintaining two copies.
