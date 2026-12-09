---
title: Red Hat AI Installer Data Storage Design
status: draft
date: 2026-12-09
role: data storage architecture proposal
---

# Red Hat AI Installer Data Storage Design

## How to review this document

Review sections 1–3 for scope, constraints, and the proposed placement of each data class. Sections 4–8 define cluster control records, artifact storage, durable publication, and execution-mode boundaries. Sections 9–12 cover security, retention, disconnected operation, and recovery. Sections 13 and 14 record rejected alternatives and important open questions.

This document is a draft proposal. It defines normative storage boundaries for the proposed architecture, but names and schemas remain subject to review. Use the [shared glossary](../glossary.md) for common terms, the [installer data overview](installer-data-overview.md) for data families and ownership, and the [data format selection](installer-data-format-selection.md) for representation decisions. The [installer architecture](../architecture/installer-architecture.md) remains the integration point for overall system behavior.

## 1. Purpose and scope

The installer needs durable state without turning the Kubernetes API into a document database or requiring a permanently running installer service. This design defines:

- Which installer data remains in the target cluster.
- Which data is stored as immutable payload artifacts.
- How cluster control records refer to those artifacts.
- How a stage becomes durable and resumable.
- How direct and GitOps execution share the same storage model.
- Required behavior for security, retention, disconnected operation, and storage failure.

This document does not define the complete field-level schemas for product releases, component contracts, plans, installation records, operation records, or evidence. It also does not move component application data, database contents, model data, or backup payloads into installer-owned storage.

It also does not create installer-owned copies of delivery artifacts that already have an authoritative immutable identity. Existing component images, SBOMs, OLM artifacts, charts, CRDs, provenance, and security data remain owned by their current producers and systems of record. New installer publications reference them by verified identity; disconnected mirroring changes location, not authority or content identity.

## 2. Design constraints

1. **Installer payloads can be large.** Plans, rendered resources, observed-state captures, evidence, logs, and support bundles can exceed Kubernetes object limits.
2. **Kubernetes API storage is shared control-plane capacity.** Installer state must not create avoidable API-server or etcd pressure.
3. **Resume cannot depend on one workstation.** Direct and GitOps operations may outlive the process that planned them.
4. **Published product identity is immutable.** Mirroring or changing a storage location cannot change verified artifact identity.
5. **Disconnected operation is a primary mode.** The design cannot depend on a Red Hat-hosted runtime service being reachable from the cluster.
6. **Operational state has multiple writers.** CLI, TUI, finite GitOps Jobs, and recovery processes require fencing and compare-and-swap updates.
7. **Sensitive values remain external.** Installer records contain Secret or credential references, not secret values.
8. **The cluster must remain diagnosable.** A small amount of current state must be readable through the Kubernetes API even when an artifact backend is temporarily unavailable.
9. **Existing delivery artifacts remain authoritative.** Installer metadata references or indexes existing artifacts instead of repackaging them as new installer payloads.

Kubernetes limits one ConfigMap's data to 1 MiB and recommends another service for larger data. See the [Kubernetes ConfigMap documentation](https://kubernetes.io/docs/concepts/configuration/configmap/). Custom resources do not remove the underlying constraint: they are Kubernetes API objects backed by etcd, which is designed for small metadata values and has a default 1.5 MiB request limit. See the [etcd system limits](https://etcd.io/docs/v3.7/dev-guide/limit/).

The design therefore uses **compact cluster control records plus immutable external payload artifacts**.

Representation must make this boundary visible. Only actual Kubernetes resources use the Kubernetes `apiVersion`, `kind`, `metadata`, and `spec` or `status` envelope. External installer data instances use their artifact type and schema version instead; serializing an external document as YAML does not make it a custom resource. The separate JSON Schema documents declare the JSON Schema dialect with `$schema` and their canonical identity with `$id`.

## 3. Storage placement

