---
title: "ADR 0005: Separate OLM-to-Helm conversion from product upgrades"
status: proposed
date: 2026-12-16
role: architecture decision record
---

# ADR 0005: Separate OLM-to-Helm conversion from product upgrades

This record proposes that moving an existing OLM-managed installation to installer-managed Helm is a separate, management-only operation rather than one step inside a product upgrade. A customer upgrades to the transition product version through the existing OLM path, converts management to Helm within that same product minor, and performs subsequent product upgrades through Helm. The illustrative journey is `3.6 OLM → 3.7 OLM → 3.7 Helm → a later qualified Helm product release`; `3.7` names an example, not a delivery commitment. Conversion is management-only for running application workloads; [ADR 0010](0010-standardize-certificate-management.md) defines the one qualified exception, limited to certificate and trust configuration of explicitly identified product control planes.

Terminology follows the [shared glossary](../glossary.md). Like every decision record in this repository, this is a draft under broader review. The terms **must**, **should**, and **may** below describe the proposal reviewers are being asked to ratify.

## Proposed decision

### Treat conversion as its own operation

A **management conversion** is a planned, verified handoff of lifecycle ownership for one installation from the OLM-managed product release to the installer-managed Helm composition within the same product minor. It changes which machinery manages the installation; it does not upgrade the product.

Three operations therefore stay separate, each with its own plan, verification, and recovery contract:

1. **OLM product upgrade** — reaching the transition product version through the existing supported OLM mechanism. `rhai` neither performs nor replaces this path.
2. **Management conversion** — the handoff defined by this record.
3. **Helm product upgrade** — any later product upgrade through the installer, after conversion is committed.

### Qualify conversion pairs within one product minor

The source product release and the target product release must share the same product **major.minor** version; the patch need not match. Same-minor matching is a necessary precondition, never sufficient support: a candidate pair is admitted only through an explicit qualification that binds:

- The exact source product release and the observed live installation state it must accept, including supported customization.
- The signed payload, exact target product digest, qualification attachment and rule listing this exact handoff. An optional runtime update is a separate operation.
- The complete workload inventory. Installed components must match the target product bindings and executable digests. The signed handoff must explicitly allow retention of each installed runtime.

A runtime may differ from the product default only when the handoff qualifies its exact installed identity. Conversion preserves that selection. If a target pin would change a controller or another workload, reject the pair before writes. Product and runtime updates require separate operations.

### Change management, not workloads

A qualified conversion preserves the deployed product workloads. All retained components keep their exact component-release identities and executable digests, data, APIs, and stable endpoints. Running application workloads additionally keep their effective configuration, including trust inputs, and receive no conversion-induced version change, rollout, recreation, or restart — directly or through shared Secrets, ConfigMaps, or controller reactions. A candidate requiring any of these is not eligible under this contract; it needs a product upgrade with its own qualification and recovery boundary.

One narrow exception is defined by [ADR 0010](0010-standardize-certificate-management.md): a qualified conversion may change certificate and trust configuration for explicitly identified product control planes — controllers and webhooks — and roll those control planes when the change requires it. A control plane is eligible only when its controller or webhook process is architecturally separate from, and does not itself serve, application data-plane traffic; a component that mixes the two roles is treated as a running application workload. Their component-release identities and executable digests stay unchanged, and the exception is not a product upgrade or general reconfiguration permission. Each qualified conversion names the eligible control-plane objects and the protected workload resources and trust inputs; ambiguous or unsafe classification blocks or defers the change.

Management machinery — OLM Subscriptions, the RHAI Operator, and module operators — may be replaced or removed only through the qualified handoff, with fencing, explicit ownership transfer, and non-destructive finalizer and owner-reference handling.

Conversion must not conceal a product transition. Topology redesign, product splitting, component replacement, API or storage-version changes, and application-data migration are excluded from this contract. A source state whose selection the target edition cannot express with retained identities blocks before mutation rather than being silently approximated.

### Keep an in-place return path before and after commit

