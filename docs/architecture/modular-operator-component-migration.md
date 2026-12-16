---
title: Migrating RHOAI Modular Operator Components to the New Installer
status: draft
date: 2026-12-15
role: migration design proposal
---

# Migrating RHOAI Modular Operator Components to the New Installer

> **Direction update, 2026-12-15:** Migration now targets independent products composed from explicitly scoped lifecycle units rather than reconstruction of one RHAI platform. [ADR 0004](../adr/0004-product-scoped-installation.md) requires removal of the RHAI Operator and module operators from the target, customer-owned infrastructure integrations by default, and product-specific status. The [Product and feature bundle pilot](../pilot-proposal.md) uses Model serving on OpenShift for OLM migration and rollback. Inference serving and Agent sandboxing exercise portable xKS deployments. The ownership, data, fencing, and recovery mechanics below remain required, but every source responsibility must be mapped to a target product, managed unit, customer-owned integration, or explicit retirement decision.

## How to review this document

Use the [shared glossary](../glossary.md) for project terminology. Sections 1–3 establish the outcome and migration principles; sections 4–10 define what must be inventoried, classified, contracted, and relinquished; sections 11–17 describe component engineering, live customer handoff, ownership, and rollback; and sections 18–23 define verification, exit criteria, evidence, risks, and open decisions. The earlier [RHOAI 3.7 hybrid management proposal](rhoai-3.7-hybrid-management-decision.md) is retained as transition analysis, not the current release plan.

## 1. Purpose

This document defines the considerations, engineering process, runtime handoff, verification, and completion criteria for moving an existing OLM-managed RHOAI installation into the product and bundle architecture defined by [OpenShift AI Installer Architecture](installer-architecture.md).

It covers two related changes:

1. **Product engineering migration:** assign current packaging, lifecycle, configuration, status, and ownership responsibilities to product compositions with explicitly scoped managed units, customer-owned integrations, or explicit retirement decisions.
2. **Customer installation migration:** transfer a live OLM-managed installation to selected target products without losing the workloads, APIs, data, configuration, or stable endpoints that each migration contract promises to preserve.

These are not ordinary chart conversions. The work must replace every responsibility currently performed by the modular operator and safely transfer ownership of live resources.

## 2. Target outcome

After a source capability has migrated:

- Its artifacts are independently built, signed, versioned, and pinned by a product release record.
- Its component contract declares dependencies, capabilities, ownership, health, RBAC, lifecycle, and support behavior.
- A Helm chart packages its workloads and any component-owned controller.
- CRDs and stored data have an explicit lifecycle outside ordinary Helm upgrades.
- Component-specific runtime behavior is owned by a scoped component controller or is explicitly declared unnecessary.
- Installation and migration logic runs through the shared installer core and is available through both CLI and TUI.
- DSC and DSCI compatibility behavior is defined rather than implicitly lost.
- Direct and GitOps installation produce equivalent supported state.
- The old modular operator can relinquish the component without deleting customer state.
- Health, diagnosis, and support collection are available through the owning product's interface.
- No RHAI Operator, module operator, or replacement meta-operator is required in the target state.
- Infrastructure not owned by the product remains under its customer or cluster owner, with explicit product-side bindings.

The migration is complete only when product assembly and customer handoff both meet these conditions.

## 3. Migration principles

### 3.1 Remove the process, not the responsibilities

Moving manifests into a chart is insufficient. Version selection, dependency ordering, platform configuration, health, upgrades, cleanup, support, and compatibility must move to explicit owners.

### 3.2 Separate install-time behavior from runtime behavior

Finite operations such as CRD installation, adoption, data conversion, and ownership transfer belong in installer workflows. Continuous desired-state behavior belongs in a component-owned controller when it is needed.

### 3.3 Classify public behavior before cutover

For every supported API, configuration field, name, endpoint, data set, and behavior, the migration contract states whether the target preserves it, translates it, replaces it, or retires it. Preservation remains the default for customer workloads and data, but the new product boundary may intentionally replace platform-only APIs. Combining extraction and redesign expands risk and therefore requires explicit qualification and customer-facing consequences.

### 3.4 Enforce one writer

The old modular operator and new component manager must never write the same field or shared resource concurrently. Coexistence is permitted only for disjoint ownership or read-only validation. Installer processes also require exclusive mutation rights for every affected installation and shared dependency. Kubernetes Leases, fencing epochs, and journal compare-and-swap prevent a competing or stale installer from advancing the handoff.

### 3.5 Derive progress from durable state

Every step must be idempotent and resumable. The migration journal and observed cluster state, not an in-memory sequence, determine the next action.

### 3.6 Define rollback before mutation

Each customer installation migration has one commit point. A supported direct OLM-to-installer migration has an `in_place` recovery contract through `verified`: every component declares how its pre-commit steps restore the pinned OLM manager, ownership, source-compatible APIs, and data state without restoring application data. Irreversible work is deferred until the installation commit. After that point, recovery may require a forward migration or data restore.

### 3.7 Migrate in product- and dependency-aware waves

Target products and feature bundles have different dependency and ownership boundaries. Source capabilities are not migrated in repository order or merely according to team readiness; each wave must reach a coherent target product outcome.

### 3.8 Bind execution to reviewed intent

