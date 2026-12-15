---
title: Operator Migration Options
status: draft
date: 2026-12-15
role: migration options proposal
---

# Operator Migration Options

> **Direction update, 2026-12-15:** [ADR 0004](../adr/0004-product-scoped-installation.md) replaces Option C as the current target proposal. The target is independent products composed from explicitly scoped lifecycle units, without the RHAI Operator, module operators, a replacement meta-operator, or a required cluster-wide `FeatureBundle` status resource. The three options below remain useful analysis for transition planning. Option A may be evaluated as a time-bounded 3.7 bridge at the late-January 2027 checkpoint; it is not an acceptable target end state.

Today OLM installs the RHAI Operator. The RHAI Operator installs and supervises sixteen module operators, and those module operators in turn install the components that do the actual work. The target now sets a stronger security requirement: **RHAI must not require privileged assembly controllers, including module operators.** Operators that reconcile a product's own domain resources — serving, training, notebooks, pipelines, or databases — may remain only with narrowly scoped RBAC. The product's chain of OLM installing the RHAI Operator, which installs module operators, which install components, must go. Retiring it does not remove cluster OLM or forbid externally owned OLM-backed dependencies. This document assesses honestly what is lost if the module-operator layer is removed and preserves the three previously discussed implementation options. Terminology follows the [shared glossary](../glossary.md).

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

## Preserve functionality, not the platform machinery

The target architecture no longer assumes that one RHAI platform must remain after decomposition. RHAI Inference, RHAI Training, RHAI Agentic, and other offerings are independent products that may each contain cluster-scoped and namespace-scoped lifecycle units. Each product retains the capabilities required for its supported outcome:

- **Signed product release metadata** defining the qualified product composition.
- **Integration contracts** for infrastructure owned by the cluster administrator or another product.
- **A product-specific operational contract** for health, failure detection, recovery, diagnosis, and support.
- **Explicit scope, cardinality, and identity for each managed unit** so shared cluster machinery and multiple namespace instances can coexist safely inside and across products.

Reuse is permitted, but a product is not required to adopt today's RHAI-owned gateway, authentication, monitoring, certificate, storage, or status machinery. The product preserves the customer-facing function and declares the interface it consumes. The infrastructure provider retains lifecycle ownership.

`DataScienceCluster` and `DSCInitialization` were user-created declarations, but much of their behavior was passthrough to module and service controllers. Installer input — CLI flags, configuration files, and Git declarations — becomes the product intent surface. The new design does not automatically recreate `GatewayConfig` or another platform service CR. For an ingress example, an Inference product exposes supported Service and `HTTPRoute` attachment points; `rhai` discovers compatible Gateway API infrastructure and generates or applies approved bindings, while the cluster administrator retains ownership of the Gateway implementation, listeners, DNS, and policy.

The installer — direct or through an approved GitOps executor — owns finite deployment and upgrade operations. It does not remain as a privileged runtime controller. Every continuous duty removed with a wrapper still needs an accountable destination: an existing product-domain controller, an externally owned capability, a narrowly scoped new controller justified by a concrete duty, or an explicit decision to retire the behavior.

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

**Target adherence: None.** Module operators retain the privileged management layer the target requires RHAI to remove. Option A may be considered only as a time-bounded 3.7 bridge that removes the RHAI Operator and RHAI's OLM installation path while preserving module operators temporarily.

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

**Target adherence: Conditional.** Direct installation meets the assembly-controller security goal when every selected lifecycle unit has declared scope and ownership, infrastructure integrations remain externally owned, and all required continuous duties have a safe destination.

## Option C: direct components with runtime companions

![Option C end state: the rhai CLI installs the individual components through Helm, one release per component chart; an optional companion controller — never installing or upgrading anything — carries bounded runtime integration toward the platform services; the product's status surfaces read observed state from the live cluster; no component watches an aggregation surface; no module operator remains.](images/migration-option-c.png)

Option C decomposes as B does, then gives displaced integration and status duties a uniform home. Beside the components ships a companion controller, small by responsibility rather than by resource count. In the original proposal it reconciles platform integration and projects conditions and releases to a `FeatureBundle` custom resource. It never installs or upgrades components, and it owns no other component's lifecycle.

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

**Target adherence: Not the default.** A uniform companion and cluster-wide `FeatureBundle` projection reintroduce shared runtime machinery before product-specific needs are known. A narrowly scoped controller remains possible only when a product proves a continuous duty that its domain controllers or customer-owned integrations cannot satisfy.

## Relationship to existing work

The [module operator inventory](module-operator-inventory.md) remains the evidence base for deciding which wrapper duties move, change, or retire. The [installer architecture](installer-architecture.md) defines the shared core, recovery, and execution model. [ADR 0003](../adr/0003-helm-orchestration-and-journal.md) defines compatible chart orchestration and journal machinery; [ADR 0004](../adr/0004-product-scoped-installation.md) governs the proposed product, ownership, and controller boundaries. The options above are candidate implementation or bridge patterns, not three equally acceptable targets.

Migration is planned product by product: discover the current OLM-managed state, map it to one or more target products, preserve declared APIs, data, endpoints, and workloads, and transfer ownership with a verified recovery boundary. The 3.7 timeframe is used to demonstrate the new model. A late-January 2027 checkpoint decides whether direct progress is sufficient or a time-bounded Option A bridge is necessary. Selecting a bridge requires named exit criteria and does not relax the target security requirement.
