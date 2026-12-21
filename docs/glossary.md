---
title: Shared Glossary
status: draft
date: 2026-12-15
role: shared terminology
---

# Shared glossary

This glossary defines terms used across the draft architecture, decision records, interface proposals, walkthroughs, and pilot material. Specialized documents may add narrower terms but should not redefine these. Reviewers should flag ambiguous uses of **release**, **owner**, **manager**, **rollback**, or **supported**.

## Usage conventions

- Name the **product**, **payload**, **qualification attachment** and **qualification scope** when identifying what was reviewed or installed.
- Use **component release** for an independently published component and **product release** for the qualified, tested, supported customer assembly. Do not use unqualified *release* when that distinction matters.
- In release metadata a [runtime](#runtime) is a component in a declared role. Use [companion](#companion) for a controller that performs an ongoing product duty.
- Use **promotion** for publishing a qualified choice in a new signed snapshot. A platform or accelerator variant describes a target scope.
- Use **product version** for the customer-visible version and a **digest** for immutable artifact identity.
- Use **manager** for software that controls lifecycle state, **deployer** for the mechanism applying a plan, and **field manager** for Kubernetes Server-Side Apply ownership.
- Use **rollback**, **restore**, and **forward recovery** only according to the declared recovery class.
- A walkthrough or fixture is **illustrative** unless a proposed interface or architecture document explicitly makes the behavior part of its contract.

## Terms

### Accelerator variant

A supported accelerator set such as NVIDIA only or NVIDIA and AMD together. The combined set needs its own qualification.

### Architecture variant

A CPU platform such as `linux/amd64` or `linux/arm64` listed for a product version in the signed payload. At least one scope qualifies there. Check the attachment for the exact accelerator set.

### Assembly identity

The product digest shared by snapshots that reference the same product version. Each installed selection also records its qualification and executable digests.

### Capability

An implementation or environmental function supplied by a component, shared service, platform, or external provider, such as certificate issuance, Gateway API, object storage, or workload queueing. A feature bundle or component may require one or more capabilities. A capability is not necessarily customer-selectable and is not a one-to-one alias for a chart, controller, or provider.

### Channel

A mutable discovery label, such as `stable` or `early-access`, that helps locate candidate product versions. A channel is not immutable release identity and must resolve to a pinned signed payload, product and applicable scope rules before planning.

### Checkpoint

A durable, verified operation milestone recorded in a run journal. Migration uses `prepared`, `adopted`, `verified`, `committed`, and `rolled_back`; an in-place upgrade uses `prepared`, `applied`, `verified`, `committed`, and `rolled_back`.

### Commit point

The explicit operation boundary after which the target becomes the last committed product state and the advertised pre-commit in-place rollback window closes. Post-commit cleanup may remain retryable. A qualified conversion can open a separate return window.

### Conversion return

A newly reviewed reverse handoff to the pinned OLM source after a management conversion commits. It preserves workloads and accepted writes. Eligibility ends at the earlier of the next state-changing Helm operation and the end of the qualified support period. Reads and no-ops leave it open. [ADR 0005](adr/0005-same-minor-olm-helm-conversion.md)

### Companion

A small controller shipped beside a component for one named continuous product-domain duty that cannot be maintained by Kubernetes built-ins, customer GitOps, or finite lifecycle stages. A companion is optional, has declared resource and field ownership with narrowly scoped RBAC, never installs or upgrades another controller or product, never sequences upgrades, owns no customer infrastructure, and connects to no `FeatureBundle` custom resource. See [ADR 0003](adr/0003-helm-orchestration-and-journal.md) and [ADR 0004](adr/0004-product-scoped-installation.md).

### Compatibility envelope

The choices and changes permitted for a product in a qualified scope. The publisher must support every combination allowed together in that scope. Eligibility in two single-accelerator scopes cannot establish support for a mixed scope.

### Compatible

Able to satisfy declared API or dependency constraints. Compatibility alone does not mean the exact artifact or complete component graph is qualified or supported.

### Component

An independently owned product building block with a versioned component contract. A component may be a chart-only workload, include a narrowly scoped domain controller, wrap an existing operator, or provide a shared platform service.

### Component contract

Versioned metadata for immutable build inputs, chart bindings, dependencies, capabilities, configuration, ownership, RBAC, health, lifecycle, diagnostics and recovery. The selected qualification binds the executable inventory to these inputs.

### Component release

An independently versioned implementation with immutable chart bindings. A product can bind it as a component or default runtime. The deferred offer design also permits an additional version for an existing runtime role.

### Configuration

Versioned customer intent accepted by the supported product configuration surface. Explicit defaults are not automatically overridable. Unknown keys, protected settings, arbitrary chart values, and out-of-policy values are not supported configuration.

### Customer-owned integration

A product connection to infrastructure whose lifecycle remains under the cluster administrator or another declared owner. `rhai` may discover, validate, render, or apply the product-side binding with approval, but the product does not silently adopt the provider. Gateway API implementations, ingress, identity, storage, certificates, and observability are customer-owned by default.

### Context

The kubeconfig context used to locate and authenticate to a target cluster. A saved plan records both the selected context and canonical cluster identity so execution can detect accidental retargeting.

### Coordination chart

A small chart that renders a genuinely inseparable lockstep group as one deployment. It is the narrow exception to the independently targetable deployment rule, justified by a shared owner, release cadence, compatibility boundary, health boundary, targeting boundary, and recovery boundary — never a product- or feature-bundle-level composition mechanism. See [ADR 0003](adr/0003-helm-orchestration-and-journal.md).

### Developer Preview

Experimental software delivered outside `rhai`. It is absent from installer release artifacts, plans, installation records, status, upgrades, diagnostics, and support bundles. Its presence does not by itself change the support status of the installer-managed base installation.

### Deployer

The mechanism responsible for applying an approved plan. The proposed deployers are direct execution by `rhai` and staged reconciliation through a GitOps system such as Argo CD.

### Dependency

A named component or feature-bundle requirement, such as certificate issuance, Gateway API, object storage, or workload queueing. Product release metadata can define qualified provider choices for a dependency, including installer-managed Helm, adopted under an explicit ownership-transfer contract, and customer-owned external modes. An existing OLM-backed provider is customer-owned external infrastructure unless a separate decision defines and qualifies a first-class OLM provider contract. Discovering a compatible API does not by itself authorize adoption or lifecycle management.

### Direct mode

Execution in which the approved `rhai` plan directly calls the Kubernetes API and Helm while holding the required Leases and fencing epochs.

### Deployer identity

The stable execution-owner identity for one independently targetable deployment or shared provider. Direct mode records a native Helm release name, namespace, revision, and storage identity. GitOps mode records an independently reconcilable application's identity, tracking and prune scope, source revision, and observed sync identity and may have no native Helm release. A source inside a multi-source application is artifact input, not an independently reconcilable deployer identity. A deployer identity is implementation state, not a component release, product release, or product installation identity.

### Envelope

The packaging and installation vehicle rather than the reconciling implementation inside it: charts, manifests, RBAC, bootstrap, and installation ordering. Helm is the proposed envelope for Red Hat AI components. Changing the envelope does not by itself change what a component's controllers do.

### Feature bundle

A reusable customer capability such as model serving. Its versioned `FeatureBundle` declares required and optional components, dependencies and at most one runtime role. Each product binds exact implementations and defaults and qualifies the combination independently. Selecting a feature once can support many workloads.

### Field manager

The stable identity recorded by Kubernetes Server-Side Apply for ownership of resource fields. A component manager, installer stage, and GitOps controller must not compete for the same managed fields.

### Forward recovery

A tested recovery action that advances from a failure because returning to the source state is unsafe. A `forward_only` transition identifies the irreversible boundary and the required forward action before mutation.

### GitOps mode

Execution in which Git review approves the rendered, digest-pinned plan and declarations. Argo CD owns the chart-rendered resources. An administrator or CI runner [initializes the journal and runs finite lifecycle steps](cli/cli-automation-and-recovery.md#gitops-execution) with its own credentials.

### Helm release

Helm's stored instance of a chart in a cluster, with a release name, namespace, revision, values, and status. It is distinct from an OpenShift AI product version, product release, or component release. Helm stores its records in the cluster — normally as Secrets in the release namespace — and they describe Helm's operation state, not continuously reconciled workload health.

### Hybrid component graph

An installation with different declared managers for different components. The earlier 3.7 proposal explored this transition. [ADR 0004](adr/0004-product-scoped-installation.md#treat-migration-as-a-product-transition) requires a separate, time-bounded release decision for such a bridge.

### Illustrative

Useful for demonstrating or rehearsing proposed behavior but not authoritative. Walkthrough commands, fixture names, screenshots, digests, versions, and output are illustrative unless incorporated into a proposed contract elsewhere.

### Installation

One product composition on a cluster with an installation ID unique across all products on that cluster. An installation can include several features, component deployments, runtime registrations and references to external providers.

### Independent lifecycle operation

A change such as enabling an optional feature or patching a runtime default that leaves unrelated deployments unchanged. The resulting installation and each change must satisfy the signed scope rules.

### Installation record

Versioned cluster state recording the last committed product, pinned payload digest, qualification attachment, scope and applicable rules, selected features and runtimes, exact artifacts, per-deployment digests of the validated configuration, deployment identities, dependency owners and operation references. The record is independent of Helm release metadata.

### Lease

A Kubernetes `coordination.k8s.io/v1` object used to coordinate runners for an installation or shared dependency. The journal tracks the holder, run ID and epoch. Ordinary Helm writes can outlive a Lease check. [Takeover](architecture/installer-architecture.md#lease-loss-and-takeover) requires evidence that a former writer can no longer interfere.

### Manager

The controller or lifecycle mechanism responsible for the desired state of a component or resource. Examples include the RHAI Operator, a component-owned controller, or installer-managed chart lifecycle. Manager assignment is distinct from the deployer applying a plan.

### Module operator

A source-state operator that reconciles one module under the earlier module-onboarding model. The target architecture does not retain the module-operator role. Reusable reconciliation code must first be split from CRD, RBAC, controller-installation, and platform-assembly duties, then reclassified as a scoped product-domain controller.

### Management conversion

Transfer of management from OLM to installer-managed Helm within one product minor using an explicitly qualified pair. Retained components keep their identities, executable digests, data, APIs and endpoints. Running application workloads keep their effective configuration and trust inputs without a rollout. [ADR 0010](adr/0010-standardize-certificate-management.md#adopt-gradually) limits certificate and trust changes and required restarts to explicitly qualified, separate control planes.

### OLM

Operator Lifecycle Manager, the cluster subsystem that installs and upgrades operators through catalogs, Subscriptions, InstallPlans, and ClusterServiceVersions. Removing RHOAI's use of OLM does not remove cluster OLM or affect unrelated operators.

### OLM-managed component

A component whose lifecycle remains under the RHAI Operator, installed and upgraded through OLM.

### Plan

A versioned, reviewable proposal produced from normalized configuration, pinned release references and scope rules, and observed cluster state. It contains exact actions, artifacts, ownership changes, checks, recovery boundaries, and a canonical digest. A plan is not authorization by itself.

### Plan digest

The canonical digest of the executable content of a plan. Interactive confirmation, a direct `--yes` invocation, or a digest from a customer approval record such as Git review binds authorization to this exact digest. An executable change produces a new digest and requires new authorization.

### Payload

An immutable signed snapshot with a minimum CLI version, product release references by digest, CPU platforms, qualification references and any [withdrawals](#withdrawal). The deferred offer design adds exact runtime offers and their component definitions. See [ADR 0006](adr/0006-independent-variant-promotion.md).

### Platform operator

The operator that assembles the product on a cluster by installing and supervising module operators and other product components. Today this role belongs to the RHAI Operator installed through Operator Lifecycle Manager; the proposed installer architecture moves assembly into the shared installer core and release records, leaving no platform operator.

### Product

An independently releasable and supportable Red Hat AI assembly presented to customers, rather than an individual component, chart, controller, operator, feature bundle, or required member of one shared RHAI platform.

### Product profile

An optional named composition used only when one immutable product release offers multiple supported deployment shapes. A profile supplies a fully expanded required, default, and optional feature-bundle selection map plus product-specific constraints. It is release policy, not a mutable Helm values preset or an inheritance layer.

### Product release

An immutable product composition. The product file contains the product record, its versioned bundle definitions and bound component releases including runtime defaults. A signed payload supplies availability. Additional runtime choices belong to the [deferred offer experiment](#runtime-offer).

### Product version

The customer-visible version, such as `3.8.2`, assigned to one immutable product digest. Changing a runtime default requires a new product version. In the deferred experiment, qualifying an optional offer changes the payload while the product version stays fixed.

### Promotion

Publishing a qualified scope or an eligible update in a new signed `Payload`. This changes availability. A customer-approved operation changes an installation. See [ADR 0006](adr/0006-independent-variant-promotion.md).

### Qualification attachment

An immutable attachment bound by a signed payload entry's `qualification.ref`. It supplies scope rules, platform bounds, publisher settings, permitted customer inputs, executable inventories, eligible sources, required changes and recovery. The signed release covers all combinations and moves these rules allow. The local plan records the actual installation.

### Qualified

Covered by the signed release rules for the product, scope and operation, with the required evidence for the declared support level.

### Recovery class

The declared guarantee for one source-to-target transition:

- `in_place`: the pinned source can resume without restoring application data before commit.
- `restore`: recovery requires a tested backup restore with stated recovery objectives and possible data loss.
- `forward_only`: rollback is unsafe after the declared boundary and a tested forward action is required.

The recovery class governs the operation itself. A [conversion return](#conversion-return) has its own plan after commit.

### Recovery boundary

The resources, data, endpoints, owners and managers that a transition must restore or advance together after failure. The release's recovery contract specifies what can be recovered independently.

### Release record

An umbrella term for the verified release inputs. Use the exact artifact names from the [release contract](architecture/variant-promotion.md#release-inputs) when recording identity.

### RHAI Operator

The operator installed through Operator Lifecycle Manager today. It installs and supervises module operators and other product components and still hosts some component reconcilers. [ADR 0004](adr/0004-product-scoped-installation.md) proposes removing this assembly role from the target. The [earlier hybrid proposal](architecture/rhoai-3.7-hybrid-management-decision.md) describes a possible transition that would require a separate release decision. Older drafts call this operator the *RHOAI modular operator*.

### Rollback

An operation that returns management and workload behavior to the pinned source state within an advertised rollback window. It is not synonymous with `helm rollback` and does not describe restore-based or forward-only recovery.

### Run

One durable execution of an approved plan. A run has an identifier, journal, state transitions, checkpoints, evidence, Lease fencing information, and final outcome. A plan may be reviewed before a run exists.

### Shared installer core

The UI-independent application logic used by the CLI, TUI, tests, direct executor, and GitOps renderer for discovery, compatibility, planning, approval, execution, recovery, health, and support.

### Shared service

A product or customer-provided capability consumed by multiple components, such as identity, certificates, gateways, storage, or observability. It has one declared lifecycle owner and explicit consumer contracts.

### Shared-provider record

The [installer record](architecture/installer-architecture.md#116-installation-record-and-migration-journal) for one installer-managed cluster provider. It outlives individual consumers and identifies the provider, component release, executable digests, lifecycle manager, deployer, Lease, active run, deletion policy and the consuming installation ID. Only the [deferred provider experiment](pilot-proposal.md#installer-managed-sharing-across-products) allows more than one installation. Each committed installation supplies its own release and qualification digests. Status compares recorded membership with live discovery. Customer-owned providers remain external.

### Source and target

The source is the last committed product state from which an operation starts. The target is the pinned proposed state. During verification the source remains committed until an explicit commit point makes the target authoritative. Eligibility depends on the installed state. The previous snapshot and attachment digests record how the installation reached that state.

### Support level

The declared product status of an exact component or capability, such as Technology Preview or General Availability, together with the applicable support policy. Support level is recorded separately from health and compatibility.

### Support boundary

The product release and its qualified installation. A runtime default changes only with a new product release.

### Technology Preview

The earliest phase at which a capability may enter `rhai`. Installer integration requires signed release metadata, explicit ownership, lifecycle, diagnostics, qualification, and a defined entry path from any earlier Developer Preview installation.

### Runtime

A `Component` used in a role declared by a `FeatureBundle`, such as a serving registration or a notebook image. A default is a product binding. An optional offer would reference the same kind of component. See [ADR 0009](adr/0009-product-composition-and-release-model.md#runtime-selection).

### Runtime offer

A [deferred](pilot-proposal.md#when-to-extend-the-release-model) entry in `Payload.spec.products[].runtimes[]` referencing an exact component release for a product version, feature and qualified scope. Customers explicitly select offers. Within a feature, at most one version of each runtime name can be selected. Different names may coexist within one qualified scope. Publishing an offer leaves the product defaults and installed selections unchanged.

### Retirement

Closing a deferred offer to new selections in the payload that records the retirement. That payload can still allow retention or pre-commit recovery of an installed version. An older pinned payload keeps its original rules.

### Withdrawal

A [marker on a product version](architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) that blocks new installs and transitions into it across all scopes. It requires a reason and advisory. A fix is optional and must qualify for the affected installation before it can be offered. At the installed version, allow any in-place change the scope permits and show the warning in the plan. Uninstall keeps its usual safeguards. Recovery follows the original pinned plan. An earlier payload cannot show a later withdrawal.

### Qualification scope

A CPU platform, exact accelerator set and applicable runtime names for the selected product. CPU-only use requires a listed empty set. A mixed installation needs its own scope. Distribution and deployer versions must fall within the listed bounds.

### Workload verification

An independent check that customer-visible behavior still works, such as deploying a model and receiving the expected prediction. It is reported separately from platform readiness and component health.

### xKS

A Kubernetes target that is not restricted to OpenShift. **On xKS** means a capability must avoid OpenShift-only assumptions and run on each Kubernetes distribution and version that the applicable product release qualifies. It does not mean every Kubernetes version is supported without qualification.

### Z-stream

A product patch release, such as `3.8.1`, used for security fixes and corrections to already promoted artifacts without changing the meaning of an earlier product version.
