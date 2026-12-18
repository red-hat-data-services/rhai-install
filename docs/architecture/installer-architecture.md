---
title: OpenShift AI Installer Architecture
status: draft
date: 2026-12-15
role: integrated architecture proposal
---

# OpenShift AI Installer Architecture

## How to review this document

Use the [shared glossary](../glossary.md) for project terminology. Review sections 1–6 for the problem, scope, goals, and proposed decisions; sections 7–11 for the logical design, execution model, subsystems, and authoritative artifacts; sections 12–22 for packaging and operational behavior; and sections 23–26 for verification, delivery, risks, and important open questions. The proposed decision records linked under [Related documents and source material](#27-related-documents-and-source-material) provide deeper rationale for selected topics.

## 1. Executive summary

Red Hat AI products will use independently releasable Helm charts and a shared installer core to install, upgrade, configure, diagnose, and support product compositions whose managed lifecycle units declare their own scope and cardinality. Two user interfaces sit on that core:

- A command-line interface for people, agents, scripts, CI, and GitOps workflows.
- A terminal user interface for interactive discovery, configuration, plan review, execution, progress monitoring, diagnosis, and support collection.

The CLI and TUI are thin front ends. They use the same release resolver, cluster discovery, compatibility checks, planner, migration engine, executors, health model, and installation state. An operation created in one interface can be inspected, resumed, or diagnosed in the other.

Helm is the packaging layer, not the lifecycle architecture. The complete design also includes:

- An immutable, signed product release plus signed payload snapshots and qualification attachments defining each installable selection ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)).
- Versioned component contracts declaring dependencies, capabilities, ownership, health, and lifecycle behavior.
- Explicit lifecycle management for CRDs, custom resources, persisted data, webhooks, and shared services.
- Deterministic plans with durable checkpoints, rollback boundaries, and audit records.
- An installation record for one product composition on a cluster, including the identities and scopes of its managed units, independent of Helm release metadata.
- Shared compatibility, planning, mirroring, and execution machinery with product-specific health, diagnosis, and support contracts.

The design removes the RHAI Operator, module operators, and any replacement privileged meta-operator from the target architecture. It does not remove narrowly scoped controllers that reconcile a product's own domain behavior. Product assembly moves into signed release metadata and the shared installer core, which runs only for finite operations.

The target is not one decomposed RHAI platform. RHAI Inference, RHAI Training, RHAI Agentic, and other offerings are separate product lifecycle boundaries. They may reuse components and installer machinery without sharing a required runtime control plane, shared-service implementation, or cluster-wide status resource. Infrastructure such as ingress, Gateway API implementations, identity, storage, certificates, and observability is customer-owned by default; `rhai` discovers, validates, and helps wire supported providers.

Migration of existing components and customer installations is defined separately in [OpenShift AI Modular Operator Component Migration](modular-operator-component-migration.md).

## 2. Scope

This document defines the target architecture for:

- The shared installer core.
- The CLI and TUI.
- Direct and GitOps execution.
- Release and component metadata.
- Helm, CRD, and migration artifact packaging.
- Installation, upgrade, configuration, mirroring, diagnosis, and support workflows.
- Security, portability, disconnected use, incremental releases, and verification.
- Product compositions that mix cluster-scoped and namespace-scoped managed units, including multiple namespaced instances where supported.

It describes the destination architecture. The process for extracting components from the current RHOAI modular operator and transferring live ownership is covered by the companion migration document.

## 3. Context

The current RHAI platform couples several concerns:

- OLM packages and upgrades the RHOAI operator on OpenShift.
- The platform operator initializes the cluster, selects components, owns shared services, coordinates component lifecycle, and reports status.
- Many component reconcilers share one process, release train, permission envelope, and failure domain.
- Generic Kubernetes installations use a different Helm-based path.
- Product z-streams rebuild and re-release substantially more than the components that changed.
- Long-lived installations accumulate migration risk and may require serial product and cluster upgrades.

The operator was created for valid reasons. The original KfDef design could apply arbitrary Kustomize content but could not reliably own, customize, observe, upgrade, or clean up an integrated platform. DataScienceCluster and DSCInitialization made platform initialization and component lifecycle explicit. Later per-component reconcilers improved isolation inside the operator binary.

The assumptions behind a single assembly operator have weakened:

- Many components now have their own controllers or can own their lifecycle directly.
- Component teams need independent repositories, patches, releases, and failure boundaries.
- Permanent near-cluster-admin runtime permissions are no longer an acceptable default.
- OLM and OpenShift are not the only target environment.
- DSC and DSCI need not remain the only public control surface.
- Source-to-target migrations can be modeled and tested as finite workflows outside a steady-state reconciler.

The product discussion also invalidated a broader assumption: preserving today's customer outcomes does not require preserving one RHAI platform boundary or RHAI-owned implementations of every shared service. Cluster administrators and product administrators are separate personas. The target therefore treats products, not the current platform, as lifecycle and support boundaries.

Other assumptions remain true:

- Only tested combinations of component versions are supportable.
- Product configuration and every consumed infrastructure capability require clear ownership.
- CRDs, stored objects, finalizers, webhooks, data, and field ownership need deliberate lifecycle handling.
- Customers and support teams need one answer per product composition for what is installed, which managed-unit instances it contains, whether they are healthy, and whether the composition is supported.
- Runtime reconciliation remains valuable where a component owns long-running desired state.

The architecture therefore preserves functions and explicit ownership, not the shared process or today's platform machinery.

## 4. Goals

The system must:

1. Provide one supported installer model for independent Red Hat AI products with explicitly scoped managed units on OpenShift and other conformant Kubernetes distributions.
2. Give the CLI and TUI equivalent functionality through one shared implementation.
3. Support people, automation, agents, CI, and GitOps through the same plan model.
4. Install a selected product without requiring unrelated RHAI products or a shared runtime platform core.
5. Allow products and components to release independently while preserving coherent qualified product releases.
6. Use elevated installation privilege only while a change is being performed.
7. Eliminate privileged RHAI assembly controllers and give every remaining runtime controller only the permissions required for its product domain.
8. Upgrade directly from each supported source state when a tested migration path exists.
9. Make workflows idempotent, observable, interruptible, and resumable.
10. Upgrade a qualified component or dependency closure without changing unrelated component revisions.
11. Preserve a defined rollback path until an explicit commit point.
12. Support connected, disconnected, proxy, FIPS, multi-architecture, and accelerator-specific environments.
13. Produce a compatibility verdict, health report, diagnostic workflow, and support bundle for each product installation.
14. Support feature bundles that compose cluster-scoped and namespace-scoped units without deriving bundle scope, including named bundle instances, shared-provider reuse, and compatible mixed versions where qualified.
15. Target one named bundle instance for upgrade or recovery without mutating its peers, while retaining the complete product release as the release and support boundary.
16. Discover and assist with customer-owned infrastructure integrations without silently adopting their lifecycle.

## 5. Non-goals

The initial design does not:

- Eliminate all operators, controllers, or Kubernetes custom APIs.
- Claim that Helm alone makes upgrades or rollback safe.
- Support arbitrary, untested combinations of component versions.
- Promise in-place rollback after an irreversible transition has crossed its declared boundary.
- Require every component to expose a CRD when it already has an appropriate native API.
- Deliver a non-Kubernetes runtime target in phase 1, although the contracts should not prevent one later.
- Replace component-specific domain logic with generic installer logic.
- Make a collection of uncoordinated independent charts the supported product model.
- Preserve the current RHAI platform boundary, shared-service implementations, or aggregate status API merely because they exist today.
- Require one cluster-wide `FeatureBundle` custom resource or uniform runtime companion.
- Make the product own customer ingress, Gateway implementations, identity, storage, certificate, or observability infrastructure by default.
- Put product lifecycle logic separately into the CLI and TUI.
- Install, inventory, upgrade, diagnose, or report Developer Preview (Experimental) software. Developer Preview delivery remains outside `rhai` until the feature reaches Technology Preview and is deliberately integrated.

## 6. Architectural decisions

The [ADR index](../adr/README.md) tracks which decisions are proposed or withdrawn. The following sections describe how the proposals fit together in the installer.

### 6.1 Use a shared installer core

All product lifecycle behavior resides in a reusable application core. The CLI, TUI, tests, and future interfaces call this core through a stable in-process API. They do not independently resolve releases, construct plans, invoke Helm, or interpret health.

### 6.2 Make the CLI and TUI thin adapters

The CLI translates flags, files, and standard input into core requests and renders results as text or structured data. The TUI builds the same requests through interactive forms and renders the same plans, events, and results as terminal views.

The TUI must not shell out to the CLI as its primary integration. Both front ends are distributed in one `rhai` executable, with bare `rhai` opening Home in a terminal and guided lifecycle commands opening the same Bubble Tea screens at the requested workflow.

### 6.3 Separate product assembly from runtime reconciliation

Installation, upgrade, and migration are finite administrative operations. The invoking administrator, CI identity, or GitOps controller supplies elevated privilege only while an operation is active. The RHAI Operator, module operators, and a replacement meta-operator are absent from the target. Long-running controllers remain only where they reconcile a product's domain behavior, have a named continuous duty, and use scoped RBAC.

### 6.4 Preserve qualified products without preserving one platform

Each Red Hat AI product retains its own product version and support contract. The product release defines the default component policy, the exact additional component-release identities qualified within its compatibility envelope, the scope and cardinality of every managed unit, and the qualified platform and accelerator scopes. Each qualification scope pins one target's exact executable manifest digests, and the payload snapshot publishes the active offers. Products may reuse components without sharing one RHAI runtime control plane.

### 6.5 Treat compatibility and ownership as data

Supported Kubernetes versions, component combinations, dependencies, architectures, accelerators, feature gates, shared-service capabilities, and resource ownership are machine-readable inputs to planning.

### 6.6 Treat migrations as workflows

CRD conversion, data migration, controller handoff, certificate rotation, and field-ownership transfer are explicit, versioned stages. They are not hidden side effects of controller startup or `helm upgrade`.