Pre-commit rollback for the conversion run is unchanged: it is `in_place`, restores the pinned OLM source as manager against current cluster state, and proves source reconciliation before reporting `rolled_back`.

After a successful conversion commit, the proposal additionally supports an explicitly planned **conversion return**: a reverse management handoff that restores the pinned OLM source as manager of the unchanged installation. Conversion return is not a generic `helm rollback`, not a product downgrade, and not the reopening of a completed run. It must not restore application data or lose accepted writes. Ordinary workload activity and accepted data writes during the return window do not close eligibility.

Single-writer enforcement applies in both directions: OLM source writers remain inactive while Helm manages, and a return re-fences the Helm managers before re-enabling the source.

### Bound the return window

Conversion-return eligibility opens when conversion commits and closes at the earlier of the next managed-state-changing Helm operation, such as a product upgrade or reconfiguration, or the end of the qualified OLM return-support period for the pinned source release. A runtime update closes the window at the first managed-state change, even if later rolled back. Preview, approval, Git staging, reads and no-op operations leave it open.

The conversion plan shows both closing conditions before approval. The plan for any operation that would close the window must disclose that it ends conversion-return eligibility and must use that operation's own declared recovery contract. The exact commands, records, and state machine for conversion return remain deferred (see [Deferred decisions](#deferred-decisions)).

### Retain recovery content, not a second manager

The pinned source artifacts, source-compatible APIs and configuration, and the ownership and recovery information needed to reconstitute the OLM source must remain available throughout the return window, including disconnected availability where that mode is offered. Cleanup after conversion commit must not destroy returnability early.

Retained recovery content is not permission for a live privileged assembly controller and never justifies simultaneous managers. This record does not reintroduce the OLM installation chain into the target architecture.

### Keep the policy release-neutral

`3.7` is illustrative only. The transition product version, its supported patches, platforms, and component set, the dual-edition availability and maintenance window, and the shipping schedule require a separate release decision. This record commits neither to a dual-edition `3.7` nor to a hybrid bridge.

## Decision drivers

- A combined OLM-to-Helm handoff and minor-version upgrade couples two major changes in one run, leaving no attributable failure boundary and no independently verifiable recovery claim.
- Workload continuity is directly observable when management and, at most, the qualified control-plane certificate changes permitted by [ADR 0010](0010-standardize-certificate-management.md) change: probes and digest comparison can prove that no running application workload moved.
- Retaining installed component identities removes chart-version skew as a conversion variable.
- Customers commit more readily when a qualified return to OLM exists after the commit point, not only before it.
- The existing recovery machinery defines `in_place` per transition; a post-commit return is a bounded, explicit extension rather than a blanket rollback promise.

## Alternatives considered

### Combine conversion with the next product upgrade

Rejected: one operation would carry both an ownership handoff and workload upgrades, collapsing two recovery boundaries into one and making the transition product version the forced convergence point of both editions.

### Restrict conversion to an exact patch match

Rejected as unnecessarily narrow: the real invariant is the retained component identities, not the product version string. A later patch that pins the same workload identities is equally safe, and a release decision remains free to restrict a specific pair to an exact patch.

### Offer only pre-commit rollback or forward-only recovery

Rejected: a bounded post-commit return is what makes conversion committable for cautious customers, and it qualifies alongside pre-commit rollback instead of replacing it.

### Use a hybrid bridge in the transition release

