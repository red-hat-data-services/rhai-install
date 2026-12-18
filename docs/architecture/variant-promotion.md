---
title: Platform qualification and runtime offers
status: draft
date: 2026-12-17
role: release artifact contract
---

# Platform qualification and runtime offers

[ADR 0006](../adr/0006-independent-variant-promotion.md) defines promotion as publishing a qualified decision in a signed payload. [ADR 0004](../adr/0004-product-scoped-installation.md) defines the product boundary. The [worked examples](../research/runtime-release-metadata-proposal.md#metadata-and-worked-examples) illustrate the records. Field names and OCI media types remain subject to schema validation.

## Release inputs

| Record | Publisher responsibility | Installer check |
| --- | --- | --- |
| `Payload` | Sign an immutable snapshot of product references, platforms, offers and qualification references. Include the component definitions for additional offers. | Authenticate the snapshot under current policy. Resolve one product name, version and digest. |
| `Product` | Pin versioned feature bundles, implementation bindings and default runtimes. Include their definitions in the product file. | Verify the product digest and resolve requirements through the selected bindings. |
| `FeatureBundle` | Declare required and optional components, dependencies and runtime roles for a capability. | Resolve only selected or required features and preserve their instance identities. |
| `Component` | Pin a common chart and any target-specific chart references. Publish immutable provenance and contract metadata. | Resolve by exact name and version in the referring file. Reject conflicting definitions. |
| Qualification attachment | Bind `qualification.ref` to an immutable attachment containing independently digestible decisions. | Match one complete decision to the product, platform, configuration, deployments and operation. |

The attachment is evidence for the signed entry. Each decision covers distribution and deployer versions, CPU and accelerator set, driver and API requirements, controlled values, executable inventory, supported source and target, retention and recovery. Bind exact OCI manifest digests for charts, all image pulls, CRDs, finite jobs, migration, verification and support content. Preserve the tested bytes and provenance through publication and mirroring.

## Qualification and support

1. Validate immutable identities, dependencies, rendered ownership, defaults and all advertised optional feature combinations. A platform qualifies only once the advertised product works there. Keep pending scopes unavailable.
2. Match an exact CPU and accelerator set against `spec.chart.targets[]`. Use the common `chart.ref` only when no override matches. Reject duplicate matches, missing bindings, a missing selected chart or an ambiguous inventory. A shared chart still requires a qualified inventory for each target.
3. Approve optional runtime offers per product version, feature and platform. Each feature instance selects at most one version per runtime name. Qualify coexistence explicitly. Never combine two separate approvals to admit a mixed installation. Changing an installed accelerator set requires a qualified transition and recovery path.
4. Publish a new signed snapshot after the applicable tests pass. Preserve unchanged decisions, evidence and artifacts by digest. Never repoint a published product version or component name and version to new bytes. Changing a component's chart bindings requires a new component version.
5. For every maintenance release, qualify a path for **every supported source** in each advertised scope, including installed retired offers. Carry the choice forward or bind a reviewed replacement or remediation and recovery path. Hold the affected scope if any path is missing, including for security fixes.

For example, qualify AMD64 first. When ARM64 passes with already pinned artifacts, publish another snapshot with the same product digest, an expanded attachment and the original AMD64 decision digest. If the ARM64 controller needs a new pin, issue a new product release. See the [worked progression](../research/runtime-release-metadata-proposal.md#how-the-snapshot-changes).

## Discovery and channels

The [first live POC](../pilot-proposal.md#first-live-poc) uses an explicitly pinned snapshot. Catalog labels may locate snapshots. Only verified entries can authorize selection. Reject missing or ambiguous scopes without falling back to another platform, product or runtime. For a source claiming current availability, prevent rollback across runners and recheck freshness at admission. If freshness is unknown, block selections relying on it. Channel bootstrap, expiry and offline refresh intervals require operational qualification.

## Installation and status identity

Pin the reviewed payload, product, qualification attachment and selected decision digests, platform, exact components and artifacts, ownership, trust verdict and source and target in the plan. Show the selected runtime names, defaults, explicit changes and retained peers. The same rules apply to direct and GitOps deployment.

Before writes, recheck the approved digest, current trust, availability, transition and live preconditions. An unrelated publication may change the snapshot or attachment without changing the applicable decision. Preserve the approved plan and record the admission snapshot separately in the journal. A changed decision, transition, executable input or relevant live state requires a new review. An unavailable or revoked selection blocks admission.

Commit only after verifying the resulting workload. Retain the plan identities, admission evidence and actual installed digests for status, support and reproduction. Keep the source checkpoint and owner through the recovery boundary.

## Retirement and recovery

Retirement closes new selections. Retain an installed runtime only under a qualified decision. A pending plan cannot install a withdrawn offer using an older snapshot. An admitted run may finish or recover under its recorded decision and current trust. Before commit, restore only the recorded source when permitted. Revocation can block recovery. Report the affected artifact and remediation instead of silently substituting another version.

## Disconnected installation

Copy the signed snapshot unchanged. Follow only selected product, qualification, chart, executable, trust, provenance and recovery references. Preserve their digests and subject relationships even when the mirror lacks a referrers API. Reject missing or mismatched content before writes. Test installation, withdrawal and offline recovery against the [same acceptance scenarios](../research/runtime-release-metadata-proposal.md#evidence-to-collect).