### 6.7 Prefer capability discovery to distribution detection

The portable core uses stable Kubernetes APIs and discovers required capabilities. Customer-owned integrations are the default for gateway or ingress, identity, certificates, storage, observability, security policy, and accelerators. Small product-side profiles and adapters validate and wire those capabilities without taking over their lifecycle.

### 6.8 Implement one Go application

[ADR 0007](../adr/0007-cli-implementation-language.md) proposes one Go binary. The CLI and TUI adapters depend on the shared core. Core packages have no dependency on Cobra or Bubble Tea.

### 6.9 Keep Developer Preview outside the installer

Developer Preview (Experimental) software is delivered and managed independently of `rhai`, as it is today. It is absent from release records, component contracts, installation records, compatibility resolution, plans, status, health, diagnosis, upgrades, rollback, mirroring, and support bundles. `rhai status` reports only the base product and installer-managed components; it neither identifies nor classifies Developer Preview software that may also be present on the cluster.

Installing Developer Preview software does not by itself change the support status of the installer-managed base installation. The Developer Preview software remains unsupported, and its own delivery mechanism and documentation own its installation, removal, diagnostics, and upgrade guidance. Installer discovery and support collection stay scoped to the managed inventory instead of scanning arbitrary namespaces for experimental software.

The external Developer Preview publisher owns a compatibility declaration and preflight gate against supported product releases. Before mutation, that delivery path must reject conflicting CRDs, webhooks, cluster-scoped providers, field ownership, and API versions. This responsibility is not transferred to `rhai`, but it cannot be omitted merely because the software is outside the managed inventory. Until an external publisher implements and proves that gate, coexistence with a supported installation is an unresolved decision rather than an assumed-safe path.

Integration begins no earlier than Technology Preview. At that point the component-release identity must enter a signed product release with a support level, dependencies, ownership, health, lifecycle, diagnostics, and qualified transition paths; each qualification scope pins its exact executable manifests. Publication does not imply automatic adoption of an earlier Developer Preview installation. The product may require customers to remove the Developer Preview instance before upgrade, install the Technology Preview or GA version in a new namespace, or use a separately designed and qualified migration. `rhai` offers in-place adoption only when that transition is explicitly represented and tested.

### 6.10 Expose explicit configuration, not universal overrides

Every customer-relevant default is explicit and versioned, but not every default is overridable. Each component contract defines its supported configuration surface, validation constraints, and immutable security or lifecycle settings. Release records may qualify exact alternative values within that surface.

The CLI, TUI, and configuration files accept only declared configuration points. Unknown keys, protected settings, arbitrary Helm values, and values outside declared constraints are rejected before mutation. Direct changes outside the contract are treated as observed drift; the planner reports their owner and effect on support or upgrade eligibility instead of silently adopting them. A component owner can add a new supported configuration point through its normal contract, qualification, and release process.

### 6.11 Permit reviewed AI-assisted Phase 1 documentation

Phase 1 may use AI-assisted documentation to accelerate implementation and rehearsal. Generated command reference comes from the Cobra command tree where possible. Narrative guides may be AI-assisted but require an accountable owner, technical review, and a successful execution of their commands and examples against the corresponding build before acceptance.

AI assistance does not establish product behavior or support policy. The implementation, versioned schemas, release artifacts, and reviewed architecture remain authoritative. Documentation ships with the build it describes, identifies illustrative values, and is regenerated or revalidated when commands or schemas change.

### 6.12 Make managed-unit scope explicit

A product or feature bundle does not have one lifecycle scope. Component and dependency contracts declare the independently managed units they contribute, and every unit declares its scope, cardinality, lifecycle owner, sharing policy, and instance identity rules. A feature bundle declares whether it is selected once or supports multiple named instances and composes qualified units without acquiring their broadest scope. One product or bundle may therefore combine shared cluster-scoped units with one or more namespace-scoped unit instances.

Every independently targetable unit also declares a digest-bound deployment profile: the component output slot and qualification-pinned chart manifest; installer-controlled values and post-rendering; release or reconciliation name and namespace rules; the rendered resource and field ownership set; shared-resource exclusions and references; and every hook or finite stage's identity, effects, and reversal contract. A second instance may reuse shared providers only by reference and must not render their objects. Qualification renders the supported instance combinations and proves that separately targetable instances own disjoint resources and fields except for explicitly declared shared references.

A cluster-scoped unit has an explicit singleton or keyed cardinality and may own disclosed cluster-scoped resources. A namespace-scoped unit has an instance name and namespace and may support multiple coexisting instances. A component may contribute units at both scopes. A cluster-scoped dependency does not make its consumers cluster-scoped: compatible named bundle instances or namespace-scoped unit instances may reuse one provider under one lifecycle owner. The installation record, plan, status, and lifecycle commands identify those units and consumers explicitly, and the resolver blocks unknown ownership or conflicting versions, CRDs, webhooks, cluster roles, fields, or configuration before mutation.

The schema permits mixed-scope graphs, but support remains closed over the immutable product release. Only bundle selections, bundle-instantiation policies, unit combinations, provider modes, and coexistence constraints explicitly qualified by that release are supported.

A lifecycle operation may target one named bundle instance and its derived dependency closure. Its stable public selector is the installation ID, bundle ID, and instance name; the namespace and managed-unit identities are derived and returned in status and plans. The product release must declare the exact source and target component releases, coexistence constraints, data and endpoint boundaries, and recovery contract. Execution rejects an omitted or ambiguous instance before mutation, locks and mutates only the declared scopes, then validates the complete observed product graph before commit. An untouched peer must receive no chart revision, workload restart, data migration, or managed-field change. If the complete graph does not satisfy one immutable product release, the operation cannot commit as supported.

### 6.13 Keep infrastructure customer-owned by default

Products declare the capabilities and connection contracts they consume. `rhai` discovers existing providers, validates them, and can render or apply approved product-side bindings. It does not install or continuously manage cluster ingress, Gateway implementations, DNS, identity, storage, certificate, or observability infrastructure unless a product release explicitly includes a narrowly scoped provider.

For RHAI Inference, the product may expose Services and supported `HTTPRoute` attachment points. The cluster administrator owns the Gateway implementation, Gateway, listeners, DNS, and policy. This is a **customer-owned integration**, not an unsupported manual setup.

Every integration contract also declares the post-install runtime invariant: provider inputs that may change, the owner of each product-side resource and field, the health or failure signal, and how connectivity, trust, credentials, or policy recover while `rhai` is absent. For ingress, it additionally names the qualified API and version, supported features, cross-namespace reference policy, TLS termination, Secret and CA ownership, hostname and DNS responsibility, and endpoint-stability guarantee. OpenShift Route and service-serving-certificate integration is an OpenShift adapter; Gateway API is a portable provider contract, and qualification does not assume they are equivalent. The owner may be the infrastructure provider, customer GitOps, or a narrowly scoped product-domain controller. If no continuous owner exists, the contract must state the manual recovery action and surface a blocking or degraded diagnostic rather than implying self-healing.

### 6.14 Tailor status to the product

The shared core standardizes result models and support evidence, but every product defines its own health and readiness contract. A cluster-wide `FeatureBundle` custom resource and a uniform runtime companion are not required. A product may justify a narrowly scoped runtime controller only for a concrete continuous duty that existing domain controllers or customer-owned integrations cannot perform.

## 7. Logical architecture

```text
                    Product-scoped product release
                    + qualified payload snapshot
                    + component and integration contracts
                                  |
                                  v
                    +---------------------------+
                    |   Shared installer core   |
                    |                           |
      +-------------+ release and policy       +-------------+
      |             | discovery and inventory  |             |
      |             | resolver and planner     |             |
      |             | migration and execution  |             |
      |             | health and support       |             |
      |             +------------+--------------+             |
      |                          |                            |
      v                          v                            v
  CLI adapter                TUI adapter               Test harness
 people, agents,          interactive plan,          deterministic core
 CI, scripts, GitOps      progress, diagnosis        requests and events
      |                          |                            |
      +--------------------------+----------------------------+
                                 |
                       Direct or GitOps executor
                                 |
                                 v
                       Kubernetes API and Helm
                                 |
          +----------------------+----------------------+
          |                      |                      |
          v                      v                      v
 Product installation   Customer-owned          CRD and migration
 charts and scoped       integration bindings    lifecycle artifacts
 domain controllers
```

The shared core is a finite product-installer application. It is invoked when needed and does not run permanently. Durable runtime reconciliation remains only in scoped product-domain controllers, customer-owned infrastructure, and the customer's selected GitOps system.

## 8. Shared core API and execution model

The core exposes operations rather than terminal concepts. Representative requests include:

- Read installation and operation status.
- Resolve a target release and component selection.
- Construct, save, or explain a plan.
- Render a plan for GitOps.
- Execute a plan, recover after interruption, or roll back an eligible migration.
- Evaluate health and compatibility.
- Calculate a disconnected mirror set.
- Create or analyze a support bundle.

Every core request returns structured models and a stream of typed events. Front ends decide only how to present those models.

### 8.1 Operation state machine

All mutating operations use the same execution state model:

```text
discovered -> planned -> approved -> executing -> verifying -> completed
executing or verifying -> interrupted
executing or verifying -> failed
eligible rollback -> rolling_back -> rolled_back
```

The migration journal records state transitions and verified checkpoints. A process restart does not lose progress. Migration checkpoints use the user-facing vocabulary already defined by the CLI proposal:

- `prepared`: the reviewed plan and rollback prerequisites are recorded; target ownership has not started.
- `adopted`: ownership transfer has started for one or more components and installation-level rollback remains available.
- `verified`: every selected target manager and independent workload check passed; automatic commit may proceed, or a plan configured to pause awaits an installation-level decision.
- `committed`: target ownership for the complete installation is final and the rollback window is closed; source cleanup may still be retryable.
- `rolled_back`: source management and the workload have been restored and verified.

Failure is an operation state, not a checkpoint. A failed run retains its last successful checkpoint and reports the actions still available from that point.

An upgrade that advertises in-place rollback also records these checkpoints:

- `prepared`: the reviewed plan, source artifacts, and any backup prerequisites are durable; target mutation has not started.
- `applied`: the target release is active, while the source remains the last committed release and can still be resumed.
- `verified`: target health and independent workload checks passed; the rollback window remains open until automatic or explicit commit.
- `committed`: the target becomes the last committed release and source-artifact cleanup may proceed; in-place rollback is no longer promised.
- `rolled_back`: source controllers and workloads are restored and verified.

Migration and upgrade use distinct checkpoints where their semantics differ: migration uses `adopted` for ownership transfer, while upgrade uses `applied` for a new product release. They share the explicit `verified`, `committed`, and `rolled_back` outcomes.

### 8.2 Event model

The core emits stable event types for:

- Phase and step started, progressed, blocked, retried, completed, or failed.
- Approval required.
- Warning or support-status change.
- Resource applied, adopted, retained, or removed.
- Health condition changed.
- Commit point approaching or crossed.

The CLI reports progress as text and provides a single JSON result when requested. The TUI can update panels and progress views without parsing human-readable CLI output.

## 9. User interfaces

### 9.1 CLI

The CLI exposes the shared core to administrators, scripts and CI. The [CLI interface](../cli/cli-interface.md#command-overview) owns command syntax, examples, terminal detection, exit codes and versioned JSON. The [automation and recovery contract](../cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation) defines the effects of preview, approval, execution and GitOps rendering. The same approved inputs must support idempotent retries.

### 9.2 TUI

The [TUI proposal](../cli/cli-tui.md#start-at-home) owns screen flow, navigation and keyboard behavior. The core supplies discovery results, eligible actions, plan details and progress events. Both interfaces must agree on the [next action for the selected target](../cli/cli-interface.md#execution-modes).

The TUI has the following responsibilities.

- Display the exact plan identifier, canonical plan digest, and release digests used by the CLI.
- Require explicit confirmation for irreversible stages and support-status changes.
- Allow the interface to close without cancelling the cluster operation and recover or retry it through the same core behavior used by the CLI.
- Remain usable over SSH and common terminal sizes and color modes.
- Provide keyboard-only navigation and avoid using color as the sole status indicator.
- Exit with guidance to the equivalent CLI command when no interactive terminal is available.
- Never introduce a workflow or default that cannot be expressed through the core API and CLI.

### 9.3 Configuration parity

CLI flags and TUI forms produce the same versioned configuration document. Product, optional named profile, feature bundle, or release selections supplied through more than one input must agree; a conflict blocks planning instead of silently choosing precedence. Omitted values retain supported installation settings where applicable and otherwise use the product release defaults. The schema exposes only contract-declared configuration points; explicit defaults do not imply that every internal chart or controller setting is a public override.

The resolved configuration is included in the plan with secrets represented only by references. Once saved, the plan is the authoritative input to `apply`, which uses its recorded actions.

## 10. Core subsystems

### 10.1 Release loader

- Resolves a product version, release channel, or security advisory to one immutable product-release digest, and authenticates the signed payload snapshot that lists it ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)).
- Matches the requested platform and accelerator set to one approved scope in the product entry's qualification attachment, including its runtime offers.
- Verifies signatures, provenance, the snapshot-to-product-to-attachment relationships, qualification evidence, and artifact digests.
- Accepts the connected release source or pinned local snapshot, product, and qualification files while preserving the same resolved identity.
- Supports disconnected resolution through mirrored snapshots, product releases, qualification attachments, and their artifacts.

### 10.2 Discovery and inventory

- Detects Kubernetes version, APIs, architecture, security policy, and optional capabilities.
- Inventories OLM objects, Helm releases, controllers, CRDs, stored versions, custom resources, webhooks, owner references, finalizers, managed fields, persistent data, and user changes.
- Reconstructs current state from the cluster rather than trusting a previous local invocation.

### 10.3 Compatibility resolver

- Selects a supported component graph.
- Validates dependencies, conflicts, Kubernetes range, architecture, accelerator, capabilities, and support level.
- Validates bring-your-own shared services against conformance requirements.
- Calculates the smallest qualified change closure for an incremental release: directly changed components, transitively required dependencies, shared contracts, and lifecycle artifacts.
- Rejects an independently published component version unless the signed product release permits it and a qualification scope covers the resulting complete graph. A compatible optional runtime within an approved feature's scope is the narrow exception qualified through a payload refresh ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)).

### 10.4 Plan engine

- Produces a deterministic ordered plan before mutation.
- Explains each step, privileges, affected resources, preconditions, postconditions, reversibility, and rollback action.
- Calculates changes from current inventory to target release and configuration.
- Classifies every selected component as directly changed, transitively changed, or unchanged. Unchanged components receive no apply, restart, migration, or Helm revision unless their contract declares a required action in the qualified closure.
- Records cluster identity, source and target releases, deployer, artifacts, normalized inputs, relevant live state, required mutation-lock scopes, proposed actions, and verification criteria in a versioned plan artifact.
- Rejects an executable saved plan when the target, ownership, permissions, artifacts, or relevant state changed after review.
- Canonically encodes the executable plan payload and assigns a cryptographic digest over that payload, excluding the digest and approval envelope themselves; the digest changes with any executable input or action.
- Requires approval to reference that exact digest; non-interactive execution must supply an expected digest or a signed policy or CI attestation bound to it.

### 10.5 Lifecycle and migration engine

- Runs version-pair-specific install, upgrade, adoption, conversion, and removal steps.
- Persists checkpoints outside the installer process.
- Resumes safely and verifies postconditions before advancing.
- Enforces a single writer for each managed field and resource.

### 10.6 Executors

The plan assigns one deployer-specific authority to every resource and field before mutation.

The direct executor acquires all required Leases and fencing epochs, applies CRDs and lifecycle stages through the Kubernetes API, and uses the Helm action client in dependency order to create or update one native Helm release for each independently targetable chart deployment. Prerequisite checks complete before dependents start, and independent releases may proceed in parallel ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)). The executor uses stable Server-Side Apply field managers and compare-and-swap journal and installation-record writes. It records the release name, namespace, revision, storage identity, chart OCI manifest digest, values digest, and standard Helm ownership metadata in the installation record. Helm owns chart-rendered steady-state fields; explicit installer field managers own only CRD lifecycle, migration, integration-binding, journal, and other plan stages named by the contract. Adoption verifies or transfers release metadata and managed fields before Helm can prune or replace an existing object.

The GitOps renderer emits immutable, digest-pinned chart sources, values, and lifecycle stages with machine-readable promotion gates. In the Phase 1 Argo CD path, every independently targetable managed-unit or provider deployment has its own Application or ApplicationSet child with an independent sync, health, history, tracking, and prune boundary; a source inside a multi-source Application is not sufficient. The customer GitOps controller renders and owns steady-state chart resources; the design does not fabricate a native Helm release when the controller does not create one. The installation record stores that application identity and tracking/prune scope, source revision, chart and values digests, and observed sync identity instead of a Helm revision. Digest-pinned stage Jobs own only explicit finite lifecycle or operational fields and must not own fields continuously reconciled from Git.

Both modes resolve the same qualified target resources and product state, but their deployer metadata and field managers intentionally differ. A direct operation against GitOps-owned resources blocks before mutation. Changing deployers is a separately qualified adoption operation that transfers desired-state declarations, ownership metadata, pruning rules, and recovery responsibility. Resource disappearance from a newer chart is an explicit planned delete, retain, or orphan action; neither Helm nor GitOps pruning decides it implicitly.