A bridge would require a separate release decision under [ADR 0004](0004-product-scoped-installation.md#treat-migration-as-a-product-transition). This proposal selects none.

## Consequences

### Positive

- Each operation changes one thing — for conversion, management plus only the qualified control-plane certificate changes permitted by [ADR 0010](0010-standardize-certificate-management.md) — and has one verification story and one recovery boundary.
- Conversion failure is diagnosable: either management did not transfer, workloads provably did not change, or a control-plane change fell outside its qualified certificate closure.
- Customers can rehearse conversion and still return to OLM after committing.
- Later Helm product upgrades start from a clean, Helm-managed baseline with retained, qualified workload identities.
- Qualification of the retained workload set reuses evidence the editions already produce.

### Negative

- The transition minor requires a qualified dual edition: OLM and Helm editions of its qualified product versions must be built, tested, and supported, including the qualified conversion pair and its reverse.
- The Helm edition must qualify retention of every installed workload identity it may adopt, including customized and drifted states, rather than re-rendering defaults.
- Recovery content must be retained through the return window, constraining cleanup and disconnected mirroring.
- Customers perform more steps: upgrade through OLM first, convert separately, then upgrade through Helm.
- Return-window bookkeeping and disclosure add installer state and interface work.

## Required proof

This proposal is ready for adoption only when validation shows:

1. An explicitly qualified same-minor pair converts and returns with unchanged workload versions, APIs, and endpoints, and with unchanged effective configuration and no conversion-induced rollout, recreation, or restart of running application workloads. Control-plane certificate and trust changes appear in the plan, match the qualified closure declared under [ADR 0010](0010-standardize-certificate-management.md), and are verified against it. A same-minor pair that requires workload changes, and a cross-minor conversion attempt, both fail before mutation.
2. Independent workload probes and object, template, and artifact comparisons cover preparation, handoff, commit, ordinary accepted activity and data writes, and conversion return. The evidence distinguishes workload continuity from lifecycle-manager health.
3. Separate pre-commit rollback and completed-conversion return rehearsals restore the pinned OLM source against current data and prove reconciliation of a controlled change, not merely operator pod readiness. Return after ordinary certificate renewal during the open return window restores usable source control-plane issuance and trust without expired certificate material and without changing protected workload trust inputs.
4. Interruption and retry in both directions preserve single-writer ownership and recover without garbage-collecting retained resources; repeating a completed action is safe.
5. Conversion return remains possible after allowed cleanup and a delay with normal workload activity, and disconnected return is proven where that mode is offered. An eligible read or no-op preserves returnability, the qualified return-support period and its end are disclosed before conversion approval, and the next managed-state-changing Helm operation discloses that it closes the window and names its own recovery contract.
6. The reverse handoff passes the existing migration test-matrix checks: a regular user's workload probe runs through interruption and recovery, customer CRDs, custom resources, and accepted writes survive, and — for a GitOps-managed installation — a sync triggered after the OLM source resumes proves it is the sole writer and that retained resources survive pruning.

## Relationship to existing work

[ADR 0004](0004-product-scoped-installation.md) defines the target ownership model. [ADR 0009](0009-product-composition-and-release-model.md#runtime-selection) distinguishes pinned defaults from optional runtime selections. The handoff preserves each installed selection even if a newer version is available under [ADR 0006](0006-independent-variant-promotion.md). [ADR 0003](0003-helm-orchestration-and-journal.md) governs ownership stages, stable deployer identities and the installation-level commit.

It narrows and extends the existing migration material rather than superseding it. The [installer architecture](../architecture/installer-architecture.md) describes post-commit recovery as forward repair or restore; this record adds the bounded conversion-return exception for the conversion operation only, and the [component migration design](../architecture/modular-operator-component-migration.md) keeps its commit-point semantics for the conversion run itself.

The [local mock](../../cmd/rhai/README.md#rehearse-olm-handoff-and-recovery) illustrates discovery, conversion, pre-commit rollback and post-commit return. Its commands, fixture pair and dates are examples. The [pilot migration lane](../pilot-proposal.md#5-exercise-the-openshift-ai-migration-lane) defines the live evidence needed to qualify a pair.

## Deferred decisions

- The exact commands, records, and state machine for conversion return.
- Which source states and drift levels are eligible, and which are blocked.
- Retention period and storage for pinned source artifacts and recovery content, and the disconnected mirroring scope.
- The transition product version, its patches, platforms, component set, and the dual-edition maintenance window — a separate release decision.
- Whether a specific qualified pair is additionally restricted to an exact patch match.
- DSC and DSCI handling during conversion, which inherits the decision the component migration design still owes.
