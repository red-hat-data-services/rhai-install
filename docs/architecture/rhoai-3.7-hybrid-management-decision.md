---
title: Earlier RHOAI 3.7 Hybrid Management Proposal
status: historical draft
date: 2026-12-08
role: superseded transition proposal
---

# Earlier RHOAI 3.7 hybrid management proposal

> **Direction update, 2026-12-15:** This is no longer the current 3.7 proposal. [ADR 0004](../adr/0004-product-scoped-installation.md) sets a target with no RHAI Operator, module operators, or replacement meta-operator. The current [pilot](../pilot-proposal.md) starts with Model Serving, xKS Inference Serving, and xKS Agent Sandboxing bundles. A late-January 2027 checkpoint will decide whether 3.7 needs a time-bounded Option A bridge that removes the RHAI Operator and RHAI's OLM installation path while temporarily retaining module operators. The analysis below is preserved because its ownership, qualification, recovery, and cleanup constraints remain useful if any hybrid bridge is reconsidered.

Project-wide terminology follows the [shared glossary](../glossary.md); this document's [Terminology](#terminology) section adds transition-specific terms.

## Earlier proposed decision

Fresh RHOAI 3.7 installations and installations upgraded to 3.7 use the same supported hybrid component graph:

- Components that have completed installer integration are installed and managed through the new `rhai` architecture.
- Components that have not completed migration remain managed by the RHOAI modular operator installed through Operator Lifecycle Manager (OLM).
- One signed product release defines the component versions, manager assignment, compatibility constraints, support levels, and complete qualified graph.
- `rhai` is the product-level installation, planning, status, upgrade, diagnosis, and support interface across both manager types.

RHOAI 3.7 therefore has one supported management profile containing two manager types. It does not define an all-OLM profile for fresh installations and a different hybrid profile for upgrades.

The product may migrate additional component groups in 3.8, 3.9, or later releases. The RHOAI operator remains installed until no supported component or transition depends on it.

## Why this model

Using the same target graph for fresh installation and upgrade avoids two materially different RHOAI 3.7 products. Product version, hardware variant, and component selection identify one manager assignment rather than requiring installation history to select an additional management profile.

The approach costs more during the 3.7 implementation because the new installer must coordinate Helm-managed and OLM-managed components immediately. It reduces later cost by giving fresh and upgraded installations the same:

- Component ownership map.
- Release and security-update path.
- Status and diagnostic model.
- Support procedures.
- Source graph for future component migrations.
- Expected steady state after installation or upgrade.

The alternative would require separate all-OLM and hybrid qualification for the same product version. When combined with CPU, accelerator, platform, configuration, and upgrade-source variants, that additional management-profile dimension would substantially increase the release and support matrix. It could also require migrated components to receive fixes through both their old OLM packaging and their new independently releasable packaging.

## Terminology

**Hybrid component graph** means one product installation in which different components have different declared managers.

**OLM-managed component** means a component still reconciled by the RHOAI modular operator whose installation and upgrade are mediated by OLM.

**Installer-managed component** means a component whose installation lifecycle has moved to the new architecture. It may still contain its own scoped runtime controller.

**RHOAI OLM resources** means the RHOAI Subscription, ClusterServiceVersion, catalog references, and related product-specific resources. It does not mean the cluster's OLM services or resources belonging to other operators.

The term “dual support” describes the temporary presence of two manager types within one qualified product graph. It does not mean that customers choose between two interchangeable RHOAI 3.7 installation architectures.

## Release representation

The RHOAI 3.7 release record assigns one lifecycle manager to every component. The final schema remains an open design item, but its semantics must be equivalent to:

```yaml
productVersion: 3.7.0
components:
  kserve:
    manager:
      type: rhai
  dashboard:
    manager:
      type: rhoai-operator
      subscription: rhods-operator
  workbenches:
    manager:
      type: rhoai-operator
      subscription: rhods-operator
```

Manager assignment is part of the immutable product release. It cannot vary according to whether the installation is fresh or upgraded. A z-stream may update qualified artifacts within the release policy, but moving ownership between manager types is a planned product transition with an explicit recovery contract.

CPU and accelerator variant manifests materialize artifacts for this common component graph. They do not silently select a different manager assignment. Each installation record pins the parent-release, variant-manifest, and promotion-record digests, the resolved component artifacts, and the observed manager of every component. [Independent variant promotion](independent-variant-promotion-decision.md)

## Fresh 3.7 installation

`rhai install` is the product-level entry point. It plans and coordinates both sides of the graph:

1. Discover cluster capabilities, including the OLM APIs required by the transitional graph.
2. Resolve one signed 3.7 parent release and one promoted hardware-variant manifest.
3. Install shared prerequisites in dependency order.
4. Create or reuse only the RHOAI-specific OLM resources needed for the legacy component set.
5. Configure the modular operator to manage only its assigned components.
6. Install the migrated components and their scoped controllers through the new path.
7. Verify field ownership and prove that the modular operator does not reconcile migrated resources.
8. Run component, integration, and workload checks across the complete graph.
9. Record one committed RHOAI 3.7 installation after the entire graph passes.

