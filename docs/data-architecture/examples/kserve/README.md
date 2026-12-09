---
title: Illustrative KServe Installer Data Artifacts
status: draft
date: 2026-12-09
role: illustrative non-normative data fixtures
---

# Illustrative KServe installer data artifacts

## How to review these examples

These files form one coherent, illustrative migration from an OLM-managed OpenShift AI 3.7.0 installation to a proposed OpenShift AI 3.8.0 release in which KServe 0.21.0 is managed through Helm and its own controller. Review `delivery-input-gap-analysis.md` first, then `release/`, `runtime/`, `cluster/`, and `gitops/`.

These examples are **non-normative**. They are intended to expose missing fields and awkward boundaries before schemas are accepted. Names under `example.invalid`, timestamps, identities, signatures, and SHA-256 values are synthetic. The digests are syntactically valid placeholders and do not match file contents. No sample is installable or suitable for production.

KServe 0.21.0 is used because upstream publishes independent `kserve-crd`, `kserve-resources`, and `kserve-runtime-configs` OCI Helm charts. See the upstream [KServe installation concepts](https://kserve.github.io/website/docs/install/overview) and [Helm installation instructions](https://kserve.github.io/website/docs/next/install/kserve-install). Product versions, packaging, support, dependencies, and migration behavior below are illustrative Red Hat AI design inputs, not statements about an actual RHOAI release.

## Scenario

- Installation: `rhai-demo`
- Cluster: `cluster-demo-01`
- Source: OpenShift AI 3.7.0, KServe 0.20.0 managed by the RHOAI modular operator
- Target: OpenShift AI 3.8.0, KServe 0.21.0 managed through three Helm releases and the KServe controller
- Variant: `linux-amd64-cpu`
- Plan: `plan-kserve-migration-001`
- Run: `run-kserve-migration-001`
- Current illustrated checkpoint: `verified`, before the installation-level commit decision

## Representation boundary

Files with `artifactType` and `schemaVersion` are typed external documents. They are not Kubernetes resources and are not submitted to the Kubernetes API. Standard in-toto statements retain their native `_type`, `subject`, and `predicate` structure. JSON Schema documents will declare their dialect with `$schema` and their canonical identity with `$id`; these sample data instances do neither.

Only the following examples are Kubernetes manifests:

- `cluster/rhai-installation.yaml` and `cluster/rhai-operation.yaml` are the two proposed installer custom resources.
- `cluster/lease.yaml` is a native Kubernetes `Lease`.
- `gitops/verify-job.yaml` is a native Kubernetes `Job`.

The delivery input gap analysis is human-maintained Markdown. The customer configuration and rendered GitOps resources may be stored in Git, while release and runtime artifacts are stored in the locations described by the storage design. Their YAML or JSON serialization does not make them custom resources.

## Existing delivery context

| File | Role | Purpose |
| --- | --- | --- |
| [delivery-input-gap-analysis.md](delivery-input-gap-analysis.md) | Human-maintained onboarding and gap analysis | Identifies the images, charts, SBOM, source OLM artifacts, security data, and test evidence that already exist, plus a missing deliverable |

In this analysis, `existing_delivery` and `new_component_delivery` describe delivery provenance, not live cluster presence. Cluster discovery separately determines whether an artifact or managed resource is present on a particular cluster. The Component build pipeline produces the machine-readable component release from authoritative delivery systems and reviewed lifecycle policy; it does not parse this Markdown analysis.

## New release-time and derived artifacts

In the tables below, **Origin** names the process or actor that creates the sample data. It does not describe the conceptual data category. A human-reviewed source file may feed a pipeline, but the pipeline that validates and publishes the resulting artifact is listed as its origin.

| New data type | Origin | Sample |
| --- | --- | --- |
| Component release, including artifacts, lifecycle, CRDs, migration, and recovery | Component build pipeline | [component-release.json](release/component-release.json) |
| Product release, including the common graph and supported transitions | Release pipeline | [product-release.json](release/product-release.json) |
| Variant manifest | Variant assembly pipeline | [variant-manifest.json](release/variant-manifest.json) |
| Product qualification decision | Product qualification CI | [qualification-attestation.json](release/qualification-attestation.json) |
| Variant promotion record | Release pipeline | [promotion-attestation.json](release/promotion-attestation.json) |
| Channel and availability index | Release pipeline | [availability-index.json](release/availability-index.json) |

## New per-installation runtime artifacts

| New data type | Origin | Sample |
| --- | --- | --- |
| Customer configuration | Customer or deployment automation | [customer-configuration.yaml](runtime/customer-configuration.yaml) |
| Plan bundle containing observations, normalized configuration, execution plan, mirror inventory, and GitOps rendering metadata | Installer planner | [plan-bundle.json](runtime/plan-bundle.json) |
| Independent plan approval | Human or CI approval workflow | [plan-approval-attestation.json](runtime/plan-approval-attestation.json) |
| Last committed installation snapshot | Installer executor | [installation-snapshot.json](runtime/installation-snapshot.json) |
| Durable stage result containing ownership transfer and operation summary | Installer stage executor | [stage-result.json](runtime/stage-result.json) |
| Support-bundle index | Installer support collection | [support-bundle-index.json](runtime/support-bundle-index.json) |

## Compact cluster control records

| New data type | Origin | Sample |
| --- | --- | --- |
| Installation record | Installer executor | [`RHAIInstallation`](cluster/rhai-installation.yaml) |
| Operation record and checkpoint state | Installer executor | [`RHAIOperation`](cluster/rhai-operation.yaml) |
| Lease and fencing state | Installer executor | [Kubernetes Lease](cluster/lease.yaml) |

## GitOps representation

| New data type | Origin | Sample |
| --- | --- | --- |
| Finite stage executor | Installer GitOps renderer | [verify-job.yaml](gitops/verify-job.yaml) |

The GitOps examples describe the same plan and run as the direct-mode records. Git contains desired stage identity and the finite Job. The Lease, observed postconditions, operation status, and immutable result remain operational state outside Git ownership.

## Consolidation choices

- Artifact inventory, component behavior, CRD lifecycle, and migration policy share one component-release identity because the Component build pipeline publishes and signs them together.
- Common product identity and source-to-target transition policy share one product-release identity. Variant manifests and attestations remain separate to preserve independent qualification and promotion.
- Captured observations, normalized intent, mirror mapping, the executable plan, and GitOps rendering metadata share one plan-bundle digest. Approval remains a separate attestation over that digest.
- Ownership-transfer details and the user-facing operation summary are sections of the durable stage result. The resolution cache is an implementation detail rather than a published artifact type.
- An implementation may use OCI layers for large or selectively retrieved sections without creating additional top-level artifact identities.

## Design rules exercised

1. Existing images, charts, SBOMs, source OLM metadata, advisories, and raw test evidence remain delivery-owned and are referenced by immutable identity.
2. Consolidated release artifacts add support, ownership, lifecycle, transition, and qualification semantics that existing artifacts do not contain.
3. Large plans, snapshots, results, and support indexes are external artifacts; Kubernetes objects contain compact references and conditions.
4. The 3.7.0 installation remains committed while the target is merely `verified`. Commit or rollback is still available for the complete installation.
5. Source KServe custom resources and CRDs are retained during handoff. Removing the source manager does not delete customer model-serving resources.
6. Every artifact has an identified producing process; its content separately records delivery provenance where that distinction affects ownership or availability.
