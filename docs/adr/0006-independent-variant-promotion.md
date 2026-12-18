---
title: "ADR 0006: Promote architecture and accelerator variants independently"
status: superseded
date: 2026-12-16
role: architecture decision record
---

# ADR 0006: Promote architecture and accelerator variants independently

> **Superseded on 2026-12-18.** [ADR 0009](0009-product-composition-and-release-metadata.md) replaces this as the accepted release-metadata model: immutable products plus signed payload snapshots and qualification attachments replace the parent, variant and promotion tuple. See [product composition and release metadata](../architecture/product-composition-and-release-metadata.md) for the accepted design, including the comparison that preserves this analysis. The [variant promotion contract](../architecture/variant-promotion.md) is retained as history. The decision below is preserved unchanged.

## Context

CPU and accelerator builds for one product release can finish qualification at different times. Customers need a stable identity for the exact artifacts they installed, including when they mirror a release or reproduce an incident after more variants ship.

## Proposed decision

Represent one product version with three immutable, signed artifact types:

1. A **parent product release** defines the common product graph and the permitted architecture and accelerator variant slots.
2. A **variant manifest** materializes the exact artifacts and constraints for one permitted slot and references the parent digest.
3. A **promotion record** binds one qualified variant-manifest digest to one parent and slot when that variant passes its release gates.

This permits, for example, the `3.8.0` AMD64 CPU variant to become available before the `3.8.0` NVIDIA or ARM64 variants without modifying the parent or an already promoted child.

A mutable channel or availability catalog may index promotions for discovery. It is not authoritative release identity. Plans and installation records pin the immutable parent, variant, and promotion digests.

Allow one promotion per parent and slot. A correction after promotion requires a new z-stream release. See the [artifact contract](../architecture/variant-promotion.md) for fields, verification and qualification.

## Alternatives considered

- Wait until every supported variant passes. This couples all delivery dates to the slowest qualification lane.
- Append variants to a published parent. Each addition changes the signed digest for customers who already installed that version.
- Publish unrelated releases per variant. This fragments the common product graph and compatibility policy.

## Consequences

### Positive

- Variants ship as soon as their own required lanes pass.
- Product version and common compatibility policy remain immutable.
- Failed late-variant qualification can produce new candidates without disturbing released variants.
- Installation, support, mirroring, and reproduction pin an exact materialized bill of materials.
- A correction to a released variant has an unambiguous z-stream identity.

### Negative

- Release tooling manages three artifact types and verifies their relationship.
- Availability catalogs and channel pointers are mutable discovery state that must never be mistaken for release identity.
- Documentation and support communication must qualify availability by variant.
- The parent must anticipate every permitted slot; adding an unplanned slot requires a new product version.
