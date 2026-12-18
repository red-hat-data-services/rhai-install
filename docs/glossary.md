---
title: Shared Glossary
status: draft
date: 2026-12-15
role: shared terminology
---

# Shared glossary

This glossary defines terms used across the draft architecture, decision records, interface proposals, walkthroughs, and pilot material. Specialized documents may add narrower terms but should not redefine these. Reviewers should flag ambiguous uses of **release**, **owner**, **manager**, **rollback**, or **supported**.

## Usage conventions

- Use **product release**, **payload snapshot**, or **qualification attachment** instead of the unqualified word *release* when artifact identity matters. **Parent product release**, **variant manifest** and **promotion record** name the superseded artifacts of [ADR 0006](adr/0006-independent-variant-promotion.md); use them only as history.
- Use **component release** for an independently published component and **product release** for the qualified, tested, supported customer assembly. Do not use unqualified *release* when that distinction matters.
- The **product release**, **payload snapshot**, and **qualification attachment** are separately pinned artifact kinds: each is immutable and signed with its own digest, each is resolved and verified independently, and none contains another — the snapshot references products and attachments by digest, and the attachment binds approved scopes and inventories by digest.
- Use **product version** for the customer-visible version and a **digest** for immutable artifact identity.
- Use **manager** for software that controls lifecycle state, **deployer** for the mechanism applying a plan, and **field manager** for Kubernetes Server-Side Apply ownership.
- Use **rollback**, **restore**, and **forward recovery** only according to the declared recovery class.
- A walkthrough or fixture is **illustrative** unless a proposed interface or architecture document explicitly makes it part of its contract.

## Terms

### Accelerator variant

A qualified product selection for an accelerator family or stack, such as NVIDIA. In the accepted release model it is an accelerator scope within a payload entry's qualification rather than a separately promoted artifact; it may also constrain CPU architecture, drivers, operators, and component artifacts.

### Architecture variant

A qualified product selection for one CPU architecture or an explicitly supported architecture set, such as `amd64` or `arm64`. In this repository, *architecture* means CPU instruction-set architecture unless the text says *system architecture*. In the accepted release model, platform availability is a payload fact qualified per product entry rather than a separately promoted artifact.

### Assembly identity

The immutable digest of the product release. All qualified scopes of one product version share this common identity while the payload snapshot and qualification digests vary.

### Capability

An implementation or environmental function supplied by a component, shared service, platform, or external provider, such as certificate issuance, Gateway API, object storage, or workload queueing. A feature bundle or component may require one or more capabilities. A capability is not necessarily customer-selectable and is not a one-to-one alias for a chart, controller, or provider.

### Channel

A mutable discovery label, such as `stable` or `early-access`, that helps locate candidate product versions. A channel is not immutable release identity and must resolve to pinned product, payload, and qualification digests before planning.

### Checkpoint

A durable, verified operation milestone recorded in a run journal. Migration uses `prepared`, `adopted`, `verified`, `committed`, and `rolled_back`; an in-place upgrade uses `prepared`, `applied`, `verified`, `committed`, and `rolled_back`.

### Commit point

The explicit operation boundary after which the target becomes the last committed product state and the advertised pre-commit in-place rollback window closes. Post-commit cleanup may remain retryable. A qualified conversion can open a separate return window.

### Conversion return

A newly reviewed reverse handoff to the pinned OLM source after a management conversion commits. It preserves workloads and accepted writes. Eligibility ends at the earlier of the next state-changing Helm operation and the end of the qualified support period. Reads and no-ops leave it open. [ADR 0005](adr/0005-same-minor-olm-helm-conversion.md)

### Companion

A small controller shipped beside a component for one named continuous product-domain duty that cannot be maintained by Kubernetes built-ins, customer GitOps, or finite lifecycle stages. A companion is optional, has declared resource and field ownership with narrowly scoped RBAC, never installs or upgrades another controller or product, never sequences upgrades, owns no customer infrastructure, and connects to no `FeatureBundle` custom resource. See [ADR 0003](adr/0003-helm-orchestration-and-journal.md) and [ADR 0004](adr/0004-product-scoped-installation.md).

