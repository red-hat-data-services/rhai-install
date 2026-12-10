---
title: OpenShift AI Installer Architecture
status: draft
date: 2026-12-08
role: integrated architecture proposal
---

# OpenShift AI Installer Architecture

## How to review this document

Use the [shared glossary](../glossary.md) for project terminology. Review sections 1–6 for the problem, scope, goals, and proposed decisions; sections 7–11 for the logical design, execution model, subsystems, and authoritative artifacts; sections 12–22 for packaging and operational behavior; and sections 23–26 for verification, delivery, risks, and important open questions. The proposed decision records linked under [Related documents and source material](#27-related-documents-and-source-material) provide deeper rationale for selected topics.

## 1. Executive summary

OpenShift AI will use independently releasable Helm charts and a shared installer core to install, upgrade, configure, diagnose, and support the product. Two user interfaces sit on that core:

- A command-line interface for people, agents, scripts, CI, and GitOps workflows.
- A terminal user interface for interactive discovery, configuration, plan review, execution, progress monitoring, diagnosis, and support collection.

The CLI and TUI are thin front ends. They use the same release resolver, cluster discovery, compatibility checks, planner, migration engine, executors, health model, and installation state. An operation created in one interface can be inspected, resumed, or diagnosed in the other.

Helm is the packaging layer, not the lifecycle architecture. The complete design also includes:

- An immutable, signed parent release plus independently promoted architecture and accelerator manifests defining each installable OpenShift AI variant.
- Versioned component contracts declaring dependencies, capabilities, ownership, health, and lifecycle behavior.
- Explicit lifecycle management for CRDs, custom resources, persisted data, webhooks, and shared services.
- Deterministic plans with durable checkpoints, rollback boundaries, and audit records.
- A cluster installation record independent of Helm release metadata.
- Unified compatibility, health, diagnosis, mirroring, and support-bundle functions.

The design removes the large, permanently privileged platform operator as the required product assembler. It does not remove component controllers that provide useful runtime reconciliation. Component-specific runtime behavior remains with component-owned controllers; product assembly moves into the parent release, promoted variant, and shared installer core.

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

It describes the destination architecture. The process for extracting components from the current RHOAI modular operator and transferring live ownership is covered by the companion migration document.

## 3. Context

The current product couples several concerns:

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

Other assumptions remain true:

- Only tested combinations of component versions are supportable.
- Platform-wide configuration and shared services require clear ownership.
- CRDs, stored objects, finalizers, webhooks, data, and field ownership need deliberate lifecycle handling.
- Customers and support teams need one answer for what is installed, whether it is healthy, and whether it is supported.
- Runtime reconciliation remains valuable where a component owns long-running desired state.

The architecture therefore removes the shared process, not the product responsibilities.

## 4. Goals

The system must:

1. Provide one supported installation and lifecycle model for OpenShift and other conformant Kubernetes distributions.
2. Give the CLI and TUI equivalent functionality through one shared implementation.
3. Support people, automation, agents, CI, and GitOps through the same plan model.
4. Install a minimal core plus any supported combination of optional components.
5. Allow components to release independently while preserving one coherent product release.
6. Use elevated installation privilege only while a change is being performed.
7. Give runtime components only the permissions required for their domains.
8. Upgrade directly from each supported source state when a tested migration path exists.
9. Make workflows idempotent, observable, interruptible, and resumable.
10. Upgrade a qualified component or dependency closure without changing unrelated component revisions.
11. Preserve a defined rollback path until an explicit commit point.
12. Support connected, disconnected, proxy, FIPS, multi-architecture, and accelerator-specific environments.
13. Produce one compatibility verdict, health report, diagnostic workflow, and support bundle.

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
- Put product lifecycle logic separately into the CLI and TUI.
- Install, inventory, upgrade, diagnose, or report Developer Preview (Experimental) software. Developer Preview delivery remains outside `rhai` until the capability reaches Technology Preview and is deliberately integrated.

## 6. Architectural decisions

### 6.1 Use a shared installer core

All product lifecycle behavior resides in a reusable application core. The CLI, TUI, tests, and future interfaces call this core through a stable in-process API. They do not independently resolve releases, construct plans, invoke Helm, or interpret health.

### 6.2 Make the CLI and TUI thin adapters

The CLI translates flags, files, and standard input into core requests and renders results as text or structured data. The TUI builds the same requests through interactive forms and renders the same plans, events, and results as terminal views.

The TUI must not shell out to the CLI as its primary integration. Both front ends are distributed in one `rhai` executable, with bare `rhai` opening Home in a terminal and guided lifecycle commands opening the same Bubble Tea screens at the requested workflow.

### 6.3 Separate product assembly from runtime reconciliation

Installation, upgrade, and migration are finite administrative operations. The invoking administrator, CI identity, or GitOps controller supplies elevated privilege only while an operation is active. Long-running controllers remain only where they provide component runtime value and use scoped RBAC.

### 6.4 Preserve one product without preserving one binary

OpenShift AI retains one product version and support contract. The parent release defines the default component policy, the exact additional artifacts qualified within its compatibility envelope, and the permitted variant slots. Each promoted child materializes one slot's exact artifacts. Unchanged component digests carry forward into later z-streams.

### 6.5 Treat compatibility and ownership as data

Supported Kubernetes versions, component combinations, dependencies, architectures, accelerators, feature gates, shared-service capabilities, and resource ownership are machine-readable inputs to planning.

### 6.6 Treat migrations as workflows

CRD conversion, data migration, controller handoff, certificate rotation, and field-ownership transfer are explicit, versioned stages. They are not hidden side effects of controller startup or `helm upgrade`.

### 6.7 Prefer capability discovery to distribution detection

The portable core uses stable Kubernetes APIs and discovers required capabilities. Small profiles and adapters handle differences in gateway or ingress, identity, certificates, storage, security policy, and accelerators.

### 6.8 Implement one Go application

The installer is implemented in Go. Cobra defines the CLI command tree, flags, validation, and generated command reference. Bubble Tea v2 implements the TUI. Domain logic remains in packages that do not depend on Cobra or Bubble Tea so commands, screens, tests, and future interfaces invoke the same typed core API.

The rationale, alternatives, consequences, and reconsideration conditions are recorded in [CLI Implementation Language Decision](cli-implementation-language-decision.md).

### 6.9 Keep Developer Preview outside the installer

Developer Preview (Experimental) software is delivered and managed independently of `rhai`, as it is today. It is absent from release records, component contracts, installation records, compatibility resolution, plans, status, health, diagnosis, upgrades, rollback, mirroring, and support bundles. `rhai status` reports only the base product and installer-managed components; it neither identifies nor classifies Developer Preview software that may also be present on the cluster.

Installing Developer Preview software does not by itself change the support status of the installer-managed base installation. The Developer Preview software remains unsupported, and its own delivery mechanism and documentation own its installation, removal, diagnostics, and upgrade guidance. Installer discovery and support collection stay scoped to the managed inventory instead of scanning arbitrary namespaces for experimental software.

Integration begins no earlier than Technology Preview. At that point the component must enter a signed parent release and its promoted variants with a support level, exact artifacts, dependencies, ownership, health, lifecycle, diagnostics, and qualified transition paths. Promotion does not imply automatic adoption of an earlier Developer Preview installation. The product may require customers to remove the Developer Preview instance before upgrade, install the Technology Preview or GA version in a new namespace, or use a separately designed and qualified migration. `rhai` offers in-place adoption only when that transition is explicitly represented and tested.

### 6.10 Expose explicit configuration, not universal overrides

Every customer-relevant default is explicit and versioned, but not every default is overridable. Each component contract defines its supported configuration surface, validation constraints, and immutable security or lifecycle settings. Release records may qualify exact alternative values within that surface.

The CLI, TUI, and configuration files accept only declared configuration points. Unknown keys, protected settings, arbitrary Helm values, and values outside declared constraints are rejected before mutation. Direct changes outside the contract are treated as observed drift; the planner reports their owner and effect on support or upgrade eligibility instead of silently adopting them. A component owner can add a new supported configuration point through its normal contract, qualification, and release process.

### 6.11 Permit reviewed AI-assisted Phase 1 documentation

Phase 1 may use AI-assisted documentation to accelerate implementation and rehearsal. Generated command reference comes from the Cobra command tree where possible. Narrative guides may be AI-assisted but require an accountable owner, technical review, and a successful execution of their commands and examples against the corresponding build before acceptance.

AI assistance does not establish product behavior or support policy. The implementation, versioned schemas, release artifacts, and reviewed architecture remain authoritative. Documentation ships with the build it describes, identifies illustrative values, and is regenerated or revalidated when commands or schemas change.

## 7. Logical architecture

```text
                         Signed parent release
                         + promoted variant
                         + component contracts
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
   Platform core        Component charts       CRD and migration
   and shared services  and runtime controllers lifecycle artifacts
```

The shared core is an externalized product-assembly control plane. It is invoked when needed and does not run permanently. Durable runtime reconciliation remains in component controllers and the customer's selected GitOps system.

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
- `verified`: every selected target manager and independent workload check passed; one installation-level commit or rollback decision remains.
- `committed`: target ownership for the complete installation is final and the rollback window is closed; source cleanup may still be retryable.
- `rolled_back`: source management and the workload have been restored and verified.

Failure is an operation state, not a checkpoint. A failed run retains its last successful checkpoint and reports the actions still available from that point.

An upgrade that advertises in-place rollback also records these checkpoints:

- `prepared`: the reviewed plan, source artifacts, and any backup prerequisites are durable; target mutation has not started.
- `applied`: the target release is active, while the source remains the last committed release and can still be resumed.
- `verified`: target health and independent workload checks passed; the rollback window remains open for an explicit commit or rollback decision.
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

The detailed command contract is defined in the [OpenShift AI CLI interface](../cli/cli-interface.md). Its primary commands are:

- `rhai status` discovers installations, ownership, health, and available actions.
- `rhai doctor` diagnoses lifecycle failures without changing the cluster.
- `rhai install`, `rhai upgrade`, and `rhai migrate` construct and optionally execute lifecycle plans.
- `rhai apply PLAN` revalidates and executes an approved direct plan.
- `rhai render PLAN --output DIR` renders an approved GitOps plan.
- `rhai resume`, `rhai commit`, and `rhai rollback` act on recorded upgrade and migration runs when their recovery contracts provide those actions.
- `rhai images` produces the selected artifact inventory for disconnected mirroring.
- `rhai support-bundle collect` and `analyze` create and inspect redacted evidence.
- `rhai version` reports the build and supported artifact schemas.
- Bare `rhai` opens Home when stdin and stdout are terminals. Otherwise it prints root help and exits zero.

`install`, `upgrade`, and `migrate` accept `--dry-run` for a text or JSON preview or `--output FILE` to save a reviewable JSON plan without cluster writes. Commands support non-interactive execution, stable exit codes, versioned JSON output, explicit configuration, and idempotent reruns.

### 9.2 TUI

The TUI provides guided access to the same operations. Its primary views are:

- Cluster and installation overview.
- Target release and component selection.
- Configuration and capability validation.
- Change-plan review with affected resources and privileges.
- Live execution, checkpoint, warning, and retry status.
- Health and dependency topology.
- Diagnosis and suggested safe actions.
- Disconnected mirror selection and size estimate.
- Support-bundle creation and redaction review.

The TUI must:

- Display the exact plan identifier, canonical plan digest, and release digests used by the CLI.
- Require explicit confirmation for irreversible stages and support-status changes.
- Allow the interface to close without cancelling the cluster operation and recover or retry it through the same core behavior used by the CLI.
- Remain usable over SSH and common terminal sizes and color modes.
- Provide keyboard-only navigation and avoid using color as the sole status indicator.
- Exit with guidance to the equivalent CLI command when no interactive terminal is available.
- Never introduce a workflow or default that cannot be expressed through the core API and CLI.

### 9.3 Configuration parity

CLI flags and TUI forms produce the same versioned configuration document. Product, capability, or release selections supplied through more than one input must agree; a conflict blocks planning instead of silently choosing precedence. Omitted values retain supported installation settings where applicable and otherwise use parent and variant defaults. The schema exposes only contract-declared configuration points; explicit defaults do not imply that every internal chart or controller setting is a public override.

The resolved configuration is included in the plan with secrets represented only by references. Once saved, the plan is the authoritative input to `apply` or `render`. Both use the recorded actions.

## 10. Core subsystems

### 10.1 Release loader

- Resolves a product version, release channel, or security advisory to one immutable parent-release digest.
- Resolves the requested architecture and accelerator to one independently promoted variant manifest and promotion record under that parent.
- Verifies signatures, provenance, the parent-to-slot-to-child relationship, qualification evidence, and artifact digests.
- Accepts the connected release source or pinned local parent, variant, and promotion files while preserving the same resolved identity.
- Supports disconnected resolution through mirrored parent, variant, and promotion artifacts.

### 10.2 Discovery and inventory

- Detects Kubernetes version, APIs, architecture, security policy, and optional capabilities.
- Inventories OLM objects, Helm releases, controllers, CRDs, stored versions, custom resources, webhooks, owner references, finalizers, managed fields, persistent data, and user changes.
- Reconstructs current state from the cluster rather than trusting a previous local invocation.

### 10.3 Compatibility resolver

- Selects a supported component graph.
- Validates dependencies, conflicts, Kubernetes range, architecture, accelerator, capabilities, and support level.
- Validates bring-your-own shared services against conformance requirements.
- Calculates the smallest qualified change closure for an incremental release: directly changed components, transitively required dependencies, shared contracts, and lifecycle artifacts.
- Rejects an independently published component version unless a signed parent release permits it and the promoted child qualifies the resulting complete graph.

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

The direct executor acquires all required Leases and fencing epochs, applies CRDs and lifecycle stages through the Kubernetes API, invokes Helm in dependency order, uses stable Server-Side Apply field managers, publishes immutable stage results, and updates operation and installation records with compare-and-swap writes.

The GitOps renderer emits the same plan as pinned, staged artifacts with machine-readable promotion gates. Each stage requiring mutation or verification includes a digest-pinned Job that acquires the plan's required Leases and fencing epochs, performs only that stage, verifies its postconditions, publishes an immutable stage result, and advances the operation record. Each Job uses stage-scoped RBAC that is removed when the stage advances; no elevated installer service account remains after the operation. Rendered output never contains credentials or secret values.

### 10.7 Health and support engine

- Aggregates component health, dependencies, endpoints, migrations, CRD storage state, webhook availability, ownership conflicts, and release alignment.
- Produces stable reason codes, remediation, and redacted support bundles.

## 11. Authoritative artifacts

The design distinguishes existing delivery artifacts from new installer contracts. Component images, currently produced SBOMs, current OLM artifacts, and any existing charts, CRDs, provenance, test evidence, or support tools remain owned by their current delivery systems and are reused by immutable reference. Missing component-owned deliverables are added to component pipelines. The component release combines artifact inventory, component behavior, CRD lifecycle, and migration policy. The product release combines common product identity and source-to-target transition policy. Variant manifests, promotion records, and qualification decisions remain separate where their producers, signing authorities, or promotion cadence differ. Plan bundles, installation snapshots, operation records, and stage results are new per-installation runtime data. The [installer data overview](../data-architecture/installer-data-overview.md#21-origin-classifications) defines these origin classes.

### 11.1 Parent product release

The parent product release is the source of truth for the common meaning of a product version. It is immutable, content-addressed, signed, and distributed through OCI. Its digest is the product version's common assembly identity.

It contains:

- Unique product version, release channel, and schema version. A published product version is never repointed to a different parent.
- For each component, one default version and digest for new installations plus an exact qualified set containing that default and any permitted alternatives.
- Per-component support and test level, dependencies, conflicts, compatibility constraints, security minimums, and denied versions.
- Release reason and advisory identifiers, including installer-managed Technology Preview refreshes and security fixes where applicable.
- Supported Kubernetes ranges and required capabilities.
- Permitted architecture and accelerator variant slots and their qualification policies, without future child digests.
- Feature gates and support levels.
- Supported source releases and migration identifiers.
- A recovery contract for every supported source-to-target transition, including the recovery class, rollback boundary, retained source artifacts, compatibility requirements, backup and restore requirements, and recovery procedure.
- Platform-core and shared-service contracts.
- Health checks, support collectors, and conformance references.

An illustrative component entry is:

```yaml
productVersion: 3.8.0
components:
  mlflow:
    default:
      version: 2.15.1
      componentReleaseDigest: sha256:1515151515151515151515151515151515151515151515151515151515151515
    qualified:
      - version: 2.14.3
        componentReleaseDigest: sha256:2143214321432143214321432143214321432143214321432143214321432143
      - version: 2.15.0
        componentReleaseDigest: sha256:2150215021502150215021502150215021502150215021502150215021502150
      - version: 2.15.1
        componentReleaseDigest: sha256:1515151515151515151515151515151515151515151515151515151515151515
    constraints:
      platformAPI: v3
      minimumSecureVersion: 2.14.3
```

The schema may encode ranges for dependency solving, but only the exact version-and-component-release-digest entries are eligible for supported resolution. A component release digest identifies architecture-independent component metadata or a multi-architecture artifact; the child pins every platform-specific artifact digest. The real schema uses complete digests and machine-readable support and test metadata. A child may select only artifacts allowed by the parent and may not broaden compatibility or change the common manager graph.

### 11.2 Variant manifest

An immutable, signed variant manifest references one parent digest and one variant slot declared by that parent. It materializes the exact chart, image, controller, CRD, migration, verification, and support-collector digests for that architecture and accelerator profile, along with variant-specific platform constraints and evidence references.

Candidate children may be rebuilt while qualification is pending. Their existence does not make them installable, and the parent does not change when a candidate changes.

### 11.3 Variant promotion record

A signed, immutable promotion record binds one qualified child digest to one parent digest and variant slot. For a given parent and slot, release automation permits only one promotion. A correction after promotion requires a new z-stream.

Promotion records for different slots may be published independently. A mutable channel or availability catalog can index the promotions that currently exist, but it is discovery state rather than release identity. Plans and installation records pin the parent, variant, and promotion digests. The complete model is defined in [Independent Architecture and Accelerator Variant Promotion](independent-variant-promotion-decision.md).

### 11.4 Component contract

Every component publishes a versioned machine-readable contract declaring:

- Identity, version, artifact digests, and support level.
- Whether it is chart-only or includes a runtime controller.
- Required and optional dependencies and capabilities.
- Owned APIs, CRDs, fields, namespaces, webhooks, and cluster resources.
- User-owned and retained resources.
- Platform configuration consumed and conditions produced.
- Install, upgrade, rollback, adoption, and uninstall behavior.
- Backup, restore, and irreversible migration behavior.
- Health checks, endpoints, diagnostics, and support collectors.
- RBAC and exceptional privileges.
- Images for each architecture and accelerator.

### 11.5 Saved plan

A saved plan is a versioned, reviewable proposal. It records the operation, direct or GitOps deployer, product and installation identity, kubeconfig context and cluster identity, source and target releases, pinned artifacts, normalized configuration, current owner, required mutation-lock scopes, proposed resource actions, verification criteria, recovery class and boundary, and its canonical digest.

For migration it also records resources to preserve, ownership handoff, checkpoints, workload evidence requirements, and rollback prerequisites. Secret values are excluded.

Review and execution are bound to the canonical plan digest. In a guided session, confirmation records the digest displayed to the user. In a separated or non-interactive workflow, the approval record supplies the expected digest or a trusted signature or attestation over it. The plan's embedded digest detects accidental corruption; the independent approval binding prevents a replaced or edited plan from inheriting an earlier review.

Review the saved, redacted JSON locally. Before acting, both executors validate the plan envelope and recompute its canonical digest. `rhai apply` verifies the approval binding, acquires the required Leases and fencing epochs, rechecks live preconditions, and executes a direct plan. `rhai render` verifies the same binding before emitting a GitOps plan for review and reconciliation through Argo CD. A tampered, stale, or conflicting plan performs no writes and reports the required recovery or replan action.

### 11.6 Installation and operation records

The cluster contains three kinds of versioned state in a designated product-management namespace:

- One compact `RHAIInstallation` custom resource containing the identity and summary of the last committed product state plus immutable artifact references.
- One compact `RHAIOperation` custom resource per operation containing the plan reference, current checkpoint, concise conditions, recovery actions, and immutable stage-result references.
- One `coordination.k8s.io/v1` Lease per installation or shared-dependency scope, providing exclusive mutation rights.

These custom resources are control records, not payload stores. Complete plans, installation snapshots, rendered manifests, detailed stage results, logs, evidence, and support bundles are immutable external artifacts. ConfigMaps and oversized custom resources are not used for installer payloads. The [installer data storage design](../data-architecture/installer-data-storage-design.md) defines placement, publication, retention, and recovery behavior.

The plan identifies every installation and shared-dependency Lease required by the operation. The core acquires them in deterministic name order before mutation and releases all acquired Leases if any scope is unavailable. Acquiring a Lease uses compare-and-swap semantics to update its holder and increment a fencing epoch stored on that Lease. The holder identity, run identifier, epoch, acquisition time, renewal time, and expiry are recorded in the Lease and operation record. The holder renews each Lease while a stage runs; loss of renewal or an epoch mismatch stops the shared core before its next Kubernetes mutation. Every mutation stage and operation-record update verifies all required Leases and epochs first. Updates to the installation and operation records use Kubernetes `resourceVersion` preconditions; a conflicting update stops the operation instead of being overwritten.

A replacement process may take an expired Lease only after inventorying live state and reconciling it with the last durable journal step. A stale process whose Lease or epoch no longer matches must stop before another mutation. Runtime component controllers cannot update installer Leases, operation records, or result artifacts.

Together, the installation and operation records expose:

- Product version, release channel, applicable advisory identifiers, parent-release digest, normalized variant identifier, variant-manifest digest, and promotion-record digest.
- Selected component versions, support levels, configuration checksums, and artifact digests.
- Installation mode and GitOps ownership.
- Current and last completed plan identifiers and canonical digests.
- Operation checkpoint, recovery class, rollback boundary, and commit-point state. Migration uses `prepared`, `adopted`, `verified`, `committed`, and `rolled_back`; an in-place upgrade uses `prepared`, `applied`, `verified`, `committed`, and `rolled_back`.
- Stable field-manager identities and ownership-transfer metadata.
- Declared configuration overrides, their validation classification, and resulting support status.

Discovery reconciles this state with observed cluster resources before every mutation. The logical run journal consists of bounded operation control state plus ordered immutable stage-result artifacts rather than unbounded command logs in the Kubernetes API. It is operational state rather than an audit archive; completed runs are retained, summarized, or collected according to policy without changing the last committed installation record.

### 11.7 CRD lifecycle metadata

CRDs are versioned product APIs, not ordinary chart templates. A component owning CRDs publishes schemas, conversion requirements, storage-version migration, and compatibility metadata in the CRD lifecycle section of its component release.

The core applies CRD changes as explicit plan stages. It does not depend on Helm's `crds/` upgrade behavior.

## 12. Packaging and component model

The product uses independent Helm charts assembled by the parent release and promoted variant:

- A platform-core chart provides the smallest common product resources.
- Shared-service charts supply capabilities OpenShift AI owns.
- Component charts install workloads and any component-owned runtime controllers.
- Adapter charts integrate provider- or distribution-specific capabilities without forking portable components.

The parent release and promoted child, not an umbrella chart, are the authoritative composition mechanism. A generated convenience chart may exist but must not create a second version or dependency model.

One portable controller codebase and one primary chart per component are the default. A separate chart or controller requires a documented semantic, security, ownership, certification, or release-lifecycle boundary.

## 13. Shared services and minimal core

The platform core owns only cross-component responsibilities that cannot be assigned cleanly to a component or external provider. Candidates include:

- Product installation identity and release inventory.
- Common namespaces, labels, and support metadata.
- Platform configuration contracts.
- Shared trust and certificate inputs.
- Baseline network policy.
- Common health and diagnostic registration.

Gateway, authentication, monitoring, certificate issuance, queueing, service mesh, and other shared capabilities are not assumed implicitly. Each has a versioned consumer contract, an optional supplied implementation, external-provider discovery and conformance, a single lifecycle owner, and required health information.

The exact minimal core is an early phase-1 decision. It must remain small enough that installing one optional component does not pull every product image or permission.

## 14. Direct and GitOps modes

Both modes share release resolution, discovery, validation, planning, health, and installation state.

### 14.1 Direct mode

Guided execution reviews a plan and confirms it in one session. Automated or separately reviewed execution saves the same plan and passes it to `rhai apply`. The core acquires all required Leases and fencing epochs, rechecks live state, applies each stage, waits for its postconditions, records the checkpoint, and advances. The current user identity supplies install privilege; no installer credential is retained.

### 14.2 GitOps mode

`rhai render` turns an approved GitOps plan into immutable, digest-pinned stage bundles for Git or OCI. Git contains the desired run identifier, plan digest, and currently approved stage. A GitOps system applies that stage. Its stage Job becomes the finite checkpoint writer, holds the required Leases while mutating, verifies postconditions, and exits.

Advancing or committing is a reviewed Git change that requires passing prerequisite journal results. Rollback is also a reviewed stage change and may start from an eligible failed or interrupted checkpoint after checking its recovery prerequisites. Both actions are bound to the same run and plan digest. The CLI, TUI, CI, or an agent may prepare and review those changes, but none must remain running while the GitOps controller and stage Job converge.

Leases, fencing epochs, and observed operation-record fields are operational state, not Git desired state. The rendered GitOps application must exclude them from pruning and drift overwrite while still allowing the stage Job to create and update them through the Kubernetes API.

Imperative work is represented as explicit, signed, idempotent Jobs or component migration commands with durable results. It is not hidden in opaque Helm hooks.

Both modes must converge on equivalent resources, installation records, field ownership, and support status.

## 15. Fresh installation and upgrade

### 15.1 Fresh installation

1. Resolve and verify the target parent release, variant manifest, and promotion record.
2. Discover cluster version, APIs, architecture, security constraints, and capabilities.
3. Resolve components and shared-service providers.
4. Validate support, configuration, RBAC, storage, networking, certificates, images, and capacity.
5. Present and approve a deterministic plan.
6. Install or validate platform core and shared capabilities.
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
11. Stop at `verified` for an explicit commit or rollback decision when in-place rollback is supported.
12. On commit, update the product release and resolved component inventory in the installation record and remove obsolete artifacts.

## 16. Rollback and recovery

Rollback is defined by the source-to-target recovery contract and each plan stage, not as a blanket `helm rollback` promise. Every supported transition declares one of these recovery classes:

- `in_place`: the previous manager or release can resume against the current cluster state without restoring application data.
- `restore`: recovery requires a tested backup restore. The plan states the recovery point objective, recovery time objective, data that may be lost, and exact restore procedure.
- `forward_only`: rollback is unsafe after a declared irreversible boundary. The plan identifies that boundary and the tested forward-recovery procedure.

The plan and both interfaces show the class, boundary, retained artifacts, compatibility requirements, and available recovery command before approval and throughout execution. A transition must not be described simply as “rollback supported” when its actual recovery class is `restore` or `forward_only`.

A supported direct OLM-to-installer migration must be `in_place` from `prepared` through `verified`: it restores the pinned OLM source as the manager, preserves customer data and stable endpoints, and proves source reconciliation before reporting `rolled_back`. Irreversible migration work is post-commit cleanup. A path that cannot meet this condition is not offered as a direct reversible migration.

For a product release upgrade, `in_place` is the preferred class. The source and target must satisfy the declared compatibility window—normally target and immediately previous release—through verification. Source controllers and artifacts remain available, and the source stays the last committed release, until an explicit upgrade commit. A weaker `restore` or `forward_only` transition is permitted only when the release record declares it, qualification exercises it, and the administrator explicitly approves the data-loss or forward-recovery boundary.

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

- Install privilege comes from the invoking user, CI identity, or GitOps controller and exists only during a change.
- Each runtime controller has its own service account and least-privileged RBAC.
- Platform-core permissions are not a union of every optional component's permissions.
- Privileged or host-level integrations are separate opt-in modules.
- Release records, charts, images, and migration artifacts are verified by signature and digest.
- Saved-plan approvals are bound to the canonical plan digest; edited or substituted plans cannot reuse an earlier approval.
- Plans disclose cluster-scoped changes and exceptional privileges before execution.
- Secrets are passed by reference and redacted from events, records, and bundles.
- Network contracts support default-deny policy.

## 19. Portability

The default is one controller codebase, one custom API family where needed, and one primary chart per component.

Variation belongs in small values profiles, capability-gated templates, provider interfaces, adapter charts, and thin marketplace wrappers. A separate controller or chart is justified only when reconciliation semantics, security boundaries, lifecycle ownership, certification, or release cadence materially differ.

Portability testing covers behavior, upgrades, policy, storage, and traffic, not merely successful installation.

## 20. Disconnected operation

The core calculates the transitive artifact set for the chosen release, components, platform, architectures, accelerators, and migration path. It mirrors only that set, including the parent release, selected variant manifest, promotion record, signatures, charts, images, CRD artifacts, migration artifacts, and support collectors.

References are resolved through a recorded mirror mapping without changing the verified artifact identity. Preflight proves that all required digests are available before mutation.

## 21. Incremental releases

An OpenShift AI release is assembled rather than rebuilt monolithically. This process applies only to components managed by `rhai`; Developer Preview software remains outside product assembly.

1. A component pipeline builds, signs, scans, and tests its artifacts.
2. Contract tests validate the component independently.
3. Release assembly updates that component in a candidate parent release and computes the transitive compatibility closure.
4. The parent receives a new immutable product version: a new z-stream for a security fix, or a new prerelease version for an installer-managed Technology Preview refresh.
5. Candidate variant manifests materialize the exact artifacts for each permitted architecture and accelerator slot.
6. Product CI tests each candidate graph, affected upgrade and rollback paths, changed component workloads, and integration boundaries with unchanged dependents.
7. Unchanged versions and digests carry forward, and qualification proves that the installer neither applies nor restarts them.
8. Each variant receives its own signed promotion record when its required lanes pass; other variants may remain pending.
9. The immutable parent plus one promoted child defines an installable product variant.

This mechanism supports installer-managed Technology Preview refreshes and urgent security fixes without rebuilding or upgrading the entire product. The parent identifies the reason, channel, advisory, directly changed components, transitive closure, and unchanged inventory. Security fixes ship in z-stream releases. A security fix may use an accelerated qualification policy, but it does not bypass dependency resolution, artifact verification, recovery classification, or the required affected-path tests. An `early-access` channel, if retained as a release-channel name, contains only components integrated at Technology Preview or later; it never imports Developer Preview software into installer management.

Each product release defines a component compatibility envelope. The default exact version and digest are used for a new installation, while an existing qualified version may be retained during upgrade. Version ranges express compatibility constraints but do not admit untested future artifacts; support requires an exact version and digest on the release record's qualified allowlist. If a customer independently installs a qualified component artifact, the installer may validate and retain it, but it records the target product release only after the complete observed graph satisfies that release and passes verification.

Membership in each component's qualified set is necessary but not sufficient. The resolved graph must also satisfy cross-component constraints and the release's qualification policy; qualification does not imply that every Cartesian combination of listed component versions was tested. The release record links the default graph, each permitted alternative, and any dependent combinations to their test evidence and support level.

The supported unit remains an immutable product release, not an arbitrary set of component versions chosen at install time. A raw component artifact cannot enter supported state until a product release qualifies it. Expanding an envelope requires a new product version and release record; it never silently changes the meaning of an existing release. If a component change requires a shared API, CRD, service, or dependent component change, those artifacts join the closure and the plan explains why.

Independent builds do not permit unqualified combinations to be published. Product communication qualifies availability by variant; an absent promotion means that product version is not yet available for that architecture and accelerator slot.

## 22. Health, diagnosis, and support

The shared core provides one product view containing:

- Installed and desired releases.
- Component versions, digests, support levels, and health.
- Dependency and shared-service status.
- Active or failed plan stage and last checkpoint.
- CRD storage versions and webhook health.
- Finalizers and ownership conflicts.
- Endpoint and workload readiness.
- Capability alignment, drift, and overrides.

Reason codes and schemas are stable enough for automation. Support bundles are deterministic, redacted, and contain the exact plan and release metadata needed for reproduction.

## 23. Verification strategy

The same harness tests core requests through the CLI and TUI adapters and tests direct and GitOps execution with active workloads and persisted data.

Required lanes include:

1. Fresh installation on supported Kubernetes versions and representative distributions.
2. Previous and oldest supported releases to the target.
3. OLM installation to the new model.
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
22. A base installation with independently installed Developer Preview software present, proving that status, diagnosis, support bundles, planning, and installation records remain scoped to managed components and that the base support verdict is unchanged.

## 24. Delivery sequence

### Phase 1: isolated working variant

1. Finalize minimal-core, product-release, variant-manifest, promotion-record, component-release, plan-bundle, and installation-record schemas.
2. Implement the shared core and its structured API and event model.
3. Implement the CLI and automated contract tests.
4. Implement the TUI over the same API and events.
5. Package platform core and representative components as charts and CRD artifacts.
6. Implement direct and GitOps execution.
7. Implement status, doctor, support-bundle, and image-inventory workflows.
8. Demonstrate new-model upgrade and modular-operator migration.
9. Demonstrate the verification matrix, component compatibility envelopes, and incremental z-stream releases.
10. Generate or draft Phase 1 documentation with AI assistance where useful, assign an accountable reviewer, and execute every acceptance-path command and example against the referenced build.

### Phase 2: product integration

1. Review the variant with product, support, security, certification, and field stakeholders.
2. Onboard component repositories and pipelines to the component release contract.
3. Integrate release assembly into the product release process.
4. Land the shared core, interfaces, charts, migration artifacts, and support workflows.
5. Publish customer documentation and support policy.
6. Retire old assembly paths only after parity and migration gates pass.

The thin meta-operator plus independent module operators remains a valid transition architecture while component contracts and migration machinery mature.

RHOAI 3.7 uses this transition architecture for both fresh installations and upgrades: migrated components use the new installer path while the RHOAI modular operator continues managing the remaining components. The implications and release gates are recorded in [RHOAI 3.7 Hybrid Management Decision](rhoai-3.7-hybrid-management-decision.md).

## 25. Risks and mitigations

**CLI and TUI behavior diverges.** Keep all decisions and mutations in the shared core; test both adapters against identical request and event fixtures.

**Independent releases create unsupported skew.** Use immutable parent releases, promoted variant manifests, constraint resolution, contract tests, and product-level qualification.

**Customers become integration engineers.** Keep the parent release, promoted variant, and installer as the supported assembly layer; raw independent charts are not the primary workflow.

**Helm cannot manage CRD evolution safely.** Use dedicated CRD lifecycle metadata within the component release and explicit plan stages.

**GitOps applies stages out of order.** Emit separate immutable stages with promotion gates and observable postconditions.

**Platform-specific behavior spreads.** Use capability contracts, small adapters, portable defaults, and conformance tests.

**An installer failure leaves ambiguous state.** Use durable journals, deterministic plans, postcondition checks, and recovery from observed cluster state.

## 26. Important open questions

1. Exact resources and capabilities in the minimal platform core.
2. Parent-release, variant-manifest, promotion-record, and component-contract schemas and signing authority.
3. Accepted non-interactive approval attestations, trust roots, and the exact CLI syntax for supplying an expected plan digest.
4. Exact installation and operation schemas, cluster-object size budgets, retention periods, approved artifact-store backends, and support-bundle limits.
5. GitOps repository layout, approval integration, and garbage collection for completed stage Jobs and RBAC.
6. Standard component conditions, health checks, and support collectors.
7. Supported transition period for the thin meta-operator.
8. Which DSC and DSCI APIs remain as compatibility surfaces.
9. Accessibility and minimum terminal requirements for the TUI.

## 27. Related documents and source material

This architecture relates to the repository documents below and consolidates findings from the listed source material:

- [OpenShift AI CLI interface](../cli/cli-interface.md)
- [RHAI terminal UI proposal](../cli/cli-tui.md)
- [Installer data overview](../data-architecture/installer-data-overview.md)
- [Installer data format selection](../data-architecture/installer-data-format-selection.md)
- [Installer data storage design](../data-architecture/installer-data-storage-design.md)
- [OpenShift AI Helm transition pilot](../pilot-proposal.md)
- [CLI Implementation Language Decision](cli-implementation-language-decision.md)
- [Independent Architecture and Accelerator Variant Promotion](independent-variant-promotion-decision.md)
- [RHOAI 3.7 Hybrid Management Decision](rhoai-3.7-hybrid-management-decision.md)
- [Shared Glossary](../glossary.md)
- *OpenShift AI Installation, Upgrade & Migration Reboot*
- *OpenShift AI Modular Operator Origins and Independent Component Installation*
- *OLM and Helm Upgrade and Migration Experience*
- *Kubernetes Upgrade Resilience and Cross Distribution Portability*
