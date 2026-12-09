---
title: Shared Glossary
status: draft
date: 2026-12-08
role: shared terminology
---

# Shared glossary

This glossary defines terms used across the draft architecture, decision records, interface proposals, walkthroughs, and pilot material. Specialized documents may add narrower terms but should not redefine these. Reviewers should flag ambiguous uses of **release**, **owner**, **manager**, **rollback**, or **supported**.

## Usage conventions

- Use **parent product release**, **variant manifest**, or **promotion record** instead of the unqualified word *release* when artifact identity matters.
- Use **product version** for the customer-visible version and a **digest** for immutable artifact identity.
- Use **manager** for software that controls lifecycle state, **deployer** for the mechanism applying a plan, and **field manager** for Kubernetes Server-Side Apply ownership.
- Use **rollback**, **restore**, and **forward recovery** only according to the declared recovery class.
- A walkthrough or fixture is **illustrative** unless a proposed interface or architecture document explicitly makes the behavior part of its contract.

## Terms

### Accelerator variant

A materialized product variant for an accelerator family or stack, such as NVIDIA. It is identified by a variant slot and may also constrain CPU architecture, drivers, operators, and component artifacts.

### Architecture variant

A materialized product variant for one CPU architecture or an explicitly supported architecture set, such as `amd64` or `arm64`. In this repository, *architecture* means CPU instruction-set architecture unless the text says *system architecture*.

### Artifact store

A customer-controlled durable backend for immutable installer payloads such as plans, installation snapshots, stage results, evidence, and support bundles. Supported backends can include OCI registries and approved object storage; cluster control records refer to artifacts by location and digest.

### Assembly identity

The immutable digest of the parent product release. All promoted variants of one product version share this common identity while retaining their own variant and promotion digests.

### Attestation

A verifiable claim binding a typed statement, such as provenance, qualification, promotion, approval, or test results, to one or more immutable subjects. A valid signature proves who made the claim and that it was not changed; trust policy still determines whether the claim is sufficient.

### Capability

A customer-selectable product function, such as model serving. A capability can require one or more components and shared services. It is part of the public selection model; it is not necessarily a one-to-one alias for a chart or controller.

### Channel

A mutable discovery label, such as `stable` or `early-access`, that helps locate candidate product versions. A channel is not immutable release identity and must resolve to pinned parent, variant, and promotion digests before planning.

### Checkpoint

A durable, verified operation milestone recorded in a run journal. Migration uses `prepared`, `adopted`, `verified`, `committed`, and `rolled_back`; an in-place upgrade uses `prepared`, `applied`, `verified`, `committed`, and `rolled_back`.

### Commit point

The explicit operation boundary after which the target becomes the last committed product state and the advertised pre-commit in-place rollback window closes. Post-commit cleanup may remain retryable.

### Compatibility envelope

The parent product release's default component release and exact additional component version-and-digest entries qualified for that product version, together with cross-component constraints, security floors, denied versions, and test evidence. Membership of individual components is necessary but may not be sufficient for the complete graph.

### Compatible

Able to satisfy declared API or dependency constraints. Compatibility alone does not mean the exact artifact or complete component graph is qualified or supported.

### Component

An independently owned product building block with a versioned component release. A component may be a chart-only workload, contain a scoped runtime controller, wrap an existing operator, or provide a shared platform service.

### Component contract

The lifecycle-policy section of a component release, describing dependencies, capabilities, configuration surface, ownership, RBAC, health, lifecycle, diagnostics, and recovery behavior. It is not a separately published top-level artifact.

### Component release

One immutable, signed publication for one component version. It combines exact artifact inventory, the component contract, CRD lifecycle metadata where applicable, and migration and recovery behavior under one component-build and signing boundary.

### Configuration

Versioned customer intent accepted by the supported product configuration surface. Explicit defaults are not automatically overridable. Unknown keys, protected settings, arbitrary chart values, and out-of-policy values are not supported configuration.