| Data | Origin | Authoritative storage | Cluster representation |
| --- | --- | --- | --- |
| Component images, existing Helm charts, CRDs, OLM bundles, SBOMs, provenance, and security artifacts | **Existing delivery** where currently produced | Existing delivery registries and evidence systems | Verified identities, digests, and locations only |
| Missing component charts, migration tools, verification tools, and support collectors | **New component delivery** | Component-owned build and delivery repositories | Verified identities and digests only |
| Product releases, variant manifests, promotions, component releases, and qualification decisions | **New installer release contract** or **Derived publication** | Signed immutable OCI artifacts | Verified identities and digests only |
| Complete plan bundle, including observations, normalized configuration, mirror mapping, and GitOps rendering metadata | **New installer runtime** | Local file during review; immutable operation artifact before durable execution | Plan digest, location, and approval binding |
| Last committed installation state | **New installer runtime** | Immutable installation-snapshot artifact plus a compact `RHAIInstallation` custom resource | Current identity, concise inventory, conditions, and artifact references |
| Current operation and run journal | **New installer runtime** | Immutable per-stage result artifacts plus a compact `RHAIOperation` custom resource | Current checkpoint, conditions, fencing metadata, and result references |
| Mutation coordination | **New installer runtime** | Kubernetes `coordination.k8s.io/v1` Lease | Holder, renewal, expiry, and fencing epoch |
| GitOps desired stages | **New installer runtime** | Git and immutable OCI artifacts | Applied stage identity and operational status |
| Existing CI, QE, build, and Product Security evidence | **Existing delivery** | Existing evidence systems or referenced immutable artifacts | Redacted summary, digest, and location when relevant |
| Installer logs, verification evidence, and support bundles | **New installer runtime** | Approved object storage or customer-selected filesystem | Redacted summary, digest, location, and retention metadata |
| Credentials and private keys | Customer or external state | Kubernetes Secret or approved external secret manager | Reference only |
| Resolution and download caches | Derived local state | Local or shared cache | Never authoritative |
| Component application data and backup payloads | Customer or component state | Component or customer storage | References and recovery evidence only |

Storage locations can change without changing a plan, release, or result identity. Every executable or evidentiary reference includes a cryptographic digest; a mutable tag, URL, or Git branch is never sufficient identity.

## 4. Cluster control records

The target cluster contains three kinds of installer control state in a designated product-management namespace.

### 4.1 `RHAIInstallation`

One versioned `RHAIInstallation` custom resource represents each managed product installation. It contains only the information needed to identify and assess the last committed state without fetching a large payload:

- Installation and canonical cluster identity.
- Product version, parent release, variant manifest, and promotion digests.
- Concise resolved-component and manager assignments.
- Configuration checksums and support-state summary.
- Current recovery class and commit-point state.
- Most recent committed plan, operation, and installation-snapshot references.
- Conditions that allow `rhai status` to report a useful summary.

The complete resolved graph, normalized configuration, detailed ownership inventory, and supporting evidence reside in the referenced immutable installation-snapshot artifact.

### 4.2 `RHAIOperation`

One versioned `RHAIOperation` custom resource represents a durable install, upgrade, migration, recovery, or uninstall run. It contains:

- Run, installation, target-cluster, and operation identity.
- Plan digest, immutable location, and approval-binding summary.
- Current stage and checkpoint.
- Required Lease names and observed fencing epochs.
- Concise precondition, postcondition, and failure conditions.
- References to immutable stage-result artifacts.
- Available resume, rollback, restore, or forward-recovery actions.
- Creation, transition, completion, and retention timestamps.

The logical run journal consists of this compact current state plus its ordered immutable stage-result artifacts. It is not one growing Kubernetes object.

### 4.3 Leases and concurrency

One native Lease protects each installation or shared-dependency mutation scope. The plan lists the required scopes. An executor acquires them in deterministic order and uses a fencing epoch to prevent a stale holder from continuing after takeover.

Updates to `RHAIInstallation` and `RHAIOperation` use `resourceVersion` preconditions. Every mutation stage and operation-record update verifies the required Leases and epochs first. Runtime component controllers cannot update installer operation records or Leases.

### 4.4 Size discipline

ConfigMaps are not used for installation records, operation journals, plans, manifests, or evidence. Custom resources are not payload containers. Each custom-resource schema must define and test a serialized size budget substantially below the Kubernetes and etcd limits before implementation is accepted. Unbounded lists, embedded logs, complete rendered resources, and arbitrary observed-state maps are prohibited.

If a concise inventory approaches its budget, the installer replaces detail with an artifact reference and stable digest. Raising an etcd or API-server limit is not a supported capacity strategy.

## 5. Operation artifact store

The shared core uses an operation-artifact-store interface rather than embedding one backend throughout planning and execution. A backend must provide:

- Immutable write by content digest.
- Read and existence verification by digest.
- Authentication and encrypted transport.
- A stable locator that can be recorded in a plan or cluster record.
- Idempotent publication and safe retry.
- Retention metadata and deletion subject to reference checks.
- Operation in the customer's connected or disconnected environment.
- Useful diagnostics without exposing credentials or sensitive URL parameters.

### 5.1 OCI backend

OCI is the preferred default for signed product artifacts and for customer-specific plan bundles, installation snapshots, rendered resources, and structured stage results. It supplies content-addressed identity, existing registry authentication, signatures, mirroring, and a natural disconnected workflow.

