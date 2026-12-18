---
title: "ADR 0004: Compose products from independently scoped lifecycle units"
status: proposed
date: 2026-12-15
role: architecture decision record
---

# ADR 0004: Compose products from independently scoped lifecycle units

This record proposes the target installer architecture and product model. It replaces the assumption that the current RHAI platform, its shared services, or a uniform `FeatureBundle` runtime API must survive the transition. The required outcome is preserved product functionality with a smaller security surface, not preservation of today's assembly machinery.

This record remains a proposal under broader review. The terms **must**, **should**, and **may** below describe the proposal reviewers are asked to ratify. Its release-authority clauses are amended by [ADR 0009](0009-product-composition-and-release-metadata.md) as marked; every other clause stands unchanged.

## Proposed decision

### Make products the release and support boundary

`rhai` installs and manages independently releasable products, such as RHAI Inference, RHAI Training, and RHAI Agentic. A product release declares its components, dependencies, supported integrations, health model, recovery contract, and the lifecycle scope of every managed unit in its composition.

A **component release** is an independently versioned and published component artifact with its own engineering lifecycle. Publication does not make it supported as part of an RHAI product. A **product release** is the customer-visible, qualified, tested, and supported assembly. It identifies the exact component releases and combinations it supports, together with their integration, migration, and recovery evidence.

A component release may be upgraded independently only when the resulting complete installation remains qualified by the installed product release. Qualifying a newly published component release requires a new product release — amended by [ADR 0009](0009-product-composition-and-release-metadata.md): a compatible optional runtime within an approved feature's scope may instead be qualified through a signed payload refresh against the unchanged product digest. Product support metadata is never changed retroactively. Normative documents use **component release** or **product release**, rather than the unqualified term **release**, whenever the distinction matters.

Artifact authority is also split deliberately, as amended by [ADR 0009](0009-product-composition-and-release-metadata.md). The product release qualifies component-release identities and common compatibility policy. A signed payload snapshot references product releases by digest, lists their qualified platforms and active runtime offers, and binds one qualification attachment per product entry. The attachment pins the exact executable OCI manifest digest of every chart, image, controller, CRD, migration, verification, and support artifact for each qualified platform and accelerator scope, together with its approved transitions and evidence. Plans and installation records bind the snapshot, product, attachment, and applicable decision identities; rebuilding, repacking, or substituting an executable after qualification requires a new candidate and evidence before publication.

Products may reuse components, schemas, and installer services, but they do not depend on a permanently running, product-wide RHAI platform control plane. There is no requirement for one cluster-wide RHAI status resource or one common set of RHAI-owned shared services.

Feature bundles remain reusable release-metadata and selection concepts. Two or more products may reference the same feature-bundle identity when they offer the same customer outcome, while each product release independently qualifies its components, providers, defaults, constraints, and support level. A feature bundle has no derived Kubernetes scope: it may resolve to cluster-scoped and namespace-scoped units together. Its contract separately declares whether it is selected once for a product composition or supports multiple named instances. Reuse does not create a shared runtime control plane. Feature bundles are not required to become cluster custom resources, and they are not the lifecycle identity of an installed product.

### Remove privileged RHAI assembly controllers from the target

The target architecture must not require the RHAI Operator, module operators, or another privileged meta-operator to install, upgrade, or supervise products.

- Elevated installation and migration privileges come from the invoking administrator, CI identity, or approved GitOps stage and end with the operation.
- A long-running controller is permitted only when it reconciles the product's own domain behavior and can operate with narrowly scoped RBAC.
- No RHAI controller may install or upgrade another controller or product.
- A runtime companion is not a default replacement for module operators. Any proposed companion must be justified by a specific continuous product duty, use the smallest practical scope, and pass the same security review as product code.

This decision removes RHAI's dependency on its OLM installation chain. It does not remove cluster OLM or change unrelated operators.

### Use customer-owned, CLI-assisted integrations

Infrastructure capabilities such as ingress, Gateway API implementations, certificate management, identity, storage, and observability are not automatically RHAI-owned shared services. Each product declares the capabilities it consumes and the compatible interfaces it exposes.

The cluster administrator owns cluster infrastructure. `rhai` discovers available providers, validates compatibility, explains missing prerequisites, and can generate or apply the product-side wiring with explicit approval. The installed product consumes that wiring but does not take lifecycle ownership of the provider.

For example, RHAI Inference may expose Services and supported `HTTPRoute` attachment points. `rhai` can detect compatible Gateway API resources and prepare the bindings. The customer chooses and owns the Gateway implementation, Gateway, listeners, DNS, and ingress policy. The product does not install or continuously manage that ingress machinery.

This document calls that pattern a **customer-owned integration**. It replaces the ambiguous phrase *passive actor*: the product owns a clear integration contract, and the CLI actively assists, but infrastructure lifecycle remains outside the product.

