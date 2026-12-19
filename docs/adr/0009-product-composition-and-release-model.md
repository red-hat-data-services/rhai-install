---
title: "ADR 0009: Compose products from versioned features and components"
status: proposed
date: 2026-12-19
role: architecture decision record
---

# ADR 0009: Compose products from versioned features and components

This proposal defines the release records used by [product installations](0004-product-scoped-installation.md). [ADR 0006](0006-independent-variant-promotion.md) governs promotion.

## Context

Administrators need predictable updates and a clear boundary between a component build and a supported product release. An independent runtime update might shorten hardware enablement, but it increases the number of installations the publisher must support.

## Proposed decision

**A product version fixes its feature bundles, component bindings and runtime defaults.** The product remains the release and support boundary.

[Product composition and release metadata](../architecture/product-composition-and-release-metadata.md#four-metadata-kinds-and-the-runtime-role) defines four release metadata kinds.

| Record | Responsibility |
| --- | --- |
| `Product` | Selects versioned feature bundles, binds their components to exact releases and sets runtime defaults. |
| `FeatureBundle` | Declares a reusable capability, required and optional components, dependencies and at most one runtime role. |
| `Component` | Identifies an independently versioned implementation and pins its chart references. |
| `Payload` | A signed snapshot of product references, CPU platforms and digest-bound scope rules and inventories. Additional runtime offers are deferred. |

### Runtime selection

**A runtime is a `Component` used in a role declared by a `FeatureBundle`.** There is no separate `Runtime` or `Offer` kind.

- A feature without a runtime role has no runtime defaults. Otherwise the product binds the declared role. The same role can have several runtime names. Select at most one version per name within a feature.
- Start with applicable defaults. [Resolve them by name and version](../architecture/product-composition-and-release-metadata.md#how-to-resolve-a-component) in the product file. Changing a default requires a new product release.
- Verify every selection, change and recovery path against the [signed release rules](0006-independent-variant-promotion.md#proposed-decision) before writes. Preserve installed choices unless the reviewed plan explicitly changes them. Block unsupported retention.

**Deferred extension.** An offer would be a payload entry for an existing role. It references a component in the payload file for a specific product release, feature and qualified scope. An explicit selection could replace one name's version or add a new registration while preserving the defaults. The [pilot criteria](../pilot-proposal.md#when-to-extend-the-release-model) determine whether to pursue this extension.

### When a new product version is required

Any future offer must preserve the product's pinned components, defaults, APIs and provider ownership. A component build alone grants no permission to install it. See [what triggers a release](../architecture/product-composition-and-release-metadata.md#what-triggers-a-release) for the corresponding publication steps.

| Change | Product version |
| --- | --- |
| Enable or disable an optional feature or qualify another platform scope using the same product pins | Unchanged |
| Add, select or retire a compatible runtime offer (deferred) | Unchanged |
| Change a bundle version, component binding, controller, shared API or runtime default | New version required. Eligible fixes can ship in a z-stream. |
| Introduce a feature or add a required component to a bundle | New minor or major version required. |

### Ownership and operation

[ADR 0004](0004-product-scoped-installation.md#assign-deployment-ownership) defines deployment and infrastructure ownership. [ADR 0003](0003-helm-orchestration-and-journal.md) defines execution and recovery. Keep installer-managed providers within one installation pending evidence for [cross-product patches](../architecture/variant-promotion.md#shared-provider-patches).

[ADR 0005](0005-same-minor-olm-helm-conversion.md) preserves installed workloads during a management conversion. Selecting a different runtime requires a separate operation.

## Alternatives and consequences

Fixed pins tie runtime updates to product releases. Independent selection of every component would multiply qualification and recovery costs. Revisit only the runtime exception if a [measured comparison](../pilot-proposal.md#when-to-extend-the-release-model) demonstrates a delivery benefit without compromising coverage. Keep general coordination of product upgrades, independently versioned named feature instances and provider handoffs between products deferred.