A migrated component is never first created under modular-operator ownership during a fresh installation. This avoids an unnecessary ownership handoff. The modular operator must nevertheless support a durable component allowlist, denylist, externally-managed mode, or equivalent contract so that installation and later OLM upgrades cannot activate migrated reconcilers.

### Fresh-install failure and recovery

A fresh installation has no earlier RHOAI release to restore. Its pre-commit recovery contract therefore differs from an upgrade:

- Retry or resume idempotently from the durable journal.
- Remove product resources created by the failed plan when clean rollback is supported.
- Preserve reused shared services, customer-owned resources, and pre-existing OLM resources.
- Remove a RHOAI Subscription, catalog reference, namespace, or OperatorGroup only when the plan created it, it is exclusively owned by this installation, and deletion is declared safe.
- Never interpret cleanup as authorization to remove cluster OLM.

The plan must describe this as failed-install cleanup or uninstall, not as restoration of an earlier product release.

## Upgrade to 3.7

An upgrade from an all-OLM source release reaches the same graph through ownership transfer:

1. Pin the source operator and all artifacts required for recovery.
2. Validate that the source operator supports the required non-destructive fencing mechanism.
3. Prepare target charts, controllers, APIs, and migration artifacts.
4. Fence the source reconcilers for the component group moving to `rhai`.
5. Transfer fields, resources, configuration, and data according to the component migration contracts.
6. Keep the RHOAI operator active for its remaining assigned components.
7. Verify migrated and retained components as one product graph.
8. Record the installation-level `verified` checkpoint, then commit or pause for an explicit decision according to the approved plan.

Before commit, an in-place recovery path restores the complete supported source ownership graph. After commit, the hybrid RHOAI 3.7 graph becomes the source state for the next upgrade. Individual components do not commit independently within one customer upgrade operation.

## Manager boundaries

The release and component contracts must identify:

- The manager for every component, resource, and Server-Side Apply field.
- Shared resources with exactly one writer.
- Read-only observation permitted across manager boundaries.
- Dependencies that cross the boundary.
- Webhook, CRD, certificate, and finalizer ownership.
- The mechanism that prevents the modular operator from recreating or modifying migrated resources.
- The behavior of an OLM upgrade of the modular operator while migrated components remain disabled.

The installer must block a plan when it cannot establish one writer for every affected resource. Process boundaries alone do not prove ownership isolation.

## Status, health, and support

`rhai status` presents one RHOAI installation and reports the manager of each installer-managed or operator-managed component. Product readiness and support are evaluated against the complete release-record graph, not independently by each packaging system.

`rhai doctor` and the support bundle aggregate evidence from both paths while respecting component ownership and redaction rules. They include:

- Product and variant identity.
- Component versions, digests, and managers.
- RHOAI Subscription and operator status when legacy components remain.
- Helm release and scoped-controller status for migrated components.
- Cross-manager dependency, ownership, and health checks.
- The run journal and recovery state for installation or migration operations.

Support documentation must not require administrators to infer which subsystem owns a failing component. The release record and installation record provide that answer.

## OLM messaging and cleanup boundary

Customer-facing text must distinguish removing RHOAI's dependency on OLM from removing OLM itself.

During the hybrid period, plans and status should use wording equivalent to:

```text
RHOAI operator     retained; manages Dashboard and Workbenches
Migrated managers  rhai manages KServe
Cluster OLM        retained; unrelated operators are unaffected
```

When the final RHOAI component leaves the modular operator, cleanup should use wording equivalent to:

```text
RHOAI OLM resources  eligible for product-specific cleanup
Cluster OLM           retained
Other operators       unaffected
```

`rhai` must never remove or disable cluster OLM services, OLM CRDs, shared catalogs, shared OperatorGroups, or resources belonging to unrelated operators. It may remove a RHOAI-specific Subscription, ClusterServiceVersion, catalog reference, namespace, or OperatorGroup only when ownership is unambiguous, no remaining RHOAI component depends on it, no unrelated operator shares it, and the reviewed plan lists the exact resource.

Documentation must say “RHOAI no longer uses OLM for these components” or “remove the RHOAI operator's OLM resources,” not simply “remove OLM.”

## Security and z-stream releases

Security fixes continue to ship in product z-streams. A 3.7 z-stream resolves the affected component through its assigned manager:

- An installer-managed component receives its qualified chart, image, controller, or dependency update through the new path.
- An operator-managed component receives its qualified update through the RHOAI operator and OLM path.
- A fix that changes a shared contract includes the required transitive closure across both manager types.

The plan must explain direct, transitive, and retained components and must prove that unrelated components are neither applied nor restarted. A z-stream does not change manager assignment unless the release explicitly defines and qualifies an ownership migration.

## Qualification implications

RHOAI 3.7 qualification must cover two journeys that converge on the same target:

- Fresh installation directly into the hybrid graph.
- Upgrade and ownership transfer from every supported OLM source into that graph.

Required tests include:

1. Clean installation ordering across Helm and OLM dependencies.
2. Failure and resume after every durable stage.
3. Fresh-install cleanup without deletion of reused or cluster-owned resources.
4. Upgrade rollback that restores the complete source ownership graph before commit.
5. Modular-operator upgrades that leave migrated components untouched.
6. Prevention and detection of dual reconciliation.
7. Status, diagnosis, and support collection across both manager types.
8. Security z-streams affecting an installer-managed component, an operator-managed component, and a cross-boundary dependency closure.
9. CPU, accelerator, proxy, disconnected, FIPS, and representative OpenShift variants.
10. Direct and GitOps execution reaching equivalent resources, owners, installation records, and support state.

Although fresh installation and upgrade require different recovery tests, they must converge on the same artifact digests, manager map, configuration, health conditions, and supported workload behavior.

## Disconnected environments

The mirror inventory for RHOAI 3.7 includes the transitive artifacts required by both paths:

- Product release, variant, signature, and promotion artifacts.
- Helm charts, component images, controllers, CRD lifecycle artifacts, and verification Jobs.
- The pinned RHOAI operator bundle, catalog content, and operand images required for the operator-managed component set.
- Source artifacts required for an eligible upgrade rollback.

The plan labels each artifact as target, rollback, or both. It must block before mutation when any required digest is absent. Removing public egress must not cause OLM to select a different RHOAI operator build than the release record specifies.

## GitOps implications

A GitOps installation renders the same hybrid plan. The owning GitOps application may reconcile declarative RHOAI Subscriptions and installer-managed resources, while finite Jobs perform gated migration, verification, and commit stages. The design must prevent GitOps from:

- Re-enabling migrated components in modular-operator configuration.
- Pruning operational Leases, journals, or temporary recovery artifacts.
- Applying a migrated resource concurrently with a component controller or installer stage.
- Removing retained RHOAI OLM resources before the final legacy component migrates.

The installation record identifies the GitOps application, modular operator, component controllers, and installer fields without treating them as competing product owners.

## Portability implication

The complete RHOAI 3.7 hybrid graph requires the OLM capabilities used by its remaining legacy components. This is a transitional platform requirement and must be declared by the release record rather than hidden in installer code.

A Kubernetes distribution without those capabilities cannot install the complete 3.7 graph unless a separately qualified implementation supplies the legacy component lifecycle. The portable end state is reached only when every selected component has left the modular-operator path or an equivalent portable manager exists. The installer must report this capability gap before cluster mutation.

## Transition beyond 3.7

Each later product release publishes its manager map and may migrate another qualified component or atomic dependency group. For example:

```text
3.7  first supported hybrid graph
3.8  additional component groups move to rhai
3.9  final legacy group moves; RHOAI-specific OLM cleanup becomes eligible
```

The exact releases and component groups are planning inputs, not promises in this decision. The modular operator can be retired only when:

- No supported component or rollback path depends on it.
- All supported source releases have a qualified forward path.
- RHOAI-specific cleanup is ownership-safe and independently tested.
- Status, diagnosis, support, disconnected, and GitOps workflows no longer depend on its APIs.
- Customer documentation explicitly states that cluster OLM remains available to other operators.

## Consequences

### Positive

- Fresh and upgraded 3.7 installations converge on one supported component graph.
- Migrated components use the new release path immediately for all new customers.
- Future migrations start from one known manager map.
- Product version does not conceal two installation-history-dependent architectures.
- Support, z-stream, and compatibility behavior avoid a second all-OLM profile.
- The transition exercises the destination architecture before every component has migrated.

### Negative

- `rhai install` must orchestrate and diagnose both Helm and OLM in 3.7.
- The modular operator requires a durable and testable partial-management contract.
- Disconnected inventories and GitOps plans include both packaging systems.
- Full portability is constrained until the remaining OLM-managed components migrate.
- Fresh-install cleanup and upgrade rollback require different recovery contracts.
- Cross-manager ownership, dependency, and health testing becomes a release gate.

## Readiness gates for offering fresh 3.7 installation

Fresh 3.7 installation must not ship until:

1. The release record assigns every component and shared resource to one manager.
2. The modular operator can start with migrated reconcilers durably disabled without deleting or recreating their resources.
3. Operator upgrades preserve that disabled state.
4. Fresh direct and GitOps installations converge on the qualified hybrid graph.
5. Failure cleanup preserves cluster OLM, unrelated operators, shared infrastructure, and customer resources.
6. Status, diagnosis, support bundles, disconnected mirroring, and security updates cover both manager types.
7. The complete graph passes representative workload tests.
8. Customer-facing output names the exact RHOAI OLM resources affected and states that cluster OLM remains installed.

If these gates do not pass, the product must delay the fresh 3.7 hybrid installation path rather than silently publish a different all-OLM management profile under the same assumptions.