### Compatibility envelope

The product release's default component release and exact additional component version-and-digest entries qualified for that product version, together with cross-component constraints, security floors, denied versions, and test evidence. Membership of individual components is necessary but may not be sufficient for the complete graph.

### Compatible

Able to satisfy declared API or dependency constraints. Compatibility alone does not mean the exact artifact or complete component graph is qualified or supported.

### Component

An independently owned product building block with a versioned component contract. A component may be a chart-only workload, contain a scoped runtime controller, wrap an existing operator, or provide a shared platform service.

### Component contract

Versioned machine-readable metadata describing a component's immutable build inputs and output slots, dependencies, capabilities, configuration surface, ownership, RBAC, health, lifecycle, diagnostics, and recovery behavior. It is normally published inside the component release rather than as a separate artifact; the qualification attachment's executable inventory binds output slots to exact chart and image digests for the qualified target.

### Component release

An independently versioned and published component artifact with its own engineering lifecycle. Publication does not make it supported as part of an RHAI product. It becomes eligible for product use only when an immutable product release qualifies its exact identity and the resulting complete graph.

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

The stable execution-owner identity for one independently targetable managed-unit instance or shared provider. Direct mode records a native Helm release name, namespace, revision, and storage identity. GitOps mode records an independently reconcilable application's identity, tracking and prune scope, source revision, and observed sync identity and may have no native Helm release. A source inside a multi-source application is artifact input, not an independently reconcilable deployer identity. A deployer identity is implementation state, not a component release, product release, or product installation identity.

### Envelope

The packaging and installation vehicle rather than the reconciling implementation inside it: charts, manifests, RBAC, bootstrap, and installation ordering. Helm is the proposed envelope for Red Hat AI components. Changing the envelope does not by itself change what a component's controllers do.

### Feature bundle

A reusable customer-selectable outcome, such as model serving, inference serving, agent sandboxing, distributed training, or AI safety and evaluation. Two or more products may reference the same feature-bundle identity. Each product release independently qualifies the bundle's exact component releases, dependencies, providers, defaults, constraints, instantiation policy, and support level, and independently binds its selection policy as required, default, or optional. A bundle has no derived Kubernetes scope and may compose cluster-scoped and namespace-scoped managed units together. Its contract separately declares whether it is selected once or supports multiple named instances. Reuse does not create cross-product lifecycle coupling or a shared runtime control plane. A feature bundle is not a synonym for a chart, module, controller, product installation, or required cluster custom resource. It is composition metadata in each referencing product release, not a Kubernetes custom resource.

### Feature-bundle instance

One named occurrence of a feature bundle whose contract permits multiple instances. The product installation record identifies its name and resolved managed units, including their namespaces when applicable, component releases, dependencies, data and endpoint boundaries, and recovery contract. Its lifecycle may be targeted independently only when the product release qualifies the resulting complete graph.

### Field manager

The stable identity recorded by Kubernetes Server-Side Apply for ownership of resource fields. A component manager, installer stage, and GitOps controller must not compete for the same managed fields.

### Forward recovery

A tested recovery action that advances from a failure because returning to the source state is unsafe. A `forward_only` transition identifies the irreversible boundary and the required forward action before mutation.

### GitOps mode

Execution in which `rhai` renders immutable, digest-pinned chart declarations and finite lifecycle stages for a customer-owned GitOps controller. The controller owns chart-rendered steady state; stage Jobs perform gated lifecycle actions and write durable results. The CLI or TUI does not need to remain running.

### Helm release

Helm's stored instance of a chart in a cluster, with a release name, namespace, revision, values, and status. It is distinct from an OpenShift AI product version, product release, payload snapshot, or component release. Helm stores its records in the cluster — normally as Secrets in the release namespace — and they describe Helm's operation state, not continuously reconciled workload health.

### Hybrid component graph

One qualified product installation in which different components have different declared managers. Earlier 3.7 drafts explored such a transition, but ADR 0004 makes any bridge a separate release decision rather than a current commitment.

### Illustrative

