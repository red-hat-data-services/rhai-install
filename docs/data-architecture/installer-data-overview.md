---
title: Red Hat AI Installer Data Overview
status: draft
date: 2026-12-09
role: data architecture overview
---

# Red Hat AI Installer Data Overview

## How to review this document

This document is the starting point for the installer's data architecture. Sections 1 and 2 define the scope and top-level model. Sections 3 through 7 identify data supplied by release engineering, component teams, customers, the target environment, and the installer. Sections 8 through 10 define ownership boundaries and general handling principles. Section 11 lists the next data-architecture documents that may be needed.

Use the [shared glossary](../glossary.md) for project terminology. The [installer architecture](../architecture/installer-architecture.md) remains authoritative for system behavior. This overview organizes the data requirements without defining physical schemas or persistence protocols. Review the [data format selection](installer-data-format-selection.md) for representation decisions and the [installer data storage design](installer-data-storage-design.md) for placement and durability.

## 1. Purpose

The Red Hat AI installer needs enough information to select a supported product graph, understand the current environment, plan a safe change, execute it, verify the result, and recover when necessary. That information comes from several authorities and has different security, mutability, retention, and availability requirements.

This overview answers four high-level questions:

1. What data does the installer consume, create, or maintain?
2. Who produces and owns each data family?
3. Which data is authoritative, observed, operational, or evidentiary?
4. Which data should the installer reference without becoming its system of record?

The term **data** includes structured metadata, policy, observed state, operation records, evidence, and references to external state. It does not imply that the installer stores customer application data.

## 2. Top-level data model

The installer works with five broad classes of data:

```text
Published product knowledge
  release definitions, component contracts, migration contracts
                         |
                         v
Customer and automation intent
  target, configuration, execution mode, approval
                         |
                         v
Observed environment state
  cluster capabilities, installed resources, ownership, drift
                         |
                         v
Installer operational state
  plans, installation records, journals, checkpoints, Leases
                         |
                         v
Verification and support evidence
  health, workload probes, migration results, diagnostics
```

Each data item needs an identified producer, authority, schema, version, scope, storage location, retention policy, and sensitivity classification. A digest or signature may also be required when the data affects supported product identity or executable behavior.

### 2.1 Origin classifications

Format selection and data origin are separate decisions. Reusing OCI or JSON Schema does not mean the corresponding RHAI document already exists. This architecture uses the following origin labels:

| Origin | Meaning |
| --- | --- |
| **Existing delivery** | An artifact or fact already produced by a component build, the current product delivery process, QE, or Product Security; the installer consumes it by reference where possible |
| **New component delivery** | A newly required or changed component-owned deliverable, such as a Helm chart, migration image, verification tool, or support collector; its build remains in the component delivery pipeline rather than becoming installer-owned data |
| **Derived publication** | A new index, normalization, or decision assembled from existing delivery inputs without replacing their systems of record |
| **New installer release contract** | New versioned product or component metadata that must be authored or generated during release because the current delivery process does not express the required installer semantics |
| **New installer runtime** | New customer-, cluster-, plan-, or run-specific data created while planning, executing, verifying, or supporting an installation |
| **Observed external state** | State read from Kubernetes or another provider and interpreted by the installer without becoming installer-owned source data |

A data family can combine origins. Qualification is the clearest example: existing tests and SBOMs can be inputs, while the signed decision that a particular product graph is qualified is a new derived publication.

### 2.2 Known current delivery baseline

The installer starts by reusing current delivery outputs. It must not rebuild, copy, or redefine an artifact merely to place it in an installer-specific schema.

| Current input | Baseline | Installer treatment |
| --- | --- | --- |
| Component OCI images and their immutable digests | Confirmed existing delivery output | Reference the existing image digest from component, variant, plan, and mirror metadata |
| SBOMs emitted by current component or product delivery pipelines | Confirmed existing class; component and product coverage must be inventoried | Consume each existing SPDX or CycloneDX document, retain its provenance, and attach or reference it without making it the supported product graph |
| Current RHOAI operator images, OLM bundles, catalogs, CSVs, and related metadata | Existing delivery output for the OLM-managed product | Use for discovery, migration planning, source reconstruction, and rollback requirements during the hybrid transition |
| Helm charts, Kubernetes manifests, CRDs, and verification or support tools | Existing for some components; coverage must be inventoried | Reuse exact artifacts where suitable; record a component gap when an installer-required deliverable does not yet exist |
| Build provenance, signatures, and attestations | Availability and format may vary by pipeline | Reuse and verify existing material; do not claim uniform coverage until the delivery inventory proves it |
| Product Security advisories and vulnerability decisions | Existing Product Security data | Consume the authoritative published form and map it into installer resolution policy by reference |
| CI and QE test results | Existing evidence in multiple systems and formats | Preserve the original evidence and create a derived qualification record only when a product decision needs a stable machine-readable form |

