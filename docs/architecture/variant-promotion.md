---
title: Variant promotion and qualification
status: superseded
date: 2026-12-16
role: historical release artifact contract
---

# Variant promotion and qualification

> **Superseded on 2026-12-18.** [ADR 0009](../adr/0009-product-composition-and-release-metadata.md) records the accepted release-metadata model, which replaces parent product releases, variant manifests and promotion records with immutable products, signed payload snapshots and qualification attachments. This contract is preserved as history for the superseded design. See [product composition and release metadata](product-composition-and-release-metadata.md) for the accepted model. The contents below are unchanged.

[ADR 0006](../adr/0006-independent-variant-promotion.md) proposed independent promotion for each permitted architecture and accelerator combination. This contract defines the signed records, their validation and the evidence required to qualify each combination. See the [glossary](../glossary.md) for terminology.

## Parent product release

The parent declares everything that must mean the same across all variants of a product version:

- Product version, channel, release reason, and advisories.
- Component defaults and exact qualified compatibility envelopes using architecture-independent component-release identities. Executable artifact digests belong only to variant manifests.
- Component manager assignments and shared-service contracts.
- Supported source versions and transition recovery contracts.
- Feature bundle definitions and support levels.
- Permitted variant slots and the qualification policy each slot must satisfy.

It deliberately does not contain future child digests. A variant still under qualification may need a new artifact before promotion, and the parent must not be republished when that occurs.

```yaml
kind: ProductRelease
schemaVersion: 1
productVersion: 3.8.0
variantSlots:
  - id: linux-amd64-cpu
    architectures: [amd64]
    accelerator: none
  - id: linux-amd64-nvidia
    architectures: [amd64]
    accelerator: nvidia
  - id: linux-arm64-cpu
    architectures: [arm64]
    accelerator: none
```

The parent digest is the common assembly identity for the product version. Publishing a new slot, changing a compatibility envelope, changing manager assignment, or changing a common recovery contract requires a new product version and parent digest.

## Variant manifest

A child manifest references one parent digest and one slot declared by that parent. It contains the concrete bill of materials and platform constraints needed to install that variant:

- Exact chart, image, controller, CRD, migration, verification, and support-collector digests.
- Kubernetes and platform constraints specific to the variant.
- Accelerator stack and driver dependencies.
- Variant-specific component exclusions or constraints already permitted by the parent.
- Qualification-evidence references.

```yaml
kind: ProductVariant
schemaVersion: 1
productVersion: 3.8.0
parentDigest: sha256:parent
variant: linux-amd64-nvidia
platform:
  architectures: [amd64]
  accelerator: nvidia
artifacts:
  charts: []
  images: []
qualificationEvidence: []
```

Candidate variant manifests may be created repeatedly while a lane is failing or pending. Their existence does not make them installable. A promoted child must satisfy the parent's slot and common product constraints exactly.

## Promotion record

Promotion is represented by a new signed artifact rather than a field changed on the parent or child:

```yaml
kind: VariantPromotion
schemaVersion: 1
productVersion: 3.8.0
parentDigest: sha256:parent
variant: linux-amd64-nvidia
variantDigest: sha256:child
supportLevel: general-availability
evidenceDigest: sha256:evidence
```

For a given parent digest and variant slot, only one child can be promoted. Registry policy and release automation reject a second binding. Correcting a promoted bill of materials requires a new z-stream rather than repointing the product version or variant slot.

Promotion records can be published days or weeks apart:

```text
Day 1   3.8.0 / linux-amd64-cpu     promoted
Day 10  3.8.0 / linux-amd64-nvidia  promoted
Day 20  3.8.0 / linux-arm64-cpu     promoted
```

All three share the same parent digest. No release artifact published on Day 1 changes on Days 10 or 20.

## Discovery and channels

The connected release service or OCI catalog may maintain a mutable index of currently available promotion records. Channel pointers such as `stable` or `early-access` may also advance. These are discovery aids only.

Resolution proceeds as follows:

1. Resolve a version, channel, or advisory to an immutable parent digest.
2. Detect or accept the requested architecture and accelerator slot.
3. Locate a promotion record for that exact parent and slot.
4. Verify the promotion signature and evidence policy.
5. Verify the referenced child against the parent and slot.
6. Pin all three digests into the plan.

An absent promotion means that product version is not yet available for that slot. The installer must not substitute a different architecture, accelerator, child candidate, or older unqualified artifact.

For disconnected use, the mirror contains the parent, selected child, promotion record, signatures, and transitive artifacts. A deterministic repository and tag convention may locate these objects, but tags are resolved and verified to immutable digests before planning. OCI referrers may supplement discovery but are not the sole mechanism when target registries do not preserve them reliably.

## Installation and status identity

The installation record stores:

```yaml
productVersion: 3.8.0
parentDigest: sha256:parent
variant: linux-amd64-nvidia
variantDigest: sha256:child
promotionDigest: sha256:promotion
```

`rhai status`, plans, support bundles, and upgrade evidence report the product version and normalized variant identifier with these digests. Saying only “3.8.0 is released” is incomplete when availability differs by slot; product communication must identify the available variant.

Changing the hardware variant of an existing installation is a planned cross-variant transition with its own compatibility and recovery contract. It is not an ordinary same-release reconciliation.

## Component compatibility envelopes

The parent owns common compatibility policy. Its exact component-release digests identify immutable contract metadata, build inputs, and declared output slots rather than duplicating executable output identity. A child pins the concrete executable OCI manifest digests whose provenance binds them to those component releases and may add stricter platform constraints. It cannot broaden the parent's qualified set or change the common component-manager graph. Qualification freezes the child's complete digest set; rebuilding, repacking, or substituting a manifest requires a new candidate and evidence before promotion.

If a late variant requires a component version, manager assignment, shared API, or recovery behavior not allowed by the parent, it cannot be published as another `3.8.0` child. Release assembly creates a new product version.

## Qualification and support

Each slot declares its required lanes. Promotion verifies those lanes independently while retaining common product gates. Evidence identifies the parent, child, platform, configuration, architecture, accelerator, and affected upgrade and rollback paths.

Support attaches to the exact promoted child, not to an unpromoted candidate or a version string alone. A parent may therefore have a promoted AMD64 CPU child while its NVIDIA child is still pending without making either artifact mutable.

## Required controls

1. Sign and content-address all three artifact types.
2. Enforce one promotion per parent and slot.
3. Reject a child that does not match a slot declared by its parent.
4. Reject a child that broadens parent compatibility or changes the common manager graph.
5. Pin parent, child, and promotion digests in plans, installation records, evidence, and support bundles.
6. Treat mutable tags, channels, and catalogs only as discovery inputs.
7. Require a z-stream for any correction after promotion.
8. Test delayed, missing, invalid, and conflicting promotions in connected and disconnected environments.
