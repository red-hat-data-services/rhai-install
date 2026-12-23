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

In the proposed design, Red Hat AI products use independently released Helm charts and a shared installer core. The core resolves [product bindings, selected features and runtime defaults](product-composition-and-release-metadata.md) into one installation plan. Two interfaces use that core.

- A command-line interface for people, agents, scripts, CI, and GitOps workflows.
- A terminal user interface for interactive discovery, configuration, plan review, execution, progress monitoring, diagnosis, and support collection.

The CLI and TUI are thin front ends. They use the same release resolver, cluster discovery, compatibility checks, planner, migration engine, executors, health model, and installation state. An operation created in one interface can be inspected, resumed, or diagnosed in the other.

Helm is the packaging layer, not the lifecycle architecture. The complete design also includes:

- A signed payload that binds immutable products to supported platform scopes, upgrade rules, recovery and executable inventories. [Optional extensions](../pilot-proposal.md#when-to-extend-the-release-model) are outside Phase 1.
- Versioned component contracts declaring dependencies, capabilities, ownership, health, and lifecycle behavior.
- Explicit lifecycle management for CRDs, custom resources, persisted data, webhooks, and shared services.
- Deterministic plans with durable checkpoints, rollback boundaries, and audit records.
- A product installation record that identifies the committed selection, deployments and owners independently of Helm release metadata.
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
- Features that use both cluster-wide APIs and namespaced resources, with one owner for each shared dependency.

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
- Customers and support teams need to see the installed features, their deployments, health and support state in one place.
- Runtime reconciliation remains valuable where a component owns long-running desired state.

The architecture therefore preserves functions and explicit ownership, not the shared process or today's platform machinery.

## 4. Goals

The system must:

1. Provide one installer model for independent Red Hat AI products on OpenShift and other conformant Kubernetes distributions.
2. Give the CLI and TUI equivalent functionality through one shared implementation.
3. Support people, automation, agents, CI, and GitOps through the same plan model.
4. Install a selected product without requiring unrelated RHAI products or a shared runtime platform core.
5. Allow products and components to release independently while preserving coherent qualified product releases.
6. Use elevated installation privilege only while a change is being performed.
7. Eliminate privileged RHAI assembly controllers and give every remaining domain controller only the permissions required for its product domain.
8. Upgrade directly from each supported source state when a tested migration path exists.
9. Make workflows idempotent, observable, interruptible, and resumable.
10. Apply a product patch or a qualified runtime update without changing unrelated deployments.
11. Preserve a defined rollback path until an explicit commit point.
12. Support connected, disconnected, proxy, FIPS, multi-architecture, and accelerator-specific environments.
13. Produce a compatibility verdict, health report, diagnostic workflow, and support bundle for each product installation.
14. Resolve the requirements of all selected features together and share a managed dependency only within one installation under a single owner.
15. Let customers select and recover an optional runtime within the same product version.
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
- Require one cluster-wide `FeatureBundle` custom resource or uniform companion controller.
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

Installation, upgrade, and migration are finite administrative operations. An administrator or customer CI identity supplies lifecycle privileges during the change. The customer's GitOps controller retains its own steady-state reconciliation permissions. The RHAI Operator, module operators, and a replacement meta-operator are absent from the target. Long-running controllers remain only where they reconcile a product's domain behavior, have a named continuous duty, and use scoped RBAC.

### 6.4 Preserve qualified products without preserving one platform

Each Red Hat AI product owns its immutable composition, defaults and support contract. A signed payload binds the product to qualified platform scopes, rules and inventories. Products may reuse components without sharing one RHAI runtime control plane.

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

Integration begins no earlier than Technology Preview. At that point the component-release identity must enter a qualified product composition with a support level, dependencies, ownership, health, lifecycle, diagnostics, and qualified transition paths; the qualification attachment pins its exact executable manifests. Promotion does not imply automatic adoption of an earlier Developer Preview installation. The product may require customers to remove the Developer Preview instance before upgrade, install the Technology Preview or GA version in a new namespace, or use a separately designed and qualified migration. `rhai` offers in-place adoption only when that transition is explicitly represented and tested.

### 6.10 Expose explicit configuration, not universal overrides

Every customer-relevant default is explicit and versioned, but not every default is overridable. Each component contract defines its supported configuration surface, validation constraints, and immutable security or lifecycle settings. Release records may qualify exact alternative values within that surface.

The CLI, TUI, and configuration files accept only declared configuration points. Unknown keys, protected settings, arbitrary Helm values, and values outside declared constraints are rejected before mutation. Direct changes outside the contract are treated as observed drift; the planner reports their owner and effect on support or upgrade eligibility instead of silently adopting them. A component owner can add a new supported configuration point through its normal contract, qualification, and release process.

### 6.11 Permit reviewed AI-assisted Phase 1 documentation

Phase 1 may use AI-assisted documentation to accelerate implementation and rehearsal. Generated command reference comes from the Cobra command tree where possible. Narrative guides may be AI-assisted but require an accountable owner, technical review, and a successful execution of their commands and examples against the corresponding build before acceptance.

AI assistance does not establish product behavior or support policy. The implementation, versioned schemas, release artifacts, and reviewed architecture remain authoritative. Documentation ships with the build it describes, identifies illustrative values, and is regenerated or revalidated when commands or schemas change.

### 6.12 Define deployment ownership

[ADR 0009](../adr/0009-product-composition-and-release-model.md) makes the product the release and support boundary. Under [ADR 0004](../adr/0004-product-scoped-installation.md), each feature appears at most once in an installation's selection. Its controllers can serve many workloads in different namespaces. A workload name or namespace does not select a separate version of the feature.

For each deployment, bind the chart, rendering inputs, namespace and deployer identity to a versioned deployment profile. Declare the resources and fields it owns, shared references and the effects and reversal of hooks or finite stages. Render all selected charts together during qualification. Reject duplicate writers, incompatible CRDs or webhooks and unknown ownership before writes.

Resolve each shared dependency once per installation. Reject sharing a managed provider with another installation, even at the same pin. Check the exact product binding against every consumer or validate an external provider under its existing owner. Block conflicts even if another published version might satisfy them. A change to a product pin requires a product release.

A product patch can change a runtime pin. Check the entire installation and requested changes against the release's scope rules. Skip unchanged deployments and verify their revisions, workloads and field ownership through execution and recovery.

### 6.13 Keep infrastructure customer-owned by default

Products declare the capabilities and connection contracts they consume. `rhai` discovers existing providers, validates them, and can render or apply approved product-side bindings. It does not install or continuously manage cluster ingress, Gateway implementations, DNS, identity, storage, certificate, or observability infrastructure unless a product release explicitly includes a narrowly scoped provider.

For RHAI Inference, the product may expose Services and supported `HTTPRoute` attachment points. The cluster administrator owns the Gateway implementation, Gateway, listeners, DNS, and policy. This is a **customer-owned integration**, not an unsupported manual setup.

Every integration contract also declares the post-install runtime invariant: provider inputs that may change, the owner of each product-side resource and field, the health or failure signal, and how connectivity, trust, credentials, or policy recover while `rhai` is absent. For ingress, it additionally names the qualified API and version, supported features, cross-namespace reference policy, TLS termination, Secret and CA ownership, hostname and DNS responsibility, and endpoint-stability guarantee. OpenShift Route integration is an OpenShift adapter; Gateway API is a portable provider contract, and qualification does not assume they are equivalent. The owner may be the infrastructure provider, customer GitOps, or a narrowly scoped product-domain controller. If no continuous owner exists, the contract must state the manual recovery action and surface a blocking or degraded diagnostic rather than implying self-healing.

Under [ADR 0010](../adr/0010-standardize-certificate-management.md#adopt-gradually), fresh component configurations use cert-manager to issue component-managed TLS certificates and trust-manager to distribute application CA bundles on every supported platform. Running application workloads retain their existing issuance and trust paths, including the OpenShift service CA where used, through management conversion. They migrate only in a separately planned and qualified lifecycle operation. Platform and customer-owned CAs may remain declared trust inputs. Customer-owned ingress and external service certificates remain outside this contract.

### 6.14 Tailor status to the product

The shared core standardizes result models and support evidence. Each product defines its own health and readiness contract. A product can add a narrowly scoped [companion](../glossary.md#companion) for a continuous duty that existing controllers and customer-owned integrations cannot perform. This requires no cluster-wide `FeatureBundle` custom resource.

## 7. Logical architecture

```text
                    Signed payload + product
                    + scope rules and inventory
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
executing, verifying or rolling_back -> interrupted
executing, verifying or rolling_back -> failed
eligible rollback -> rolling_back -> rolled_back
```

The migration journal records state transitions and verified checkpoints. A process restart does not lose progress. Migration checkpoints use the user-facing vocabulary already defined by the CLI proposal:

- `prepared`: the reviewed plan and rollback prerequisites are recorded; target ownership has not started.
- `adopted`: ownership transfer has started for one or more components and installation-level rollback remains available.
- `verified`: every selected target manager and independent workload check passed; automatic commit may proceed, or a plan configured to pause awaits an installation-level decision.
- `committed`: target ownership for the complete installation is final and the rollback window is closed; source cleanup may still be retryable.
- `rolled_back`: source management and the workload have been restored and verified.

Failure is an operation state, not a checkpoint. A failed run retains its last successful checkpoint and reports the actions still available from that point. During [aggregate rollback](#aggregate-commit), interruption or failure leaves the aggregate state at `rolling_back`. A previous `verified` checkpoint cannot authorize commit.

An upgrade that advertises in-place rollback also records these checkpoints:

- `prepared`: the reviewed plan, source artifacts, and any backup prerequisites are durable; target mutation has not started.
- `applied`: the target release is active, while the source remains the last committed release and can still be resumed.
- `verified`: target health and independent workload checks passed; the rollback window remains open until automatic or explicit commit.
- `committed`: the target becomes the last committed release and source-artifact cleanup may proceed; in-place rollback is no longer promised.
- `rolled_back`: source controllers and workloads are restored and verified.

Migration and upgrade use distinct checkpoints where their semantics differ: migration uses `adopted` for ownership transfer, while upgrade uses `applied` for a product or runtime change. They share the explicit `verified`, `committed`, and `rolled_back` outcomes.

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

CLI flags and TUI forms produce the same versioned configuration document. Product, optional named profile, feature bundle, or release selections supplied through more than one input must agree; a conflict blocks planning instead of silently choosing precedence. Omitted values retain supported installation settings where applicable and otherwise use applicable product defaults. The schema exposes only contract-declared configuration points; explicit defaults do not imply that every internal chart or controller setting is a public override.

The resolved configuration is included in the plan with secrets represented only by references. Once saved, the plan is the authoritative input to `apply`, which uses its recorded actions.

## 10. Core subsystems

### 10.1 Release loader

- [Verifies the payload signature and minimum CLI version](#119-payload-verification), follows product and qualification digests and applies [withdrawal rules](product-composition-and-release-metadata.md#withdrawing-a-product-release) to the requested operation.
- Matches the CPU and exact accelerator set to a qualified scope. Validates distribution and deployer versions, APIs, drivers and selected registrations.
- Checks chart bindings and the digests of the executable and recovery inventory, online or offline.

### 10.2 Discovery and inventory

- Detects Kubernetes version, APIs, architecture, security policy, and optional capabilities.
- Inventories OLM objects, Helm releases, controllers, CRDs, stored versions, custom resources, webhooks, owner references, finalizers, managed fields, persistent data, and user changes.
- Reconstructs current state from the cluster rather than trusting a previous local invocation.

### 10.3 Compatibility resolver

- Resolves exact product bindings, applicable defaults and retained registrations.
- Validates dependencies, conflicts, Kubernetes range, architecture, accelerator, capabilities, and support level.
- Validates bring-your-own shared services against conformance requirements.
- Calculates the smallest qualified change closure for an incremental release: directly changed components, transitively required dependencies, shared contracts, and lifecycle artifacts.
- Checks all selected features, permitted sources and changes, replacements and recovery against the rules for the product and scope.

### 10.4 Plan engine

- Produces a deterministic ordered plan before mutation.
- Explains each step, privileges, affected resources, preconditions, postconditions, reversibility, and rollback action.
- Calculates changes from current inventory to target release and configuration.
- Classifies every selected component as directly changed, transitively changed, or unchanged. Unchanged components receive no apply, restart, migration, or Helm revision unless their contract declares a required action in the qualified closure.
- Records cluster identity, source and target releases, deployer, artifacts, normalized inputs, relevant live state, required mutation-lock scopes, proposed actions, and verification criteria in a versioned plan artifact.
- Rejects an executable saved plan when the target, ownership, permissions, artifacts, or relevant state changed after review.
- Canonically encodes the executable plan payload and assigns a cryptographic digest over that payload, excluding the digest and approval envelope themselves; the digest changes with any executable input or action.
- Binds approval to that exact digest according to the [execution mode](../cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation). An ordinary direct invocation can use `--yes` in CI. Unattended execution of a saved plan requires an independent approval digest. Rendering local GitOps files for review does not.

### 10.5 Lifecycle and migration engine

- Runs version-pair-specific install, upgrade, adoption, conversion, and removal steps.
- Persists checkpoints outside the installer process.
- Resumes safely and verifies postconditions before advancing.
- Enforces a single writer for each managed field and resource.

### 10.6 Executors

The plan assigns one deployer-specific authority to every resource and field before mutation.

The direct executor acquires all required Leases and fencing epochs, applies CRDs and lifecycle stages through the Kubernetes API, and uses the Helm action client in dependency order to create or update one native Helm release for each independently targetable chart deployment. Prerequisite checks complete before dependents start, and independent releases may proceed in parallel ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)). The executor uses stable Server-Side Apply field managers and compare-and-swap journal and installation-record writes. It records the release name, namespace, revision, storage identity, chart OCI manifest digest, values digest, and standard Helm ownership metadata in the installation record. Helm owns chart-rendered steady-state fields; explicit installer field managers own only CRD lifecycle, migration, integration-binding, journal, and other plan stages named by the contract. Adoption verifies or transfers release metadata and managed fields before Helm can prune or replace an existing object.

The GitOps renderer emits immutable, digest-pinned chart sources, values, and lifecycle stages with machine-readable prerequisites for each stage. In the Phase 1 Argo CD path, every independently targetable component or provider deployment has its own Application or ApplicationSet child with an independent sync, health, history, tracking, and prune boundary; a source inside a multi-source Application is not sufficient. The customer GitOps controller renders and owns steady-state chart resources; the design does not fabricate a native Helm release when the controller does not create one. The installation record stores that application identity and tracking/prune scope, source revision, chart and values digests, and observed sync identity instead of a Helm revision. The finite executor writes only declared lifecycle and operational fields outside continuous reconciliation.

Both modes resolve the same qualified target resources and product state, but their deployer metadata and field managers intentionally differ. A direct operation against GitOps-owned resources blocks before mutation. Changing deployers is a separately qualified adoption operation that transfers desired-state declarations, ownership metadata, pruning rules, and recovery responsibility. Resource disappearance from a newer chart is an explicit planned delete, retain, or orphan action; neither Helm nor GitOps pruning decides it implicitly.

Git review approves the rendered declarations and plan together. An administrator or CI runner uses its own credentials and the same finite executor as direct mode to [initialize the journal](../cli/cli-automation-and-recovery.md#gitops-run-initialization) and run work such as CRD preparation and data migration. Before the first sync, verify the approved plan digest, target cluster, permissions, Leases and run history. A missing journal outside a verified new run blocks execution.

### 10.7 Health and support engine

- Aggregates component health, dependencies, endpoints, migrations, CRD storage state, webhook availability, ownership conflicts, and release alignment.
- Produces stable reason codes, remediation, and redacted support bundles.

## 11. Authoritative artifacts

### 11.1 Product composition

The immutable product file contains a `Product`, its versioned `FeatureBundle` definitions and the `Component` records for product bindings and defaults. The product file, the signed payload and the [scope rules and inventories](variant-promotion.md) referenced by the payload together supply the following inputs.

- Product name, version, digest and schema version. The signed payload pins the product file and supplies its availability.
- Deployment owners, shared dependencies and constraints on cluster-wide APIs.
- Required, default and optional features. Where a release offers named profiles, each profile selects a qualified combination using the same product pins.
- Supported runtime names, permitted changes, retention and recovery within each scope.
- Exact component bindings and runtime defaults. Only the deferred offer experiment adds runtime choices to the payload entry.
- Per-component support and test level, dependencies, conflicts, compatibility constraints, security minimums, and denied versions.
- Release reason and advisory identifiers, including installer-managed Technology Preview refreshes and security fixes where applicable.
- Supported distributions, including OpenShift, and deployers. List exact versions or bounded ranges, exclusions, supported Kubernetes ranges, adapters and APIs. Capability discovery can narrow eligibility. It cannot broaden a declared range. Record exact observed versions in plans and test evidence.
- Qualified CPU platforms, accelerator scopes and their applicable defaults.
- Feature gates and support levels.
- Supported source releases and migration identifiers.
- A recovery contract for every supported source-to-target transition, including the recovery class, rollback boundary, retained source artifacts, compatibility requirements, backup and restore requirements, and recovery procedure.
- Product-foundation and customer-owned integration contracts.
- Health checks, support collectors, and conformance references.

### 11.2 Signed payload

The signed snapshot declares `spec.minCliVersion` and can list several product versions. A [withdrawn entry](product-composition-and-release-metadata.md#withdrawing-a-product-release) can precede its fix. Keep it visible for installed customers. Block new installations, upgrade hops and manager handoffs into that release. Each entry references the immutable product by digest, lists CPU platforms and pins a qualification attachment. A feature has at most one runtime role. It can use several names with one version per name. The product binds runtime defaults. Only the [deferred offer experiment](../pilot-proposal.md#independent-runtime-delivery) adds component definitions and additional choices to the payload.

### 11.3 Local eligibility checks

Follow [ADR 0006](../adr/0006-independent-variant-promotion.md#proposed-decision) and the [artifact contract](variant-promotion.md). Check the whole graph against one scope. Verify the exact CPU and accelerator set, platform bounds, feature choices, permitted moves and recovery. Reject missing or ambiguous rules. Use the sole matching chart override for the target, falling back to the common chart only when no override matches. Reject duplicate matches or a failed override fetch. Check each selected chart and image digest against the inventory for this scope.

The publisher verifies managed version constraints against exact pins and signs the external prerequisite checks. Validate local inputs against the signed schema. [Match the source](product-composition-and-release-metadata.md#how-to-match-an-installed-source) by installed state and verify its local configuration digest. Keep the previous snapshot and attachment digests as provenance. The next transition can cover equivalent installations with different histories.

Pin one payload digest in the plan with its product, qualification attachment, scope and applicable rules. Before writes recheck the approved plan digest, payload, referenced bytes and live preconditions. A changed plan or relevant drift requires review. A newer publication has no effect on a [pinned plan](product-composition-and-release-metadata.md#when-does-approval-expire). Follow the recorded recovery class on interruption.

### 11.4 Component contract

Every component release includes versioned machine-readable contract metadata declaring:

- Identity, version, immutable build-input identity, immutable chart bindings, component maturity, accountable engineering owner, build and publishing teams, and security-advisory owner. Each consuming product's release metadata establishes its support level.
- Whether it is chart-only or includes a domain controller.
- Required and optional dependencies, version constraints and capabilities, including externally provided APIs and services.
- Owned APIs, CRDs, fields, namespaces, webhooks, and cluster resources.
- For every CRD, its desired-state and status consumers, compatibility or retention obligation, and why a built-in API, service API, or finite configuration artifact is insufficient. Wrapper APIs without a qualified consumer are translated or retired rather than carried forward by default.
- For every domain controller, its desired-state API, runtime invariant, watched restart, drift, dependency, or failure case, exact resource and field writes, and why Kubernetes built-ins, customer GitOps, or finite lifecycle stages cannot maintain that invariant.
- User-owned and retained resources.
- Product configuration, customer-owned integration contracts, and conditions produced.
- Install, upgrade, rollback, adoption, and uninstall behavior.
- Backup, restore, and irreversible migration behavior.
- Health checks, endpoints, diagnostics, and support collectors.
- RBAC and exceptional privileges.
- Runtime service accounts; required SCC and Pod Security Admission posture; arbitrary namespace-assigned UID/GID compatibility; capabilities, seccomp, privilege-escalation, and writable-path requirements; and the smallest separately owned exception when the restricted path cannot work.
- Volume types, writable ownership, `fsGroup` and SELinux behavior, StorageClass, access-mode and topology constraints, snapshots or backup requirements, and data checks for restart, upgrade, and recovery.
- Digest-pinned common and target-specific chart references. The pipeline retains build provenance and qualification evidence for the [release gates](../research/build-and-promotion-pipeline.md#release-gates).
- For every independently targetable deployment, a deployment profile naming its digest-pinned chart, installer-controlled values and post-rendering, deployer naming and namespace rules, rendered resource and field ownership, shared-resource exclusions, and hook or finite-stage effects and reversal.

### 11.5 Saved plan

A saved plan is a versioned, reviewable proposal. It records the operation, direct or GitOps deployer, product and installation identity, selected features and runtime choices, targeted and retained deployment identities, resolved namespaces when applicable, kubeconfig context and cluster identity, reviewed payload and qualification references, scope, applicable rules, observed versions, exact source and target releases, pinned artifacts, source and target digests of each deployment's normalized effective configuration, validated customer inputs with secret references only, current owners, customer-owned integration bindings, required mutation-lock scopes, proposed resource actions, peer non-mutation checks, verification criteria, recovery class and boundary, and its canonical digest.

A source installation that decomposes into several target products uses one aggregate transition plan. It pins the source identity and every target product release and installation identity, maps every source responsibility, acquires all target and shared-provider scopes, defines aggregate verification and rollback, and has one source-installation commit point. Individual target records remain pending under the aggregate run until commit; no target can independently close the source rollback window.

In the deferred [shared-provider patch experiment](variant-promotion.md#shared-provider-patches), one aggregate plan pins the existing provider owner and deployer, every consuming installation, each source and target product release, the signed list of participating products and provider change and the recovery boundary. Include every target z-stream and keep unrelated deployments unchanged. A single-product approval cannot authorize additional installations. Require review of the entire plan and recheck all consumers under their Leases before deployment.

For migration it also records resources to preserve, ownership handoff, checkpoints, workload evidence requirements, and rollback prerequisites. Secret values are excluded.

Execution is bound to the canonical plan digest. For a direct plan, guided confirmation or `--yes` authorizes the plan resolved for that invocation. A single-product `--yes` cannot expand to other installations. For unattended aggregate work, save and review the complete plan. Supply its expected digest from the customer approval record independently of the plan file.

For direct execution, `rhai apply` validates the saved plan and approval, takes the required Leases and rechecks live preconditions. For GitOps, [render locally for review](#142-gitops-mode) and use the approved digest for subsequent live stages. A changed executable input needs a new review. Never continue with a mismatched digest.

### 11.6 Installation record and migration journal

The cluster contains four kinds of versioned state. A product installation record uses its designated management namespace and inventories the deployments and shared providers used by the installation.

Installation IDs are unique across products and management namespaces on the canonical cluster. All products use the same installation Lease for a given ID. Before a fresh install, check committed records and pending reservations across products. Recheck under that Lease and reserve the ID in the run journal before deploying resources. A competing reservation, incomplete discovery or conflicting record blocks creation. Only the owning run may resume its reservation. Commit transfers the reservation to the installation record and verified cancellation or rollback releases an unused reservation.

- One installation-record ConfigMap per installation containing the last committed state and the digest of the payload used.
- One shared-provider record per installer-managed cluster provider, keyed independently of any consumer. It records the stable provider ID, immutable component-release digest, exact executable manifest digests, cluster lifecycle manager, deployer identity, provider Lease, active run, deletion policy and the consuming installation ID. Only the deferred sharing experiment permits multiple consumer IDs. Read ownership and advisory contacts from the recorded component release. Customer-owned providers remain external.
- One run-journal ConfigMap per operation containing the plan digest, approval mode, monotonic step sequence, checkpoints, postconditions, and current execution state. For an aggregate migration or experimental shared-provider patch, the journal also identifies every pending target record and the single commit decision. [Approval record](../cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation)
- One `coordination.k8s.io/v1` Lease per installation or shared dependency to coordinate cooperating runners.

#### Lease loss and takeover

Acquire every required Lease in deterministic name order before changing workloads. Release any acquired Leases if a scope is unavailable. Use compare-and-swap to update the holder and increment the epoch. Record the holder, run ID, epoch, acquisition, renewal and expiry in the Lease and journal. Renew throughout each stage. Check the Leases before mutations and journal updates. On detected loss, stop issuing writes, cancel outstanding work where possible and report `LEASE_LOST`.

**A Lease cannot fence an ordinary Helm or Kubernetes write.** A process can pause after its check and send the request after another process acquires the Lease. A request already in flight can also complete. Kubernetes applies a `resourceVersion` precondition to the object being changed. A journal update and a workload write are separate requests. See [client-go leader election](https://pkg.go.dev/k8s.io/client-go/tools/leaderelection#pkg-overview) and [Kubernetes API transactions](https://kubernetes.io/docs/reference/using-api/api-concepts/#single-resource-api).

1. After a loss or expiry, inspect the previous run and reconcile its last durable step with live state. Establish that the old executor has stopped or the affected write path enforces exclusion of that writer. Account for requests already accepted before exclusion in either case. A timeout alone proves neither. If exclusion is uncertain, block further mutation and report what the administrator must verify.
2. Acquire the required Leases and check for [unfinished provider membership updates](#provider-membership). Claim the original run by comparing the expected run ID, step, prior epoch and journal `resourceVersion`. Recheck live resources, deployer history and postconditions before retrying unfinished steps. Use object-specific preconditions on installation, provider and handoff records. Stop on conflict. Component controllers cannot update installer Leases or journals.
3. For an ownership transfer, prove the previous manager can no longer write the affected fields before enabling its successor. Rehearse this [per-writer handoff](modular-operator-component-migration.md#17-rollback-and-commit-point) within the qualified pause limit. Block the migration before cutover if the guarantee cannot be met.

#### Provider membership

A provider change requires the provider Lease and every affected installation Lease. Recheck recorded and discovered consumers. Multiple features of the same installation can use one managed provider. Reject unknown consumers, conflicting pins and cross-installation claims. The [deferred experiment](variant-promotion.md#shared-provider-patches) additionally tests survival of the independent provider owner and deployer when either product is removed.

For an ordinary operation, the committed installation record determines which providers the installation uses. Provider status reads each consumer's product, payload and attachment digests and scope directly from that record. Status and diagnosis compare the provider's consumer list with committed installations and live discovery. Report discrepancies and the responsible run when known. If a record is unreadable, report its support eligibility as unknown. Reads never repair state.

When membership changes, journal the affected provider IDs before committing the installation record or uninstall tombstone. Under the installation and provider Leases, commit first, then add or remove the installation ID in each provider record using `resourceVersion` preconditions. Keep the ID while any selected feature uses the provider. Keep the run and journal active through interruptions and Lease expiry. Verify membership against committed records and live consumers, then record completion in the journal before cleanup. An unresolved discrepancy blocks destructive changes.

Before changing workloads or committing, check the committed installation record or tombstone and active journals under the required Leases. Match by installation ID or affected provider ID, even if the consumer list omits the installation. If a committed run has unfinished membership updates, block competing runs for that installation or any affected provider until the journal records those updates as complete. An upgrade that preserves membership must pass this check and leaves the consumer list untouched.

After interruption, follow [Lease loss and takeover](#lease-loss-and-takeover). Before commit the source remains authoritative. After commit, recheck the fencing epochs and match the committed installation record or tombstone to the original run's plan digest under fresh Leases. Only that run can finish the pending changes. Skip matching entries and preserve other consumers. A newer commit or conflicting write stops the repair. Repeating finalization cannot reopen rollback or redeploy the provider.

#### Aggregate commit

Use this protocol for a migration to several products. The deferred shared-provider experiment would reuse it. Keep the last committed source records available. Under the required Leases, stage all participating records under one transition ID. The aggregate record binds their identities and digests, the transition state (`pending`, `committed`, `rolling_back` or `rolled_back`), a monotonic commit epoch and finalization progress.

1. Hold all source, target and provider Leases. Verify the approved plan, consumer set, ownership, payload and recovery inputs. In the provider experiment, its existing deployer applies the new pin once. Probe every consumer and verify unrelated deployments kept their revisions. If any check fails, block commit.
2. Until commit, report the source as the last committed state. Commit and rollback compete by compare-and-swap on `pending`. Moving to `rolling_back` fences commit. Restore the source through its owners, including the original provider for a patch. After interruption, [report the rollback in progress](../cli/cli-interface.md#rhai-status) and resume only that recovery. Record `rolled_back` and discard pending targets only after verifying source management and workloads.
3. To commit, recheck all Leases, required evidence and live preconditions. Advance `pending` to `committed` once with the new epoch. This closes rollback for the whole plan. No consumer can commit alone.
4. Finalize every target record idempotently using that transition ID and epoch. Until all records agree, report `committed · finalizing_records`, derive status from the aggregate record and block new lifecycle operations and cleanup. After interruption a replacement runner resumes finalization without reapplying the provider or reopening rollback.

#### Installed state

The installation record contains the following information.

- Product version, channel and advisory IDs, payload, product and qualification attachment digests, selected scope, applicable rules and observed platform versions, and exact runtime selections.
- Product, installation and canonical cluster identities, selected features and runtimes, deployment identities, owners and namespaces.
- Exact component versions, support levels and artifact digests, plus each deployment's normalized effective configuration digest with secret references only.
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

Keep the [signed OCI payload](product-composition-and-release-metadata.md#oci-packaging) and its signature intact. Copy the selected product and qualification attachment, charts, images and required CRD, migration, verification, support and recovery artifacts by digest. Preserve their media types and subject relationships. Record signature and attachment locations explicitly so the same checks work without the Referrers API. A mirror may map repositories without changing the signed references or bytes.

Reject a missing signature or a missing or mismatched required input before mutation. The pipeline checks component signatures, SBOMs and provenance before publication. Mirrors may include that evidence for audit. Its absence does not block the installer.

### 11.9 Payload verification

[ADR 0006](../adr/0006-independent-variant-promotion.md#proposed-decision) separates publication from local installation. Use the same generic loader for discovery, planning, direct execution, GitOps preparation and disconnected use.

1. Verify the signature over the payload manifest with the public key built into `rhai`. Check the expected manifest digest when one is pinned. Verify the metadata layer digest before reading any release facts. Reject an unknown signing key or altered bytes. Never accept a key supplied by the payload or mirror.
2. Check `spec.minCliVersion`. If this CLI is older, stop and show the required version and update action. Reject missing or unsupported metadata that prevents safe interpretation.
3. Check every digest followed from that payload, including the selected product, qualification attachment, charts, executable images and recovery inputs. A tag can locate content but cannot replace the expected digest. Before executing a step, verify the inputs it uses. Compare running image digests with the same inventory during workload verification.
4. Apply the [local checks](#113-local-eligibility-checks) to the customer's request and cluster. No online verification service or separate installer policy file is needed. A signature authenticates the selected snapshot, including its limitations on [visibility of later withdrawals](product-composition-and-release-metadata.md#how-current-is-a-mirror).

If the payload signing key leaks, distribute a replacement CLI with a new public key independently of the compromised signing path. The [pipeline](../research/build-and-promotion-pipeline.md#release-gates) re-signs only verified payloads. A replacement CLI rejects the old signature alone. A new signature over identical manifest bytes preserves the pinned digest. A changed manifest requires a new plan. An old binary cannot protect itself against a compromised key through a payload field. Ordinary product withdrawals require no key change.

## 12. Packaging and component model

Each product uses independent Helm charts selected through its qualified product bindings and approved runtime choices.

- A product-foundation chart may provide the smallest resources required by that product; no common RHAI runtime core is required.
- Product-owned service charts are included only when that product intentionally owns their lifecycle.
- Component charts install workloads and any component-owned domain controllers.
- Adapter charts create product-side bindings to customer-owned providers without adopting those providers.
- Every installed chart carries a strict `values.schema.json` generated from or checked against its component contract. Unknown values fail rendering, and security, lifecycle, ownership, and recovery controls that customers may not override are omitted from the public values surface.

The resolver maps customer intent to qualified component releases and dependencies under the [product composition rules](product-composition-and-release-metadata.md#from-feature-selection-to-deployments). [ADR 0003](../adr/0003-helm-orchestration-and-journal.md) describes how the executor orders those deployments as Helm releases or GitOps applications. See the [implementation guide](../feature-bundle-implementation-guide.md) for the work required to add a bundle.

One portable controller codebase and one primary chart per component are the default. A separate chart or controller requires a documented semantic, security, ownership, certification, or release-lifecycle boundary.

## 13. Product composition and customer-owned integrations

No permanently running RHAI platform core is required. Finite installer state and product-scoped resources cover:

- Product identity, release inventory and the owner and namespace of each deployment.
- Product namespaces, labels, network policy, and support metadata.
- Product configuration and integration contracts.
- Product-specific health and diagnostic registration.

Gateway, ingress, authentication, monitoring, certificate issuance, queueing, service mesh, storage, and other infrastructure capabilities are customer-owned by default. Each has a versioned consumer contract, provider discovery and conformance, a single lifecycle owner, and required health information. A product-supplied implementation is an explicit product choice, not a platform default.

An installation must not pull images, controllers, permissions, or shared services belonging only to another product.

## 14. Direct and GitOps modes

Both modes share release resolution, discovery, validation, planning, health, and installation state.

### 14.1 Direct mode

Guided execution reviews and confirms a plan in one session. For an ordinary operation, automation can authorize the resolved plan with `--yes`. Use a saved plan and `rhai apply` for separate review or an unattended aggregate operation. The core acquires all required Leases and fencing epochs, rechecks live state, manages chart resources as native Helm releases, applies each finite lifecycle stage, waits for its postconditions, records the checkpoint, and advances. The current user identity supplies install privilege; no installer credential is retained.

### 14.2 GitOps mode

`rhai apply PLAN --render-to DIR` writes the plan, digest-pinned chart sources, normalized values and stage order without connecting to the cluster. Review them together in Git. Each independently targetable deployment has its own Argo CD Application or ApplicationSet child, tracking scope and prune boundary.

Hold sync until the administrator or CI runner has initialized the run and completed any preparation. The runner invokes [eligible stages](../cli/cli-automation-and-recovery.md#gitops-stages-and-recovery) with the reviewed plan digest. Argo CD applies the chart declarations and owns their steady-state fields. The runner checks the actual sync revision, digests and health before proceeding. Exclude Leases, journal entries and finite lifecycle fields from reconciliation and pruning.

Each invocation checks the cluster identity, Leases, journal and live prerequisites, performs only its declared work, records the result and exits. Commit requires fresh workload evidence. A rollback must restore the reviewed source declarations and reconcile observed state with the same run's recovery boundary. Git sync alone cannot run administrative steps or commit the installation.

Both modes must converge on the same qualified product graph, customer behavior, release identities, and support status. Installation records preserve the deployer-specific native Helm release or independently reconcilable GitOps application identity, and tests verify that each resource and field has one authority rather than requiring the two modes to use identical managers.

<a id="15-fresh-installation-and-upgrade"></a>

## 15. Fresh installation, upgrade, and removal

### 15.1 Fresh installation

1. Verify the payload signature, CLI version and selected digests. Check that the product is available for a fresh install in this scope and has a recovery path.
2. Discover the qualified distribution and version, APIs, architecture, security constraints, storage behavior, and capabilities.
3. Resolve components, customer-owned integrations, and any explicitly product-owned providers.
4. Validate support, configuration, exact RBAC by scope, runtime service accounts, SCC or Pod Security admission, arbitrary-UID and volume ownership, StorageClass and topology, networking, certificates, images, backup requirements, and capacity.
5. Present and approve a deterministic plan.
6. Under the installation Lease, reserve the cluster-wide installation ID in the approved run journal and validate or wire required customer-owned capabilities.
7. Apply CRDs and verify webhook prerequisites.
8. Install component charts and controllers in dependency order.
9. Wait for healthy endpoints. Run the plan's workload probes with a separate regular-user identity. For Model serving, deploy the fixture and compare its prediction with the expected result. Have the verifier check running image digests against the approved inventory. Record both results against the run and plan digest.
10. Commit the installation record only when all required probes and digest checks pass. Finish [provider membership updates](#116-installation-record-and-migration-journal) and write the summary.

If evidence is missing, stale or failed, leave the installation uncommitted. Keep the reservation with the run, report the failed check and show the eligible recovery action. Resume requires fresh evidence for that run. A later customer probe checks operation after installer access ends.

No mutation occurs before resolution and preflight succeed.

### 15.2 Upgrade

1. Reconcile observed state with the installation record.
2. Apply the [withdrawal rules](product-composition-and-release-metadata.md#withdrawing-a-product-release) to the full change. A withdrawn source can move to an eligible release. For in-place changes at the installed version, allow any change the scope permits and show the withdrawal warning in the plan. Check the source, requested moves and recovery against the scope rules. Preserve unaffected choices. Disclose required replacements for review. In the deferred offer experiment include retired registrations in the retention checks. Block managed sharing across installations.
3. Calculate and display the directly changed, transitively changed, and unchanged components.
4. After approval, recheck the pinned plan, release inputs and live state and record the source checkpoint before the first deployment change. Retain the pinned source controllers and artifacts and, where required, back up irreconstructible data and verify restore prerequisites.
5. Apply backward-compatible CRD and webhook prerequisites in the qualified change closure.
6. Run bounded, resumable data and storage-version migrations required by that closure.
7. Upgrade changed controllers and workloads in dependency order without applying or restarting unrelated components.
8. Maintain source-and-target compatibility while the rollback window is open.
9. Delay irreversible writes until the documented commit point.
10. Verify the changed closure, its dependents, product health, workloads, endpoints, conditions, and support status.
11. Proceed to commit only after verification passes. If the approved plan requests a pause, stop at `verified` for an explicit decision.
12. For an ordinary upgrade, [journal any provider membership changes](#provider-membership) before committing the resulting selection, release, scope rules and component inventory to the installation record. Update and verify the affected consumer lists and record completion before removing obsolete artifacts.

### 15.3 Disablement and removal

Disabling an optional feature, removing an unused installer-managed provider and uninstalling a product each require an explicit plan. Omission from a chart or Git repository never authorizes deletion. Select the installation for a feature change or product removal, or the provider ID for provider removal. Withdrawal leaves the reviewed uninstall and the pinned recovery procedure available.

1. Resolve the target and recovery class and acquire the required installation, provider and consumer Leases.
2. Recalculate managed and discovered consumers across product and provider records. Unknown ownership or unmanaged consumption blocks provider, CRD, webhook, or shared-resource deletion.
3. Classify every resource and field as `delete`, `retain`, `orphan-to-customer`, or `transfer-owner`. Customer data, PVCs, custom resources, and CRDs are retained by default unless the reviewed contract explicitly authorizes deletion and proves no remaining instances or stored versions depend on them.
4. Plan finalizer handling, owner-reference changes, writer shutdown, endpoint consequences, and any export or backup before destructive action. A failed installation uses the same classification rather than an unconditional cleanup.
5. For each direct Helm release selected for uninstall, first update and verify its stored manifest so every retained, orphaned or transferred object carries `helm.sh/resource-policy: keep`. Detach unsafe garbage-collection owner references and prepare target adoption before uninstall. Helm uninstall may then delete only the unmarked set. After the source release is gone, a transfer stage adopts the kept object into its target release and field manager, or an orphan stage removes stale Helm ownership metadata; retained objects keep an explicit recorded owner and policy. CRDs and data remain under their separate default-retain rules. In GitOps mode, move retained or transferred objects to an independently reconcilable application, or apply an explicit orphan/prune exclusion, and verify its sync and tracking scope before deleting the consumer declaration. Pruning cannot decide policy implicitly.
6. Retain shared providers under their existing owners while consumers remain. Remove a provider only after its own plan proves zero recorded and discovered consumers.
7. Verify retained data, surviving workloads and external providers. Record the support and recovery outcome for the selected operation.

| Operation | Committed state |
| --- | --- |
| Disable an optional feature | Commit the [upgrade](#152-upgrade) under the same installation ID. Record the remaining features, runtimes, owners and applicable scope rules. Drop a provider reference only when no remaining feature needs it. |
| Remove an unused provider | Retire only the provider record after verifying removal. No product installation is selected. |
| Uninstall a product | Replace only that installation's record with a bounded tombstone containing the plan digest, former release identities, retained resources, ownership transfers, evidence and recovery instructions. [Remove its ID from provider records](#provider-membership) under the same run. |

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

- The invoking administrator or CI identity holds elevated permissions during a change. The customer provisions, scopes and removes those permissions. Check each required action with `SelfSubjectAccessReview` and keep runner credentials and runner RBAC out of the generated bundle. Argo CD has only the permissions needed for its declared resources.
- The target contains no RHAI Operator, module operator, or replacement meta-operator. A surviving implementation must be narrowed and reclassified as a product-domain controller with no controller-installation, self-RBAC, or assembly authority.
- Each permitted domain controller has its own service account, one product-domain responsibility, and least-privileged RBAC.
- One product composition's permissions are not a union of another product's permissions, and each domain controller is limited to the resources it owns.
- Privileged or host-level integrations are separate opt-in modules.
- Apply [payload verification](#119-payload-verification) and check the approved plan and live cluster before mutation. Keep product-specific release rules in the payload.
- Saved-plan approvals are bound to the canonical plan digest; edited or substituted plans cannot reuse an earlier approval.
- Plans disclose cluster-scoped changes and exceptional privileges before execution.
- Secrets are passed by reference and redacted from events, records, and bundles.
- Network contracts support default-deny policy.
- Customer-owned infrastructure remains under its existing lifecycle owner. Manage only product-side bindings. Ask the owner to resolve incompatible provider versions or missing capabilities.

## 19. Portability

The default is one controller codebase, one custom API family where needed, and one primary chart per component.

Variation belongs in small values profiles, capability-gated templates, provider interfaces, adapter charts, and thin marketplace wrappers. A separate controller or chart is justified only when reconciliation semantics, security boundaries, lifecycle ownership, certification, or release cadence materially differ.

Portability testing covers behavior, upgrades, policy, storage, and traffic, not merely successful installation.

## 20. Disconnected operation

The core calculates the transitive artifact set for the chosen release, components, platform, architectures, accelerators, and migration path. It mirrors only that set, including the snapshot and its signature, product, qualification attachment, recovery inputs, charts, images, CRD artifacts, migration artifacts, and support collectors.

For a managed update, [offline inventory generation](../cli/cli-interface.md#rhai-images) requires a local descriptor of the committed source, requested target and signed release rules. Include retained registrations and the source artifacts needed for recovery even if an offer has since retired. Verify the source against the installation record and live deployments at preflight.

References are resolved through a recorded mirror mapping without changing the verified artifact identity. Preflight proves that all required digests are available before mutation.

## 21. Incremental releases

An OpenShift AI release is assembled rather than rebuilt monolithically. This process applies only to components managed by `rhai`; Developer Preview software remains outside product assembly.

1. Component pipelines publish tested charts and images, immutable bindings, signatures and provenance. Reusing a component version with a different chart digest is forbidden.
2. Productization classifies the change using the table below. It validates the affected dependency graph, component contracts, coexistence, integrations, workload probes and recovery paths. Preserve unrelated digests and verify that unaffected deployments receive no writes or restarts.
3. Publish passing scopes in a new signed snapshot. A pending platform or accelerator cannot hold up another qualified scope. Preserve rules and inventories for unchanged scopes and bind newly qualified combinations to evidence.
4. The administrator reviews the exact change and recovery boundary. The current deployer applies only the affected deployments. Verify the workload before committing.

| Change | Publication |
| --- | --- |
| New implementation or changed chart binding | New component version. The build alone grants no installation rights. |
| Product pin, controller, shared API, runtime default or required composition changes | New product version and payload. Use an eligible z-stream for a patch, a prerelease for a managed Technology Preview refresh and a minor or major for new features or requirements. |
| Additional runtime for an existing feature (deferred) | New payload with an exact offer and qualification for the existing product version. |
| Existing pins qualify for another platform | New payload with an expanded qualification attachment and the same product digest. |
| Retire a runtime offer (deferred) | New payload closing new selections. Preserve qualified installed support, update and recovery paths. |

Security fixes retain their advisory identifiers. Verify artifacts, affected paths and recovery before publication. A [targeted fix](product-composition-and-release-metadata.md#what-must-a-maintenance-release-preserve) can reach covered sources while other affected installations await remediation. General availability requires a path for every supported source. For a version that must no longer be installed, publish a [withdrawal](product-composition-and-release-metadata.md#withdrawing-a-product-release). An early-access channel cannot admit Developer Preview software.

For the [first live POC](../pilot-proposal.md#first-live-poc), publish one pinned RHAI Inference CPU snapshot with its default predictor and separate OpenShift 4.22 and Kind qualification decisions. Rehearse maintenance and late platform qualification before stabilizing the schemas. [Offers and cross-product patches](../pilot-proposal.md#when-to-extend-the-release-model) require separate evidence.

## 22. Health, diagnosis, and support

The shared core provides one view per product composition containing:

- Installed and desired releases.
- Selected features, applicable defaults and installed runtime choices.
- Component versions, digests, support levels and health. Show the installed payload digest and the payload consulted for status. For a withdrawn version show the reason and advisory. Distinguish a missing fix from one that excludes the scope or installed source. Offer only an eligible fix. If the payload cannot be verified or the entry is missing, report withdrawal information as unknown. Leave workloads unchanged.
- Dependency and shared-service status.
- Active or failed plan stage and last checkpoint.
- CRD storage versions and webhook health.
- Finalizers and ownership conflicts.
- Endpoint and workload readiness.
- Capability alignment, drift, and overrides.

Reason codes and shared result envelopes are stable enough for automation, while readiness criteria remain product-specific. A cluster-wide `FeatureBundle` custom resource is not required. Support bundles are deterministic, redacted, scoped to the selected installation and its deployments, and contain the exact plan and release metadata needed for reproduction.

The same read-only status and diagnosis API can select a shared provider by stable provider ID without requiring the originating product to exist. An installer-managed result reports the component-release identity and advisory contact; cluster lifecycle manager; native Helm or independently reconcilable GitOps deployer identity; exact executable digests; recorded and discovered consumers; each consumer's product, payload and attachment digests and qualification scope; active lock and run; deletion policy; derived per-consumer support eligibility; health; and eligible action. A customer-owned result instead reports the external owner, provider kind and observed version, discovery and conformance evidence, consumer references, and eligible administrator action; installer component-release, deployer, Lease, run, deletion, and support-authority fields are explicitly inapplicable. A managed provider update must match the product pin and preserve every consuming feature. Cross-installation updates remain experimental. During aggregate finalization use the committed aggregate decision for the whole graph. Removal requires zero recorded and discovered consumers.

On OpenShift, every supported release includes digest-pinned product collector images that can be supplied to standard `oc adm must-gather`. The collector envelope reports product, installation, and deployment identity; exact release and artifact digests; pinned payload digest and any withdrawal warning with its source; lifecycle owner; failed stage and checkpoint; recovery class and boundary; and the eligible next action. On other Kubernetes distributions, `rhai support collect` invokes the same collector contract. Both paths collect by explicit allowlist, preserve references to customer-owned resources without copying their contents, and exclude Secrets, service-account tokens, kubeconfigs, credential-bearing logs, and secret values.

## 23. Verification strategy

The same harness tests core requests through the CLI and TUI adapters and tests direct and GitOps execution with active workloads and persisted data.

Required lanes include:

1. Fresh installation on supported Kubernetes versions and representative distributions. A ready controller with a failing workload, a wrong running digest or missing evidence must not produce a committed installation. Verify successful recovery and repeat the workload probe after installer access ends.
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
16. [Pause a writer after its Lease check](#lease-loss-and-takeover), expire its Lease and delay a workload write. Verify takeover blocks while exclusion is uncertain. Reconcile any late effect before resuming. Reject stale journal writes after the new epoch is recorded.
17. Plan corruption, plan substitution, and approval-digest mismatch rejection before cluster writes.
18. Interrupt and repeat GitOps stages. Verify prerequisite ordering, workload checks, commit and rollback with no continuously running installer.
19. Incremental releases that change one component, include only required transitive changes, leave unrelated Helm revisions, workload templates, and managed fields unchanged, and cause no unrelated restarts.
20. Verify the product pins and runtime defaults together. Reject an unpinned controller even if its chart is published.
21. Installer-managed Technology Preview prereleases and security-advisory z-streams, including recovery, targeted eligibility and the block on general availability when any supported source lacks a path.
22. A base installation with independently installed Developer Preview software present, proving that status, diagnosis, support bundles, planning, and installation records remain scoped to managed components and that the base support verdict is unchanged; the external delivery gate admits one compatible fixture and rejects a conflicting CRD, webhook, or provider before mutation.
23. Enable one feature that uses cluster-wide APIs and namespaced workloads. Render the charts together and verify each resource has one owner.
24. Enable two features that share a provider. Disable one, verify the committed installation ID and provider membership in status, then upgrade the product and probe the remaining feature. Reject incompatible API, version or ownership requirements before writes.
25. Patch one runtime default through a product release and roll back before commit while probing its peer. Verify that the peer keeps its chart revision or sync identity, pods, data and field ownership.
26. A customer-owned Gateway API provider, proving discovery, conformance, approved product-side wiring, a real request and expected response through that binding, post-install provider rotation or restart while `rhai` is absent, and provider lifecycle isolation after product rollback or removal; incompatible or unauthorized providers produce zero writes.
27. Security inspection proving that no RHAI assembly controller or residual installer-wide credential remains after the operation.
28. Reject managed provider reuse across installations before writes. Verify that products can use compatible customer-owned infrastructure without changing it.
29. Exercise [disablement and removal](#153-disablement-and-removal) in direct and GitOps modes. Check Helm stored-manifest `keep` handling, adoption or ownership cleanup, GitOps application transfer and prune exclusions, retained data and CRDs, finalizers and pre-commit recovery. Only full uninstall creates an installation tombstone. Removing an unused provider leaves every installation intact.
30. Install through both Referrers-capable and fallback-only mirrors. Verify that a complete signed payload and required content work without SBOMs or provenance files. Remove a recovery artifact and substitute a chart in separate runs. Require failure before writes.
31. Deployer ownership and drift tests proving native Helm release semantics in direct mode; one independently reconcilable GitOps Application or ApplicationSet child, tracking scope, and prune boundary per targetable deployment in GitOps mode; isolation of finite lifecycle fields; blocked cross-deployer writes; targeted sync that does not reconcile a peer; and reconciliation after post-operation drift.
32. Race two GitOps initializations and verify one journal. Block sync on missing or conflicting history, wrong cluster, stale plan, missing permissions or unfinished prerequisites. Exercise namespaced work and a cluster-scoped CRD change with an administrator or CI identity. Interrupt preparation and retry from the journal. Verify that syncing Git cannot start the runner, repeat completed work or commit, and that a wrong application revision blocks advancement.
33. Reject an invalid payload signature, a changed layer or chart and a payload requiring a newer CLI. [Exercise withdrawal](../cli/cli-walkthrough.md#check-a-withdrawn-release) before a fix, with partial coverage and with an eligible fix. Check the plan warning when changing a permitted storage setting, disabling an optional feature and re-enabling it. Check that a later scope rule blocks re-enabling it. Reject new installs, upgrade hops and OLM conversion into the withdrawn version. Verify uninstall, interrupted `forward_only` recovery and an older pinned plan. Verify a replacement CLI rejects the old key and accepts re-signed, unchanged bytes.
34. Standard OpenShift must-gather and portable support-bundle collection after injected failures, proving complete product and recovery identity plus negative disclosure checks for Secrets, tokens, kubeconfigs, credential-bearing logs, and referenced customer resources.
35. OpenShift admission under the default restricted SCC and equivalent Pod Security posture with the actual runtime service account, including arbitrary UID, seccomp, capability, and writable-path checks; any exceptional SCC is separately owned, reviewed, least-privileged, and absent when unused.
36. Real persistent-volume write, restart, upgrade, and rollback with the qualified StorageClass, access mode, topology, `fsGroup`, SELinux, snapshot, and backup contract.
37. Test declared distribution and deployer bounds, exclusions and in-range patch updates without republication. Prove Route, SCC, OLM and other OpenShift-only resources never render on xKS.
38. The exact qualified ingress path on OpenShift and xKS, including a regular-user request after install, provider and certificate rotation, upgrade, and rollback; tests cover field ownership, ReferenceGrant policy where applicable, TLS and CA ownership, DNS responsibility, and endpoint stability.
39. One artifact's OCI manifest digest traced without substitution through component build provenance, variant qualification and promotion, direct and GitOps installation records, publication, and disconnected mirroring; rebuilding or repacking after qualification is rejected.
40. In both modes interrupt upgrade A just after it commits a provider addition or removal. Expire its Leases. Verify read-only provider status shows the committed decision and identifies A. Under fresh Leases, block upgrade B with unchanged membership before workload changes or commit. Resume A, interrupt it after the list matches but before it records completion, and verify B remains blocked. Retry A twice, check for duplicate writes or lost consumers and allow B if eligible. Repeat with an uninstall tombstone and a competing provider operation. Reject deletion of an in-use provider before writes.
41. Race two products requesting one installation ID in different namespaces. Only one can reserve it. Verify consistent target selection across status, diagnosis, upgrade, removal and support collection. Ambiguous selections must block before writes.
42. Plan on cluster A, then prove direct apply, GitOps initialization and stage execution, resume, commit, and rollback all reject cluster B before Lease acquisition or any write on both OpenShift and a qualified xKS distribution, using the recorded canonical identity provider rather than context name or API URL.
43. Exercise [per-writer recovery](modular-operator-component-migration.md#17-rollback-and-commit-point) from `prepared` and mixed writer states. Inject runner loss on both sides of the source fence, during ownership transfer and during restoration. Prove restoration precedes source writes, stale transitions fail and every continuous duty stays within its declared pause bound without dual writers.
44. Interrupt a migration to multiple products before commit, immediately after commit and midway through record finalization. Interrupt rollback during source restoration. Prove commit stays fenced and `rolled_back` requires fresh source evidence. After commit verify coherent status, blocked cleanup and new operations, then finish from a clean runner without repeating deployments.

## 24. Delivery sequence

### Phase 1: isolated working variant

1. Draft the minimum release, deployment, integration and installation records for one [fixed-pin CPU installation](../pilot-proposal.md#first-live-poc). Keep the schemas provisional.
2. Implement the shared core and its structured API and event model.
3. Implement the CLI and automated contract tests.
4. Implement the TUI over the same API and events.
5. Package the feature bundles selected by the pilot as charts, contracts, and CRD artifacts.
6. Implement direct execution and rehearse GitOps rendering, journal initialization, controlled sync and idempotent administrator or CI steps with the same finite executor.
7. Implement product- and bundle-scoped status, doctor, support-bundle, and image-inventory workflows.
8. Demonstrate customer-owned provider discovery and wiring without a persistent RHAI assembly controller.
9. Demonstrate the pilot's workload probes, a fixed-pin product upgrade and a migration with its declared recovery boundary.
10. Pass the pilot's supported version, distribution, execution-mode, architecture, accelerator, and, when the release declares named profiles, product-profile matrix. Rehearse one product z-stream in which one component changes, unchanged artifact digests and workloads carry forward, one scope qualifies while another remains pending, and a later snapshot adds the second while preserving the first scope's rules and artifacts. Record exact test versions and any limits on profile coverage. Use these results and the recovery rehearsal to stabilize the baseline schemas.
11. Test payload signatures, the CLI version floor, digest verification, withdrawal visibility and recovery on connected and disconnected runs.
12. Generate or draft Phase 1 documentation with AI assistance where useful, assign an accountable reviewer, and execute every acceptance-path command and example against the referenced build.

### Phase 2: product integration

1. Complete a reviewed downstream-system inventory before implementation: accountable owners, source repositories, Konflux Application and Component objects where applicable, build pipeline inputs and outputs, signing and provenance policy, ReleasePlan and ReleasePlanAdmission or equivalent promotion authority, registry destinations, advisory flow, and artifact retention for every release, chart, image, migration, verification, and collector type.
2. Review the variant with product, support, security, certification, release engineering, and field stakeholders.
3. Onboard component repositories and pipelines to the component contract and prove that output provenance binds each exact manifest digest to its component release.
4. Integrate product assembly, scope qualification, protected signing, evidence retention, signing key rotation, withdrawals and advisory z-streams into the inventoried product release systems with named owners and fail-closed gates.
5. Land the shared core, interfaces, charts, migration artifacts, support collectors, and must-gather workflows.
6. Publish customer documentation, lifecycle policy, support policy, and disconnected content.
7. Retire old assembly paths only after parity, migration, and production-release gates pass.

The target does not retain the RHAI Operator or module operators. Any time-bounded bridge belongs to a separate release decision and must define its qualified manager graph, migration contract, exit criteria, and final removal release. The earlier [RHOAI 3.7 Hybrid Management Decision](rhoai-3.7-hybrid-management-decision.md) remains transition analysis rather than a committed release architecture.

## 25. Risks and mitigations

**CLI and TUI behavior diverges.** Keep all decisions and mutations in the shared core; test both adapters against identical request and event fixtures.

**Independent releases create unsupported skew.** Verify that every product pin, selected feature, requested move and recovery path falls within the signed rules for the installation's scope.

**Customers become integration engineers.** Let the installer resolve the supported graph from the signed payload. Keep raw chart assembly in the publisher's qualification process.

**Helm cannot manage CRD evolution safely.** Use dedicated CRD lifecycle artifacts and explicit plan stages.

**GitOps applies stages out of order.** Hold sync until prerequisites pass. Check observed sync revision and health at each handoff.

**Platform-specific behavior spreads.** Use capability contracts, small adapters, portable defaults, and conformance tests.

**An installer failure leaves ambiguous state.** Use durable journals, deterministic plans, postcondition checks, and recovery from observed cluster state.

## 26. Important open questions

1. Exact product-foundation resources, if any, required by each product composition.
2. Payload and signature wire formats, offline signature location and the product team's procedure for distributing a CLI with a replacement key.
3. How customer CI binds the reviewed Git revision to the [saved-plan digest](../cli/cli-automation-and-recovery.md#contents-and-execution).
4. Installation-state retention, archival, and support-bundle limits after the ConfigMap and Lease schemas are prototyped.
5. GitOps repository layout and how customers hold or release sync at lifecycle boundaries.
6. Standard component conditions, health checks, and support collectors.
7. Whether any release requires a time-bounded bridge and, if selected, its exit criteria and final supported release.
8. Which DSC and DSCI APIs remain as compatibility surfaces.
9. Accessibility and minimum terminal requirements for the TUI.
10. Final product, feature-bundle, and component boundaries beyond the pilot.
11. What customer need would justify independently versioned named instances or cross-product provider handoffs beyond the scope of ADR 0009?

## 27. Related documents and source material

This architecture relates to the repository documents below and consolidates findings from the listed source material:

- [OpenShift AI CLI interface](../cli/cli-interface.md)
- [RHAI terminal UI proposal](../cli/cli-tui.md)
- [Product and feature bundle pilot](../pilot-proposal.md) — Model serving on OpenShift, plus Inference serving and Agent sandboxing on xKS with installation isolation and deferred experiments.
- [ADR 0004: Define scope and ownership for product installations](../adr/0004-product-scoped-installation.md)
- [ADR 0006: Promote architecture and accelerator variants independently](../adr/0006-independent-variant-promotion.md)
- [ADR 0009: Compose products from versioned features and components](../adr/0009-product-composition-and-release-model.md)
- [Operator Migration Options](operator-migration-options.md)
- [CLI Implementation Language Decision](../adr/0007-cli-implementation-language.md)
- [Platform qualification and runtime offers](variant-promotion.md)
- [RHOAI 3.7 Hybrid Management Decision](rhoai-3.7-hybrid-management-decision.md)
- [Product composition and release metadata](product-composition-and-release-metadata.md)
- [Shared Glossary](../glossary.md)
- *OpenShift AI Installation, Upgrade & Migration Reboot*
- *OpenShift AI Modular Operator Origins and Independent Component Installation*
- *OLM and Helm Upgrade and Migration Experience*
- *Kubernetes Upgrade Resilience and Cross Distribution Portability*
