---
title: "ADR 0001: Install components directly with bounded runtime companions"
status: withdrawn
date: 2026-12-15
role: architecture decision record
---

# ADR 0001: Install components directly with bounded runtime companions

> **Withdrawn on 2026-12-15.** [ADR 0004](0004-product-scoped-installation.md) replaces this as the current proposal. The new direction makes each product a release and support boundary composed from independently scoped lifecycle units, treats infrastructure as customer-owned integration by default, and does not require uniform companion controllers or a cluster-wide `FeatureBundle` custom resource. The options and module-duty analysis below remain useful historical input.

This record proposed the target end state for replacing the product's OLM installation chain: install the individual components directly through Helm and ship bounded runtime companions beside them. It is one of the three options compared in the [operator migration options](../architecture/operator-migration-options.md) proposal — Option C there — and it preserves why that option was preferred at the time. It is retained as decision history, not current direction.

## Proposed decision

Install the individual components directly, with bounded runtime companions.

- The installer — directly or through the approved GitOps executor — installs and upgrades the individual components through Helm, each component chart as its own release in dependency order. Shared dependencies resolve once, under a single lifecycle owner. [ADR 0003](0003-helm-orchestration-and-journal.md) defines this orchestration machinery.
- Domain controllers and shared-service controllers that reconcile their own runtime resources keep their legitimate responsibilities. This decision does not delete all operators; it removes operators whose business is installing other operators.
- Bounded runtime companions are optional: one ships beside a component only where continuous platform-integration duties justify it. Companions never install or upgrade components, never sequence upgrades, and own no other component's lifecycle.
- There is no `FeatureBundle` projection surface. The product's status surfaces and support tooling read observed state from the live cluster — Helm release records, workload health, and the installation record — and components watch no aggregation resource. [ADR 0003](0003-helm-orchestration-and-journal.md) records this boundary.
- The installer's plan and installation record remain the sole installation authority.