### Context

The kubeconfig context used to locate and authenticate to a target cluster. A saved plan records both the selected context and canonical cluster identity so execution can detect accidental retargeting.

### Developer Preview

Experimental software delivered outside `rhai`. It is absent from installer release artifacts, plans, installation records, status, upgrades, diagnostics, and support bundles. Its presence does not by itself change the support status of the installer-managed base installation.

### Deployer

The mechanism responsible for applying an approved plan. The proposed deployers are direct execution by `rhai` and staged reconciliation through a GitOps system such as Argo CD.

### Direct mode

Execution in which the approved `rhai` plan directly calls the Kubernetes API and Helm while holding the required Leases and fencing epochs.

### Field manager

The stable identity recorded by Kubernetes Server-Side Apply for ownership of resource fields. A component manager, installer stage, and GitOps controller must not compete for the same managed fields.

### Forward recovery

A tested recovery action that advances from a failure because returning to the source state is unsafe. A `forward_only` transition identifies the irreversible boundary and the required forward action before mutation.

### GitOps mode

Execution in which `rhai` renders immutable, digest-pinned stages and a GitOps controller reconciles them. Finite stage Jobs perform gated lifecycle actions and write durable results; the CLI or TUI does not need to remain running.

### Helm release

Helm's stored instance of a chart in a cluster, with a release name, namespace, revision, values, and status. It is distinct from an OpenShift AI product version, parent product release, or component release.

### Hybrid component graph

One qualified product installation in which different components have different declared managers. RHOAI 3.7 is proposed to use one hybrid graph for both fresh installation and upgrade.

### Illustrative

Useful for demonstrating or rehearsing proposed behavior but not authoritative. Walkthrough commands, fixture names, screenshots, digests, versions, and output are illustrative unless incorporated into a proposed contract elsewhere.

### Installation

One managed instance of the product on a cluster. Its installation record identifies the committed product version, promoted variant, selected capabilities, resolved components, managers, configuration, deployer, and recovery state.

### Installation record

Compact versioned cluster state containing the identity and summary of the last committed product state plus references to immutable installation artifacts. It is independent of Helm release metadata and is not a container for large plans, manifests, or evidence.

### Manager

The controller or lifecycle mechanism responsible for the desired state of a component or resource. Examples include the RHOAI modular operator, a component-owned controller, or installer-managed chart lifecycle. Manager assignment is distinct from the deployer applying a plan.

### OCI artifact

A content-addressed object packaged and distributed using the Open Container Initiative image and distribution specifications. Its descriptor identifies the media type, digest, and size; an RHAI-specific payload schema defines its lifecycle meaning.

### OLM

Operator Lifecycle Manager, the cluster subsystem that installs and upgrades operators through catalogs, Subscriptions, InstallPlans, and ClusterServiceVersions. Removing RHOAI's use of OLM does not remove cluster OLM or affect unrelated operators.

### OLM-managed component

A component whose lifecycle remains under the RHOAI modular operator installed and upgraded through OLM.

### Operation record

Compact versioned cluster state for one install, upgrade, migration, recovery, or uninstall run. It identifies the plan, current checkpoint, fencing state, concise conditions, recovery actions, and immutable stage-result references. Together with those result artifacts, it forms the logical run journal.

### Parent product release

The immutable, signed artifact defining the common meaning of one product version: component compatibility envelopes, manager assignments, recovery contracts, support policy, and permitted variant slots. Its digest is the assembly identity. It deliberately does not contain future child digests.

### Plan

A versioned, reviewable proposal produced from normalized configuration, a pinned target release and variant, and observed cluster state. It contains exact actions, artifacts, ownership changes, checks, recovery boundaries, and a canonical digest. A plan is not authorization by itself.

### Plan bundle

The immutable artifact containing one plan together with its captured observations, normalized configuration, mirror mapping, and GitOps rendering metadata. These remain distinguishable sections but share one operation identity, digest, retention policy, and publication boundary.

