---
title: "ADR 0003: Orchestrate component Helm releases and derive live status"
status: proposed
date: 2026-12-15
role: architecture decision record
---

# ADR 0003: Orchestrate component Helm releases and derive live status

This record proposes the exact machinery that turns selected feature bundles into installed components, and the boundary between live cluster state and durable operation history. The installer — the `rhai` CLI through its shared core — resolves feature-bundle metadata into one qualified graph and orchestrates each component chart as its own Helm release, in dependency order. Current status is derived from the live cluster: Helm state from live release records and workload health from live resources. The run journal records only what the cluster cannot reconstruct. This record also removes the `FeatureBundle` custom resource that [ADR 0001](0001-migration-options.md) proposed as a runtime-companion projection surface. Terminology follows the [shared glossary](../glossary.md). Like every document in this repository, it is a draft under broader review; nothing here is accepted architecture until review ratifies it.

## Proposed decision

Orchestrate independent per-component Helm releases, and read current status from the cluster.

- A component's primary chart is applied as its own Helm release with its own revision history, hooks, and readiness checks. Feature bundles never become umbrella charts: a small coordination chart is a rare, explicitly justified exception for components that are genuinely inseparable — a shared owner, release cadence, compatibility boundary, health boundary, and recovery boundary.
- Feature bundles remain composition metadata in the parent product release: they select component releases and dependencies and are consumed by the resolver. There is no `FeatureBundle` custom resource and no replacement aggregation API. Every input the machinery consumes is a digest-pinned OCI artifact — the parent product release that carries the bundle definitions, and the component charts it selects.
- The shared core resolves every selected bundle together into one qualified graph and executes the resulting releases in dependency order: a prerequisite release's hooks and required checks complete before its dependents start, and independent releases need not wait for one another. Ordinary chart-local hooks remain valid primitives; cross-component orchestration, CRD transitions, data and ownership migration, and product recovery remain explicit installer stages.
- A shared dependency resolves once, under one qualified provider and lifecycle owner. Every consumer's constraint — an exact pin included — binds the selection. Requests compete when the consumers' version requirements — defaults, ranges, or exact pins — do not all identify the same qualified version. When requests compete, the resolver selects the newest candidate that satisfies every consumer's constraints and whose complete resolved graph falls within the parent product release's compatibility envelope; if no such candidate exists, planning blocks before any dependency or workload write. This rule takes precedence over the release default and the retention rule. Without competing requests, a fresh installation uses the release default when it satisfies every consumer's constraints — otherwise the newest qualified candidate that does, or a blocked plan — and during upgrade an installed version already inside the compatibility envelope is retained unless a dependency, security minimum, denied version, or explicit configuration change requires another.
- The run journal records only non-reconstructible operation facts: the approval binding, checkpoints, migration results, historical verification evidence, recovery and commit decisions, and the references that bind work to its approved run, its artifacts, and the Lease fencing epoch under which each mutation was authorized. Current Helm state is read from live Helm release records — normally the release Secrets in the release namespace — and current health from live workloads and resources; neither is copied into the journal. The installation record remains the sole expression of the last committed product identity, which Helm's latest revisions cannot convey.
- Bounded runtime companions, where a component's continuous duties justify one, are optional. They never connect to a `FeatureBundle` custom resource, never install or upgrade anything, and never sequence upgrades. Product status surfaces and support tooling read the live cluster directly; a companion is not required for status aggregation.

## Context and decision drivers

The [composition proposal](../architecture/feature-bundles-and-product-composition.md) defines feature bundles as customer outcomes that select components and dependencies, with the signed parent release — not a chart — as the composition authority. It left the execution machinery open: what actually applies the selected charts, in what order, and what each part of the system is allowed to remember.

Helm's own mechanics decide most of it. An umbrella chart renders its enabled dependencies as one flat object set under one parent release: a single revision history, and hooks that run on the parent release's timeline. Subchart `pre-install` and `post-install` hooks are still hooks — Helm orders them by weight, resource kind, and name within each lifecycle event — but they belong to the parent release, not to the component that declared them. What the installer needs for progress, verification, and recovery is a sequence of facts per component. For two components, A and B, where B depends on A: A's pre-install jobs, then A's resources, then A's post-install checks, then B's. A merged timeline interleaves hooks from unrelated components behind global weights, with no boundary saying which component a failed hook belongs to or which prerequisites actually completed.

The [Helm packaging experiment](../../examples/helm-feature-releases/README.md) recorded the shared-dependency failure mode on a live cluster: two feature releases, rendering the same base object, conflict on Helm ownership, and a combined chart stores the same object twice under one release. Shared dependencies need one lifecycle owner whose consumers do not also render its objects — which is a resolution problem, not a chart-structure problem. The experiment also recorded a cost of per-release ownership: repeating `helm upgrade --install` on an unchanged chart with the identical digest and values still advances the Helm revision, so the executor must detect the no-op rather than re-apply an unchanged dependency.

The journal question follows from the same principle in reverse. Helm already stores what it knows about each release in the cluster — normally as Secrets in the release namespace — and the workloads themselves say whether they are healthy. Duplicating either into the journal creates a second mutable truth that drifts on the first missed update, while the facts the cluster cannot reconstruct — what was approved, which checkpoint was reached, what a migration actually did — are exactly the facts that must survive.

Meanwhile, multiple feature bundles selected together must resolve as one graph: the union of their requirements, each shared dependency deduplicated under one owner, each release ordered relative to its dependencies. That resolution is a resolver problem the umbrella chart cannot express, because Helm dependency edges cannot carry product qualification, provider policy, or recovery contracts.

## Options considered

### One umbrella chart per product or per feature bundle