Useful for demonstrating or rehearsing proposed behavior but not authoritative. Walkthrough commands, fixture names, screenshots, digests, versions, and output are illustrative unless incorporated into a proposed contract elsewhere.

### Installation

One managed product composition with a stable installation ID unique across all products on the cluster. Its installation record identifies the committed product version, payload snapshot and applicable qualification, any named profile, selected feature bundles or named bundle instances, resolved component releases, dependency choices, managers, configuration, deployer, recovery state, and every managed unit's identity, scope, cardinality, and sharing policy.

### Independent lifecycle operation

An install, upgrade, disablement, recovery, or removal targeted at one feature bundle, named bundle instance, or declared managed-unit closure without mutating unrelated peers. It does not create an independent release or support boundary: the complete committed graph must still satisfy one immutable product release.

### Managed unit

An independently identified lifecycle unit contributed by a component or dependency contract and composed by a product release or feature bundle. A component may contribute more than one managed unit, including units with different scopes.

### Managed-unit scope

The lifecycle boundary declared for one managed unit rather than for a product or feature bundle as a whole. A cluster-scoped unit has cluster-wide identity and an explicit singleton or keyed cardinality. A namespace-scoped unit has an instance name and namespace and may permit multiple coexisting instances. Scope is lifecycle metadata and is not inferred only from the Kubernetes resource kinds in a chart. A dependency's scope does not propagate to its consumers.

### Installation record

Versioned cluster state containing the last committed product, payload and qualification identity, selected feature bundles or named bundle instances, resolved components and dependency choices, managed-unit identities and sharing policy, configuration checksums, managers, ownership metadata, and most recent operation references. It is independent of Helm release metadata.

### Lease

A Kubernetes `coordination.k8s.io/v1` Lease granting exclusive mutation rights for an installation or shared-dependency scope. The holder identity, run identifier, and fencing epoch are recorded on the Lease and in the run journal; loss of renewal or an epoch mismatch stops the holder before its next mutation.

### Manager

The controller or lifecycle mechanism responsible for the desired state of a component or resource. Examples include the RHAI Operator, a component-owned controller, or installer-managed chart lifecycle. Manager assignment is distinct from the deployer applying a plan.

### Module operator

A source-state operator that reconciles one module under the earlier module-onboarding model. The target architecture does not retain the module-operator role. Reusable reconciliation code must first be split from CRD, RBAC, controller-installation, and platform-assembly duties, then reclassified as a scoped product-domain controller.

### Management conversion

Transfer of management from OLM to installer-managed Helm within one product minor using an explicitly qualified pair. Installed workload identities, executable digests, effective configuration, data, APIs and endpoints stay unchanged.

### OLM

Operator Lifecycle Manager, the cluster subsystem that installs and upgrades operators through catalogs, Subscriptions, InstallPlans, and ClusterServiceVersions. Removing RHOAI's use of OLM does not remove cluster OLM or affect unrelated operators.

### OLM-managed component

A component whose lifecycle remains under the RHAI Operator, installed and upgraded through OLM.

### Parent product release

Historical term from the superseded [ADR 0006](adr/0006-independent-variant-promotion.md) model: the immutable, signed artifact defining the common meaning of one product version, with component compatibility envelopes, manager assignments, recovery contracts, support policy, and permitted variant slots. Replaced by the **product release** and **payload snapshot** of [ADR 0009](adr/0009-product-composition-and-release-metadata.md); retained for history.

### Payload snapshot

A signed, immutable OCI artifact that is the distribution's discovery entry point. Each entry references one product release by exact digest, lists its qualified platforms, binds one qualification attachment by digest, and names the exact active runtime offers. A new snapshot changes availability; it never changes a published product release. ([ADR 0009](adr/0009-product-composition-and-release-metadata.md))

### Plan

A versioned, reviewable proposal produced from normalized configuration, a pinned target release and variant, and observed cluster state. It contains exact actions, artifacts, ownership changes, checks, recovery boundaries, and a canonical digest. A plan is not authorization by itself.

### Plan digest

The canonical digest of the executable content of a plan. Interactive confirmation, a direct `--yes` invocation, or an independent approval attestation binds authorization to this exact digest. An executable change produces a new digest and requires new authorization.

