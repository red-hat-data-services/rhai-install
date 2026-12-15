---
title: "ADR 0004: Compose products from independently scoped lifecycle units"
status: proposed
date: 2026-12-15
role: architecture decision record
---

# ADR 0004: Compose products from independently scoped lifecycle units

This record proposes the target architecture for the next installer proof of concept and the product model it is intended to validate. It replaces the assumption that the current RHAI platform, its shared services, or a uniform `FeatureBundle` runtime API must survive the transition. The required outcome is preserved product functionality with a smaller security surface, not preservation of today's assembly machinery.

Like every decision record in this repository, this is a draft under broader review. The terms **must**, **should**, and **may** below describe the proposal reviewers are being asked to ratify.

## Proposed decision

### Make products the release and support boundary

`rhai` installs and manages independently releasable products, such as RHAI Inference, RHAI Training, and RHAI Agentic. A product release declares its components, dependencies, supported integrations, health model, recovery contract, and the lifecycle scope of every managed unit in its composition.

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

The installation record is keyed by product and cluster identity and contains the resolved identities of its cluster-scoped and namespace-scoped managed units. Status, diagnosis, upgrade, and removal can target the product composition or a declared unit instance and its dependency closure.

### Refocus the proof of concept on three bundles

The next proof of concept validates portable product composition with:

1. **Model Serving bundle** — an outcome-oriented bundle rather than a KServe-only installation. It includes the components and integration contracts needed to deploy and exercise a model-serving workload.
2. **Inference Serving bundle on xKS** — a portable inference composition for Kubernetes generally, not an OpenShift-only installation path.
3. **Agent Sandboxing bundle on xKS** — a portable agent-sandboxing composition for Kubernetes generally, with a workload and policy check that proves the sandbox boundary.

Here **xKS** means the Kubernetes target is not restricted to OpenShift. Each pilot release still records and tests the exact Kubernetes versions and distributions it qualifies; portability is an explicit matrix rather than an unbounded compatibility claim.

The currently merged Model Serving plus Agent Ops fixture remains useful implementation evidence. The pilot must evolve Model Serving beyond a KServe-only interpretation, add the xKS Inference Serving path, and turn Agent Ops into an explicit xKS Agent Sandboxing bundle.

### Treat migration as a product transition

Migration asks how an existing RHOAI installation moves to the selected new products; it does not ask how to reproduce today's platform topology with Helm. The migration inventory still matters because APIs, data, endpoints, finalizers, and ownership must survive or have an explicit retirement path.

This target is a major architectural transition even if an early demonstration occurs during the 3.7 timeframe. The 3.7 goal is to demonstrate credible product installations, security boundaries, and migration evidence, not to claim that the complete target architecture ships in 3.7.

A late-January 2027 checkpoint will use working evidence to choose whether 3.7 needs an intermediate bridge. Option A from the operator-migration proposal — install retained module operators without the RHAI Operator or the RHAI OLM installation path — is one candidate bridge. It is not the target architecture, does not satisfy the long-term module-operator removal requirement, and must be time-bounded with explicit exit criteria if selected.

## Decision drivers

- Permanently privileged assembly controllers create an unacceptable security surface.
- Cluster administrators and application or product administrators are different personas with different authority.
- The existing platform bundles products and infrastructure whose lifecycles do not need one owner.
- Preserving capability and customer outcomes is more important than preserving RHAI-owned shared-service implementations.
- Products need tailored status and operational models rather than one generic cluster-wide projection.
- Namespace-scoped feature and component instances need independent identity, versioning, upgrade, and removal inside a product composition.
- The proof of concept must test the highest-risk assumptions instead of reproducing the current component graph.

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
- A direct move may exceed the 3.7 delivery window; an intermediate bridge would add temporary qualification and later removal work.

## Alternatives considered

### Preserve one decomposed RHAI platform

Rejected as the target because it begins from today's assembly boundary and encourages retention of generic shared services, aggregate status, and cluster-wide runtime machinery even when individual products do not need them.

### Install direct components with a companion per feature bundle

Withdrawn as the default proposed by [ADR 0001](0001-migration-options.md). A uniform companion and `FeatureBundle` custom resource would create a new shared abstraction before product-specific needs and permission boundaries are known. A narrowly scoped product controller remains possible when a concrete continuous duty requires it.

### Retain module operators permanently

Rejected because module operators preserve privileged management surfaces and the operator-installs-operator chain. Retention may be evaluated only as a temporary 3.7 bridge at the late-January checkpoint.

### Make customers configure every integration manually

Rejected because external ownership does not remove product responsibility for discoverability and a supported connection contract. The CLI must detect, validate, explain, and assist with wiring.

## Required proof

The proposal is ready for adoption only when the proof of concept shows:

1. No RHAI Operator, module operator, or replacement meta-operator is required after installation.
2. Runtime RBAC is attributable to one product duty and does not contain installer-wide privilege.
3. The Model Serving bundle installs and passes a real model deployment and prediction probe; the plan describes the full bundle rather than presenting KServe as the complete customer outcome.
4. The Inference Serving bundle installs on at least one non-OpenShift Kubernetes environment and passes its inference workload probe.
5. The Agent Sandboxing bundle installs on at least one non-OpenShift Kubernetes environment and passes both an allowed-workload probe and a controlled policy-denial probe.
6. Gateway or ingress integration works through customer-owned infrastructure and a CLI-generated or CLI-applied binding.
7. Cluster-scoped resource conflicts and incompatible shared dependencies block before mutation.
8. One feature bundle resolves to both a shared cluster-scoped unit and multiple namespace-scoped instances without assigning one scope to the bundle, and status and support output identify every unit without a required cluster-wide `FeatureBundle` custom resource.
9. Two named bundle instances or namespace-scoped unit instances reuse one compatible cluster-scoped provider, while an incompatible requirement blocks before mutation and removing one consumer retains the provider for the other.
10. At least one current-installation migration path preserves its declared workloads, data, endpoints, and recovery boundary.

## Deferred decisions

- Final product names, entitlements, and component membership.
- The exact release-metadata schema for bundle instantiation and managed-unit scope, cardinality, sharing policy, and instance identity.
- Which infrastructure integrations `rhai` may apply versus only render.
- Whether a specific product requires a scoped runtime controller for duties its existing domain controllers cannot own.
- The source versions and products included in the first supported migration.
- Whether 3.7 uses a bridge and, if so, its duration and exit release.
