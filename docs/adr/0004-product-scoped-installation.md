---
title: "ADR 0004: Define scope and ownership for product installations"
status: proposed
date: 2026-12-15
role: architecture decision record
---

# ADR 0004: Define scope and ownership for product installations

## Context

A product can use a cluster-wide API, run workloads in several namespaces and depend on infrastructure that the customer operates. Administrators need to know which resources an installation owns and what a change can affect. This record defines those boundaries for an installation. [ADR 0009](0009-product-composition-and-release-model.md) defines product composition and versioning. [ADR 0006](0006-independent-variant-promotion.md) defines how qualified choices reach customers.

## Proposed decision

### Identify each product installation

`rhai` manages each product installation by an ID unique across all products on the cluster. The installation record binds that ID to the canonical cluster identity, product release, selected features, runtime registrations, deployments and provider references. A product release declares the supported integrations, health checks and recovery contract.

Each feature appears at most once in an installation's selection. Several products can reuse a `FeatureBundle` definition. Each product qualifies its own bindings and defaults. A bundle is release metadata. It requires neither a Kubernetes custom resource nor a shared control plane. Each product can expose its own status without a cluster-wide RHAI status resource.

### Remove privileged RHAI assembly controllers from the target

The target architecture must not require the RHAI Operator, module operators, or another privileged meta-operator to install, upgrade, or supervise products.