Helm renders the whole selection as one release: one command, one revision history, one values funnel. Rejected: the per-component sequence of lifecycle facts disappears into one release-scoped hook timeline; shared dependencies clash with standalone owners or get silently duplicated; every bundle change rewrites the shared revision history; and the chart becomes a second composition authority beside signed release metadata.

### One generated convenience chart over the resolved graph

Render the resolver's output into one chart per operation, keeping release metadata authoritative. Rejected as machinery: generation recreates the umbrella's single timeline — the resolver's per-component ordering and gates exist only until Helm flattens them into one release — and a generated artifact invites direct installation outside the reviewed plan.

### Independent component releases orchestrated by the installer

The resolver computes the qualified graph from all selected bundles; the executor applies each component chart as its own Helm release in dependency order and derives status from live state. Chosen: it is the only shape that keeps per-component lifecycle boundaries, single-owner shared dependencies, and a journal that stays authoritative for what only it can know.

## Why independent, orchestrated releases

One release per component keeps the sequence of facts the platform needs to reason about — hooks, readiness, revisions, failures — attributable and independently recoverable. Resolving all bundles together before execution lets the installer deduplicate shared dependencies, pick one qualified version when requests compete, and refuse combinations no release qualifies. Reading status from the cluster removes journal-drift failures at the source, though a status read can still be incomplete or fail — status must report missing evidence rather than infer it. The costs are real: the installer, not Helm, owns ordering, gating, partial-failure recovery, and cross-release verification, and the platform must inventory and diagnose more releases than an umbrella would produce.

## Consequences

### Positive

- Each component's progress, verification, and recovery are separately observable; a failed hook names its component and its release revision.
- Shared dependencies install once under one owner; consumer releases omit the shared objects, so ownership clashes do not occur when that discipline holds — component review must verify it, since nothing structural stops a consumer chart from rendering the object anyway.
- Competing version requests resolve deterministically to the newest compatible qualified candidate, or block before any write.
- The journal stays small, durable, and authoritative for approvals, checkpoints, migration results, and recovery decisions; nothing in it can drift out of sync with the cluster, because nothing in it restates current cluster status.
- One product-level commit point and one recovery model remain, regardless of how many releases an operation applies.
- Direct and GitOps execution preserve the same per-release lifecycles: each stage Job performs gated Helm work and records durable results.

### Negative

- The installer must implement dependency-ordered orchestration, readiness gating, and partial-failure recovery as first-class machinery, where an umbrella chart would defer them to Helm's single timeline.
- A partially applied multi-release operation is a normal intermediate state; reconciliation against live releases and resources is required before any resume.
- More releases to inventory, diagnose, and support than a single umbrella release; tooling must aggregate per-release state into the product view.
- Deriving status from live release records means status and diagnostic surfaces need read access to Helm release storage — normally Secrets — across every component namespace: a wider credential-adjacent read surface than one curated status resource, which must be least-privileged and redacted in support output.
- Chart-local hooks are only as safe as their charts; the explicit-stage rule for cross-component work must be enforced in review, not assumed from packaging.
- Optional companions must be kept optional: without a projection resource, their remaining justification is continuous integration duty alone, and a companion with no such duty should not ship.

## Adoption conditions

- The resolver enforces ordering and gates: a prerequisite satisfies its dependents' gate when its required checks pass — whether it ran in this operation or was an unchanged no-op whose live release and health already meet the resolved version and configuration. A prerequisite that does not run because an upstream release failed or was blocked is skipped, and a skipped or failed prerequisite blocks its dependents; nothing flattens per-component sequences into a shared timeline.
- Competing dependency requests resolve to the newest compatible qualified candidate or block before dependency or workload writes; exact pins are never silently overridden.
- An unchanged shared dependency or component is a no-op: its owning release is neither re-applied nor advanced to a new Helm revision unless the compatibility envelope requires a change.
- The journal never becomes a status cache: reads of current Helm or workload state go to the cluster, and every resume or commit reconciles journal milestones against fresh live state before acting.
- Helm release payloads, which may contain credentials, are never copied into journals, plans, support bundles, or documentation examples.
- A Helm release reaching `deployed` is treated as Helm's record of its own operation — never as workload health, verification, or a product commit.
- Companions that ship keep bounded, RBAC-enforced write scopes and are re-reviewed at every release qualification.
- The status surfaces that read live state are qualified against the failures the old module conditions caught, before any surface relies on them.

## Relationship to existing work

This record refines [ADR 0001](0001-migration-options.md): the end state of direct component installation with bounded companions stands, but companions are optional, nothing projects to a `FeatureBundle` custom resource, and observed state is read from the live cluster. [ADR 0002](0002-poc-monorepo.md) is unaffected. The [composition proposal](../architecture/feature-bundles-and-product-composition.md) remains the authority for bundle and component boundaries; this record supplies its execution machinery. The [installer architecture](../architecture/installer-architecture.md) and the [automation and recovery contract](../cli/cli-automation-and-recovery.md) keep their definitions of plans, approval, Leases, fencing, checkpoints, installation-level commit, and recovery; this record adds the boundary that reconstructible current status is not journaled. Nothing here changes transition mechanics: the [3.7 hybrid management proposal](../architecture/rhoai-3.7-hybrid-management-decision.md) and the [migration design](../architecture/modular-operator-component-migration.md) govern how existing installations reach this shape.

## Deferred design work

This record decides the machinery, not its implementation. Helm client or SDK integration, release storage driver, release naming and namespace layout, values normalization, whether independent releases execute concurrently or serially, retries and timeouts, the journal's schema, and the resolver's algorithms remain open implementation decisions. The [CLI implementation language decision](../architecture/cli-implementation-language-decision.md) already identifies the official Helm Go SDK as the supported integration path; this record does not decide it.