A saved plan is a proposal, not authorization. Guided confirmation, `--yes`, and separated approval bind to the plan's canonical digest and are recorded with distinct approval modes. `--yes` is self-approval; independent review requires a separately supplied digest or trusted attestation. Editing or replacing a saved plan changes its digest and invalidates the approval before any ownership or workload mutation. [Approval record](../cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation)

### 3.9 Start installer integration at Technology Preview

Developer Preview (Experimental) software is not an installer-managed source or target. It has no release-record entry, installation record, ownership handoff, compatibility verdict, status, diagnosis, or support-bundle integration. Its presence does not alter the support status of the managed base installation.

When a capability advances to Technology Preview, its owners must choose and qualify the entry path. The normal choices are to require removal of the Developer Preview instance before installation or to install the managed version in a new namespace. In-place adoption is permitted only when the component supplies an explicit migration contract, resource inventory, ownership transfer, data treatment, verification, and recovery procedure. Similar names or resources do not authorize the installer to infer an existing Developer Preview installation.

## 4. Source architecture to inventory

The term “modular operator” spans multiple implementation forms. A component may currently be:

- An internal per-component reconciler running in the shared operator process.
- A standalone module operator installed or supervised by the RHOAI meta-operator.
- A chart-like collection of manifests with lifecycle logic in the platform operator.
- A platform service owned through DSCI rather than a DSC component.
- An external or upstream operator integrated by RHOAI.

The migration process must identify the actual form. Repository layout alone does not establish runtime ownership.

The current platform operator may own or influence:

- DSC and DSCI fields, defaults, validation, and status.
- Internal component custom resources and controllers.
- Component manifests and image substitutions.
- Namespaces, RBAC, SCCs, network policy, and secrets.
- Gateway, authentication, monitoring, trusted CA, certificates, and routes.
- Feature gates and distribution-specific behavior.
- Dependency ordering and shared-service configuration.
- Owner references, finalizers, cleanup, and uninstall.
- Upgrade and migration behavior.
- Aggregated conditions and support information.

Every such responsibility needs an explicit destination.

## 5. Component classification

Each component is placed into one primary target class before implementation.

### 5.1 Chart-only workload

Use when the component has no continuous domain reconciliation beyond Kubernetes workload controllers. The chart and installer own finite lifecycle operations.

### 5.2 Component-owned controller

Use when the component manages a domain API, external systems, long-running orchestration, or drift that cannot be represented safely as static resources. The controller has scoped RBAC and an independent release artifact.

### 5.3 Existing standalone component controller

Retain an existing controller only when it directly reconciles product-domain resources and satisfies the target controller contract. A retained runtime identity cannot install or upgrade another controller, mutate its own RBAC, or perform installer-wide assembly. Charts and finite installer stages own CRDs, RBAC, controller installation, and product-side integration bindings; customer-owned infrastructure remains outside product lifecycle authority. An existing module operator that still performs any of those administrative duties must be split or replaced before it can become a retained component controller.

### 5.4 Shared platform service

Use for gateway, authentication integration, monitoring integration, trusted CA distribution, common networking, or another capability consumed by multiple components. Assign one lifecycle owner and define a bring-your-own conformance contract where appropriate.

### 5.5 External capability

Use when OpenShift AI consumes but does not own the service. The installer discovers, validates, and records the provider without adopting or deleting it.

If a component fits more than one class, split its artifacts and ownership instead of giving one controller an unnecessarily broad boundary.

## 6. Required component inventory

Before target design begins, the component team and migration owner produce a reviewed inventory.

### 6.1 APIs and configuration

- DSC component fields, states, defaults, validation, and feature gates.
- DSCI platform configuration consumed by the component.
- Public, internal, and upstream CRDs and API versions.
- Stored custom-resource versions and conversion behavior.
- ConfigMaps, Secrets, environment variables, and chart-like parameters.
- User modifications and supported customization points.
- Native REST or other service APIs that should remain authoritative.

### 6.2 Runtime ownership

- Reconcilers, watches, caches, leader election, and periodic tasks.
- Resources created, patched, read, or deleted.
- Server-Side Apply field-manager names and managed fields.
- Owner references and garbage-collection behavior.
- Finalizers and external cleanup.
- Webhooks, certificates, and failure policies.
- Cluster-scoped resources and exceptional privileges.

### 6.3 Dependencies and integration

- Required and optional components.
- Shared services and platform configuration.
- Gateway, route or ingress, authentication, certificate, storage, queueing, mesh, accelerator, and observability integrations.
- Install and removal ordering.
- Behavior when an optional dependency is absent or unhealthy.

### 6.4 Data and identity

- Databases, PVCs, object storage, model data, and caches.
- Stable Services, Routes, Ingresses, hostnames, certificates, and ports.
- Namespaces, service accounts, identities, and credentials.
- Backup, restore, conversion, and irreversibility.

### 6.5 Release and support

- Controller, operand, and sidecar images.
- Architecture and accelerator variants.
- Disconnected image references.
- Existing upgrade paths and known version-pair exceptions.
- Health conditions, metrics, alerts, logs, must-gather content, and support procedures.
- Uninstall and data-retention behavior.

The inventory is executable input where possible. Discovery rules and ownership classifications should become part of the component contract and migration tests.

## 7. Target readiness requirements

A component is ready to enter customer-migration development only when it has:

1. A versioned component contract.
2. A Helm chart with deterministic rendering and stable values.
3. A separate CRD lifecycle artifact where it owns CRDs.
4. A component-owned controller or an approved chart-only rationale.
5. Scoped RBAC and documented cluster-wide writes.
6. Explicit dependency and shared-service contracts.
7. Standard health conditions and diagnostic collectors.
8. Install, upgrade, rollback, and uninstall behavior.
9. Retained-resource and data policies.
10. Direct and GitOps conformance tests.
11. A release-record entry with signed artifact digests.
12. A mapping from existing DSC and DSCI configuration.
13. For a component-owned controller, a tested way to install it without operand writes until ownership and API preparation are complete.

Clean installation must pass before live adoption work starts.

## 8. Component migration contract

Each source-to-target component transition publishes a versioned migration contract containing:

- Supported source operator and component versions.
- Target component and release-record versions.
- Source-state detector and inventory rules.
- Preconditions and unsupported-state diagnostics.
- Recovery class and boundary. A supported direct migration uses `in_place` before commit.
- Backup and restore requirements for disaster recovery and post-commit recovery; backup restoration is not the normal pre-commit rollback path.
- Old-writer fencing mechanism.
- Required installation and shared-dependency Lease-scope declarations.
- New-controller installation and readiness checks.
- Resource and field-ownership mapping.
- CRD, stored-object, and application-data migrations.
- Shared-service and webhook ordering.
- Verification rules.
- Pre-commit rollback steps, irreversible post-commit actions, and contribution to the installation-level commit preconditions.
- Post-commit cleanup.
- Support-bundle collectors and reason codes.

The shared installer core executes this contract. The CLI and TUI present the same stages and results. One customer migration run covers the complete selected installation and has one commit point. Component and dependency-group progress is recorded as journal steps inside that run, not as independently committed migrations.

The installation migration uses these durable checkpoints:

- `prepared`: plan, source inventory, backup requirements, and rollback prerequisites are recorded.
- `adopted`: ownership transfer has started and one or more target managers may own approved resources; no component has independently closed the installation rollback window.
- `verified`: every selected component and shared service, preservation check, and independent workload test passed.
- `committed`: target ownership for the complete installation is final and source cleanup may proceed or be retried.
- `rolled_back`: source ownership and workload behavior are restored and verified.

A failed or interrupted run retains its last completed checkpoint and component-level journal steps. It does not invent a separate failure checkpoint. A partially migrated installation is transient and cannot be committed as a supported steady state unless its target release record explicitly defines and qualifies that mixed-management state. The earlier [RHOAI 3.7 hybrid proposal](rhoai-3.7-hybrid-management-decision.md) identified 3.7 as the first planned use of such a state, but [ADR 0004](../adr/0004-product-scoped-installation.md) supersedes that commitment. If a separate release decision selects a hybrid bridge, that release record must explicitly define and qualify its manager map for fresh and upgraded installations; the earlier proposal's map is not assumed.

### 8.1 Saved-plan workflow

The concrete workflow follows the [CLI interface](../cli/cli-interface.md):

1. `rhai upgrade --dry-run --output migration.json` discovers the source, resolves the target, and saves the proposed handoff.
2. Inspect the exact actions and embedded `planDigest` locally with `jq . migration.json`. The approval system records that digest independently from the artifact.
3. `rhai apply migration.json --approved-digest DIGEST` recomputes and verifies the digest, revalidates the cluster, acquires the required Leases and fencing epochs, records `prepared`, and begins the handoff.
4. `rhai status --run RUN` and `rhai doctor --run RUN` report the last checkpoint and available actions.
5. `rhai resume`, `rhai commit`, or `rhai rollback` reacquires the run's required Leases, records and verifies fresh fencing epochs, checks journal state, and acts on that recorded run.

Guided CLI and TUI sessions may perform planning and initial execution together, but they create the same plan and run records.

### 8.2 Direct and GitOps execution

Direct execution and GitOps use the same migration contract, canonical plan model, checkpoints, and postconditions. The direct executor acquires the required Leases and advances the journal through the shared core.

For GitOps, `rhai apply` verifies the approved plan digest and emits immutable, digest-pinned steady-state chart declarations plus finite lifecycle stages. The customer GitOps controller owns chart-rendered fields. Each mutation or verification stage contains a Job with only the namespaced and, when disclosed, cluster-scoped RBAC and field ownership declared for that stage. The Job uses an expiring projected service-account token, acquires the required Leases, checks fencing epochs, performs one idempotent action, writes its durable result with `resourceVersion` compare-and-swap, and exits. Every terminal outcome selects cleanup that removes every stage grant, binding, service account, and Job; a completed stage digest cannot be replayed without a new identity and fresh approval. A reviewed Git change advances or commits the installation only after its prerequisite journal results pass. Rollback is also a reviewed stage change and may start from an eligible failed or interrupted checkpoint after checking its recovery prerequisites.

Leases, fencing epochs, and observed journal fields are operational state. The GitOps application must not prune them or overwrite them from Git. Git contains the desired run ID, plan digest, and approved stage rather than pretending that live coordination state is declarative desired state.

## 9. DSC and DSCI compatibility

Existing customers express product intent through DSC and DSCI. Migrating implementation ownership must not silently discard that intent.

For each component, define a field-level mapping from:

- `DataScienceCluster.spec.components.<component>` to component selection, values, feature gates, and native API configuration.
- Relevant `DSCInitialization` fields to platform-core, shared-service, and adapter configuration.
- Existing status and conditions to the new health model.