Git contains only inert requests for finite stages. The [run initializer](../cli/cli-automation-and-recovery.md#gitops-run-initialization) verifies the approved run and creates its journal under the required Leases before the first workload sync. For runs with privileged stages, the authorizer initializes the journal using its pre-existing customer-owned identity. A stage Job may advance an existing journal only. An absent journal outside a verified new run blocks execution.

Each request binds the cluster identity, run, plan and stage digests, unique nonce, expiry, hard grant deadline, cleanup owner, exact service account and approved RBAC and Job manifests. The authorizer verifies journal eligibility, current Lease epochs, cluster identity and approval. Use `SelfSubjectAccessReview` for each required action. The Job rechecks authorization before mutation and uses an audience-bound, expiring projected token.

The [grant creation and cleanup contract](../cli/cli-automation-and-recovery.md#grant-creation-and-cleanup) requires a qualified backend that enforces the active epoch and deadline atomically with each creation. Before activation an independent cleanup owner must durably accept responsibility. Closing consumes the nonce and advances the epoch. Cleanup accounts for all pending creates and verifies absence before recording `terminal`, even if the submitting process or Job disappears. Environments without these guarantees may execute only stages requiring no additional mutation privilege. Replaying Git can recreate only an inert request.

### 10.7 Health and support engine

- Aggregates component health, dependencies, endpoints, migrations, CRD storage state, webhook availability, ownership conflicts, and release alignment.
- Produces stable reason codes, remediation, and redacted support bundles.

## 11. Authoritative artifacts

### 11.1 Product release

<a id="111-parent-product-release"></a>

The product release is the source of truth for the common meaning of a product version. It is immutable, content-addressed, signed, and distributed through OCI. Its digest is the product version's common assembly identity ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)).

It contains:

- Unique product version, release channel, and schema version. A published product version is never repointed to a different product release.
- Per-unit scope, cardinality, lifecycle owner, sharing policy, instance identity rules, and coexistence constraints for cluster-scoped APIs and shared dependencies.
- Customer-facing feature bundles with required, default, or optional selection, one-time-selection or named-instance policy, direct component and dependency mappings, and any optional fully expanded product profiles. Profiles are used only when one release needs several named compositions and cannot admit artifacts outside the component compatibility envelope.
- Exact per-instance version alternatives, coexistence constraints, peer non-mutation requirements, and supported transitions for bundles that permit named instances.
- For each component, one default version and digest for new installations plus an exact qualified set containing that default and any permitted alternatives.
- Per-component support and test level, dependencies, conflicts, compatibility constraints, security minimums, and denied versions.
- Release reason and advisory identifiers, including installer-managed Technology Preview refreshes and security fixes where applicable.
- Exact qualified distribution families and versions, including OpenShift versions where applicable; supported deployer versions; required platform adapters and APIs; and the Kubernetes ranges within those distribution envelopes. Capability discovery may narrow or reject a qualified lane but may not broaden support to an unlisted distribution.
- Qualified platform and accelerator scopes and their qualification policies, without executable digests, which the qualification attachments pin.
- Feature gates and support levels.
- Supported source releases and migration identifiers.
- A recovery contract for every supported source-to-target transition, including the recovery class, rollback boundary, retained source artifacts, compatibility requirements, backup and restore requirements, and recovery procedure.
- Product-foundation and customer-owned integration contracts.
- Health checks, support collectors, and conformance references.

An illustrative component entry is:

```yaml
productVersion: 3.8.0
components:
  tracking-service:
    lifecycleUnits:
      - id: tracking-server
        scope: Namespace
        cardinality: Multiple
    default:
      version: 1.5.1
      componentReleaseDigest: sha256:1515151515151515151515151515151515151515151515151515151515151515
    qualified:
      - version: 1.4.3
        componentReleaseDigest: sha256:2143214321432143214321432143214321432143214321432143214321432143
      - version: 1.5.0
        componentReleaseDigest: sha256:2150215021502150215021502150215021502150215021502150215021502150
      - version: 1.5.1
        componentReleaseDigest: sha256:1515151515151515151515151515151515151515151515151515151515151515
    constraints:
      platformAPI: v3
      minimumSecureVersion: 1.4.3
```

This intentionally generic tracking component illustrates qualification metadata, not the current or target MLflow resource model; that requires a separate component deep dive. The schema may encode ranges for dependency solving, but only the exact version-and-component-release-digest entries are eligible for supported resolution. A component release digest identifies immutable contract metadata, build inputs, and declared platform output slots; it does not duplicate executable output identity. The qualification attachment's executable inventory pins every exact executable OCI manifest digest for the qualified target. The real schema uses complete digests and machine-readable support and test metadata. A qualification may select only outputs whose provenance binds them to a component release allowed by the product; it may not broaden compatibility or change the common manager graph.

### 11.2 Payload snapshot and runtime offers

<a id="112-variant-manifest"></a>

A signed, immutable payload snapshot is the distribution's discovery entry point ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)). Each entry identifies one product release by name, version, and digest-pinned reference, lists its qualified platforms, binds one qualification attachment by digest, and names the exact active runtime offers. Each offer selects one component release for one feature and a nonempty subset of the entry's platforms. Several product versions can coexist in one snapshot, and each offered component version is packaged once even when several products offer it.

A new snapshot changes availability; it never changes a published product release. Retiring an offer closes new selections of that exact name and version while installed support, update and pre-commit recovery paths continue under their qualified decisions.

### 11.3 Qualification attachment

<a id="113-variant-promotion-record"></a>

Each product entry binds one immutable qualification attachment by manifest digest. The attachment lists the independently approved scopes: the platform and accelerator requirements, applicable runtime names, exact executable inventories for charts, images, controllers, CRDs, migration, verification, and support artifacts, controlled values, required APIs and driver capabilities, supported source and target digests, retention, recovery and permitted transitions, each bound to a stable decision digest. Partial approvals never combine: a mixed installation requires one approved scope covering it. The release loader verifies the attachment and its decisions before planning; installation records retain the snapshot, product, attachment, and applicable decision digests for reproduction.

### 11.4 Component contract

Every component release includes versioned machine-readable contract metadata declaring:

- Identity, version, immutable build-input identity, declared platform output slots, component maturity, accountable engineering owner, build and release-publishing authority, authorized signer namespace, and security-advisory owner. Product support eligibility and support level remain decisions of each consuming product release and qualification scope.
- Whether it is chart-only or includes a runtime controller.
- Required and optional dependencies and capabilities.
- Owned APIs, CRDs, fields, namespaces, webhooks, and cluster resources.
- For every CRD, its desired-state and status consumers, compatibility or retention obligation, and why a built-in API, service API, or finite configuration artifact is insufficient. Wrapper APIs without a qualified consumer are translated or retired rather than carried forward by default.
- For every runtime controller, its desired-state API, runtime invariant, watched restart, drift, dependency, or failure case, exact resource and field writes, and why Kubernetes built-ins, customer GitOps, or finite lifecycle stages cannot maintain that invariant.
- User-owned and retained resources.
- Product configuration, customer-owned integration contracts, and conditions produced.
- Install, upgrade, rollback, adoption, and uninstall behavior.
- Backup, restore, and irreversible migration behavior.
- Health checks, endpoints, diagnostics, and support collectors.
- RBAC and exceptional privileges.
- Runtime service accounts; required SCC and Pod Security Admission posture; arbitrary namespace-assigned UID/GID compatibility; capabilities, seccomp, privilege-escalation, and writable-path requirements; and the smallest separately owned exception when the restricted path cannot work.
- Volume types, writable ownership, `fsGroup` and SELinux behavior, StorageClass, access-mode and topology constraints, snapshots or backup requirements, and data checks for restart, upgrade, and recovery.
- Build-input identity and platform output slots for images, charts, and other executable artifacts; exact executable OCI manifest digests are pinned by the qualification attachment's executable inventory.
- For every independently targetable managed unit, a deployment profile naming its component output slot, installer-controlled values and post-rendering, deployer naming and namespace rules, rendered resource and field ownership, shared-resource exclusions, and hook or finite-stage effects and reversal.

### 11.5 Saved plan

A saved plan is a versioned, reviewable proposal. It records the operation, direct or GitOps deployer, product and installation identity, selected feature bundles or named bundle instances, each targeted instance's installation-ID/bundle-ID/instance-name selector, retained peers, managed-unit identities, scopes and sharing policies, resolved namespaces when applicable, kubeconfig context and cluster identity, source and target releases, pinned artifacts, pinned trust-policy digest and version, install-time trust verdict, normalized configuration, current owners, customer-owned integration bindings, required mutation-lock scopes, proposed resource actions, peer non-mutation checks, verification criteria, recovery class and boundary, and its canonical digest.

A source installation that decomposes into several target products uses one aggregate transition plan. It pins the source identity and every target product release and installation identity, maps every source responsibility, acquires all target and shared-provider scopes, defines aggregate verification and rollback, and has one source-installation commit point. Individual target records remain pending under the aggregate run until commit; no target can independently close the source rollback window.

For migration it also records resources to preserve, ownership handoff, checkpoints, workload evidence requirements, and rollback prerequisites. Secret values are excluded.

Execution is bound to the canonical plan digest. A guided confirmation or a direct invocation with `--yes` authorizes the plan resolved for that invocation. In a separated saved-plan workflow, the approval record supplies the expected digest or a trusted signature or attestation over it. The plan's embedded digest detects accidental corruption; the independent approval binding prevents a replaced or edited plan from inheriting an earlier review.

Review the saved, redacted JSON locally. `rhai apply` validates the plan envelope, canonical digest, and approval binding. For a direct plan, it acquires the required Leases and fencing epochs, rechecks live preconditions, and executes the plan. For GitOps, it generates stages without connecting to the cluster. A tampered plan produces no stages or cluster writes; stage Jobs reject stale or conflicting plans before mutation.

### 11.6 Installation record and migration journal

The cluster contains four kinds of versioned state. A product installation record uses its designated management namespace and inventories both cluster-scoped units and namespace-scoped unit instances.

Installation IDs are unique across products and management namespaces on the canonical cluster. All products use the same installation Lease for a given ID. Before a fresh install, check committed records and pending reservations across products. Recheck under that Lease and reserve the ID in the run journal before deploying resources. A competing reservation, incomplete discovery or conflicting record blocks creation. Only the owning run may resume its reservation. Commit transfers the reservation to the installation record and verified cancellation or rollback releases an unused reservation.

- One installation-record ConfigMap per installation containing the last committed state, including the trust-policy digest, version, and install-time verification verdict used to admit its artifacts.
- One shared-provider record per installer-managed cluster provider, keyed independently of any consuming product installation and containing its stable identity; immutable component-release digest from which engineering, publishing, signing, and advisory authority are verified; cluster lifecycle manager; exact executable manifest digests; trust-policy digest, version, and install-time verification verdict; deployer identity; provider Lease and active run; deletion policy; recorded plus discovered consumer installation identities; and each consumer's product, payload, and qualification identity from which product support eligibility is derived. Customer-owned providers remain external and are referenced rather than adopted into this record.
- One run-journal ConfigMap per operation containing the plan digest, approval mode, monotonic step sequence, checkpoints, postconditions, and current execution state. A cross-product migration journal also identifies every pending target record and the aggregate source commit decision. [Approval record](../cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation)
- One `coordination.k8s.io/v1` Lease per installation or shared-dependency scope, providing exclusive mutation rights.

The plan identifies every installation and shared-dependency Lease required by the operation. The core acquires them in deterministic name order before mutation and releases all acquired Leases if any scope is unavailable. Acquiring a Lease uses compare-and-swap semantics to update its holder and increment a fencing epoch stored on that Lease. The holder identity, run identifier, epoch, acquisition time, renewal time, and expiry are recorded in the Lease and journal. The holder renews each Lease while a stage runs; loss of renewal or an epoch mismatch stops the shared core before its next Kubernetes mutation. Every mutation stage and journal update verifies all required Leases and epochs first. Updates to the installation record and journal use Kubernetes `resourceVersion` preconditions; a conflicting update stops the operation instead of being overwritten.

A replacement process may take an expired Lease only after inventorying live state and reconciling it with the last durable journal step. A stale process whose Lease or epoch no longer matches must stop before another mutation. Runtime component controllers cannot update installer Leases or journals.

An operation that changes an installer-managed provider acquires its provider Lease and every affected consumer-installation Lease. Removing a product installation does not silently remove or orphan a provider it originally provisioned. Provider desired state uses an independent Helm release or independently reconcilable GitOps application that outlives any consumer, or it is transferred atomically before the consumer application is removed. The plan either retains the stable provider lifecycle manager, performs an explicit qualified ownership handoff and updates the provider plus every consumer record before commit, or blocks. Provider upgrade and final removal likewise validate every recorded and discovered consumer; an unmanaged or stale consumer blocks destructive action until ownership is resolved. Every installed consumer product release must already qualify the provider's exact target component-release digest and complete qualification-pinned executable manifest-digest set, or one aggregate cross-product plan coordinates compatible product z-streams and the provider change. The aggregate path uses the same decision and commit epoch for the provider record and every consumer installation record; none may expose the target support state independently.

For an aggregate migration or provider change, the provider record and product installation records are written as pending with the same transition ID and cannot be reported as independently committed support state. The aggregate transition record contains one decision (`pending`, `committed`, or `rolled_back`), a monotonic commit epoch, the exact provider and consumer target-record identities and digests, and finalization progress. While holding every source, target, consumer, and provider Lease, commit rechecks fresh aggregate evidence and uses compare-and-swap to advance that one decision from `pending` to `committed`; this atomic decision closes the shared rollback window. It then idempotently finalizes the provider record and every target installation record with the same transition ID and commit epoch. During partial fan-out, status reports `committed · finalizing_records`, derives the committed provider and consumer graph from the aggregate record, and blocks new lifecycle operations and source cleanup. A replacement runner resumes finalization. Cleanup begins only after every record verifies the epoch. If the aggregate decision remains `pending`, rollback may instead advance it to `rolled_back`, restore every source declaration and manager, and remove or tombstone every pending target. Once `committed`, rollback cannot reopen.

It records:

- Product version, release channel, applicable advisory identifiers, product-release digest, payload-snapshot digest, qualification-attachment digest, and the applicable approved-scope or decision digest.
- Product identifier, installation identity, and canonical cluster identity; selected feature bundles or named bundle instances; and each managed unit's identity, scope, cardinality, sharing policy, lifecycle owner, instance name, and namespace when applicable.
- Per-instance selected component versions, support levels, configuration checksums, and artifact digests.
- Trust-policy digest and version plus the install-time artifact-verification verdict.
- Customer-owned provider identities and the product-side bindings managed by this installation.
- Installation mode and GitOps ownership.
- Current and last completed plan identifiers and canonical digests.
- Operation checkpoint, recovery class, rollback boundary, and commit-point state. Migration uses `prepared`, `adopted`, `verified`, `committed`, and `rolled_back`; an in-place upgrade uses `prepared`, `applied`, `verified`, `committed`, and `rolled_back`.
- Stable field-manager identities and ownership-transfer metadata.
- Declared configuration overrides, their validation classification, and resulting support status.

Discovery reconciles this state with observed cluster resources before every mutation. Direct-mode current state is read from native Helm release records — normally the release Secrets — while GitOps-mode current state is read from the recorded independently reconcilable application identity, source revision, and observed sync identity; both use live workloads and resources for health. The journal does not duplicate reconstructible current status and never copies Helm release payloads, which may contain credentials ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)). Every resume, rollback, and commit reconciles those fresh observations with the last durable journal step before mutation. The journal stores bounded structured state rather than unbounded command logs. It is operational state rather than an audit archive; completed runs are exported or compacted according to the retention policy without changing the last committed installation record.