Before implementation, the project needs a component-by-component delivery inventory recording the current producer, system of record, format, immutable identity, signature or provenance, retention, access method, architecture coverage, and known gaps. This inventory determines whether an item is reused, normalized, or newly required; the installer design must not infer availability from the existence of an open format.

## 3. Published product and component data

Published data describes what Red Hat has built, tested, and supports. The installer treats signed published artifacts as inputs. It does not infer product policy from chart contents or image tags.

| Data family | Content | Primary producer | Origin |
| --- | --- | --- | --- |
| Product release | Product version, component defaults, qualified alternatives, dependencies, support levels, Kubernetes ranges, variant slots, supported source transitions, prohibited paths, and recovery policy | Product release engineering | **New installer release contract** |
| Variant manifest | Exact charts, images, controllers, CRD artifacts, migrations, verification tools, and platform constraints for one architecture and accelerator slot | Variant build and qualification pipelines | **New installer release contract** referencing **existing delivery** and **new component delivery** artifacts |
| Variant promotion record | Signed approval that one variant manifest is qualified for one parent release and variant slot | Release automation and promotion authority | **New installer release contract** |
| Component release | Artifact digests, dependencies, APIs, ownership, configuration, RBAC, health, CRD lifecycle, migration, rollback, diagnostics, and support behavior for one component version | Component build pipeline from component-team policy and delivery outputs | **New installer release contract** containing a **derived publication** over **existing delivery** and **new component delivery** artifacts |
| Qualification and support evidence | Tested graphs, platforms, variants, transitions, workload results, security minimums, known restrictions, and support policy | Product CI, QE, security, support, and release engineering | **Derived publication** from existing and newly required evidence; the stable qualification decision is new |
| Channel and advisory metadata | Discovery labels, security advisories, release reasons, and references to immutable releases | Release engineering and product security | Existing advisories are **existing delivery**; the installer availability index is a **derived publication** |

Published data must be immutable or versioned where its meaning affects an installable product. Mutable channels may help discovery, but a plan resolves them to immutable signed identities before execution.

Artifact boundaries follow producer, signing authority, and change cadence. Artifact inventory, component behavior, CRD lifecycle, and component migration policy are sections of one component release rather than separate top-level artifact types. Common product identity and source-to-target transition policy are sections of one product release. Variant and promotion records remain separate so variants can be qualified and promoted independently.

Consolidation defines one top-level identity and lifecycle; it does not require one unbounded JSON blob. An OCI artifact may carry validated sections as layers when size, selective retrieval, or reuse warrants it, while the signed manifest preserves one component-release or plan-bundle identity.

## 4. Customer and automation intent

Intent data describes the requested outcome and the authority to perform it.

Customer inputs can pre-exist in Git or automation, but their normalized installer representation, plan binding, and approval are **new installer runtime** data for a particular target.

- Target cluster and kubeconfig context.
- Requested operation: install, upgrade, migrate, recover, or uninstall.
- Product version, architecture, accelerator variant, and channel selection.
- Enabled components and capabilities.
- Supported component-version selections where a release permits alternatives.
- Customer configuration and approved overrides.
- References to Secrets, certificates, storage, databases, identity providers, and external services.
- Direct or GitOps execution mode.
- GitOps repository, application, stage, and promotion configuration where applicable.
- Approval of the canonical plan digest.
- Policy or CI attestations used for non-interactive approval.

The installer normalizes these inputs into one versioned configuration model. Conflicting inputs block planning instead of relying on an implicit precedence rule.

Secret values are not ordinary installer configuration. Plans and records contain Secret references and redacted metadata, not credentials or private keys.

## 5. Observed environment state

Observed data describes the environment as it exists now. The installer discovers this state before planning and reconciles it again before mutation.

All data in this section is **observed external state**. A redacted snapshot or digest captured for one plan becomes **new installer runtime** data, but the live cluster and provider remain authoritative.

### 5.1 Cluster capabilities