![Target end state: the rhai CLI installs the individual components directly through Helm, one release per component chart; an optional companion controller — never installing or upgrading anything — observes a component and carries bounded runtime integration toward the platform services; the product's status surfaces read the live cluster; no module operator remains.](assets/target-end-state.png)

This sketch simplifies the illustration — one observe path, no drawn status reading. The [Option C figure in the source proposal](../architecture/operator-migration-options.md#option-c-direct-components-with-runtime-companions) shows the full shape. Neither figure contains a projection surface: [ADR 0003](0003-helm-orchestration-and-journal.md) removes the `FeatureBundle` custom resource this record originally proposed, and observed state is derived from the live cluster.

## Context and decision drivers

The product's installation chain today is OLM installing the RHAI Operator, which installs and supervises sixteen module operators, which install the components that do the actual work. The initiative behind the transition sets one goal: **no operator installs other operators.**

Module wrappers are more than installers. They rotate credentials and CA bundles and roll their operands; they react to gateway listener state and cluster TLS profiles; they watch dependencies and self-healed resources; they publish status surfaces that siblings and customers' scripts read; and they embody the ownership and data boundary in finalizers and owner references. Chart values express install-time intent. A chart or a one-shot preflight check cannot replace a reaction that must keep happening, and removing a watch can remove a repair, not only an observation.

Every option must therefore answer where those duties go. After decomposition, the platform is the qualified composition — signed release metadata, shared services each with one lifecycle owner, integration and configuration contracts, and an operational contract of health, failure detection, repair where repair is promised, recovery, and support — not a count of operators. The decision is where the continuous duties live.

## Options considered

The options share one transition goal — no operator installs other operators — and differ on where the duties the module wrappers carry today go. The [operator migration options](../architecture/operator-migration-options.md) proposal is the source for all three.

### Retain the module operators (Option A)

The installer installs every module operator through Helm, and each keeps installing and managing its child components and its module custom resource. It preserves working machinery and proven per-module upgrade paths and is the smallest change to module code, but the nested operator-installation chain the initiative rejects remains in full, upgrade logic stays distributed across sixteen separate stories the product-level plan cannot sequence, and the platform-operator duties it loses must still be replaced by something else. Goal adherence: low.

### Install the individual components directly (Option B)

The installer resolves the selected feature bundles into their individual components and installs each through Helm, retiring the module-operator layer outright. It achieves the initiative's goal and centralizes upgrade planning, but the wrapper duties catalogued above have no uniform destination: each integration reaction, status bridge, and supervision surface must find a home component by component, or its loss must be explicitly accepted. Goal adherence: high.

### Install the individual components directly, with runtime companions (Option C)

This option decomposes as Option B does, then answers the question Option B leaves open: where do the duties the wrappers carried go? Beside the components, an optional companion controller may ship where continuous duties remain, small by responsibility rather than by resource count. It reconciles bounded platform integration and never installs or upgrades anything; observed state is read from the live cluster rather than projected to a custom resource. Goal adherence: high.

## Why direct installation with companions

Direct installation with companions is the only option that both removes the operator-installation chain and names a destination for the duties that chain carried. Retaining the module operators preserves machinery by preserving the problem. Installing the components directly, without companions, removes the layer but scatters the consequences. This option keeps installation authority where the architecture already places it — the installer — while giving the continuous integration duties an accountable home that does not rebuild the wrapper layer, provided its bounds hold.

## Consequences

### Positive

- No operator installs another operator; installation belongs to the installer, and domain controllers manage only their own runtime resources.
- Every displaced wrapper duty has a candidate destination at the cutover instead of a per-component improvisation.
- Status is read from the live cluster from day one — Helm release records, workload health, and the installation record — replacing the module custom resource, and each bundle's upgrade gains a readable progress signal.
- Upgrade validation and logic move to one place: the installer sequences every component's upgrade with explicit ordering, verification, and recovery.

### Negative

- A new class of machinery must be built, qualified, and kept honest — new code where direct installation without companions prescribes none and retention reuses existing code.
- A companion that drifts past its declared bounds rebuilds the wrapper layer under a friendlier name. The boundary between its integration writes and the installer's installation authority must be enforced in RBAC and reviewed at every release, not merely promised.
- Live-state status proves nothing about health coverage until qualified against the failures the old conditions caught.
- Product-wide upgrade refusal, lost with the RHAI Operator under every option including retention, is not restored by this decision and must be designed separately if it is wanted.

## Adoption conditions

- The companion's write boundaries are explicit, enforced in RBAC, and re-reviewed at every release qualification.
- The live-state status surfaces are qualified against the failures the old module conditions caught before any status surface relies on them.
- Existing machine readers of module, DSC, and DSCI status have tested replacements before those surfaces are retired; the replacements are owned by status surfaces and support tooling, not watched by components as a shortcut.
- Product-wide upgrade refusal, if retained as a requirement, is designed against this decision explicitly rather than assumed.

## Relationship to existing work

Adopting this end state does not change the transition. The [3.7 hybrid management proposal](../architecture/rhoai-3.7-hybrid-management-decision.md) remains the transition mechanics: component groups migrate release by release behind one product interface, each wrapper or API — DSC and DSCI included — retired only after its runtime duties and consumers have a tested replacement, with fresh workload evidence and verified pre-commit rollback before each commit. Supported DSC/DSCI and GitOps workflows, customer workloads, data, and endpoints are preserved throughout; one writer is maintained for every resource and field; shared services are never left without their reconciler and never given two; and live owner references and finalizers are inspected and cleared before anything is deleted. Ratifying this decision would supersede the hybrid proposal's end state — the hybrid profile as the permanent model — not its transition mechanics. This record ratifies nothing: the [operator migration options](../architecture/operator-migration-options.md) proposal it derives from and the [module operator inventory](../architecture/module-operator-inventory.md) that supplies its per-module evidence remain drafts under broader review. Retiring the product's OLM installation chain does not remove cluster OLM or forbid qualified OLM-backed dependencies; the externally installed Kueue operator remains detected and planned against, never installed by the product's operators. [ADR 0003](0003-helm-orchestration-and-journal.md) refines this record's companion story — companions are optional, nothing projects to a `FeatureBundle` custom resource, and the installer orchestrates one Helm release per component chart — without reopening this decision.

## Deferred design work

This record decides the target, not its realization. Companion deployment topology, the companion's detailed permission boundaries, and per-component duty assignments remain open design items for follow-up proposals, to be qualified through the [pilot](../pilot-proposal.md) before anything ships. [ADR 0003](0003-helm-orchestration-and-journal.md) records the orchestration and status boundaries this record leaves open.
