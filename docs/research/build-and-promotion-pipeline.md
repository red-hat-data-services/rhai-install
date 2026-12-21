---
title: Incremental builds and promotion for RHAI
status: draft
date: 2026-12-18
role: research and architecture proposal
---

# Incremental builds and promotion for RHAI

**Build only what changed. Test only what the change can affect. Publish each passing scope independently.**

This design builds on [PR #52](https://github.com/red-hat-data-services/rhai-install/pull/52). [ADR 0009](../adr/0009-product-composition-and-release-model.md) proposes the product boundary and [ADR 0006](../adr/0006-independent-variant-promotion.md#proposed-decision) defines the release authority. **Promotion publishes qualified scope rules and inventory references in a new signed, immutable Payload snapshot.** A merge accepts an input. Publication alone never changes an installation.

## One pipeline

| Step | What CI does | What it produces |
| --- | --- | --- |
| **Build** | Build and test changed artifacts after merge. | Immutable digests, provenance and a software bill of materials (SBOM) |
| **Nudge** | Where a consumer pins the output, open a PR updating that pin. | A reviewed digest change in the consuming repository |
| **Qualify** | Resolve affected product bindings and run missing checks in order. | Evidence for the combinations and moves allowed by the scope rules |
| **Promote** | Verify the artifacts and publish passing scopes. | A signed Payload with the other approved entries preserved |

Let CI handle builds, PRs and test jobs. Use one Go function to propose which checks apply and assemble a candidate payload. Git holds the assembly inputs. The registry holds artifacts and evidence by digest.

## Release gates

Use a protected release identity separate from build and test jobs. Require independent review for changes to release policy, gate logic, signing permissions and key access. The protected step must complete these checks before signing.

1. Verify the source and build identities, provenance, SBOMs and component signatures against the exact artifact digests. Reject a different build, repacked chart or missing evidence.
2. Check schemas, dependency compatibility, rendered ownership, platform bounds and every combination and move the scope permits. Confirm the executable inventory covers dynamically created workloads.
3. Require passing installation, upgrade, recovery and customer workload tests or justified reuse of equivalent evidence. Check each eligible source and recovery class.
4. Record product, security and support approval for the tested candidate. Set `spec.minCliVersion` to a version that understands all required rules. Sign the payload manifest and publish its signature with the immutable content. Retain the policy revision, approvals, test results, inputs and published digests for audit.

Keep signing credentials out of build jobs. Rehearse key rotation with the CLI distribution owner. If the payload signing key leaks, stop signing with it, independently verify retained evidence, distribute a CLI containing the replacement public key through a separate trusted channel and re-sign only verified payloads. An old binary cannot discover that its key was compromised. [Installer behavior](../architecture/installer-architecture.md#119-payload-verification)

For an ordinary security fix, publish a qualified z-stream. When a version must no longer be installed, [mark the entry withdrawn](../architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) in the next payload. Require the reason and advisory immediately. Publish even when no fix has qualified.

Add `fixedVersion` only when the same payload lists a non-withdrawn fix with at least one qualified upgrade from the affected release. Verify the covered scopes, eligible sources and recovery boundaries. Keep outstanding remediation visible. Carry the withdrawal forward on every publication and retry. If its fix is later withdrawn, update or omit the reference. Never mutate a published payload.

[Worked examples](build-and-promotion-examples.md) · [Konflux](#option-a--konflux) · [GitHub Actions](#option-b--github-actions) · [Pilot](#pilot-and-acceptance)

## What runs for each change?

| Change | Build | Test | Publish on success |
| --- | --- | --- | --- |
| New implementation or changed chart binding | Changed image or chart | Component contracts and startup | New component version eligible for integration |
| Change a product pin, controller, shared API or runtime default | Changed artifacts and new product definition | Affected integrations and transitions | New product version and Payload |
| Library, base image or security fix | Each artifact embedding the change | Direct and transitive consumers | Fixed selections and any required advisory |
| Chart or configuration correction | Chart only, none for values alone | Rendered changes and recovery | New product if a pin changes, otherwise qualify the configuration |
| Add a feature or change its requirements | Missing components only | Each affected binding, coexistence and removal | New product version for changed composition |
| Offer a compatible runtime for an existing feature (deferred) | Missing or changed runtime artifacts | Registration, use and affected transitions | Optional offer on the existing product |
| New model, GPU, driver or external provider | None if current artifacts work | Affected combinations on the actual target | Expanded qualification |
| Remove a required component | Changed providers or replacements | All affected clients, including former consumers, skew and recovery | New product version with compatible replacements |
| Retire an offer (deferred) | None | Block new use and verify permitted recovery | Revised availability |
| Promote to stable | None | Only missing stable checks and approvals | Same qualified bytes in the stable channel |

Use a z-stream for an eligible patch, a prerelease for a managed Technology Preview refresh and a minor or major release for new features or requirements. Developer Preview stays outside product assembly.

## From a build to downstream tests

Use one trigger per consumer. A *nudge* is a bot PR that updates a dependency pin.

| What happened? | What starts next? |
| --- | --- |
| Source PR merged | Build the changed artifacts from the trusted revision. Attach provenance and SBOMs by digest. Nudge each repository that pins the output. |
| Nudge merged | Verify the producer, release stream and digest. Rebuild consumers that embed the changed input and nudge their consumers. For separately loaded artifacts, qualify the existing digest. |
| No pin to update | Qualify directly from the verified build or an authorized request for existing digests, such as a new GPU. |

For a maintained pin, **only the merge starts downstream work**. A build notification or an open PR cannot also start qualification.

Compare approved and proposed `Product` bindings, `FeatureBundle` requirements and any experimental runtime offers. Include new and former consumers. Keep unrelated pins from the approved Payload. For a first release use the proposed composition. Hold unresolved selections.

For a library fix, prior [CycloneDX](https://cyclonedx.org/specification/overview/) or [SPDX](https://spdx.github.io/spdx-spec/v2.3.1/relationships-between-SPDX-elements/) SBOMs help locate affected artifacts. Check provenance and source manifests for missing inputs. Fix the source or pin through the same PR flow.

## When does promotion happen?

A **selection** fixes a product version, selected features and runtimes, components, settings and target. Run identical component checks once, then one job per independent selection.

1. **Component.** Verify provenance, SBOM, contracts and startup. Select the exact CPU and accelerator chart override or fall back to the common chart when none matches. Reject ambiguous matches.
2. **Integration.** Each affected `FeatureBundle` identifies the components to test together. Resolve their versions from product bindings and exercise the customer task. The bundle is never promoted.
3. **Product.** Once all required integrations pass, check only the affected installation, coexistence, update and recovery paths. Verify the exact product digest and prove unaffected deployments receive no writes or restarts.

Verify the CI identity, revision and run attempt. Reuse evidence only when digests, settings, target, transition, test and policy still match. Record the original run and reason. Release approval still applies.

![Verify or reuse component checks, test each affected combination and qualify product transitions. Only passing selections reach publication.](images/promotion-gates.svg)

**A failed or pending check holds its dependents.** Independent scopes can ship. Qualify shared ownership, competing registrations and mixed accelerators together. Do not merge two single-accelerator scopes. Narrow a scope or withhold a choice if any permitted combination fails. Do not transfer a managed provider between products.

On failure, notify the owner and open or update one Jira or GitHub issue per request, check and target. Link the restricted run and affected selections. Reuse the issue on retry. A pending approval waits.

## From components to a signed Payload

A `Product` pins versioned bundles, component bindings and runtime defaults. Package a changed product **before** its product tests. In the deferred experiment a compatible [optional runtime](build-and-promotion-examples.md#example-payload-for-a-runtime-update) keeps those pins fixed. Include its Component definition once in the Payload and scope each offer to a product version, feature and platform.

![Resolve component digests into a new or retained product, bind the tested selection to a qualification and publish the next signed Payload.](images/component-to-payload.svg)

The protected publisher recomputes eligibility from trusted results. Test jobs have no publication credentials.

1. **Qualify.** Check managed pins against component constraints. Test every interaction allowed by a scope's choices and upgrade rules, including retained peers, replacements and recovery. Each product entry pins an immutable attachment via `qualification.ref`. List CPU and accelerator sets, supported distribution and deployer versions or bounds, external checks, publisher settings, customer input rules, allowed sources and exact executable inventory. Record exact test environments as evidence.
2. **Publish.** Recheck authorization, destination artifacts, signatures and recovery inputs. Reject superseded requests or changed bytes under an existing release identity. Carry forward unaffected entries, skip unchanged snapshots and publish the signed Payload by digest. A [targeted fix](../architecture/product-composition-and-release-metadata.md#what-must-a-maintenance-release-preserve) lists eligible sources and outstanding remediation. In the [deferred provider experiment](../architecture/variant-promotion.md#shared-provider-patches) test all products together and publish their z-streams together.
3. **Discover and retry.** For the later channel rehearsal, commit the digest in `payload.ref` with a `Promoted: <request>/<selection>` trailer per success. Advance only if the head matches the baseline. After conflict or lost acknowledgement, reload the winner, skip committed pairs and recompute remaining selections. Regenerate or verify each affected attachment against the winning qualification. Preserve unaffected rules and digests. Requalify changed combinations before updating the entry and `qualification.ref` together. Reject superseded requests. Reuse valid evidence. New authorizations need new IDs.

A channel locates a snapshot. Once selected, [the plan pins that payload](../architecture/product-composition-and-release-metadata.md#when-does-approval-expire). Conditional channel updates prevent conflicting publishers from losing one another's changes. They cannot change what an older client or mirror sees.

## Which implementation should we try?

Choose Konflux if the tenant can deliver the tested image, chart and metadata digests. Otherwise use GitHub Actions with GHCR. Configure the trusted source and builder, registry, test targets, check commands, owner and publication authority in the chosen CI system.

### Option A — Konflux

Keep existing Application builds and [managed releases](https://konflux-ci.dev/release-service-docs/getting-started/release/). Use [native nudges](https://konflux-ci.dev/docs/testing/integration/component-groups/nudging/) for maintained pins. Verify the source stream and digest. Start one explicit Tekton PipelineRun per affected selection using pinned inputs. After qualification, request managed delivery of the exact Application snapshot for each missing artifact. Verify the outputs against the tested inventory.

This route avoids depending on a build producing both Application and ComponentGroup snapshots. The [pinned integration service](https://github.com/konflux-ci/integration-service/blob/fd934f3d22cd58005dd086b4b53aa46d68ae02e1/internal/controller/buildpipeline/buildpipeline_controller.go#L132-L192) chooses between those paths. If no suitable release snapshot exists, hold the affected delivery.

![Konflux uses Application builds, explicit qualification PipelineRuns and managed release before publishing the signed Payload.](images/konflux-pipeline.svg)

### Option B — GitHub Actions

Run a trusted workflow after merge or on an authorized direct request. Use Renovate for maintained pins. Build and [attest](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations) changed outputs in GHCR. Dispatch one independent run of the same qualification workflow per selection. Each run can submit its evidence as soon as its checks finish.

Use the same trusted publisher for every run. Verify the workflow identity and results before copying missing artifacts. When using a channel, serialize only its final update.

![Actions verifies merged inputs or direct requests, builds only missing artifacts, then qualifies and publishes independent selections.](images/actions-pipeline.svg)

## Pilot and acceptance

**First live install.** Follow the [#42 pilot](https://github.com/red-hat-data-services/rhai-install/blob/a124cd971d1085888984972585b7f715738f23d5/docs/pilot-proposal.md#first-live-poc) on one clean, connected Linux AMD64 OpenShift cluster. Pin one signed Payload with one OpenShift AI product, Model serving and its dependencies, the default CPU runtime and one CPU-only scope. Include no optional offers. Publish the [direct Helm reference](https://github.com/red-hat-data-services/rhai-install/issues/44) with its workload checks and exact digests. Compare [the CLI plan](https://github.com/red-hat-data-services/rhai-install/issues/46), reset the cluster, install via CLI and verify a regular user's prediction after CLI exit.

**Separate pipeline rehearsals.** Keep later platform qualification and channel automation outside the first install. [Runtime offers](../pilot-proposal.md#when-to-extend-the-release-model) are a separate experiment outside Phase 1 acceptance.

1. **Local.** [Implement the Go example](build-and-promotion-examples.md#implement-the-first-step-in-go) with simulated results. Race two local Git updates and retry after a lost acknowledgement.
2. **Dry run.** Connect one CI option. Resolve each binding by target and transition. Start with empty results. After each stage, run the Go function and schedule only `test` entries absent from `results`. Record running checks as pending. Stop when no new check is eligible. Compare the summary and proposed Payload with the [acceptance cases](build-and-promotion-examples.md#acceptance-cases).
3. **Test channel.** Exercise signed publication with approvals and a conditional channel update. Repeat the race. Compare time to availability, cluster minutes and manual steps with the current path.

The [CLI mock](../../cmd/rhai/README.md#prototype-scope) and its [build workflow](../../.github/workflows/cli-build.yml) are separate from this proposed pilot.