### Platform payload

Historical term from the superseded [ADR 0006](adr/0006-independent-variant-promotion.md) model: the verified three-digest tuple of parent product release, variant manifest, and promotion record, resolved and pinned before planning. In the accepted model, the equivalent pinned identity is the payload snapshot, product release, and qualification attachment ([ADR 0009](adr/0009-product-composition-and-release-metadata.md)). Umbrella synonyms in older documents include *release record*.

### Platform operator

The operator that assembles the product on a cluster by installing and supervising module operators and other product components. Today this role belongs to the RHAI Operator installed through Operator Lifecycle Manager; the proposed installer architecture moves assembly into the shared installer core and release records, leaving no platform operator.

### Product

An independently releasable and supportable Red Hat AI assembly presented to customers, rather than an individual component, chart, controller, operator, feature bundle, or required member of one shared RHAI platform.

### Product profile

An optional named composition used only when one immutable product release offers multiple supported deployment shapes. A profile supplies a fully expanded required, default, and optional feature-bundle selection map plus product-specific constraints. It is release policy, not a mutable Helm values preset or an inheritance layer.

### Product release

The customer-visible, qualified, tested, and supported product assembly. It identifies the exact component releases and combinations, integrations, transitions, recovery contracts, and evidence it supports. A product becomes selectable on a platform only when a payload entry's qualification covers it. Qualifying a newly published component release requires a new product release — except for a compatible optional runtime within an approved feature's scope ([ADR 0009](adr/0009-product-composition-and-release-metadata.md)) — and support metadata is not added retroactively.

### Product version

The customer-visible immutable version, such as `3.8.0`, assigned to one product release. Availability of that version is qualified per platform and accelerator scope by the payload entry; a product version alone is not a complete installable identity.

### Promotion record

Historical term from the superseded [ADR 0006](adr/0006-independent-variant-promotion.md) model: an immutable, signed artifact binding one qualified variant-manifest digest to one parent product release and one permitted variant slot. Replaced by the qualification attachment and payload snapshot of [ADR 0009](adr/0009-product-composition-and-release-metadata.md); retained for history.

### Qualification attachment

An immutable, signed OCI artifact referenced by a payload entry. It lists the independently approved scopes — platform and accelerator requirements, applicable runtime names, exact executable inventories, controlled values, environment requirements, supported source and target digests, retention, recovery and permitted transitions — each bound to a stable decision digest. Partial approvals never combine into a mixed scope. ([ADR 0009](adr/0009-product-composition-and-release-metadata.md))

### Qualified

Included by exact identity in the applicable product release and qualification scope and backed by the required evidence for its declared support level. A qualified component combination must also satisfy all graph-wide constraints.

### Recovery class

The declared guarantee for one source-to-target transition:

- `in_place`: the pinned source can resume without restoring application data before commit.
- `restore`: recovery requires a tested backup restore with stated recovery objectives and possible data loss.
- `forward_only`: rollback is unsafe after the declared boundary and a tested forward action is required.

