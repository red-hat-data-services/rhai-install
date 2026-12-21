---
title: Forge Practices for the OpenShift AI Installer Transition
status: draft
date: 2026-12-08
role: supporting analysis
---

# Forge practices for the OpenShift AI installer transition

Forge provides useful precedents for release inventory, chart boundaries, mirror checks, applied-state records, and qualification on an existing cluster. OpenShift AI should reuse those patterns where their assumptions match.

The target is broader than converting one OLM bundle into one Helm release. The shared installer core assembles a product from independently owned components, controllers, CRD lifecycle artifacts, shared services, and finite migration Jobs. It must also transfer a live installation from the modular operator with one reviewed plan, one durable run, and one installation-level commit point. The [installer architecture](architecture/installer-architecture.md), [component migration design](architecture/modular-operator-component-migration.md), and [pilot proposal](pilot-proposal.md) define those additional requirements.

Terminology follows the [shared glossary](glossary.md). This analysis provides precedents and does not override the architecture or proposed interface contracts.

## Practices to reuse

| Practice | Forge precedent | OpenShift AI application |
| --- | --- | --- |
| Chart boundaries | Forge deploys its shared platform once per cluster, pins its subchart versions, and packages each user's workspace separately. [Platform chart](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/charts/forge-platform/Chart.yaml) · [Workspace chart](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/charts/openshell-saw/Chart.yaml) | Group resources by owner and lifetime rather than repository layout. Give each optional capability an explicit component contract. Keep shared services under one owner and treat customer-provided services as external. A capability upgrade or removal must preserve shared services and retained customer resources. |
| Release inventory | A reviewed YAML inventory associates each selected package digest with at least one place the image is consumed. Chart defaults alone do not prove what a deployment will pull. [Inventory format](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/releases/tag-inventories/README.md) | Use the [signed payload](architecture/variant-promotion.md) to locate the product, applicable defaults and qualified inventory for the target. Include charts, images, controllers, CRD lifecycle artifacts, migration and verification Jobs and the payload signature. Resolve the selected transitive set and compare it with rendered manifests and live workloads. Carry retained versions and digests forward and prove that they are neither applied nor restarted. |
| Mirror verification | Forge's deploy guard tests both a missing mirror tag and a tag resolving to the wrong digest. [Mirror guard tests](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/tests/test_release_mirror_guard.py) | Reuse both failure cases for every selected artifact. Migration preflight must also verify the pinned source and rollback artifacts. A missing artifact or digest mismatch blocks mutation and leaves the source manager in control. |
| Applied state | Forge records the deployed release ID and inventory hash on the cluster. [Release record tests](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/tests/test_forge_release_record.py) | Keep one installation record for the last committed product state and separate run journals for active or completed operations. Do not overwrite the committed source release merely because migration reached adoption or verification. |
| Concurrent-write detection | Forge's operating model uses compare-and-swap when updating applied configuration. [Operating model](https://special-carnival-gw9n3rg.pages.github.io/DESIGN.html#operating) | Retain compare-and-swap for installation and journal updates, and add one Kubernetes Lease per installation or shared-dependency mutation scope. Acquire Leases in order. Use epochs and `resourceVersion` preconditions to protect journal progress. Ordinary Helm writes can still arrive late. [Exclude the previous writer](architecture/installer-architecture.md#lease-loss-and-takeover) before resuming. |
| Qualification on an existing cluster | Forge's end-to-end workflow exercises an existing deployment rather than provisioning a replacement. [Qualification workflow](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/.github/workflows/e2e-existing-deployment.yml) | Give each workload probe its own client, inputs, expected result, and thresholds. Run it against the same installation before, during, and after upgrade, ownership transfer, commit, or rollback. Preserve identities, APIs, endpoints, data, and supported customer changes. |

## Where Forge is a precedent, not a complete design

Forge does not by itself define the following OpenShift AI requirements:

- Non-destructive fencing and restoration of the modular operator and its component reconcilers.
- Transfer of Server-Side Apply fields, owner references, finalizers, and stable resource identities.
- CRD versioning, conversion webhooks, stored-object migration, and application-data migration.
- Installation of target controllers in a suspended state until API, data, and ownership preparation is complete.
- Canonical saved-plan digests and an approval supplied independently from the plan artifact.
- One customer migration run with aggregate verification and a single installation-level commit or rollback decision.
- A version-pair recovery contract for ordinary upgrades, including recovery class, compatibility window, rollback boundary, retained source artifacts, and a commit point when in-place rollback is offered.
- Git review of rendered changes, administrator or CI steps with scoped credentials, and protection of operational Leases and journals from pruning or overwrite.

These responsibilities must be implemented explicitly in the installer and component migration contracts. They must not be hidden in opaque Helm hooks or inferred from chart labels.

## Additional design for an OLM handoff

1. **Plan and approve the complete installation.** Inventory every selected component, target manager, shared service, CRD, webhook, retained customer resource, data store, and source restoration artifact. The plan records the required mutation-lock scopes and canonical digest. Guided confirmation, direct `--yes`, or a separate approval system binds to that exact digest.
2. **Coordinate and prepare recovery.** Before the first workload mutation, acquire all required Leases in deterministic order and record fencing epochs. Make the `in_place` rollback prerequisites durable—including the pinned OLM source artifacts and source-compatible API and data path—then record `prepared`. If any Lease is held, return `OPERATION_IN_PROGRESS` and release the others without changing ownership or workloads.
3. **Fence, prepare, and adopt.** Suspend source reconciliation without deleting operands. Install target controllers with operand writes disabled, prepare compatible CRDs and conversion paths, then transfer only the reviewed fields and resources. Record component actions as journal steps and `adopted` once ownership transfer has begun.
4. **Verify and commit.** Check every selected manager, shared service, API and data preservation rule, webhook, and independent workload probe. Record `verified` only when the complete installation passes; missing or failing required evidence blocks commit. A direct run commits automatically after rechecking fresh aggregate evidence unless the approved plan requests a pause for commit or rollback. Reacquire the Leases if the run paused. Components do not commit independently. Rollback must resume and prove OLM reconciliation without restoring application data.
5. **Recover from interruption or contention.** On detected Lease loss or a journal conflict, stop issuing writes. Follow the [takeover rules](architecture/installer-architecture.md#lease-loss-and-takeover). Exclude the old runner, account for late writes and reconcile live state before resuming the last unfinished step.

## Direct and GitOps implications

Direct execution and GitOps use the same canonical plan model, migration contract, checkpoints, and postconditions. The difference is who advances the work.

The shared executor holds the required Leases while it performs and journals each finite step. For [GitOps](cli/cli-automation-and-recovery.md#gitops-execution), review the rendered plan and pinned declarations together. An administrator or CI runner initializes the journal and prepares the cluster before Argo CD syncs the charts. Recheck the plan digest, cluster identity, observed sync and prerequisite results before advancing. Commit requires fresh workload evidence. An eligible rollback uses the same run and recovery boundary.

Leases, fencing epochs, and observed journal fields remain cluster operational state. Argo CD must not prune them or force them back to values stored in Git.

## Practical reuse rule

Reuse Forge's formats, tests, or implementation only when the owning lifecycle and failure assumptions match. Keep these four records distinct:

- The product file pins composition and defaults. The signed payload publishes availability and binds each product to its scope rules, executable inventory, allowed sources and recovery paths. The local plan records the actual source and target.
- The saved plan says what exact actions were reviewed for one target cluster and carries the canonical digest.
- The installation record says what product state is last committed.
- The run journal and Leases say what operation is in progress, what is durable, and who may mutate next.

For administrator-facing behavior, see the [fresh-install interface](cli/cli-interface.md#install-a-product), [upgrade interface](cli/cli-interface.md#rhai-upgrade), and [migration checkpoints](cli/cli-interface.md#migration-checkpoints).