### 11.7 CRD lifecycle artifacts

CRDs are versioned product APIs, not ordinary chart templates. A component owning CRDs publishes a separate lifecycle artifact containing schemas, conversion requirements, storage-version migration, and compatibility metadata.

The core applies CRD changes as explicit plan stages. It does not depend on Helm's `crds/` upgrade behavior.

### 11.8 OCI relationships and disconnected preservation

The release schema assigns versioned OCI media types to product releases, payload snapshots, qualification attachments, component releases, CRD lifecycle artifacts, migration artifacts, verification bundles, and support collectors. Simple searchable attributes such as product ID, version, platform scope, and schema version use OCI annotations; executable policy and evidence never live only in mutable tags or annotations.

Every installable relationship is digest-bound and acyclic. A payload snapshot references exact product-release digests and their qualification attachments; it never embeds a product. A qualification attachment binds the approved scopes, exact executable inventories, and permitted transitions to stable decision digests. Plans and installation records pin the resulting snapshot, product, attachment, and applicable decision digests. Signatures, provenance, SBOMs, qualification results, and certification evidence are OCI referrers using their standard media types when supported. The release metadata also records each required attachment's artifact type and digest so discovery does not depend exclusively on a registry preserving the Referrers API. A deterministic tag fallback may locate an attachment, but verification must resolve the expected subject and attachment digests before use.

Mirror inventory walks this complete subject-and-attachment closure, copies every object by digest, preserves subject relationships and media types, and records the mirror mapping without changing verified identity. Disconnected preflight fails before mutation when a required release object, executable artifact, recovery artifact, signature, provenance statement, SBOM, or qualification attachment is absent or bound to another digest. The exact media-type registry is versioned with the release schemas and tested against both Referrers-capable and fallback-only registries.

### 11.9 Artifact trust policy

The product release publishes a versioned installer trust-policy artifact through a separately authenticated distribution path. It maps each artifact class and product or component namespace to authorized signing identities and trust roots. The policy also carries validity intervals, replacement roots for planned rotation, revoked identities and keys, and the minimum accepted provenance predicate. A signature from a valid but wrong-scope signer is untrusted.

Connected and disconnected planning load the same pinned policy and verify its distribution identity before resolving release content. A mirror copies the policy and required verification material without converting trust to the mirror's transport identity. Reject artifacts with unknown, revoked, expired, wrong-scope, digest-mismatched or policy-incompatible signers before mirroring or using them in a plan or mutation. Rotation requires an overlap policy signed by an already trusted root. Emergency revocation is distributed and versioned independently of product content so a previously mirrored artifact can be blocked. Build-pipeline key custody and signing mechanics are downstream productization concerns, but installer-side authorization, rotation, revocation, and offline behavior are Phase 1 decisions.

