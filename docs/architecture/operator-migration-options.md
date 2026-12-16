---
title: Operator Migration Options
status: draft
date: 2026-12-13
role: migration options proposal
---

# Operator Migration Options

Today OLM installs the RHAI Operator. The RHAI Operator installs and supervises sixteen module operators, and those module operators in turn install the components that do the actual work. The initiative behind this proposal sets one goal for the transition: **no operator installs other operators.** Operators that reconcile their own runtime resources — serving, training, notebooks, pipelines, databases — are legitimate and stay. The chain of one operator installing and upgrading another is what goes. The chain is the product's own: OLM installing the RHAI Operator, which installs the module operators, which install the components. Retiring it does not remove cluster OLM and does not forbid qualified OLM-backed dependencies — those remain external, adopted, or installer-managed choices in release metadata, never installed by the product's operators. The externally installed Kueue operator is the standing example: every option detects it and plans against it; none installs it. This document assesses honestly what is lost if the module-operator layer is removed, states what remains the platform, and compares the three options under discussion. Terminology follows the [shared glossary](../glossary.md). The feature-bundle and component vocabulary comes from the [Feature Bundles and Product Composition](feature-bundles-and-product-composition.md) proposal, which remains the authority for it.

## What removing module operators loses

A module operator — called a module wrapper throughout this document — is not only an installer. Removing it removes a bundle of behaviors, and each needs a named destination or an explicit decision to accept its loss.

**The module API and its status surface.** Each module custom resource carries conditions with reasons and severities, observed-generation staleness, and per-release version stamps. This is the surface that `oc get dsc` aggregated, and that siblings and customers' scripts read. Inventory analysis names the concrete consumers: the pipelines and feature-store components read MLflow's status at runtime, and the evaluation component consumes the deployment — endpoint by Service-name convention, a merged CA bundle, and token auth — without reading any MLflow custom resource. A thin operator can therefore have a load-bearing status surface. A new carrier — an alert, a support surface, a live-state status view — must be qualified to catch the same failures and serve the same readers. Copying the old fields proves nothing.

**Live platform integration.** Module wrappers react to cluster state between install windows. They:

- Rotate credentials and CA bundles, and roll their operands when those rotate.
- Re-read gateway listener state.
- Watch cluster TLS profiles and restart on change.
- Publish discovery that other components consume.

Chart values express install-time intent. They cannot rotate a certificate next quarter, and a one-shot preflight check cannot replace a reaction that must keep happening. Where a wrapper currently owns such a duty, removal is safe only when the duty lands in an existing domain controller, a shared service, or a new controller — or when the product explicitly accepts the regression.

**Dependency monitoring and supervision.** Several wrappers stand watch over things they do not own:

- A missing dependency operator, named in a condition.
- A self-healed resource, restored after deletion.
- Deployments, supervised for readiness and drift.

Observation can detect a failure. Only a reconciler repairs it. Removing the watch removes the repair; detection alone does not substitute.

**The ownership and data boundary.** Finalizers, owner references, ordered teardown, and data-retention rules are embodied in module code. Removing the process does not remove the live ownership graph it stamped. References and finalizers persist, and they must be inspected, reclassified, and cleared before anything is deleted — otherwise garbage collection cascades through resources that must survive. This is a migration and qualification cost, honestly paid in all three options. It is not a reason to keep every wrapper forever.

One set of losses must not be misattributed here. Two product-owned machine readers lose their source when DSC and DSCI are removed. The dashboard operand polls DSC and DSCI status at runtime. The model controller locates its registry namespace from DSC status. The product-wide status aggregate and the distributed upgrade-readiness handshake separately lose their consumer when the RHAI Operator is removed. Both losses occur **under every option, A included**. Retaining module operators does not retain product-wide upgrade refusal once nothing consumes the release stamps. Whatever restores that property must be designed against the option actually chosen.

## What remains the platform

A platform is not a count of operators. After decomposition, the platform is the qualified composition. The platform is:

- **Signed release metadata** defining what a supported selection is.
- **Shared services** — identity, trust, gateways, storage, observability — each with one lifecycle owner and explicit consumer contracts.
- **Integration and configuration contracts** that keep components wired without the installer running.
- **An operational contract** of reasoned health, failure detection, repair where repair is promised, recovery, and support.

The installer — direct or through an approved GitOps executor — owns deployment and upgrade. That authority is not what anyone else loses.

Setup moves to the user and the CLI in every option. `DataScienceCluster` and `DSCInitialization` were user-created declarations, and they were mainly passthrough: the operator projected each DSC component stanza into the module CR (`BuildModuleCR`), and DSCI's spec fed the service CRs its controllers created — the domain logic always lived in the per-module and service controllers, not in DSC or DSCI. The options keep that division of labor and remove the passthrough hop. Installer input — CLI flags, values, Git declarations — becomes the intent surface. The installer authors the intent custom resources from it at plan time: module CRs under Option A, and the service CRs the platform operator used to synthesize, `GatewayConfig` and the Auth service CR included. Each is then reconciled continuously by its own controller, and operator-synthesized instances on an existing cluster are translated into installer-declared ones during migration. The installer never authors the user's runtime resources — notebooks, pipelines, inference services — nor observed-state projections, which their owning controller writes. GitOps continuity through that translation is owned by the [automation and recovery contract](../cli/cli-automation-and-recovery.md): translated declarations land as reviewed, digest-pinned stages; the sequence suspends or transfers the source reconciliation without deleting resources that must survive, so a shared service is never without its reconciler and never has two; and rollback is a reviewed stage change that restores Git declarations and live ownership together before commit.

Helm charts and signed metadata carry the composition and the artifacts, but charts and catalogs alone are packaging. What makes the decomposed system still a platform is that every continuous duty above has an accountable implementation: an existing domain controller, a shared service with a contract, or a purpose-built controller. The options differ on where those duties live — and that difference, not operator count, is the actual decision.

## Option A: retain the module operators

![Option A end state: the rhai CLI installs module operators and the platform services through Helm; each module operator keeps its module custom resource, installs and manages its child components and domain controllers, and observes shared services; the OLM install path, the RHAI Operator, DSC, and DSCI are removed.](images/migration-option-a.png)

The installer installs every module operator through Helm. The module operators keep doing what they do today, minus the platform operator above them. Each installs and manages its child components, including the domain controllers its module wraps. Each also owns its module custom resource and its integration and status machinery, and consumes the platform services directly. The layer above them is removed. The layer they form is retained.

**Pros**

- Preserves working machinery, including each module's integration logic, status surface, and lifecycle management.
- Each module keeps its proven upgrade machinery: its own validation, migration steps, and readiness-gated rollouts keep working.
- The smallest change to module code of the three options.
- Implementation and artifact identity carry over into the new install path.
- Separates the well-understood packaging change from component redesign.

**Cons**

- The nested operator-installation chain the initiative rejects remains in full.
- Sixteen management APIs, reconciler deployments, and supervision surfaces persist.
- Upgrade logic stays distributed: sixteen separate upgrade stories the product-level plan cannot see or sequence.
- Whatever the RHAI Operator supplied — status aggregation, upgrade ordering, platform integration for modules that lack their own — must still be replaced by something else.
- The double qualification questions of a later migration are deferred, not resolved.

**Goal adherence: Low.** Module operators still install other operators — the chain the initiative sets out to remove.

## Option B: install the individual components directly

![Option B end state: the rhai CLI uses Helm to install each component directly — workloads, REST-managed services, and domain controllers with their operands; shared dependencies resolve once with one lifecycle owner; no module operator remains, and the OLM install path, the RHAI Operator, DSC, and DSCI are removed.](images/migration-option-b.png)

The module-operator layer is removed. The installer resolves the selected feature bundles into their individual components and installs each one directly through Helm — workloads, REST-managed services, and domain controllers alike. Shared dependencies resolve once, under a single lifecycle owner. Domain controllers that reconcile their own runtime resources remain. What disappears is the operator whose business was installing other operators.

**Pros**

