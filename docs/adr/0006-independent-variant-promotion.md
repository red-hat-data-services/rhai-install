---
title: "ADR 0006: Promote architecture and accelerator variants independently"
status: proposed
date: 2026-12-16
role: architecture decision record
---

# ADR 0006: Promote architecture and accelerator variants independently

## Context

CPU and accelerator qualification finishes at different times. A serving registration can add hardware support without changing KServe. Customers need to know which combinations are supported, reproduce an installation offline and keep a working configuration when another runtime ships.

## Proposed decision

Use a **signed, immutable `Payload` snapshot** as the installer's entry point. Adopt the [runtime delivery design](../research/runtime-release-metadata-proposal.md#four-metadata-kinds-and-the-runtime-role) for the POC. This revises the earlier draft's separate parent, variant manifest and promotion record. Promotion means publishing a qualified scope in a new snapshot.

- [ADR 0004](0004-product-scoped-installation.md) defines what stays fixed for a product version. A payload can list multiple products and versions. Each entry pins one product digest, its platforms, exact optional runtime offers and a qualification attachment by digest.
- Publish a platform when the advertised composition and applicable defaults qualify there. A later snapshot can add another CPU or accelerator scope with the same product pins. Preserve the earlier decision and executable digests. A mixed installation needs its own approval.
- A new optional runtime for an existing feature may ship in a new payload at the same product version. Changes to pinned defaults, controllers, shared APIs or required components go through a product release. A provider ownership transfer requires its own qualified transition.
- Publication changes what customers may select. Only an approved operation changes their installation. A new offer never silently replaces a default or installed choice.

For example, OpenShift AI `3.8.2` can gain an optional NVIDIA runtime while keeping its AMD registration and KServe fixed. Changing the default or patching KServe requires a new product version. See the [qualification and admission contract](../architecture/variant-promotion.md) for verification, recovery and mirroring.

## Alternatives considered

- Wait for every platform. A delayed lane would block all customers.
- Keep the [previous three-artifact design](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/adr/0006-independent-variant-promotion.md). It supports late platforms but requires another product version for each newly qualified runtime outside the original set.
- Publish independent product catalogs. This reduces coordination between publishers but makes customers assemble multiple views of availability. Revisit it if concurrent publication or snapshot size becomes a bottleneck.

## Consequences

Productization must preserve supported upgrade and recovery paths across snapshots, including retired offers. The installer records both the reviewed snapshot and the one checked at admission. Disconnected sites must preserve signed metadata and establish freshness before claiming current availability.

Start with [one CPU installation](../pilot-proposal.md#first-live-poc). Before extending support, [rehearse](../research/runtime-release-metadata-proposal.md#evidence-to-collect) late qualification, offer withdrawal, a maintenance update, recovery and interrupted publication. Measure qualification cost and the number of supported combinations across two patch lines. Reconsider independent offers if the work outweighs the release-time savings.