### Declare scope and instance identity per managed unit

Products and feature bundles are not classified as cluster-scoped or namespace-scoped. One product or feature-bundle outcome may resolve to both cluster-scoped shared machinery and multiple namespace-scoped component instances.

Component and dependency contracts declare the managed lifecycle units they contribute, including each unit's scope, cardinality, lifecycle owner, sharing policy, and instance identity rules. The product release qualifies how feature bundles compose those units:

- A **cluster-scoped unit** has cluster-wide identity and an explicit singleton or keyed cardinality. It may be shared by several feature bundles or products only when ownership and compatibility are unambiguous.
- A **namespace-scoped unit** has an instance name and namespace and may support multiple coexisting instances.

Scope is lifecycle metadata, not a mechanical summary of all Kubernetes resource kinds in a chart. A component may itself contribute more than one unit—for example, cluster-wide APIs or a controller plus namespaced configuration or workloads. The contract must name those units and their ownership instead of assigning one scope to the whole product, feature bundle, or component.

A cluster-scoped dependency does not make its consuming feature bundle cluster-scoped. Multiple named bundle instances or namespace-scoped unit instances may reuse one compatible cluster-scoped provider under one lifecycle owner. Before mutation, the resolver calculates all consumers, selects install, adopt, reuse, or customer-owned provider behavior, and blocks unknown ownership or incompatible versions, CRDs, webhooks, fields, or configuration. Disablement or removal preserves a shared provider while any qualified or unmanaged consumer still requires it.

Multiple versions of namespace-scoped units may coexist only when their resources, endpoints, storage, webhooks, and field ownership do not conflict and every shared cluster-scoped unit supports the combination. The resolver blocks combinations that cannot provide that isolation.

The schema is expressive enough to describe mixed-scope graphs; it does not make arbitrary combinations supported. Each immutable product release qualifies the exact bundle selections, bundle-instantiation policies, unit combinations, provider modes, and coexistence constraints it supports.

An installation ID is unique across all products on one canonical cluster. The installation record binds that ID to its cluster and product and identifies its cluster-scoped and namespace-scoped managed units. A component release owns one primary chart artifact by default, not one global installed release. Each independently targetable managed-unit instance has a stable deployer identity: a native Helm release in direct mode or an independently reconcilable GitOps application identity. Its digest-bound deployment profile declares the qualified chart output, controlled rendering inputs, resource and field ownership, shared-resource exclusions, and hook or finite-stage boundary. Shared cluster units and providers have independent lifecycle owners rather than belonging to the first consumer instance. A named bundle instance has one stable public selector tuple: installation ID, bundle ID, and instance name. Namespace and managed-unit identities are resolved details, not substitutes for that selector. Status, diagnosis, upgrade, and removal accept the tuple, reject an omitted or ambiguous instance before mutation, and target only its declared dependency closure.

### Allow independently targeted lifecycle operations within the product boundary

A feature bundle or named bundle instance may be installed, upgraded, disabled, recovered, or removed without changing unrelated units when its declared dependency and recovery boundaries permit that isolation. This is an independent lifecycle operation, not an independent release or support authority.

The immutable product release declares the default component release, every exact qualified alternative, permitted coexistence combinations, dependency constraints, and supported transitions for each affected instance. A plan targets the requested instance and its derived change closure, but it commits only when the complete observed product graph satisfies one qualified product release. The installation record stores the exact component-release and artifact identity of every instance.

For example, a product may qualify two named experiment-tracking instances on different component releases. Upgrading one instance is supported only when the target product release qualifies the resulting mixed-version graph and the instances have independent data, endpoint, ownership, and recovery boundaries. The untouched instance must receive no chart revision, workload restart, data migration, or field-ownership change. If a newly published component release is not already in the immutable compatibility envelope, Red Hat must publish a new product release that qualifies it — or, for a compatible optional runtime within an approved feature's scope, qualify it through a signed payload refresh under [ADR 0009](0009-product-composition-and-release-metadata.md). A customer cannot create a supported combination by selecting an arbitrary component artifact.

### Treat migration as a product transition

Migration asks how an existing RHOAI installation moves to the selected new products; it does not ask how to reproduce today's platform topology with Helm. The migration inventory still matters because APIs, data, endpoints, finalizers, and ownership must survive or have an explicit retirement path.

This is a major architectural transition. A product release plan may introduce an intermediate bridge only through a separate, explicit, time-bounded decision with qualified source and target manager graphs and named exit criteria. Such a bridge does not change the target architecture or satisfy the long-term module-operator removal requirement.

## Decision drivers