- Canonical cluster identity and Kubernetes version.
- CPU architecture and accelerator availability.
- Installed APIs and capability versions.
- Security policy, RBAC, quotas, and Pod Security constraints.
- Storage classes, volume capabilities, and capacity signals.
- Gateway, ingress, DNS, certificate, service-mesh, proxy, and network-policy capabilities.
- Connected, proxy, or disconnected operating conditions.

### 5.2 Existing product state

- OLM Subscriptions, InstallPlans, ClusterServiceVersions, catalogs, and operator Deployments.
- Helm releases, revisions, chart versions, and values relevant to managed state.
- Component controllers, workloads, Services, Routes or Ingresses, and namespaces.
- CRDs, served and stored API versions, custom resources, and conversion webhooks.
- Images, component versions, artifact digests, and manager assignments.
- Existing installation records and operation journals.

### 5.3 Ownership and drift

- Server-Side Apply field managers and managed fields.
- Owner references, finalizers, and garbage-collection relationships.
- Component-owned, platform-owned, shared, user-owned, and external resources.
- Customer modifications and configuration drift.
- Conflicting writers or resources whose ownership cannot be proved.

### 5.4 Data and external services

- PVCs and references to databases, object storage, queues, caches, and external APIs.
- Stable endpoints, hostnames, certificates, service identities, and ports.
- External shared-service provider identity and conformance results.
- Data checksums, schema versions, or migration markers needed for lifecycle decisions.

Observed state is not trusted merely because it matches a previous installer record. The installer compares recorded and observed state and reports drift, conflicts, or stale plans explicitly.

## 6. Installer-created and maintained data

The installer creates durable data to make operations reviewable, resumable, and safe. These are logical records; they do not all belong in one physical store.

Every record in this section is **new installer runtime** data. The normalized configuration and mirror mapping within a plan bundle may be derived from existing delivery inputs, but their content and identity are specific to a selected product graph, target, plan, or run.

| Installer record | Purpose |
| --- | --- |
| Plan bundle | Observed-state capture, normalized customer intent, exact actions, artifacts, privileges, preconditions, postconditions, mirror mapping, GitOps rendering metadata, verification, and recovery behavior |
| Plan digest and approval binding | Proof that the executable plan matches the reviewed and approved content |
| Installation record | Last committed product identity, variant, component graph, managers, configuration checksums, support state, and recovery status |
| Run journal and stage results | Monotonic checkpoints, ownership-transfer details, failures, evidence, concise operation summary, and currently available actions |
| Checkpoint state | Durable `prepared`, `applied` or `adopted`, `verified`, `committed`, or `rolled_back` state |
| Lease and fencing state | Exclusive mutation holder, run identifier, fencing epoch, renewal, and expiry for each protected scope |
| Support bundle | On-demand index and redacted diagnostic material assembled from plans, snapshots, results, logs, and evidence |

The installation record is the installer's last committed view, not a substitute for cluster discovery. The run journal is bounded operational state, not an unlimited audit log.

GitOps desired state contains the approved run, plan digest, and stage. Leases, fencing epochs, observed postconditions, and journal results remain cluster operational state and must not be pruned or overwritten from Git.

The storage boundary is deliberately simple: Kubernetes API objects hold only compact control state, while immutable external artifacts hold plans and other potentially large payloads. ConfigMaps and oversized custom resources are not installer payload stores. The [installer data storage design](installer-data-storage-design.md) defines placement, publication, durability, retention, and failure behavior. The [illustrative KServe artifacts](examples/kserve/README.md) exercise each new data family in one non-normative migration scenario.

## 7. Verification, qualification, and support evidence

Evidence determines whether an operation may advance, commit, or claim supported state.

Evidence has two origins. Existing component, build, CI, QE, and Product Security evidence remains in its current system of record and is consumed by reference. Installer probes, migration checks, stage results, aggregated gates, and support bundles are **new installer runtime** data. A release-time qualification statement is a **derived publication** that records the product decision while preserving links to its source evidence.

- Component readiness and standard health conditions.
- Dependency and shared-service health.
- Migration completion and checkpoint results.
- CRD storage-version and conversion-webhook checks.
- Data-integrity and schema checks.
- Endpoint, certificate, identity, and network checks.
- Independent customer-visible workload probes.
- Ownership-conflict and drift checks.
- Backup availability and restore-test evidence.
- Rollback and forward-recovery test results.
- Direct and GitOps convergence evidence.
- Qualification evidence for product graphs, variants, and source-to-target transitions.
- Stable reason codes and safe recovery actions.
- Redacted support bundles and diagnostic summaries.