### Plan digest

The canonical digest of the executable content of a plan. Interactive confirmation or an independent approval attestation binds authorization to this exact digest. Any executable change requires review of a new digest.

### Product

The supported OpenShift AI assembly presented to customers, rather than an individual component, chart, controller, or operator.

### Product version

The customer-visible immutable version, such as `3.8.0`, assigned to one parent product release. Availability of that version is qualified by architecture and accelerator variant; a product version alone is not a complete installable identity.

### Promotion record

An immutable, signed artifact binding one qualified variant-manifest digest to one parent product release and one permitted variant slot. Correcting a promoted variant requires a new product z-stream.

### Qualified

Included by exact identity in the applicable parent and promoted variant and backed by the required evidence for its declared support level. A qualified component combination must also satisfy all graph-wide constraints.

### Recovery class

The declared guarantee for one source-to-target transition:

- `in_place`: the pinned source can resume without restoring application data before commit.
- `restore`: recovery requires a tested backup restore with stated recovery objectives and possible data loss.
- `forward_only`: rollback is unsafe after the declared boundary and a tested forward action is required.

### Release record

An umbrella phrase for signed release metadata. Use the precise terms **parent product release**, **variant manifest**, and **promotion record** whenever identity or mutability matters.

### RHOAI modular operator

The existing OpenShift AI product operator that assembles and reconciles multiple components. During the proposed transition it remains installed for components still assigned to it and relinquishes migrated component groups without deleting retained customer state.

### Rollback

An operation that returns management and workload behavior to the pinned source state within an advertised rollback window. It is not synonymous with `helm rollback` and does not describe restore-based or forward-only recovery.

### Run

One durable execution of an approved plan. A run has an identifier, journal, state transitions, checkpoints, evidence, Lease fencing information, and final outcome. A plan may be reviewed before a run exists.

### Run journal

The durable operational history of a run, consisting of the compact operation record and ordered immutable stage-result artifacts. It is not a single growing ConfigMap or custom resource and is distinct from an unlimited audit or command log.

### Shared installer core

The UI-independent application logic used by the CLI, TUI, tests, direct executor, and GitOps renderer for discovery, compatibility, planning, approval, execution, recovery, health, and support.

### Shared service

A product or customer-provided capability consumed by multiple components, such as identity, certificates, gateways, storage, or observability. It has one declared lifecycle owner and explicit consumer contracts.

### Software bill of materials

A standard inventory of software and related supply-chain information, such as an SPDX or CycloneDX document. An SBOM is evidence about artifact contents; it is not the qualified product graph or a declaration of lifecycle support.

### Source and target

The source is the last committed product state from which an operation starts. The target is the pinned proposed state. During verification the source remains committed until an explicit commit point makes the target authoritative.

### Support level

The declared product status of an exact component or capability, such as Technology Preview or General Availability, together with the applicable support policy. Support level is recorded separately from health and compatibility.

### Technology Preview

The earliest phase at which a capability may enter `rhai`. Installer integration requires signed release metadata, explicit ownership, lifecycle, diagnostics, qualification, and a defined entry path from any earlier Developer Preview installation.

### Variant manifest

An immutable, signed child of one parent product release. It materializes exact platform-specific charts, images, controllers, lifecycle artifacts, constraints, and evidence for one permitted architecture and accelerator slot. A candidate is not installable until a promotion record binds it.

### Variant slot

A normalized architecture and accelerator coordinate permitted by a parent product release, such as `linux-amd64-cpu` or `linux-amd64-nvidia`. Adding an unanticipated slot requires a new parent and product version.

### Workload verification

An independent check that customer-visible behavior still works, such as deploying a model and receiving the expected prediction. It is reported separately from platform readiness and component health.

### Z-stream

A product patch release, such as `3.8.1`, used for security fixes and corrections to already promoted artifacts without changing the meaning of an earlier product version.
