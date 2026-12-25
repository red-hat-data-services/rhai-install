---
title: Platform qualification and runtime offers
status: draft
date: 2026-12-17
role: release artifact contract
---

# Platform qualification and runtime offers

[ADR 0006](../adr/0006-independent-variant-promotion.md#proposed-decision) assigns release authority and defines promotion. [ADR 0009](../adr/0009-product-composition-and-release-model.md) defines the product boundary. The [worked examples](product-composition-and-release-metadata.md#metadata-and-worked-examples) illustrate the records. Start with pinned defaults. Optional offers and installer-managed sharing across installations are [deferred experiments](../pilot-proposal.md#when-to-extend-the-release-model). Field names and OCI media types remain provisional.

## Release inputs

| Record | Publisher responsibility | Installer check |
| --- | --- | --- |
| `Payload` | Sign an immutable snapshot with minimum CLI version, product references, CPU platforms, qualification references and withdrawals. | [Verify the payload](installer-architecture.md#119-payload-verification), check the CLI version and resolve an eligible product by name, version and digest. |
| `Product` | Pin versioned feature bundles, implementation bindings and default runtimes. Include their definitions in the product file. | Verify the product digest and resolve requirements through the selected bindings. |
| `FeatureBundle` | Declare required and optional components, dependencies and at most one runtime role. | Resolve the selected features against the product bindings. Reject a missing or mismatched role for any runtime. |
| `Component` | Pin a common chart and any target-specific chart references. Publish immutable provenance and contract metadata. | Resolve by exact name and version in the referring file. Reject conflicting definitions. |
| Qualification attachment | Pin the scope rules and executable inventory through `qualification.ref` in the signed release. | Check eligibility, prerequisites, source, requested moves, retention and recovery for the whole installation. |

The release authorizes every selection and change its rules permit. The publisher must qualify their interactions, including concurrent feature changes and retained dependencies. The installer does not fetch an approval for each combination or infer a path from individual versions. [Worked scope and plan](product-composition-and-release-metadata.md#from-customer-selection-to-a-verified-plan)

List allowed distribution and deployer versions or bounded ranges, explicit exclusions, CPU and accelerator sets, API, driver and external provider requirements. Record exact tested versions as evidence. Bind exact OCI manifest digests for charts, images, CRDs, finite executors, migration, verification and support content. Preserve the tested bytes through mirroring.

Sign the publisher-controlled values and the schema and bounds for customer inputs. Validate site-specific inputs locally, including allowed overrides. Record a digest of each deployment's normalized effective configuration in the approved plan and committed installation. Use secret references only. [Configuration and source matching](product-composition-and-release-metadata.md#what-the-publisher-can-sign)

## Qualification and support

1. Validate immutable identities, dependencies, rendered ownership, defaults and all advertised feature combinations in each scope. Reject a product pin that violates any selected component contract before publication. Include the external version and capability checks the installer must enforce. List a CPU platform only when at least one accelerator scope there qualifies for the complete advertised composition and operation. A targeted update does not establish fresh-install availability.
2. Match an exact CPU and accelerator set against `spec.chart.targets[]`. Use the common `chart.ref` only when no override matches. Reject duplicate matches, missing bindings, a missing selected chart or an ambiguous inventory. A shared chart still requires a qualified inventory for each target.
3. List allowed source product digests, feature changes, required replacements and recovery class. Preserve the recorded accelerator set unless an explicit path permits a change. List management conversion pairs separately under [ADR 0005](../adr/0005-same-minor-olm-helm-conversion.md). Two single-accelerator scopes cannot qualify a mixed installation.
4. Sign the snapshot after verification. Preserve unchanged rules, evidence and artifacts. Never repoint a released product or component version. Changed chart bindings require a new component version.
5. For [general maintenance](product-composition-and-release-metadata.md#what-must-a-maintenance-release-preserve), qualify a path for every supported source, including retired registrations still in use. A targeted security fix can ship first for explicitly covered sources. Keep uncovered sources blocked with a named remediation owner and next step. Do not mark the whole scope current.

In the deferred offer experiment, scope each offer to a product version, feature and platform. Allow the customer to select at most one version per runtime name within a feature. Publish allowed starting versions, retained versions and replacements. If a pair cannot coexist, withhold a choice or narrow the scope before publication.

## Shared-provider patches

**Deferred.** Share a managed deployment only among features of the same installation. Reject reuse by another installation, even at the same pin. Multiple products can rely on a compatible customer-owned provider without taking ownership.

The [optional experiment](../pilot-proposal.md#check-a-shared-provider-security-fix) tests whether the restriction can be lifted safely. Publish all consumer z-streams and the [provider and product changes](product-composition-and-release-metadata.md#a-deferred-shared-provider-patch) together in one signed release. Verify identical provider targets and executable digests, the same owner and deployer, and unchanged unrelated pins. Test the products together through update, coexistence and recovery. No one-sided change is eligible.

Discover every consumer and map the release rules to actual installation IDs and validated inputs in one local plan. Block unknown consumers or missing product, provider or recovery paths. Verify all workloads and use [one commit](installer-architecture.md#aggregate-commit).

## Discovery and channels

For example, qualify AMD64 first. When ARM64 passes with already pinned artifacts, publish another snapshot with the same product digest, an expanded attachment and unchanged AMD64 rules and inventories. If the ARM64 controller needs a new pin, issue a new product release. See the [worked progression](product-composition-and-release-metadata.md#how-the-snapshot-changes).

Use product and offer `platforms` as CPU filters. For the exact accelerator set, report [general, targeted or pending availability](product-composition-and-release-metadata.md#one-payload-for-multiple-product-releases). CPU-only use requires a listed empty set. A targeted fix requires a matching installed source. Never combine independent scopes or select a pending one. See [staged accelerator qualification](product-composition-and-release-metadata.md#can-one-accelerator-qualify-first).

The [first live POC](../pilot-proposal.md#first-live-poc) pins a snapshot. A channel can help locate one. Reject a missing or ambiguous scope without falling back to another platform, product or runtime. Apply [withdrawal rules](product-composition-and-release-metadata.md#withdrawing-a-product-release) across all scopes, even before a fix exists. Report the advisory. A listed fix still needs a qualified path for the installed source and scope. Use only the payload selected for this operation.

## Installation and status identity

Record the reviewed payload, product and attachment digests in the plan. Include the scope, applicable rules, observed platform versions, exact source and target components and artifacts, and ownership. Show the selected runtime names, defaults, explicit changes and retained peers. Apply the same rules in direct and GitOps modes.

For an upgrade, check the allowed sources against the current product, scope, complete selection, chart and image digests, publisher settings and validated inputs. Check live configuration against the committed digest. Keep earlier release references for audit. Equivalent installed states reached through different histories use the same transition.

Before writes, recheck the [approved plan](product-composition-and-release-metadata.md#when-does-approval-expire), its pinned payload and executable inputs, and relevant live state. Any change to the plan or a required precondition requires review. Commit only after verifying the workload. Record the payload used, installed digests and verification results. Keep the source checkpoint and owner through the recovery boundary.

## Retirement and recovery

For deferred offers, retirement closes new selections in the payload that records it. An older pinned plan still uses its own snapshot. Retain installed registrations and restore recorded sources only as the pinned rules permit. For a `forward_only` change, follow the declared repair procedure after the irreversible boundary.

## Disconnected installation

Copy the payload and its signature unchanged. Provide complete digest-pinned OCI chart references for the source, target and recovery inventory, including retained or retired releases absent from current offers. Follow selected product, qualification, chart, executable and recovery references. Publication evidence is optional at the mirror. Preserve their digests and subject relationships even when the mirror lacks a referrers API. Reject missing or mismatched content before writes. Test installation and offline recovery in the [pilot](../pilot-proposal.md#6-qualify-gitops-disconnected-and-portability-behavior). Test [offer retirement](../research/runtime-delivery-comparison.md#evidence-to-collect) only in the deferred experiment.