The recovery class governs the operation itself. A [conversion return](#conversion-return) has its own plan after commit.

### Recovery boundary

The resources, data, endpoints, owners, and managers that one transition must restore or advance together after failure. Independently upgradable named instances require non-overlapping recovery boundaries unless the product release qualifies a coordinated transition.

### Release record

An umbrella phrase for signed release metadata. Use the precise terms **product release**, **payload snapshot**, and **qualification attachment** whenever identity or mutability matters. **Parent product release**, **variant manifest**, and **promotion record** are the superseded [ADR 0006](adr/0006-independent-variant-promotion.md) terms.

### RHAI Operator

The operator installed through Operator Lifecycle Manager today. It installs and supervises module operators and other product components and still hosts some component reconcilers. [ADR 0004](adr/0004-product-scoped-installation.md) proposes removing this assembly role from the target. The [earlier hybrid proposal](architecture/rhoai-3.7-hybrid-management-decision.md) describes a possible transition that would require a separate release decision. Older drafts call this operator the *RHOAI modular operator*.

### Rollback

An operation that returns management and workload behavior to the pinned source state within an advertised rollback window. It is not synonymous with `helm rollback` and does not describe restore-based or forward-only recovery.

### Run

One durable execution of an approved plan. A run has an identifier, journal, state transitions, checkpoints, evidence, Lease fencing information, and final outcome. A plan may be reviewed before a run exists.

### Runtime offer

An entry in a payload snapshot that makes one exact runtime component release selectable for one product release, feature, and platform within its signed scope. Offers cannot change the controller, shared APIs or provider ownership. Retiring an offer closes new selections while installed support, update and pre-commit recovery paths continue under their qualified decisions. ([ADR 0009](adr/0009-product-composition-and-release-metadata.md))

### Shared installer core

The UI-independent application logic used by the CLI, TUI, tests, direct executor, and GitOps renderer for discovery, compatibility, planning, approval, execution, recovery, health, and support.

### Shared service

A product or customer-provided capability consumed by multiple components, such as identity, certificates, gateways, storage, or observability. It has one declared lifecycle owner and explicit consumer contracts.

### Shared-provider record

Finite installer state for one installer-managed cluster provider that may serve multiple product installations. It is keyed independently of any consumer and records stable identity; immutable component-release identity from which engineering, publishing, signing, and advisory authority are verified; exact executable digests; install-time trust-policy identity and verdict; cluster lifecycle manager and deployer identity; Lease and active run; deletion policy; recorded plus discovered consumers; and each consumer's product, payload, and qualification identity from which product support eligibility is derived. It is not a runtime control plane or a support authority. Customer-owned providers remain external and are referenced rather than adopted into this record.

### Source and target

The source is the last committed product state from which an operation starts. The target is the pinned proposed state. During verification the source remains committed until an explicit commit point makes the target authoritative.

### Stage authorizer

A qualified customer-owned approval service with a durable cleanup backend that turns an inert GitOps stage request into one-use ephemeral RBAC and a Job only after checking cluster identity, the live journal, Lease fencing, eligibility, nonce, and digest-bound approval. Its authorization is outside Git desired state, so reverting or resyncing an old commit cannot recreate effective privilege. The cleanup owner enforces a policy-bounded hard deadline and removes the grant when the Job terminates, hangs, or loses its authorizer worker. A finite administrator or CI invocation may submit to the service but cannot be the sole cleanup actor for a privileged stage. It is not an RHAI runtime controller or retained credential.

### Support level

The declared product status of an exact component or capability, such as Technology Preview or General Availability, together with the applicable support policy. Support level is recorded separately from health and compatibility.

### Support boundary

The complete product installation graph against which the installer evaluates qualification and support. A feature bundle or named instance can have an independent lifecycle operation, but it is not independently supported outside a product release that qualifies its exact artifact and coexistence combination.

### Technology Preview

The earliest phase at which a capability may enter `rhai`. Installer integration requires signed release metadata, explicit ownership, lifecycle, diagnostics, qualification, and a defined entry path from any earlier Developer Preview installation.

### Variant manifest

Historical term from the superseded [ADR 0006](adr/0006-independent-variant-promotion.md) model: an immutable, signed child of one parent product release materializing exact platform-specific artifacts for one permitted slot. Replaced by the qualification attachment's executable inventory and payload offers of [ADR 0009](adr/0009-product-composition-and-release-metadata.md); retained for history.

### Variant slot

Historical term from the superseded [ADR 0006](adr/0006-independent-variant-promotion.md) model: a normalized architecture and accelerator coordinate permitted by a parent product release. The accepted model expresses the same coordinate as a platform and accelerator scope within a payload entry's qualification.

### Workload verification

An independent check that customer-visible behavior still works, such as deploying a model and receiving the expected prediction. It is reported separately from platform readiness and component health.

### xKS

A Kubernetes target that is not restricted to OpenShift. **On xKS** means a capability must avoid OpenShift-only assumptions and run on each Kubernetes distribution and version that the applicable product release qualifies. It does not mean every Kubernetes version is supported without qualification.

### Z-stream

A product patch release, such as `3.8.1`, used for security fixes and corrections to already promoted artifacts without changing the meaning of an earlier product version.