Every source field is classified as:

- Preserved directly.
- Translated to a new field or native API.
- Replaced by capability discovery.
- Deprecated with an explicit warning and documented alternative.
- Unsupported and blocking migration.

The migration plan displays the resolved mapping before mutation. Defaults are materialized so a later release cannot reinterpret an omitted source value differently.

During the compatibility period, one of the following must be chosen explicitly:

1. Preserve DSC and DSCI as read-only records of migrated intent.
2. Provide a compatibility translator that writes the new configuration model.
3. Convert and archive them as part of the installation record.

The old modular operator must not continue reconciling translated fields after ownership moves.

## 10. Relinquishing modular-operator ownership

Per-component migration requires a non-destructive way to stop old reconciliation. Preferred mechanisms, in order, are:

1. A supported per-component migration or externally-managed mode in the old operator.
2. A migration shim that prevents writes for a named component while preserving status needed for the handoff.
3. Fencing the complete platform operator and migrating an atomic dependency group.

Setting a component to a normal removed state is not a valid fence if it deletes operands. Scaling down the operator is not sufficient unless webhooks, secondary controllers, and OLM-driven replacement behavior are also accounted for.

Fencing must be observable and verified by proving that managed fields and resource versions remain unchanged during a defined quiet period or shadow-validation window.

## 11. Engineering process for one component

### Step 1: establish ownership and migration leads

Assign a component owner, installer owner, migration owner, QE owner, and support reviewer. Record the component's dependency wave and blocking platform contracts.

### Step 2: complete the source inventory

Run automated discovery against representative installations and reconcile it with operator code and manifests. Include pristine, upgraded, drifted, and partially failed states.

### Step 3: define the target boundary

Classify the component, separate finite installation logic from continuous reconciliation, assign shared resources to one owner, and document external capability contracts.

### Step 4: create independent artifacts

Create the chart, controller image if needed, CRD artifact, migration artifact, diagnostics, component contract, and release-pipeline outputs. Preserve stable names and APIs unless a separately reviewed migration requires a change.

### Step 5: implement clean install and uninstall

Prove direct and GitOps installation, health, idempotent reinstall, retained-data behavior, and least-privileged uninstall before attempting adoption.

### Step 6: implement configuration translation

Translate DSC, DSCI, feature gates, environment-specific settings, image overrides, and supported drift into explicit target configuration. Report any lossy mapping as a blocking error unless product policy approves it.

### Step 7: implement fencing and adoption

Stop old writes without deletion, prepare compatible APIs, install the target manager in a provably suspended state, and transfer labels, owner references, finalizers, Helm metadata, and Server-Side Apply fields deliberately. Optional read-only or shadow validation is used only when the component contract defines and tests it.

### Step 8: implement API and data migration

Apply backward-compatible CRDs first, keep required conversion webhooks available, migrate stored objects and application data in resumable batches, and delay irreversible writes until the commit point.

### Step 9: integrate product assembly

At Technology Preview or later, add the component to the release record, dependency graph, mirror calculation, shared-service resolution, health aggregation, support bundle, and product qualification matrix. Define whether an earlier Developer Preview installation must be removed, can coexist in a separate namespace, or has an explicitly qualified migration. Do not add Developer Preview artifacts or state to installer inventory.

### Step 10: test interruption and rollback

Terminate the installer after every durable stage. Verify that resume is idempotent and that rollback restores the old manager and ownership before the commit point.

### Step 11: demonstrate customer-state fidelity

Compare APIs, workloads, endpoints, data, security configuration, user changes, and support status before and after migration. Differences require an explicit approved explanation.

### Step 12: approve and document completion

Component, installer, QE, security, support, and product owners approve the evidence. The release record may select the new component path only after all exit criteria pass.

## 12. Live customer migration sequence

One installer run executes the following sequence across every selected component and atomic dependency group. It may process groups in dependency order, but it has one source-installation commit point. The approved plan can request a pause there for a separate decision.

When one source RHOAI installation maps to more than one target product, the plan contains an aggregate transition manifest: the pinned source identity; every target product release and installation identity; the responsibility mapping; all installation and provider Lease scopes; aggregate verification; and rollback actions for every target. Each target installation record remains pending under that transition. After aggregate verification, one compare-and-swap commit decision and monotonic epoch in the aggregate transition record closes the shared rollback window atomically; target records then finalize idempotently with that epoch. Status reports a committed transition as `finalizing_records` and blocks new lifecycle work and source cleanup until every target record verifies the epoch. A replacement runner resumes partial fan-out. Before that decision, a failure restores every target and the source graph; no target closes its rollback window independently. A release may instead qualify separate migrations only when the source manager can remain authoritative for the unmigrated responsibilities without overlapping target ownership.

### 12.1 Discover

Inventory:

- OLM Subscriptions, InstallPlans, CSVs, and operator deployment.
- DSC, DSCI, component CRs, internal module CRs, and CRDs.
- Stored API versions, webhooks, owner references, finalizers, and managed fields.
- Workloads, Services, Routes or Ingresses, Secrets, PVCs, certificates, and namespaces.
- Platform configuration, feature gates, image overrides, and user drift.
- Persistent and external data.

### 12.2 Validate

