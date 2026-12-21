---
title: "ADR 0006: Promote architecture and accelerator variants independently"
status: proposed
date: 2026-12-16
role: architecture decision record
---

# ADR 0006: Promote architecture and accelerator variants independently

## Context

Platform qualification finishes at different times. A product patch might be ready on NVIDIA before AMD. Customers need a clear statement of which releases they can install, upgrade and recover, including in a disconnected environment. Publishing a separate record for every possible installation would repeat the same rules as features and versions combine.

## Proposed decision

**The build and publish pipeline is the sole authority for what is released.** Its [protected release step](../research/build-and-promotion-pipeline.md#release-gates) decides which products, versions, platforms and upgrade paths are supported. It completes product, security and support reviews before signing an immutable `Payload`. Only what that payload covers is supported. Downstream tools consume the result without repeating release gates.

`rhai` verifies the payload signature with its built-in public key, checks the digests it follows and checks that the selection fits the cluster. It uses generic rules from the payload. The customer decides whether and when to apply the plan. GitOps applies the reviewed, digest-pinned change.

[ADR 0009](0009-product-composition-and-release-model.md#when-a-new-product-version-is-required) defines the product pins. Each payload entry binds a product and its [scope rules and inventory](../architecture/product-composition-and-release-metadata.md#what-the-signature-covers) by digest. The pipeline must support every combination and move those rules permit.

- Publish each qualified CPU and accelerator set independently. An empty set means CPU-only. Show pending scopes separately. A mixed installation needs its own scope.
- List supported distribution and deployer versions or bounded ranges, prerequisites, allowed sources, required replacements, recovery and exact artifact digests. Record the exact versions tested. An in-range patch qualifies without a new snapshot when no exclusion applies.
- Add newly qualified scopes in a new snapshot. Preserve the product digest, rules, evidence and artifacts of unaffected scopes. For example, [stage a patch](../architecture/product-composition-and-release-metadata.md#can-one-accelerator-qualify-first) on NVIDIA while AMD and mixed installations remain on their previous release.
- For [maintenance](../architecture/product-composition-and-release-metadata.md#what-must-a-maintenance-release-preserve), cover every supported source before general availability. A targeted security fix may list a narrower set of eligible sources. Keep uncovered sources visible with a remediation owner and next action.

The [local checks](../architecture/installer-architecture.md#119-payload-verification) include the minimum CLI version, eligible source, platform, prerequisites, ownership and drift. [ADR 0003](0003-helm-orchestration-and-journal.md) governs execution, workload verification, recovery and commit.

## Alternatives considered

- Wait for every platform. A delayed lane would block all customers.
- Publish one approval for each source and target. This duplicates the rules for independent choices and grows with their combinations. It cannot replace testing.
- Keep the [previous three-artifact design](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/adr/0006-independent-variant-promotion.md). It supports late platforms too. It requires the installer to resolve a parent release, variant manifest and promotion record for each platform.
- Publish independent product catalogs. This reduces coordination between publishers but makes customers assemble multiple views of availability. Revisit it if concurrent publication or snapshot size becomes a bottleneck.

## Consequences

[Withdrawal](../architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) appears in a new payload. A plan uses the payload it pins. A customer with an older snapshot, including a [disconnected mirror](../architecture/product-composition-and-release-metadata.md#how-current-is-a-mirror), will miss a later withdrawal. We accept that limit. A compromised payload signing key requires replacing the CLI's embedded key and re-signing verified payloads.

Start with [one CPU installation](../pilot-proposal.md#first-live-poc) and fixed defaults. Keep schemas provisional until the pilot demonstrates late platform qualification, patch delivery and recovery. Defer optional runtime offers and installer-managed sharing across products until the [separate evidence thresholds](../pilot-proposal.md#when-to-extend-the-release-model) are met. If adopted, offers and [offer retirement](../architecture/product-composition-and-release-metadata.md#what-does-retirement-permit) use the same release rules. A [shared-provider patch](../architecture/variant-promotion.md#shared-provider-patches) would require joint testing of all consumers.