Component teams define component-specific checks and collectors. Product qualification defines the required evidence for a supported graph. The installer aggregates current evidence and applies the product-level gate.

Evidence needs provenance, collection time, subject identity, validity rules, and an expiration or invalidation policy. A previously successful check may no longer be valid after cluster drift or another mutation.

## 8. Data the installer references but does not own

The installer needs metadata about some state without becoming its system of record.

- Secret values, private keys, tokens, and credentials.
- Customer model, training, notebook, and pipeline data.
- Database and object-storage contents.
- Backup payloads and snapshots.
- Identity-provider and external certificate-authority configuration.
- External gateway, monitoring, storage, queue, or service-mesh operational state.
- Git repository history and organizational approval records.
- Developer Preview software outside installer management.

The installer may record identifiers, locations, checksums, versions, conformance results, and recovery evidence for these systems. It should not copy their sensitive or high-volume contents into plans, cluster API objects, journals, or support bundles.

## 9. Ownership summary

| Authority | Primary responsibility |
| --- | --- |
| Component teams | Component contracts, artifacts, configuration surface, ownership, lifecycle behavior, health, migrations, recovery, and diagnostics |
| Product release engineering | Supported product graph, qualified alternatives, variants, promotions, transition policy, and release identity |
| QE, security, certification, and support | Qualification evidence, security constraints, supported platforms, recovery evidence, and diagnostic requirements |
| Customer or automation | Requested target, supported configuration, external-service references, execution mode, and approval |
| Target cluster and external providers | Observed capabilities, resources, ownership, drift, health, and external service state |
| Installer | Resolution, normalized configuration, plans, committed installation state, coordination, journals, aggregated evidence, and support output |

Producing data does not always make a team its sole approval authority. For example, a component team publishes component health checks, while product qualification decides which checks gate a supported product release.

## 10. General data-handling principles

1. **Name one authority for each field.** Every field needs a clear producer and conflict rule.
2. **Version every executable schema.** Readers must reject unsupported schema versions rather than guess.
3. **Pin executable content.** Plans use immutable identities and digests, not mutable tags or channels.
4. **Separate desired, observed, and operational state.** Mixing them causes drift and recovery errors.
5. **Keep sensitive values out of plans and records.** Store references and redacted metadata.
6. **Bound operational records.** Journals and evidence need retention, compaction, and export policies.
7. **Record provenance and time.** Evidence without a subject, source, and collection time cannot support a safe gate.
8. **Revalidate before mutation.** Approval of a plan does not make stale observations safe.
9. **Preserve product identity across mirrors.** Mirror mappings change locations, not verified artifact identity.
10. **Design for schema evolution.** Product, component, plan, installation, journal, and evidence schemas will evolve independently.
11. **Keep Kubernetes API objects small.** Cluster records hold compact control state and immutable references, never large or unbounded payloads.
12. **Publish payloads before pointers.** Verify an immutable artifact before advancing the cluster control record that references it.
13. **Reuse before redefining.** Reference existing delivery artifacts and evidence by immutable identity; create new data only for missing installer semantics, aggregation, or per-installation state.
14. **Record origin explicitly.** Every schema and catalog entry identifies whether its subject is existing delivery, new component delivery, derived publication, a new installer release contract, new installer runtime, or observed external state.

## 11. Likely follow-on data-architecture documents

This overview identifies the data families but does not settle their detailed contracts. The [data format selection](installer-data-format-selection.md) proposes which open formats to adopt or adapt, and the [installer data storage design](installer-data-storage-design.md) defines physical placement and durability. Other likely follow-on documents include:

1. Current delivery artifact inventory and installer gap matrix.
2. Data ownership and responsibility matrix.
3. Schema catalog and compatibility policy.
4. Product release, variant manifest, and promotion schemas.
5. Component-release schema; the [KServe component release](examples/kserve/release/component-release.json) is an illustrative starting fixture, not an accepted schema.
6. Plan-bundle, approval, and canonical-digest model.
7. Detailed installation-record, operation, Lease, and fencing schemas.
8. Health, verification, and evidence model.
9. GitOps desired-state and operational-state boundary.
10. Data classification, redaction, retention, and support-bundle policy.
11. Disconnected metadata, mirror mapping, and cache policy.
12. Backup-reference and recovery-evidence model.

These documents should reuse a small set of common identifiers for product release, variant, component, installation, cluster, plan, run, stage, and artifact. That consistency will be more valuable than forcing every data family into one physical schema or storage system.