- An administrator or CI runner supplies elevated installation and migration permissions during a change. The customer manages that access in [both execution modes](0003-helm-orchestration-and-journal.md#proposed-decision).
- A long-running controller is permitted only when it reconciles the product's own domain behavior and can operate with narrowly scoped RBAC.
- No RHAI controller may install or upgrade another controller or product.
- An optional companion controller needs a specific continuous product duty, narrowly scoped permissions and the same security review as other product code.

This decision removes RHAI's dependency on its OLM installation chain. It does not remove cluster OLM or change unrelated operators.

### Use customer-owned, CLI-assisted integrations

Infrastructure capabilities such as ingress, Gateway API implementations, certificate management, identity, storage, and observability are not automatically RHAI-owned shared services. Each product declares the capabilities it consumes and the compatible interfaces it exposes.

The cluster administrator owns cluster infrastructure. `rhai` discovers available providers, validates compatibility, explains missing prerequisites, and can generate or apply the product-side wiring with explicit approval. The installed product consumes that wiring but does not take lifecycle ownership of the provider.

For RHAI Inference, the customer owns the Gateway API implementation, GatewayClass, DNS, TLS credentials and ingress policy. By default KServe attaches HTTPRoutes to a customer-provided Gateway. A product release may also qualify a separate, optional chart that manages a dedicated Gateway and its listeners on the customer's class. The selected deployer owns that instance for its full lifecycle. Switching to an external Gateway changes the route binding and leaves the replacement under customer ownership.

### Assign deployment ownership

A feature can use cluster-scoped and namespaced resources together. For example, one Model serving selection can include a cluster-wide serving registration and support model workloads in several namespaces. Creating another workload or namespace does not create another feature selection or choose a separate component version.

- Give each independently targetable deployment a stable identity under [ADR 0003](0003-helm-orchestration-and-journal.md). Direct mode uses a native Helm release. GitOps uses an independently reconcilable application. The [deployment profile](../architecture/installer-architecture.md#612-define-deployment-ownership) identifies its scope, rendering inputs, owned objects and fields, shared references and lifecycle actions.
- Within an installation, give a shared provider one owner and deployer independent of its first consuming feature. Discover all consumers before changing it. Keep the provider while any feature needs it. Block incompatible live requirements, uncertain ownership and installer-managed sharing across installations. [Cross-product patches](../architecture/variant-promotion.md#shared-provider-patches) remain deferred.
- Keep customer-owned providers under their existing owners. Check live capabilities against the external requirements in the signed qualification attachment. Manage only product-side bindings.

### Limit changes to affected deployments

Resolve the complete installation against the signed rules for its scope before changing it. Show the selected deployments, affected dependencies and unchanged peers. Apply only required changes through their recorded owners. Verify affected workloads before commit and retain the recorded source through the recovery window.

In the deferred offer example, an administrator could [update the AMD runtime](../architecture/product-composition-and-release-metadata.md#from-customer-selection-to-a-verified-plan) while keeping NVIDIA, KServe and workbenches unchanged. The two registrations have different runtime names within the same feature. The plan checks coexistence and recovery for the whole installation.

### Treat migration as a product transition

Inventory the source workloads, APIs, data, endpoints, finalizers and owners. Preserve each responsibility through a qualified handoff or record an explicit retirement decision. [ADR 0005](0005-same-minor-olm-helm-conversion.md) restricts same-minor OLM conversion to management changes. Product and runtime updates are separate operations.

A temporary bridge between managers requires a separate, time-bounded release decision with qualified source and target ownership and explicit exit criteria. It cannot satisfy the target requirement to remove privileged assembly controllers.

## Decision drivers

- Permanently privileged assembly controllers create an unacceptable security surface.
- Cluster administrators and application or product administrators are different personas with different authority.
- The existing platform bundles products and infrastructure whose lifecycles do not need one owner.
- Preserving capability and customer outcomes is more important than preserving RHAI-owned shared-service implementations.
- Products need tailored status and operational models rather than one generic cluster-wide projection.
- Customers need to update one qualified deployment without restarting unrelated workloads.
- Validation must test the highest-risk architectural assumptions instead of reproducing the current component graph.

## Consequences

### Positive

- Removes the RHAI meta-operator and module-operator layers from the target security model.
- Separates cluster-infrastructure ownership from product lifecycle ownership.
- Allows each product to define an appropriate API, status, support, and release boundary.
- Identifies the owner and recovery responsibility of each deployment, including providers that outlive a consumer.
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
2. Each long-running controller has RBAC limited to its product duty and holds no installer-wide privilege.
3. At least one outcome-oriented feature bundle installs and passes a real customer workload rather than only reporting controller readiness.
4. A customer-owned provider stays under its existing owner. A real request succeeds through a binding generated or applied by `rhai`. The workload recovers after provider rotation or restart while `rhai` is absent.
5. Cluster-scoped resource conflicts and incompatible shared dependencies block before mutation.
6. One selected feature serves workloads in several namespaces. Status and diagnosis identify the deployments and owners without requiring a cluster-wide `FeatureBundle` resource.
7. Two features reuse one compatible provider. An incompatible live provider blocks changes before writes. Disabling either feature preserves the provider and the surviving workload.
8. A product patch and its pre-commit rollback preserve unrelated registrations, controller revisions and workloads. Verify the running digests and customer probes for each outcome.
9. A migration from an existing installation preserves workloads, data, endpoints and the recovery boundary. Run an independent workload probe from before the first cluster mutation or Git change through preparation, handoff, commit and cleanup. Repeat it through a separate pre-commit rollback. Runner loss after fencing must stay within the declared pause limit and never create dual writers.
10. A second installation cannot claim a managed provider owned by the first. Two installations can reference the same compatible customer-owned provider without taking ownership.

## Deferred decisions

- Whether to allow installer-managed sharing across products after the [joint patch rehearsal](../pilot-proposal.md#check-a-shared-provider-security-fix).
- Final product names, entitlements, and component membership.
- Which product, if any, needs independently versioned named feature instances beyond the scope of [ADR 0009](0009-product-composition-and-release-model.md#alternatives-and-consequences).
- Which infrastructure integrations `rhai` may apply versus only render.
- Whether a specific product needs a companion for a continuous duty its existing controllers cannot perform.
- Which additional bundles, environments and source versions to qualify beyond the [pilot](../pilot-proposal.md).
- Whether any product release uses a migration bridge and, if so, its duration and exit product release.
