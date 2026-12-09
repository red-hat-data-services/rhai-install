---
title: KServe 3.7.0 to 3.8.0 Delivery Input Gap Analysis
status: draft
date: 2026-12-09
role: illustrative human-maintained delivery analysis
---

# KServe 3.7.0 to 3.8.0 delivery input gap analysis

## How to review this document

This document asks whether the current component and product delivery processes produce everything the installer needs to migrate KServe while upgrading an OpenShift AI installation from 3.7.0 to 3.8.0. Component teams and release engineering should confirm the existing outputs, identify their real systems of record, and accept ownership of any gaps.

This is a human-maintained design and onboarding document. The installer and release automation do not consume it. The machine-readable handoff is the published [component release](release/component-release.json), which the Component build pipeline must generate from authoritative delivery systems and reviewed lifecycle policy rather than by parsing this Markdown file.

All identities, digests, versions, URLs, and evidence below are synthetic, non-normative examples.

## Scenario

- Source product release: OpenShift AI `3.7.0`
- Target product release: OpenShift AI `3.8.0`
- Source KServe version: `0.20.0-redhat-2`
- Target KServe version: `0.21.0-redhat-1`
- Source manager: RHOAI modular operator delivered through OLM
- Target manager: RHAI installer using the KServe Helm charts and KServe controller
- Migration checkpoint covered by this analysis: preparation through target verification, before the installation-level commit

| Product release | KServe version | KServe manager | Packaging assumption |
| --- | --- | --- | --- |
| OpenShift AI `3.7.0` | `0.20.0-redhat-2` | RHOAI modular operator | OLM bundle, operator image, and operator-rendered KServe resources |
| OpenShift AI `3.8.0` | `0.21.0-redhat-1` | RHAI installer and KServe controller | `kserve-crd`, `kserve-resources`, and `kserve-runtime-configs` Helm charts |

## Existing delivery outputs

`existing_delivery` means the current delivery process already produces the item. It does not mean that the item is installed in a particular customer cluster.

| Deliverable | Migration role | Producer | Media type | Illustrative immutable identity | Notes |
| --- | --- | --- | --- | --- | --- |
| KServe controller image | 3.8.0 target | KServe component build | `application/vnd.oci.image.manifest.v1+json` | `registry.example.invalid/rhai/kserve-controller@sha256:1111111111111111111111111111111111111111111111111111111111111111` | KServe `0.21.0-redhat-1` |
| Storage initializer image | 3.8.0 target | KServe component build | `application/vnd.oci.image.manifest.v1+json` | `registry.example.invalid/rhai/kserve-storage-initializer@sha256:2222222222222222222222222222222222222222222222222222222222222222` | KServe `0.21.0-redhat-1` |
| KServe agent image | 3.8.0 target | KServe component build | `application/vnd.oci.image.manifest.v1+json` | `registry.example.invalid/rhai/kserve-agent@sha256:3333333333333333333333333333333333333333333333333333333333333333` | KServe `0.21.0-redhat-1` |
| KServe CRD chart | 3.8.0 target | KServe component build | `application/vnd.cncf.helm.chart.content.v1.tar+gzip` | `registry.example.invalid/rhai/charts/kserve-crd@sha256:4444444444444444444444444444444444444444444444444444444444444444` | Required before the target controller starts |
| KServe resources chart | 3.8.0 target | KServe component build | `application/vnd.cncf.helm.chart.content.v1.tar+gzip` | `registry.example.invalid/rhai/charts/kserve-resources@sha256:5555555555555555555555555555555555555555555555555555555555555555` | Installs the target controller and supporting resources |
| KServe runtime-configs chart | 3.8.0 target | KServe component build | `application/vnd.cncf.helm.chart.content.v1.tar+gzip` | `registry.example.invalid/rhai/charts/kserve-runtime-configs@sha256:6666666666666666666666666666666666666666666666666666666666666666` | Installs the qualified runtime configuration |
| KServe SBOM | 3.8.0 target evidence | KServe component build | `application/spdx+json` | `registry.example.invalid/rhai/sbom/kserve@sha256:7777777777777777777777777777777777777777777777777777777777777777` | Covers the target KServe artifacts |
| Source RHOAI operator image | 3.7.0 source and rollback | RHOAI product delivery | `application/vnd.oci.image.manifest.v1+json` | `registry.example.invalid/rhai/rhoai-operator@sha256:8888888888888888888888888888888888888888888888888888888888888888` | Package `rhods-operator`; CSV `rhods-operator.3.7.0` |

## Existing evidence to locate and verify

| Evidence | Expected system of record | Open verification |
| --- | --- | --- |
| KServe `0.21.0-redhat-1` component tests | `https://evidence.example.invalid/kserve/0.21.0-redhat-1/component-tests` | Confirm immutable identity, retention, architecture coverage, and installer access. |
| OpenShift AI 3.7.0-to-3.8.0 KServe migration tests | Existing product QE evidence system | Confirm source and target identities, ownership handoff, rollback coverage, and installer access. |
| KServe security advisory | `https://security.example.invalid/advisories/RHSA-2099:0001` | Confirm the authoritative Product Security format and correlation key. |
| KServe build provenance | Existing build evidence system | Inventory availability, subject digests, signatures, retention, and access. |

## New component-delivery gap

`new_component_delivery` means the component team must add a deliverable for the installer. It does not by itself say whether the deliverable will be installed persistently, executed temporarily, or consumed only by release automation.

| Required deliverable | Owner | Required media type | Illustrative identity | Reason |
| --- | --- | --- | --- | --- |
| KServe migration verifier | KServe component team | `application/vnd.oci.image.manifest.v1+json` | `registry.example.invalid/rhai/kserve-migration-verifier@sha256:1212121212121212121212121212121212121212121212121212121212121212` | The 3.7.0-to-3.8.0 migration needs an independent workload and ownership verifier before installation-level commit. |

## Exit criteria

This analysis is complete when:

1. Each existing output has a confirmed producer, authoritative location, immutable identity, signature or provenance policy, retention guarantee, access method, and architecture coverage.
2. Each gap has an accepting owner and delivery milestone.
3. The Component build pipeline can generate and sign the component release directly from authoritative systems and reviewed lifecycle policy.
4. No installer runtime behavior depends on parsing this document.