Plans and committed records preserve the trust-policy digest, version and verdict used at installation. Status and support collection report the current verdict separately. A failed current verdict blocks ordinary lifecycle changes. Identify the affected digests and the applicable [recovery procedure](#trusted-remediation).

#### Trusted remediation

After revocation, the installed record may supply historical inventory only. A separately reviewed remediation plan may replace or retire the affected artifacts if the current authenticated policy explicitly permits that transition. Bind the approval to the cluster, installation, rejected digests, current policy digest, exact replacement graph and recovery boundary. Reverify the policy and every executable input before execution in both connected and mirrored environments.

Only currently trusted tools, charts, Jobs and recovery artifacts may run. The transition must prevent reconciliation from replaying rejected content, including hooks and automatic rollback. Require a qualified recovery path using trusted artifacts and verify the complete resulting graph before restoring normal operations. Preserve both verdicts and the remediation result. If these conditions cannot be met, keep mutation blocked and direct the administrator to the supported external recovery procedure.

## 12. Packaging and component model

Each product uses independent Helm charts assembled by its product release and qualified payload snapshot:

- A product-foundation chart may provide the smallest resources required by that product; no common RHAI runtime core is required.
- Product-owned service charts are included only when that product intentionally owns their lifecycle.
- Component charts install workloads and any component-owned runtime controllers.
- Adapter charts create product-side bindings to customer-owned providers without adopting those providers.
- Every installed chart carries a strict `values.schema.json` generated from or checked against its component contract. Unknown values fail rendering, and security, lifecycle, ownership, and recovery controls that customers may not override are omitted from the public values surface.

The resolver maps customer intent to qualified component releases and dependencies under the [product composition rules](feature-bundles-and-product-composition.md#12-resolution-and-planning). [ADR 0003](../adr/0003-helm-orchestration-and-journal.md) describes how the executor orders those deployments as Helm releases or GitOps applications. See the [implementation guide](../feature-bundle-implementation-guide.md) for the work required to add a bundle.

One portable controller codebase and one primary chart per component are the default. A separate chart or controller requires a documented semantic, security, ownership, certification, or release-lifecycle boundary.

## 13. Product composition and customer-owned integrations

No permanently running RHAI platform core is required. Finite installer state and product-scoped resources cover:

- Product composition identity and release inventory, including every managed unit's scope and instance identity.
- Product namespaces, labels, network policy, and support metadata.
- Product configuration and integration contracts.
- Product-specific health and diagnostic registration.

Gateway, ingress, authentication, monitoring, certificate issuance, queueing, service mesh, storage, and other infrastructure capabilities are customer-owned by default. Each has a versioned consumer contract, provider discovery and conformance, a single lifecycle owner, and required health information. A product-supplied implementation is an explicit product choice, not a platform default.

An installation must not pull images, controllers, permissions, or shared services belonging only to another product.

## 14. Direct and GitOps modes

Both modes share release resolution, discovery, validation, planning, health, and installation state.

### 14.1 Direct mode

Guided execution reviews and confirms a plan in one session. Automation can authorize the resolved plan with `--yes`, or save it and use `rhai apply` for separate review. The core acquires all required Leases and fencing epochs, rechecks live state, manages chart resources as native Helm releases, applies each finite lifecycle stage, waits for its postconditions, records the checkpoint, and advances. The current user identity supplies install privilege; no installer credential is retained.

### 14.2 GitOps mode

`rhai apply` turns an approved GitOps plan into immutable, digest-pinned chart sources, values, and inert stage requests for Git or OCI. Git contains the steady-state chart declarations, desired run identifier, plan digest, and currently approved finite-stage request, but no effective stage grant or privileged Job. Each independently targetable deployment has one independently reconcilable Application or ApplicationSet child in the Phase 1 Argo CD path, with its tracking and prune scope recorded in the installation record. The GitOps system owns and continuously reconciles chart-rendered fields. After a separate one-use authorization outside Git desired state, the stage Job becomes the finite checkpoint writer, holds the required Leases while mutating only its declared lifecycle fields, verifies postconditions, records its result and exits. The independent cleanup owner removes the grant.

Advancing or committing is a reviewed Git change that requires passing prerequisite journal results. Rollback is also a reviewed stage change and may start from an eligible failed or interrupted checkpoint after checking its recovery prerequisites. Both actions are bound to the same run and plan digest. The CLI, TUI, CI, or an agent may prepare and review those changes, but none must remain running while the GitOps controller and stage Job converge.

Leases, fencing epochs, and observed run-journal fields are operational state, not Git desired state. The rendered GitOps application must exclude them from pruning and drift overwrite while permitting [journal initialization](../cli/cli-automation-and-recovery.md#gitops-run-initialization) and subsequent checkpoint updates by authorized stage Jobs.

Imperative work is represented as explicit, signed, idempotent Jobs or component migration commands with durable results. It is not hidden in opaque Helm hooks.

Both modes must converge on the same qualified product graph, customer behavior, release identities, and support status. Installation records preserve the deployer-specific native Helm release or independently reconcilable GitOps application identity, and tests verify that each resource and field has one authority rather than requiring the two modes to use identical managers.

<a id="15-fresh-installation-and-upgrade"></a>

## 15. Fresh installation, upgrade, and removal

### 15.1 Fresh installation

1. Resolve and verify the target payload snapshot, product release, qualification attachment, and the applicable approved scope.
2. Discover the qualified distribution and version, APIs, architecture, security constraints, storage behavior, and capabilities.
3. Resolve components, customer-owned integrations, and any explicitly product-owned providers.
4. Validate support, configuration, exact RBAC by scope, runtime service accounts, SCC or Pod Security admission, arbitrary-UID and volume ownership, StorageClass and topology, networking, certificates, images, backup requirements, and capacity.
5. Present and approve a deterministic plan.
6. Under the installation Lease, reserve the cluster-wide installation ID in the approved run journal and validate or wire required customer-owned capabilities.
7. Apply CRDs and verify webhook prerequisites.
8. Install component charts and controllers in dependency order.
9. Wait for contract-defined health and endpoints.
10. Write the completed installation record and auditable summary.

No mutation occurs before resolution and preflight succeed.

### 15.2 Upgrade

1. Reconcile observed state with the installation record.
2. Resolve a supported source-to-target path and its recovery contract.
3. Calculate and display the directly changed, transitively changed, and unchanged components.
4. Retain the pinned source controllers and artifacts and, where required, back up irreconstructible data and verify restore prerequisites.
5. Apply backward-compatible CRD and webhook prerequisites in the qualified change closure.
6. Run bounded, resumable data and storage-version migrations required by that closure.
7. Upgrade changed controllers and workloads in dependency order without applying or restarting unrelated components.
8. Maintain source-and-target compatibility while the rollback window is open.
9. Delay irreversible writes until the documented commit point.
10. Verify the changed closure, its dependents, product health, workloads, endpoints, conditions, and support status.
11. Commit after verification passes, or stop at `verified` for an explicit decision when the approved plan requests a pause.
12. On commit, update the product release and resolved component inventory in the installation record and remove obsolete artifacts.

### 15.3 Disablement and removal

Disabling a bundle, removing one named instance, removing an unused installer-managed provider, and uninstalling a product are explicit core requests and planned lifecycle operations produced by the same resolver; omission from a chart or Git repository is not authorization to delete it. The CLI, TUI, and automation API expose distinct product, bundle-instance, and provider selectors rather than overloading absence as intent.

1. Resolve the exact target scope and recovery class, then acquire its installation, managed-unit, shared-provider, and consumer Leases.
2. Recalculate managed and discovered consumers across product and provider records. Unknown ownership or unmanaged consumption blocks provider, CRD, webhook, or shared-resource deletion.
3. Classify every resource and field as `delete`, `retain`, `orphan-to-customer`, or `transfer-owner`. Customer data, PVCs, custom resources, and CRDs are retained by default unless the reviewed contract explicitly authorizes deletion and proves no remaining instances or stored versions depend on them.
4. Plan finalizer handling, owner-reference changes, writer shutdown, endpoint consequences, and any export or backup before destructive action. A failed installation uses the same classification rather than an unconditional cleanup.
5. In direct mode, first update and verify the native Helm release so every retained, orphaned, or transferred object in its stored manifest carries `helm.sh/resource-policy: keep`; detach unsafe garbage-collection owner references and prepare target adoption before uninstall. Helm uninstall may then delete only the unmarked set. After the source release is gone, a transfer stage adopts the kept object into its target release and field manager, or an orphan stage removes stale Helm ownership metadata; retained objects keep an explicit recorded owner and policy. CRDs and data remain under their separate default-retain rules. In GitOps mode, move retained or transferred objects to an independently reconcilable application, or apply an explicit orphan/prune exclusion, and verify its sync and tracking scope before deleting the consumer declaration; pruning cannot decide policy implicitly.
6. Retain or transfer shared providers while consumers remain. Remove a provider only after its own plan proves zero managed and discovered consumers.
7. Verify retained data and external providers, record the final support and recovery state, and replace the installation record with a bounded tombstone containing the former release identities, retained resources, ownership transfers, evidence, and applicable recovery procedure.

Pre-commit recovery restores the source declarations and manager when the operation is `in_place`. Irreversible deletion occurs only after the plan's declared commit boundary or under an explicitly approved `forward_only` contract.

## 16. Rollback and recovery

Rollback is defined by the source-to-target recovery contract and each plan stage, not as a blanket `helm rollback` promise. Every supported transition declares one of these recovery classes:

- `in_place`: the previous manager or release can resume against the current cluster state without restoring application data.
- `restore`: recovery requires a tested backup restore. The plan states the recovery point objective, recovery time objective, data that may be lost, and exact restore procedure.
- `forward_only`: rollback is unsafe after a declared irreversible boundary. The plan identifies that boundary and the tested forward-recovery procedure.

The plan and both interfaces show the class, boundary, retained artifacts, compatibility requirements, and available recovery command before approval and throughout execution. A transition must not be described simply as “rollback supported” when its actual recovery class is `restore` or `forward_only`.

A supported direct OLM-to-installer migration must be `in_place` from `prepared` through `verified`: it restores the pinned OLM source as the manager, preserves customer data and stable endpoints, and proves source reconciliation before reporting `rolled_back`. For a qualified same-minor management conversion, [ADR 0005](../adr/0005-same-minor-olm-helm-conversion.md) adds a separately planned post-commit return. Preserve recovery content until that window closes. A path that cannot meet this condition is not offered as a direct reversible migration.

For a product release upgrade, `in_place` is the preferred class. The source and target must satisfy the declared compatibility window—normally target and immediately previous release—through verification. Source controllers and artifacts remain available, and the source stays the last committed release, until upgrade commit. A weaker `restore` or `forward_only` transition is permitted only when the release record declares it, qualification exercises it, and the administrator explicitly approves the data-loss or forward-recovery boundary.

Before the commit point of an `in_place` transition, the system must be able to stop new writers, restore previous ownership and compatible configuration, reverse pre-commit changes, and verify the previous control plane without restoring application data.

After the commit point, recovery may require data restoration or a tested forward migration. The interfaces must identify this boundary before approval and throughout execution.

Helm history is useful for chart-managed resources but is insufficient for databases, CRDs, deleted custom resources, external systems, and controller writes.

## 17. API, data, ownership, and deletion

- Add new API versions before removing old ones.
- Preserve round-trip fidelity or provide a conversion webhook.
- Verify conversion webhooks before a CRD depends on them.
- Migrate stored objects and verify `status.storedVersions` before removing an old version.
- Separate CRD rollout, stored-object conversion, and application-data migration.
- Use bounded batches and durable checkpoints.
- Classify resources as component-owned, platform-owned, shared, user-owned, or external.
- Use owner references only when garbage collection matches the intended lifecycle.
- Make finalizers idempotent, observable, bounded, and recoverable.
- Preserve customer data by default during uninstall.

## 18. Security

- Install privilege comes from the invoking user, customer-owned CI or stage authorizer, or a finite administrator action and exists only during a change. Git contains no effective stage grant. A durable customer-owned cleanup backend enforces a hard grant deadline independently of the submitting process or stage Job. Stage Roles, ClusterRoles, bindings, service accounts, and Jobs are absent at every terminal outcome, projected tokens have expired with their pods, and a completed stage digest and consumed authorization nonce cannot be replayed.
- The target contains no RHAI Operator, module operator, or replacement meta-operator. A surviving implementation must be narrowed and reclassified as a product-domain controller with no controller-installation, self-RBAC, or assembly authority.
- Each permitted runtime controller has its own service account, one product-domain responsibility, and least-privileged RBAC.
- One product composition's permissions are not a union of another product's permissions, and each runtime controller is limited to the units it owns.
- Privileged or host-level integrations are separate opt-in modules.
- Release records, charts, images, and migration artifacts are verified by signature and digest against the pinned artifact-class and signer-scope trust policy.
- Saved-plan approvals are bound to the canonical plan digest; edited or substituted plans cannot reuse an earlier approval.
- Plans disclose cluster-scoped changes and exceptional privileges before execution.
- Secrets are passed by reference and redacted from events, records, and bundles.
- Network contracts support default-deny policy.
- Customer-owned infrastructure remains under its existing lifecycle owner; product-side bindings do not grant the product permission to mutate the provider unless the reviewed plan names that mutation explicitly.

## 19. Portability

The default is one controller codebase, one custom API family where needed, and one primary chart per component.

Variation belongs in small values profiles, capability-gated templates, provider interfaces, adapter charts, and thin marketplace wrappers. A separate controller or chart is justified only when reconciliation semantics, security boundaries, lifecycle ownership, certification, or release cadence materially differ.

Portability testing covers behavior, upgrades, policy, storage, and traffic, not merely successful installation.

## 20. Disconnected operation

The core calculates the transitive artifact set for the chosen release, components, platform, architectures, accelerators, and migration path. It mirrors only that set, including the payload snapshot, selected product release, qualification attachment, signatures, charts, images, CRD artifacts, migration artifacts, and support collectors.

References are resolved through a recorded mirror mapping without changing the verified artifact identity. Preflight proves that all required digests are available before mutation.

## 21. Incremental releases

An OpenShift AI release is assembled rather than rebuilt monolithically. This process applies only to components managed by `rhai`; Developer Preview software remains outside product assembly.

1. A component pipeline builds, signs, scans, and tests its artifacts.
2. Contract tests validate the component independently.
3. Release assembly updates that component in a candidate product release and computes the transitive compatibility closure.
4. The product receives a new immutable version: a new z-stream for a security fix, or a new prerelease version for an installer-managed Technology Preview refresh.
5. The publisher refreshes the signed payload snapshot with the new product entry, its qualified platforms and its offers.
6. Product CI tests each candidate graph, affected upgrade and rollback paths, changed component workloads, and integration boundaries with unchanged dependents.
7. Unchanged versions and digests carry forward, and qualification proves that the installer neither applies nor restarts them.
8. Each platform scope receives its own signed qualification when its required lanes pass; other scopes may remain pending.
9. The immutable product release plus one qualified payload entry defines an installable selection.

This mechanism supports installer-managed Technology Preview refreshes and urgent security fixes without rebuilding or upgrading the entire product. The product release identifies the reason, channel, advisory, directly changed components, transitive closure, and unchanged inventory. Security fixes ship in z-stream releases. A security fix may use an accelerated qualification policy, but it does not bypass dependency resolution, artifact verification, recovery classification, or the required affected-path tests. An `early-access` channel, if retained as a release-channel name, contains only components integrated at Technology Preview or later; it never imports Developer Preview software into installer management.

A compatible optional runtime within an approved feature's scope is the narrow exception to step 4: the publisher qualifies it through a payload refresh against the unchanged product digest ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)). A runtime that needs a newer controller, shared API, provider change, or a new product pin still requires a product release.

Each product release defines a component compatibility envelope. The default exact version and digest are used for a new installation, while an existing qualified version may be retained during upgrade. Version ranges express compatibility constraints but do not admit untested future artifacts; support requires an exact version and digest on the release record's qualified allowlist. If a customer independently installs a qualified component artifact, the installer may validate and retain it, but it records the target product release only after the complete observed graph satisfies that release and passes verification.

Membership in each component's qualified set is necessary but not sufficient. The resolved graph must also satisfy cross-component constraints and the release's qualification policy; qualification does not imply that every Cartesian combination of listed component versions was tested. The release record links the default graph, each permitted alternative, and any dependent combinations to their test evidence and support level.

The supported unit remains an immutable product release, not an arbitrary set of component versions chosen at install time. A raw component artifact cannot enter supported state until a product release qualifies it. Expanding a component envelope requires a new product version and release record; qualifying a compatible optional runtime offer within an approved feature's scope is the narrow exception recorded by [ADR 0009](../adr/0009-product-composition-and-release-metadata.md). Neither path silently changes the meaning of an existing release. If a component change requires a shared API, CRD, service, or dependent component change, those artifacts join the closure and the plan explains why.

Independent builds do not permit unqualified combinations to be published. Product communication qualifies availability by platform and accelerator scope; an absent qualification means that product version is not yet available there.

## 22. Health, diagnosis, and support

The shared core provides one view per product composition containing:

- Installed and desired releases.
- Selected feature bundles and named bundle instances without a derived bundle scope.
- Component versions, digests, support levels, and health.
- Dependency and shared-service status.
- Active or failed plan stage and last checkpoint.
- CRD storage versions and webhook health.
- Finalizers and ownership conflicts.
- Endpoint and workload readiness.
- Capability alignment, drift, and overrides.

Reason codes and shared result envelopes are stable enough for automation, while readiness criteria remain product-specific. A cluster-wide `FeatureBundle` custom resource is not required. Support bundles are deterministic, redacted, scoped to the selected product and managed-unit instances, and contain the exact plan and release metadata needed for reproduction.

The same read-only status and diagnosis API can select a shared provider by stable provider ID without requiring the originating product to exist. An installer-managed result reports the immutable component-release identity from which engineering, publishing, signing, and advisory authority are verified; cluster lifecycle manager; native Helm or independently reconcilable GitOps deployer identity; exact executable digests; recorded and discovered consumers; each consumer's product, payload, and qualification identity; active lock and run; deletion policy; derived per-consumer support eligibility; health; and eligible action. A customer-owned result instead reports the external owner, provider kind and observed version, discovery and conformance evidence, consumer references, and eligible administrator action; installer component-release, deployer, Lease, run, deletion, and support-authority fields are explicitly inapplicable. Both results report the install-time trust-policy identity when recorded and a separately derived current trust verdict. Provider lifecycle plans use the installer-managed identity and remain product-qualified: an upgrade selects compatible consumer product z-streams or an aggregate transition, while removal requires zero managed and discovered consumers.

On OpenShift, every supported release includes digest-pinned product collector images that can be supplied to standard `oc adm must-gather`. The collector envelope reports product, installation, and managed-unit identity; exact release and artifact digests; install-time trust-policy identity and verdict; current trust-policy identity and re-verification verdict; lifecycle owner; failed stage and checkpoint; recovery class and boundary; and the eligible next action. On other Kubernetes distributions, `rhai support collect` invokes the same collector contract. Both paths collect by explicit allowlist, preserve references to customer-owned resources without copying their contents, and exclude Secrets, service-account tokens, kubeconfigs, credential-bearing logs, and secret values.

## 23. Verification strategy

The same harness tests core requests through the CLI and TUI adapters and tests direct and GitOps execution with active workloads and persisted data.

Required lanes include:

1. Fresh installation on supported Kubernetes versions and representative distributions.
2. Previous and oldest supported releases to the target.
3. OLM installation to the new model, with an independent customer-workload probe running continuously from before the first cluster mutation or source Git change through target preparation, fencing, handoff, target verification, commit and cleanup, and through a separate interrupted rollback run.
4. New-model release to new-model release.
5. Kubernetes-first and product-first upgrade order.
6. Interruption after every durable checkpoint.
7. Drifted resources and user configuration.
8. Old APIs and deprecated APIs disabled.
9. Restricted RBAC, Pod Security, quotas, and default-deny networking.
10. Disconnected, proxy, FIPS, certificate, architecture, and accelerator variants.
11. Bring-your-own shared services.
12. Backup, restore, rollback, and forward recovery.
13. Manager adoption and prevention of dual reconciliation.
14. Failure injection for APIs, webhooks, storage, nodes, and external systems.
15. CLI and TUI plan, default, approval, resume, and result parity.
16. Concurrent-operation rejection, Lease expiry, stale-writer fencing, and recovery by a replacement process.
17. Plan corruption, plan substitution, and approval-digest mismatch rejection before cluster writes.
18. GitOps stage interruption, duplicate Job execution, promotion gating, commit, and rollback without a continuously running client.
19. Incremental releases that change one component, include only required transitive changes, leave unrelated Helm revisions, workload templates, and managed fields unchanged, and cause no unrelated restarts.
20. Default and non-default exact component versions and constrained dependent combinations from a release's qualified envelope, including whole-product validation before the release is committed.
21. Installer-managed Technology Preview prereleases and security-advisory z-streams, including affected-path rollback and support-status reporting.
22. A base installation with independently installed Developer Preview software present, proving that status, diagnosis, support bundles, planning, and installation records remain scoped to managed components and that the base support verdict is unchanged; the external delivery gate admits one compatible fixture and rejects a conflicting CRD, webhook, or provider before mutation.
23. One feature bundle resolving to a shared cluster-scoped unit and multiple namespace-scoped instances, including different qualified versions where compatible, proving that the bundle has no derived scope; each deployment profile renders disjoint instance-owned resources and fields; shared objects are referenced rather than duplicated; and instance identity, status, upgrade, and removal remain isolated.
24. Provider reuse across at least two named bundle instances or namespace-scoped unit instances, including remaining-consumer retention and rejection before mutation when their cluster-scoped versions, CRDs, webhooks, fields, ownership, or configuration are incompatible.
25. Upgrade and pre-commit rollback of one of two isolated named instances, proving that its peer receives no chart revision, restart, data migration, or managed-field change and that the complete committed graph remains qualified by one product release.
26. A customer-owned Gateway API provider, proving discovery, conformance, approved product-side wiring, a real request and expected response through that binding, post-install provider rotation or restart while `rhai` is absent, and provider lifecycle isolation after product rollback or removal; incompatible or unauthorized providers produce zero writes.
27. Security inspection proving that no RHAI assembly controller or residual installer-wide credential remains after the operation.
28. Cross-product provider reuse followed by removal of the product that first provisioned it and a later provider upgrade or removal request from a surviving product, proving stable ownership, coherent consumer records, and safe blocking or handoff.
29. Explicit named-instance, complete-product, and unused-provider removal in direct and GitOps modes, including Helm stored-manifest `keep` handling before uninstall, post-uninstall adoption or ownership cleanup, independently reconcilable GitOps application transfer and prune exclusions, retained customer data and CRDs, shared-provider retention, finalizer handling, pre-commit recovery, and installation-record tombstones.
30. Connected and disconnected OCI resolution through both Referrers-capable and fallback-only registries, proving that mirror copy preserves every required subject, attachment, media type, signature, provenance statement, SBOM, qualification result, and recovery artifact by digest.
31. Deployer ownership and drift tests proving native Helm release semantics in direct mode; one independently reconcilable GitOps Application or ApplicationSet child, tracking scope, and prune boundary per targetable deployment in GitOps mode; stage-Job field isolation; blocked cross-deployer writes; targeted sync that does not reconcile a peer; and reconciliation after post-operation drift.
32. Verify one journal initialization under concurrent first submissions, denial on conflicting or missing history and no workload sync before initialization. Interrupt each grant creation and resume the worker after closure. Verify late creation is rejected and no grant survives. Exercise authorizer death while `active`, a hung or completed Job with no submitting process, and a crash after compare-and-swap to `closing` and before cleanup completes. Prove the independent cleanup owner enforces the hard grant deadline, resumes removal of every stage Role, ClusterRole, binding, service account, projected token, and Job, and reaches zero residual grants. Also prove one-use authorization and rejection of stale requests, nonces, or declarations. Require fresh digest-bound approval before recreation or resume. Revert and resync an old Git commit and prove it can recreate only an inert request, never an effective grant or Job. Include one namespace-only stage and one OpenShift CRD or cluster-RBAC stage.
33. Connected and mirrored trust-policy tests rejecting unknown, revoked, expired, wrong-scope, digest-mismatched, and policy-incompatible signers before planning or mutation, including planned root rotation and emergency revocation. Prove plans and committed records preserve the install-time policy digest, version, and verdict while status and support bundles report a separately derived current verdict and block ordinary mutation after revocation. Exercise a separately approved transition to trusted replacements, rejection of an untrusted recovery artifact and retention of both verdicts.
34. Standard OpenShift must-gather and portable support-bundle collection after injected failures, proving complete product and recovery identity plus negative disclosure checks for Secrets, tokens, kubeconfigs, credential-bearing logs, and referenced customer resources.
35. OpenShift admission under the default restricted SCC and equivalent Pod Security posture with the actual runtime service account, including arbitrary UID, seccomp, capability, and writable-path checks; any exceptional SCC is separately owned, reviewed, least-privileged, and absent when unused.
36. Real persistent-volume write, restart, upgrade, and rollback with the qualified StorageClass, access mode, topology, `fsGroup`, SELinux, snapshot, and backup contract.
37. Every declared OpenShift and xKS distribution/version lane plus a negative portability lane proving Route, SCC, OLM, and other OpenShift-only resources never render on xKS.
38. The exact qualified ingress path on OpenShift and xKS, including a regular-user request after install, provider and certificate rotation, upgrade, and rollback; tests cover field ownership, ReferenceGrant policy where applicable, TLS and CA ownership, DNS responsibility, and endpoint stability.
39. One artifact's OCI manifest digest traced without substitution through component build provenance, payload and qualification publication, direct and GitOps installation records, and disconnected mirroring; rebuilding or repacking after qualification is rejected.
40. Two products sharing one installer-managed provider through direct/direct, GitOps/GitOps, and mixed deployers: remove the first consumer application without losing provider reconciliation or discoverability, publish a provider-only security fix through both product z-streams, qualify platforms and offers independently, mirror recovery artifacts, and upgrade or remove safely from the surviving context without changing artifact or support authority during lifecycle handoff. Exercise an aggregate provider-plus-consumer change with failure before commit, immediately after the atomic decision, and during partial record finalization; prove rollback is available only before commit and no record exposes a mixed support state.
41. Race two products requesting one installation ID in different namespaces. Only one can reserve it. Verify consistent target selection across status, diagnosis, upgrade, removal and support collection. Exercise two instances of the same bundle addressed by installation ID, bundle ID, and instance name. Verify that an ambiguous selector blocks before mutation. Status and JSON emit a copyable exact selector and deployer identity. Targeted direct apply or GitOps sync, rollback, and removal leave peer identity, application history, prune scope, and fields unchanged.
42. Plan on cluster A, then prove direct apply, GitOps sync, resume, commit, and rollback all reject cluster B before Lease acquisition or any write on both OpenShift and a qualified xKS distribution, using the recorded canonical identity provider rather than context name or API URL.
43. Exercise [per-writer recovery](modular-operator-component-migration.md#17-rollback-and-commit-point) from `prepared` and mixed writer states. Inject runner loss on both sides of the source fence, during ownership transfer and during restoration. Prove restoration precedes source writes, stale transitions fail and every continuous duty stays within its declared pause bound without dual writers.
44. Runner death after an aggregate migration or provider-plus-consumer transition decision commits and before the provider record or any consumer installation record finalizes, proving the monotonic commit epoch cannot reopen rollback, status reports `finalizing_records`, new lifecycle work and source cleanup remain blocked, and a replacement runner idempotently completes every record.

## 24. Delivery sequence

### Phase 1: isolated working variant

1. Finalize feature-bundle instantiation, managed-unit scope, cardinality and sharing, product-release, payload-snapshot, qualification-attachment, component-contract, integration-contract, and installation-record schemas.
2. Implement the shared core and its structured API and event model.
3. Implement the CLI and automated contract tests.
4. Implement the TUI over the same API and events.
5. Package the feature bundles selected by the pilot as charts, contracts, and CRD artifacts.
6. Implement direct and GitOps execution, including terminal stage-grant cleanup and replay prevention.
7. Implement product- and bundle-scoped status, doctor, support-bundle, and image-inventory workflows.
8. Demonstrate customer-owned provider discovery and wiring without a persistent RHAI assembly controller.
9. Demonstrate the pilot's workload probes, an incremental named-instance update, and one current-installation migration with its declared recovery boundary.
10. Pass the pilot's exact supported version, distribution, execution-mode, architecture, accelerator, and, when the release declares named profiles, product-profile matrix. Rehearse one product z-stream in which one component changes, unchanged artifact digests and workloads carry forward, one platform scope qualifies while another remains pending, and the later qualification does not change the first. If Phase 1 declares no named profiles, record that limit explicitly instead of omitting the dimension.
11. Finalize and test the installer artifact trust policy, including connected and offline root distribution, signer scope, rotation, revocation, and fail-closed behavior.
12. Generate or draft Phase 1 documentation with AI assistance where useful, assign an accountable reviewer, and execute every acceptance-path command and example against the referenced build.

### Phase 2: product integration

1. Complete a reviewed downstream-system inventory before implementation: accountable owners, source repositories, Konflux Application and Component objects where applicable, build pipeline inputs and outputs, signing and provenance policy, ReleasePlan and ReleasePlanAdmission or equivalent promotion authority, registry destinations, advisory flow, and artifact retention for every release, chart, image, migration, verification, and collector type.
2. Review the variant with product, support, security, certification, release engineering, and field stakeholders.
3. Onboard component repositories and pipelines to the component contract and prove that output provenance binds each exact manifest digest to its component release.
4. Integrate product assembly, payload publication, qualification, trust-policy publication, and advisory z-streams into the inventoried product release systems with named owners and fail-closed gates.
5. Land the shared core, interfaces, charts, migration artifacts, support collectors, and must-gather workflows.
6. Publish customer documentation, lifecycle policy, support policy, and disconnected content.
7. Retire old assembly paths only after parity, migration, and production-release gates pass.

The target does not retain the RHAI Operator or module operators. Any time-bounded bridge belongs to a separate release decision and must define its qualified manager graph, migration contract, exit criteria, and final removal release. The earlier [RHOAI 3.7 Hybrid Management Decision](rhoai-3.7-hybrid-management-decision.md) remains transition analysis rather than a committed release architecture.

## 25. Risks and mitigations

**CLI and TUI behavior diverges.** Keep all decisions and mutations in the shared core; test both adapters against identical request and event fixtures.

**Independent releases create unsupported skew.** Use immutable product releases, signed payload snapshots with qualification, constraint resolution, contract tests, and product-level qualification.

**Customers become integration engineers.** Keep the product release, qualified payload, and installer as the supported assembly layer; raw independent charts are not the primary workflow.

**Helm cannot manage CRD evolution safely.** Use dedicated CRD lifecycle artifacts and explicit plan stages.

**GitOps applies stages out of order.** Emit separate immutable stages with promotion gates and observable postconditions.

**Platform-specific behavior spreads.** Use capability contracts, small adapters, portable defaults, and conformance tests.

**An installer failure leaves ambiguous state.** Use durable journals, deterministic plans, postcondition checks, and recovery from observed cluster state.

## 26. Important open questions

1. Exact product-foundation resources, if any, required by each product composition.
2. Product-release, payload-snapshot, qualification-attachment, and component-contract schemas and signing authority.
3. Accepted non-interactive approval attestation format and the exact CLI syntax for supplying an expected plan digest.
4. Installation-state retention, archival, and support-bundle limits after the ConfigMap and Lease schemas are prototyped.
5. GitOps repository layout, approval integration, and garbage collection for completed stage Jobs and RBAC.
6. Standard component conditions, health checks, and support collectors.
7. Whether any release requires a time-bounded bridge and, if selected, its exit criteria and final supported release.
8. Which DSC and DSCI APIs remain as compatibility surfaces.
9. Accessibility and minimum terminal requirements for the TUI.
10. Final product, feature-bundle, and component boundaries beyond the pilot.
11. Feature-bundle selection versus named-instance policy and the per-unit scope, cardinality, sharing, ownership, and instance-identity schema, including compatible mixed-version rules.

## 27. Related documents and source material

This architecture relates to the repository documents below and consolidates findings from the listed source material:

- [OpenShift AI CLI interface](../cli/cli-interface.md)
- [RHAI terminal UI proposal](../cli/cli-tui.md)
- [Product and feature bundle pilot](../pilot-proposal.md) — Model serving on OpenShift, plus Inference serving and Agent sandboxing on xKS with a shared-provider test.
- [ADR 0004: Compose products from independently scoped lifecycle units](../adr/0004-product-scoped-installation.md)
- [Operator Migration Options](operator-migration-options.md)
- [CLI Implementation Language Decision](../adr/0007-cli-implementation-language.md)
- [Variant Promotion and Qualification](variant-promotion.md) — superseded ADR 0006 artifact contract, retained as history
- [Product Composition and Release Metadata](product-composition-and-release-metadata.md) — accepted release model ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md))
- [RHOAI 3.7 Hybrid Management Decision](rhoai-3.7-hybrid-management-decision.md)
- [Feature Bundles and Product Composition](feature-bundles-and-product-composition.md)
- [Shared Glossary](../glossary.md)
- *OpenShift AI Installation, Upgrade & Migration Reboot*
- *OpenShift AI Modular Operator Origins and Independent Component Installation*
- *OLM and Helm Upgrade and Migration Experience*
- *Kubernetes Upgrade Resilience and Cross Distribution Portability*