Existing OCI images, charts, SBOMs, provenance, and other delivery artifacts remain in their established repositories. The product release, variant manifest, component release, and plan bundle point to their existing digests. The installer publishes only the new metadata or runtime artifacts it owns; it copies existing content only as part of an explicit mirror or export operation that preserves the source identity.

Customer-specific operation artifacts use distinct media types and repositories from published product content. Write credentials are scoped to the minimum required repository. Product signatures establish Red Hat provenance; customer operation artifacts require digest integrity and may additionally use customer signing or attestations.

### 5.2 Object-store backend

An approved object-store backend supports environments where a writable OCI registry is unavailable or unsuitable, especially for large logs, verification output, and support bundles. Object keys are derived from installation, run, stage, and digest, but the digest remains authoritative. Backend versioning or write-once policy should prevent replacement at an existing immutable locator.

### 5.3 Local files

Local files are appropriate while a person or automation reviews a plan and for explicit exports. They are not sufficient for a durable operation that another process or GitOps Job must resume. Before such execution begins, the plan and required inputs must be published to a customer-controlled writable artifact store.

The first implementation does not require a central installer SQL database. Adding a database would create availability, backup, upgrade, credential, and disconnected-operation responsibilities without removing the need for cluster coordination or immutable artifacts.

## 6. Artifact model

Every installer-created immutable artifact has a versioned envelope containing:

- Schema version and artifact type.
- Subject product, installation, plan, run, and stage identifiers as applicable.
- Content digest and digests of referenced inputs.
- Producer identity and creation time.
- Sensitivity and redaction classification.
- Compression or encryption metadata when used.
- Retention class and relationships to predecessor or successor artifacts.

Large outputs are split by stage or purpose rather than appended to one monolithic journal. A stage-result artifact includes its observed preconditions, performed actions, postconditions, concise outcome, and references to separate logs or evidence. This keeps retries idempotent and limits the amount that must be downloaded for status or recovery.

## 7. Durable publication protocol

An executor advances a stage in this order:

1. Confirm all required Leases and fencing epochs.
2. Perform the planned actions and collect their result.
3. Write an immutable stage-result artifact.
4. Read it back or otherwise verify its digest and availability.
5. Atomically update `RHAIOperation` status using its `resourceVersion`, adding the result reference and advancing the checkpoint.
6. Advance to the next stage only after the cluster update succeeds.

The same order applies when publishing the complete plan before the first durable mutation and the installation snapshot before committing `RHAIInstallation`.

A failure before the cluster pointer update leaves an unreferenced artifact, not a falsely advanced operation. A retry can reuse identical content by digest. A failed compare-and-swap forces the executor to reacquire current state and fencing information before deciding whether to retry. Garbage collection may remove unreferenced artifacts only after a safety interval.

## 8. Direct and GitOps execution

Direct execution and GitOps use the same plan, custom resources, Leases, artifact envelopes, and publication protocol.

In direct mode, the shared core publishes results and advances the operation record while the invoking process holds the required Leases. In GitOps mode, Git contains the approved desired run and stage references. Finite Jobs perform lifecycle actions, publish results, and advance the operation record while fenced. A GitOps controller must not own or prune Leases, fencing epochs, observed postconditions, operation status, or result artifacts.

Git is not the run-journal backend. High-frequency operational writes, secrets, detailed logs, and mutable observations do not belong in Git. Git history can preserve approvals and desired-state promotion, while the cluster and artifact store preserve execution truth.

## 9. Security and privacy

- Plans and artifacts contain Secret references and redacted metadata, never secret values or private keys.
- Artifact-store credentials are referenced from a Kubernetes Secret or approved external secret manager and scoped to the required backend and repository.
- Cluster RBAC separates readers of installation status, executors that update operations, and administrators that manage storage credentials or retention.
- Published product artifacts require signature and digest verification. Installer-created artifacts always require digest verification; policy can additionally require signatures or attestations.
- Sensitive evidence and support artifacts use backend encryption and access controls appropriate to their classification.
- Status, events, diagnostics, and URLs must not expose credentials, signed query parameters, or sensitive customer content.
- Support collection includes only referenced artifacts allowed by the collection policy and applies redaction again at export time.

## 10. Retention and garbage collection

Retention is reference-aware rather than age-only.

- Artifacts referenced by the current `RHAIInstallation`, an active `RHAIOperation`, or an open rollback or recovery window cannot be deleted.
- Plans, stage results, installation snapshots, and evidence declare retention classes with product defaults that customers may extend where policy permits.
- Completed operation records may be summarized or removed only after required artifacts are exported or retained and no recovery guarantee depends on the record.
- Unreferenced artifacts use a grace period before deletion so failed compare-and-swap writes and delayed readers remain safe.
- Garbage collection computes a live reference set from installation and operation records before deleting installer-owned artifacts. It never deletes product artifacts, customer backups, or component application data merely because the installer no longer references them.
- Backend lifecycle rules must not be shorter than installer recovery and support obligations.