- Resolve the target release and component migration contract.
- Check dependencies, platform capabilities, source versions, and unsupported settings.
- Classify every continuous source duty as safe or unsafe to quiesce, name its tested maximum quiescence interval and failure response, and identify any atomic handoff or temporary narrowly scoped writer required when the duty cannot pause.
- Verify backup, capacity, image availability, and required privileges.
- Show the canonical plan digest, required Lease scopes, configuration mapping, ownership changes, commit point, and rollback plan.

No mutation occurs until validation succeeds.

### 12.3 Prepare recovery

- Before the first cluster mutation or reviewed source Git change, establish the independent source-baseline workload probe with its predefined request rate, observation window, endpoint identity, correctness, latency, error, and timeout thresholds. Keep it running continuously through target preparation, fencing, handoff, verification, commit and cleanup, and through the complete separate rollback run.
- Before the first cluster mutation, acquire every installation and shared-dependency Lease in deterministic name order and record its fencing epoch. If any scope is unavailable, release all acquired Leases and report `OPERATION_IN_PROGRESS` without changing ownership or workloads.
- Create a durable handoff record per writer, bound to the run, Lease and fencing epoch. Forward progress is `source_active → quiesced → target_active`. Only the active writer at the current epoch may reconcile. Record the intended direction and any pending fence in the same record. Each update uses `resourceVersion` compare-and-swap against the expected state, direction and epoch. A conflict stops the caller until it reconciles live state.
- Back up irreconstructible data.
- Export customer custom resources and effective configuration.
- Record stable endpoints, identities, certificates, and data checksums.
- Verify the documented restore procedure.
- Verify that the pinned source operator and all artifacts needed to resume OLM reconciliation are available by digest.
- Rehearse or prove the component rollback steps that restore source-compatible ownership, APIs, and data state without a backup restore.
- Before fencing a continuous duty, arm a runner-independent recovery mechanism with the approved restoration inputs and authority to follow the [per-writer rollback procedure](#17-rollback-and-commit-point). Budget for detecting runner loss, taking over the Lease, restoring ownership and resuming reconciliation within the declared maximum pause. Fence expiry alone must never enable writes. If recovery cannot meet the bound, qualify an atomic takeover or temporary writer before proceeding. Otherwise block migration before mutation.
- Record the `prepared` checkpoint only after the reviewed plan and rollback prerequisites are durable.

### 12.4 Prepare compatible APIs and the suspended target manager

- Install and verify any conversion webhook before a CRD depends on it.
- Apply additive, backward-compatible CRD versions required by both source and target managers before starting the target controller.
- Install scoped RBAC, chart resources, and the target controller in a provably suspended state, such as zero replicas or an enforced observe-only migration mode.
- Do not start a target controller merely because read-only or shadow behavior might be available; that behavior must be an explicit, tested component capability.
- Verify the target image, configuration, RBAC, webhook prerequisites, and API compatibility while operand writes remain disabled.

### 12.5 Fence the old writer

- Confirm the independent probe and recovery mechanism are healthy. Before issuing the fence, durably mark `fence_pending` on the `source_active` record with the restoration reference and pause deadline. Start the timer here so the interval before the next state transition counts toward the bound.
- For a GitOps-managed OLM source, advance the reviewed Git declaration that suspends or transfers source reconciliation and prevents the GitOps controller from recreating the old writer. For a directly managed source, activate the equivalent supported fence.
- Prevent OLM or another mechanism from restarting an active old writer unexpectedly.
- Verify that the source controller is no longer mutating the component.
- Once the source is observably stopped, atomically change `source_active` with `fence_pending` to `quiesced` and clear the pending marker at the held epoch. Ownership transfer requires this durable transition.
- If the runner dies, the probe fails or the remaining time reaches the reserved recovery budget, invoke the [per-writer recovery procedure](#17-rollback-and-commit-point). It covers interruption on either side of the fence. A retry cannot reset the deadline.

### 12.6 Transfer ownership

- Adopt resources under the target Helm release only where chart ownership is appropriate.
- Transfer Server-Side Apply fields using stable manager identities.
- Replace owner references only after proving that garbage collection cannot delete retained state.
- Transfer or replace finalizers with an idempotent recovery path.
- Preserve stable Services, Routes, Secrets, PVCs, and customer CRs.

Helm adoption flags alone are insufficient. They do not migrate semantics, fields, CRDs, data, finalizers, or active controllers.

Record `adopted` after the approved ownership changes are durable and before any later stage that depends on target ownership.

### 12.7 Migrate APIs and data

- Convert stored objects and verify `status.storedVersions`.
- Run application-data migrations in bounded, checkpointed batches.
- Keep old and new software mutually compatible until rollback is intentionally closed.

### 12.8 Enable target reconciliation

- Prepare the suspended target for immediate activation. Only the current forward operation may win `quiesced → target_active` after verifying the complete ownership transfer. A recovery claim excludes target activation. Restart and failover must meet the declared pause bound, including any temporary-writer or atomic-takeover path.
- Start the suspended controller or switch it from observe-only to active reconciliation only under that active writer state, then grant its planned write ownership.
- Verify expected conditions and absence of ownership conflicts.
- Confirm that the old manager remains fenced.

### 12.9 Verify and commit

Verify:

- Workload availability and data integrity.
- Public APIs and custom resources.
- Stable endpoints, certificates, identities, and network behavior.
- Dependency and shared-service health.
- Effective configuration and user changes.
- Direct or GitOps convergence.
- Diagnostics and support-bundle completeness.

Record component verification as journal steps. Record the installation-level `verified` checkpoint only after every selected component and shared service passes all required postconditions and independent workload evidence. A direct run commits automatically unless the approved plan requests a pause for `rhai commit` or `rhai rollback`. For one target installation, record `committed` only after checking the required Leases and rechecking fresh aggregate evidence, fencing, journal state, and live ownership. For one source transition with several targets, first compare-and-swap the aggregate decision and commit epoch, then idempotently finalize each target record with that epoch; partial finalization is `committed · finalizing_records`, not a new rollback window. Reacquire Leases if the run paused.

### 12.10 Clean up

After the installation-level commit:

- Remove obsolete internal CRs, RBAC, deployments, and migration-only artifacts.
- Remove only unambiguously owned RHOAI Subscription, ClusterServiceVersion, catalog, namespace, or OperatorGroup resources when no remaining component or rollback path depends on them and no unrelated operator shares them. Retain cluster OLM services, OLM APIs, shared resources, and every unrelated operator.
- Retain public APIs and customer data according to policy.
- Update the installation record to the target manager and artifact digests.

A repeated commit retries only unfinished source cleanup and does not reopen rollback.

## 13. Ownership-transfer rules

Every resource is classified before migration:

- **Adopt:** the target manager retains identity and assumes ownership.
- **Retain external:** the target references the resource but never owns or deletes it.
- **Replace in place:** configuration or ownership changes without changing identity.
- **Create parallel and switch:** used when an atomic endpoint or controller switch is safer.
- **Remove after commit:** obsolete source-control-plane resources only.
- **Preserve indefinitely:** customer data or compatibility APIs retained by policy.

Delete-and-recreate is prohibited by default for CRDs, customer custom resources, stable Services, Secrets, PVCs, databases, and externally visible identities.

Shared resources have exactly one writer. Where multiple components contribute configuration, field ownership is partitioned or a dedicated shared-service owner performs composition.

## 14. CRDs, webhooks, and finalizers

### CRDs

- Treat each CRD as a persisted public API unless explicitly proven internal.
- Add target versions before removing source versions.
- Preserve round-trip fidelity through conversion.
- Migrate stored objects before dropping old storage versions.
- Do not rely on Helm to upgrade or roll back CRDs.

### Webhooks

- Keep conversion webhooks available throughout dependent CRD transitions.
- Install and verify target webhooks before switching references.
- Avoid having old and new mutating webhooks process the same request.
- Account for failure policy, selectors, certificates, and the webhook's own startup dependencies.

### Finalizers

- Identify every finalizer implementation and the resources it protects.
- Never remove a finalizer merely to force progress without reproducing its required cleanup or retention behavior.
- Transfer finalizer ownership only after the target controller can complete and recover the operation.

## 15. Shared services and dependency groups

Some components cannot move safely in isolation. Define an atomic dependency group when:

- Two components write the same shared resource.
- A component and its conversion or admission webhook must switch together.
- A shared gateway, authentication, certificate, or monitoring contract changes incompatibly.
- The old operator cannot fence only one member without deleting or mutating another.

For each group, define install order, fence order, enablement order, verification, and contribution to installation-level rollback and commit preconditions as one migration contract. An atomic dependency group does not receive its own customer-visible commit point.

Bring-your-own services are validated before migration and remain external. The installer must not adopt or delete them.

## 16. Recommended product-engineering migration waves

These waves order component extraction, contract development, and qualification before release. They do not create per-component commit points in a customer's live migration. If a separate release decision selects a hybrid bridge, the selected component groups transfer within one planned installation-level transaction and commit into the manager graph qualified for that bridge. A direct target or another bridge follows the manager graph and migration contract qualified by its own release record. Later releases may transfer additional groups through their own installation-level upgrade and commit.

### Wave 0: contracts and migration infrastructure

Deliver the release record, component contract, installation record, migration journal, ownership inventory, health model, and modular-operator fencing mechanism.

### Wave 1: low-dependency leaf components

Select components with little persistent data, few shared writes, no critical webhooks, and clear workload ownership. Use them to validate artifact, configuration, adoption, support, and release processes.

### Wave 2: existing standalone component controllers

Move CRD, RBAC, controller installation, and product-side integration bindings from the meta-operator and module wrappers into charts and finite installer stages while leaving customer-owned provider lifecycle external. Retain only direct product-domain reconciliation, under a scoped service account. The exit gate proves that no retained runtime identity can install or upgrade another controller, mutate its own RBAC, or exercise installer-wide privilege.

### Wave 3: embedded stateful component reconcilers

Extract controllers or chart-only lifecycle, migrate CRDs and data, and prove per-component fencing and rollback.

### Wave 4: shared platform services

Migrate gateway, authentication, monitoring, certificates, trusted CA, networking, and other multi-component capabilities after their consumer contracts are stable.

### Wave 5: platform assembly and compatibility surfaces

Move remaining DSCI and DSC assembly, aggregate status, support behavior, and cleanup. Remove the meta-operator only after no supported component or migration path depends on it.

Wave order may change based on the dependency graph, but shared services and final platform removal should not be used as the first proof point.

## 17. Rollback and commit point

Rollback from `prepared`, `adopted` or `verified` uses each writer's durable state and observed activity. An installation checkpoint alone cannot tell which writers moved. The independent recovery mechanism uses the same procedure after runner loss.

1. Reconcile the journal, handoff records and live state. Hold all required Leases, taking over expired ones under the [Lease recovery rules](installer-architecture.md#116-installation-record-and-migration-journal). Claim recovery with compare-and-swap on each affected record, preserving observed state and pending fences while binding the current epoch. This excludes further forward transitions. If activation won a race, reread the state and handle the active target.
2. Process dependent writers in rollback order. Keep each target suspended or fenced during restoration. For GitOps, use the approved recovery declarations and verify observed sync before enabling the restored writer.

   | Writer state | Required action |
   | --- | --- |
   | `source_active` without a pending operation | Verify the source is still reconciling, the target is inactive and ownership is intact. Undo any reversible target preparation without interrupting the source. |
   | `source_active` with `fence_pending` | Reconcile the outstanding fence, including any in-flight request. Complete fencing, prove the source has stopped, then conditionally clear the marker and move to `quiesced`. This also covers a crash after the fence took effect but before the state update. |
   | `source_active` with `resume_pending` | Recheck source ownership and target exclusion, then finish step 4 without repeating the transition. |
   | `quiesced` | Verify both writers are stopped. Inspect partial transfers and proceed directly to restoration. |
   | `target_active` | Fence the target, verify it has stopped and win `target_active → quiesced` at the current epoch before restoring ownership. |

3. For each `quiesced` writer, restore source-compatible APIs, CRDs and data without losing accepted writes. Restore and verify field ownership, owner references and finalizers, including partially transferred resources. Keep target activation excluded throughout.
4. Only after restoration succeeds, win `quiesced → source_active` and set `resume_pending` in the same update at the current epoch. Re-enable the pinned source reconciler idempotently. Clear the marker after proving the source reconciles a controlled change.
5. Verify every source writer, workload, endpoint and data check before recording `rolled_back`.

The installation migration commit point occurs only after:

- Target reconciliation is healthy.
- Data and APIs pass integrity checks.
- Stable endpoints and workloads pass availability checks.
- No source writer remains active.
- Configuration fidelity and support collection are verified.
- All pre-commit transitions remain in-place reversible; irreversible transitions are deferred to documented post-commit cleanup.

Successful rollback records `rolled_back`; repeating rollback makes no further changes. After `committed`, recovery is defined as forward repair or restore, not automatic Helm rollback.

If a source-to-target path cannot satisfy this in-place guarantee, the product must not advertise it as a supported direct migration or expose `rollbackAvailable: true`. It requires a separately qualified restore-based or forward-only procedure with its data-loss boundary, recovery point objective, recovery time objective, and customer approval stated before mutation.

There is no earlier component-level commit point during the customer handoff. Component verification remains reversible journal state until the complete installation is committed. OLM and meta-operator cleanup begins only after that commit and must not affect retained APIs, workloads, or data.

## 18. Test matrix

Every component migration is tested from:

- The immediately previous supported source.
- The oldest directly supported source.
- A pristine installation.
- A realistically drifted installation.
- A partially failed prior upgrade.
- Enabled, disabled, and removed component states where supported.
- Default and customized DSC and DSCI configuration.
- Direct and GitOps-managed target state.
- Directly managed and GitOps-managed OLM source state, crossed with each supported target deployer.
- Connected and disconnected clusters.
- Supported Kubernetes or OpenShift versions, architectures, accelerators, proxy, FIPS, and custom certificates.

Each lane verifies:

- A customer-like workload probe running continuously from before the first cluster mutation or source Git change through target preparation, fencing, handoff, target verification, commit and cleanup and, in a separate reset run, through interruption and pre-commit rollback. The release contract predefines request rate, observation window, endpoint identity, correctness, latency, error, and timeout thresholds; a zero-downtime claim permits no failed requests or lost workload progress.
- CRD, CR, Secret, PVC, Route or Ingress, certificate, and finalizer preservation.
- API and data integrity.
- Configuration fidelity.
- Single-writer enforcement.
- Competing-operation rejection for every required Lease scope.
- Lease-renewal loss, fencing-epoch mismatch, and journal compare-and-swap failure stop a stale writer before its next mutation.
- Replacement-runner recovery reconciles live state with the last durable journal step before an expired Lease is taken over.
- Inject runner loss before and after the source fence takes effect, before recording `quiesced`, during partial ownership transfer and after recording restoration but before re-enabling the source. Prove the independent recovery path meets the original pause deadline without dual writers.
- Roll back a `prepared` installation and a mixed set of writers. Verify stale epochs and illegal transitions fail, recovery excludes forward activation, source ownership is restored before writes resume and repeated rollback is idempotent.
- Least-privileged target RBAC.
- Interruption and idempotent resume from `prepared`, `adopted`, and `verified`.
- In-place rollback from `prepared`, `adopted`, and `verified`, including source reconciliation without backup restoration, plus separately tested recovery after commit.
- For a GitOps-managed source, rollback restores both its reviewed declarative configuration and the source operator, then proves that reconciliation restart cannot recreate a dual writer and that a controlled source change converges.
- Health, diagnosis, and support-bundle output.
- CLI and TUI presentation of the same plan and state.

## 19. Component exit criteria

A component is considered migrated only when:

- All current modular-operator responsibilities have named target owners.
- Independent artifacts and component contracts are signed and published.
- Clean direct and GitOps installation pass.
- Existing DSC and DSCI intent is preserved or explicitly rejected before mutation.
- The old writer can be fenced without deleting workloads or customer state.
- Adoption preserves APIs, data, endpoints, identity, and supported customization.
- CRD, webhook, data, finalizer, and ownership transitions pass all source lanes.
- In-place resume and rollback pass from every pre-commit checkpoint without restoring application data, the source operator reconciles after rollback, and repeated commit and rollback are idempotent.
- The shared core rejects a missing or mismatched plan approval, a competing Lease holder, and a stale fencing epoch before unsafe writes.
- Runtime RBAC is narrower than or equal to the justified component scope.
- Product health, diagnosis, mirroring, and support workflows include the component.
- The release qualification matrix passes with the component selected and omitted.
- Support and field teams have a documented diagnostic and recovery procedure.

Chart availability alone does not satisfy these criteria.

## 20. Legacy assembly exit criteria

The RHOAI modular operator can be removed from the supported target installation only when:

- Every supported target product and migration path satisfies its exit criteria.
- Every retained infrastructure capability has one owner and a versioned customer-owned integration or product contract.
- Release selection, dependencies, configuration, status, upgrades, cleanup, and support have replacement implementations.
- DSC and DSCI compatibility policy is implemented and documented.
- OLM-to-new-installer migration passes all required source states.
- No target runtime controller requires the old operator's service account or broad RBAC.
- OLM and operator cleanup cannot garbage-collect retained APIs, data, or workloads.
- Direct and GitOps modes converge on equivalent supported state.
- The reviewed cleanup is limited to unambiguously owned RHOAI resources; cluster OLM services and unrelated operator resources remain installed and unaffected.
- Each target product's rollback and recovery policy is approved.

## 21. Required migration evidence

Each component contributes the following evidence to its review:

- Completed source inventory and ownership map.
- Target architecture and component contract.
- DSC and DSCI field mapping.
- Rendered chart and CRD diffs.
- RBAC comparison.
- Dependency and shared-service map.
- Automated clean-install, adoption, upgrade, interruption, rollback, and uninstall results.
- Canonical plan digest and recorded approval mode, Lease and fencing-epoch traces, and durable journal transitions for the tested run. Include the independent approval digest or attestation for a separately approved plan.
- Direct and staged GitOps results showing equivalent checkpoints, postconditions, and final supported state.
- Data and endpoint fidelity report.
- Timestamped continuous workload-probe evidence covering the interval before the first cluster mutation or source Git change, target preparation, fencing, handoff, target verification, interruption, rollback, restored source reconciliation, commit, and cleanup where applicable.
- Runner-loss evidence immediately after fencing and during ownership transfer, including fail-safe deadline, fencing epoch, writer-state transitions, absence of dual writers, and bounded restoration or takeover.
- Evidence that pre-commit rollback restored source reconciliation in place, including the controlled change and workload probe result.
- Health and support-bundle examples.
- Known limitations, blocked source states, and recovery instructions.

This evidence is versioned with the migration contract so a later release can reproduce the decision.

## 22. Risks and mitigations

**A chart conversion omits hidden operator behavior.** Require code-backed inventory, responsibility mapping, and parity evidence before adoption work.

**The old and new controllers fight.** Implement verified fencing, stable field managers, and single-writer assertions.

**A competing or stale installer continues mutating.** Acquire every required Lease in deterministic order, verify fencing epochs before each stage, use journal `resourceVersion` preconditions, and stop immediately when renewal or compare-and-swap fails.

**An edited plan inherits an earlier approval.** Canonically digest executable plan content; a separately reviewed saved plan requires its independently supplied approval to match that exact digest.

**DSC or DSCI configuration is silently lost.** Use field-level mapping, materialized defaults, preflight comparison, and blocking errors for lossy translations.

**Owner-reference changes delete workloads or data.** Classify retention before mutation and verify garbage-collection behavior in failure tests.

**Shared services move too early.** Migrate in dependency waves and stabilize consumer contracts before shared-service ownership changes.

**Component independence creates unsupported combinations.** Publish only release-record combinations that pass product qualification.

**Rollback is claimed beyond technical possibility.** Define per-stage reversibility and distinguish rollback, restore, and forward recovery.

**The transition requires permanent migration privileges.** Keep administrative actions in finite installer stages and retain only scoped runtime RBAC.

## 23. Open decisions

1. The exact modular-operator mechanism for per-component non-destructive fencing.
2. Whether DSC and DSCI remain read-only compatibility APIs, receive a translator, or are archived after conversion.
3. Which components form atomic dependency groups.
4. The first component set for migration waves 1 and 2.
5. Which source RHOAI versions receive direct migration paths.
6. The platform-level OLM and meta-operator cleanup sequence.
7. Retention periods for source compatibility APIs and migration journals.
8. Approval authority for lossy configuration mappings or post-commit-only recovery.

## 24. Related documents and source material

This migration design relates to the repository architecture and derives from the listed source material:

- [OpenShift AI Installer Architecture](installer-architecture.md)
- [RHOAI 3.7 Hybrid Management Decision](rhoai-3.7-hybrid-management-decision.md)
- [Shared Glossary](../glossary.md)
- *OpenShift AI Modular Operator Origins and Independent Component Installation*
- *OLM and Helm Upgrade and Migration Experience*
- *Kubernetes Upgrade Resilience and Cross Distribution Portability*
- *OpenShift AI Installation, Upgrade & Migration Reboot*
