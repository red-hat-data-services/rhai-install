---
title: "ADR 0003: Orchestrate component chart deployments and derive live status"
status: proposed
date: 2026-12-15
role: architecture decision record
---

# ADR 0003: Orchestrate component chart deployments and derive live status

The shared `rhai` core turns the qualified product selection into an ordered set of chart deployments. Direct mode uses native Helm releases. GitOps uses independently reconcilable applications. The installer reads current status from the owning deployer and live workloads. The run journal records facts the cluster cannot reconstruct. See the [shared glossary](../glossary.md) for terminology.

## Proposed decision

Orchestrate independently targetable chart deployments, and read current status from their owning deployer and the cluster.

- Each component release normally publishes one primary chart. Give each independently targetable deployment one stable identity, a native Helm release in direct mode or an independently reconcilable application in GitOps. A source inside a multi-source application cannot sync, report health, retain history or prune independently. Consumer charts reference shared providers and omit the objects those providers own. Reserve coordination charts for components that share ownership, release cadence, health and recovery and must always change together.
- Resolve the selected product, features, bindings and applicable runtime defaults using the [release records](../architecture/product-composition-and-release-metadata.md#how-to-resolve-a-component). Check every selection, change and recovery path against that product's signed scope rules before writes. No bundle custom resource or aggregate controller is needed.
- The shared core resolves every selected bundle together into one qualified graph and executes the resulting deployments in dependency order: a prerequisite's required checks complete before its dependents start, and independent deployments need not wait for one another. In direct mode, qualified chart-local hooks may participate in that deployment's lifecycle. In GitOps mode Argo CD owns the chart resources. An administrator or CI runner uses the same finite executor as direct mode for explicit, idempotent lifecycle steps. See [GitOps execution](../cli/cli-automation-and-recovery.md#gitops-execution). Cross-component orchestration, CRD transitions, data and ownership migration, and product recovery remain explicit installer stages in both modes.
- Resolve a shared dependency once under one owner. The publisher checks every consumer's constraints against the product pin. The installer verifies that exact binding or checks the signed requirements for a customer-owned provider under its existing owner. Block incompatible live state or uncertain ownership before writes.
- Keep installer-managed providers within one installation. Block a second installation from adopting or sharing one. The [cross-product patch experiment](../architecture/variant-promotion.md#shared-provider-patches) is deferred. Products may consume the same customer-owned infrastructure under its existing owner.
- Journal the approved plan, checkpoints, migration results, historical verification evidence, recovery and commit, artifact references and Lease epochs. Read direct-mode state from Helm and live resources. In GitOps mode read application identity, source revision, observed sync and live resources. Reconcile these observations with the journal before resume, rollback or commit.
- Leases coordinate executors. A stale runner can still issue a Helm write after its last check. On detected loss stop issuing writes. Before [takeover](../architecture/installer-architecture.md#lease-loss-and-takeover), establish exclusion of the old writer and reconcile outstanding requests.
- The installation record is the committed product identity for ordinary operations. A migration to several products uses one [aggregate transition record](../architecture/installer-architecture.md#aggregate-commit) for the commit and epoch until every record is finalized. Deployer state alone cannot establish product identity.
- A long-running controller or companion is optional and permitted only for one named continuous product-domain duty with declared resource and field ownership and narrowly scoped RBAC. It never connects to a `FeatureBundle` custom resource, installs or upgrades another controller or product, sequences upgrades, or takes lifecycle ownership of customer-owned infrastructure. Product status surfaces and support tooling derive product-specific status on demand from the owning deployer, installation and provider records, and live resources; a companion is not required for status aggregation.

## Context and decision drivers

[ADR 0009](0009-product-composition-and-release-model.md) defines which choices the product allows. [ADR 0006](0006-independent-variant-promotion.md) defines how the publisher makes qualified choices available. This record governs execution and recovery.

For direct execution, Helm's own mechanics determine the useful chart boundary. An umbrella chart renders its enabled dependencies as one flat object set under one parent release: a single revision history, and hooks that run on the parent release's timeline. Subchart `pre-install` and `post-install` hooks are still hooks — Helm orders them by weight, resource kind, and name within each lifecycle event — but they belong to the parent release, not to the component that declared them. What the installer needs for progress, verification, and recovery is a sequence of facts per independently targetable deployment. For two deployments, A and B, where B depends on A: A's pre-install jobs, then A's resources, then A's post-install checks, then B's. A merged timeline interleaves hooks from unrelated deployments behind global weights, with no boundary saying which deployment a failed hook belongs to or which prerequisites actually completed. GitOps preserves the same lifecycle boundary through an independently reconcilable application identity and explicit stages rather than requiring native Helm records or hook semantics.

The [Helm packaging experiment](../../examples/helm-feature-releases/README.md) recorded the shared-dependency failure mode on a live cluster: two feature releases, rendering the same base object, conflict on Helm ownership, and a combined chart stores the same object twice under one release. Shared dependencies need one lifecycle owner whose consumers do not also render its objects — which is a resolution problem, not a chart-structure problem. The experiment also recorded a cost of per-release ownership: repeating `helm upgrade --install` on an unchanged chart with the identical digest and values still advances the Helm revision, so the executor must detect the no-op rather than re-apply an unchanged dependency.

The journal question follows from the same principle in reverse. Helm already stores what it knows about each release in the cluster — normally as Secrets in the release namespace — and the workloads themselves say whether they are healthy. Duplicating either into the journal creates a second mutable truth that drifts on the first missed update, while the facts the cluster cannot reconstruct — what was approved, which checkpoint was reached, what a migration actually did — are exactly the facts that must survive.

Meanwhile, multiple feature bundles selected together must resolve as one graph: the union of their requirements, each shared dependency deduplicated under one owner, each release ordered relative to its dependencies. That resolution is a resolver problem the umbrella chart cannot express, because Helm dependency edges cannot carry product qualification, provider policy, or recovery contracts.

## Options considered

### One umbrella chart per product or per feature bundle

Helm renders the whole selection as one release: one command, one revision history, one values funnel. Rejected: the per-component sequence of lifecycle facts disappears into one release-scoped hook timeline; shared dependencies clash with standalone owners or get silently duplicated; every bundle change rewrites the shared revision history; and the chart becomes a second composition authority beside signed release metadata.

### One generated convenience chart over the resolved graph

Render the resolver's output into one chart per operation, keeping release metadata authoritative. Rejected as machinery: generation recreates the umbrella's single timeline — the resolver's per-component ordering and gates exist only until Helm flattens them into one release — and a generated artifact invites direct installation outside the reviewed plan.

### Independently targetable chart deployments orchestrated by the installer

The resolver computes the qualified graph from all selected bundles. Direct mode applies each independently targetable chart deployment as its own Helm release; GitOps mode gives it an independently reconcilable application identity without fabricating a Helm release. Both derive status from their owning deployer plus live resources. Chosen: this is the only shape that keeps declared lifecycle boundaries, single-owner shared dependencies, and a journal that stays authoritative for what only it can know.

## Why independent, orchestrated deployments

A stable identity makes failures and recovery attributable to a deployment. Resolving all bundles together lets the installer detect conflicting requirements before writing anything. Live status avoids duplicating deployer state in the journal. If observations are incomplete, report the missing evidence. The installer remains responsible for ordering, readiness checks, partial failures and verification across deployments.

## Consequences

### Positive

- Each deployment reports its own progress, verification and recovery. A failure identifies the component and its deployer.
- Shared dependencies install once under one owner; consumer releases omit the shared objects, so ownership clashes do not occur when that discipline holds — component review must verify it, since nothing structural stops a consumer chart from rendering the object anyway.
- The publisher rejects conflicting managed pins before publication. Planning rejects incompatible live providers before mutation.
- The journal stays small, durable, and authoritative for approvals, checkpoints, migration results, and recovery decisions; nothing in it can drift out of sync with the cluster, because nothing in it restates current cluster status.
- One approved plan has one commit point. A migration to multiple products commits all affected records through the [aggregate decision](../architecture/installer-architecture.md#aggregate-commit).
- Direct and GitOps execution preserve the same qualified lifecycle boundaries while using deployer-specific ownership: native Helm releases in direct mode and independently reconcilable application identities and customer-run lifecycle steps in GitOps mode.

### Negative

- The installer must implement dependency-ordered orchestration, readiness gating, and partial-failure recovery as first-class machinery, where an umbrella chart would defer them to Helm's single timeline.
- A partially applied multi-deployment operation is a normal intermediate state; reconciliation against the owning deployer and live resources is required before any resume.
- More deployer identities to inventory, diagnose, and support than a single umbrella deployment; tooling must aggregate their live state into the product view.
- In direct mode, status and diagnostic surfaces may need read access to Helm release storage — normally Secrets — in recorded release namespaces. That credential-adjacent access must be on demand, installation-scoped, least-privileged, and redacted. GitOps status uses the recorded application, source revision, and sync identity and does not require Helm Secret access when no native release exists.
- Chart-local hooks are only as safe as their charts and deployer semantics; the explicit-stage rule for cross-component and GitOps imperative work must be enforced in review, not assumed from packaging.
- Optional controllers must remain bounded: without one named continuous product-domain duty and declared ownership, they must not ship.

## Adoption conditions

- The resolver enforces ordering and gates: a prerequisite satisfies its dependents' gate when its required checks pass — whether it ran in this operation or was an unchanged no-op whose live deployer state and health already meet the resolved version and configuration. A prerequisite that does not run because an upstream deployment failed or was blocked is skipped, and a skipped or failed prerequisite blocks its dependents; nothing flattens independently targetable sequences into a shared timeline.
- Prove two features in one installation reuse one provider without duplicate writes. Reject conflicting managed requirements before publication and a mismatched live provider before writes. Disabling one feature leaves the other working. Reject an attempt to share an installer-managed provider across installations.
- Skip unchanged deployments. Verify that Helm revisions, GitOps sources and unrelated workloads stay unchanged during a product patch. Simulate a runner pausing after the Lease check and prove that recovery accounts for a late write.
- The journal never becomes a status cache: reads of current direct-mode Helm state or GitOps application, source-revision, and sync state and workload health go to their live authorities, and every resume, rollback, or commit reconciles journal milestones against fresh observations before acting.
- Helm release payloads, which may contain credentials, are never copied into journals, plans, support bundles, or documentation examples.
- A Helm release reaching `deployed` is treated as Helm's record of its own operation — never as workload health, verification, or a product commit.
- Controllers or companions that ship name one continuous product-domain duty, keep bounded RBAC-enforced resource and field ownership, do not own customer infrastructure, and are re-reviewed at every product release qualification.
- The status surfaces that read live state are qualified against the failures the old module conditions caught, before any surface relies on them.

## Relationship to existing work

[ADR 0004](0004-product-scoped-installation.md#assign-deployment-ownership) defines the ownership boundaries the installer enforces. The [approval and recovery contract](../cli/cli-automation-and-recovery.md) governs execution, fencing, checkpoints and commit. The installer reads current status from the deployer and live workloads throughout recovery.

## Deferred design work

This record decides the machinery, not its implementation. Helm client or SDK integration, release storage driver, deployer-identity naming and namespace layout, values normalization, whether independent deployments execute concurrently or serially, retries and timeouts, the journal's schema, and the resolver's algorithms remain open implementation decisions. The [CLI implementation language decision](0007-cli-implementation-language.md) already identifies the official Helm Go SDK as the supported direct-mode integration path; this record does not decide it.