- Permanently privileged assembly controllers create an unacceptable security surface.
- Cluster administrators and application or product administrators are different personas with different authority.
- The existing platform bundles products and infrastructure whose lifecycles do not need one owner.
- Preserving capability and customer outcomes is more important than preserving RHAI-owned shared-service implementations.
- Products need tailored status and operational models rather than one generic cluster-wide projection.
- Namespace-scoped feature and component instances need independent identity, versioning, upgrade, and removal inside a product composition.
- Validation must test the highest-risk architectural assumptions instead of reproducing the current component graph.

## Consequences

### Positive

- Removes the RHAI meta-operator and module-operator layers from the target security model.
- Separates cluster-infrastructure ownership from product lifecycle ownership.
- Allows each product to define an appropriate API, status, support, and release boundary.
- Makes multi-instance and mixed-version use cases explicit rather than accidental Helm behavior.
- Lets OpenShift and conformant Kubernetes share product contracts while using different customer-owned providers.
- Reduces pressure to create a generic `FeatureBundle` custom resource or companion controller before a product proves that it needs one.

### Negative

- Product teams must define complete release, integration, health, support, and recovery contracts rather than inheriting a platform aggregate.
- Shared dependencies need explicit compatibility and conflict handling across independently installed products.
- Customers need clear administrator handoffs for infrastructure that RHAI no longer owns.
- Removing wrappers exposes hidden reconciliation behavior that must be reassigned, redesigned, or deliberately retired.
- Existing CLI fixtures, release schemas, and documents that assume one OpenShift AI platform require revision.
- An intermediate bridge would add temporary qualification and later removal work.

## Alternatives considered

### Preserve one decomposed RHAI platform

Rejected as the target because it begins from today's assembly boundary and encourages retention of generic shared services, aggregate status, and cluster-wide runtime machinery even when individual products do not need them.

### Install direct components with a companion per feature bundle

Withdrawn as the default proposed by [ADR 0001](0001-migration-options.md). A uniform companion and `FeatureBundle` custom resource would create a new shared abstraction before product-specific needs and permission boundaries are known. A narrowly scoped product controller remains possible when a concrete continuous duty requires it.

### Retain module operators permanently

Rejected because module operators preserve privileged management surfaces and the operator-installs-operator chain. Temporary retention requires a separate product release decision, qualification evidence, and explicit exit criteria.

### Make customers configure every integration manually

Rejected because external ownership does not remove product responsibility for discoverability and a supported connection contract. The CLI must detect, validate, explain, and assist with wiring.

## Required proof

The proposal is ready for adoption only when validation shows:

1. No RHAI Operator, module operator, or replacement meta-operator is required after installation.
2. Runtime RBAC is attributable to one product duty and does not contain installer-wide privilege.
3. At least one outcome-oriented feature bundle installs and passes a real customer workload rather than only reporting controller readiness.
4. A customer-owned infrastructure integration works through a CLI-generated or CLI-applied product-side binding without transferring provider lifecycle ownership; a real workload request succeeds through it, and provider rotation or restart recovers according to the integration contract while `rhai` is absent.
5. Cluster-scoped resource conflicts and incompatible shared dependencies block before mutation.
6. One feature bundle resolves to both a shared cluster-scoped unit and multiple namespace-scoped instances without assigning one scope to the bundle, and status and support output identify every unit without a required cluster-wide `FeatureBundle` custom resource.
7. Two named bundle instances or namespace-scoped unit instances reuse one compatible cluster-scoped provider, while an incompatible requirement blocks before mutation and removing one consumer retains the provider for the other.
8. One of two isolated named instances upgrades and rolls back without mutating the other, and the complete committed graph remains inside one product release's compatibility envelope.
9. At least one current-installation migration path preserves its declared workloads, data, endpoints, and recovery boundary, with an independent customer-workload probe running continuously from before the first cluster mutation or source Git change through target preparation, handoff, commit and cleanup, and through a separate pre-commit rollback run; runner loss after fencing cannot exceed the declared quiescence bound or create dual writers.
10. A cluster provider is reused across two products, then remains coherently owned and recorded when the product that first provisioned it is removed. A later provider upgrade succeeds only when both installed consumer product releases qualify the same target component-release identity and complete qualification-pinned executable digest set; an incompatible target blocks before mutation. Later removal from the surviving product either completes through a qualified handoff or blocks safely.

## Deferred decisions

- Final product names, entitlements, and component membership.
- The exact release-metadata schema for bundle instantiation and managed-unit scope, cardinality, sharing policy, and instance identity.
- Which infrastructure integrations `rhai` may apply versus only render.
- Whether a specific product requires a scoped runtime controller for duties its existing domain controllers cannot own.
- The exact bundles, environments, and source versions selected by the pilot.
- Whether any product release uses a migration bridge and, if so, its duration and exit product release.