- Achieves the initiative's goal.
- The installer's plan and the mirror inventory describe what actually runs — every CRD and controller — more explicitly than a wrapper's manifest could.
- Upgrade validation and logic move to one place: the installer sequences every component's upgrade with explicit ordering, verification, and recovery.
- Every module wrapper's management surface — API, RBAC, supervision — is retired at once.

**Cons**

- Every wrapper's duties must be re-homed or accepted as lost, per component, before removal.
- The live integration, status bridges, and supervision catalogued above have no uniform destination here.
- Each module's API consumers face a one-step migration in the same event as the install-system change.
- The ownership and data-boundary work is paid for all sixteen modules in one release.
- Every module's proven upgrade machinery must be rebuilt as chart hooks, migration Jobs, and installer stages — all sixteen upgrade paths requalified in the same release.
- The qualification surface is the whole platform at once, so a missed checkpoint risks the whole release.

**Goal adherence: High.** No operator installs other operators; installation belongs to the installer and domain controllers manage only their own runtime.

## Option C: direct components with runtime companions

![Option C end state: the rhai CLI installs the individual components through Helm, one release per component chart; an optional companion controller — never installing or upgrading anything — carries bounded runtime integration toward the platform services; the product's status surfaces read observed state from the live cluster; no component watches an aggregation surface; no module operator remains.](images/migration-option-c.png)

Option C decomposes as B does, then answers the question B leaves open: where do the duties the wrappers carried go? Beside the components, an optional companion controller may ship where continuous duties remain, small by responsibility rather than by resource count. It reconciles bounded platform integration — bindings and configuration that must react between install windows — and never installs or upgrades components, owning no other component's lifecycle. Observed state is not a projection resource: the product's status surfaces and support tooling read the live cluster — Helm release records, workload health, and the installation record — and no component watches an aggregation surface. The installer's plan and the installation record remain the sole installation authority.

**Pros**

- Everything B achieves, plus a designed, uniform home for the integration and status duties B leaves scattered.
- Each displaced duty has a candidate destination at the cutover.
- Upgrades move to the installer as in B, and live-state status gives each bundle's upgrade a readable progress signal.
- Status reads the live cluster from day one, replacing the module custom resource.

**Cons**

- Adds a new class of machinery to build, qualify, and keep honest — new code where B prescribes none and A reuses existing code.
- A companion that drifts past its declared bounds rebuilds the wrapper layer under a friendlier name.
- Live-state status proves nothing about health coverage until qualified against the failures the old conditions caught.
- It does not restore product-wide upgrade refusal.
- The companion must stay out of upgrade orchestration: it reports progress during upgrades but never sequences them, the same boundary as its other duties.
- The boundary between the companion's integration writes and the installer's installation authority must be enforced in RBAC and reviewed at every release, not merely promised.

**Goal adherence: High.** Like B, no operator installs another operator; the companion manages runtime integration and observed state, never installation.

## Relationship to existing work

The [module operator inventory](module-operator-inventory.md) is the per-module evidence base for the re-homing work each option requires. The [installer architecture](installer-architecture.md) defines the installer core, recovery, and execution modes all three options share; [ADR 0003](../adr/0003-helm-orchestration-and-journal.md) defines the orchestration machinery — one orchestrated Helm release per component chart, status derived from the live cluster — that Options B and C install through. The [3.7 hybrid management proposal](rhoai-3.7-hybrid-management-decision.md) describes the transition phase: a supported hybrid profile in which component groups migrate release by release behind one product interface. This document describes candidate end states. Ratifying one of them supersedes the hybrid proposal's end state — the hybrid profile as the permanent model — not its transition mechanics, which remain the path by which any option is reached. The option figures depict those end states, not the transition. The transition runs structurally, not on a schedule: read-only planning against the existing OLM installation; one ownership handoff qualified at a time — the [pilot proposal](../pilot-proposal.md) scopes the first — while the existing managers stay for everything else; supported DSC/DSCI and GitOps workflows, endpoints, and data preserved throughout; fresh workload evidence and a verified rollback before each commit; each wrapper or API retired only after its runtime duties and consumers have a tested replacement. Any of the options may be the end state; the transition does not presuppose which. This document does not modify other drafts; nothing here is pushed, dated, or estimated as effort.