Exact retention periods and support-bundle limits remain product-policy decisions.

## 11. Disconnected operation

A disconnected environment mirrors signed product artifacts without changing their digests. Plans record verified content identities separately from resolved mirror locations.

Durable execution also requires a writable artifact destination reachable by each process or GitOps Job that may advance the run. This can be a writable repository in the disconnected registry or an approved in-environment object store. The plan bundle's mirror section includes required product artifacts and schemas but does not pre-create customer-specific run results.

If no durable writable backend exists, `rhai` may still produce and inspect a local plan. It must not claim cross-process resume or recovery guarantees, and it must not silently fall back to ConfigMaps or oversized custom resources. An execution mode whose declared recovery contract requires durable artifacts must fail before its first mutation.

## 12. Failure and recovery behavior

| Failure | Required behavior |
| --- | --- |
| Artifact store unavailable before mutation | Do not start; report the required backend and retry action |
| Artifact publication fails after a stage action | Stop before advancing the checkpoint; preserve Leases when safe, then recover from observed state and idempotent postconditions |
| Artifact verifies but operation-record update conflicts | Stop, reload the record and fencing state, and reuse the artifact only if the stage is still valid |
| Cluster record references a missing or corrupt artifact | Mark the operation degraded and block resume, commit, and destructive cleanup until the artifact is restored or an explicit recovery plan is approved |
| Unreferenced artifact remains after failure | Retain through the safety interval, then collect it if no live record references it |
| `RHAIInstallation` is deleted or damaged | Reconstruct a proposed record from the last committed installation snapshot and live discovery; require verification before accepting it as committed state |
| Artifact backend credentials expire | Leave committed cluster state readable, block artifact-dependent mutations, and report the credential reference without its value |

The compact cluster record allows basic status and recovery guidance during a backend outage. Detailed resume, rollback, or support collection can still require the referenced artifacts. The installer must distinguish those cases rather than presenting backend unavailability as product workload failure.

## 13. Rejected alternatives

### 13.1 ConfigMaps as the initial record store

Rejected because plans and journals can exceed the 1 MiB ConfigMap data limit, splitting creates non-atomic multi-object state, and it increases API-server and etcd pressure. Starting with ConfigMaps would also create a migration of installer state precisely when recovery behavior needs to be most stable.

### 13.2 Large custom resources

Rejected because CRDs add schema and API semantics, not a large-payload store. Large objects still consume API-server and etcd capacity, increase watch traffic, and approach request limits. Custom resources are retained only for compact control state.

### 13.3 Local disk as the durable authority

Rejected because another workstation, replacement process, or GitOps Job cannot reliably resume from it. Local files remain useful for review, export, and cache data.

### 13.4 Git as the complete journal

Rejected because operational updates would require frequent commits, credentials, conflict handling, and sensitive-data controls. Git remains the authority for approved desired stages, not live execution truth.

### 13.5 One append-only journal object

Rejected because its size and update contention grow with every operation. Immutable per-stage results plus a compact current pointer provide bounded writes and simpler recovery.

## 14. Important open questions

1. Which current delivery repositories and evidence systems must the installer read, and what retention or access guarantees do they provide?
2. Exact `RHAIInstallation` and `RHAIOperation` schemas, API group, versions, and serialized size budgets.
3. Which OCI artifact media types and repository layout should be standardized for plans, installation snapshots, stage results, and evidence.
4. Whether a writable OCI registry can be required in every supported environment and which object-store implementations are approved alternatives.
5. Default retention periods, orphan grace periods, and support or compliance extensions.
6. Required signing or attestation policy for customer-created operation artifacts beyond digest verification.
7. Encryption requirements for sensitive evidence when the chosen backend does not provide acceptable server-side encryption.
8. Recovery authority and approval requirements when a cluster control record or referenced artifact must be reconstructed.
9. Which status fields must remain available during artifact-backend outages.

## 15. Related documents

- [Installer data overview](installer-data-overview.md)
- [Installer data format selection](installer-data-format-selection.md)
- [Illustrative KServe data artifacts](examples/kserve/README.md)
- [Installer architecture](../architecture/installer-architecture.md)
- [CLI interface](../cli/cli-interface.md)
- [Modular-operator component migration](../architecture/modular-operator-component-migration.md)
- [RHOAI 3.7 hybrid management](../architecture/rhoai-3.7-hybrid-management-decision.md)
