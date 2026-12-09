---
title: Red Hat AI Installer Data Format Selection
status: draft
date: 2026-12-09
role: data format selection proposal
---

# Red Hat AI Installer Data Format Selection

## How to review this document

Review sections 1–3 for the selection method and common foundation. Sections 4–7 map published, customer, operational, and evidence data to existing formats. Sections 8 and 9 describe the Open Component Model evaluation and boundaries on format reuse. Sections 10 and 11 propose an implementation sequence and list important open questions.

This document is a draft proposal. **Adopt** and **adapt** identify the current proposed direction, not an accepted project standard. **Evaluate** items require prototypes before adoption. Use the [shared glossary](../glossary.md) for project terms, the [installer data overview](installer-data-overview.md) for data families and ownership, and the [installer data storage design](installer-data-storage-design.md) for physical placement and durability.

## 1. Purpose

The installer should not invent formats for artifact transport, package identity, software inventories, build provenance, signatures, Kubernetes status, or telemetry when suitable open specifications already exist. It still needs RHAI-specific schemas for product support policy and lifecycle behavior.

This document answers:

1. Which existing formats should be used without semantic changes?
2. Which formats provide a useful envelope but require RHAI-specific content?
3. Which candidates need a prototype before a decision?
4. Which data remains intrinsically specific to the Red Hat AI installer?

The objective is interoperability without allowing a generic format to weaken or obscure product semantics.

## 2. Format selection and origin labels

| Label | Meaning |
| --- | --- |
| **Adopt** | Use the upstream format as defined and participate in its compatibility rules |
| **Adapt** | Use the upstream envelope, identifiers, or conventions with a versioned RHAI-specific schema or predicate |
| **Evaluate** | Prototype the format and tooling before deciding whether its benefits exceed its integration cost |
| **Custom** | Define a versioned RHAI schema because no upstream format expresses the required product semantics |

A custom payload should still reuse adopted serialization, validation, identity, packaging, and signing foundations.

Format status does not describe whether the data already exists. Every data family also carries one of the origin classifications defined by the [installer data overview](installer-data-overview.md#21-origin-classifications):

| Origin | Meaning in this document |
| --- | --- |
| **Existing delivery** | Already produced by a current component, product, QE, build, or Product Security process and reused by reference |
| **New component delivery** | A missing or changed component-owned artifact that must be added to its normal delivery pipeline |
| **Derived publication** | A new stable index, normalization, or decision over existing inputs |
| **New installer release contract** | New installer-specific metadata published as part of product or component release |
| **New installer runtime** | New target-, plan-, installation-, or operation-specific data |
| **Observed external state** | Live state read from Kubernetes or another provider rather than published by the installer |

An **Adopt** format can carry entirely new installer data, and a **Custom** schema can reference existing artifacts without replacing them. The two classifications must not be collapsed.

Origin describes document or resource instances, not the source files that define their schemas. For example, the `RHAIOperation` CRD schema is a new installer release contract, while each `RHAIOperation` object is new installer runtime data.

## 3. Common format foundation

| Concern | Proposed format | Selection | Application |
| --- | --- | --- | --- |
| Portable structured documents | JSON as the canonical representation; YAML as an optional human-authoring projection | **Adopt** | Release metadata, component contracts, plans, snapshots, results, and evidence |
| Portable schema validation | [JSON Schema 2020-12](https://json-schema.org/draft/2020-12) | **Adopt** | Validate every external JSON document and reject unsupported schema versions |
| Kubernetes API validation | Structural OpenAPI schemas and [Kubernetes API conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md) | **Adopt** | `RHAIInstallation`, `RHAIOperation`, Conditions, references, `spec`, and `status` |
| Canonical document digests | [RFC 8785 JSON Canonicalization Scheme](https://www.rfc-editor.org/rfc/rfc8785.html) with SHA-256 | **Adopt** | Plan digests, approval bindings, and immutable JSON identity after validation and normalization |
| Artifact packaging and transport | [OCI Image and Distribution specifications](https://specs.opencontainers.org/image-spec/manifest/) | **Adopt** | Store typed documents, charts, bundles, signatures, attestations, and related artifacts by digest |
| Artifact references | OCI content descriptors containing media type, digest, and size | **Adopt** | Reference every OCI-hosted chart, image, document, or evidence object |
| Package identity | [Package URL](https://github.com/package-url/purl-spec) where a package ecosystem identity exists | **Adopt** | Identify RPMs, language packages, charts, images, and other registered package types without replacing the content digest |
| Cross-ecosystem version ranges | [Package URL VERS](https://github.com/package-url/vers-spec) | **Evaluate** | Determine whether compatibility envelopes gain enough interoperability to justify another range syntax |
| Signed claims | [in-toto Statement v1](https://github.com/in-toto/attestation/blob/main/spec/v1/statement.md), DSSE, and [Sigstore bundles](https://docs.sigstore.dev/about/bundle/) | **Adapt** | Bind a typed promotion, approval, qualification, or verification predicate to immutable subjects |
| Build provenance | [SLSA Provenance v1.0](https://slsa.dev/spec/v1.0/provenance) | **Adopt** | Record how component and product artifacts were built; do not use it as a substitute for product qualification |
| Software bills of materials | [SPDX 3.0.1](https://spdx.github.io/spdx-spec/v3.0/scope/) or [CycloneDX 1.7](https://cyclonedx.org/specification/overview/) according to Red Hat policy | **Adopt** | Attach component and product inventory, provenance, license, and security information without redefining the supported graph |
| Operational telemetry | [OpenTelemetry logs and traces](https://opentelemetry.io/docs/specs/otel/logs/data-model/) | **Adopt** | Emit diagnostic telemetry and support exports; never use telemetry as the authoritative checkpoint journal |

JSON documents that participate in a digest must conform to an explicitly documented RFC 8785-compatible profile. In particular, schemas must constrain numbers and strings so different implementations cannot lose precision or reinterpret values before canonicalization. YAML aliases, tags, comments, and presentation details do not participate in identity; the normalized JSON data model does.

OCI is an artifact envelope and distribution protocol, not the payload schema. Each RHAI artifact type needs a versioned media type, JSON Schema, size expectations, sensitivity classification, and compatibility policy. OCI 1.1 `subject` and referrers can associate signatures, SBOMs, provenance, qualification, and promotion claims with the immutable artifact they describe.

The foundation formats themselves have no delivery origin. Origin applies to each concrete image, SBOM, release record, plan, result, or other artifact that uses them.

## 4. Published product and component data

| Data family | Selected representation | Format | Origin | RHAI-specific content |
| --- | --- | --- | --- | --- |
| Product release | JSON Schema document packaged as an OCI artifact | **Custom** | **New installer release contract** | Product version, compatibility envelopes, manager assignments, recovery policy, variant slots, support policy, supported source transitions, and prohibited paths |
| Variant manifest | JSON Schema document packaged as an OCI artifact | **Custom** | **New installer release contract** referencing **existing delivery** and **new component delivery** artifacts | Exact architecture and accelerator materialization, artifacts, platform constraints, and parent-release binding |
| Variant promotion record | in-toto Statement with an RHAI promotion predicate, carried through DSSE or a Sigstore bundle | **Adapt** | **New installer release contract** | Qualification authority, parent and variant subjects, slot, evidence references, decision, and promotion time |
| Component release | Open Component Model descriptor plus RHAI lifecycle material, or one custom RHAI document if OCM is rejected | **Evaluate** | **New installer release contract** containing a **derived publication** over **existing delivery** and **new component delivery** artifacts | Exact artifacts, configuration, ownership, RBAC, health, CRD lifecycle, install, upgrade, migration, rollback, diagnostics, and support behavior |
| Helm package | Helm Chart v2 archive, `values.schema.json`, and the standard [Helm OCI representation](https://helm.sh/docs/topics/registries/) | **Adopt** | **Existing delivery** where present; otherwise a **new component delivery** gap | Component-supported values and RHAI annotations; Helm dependencies do not define product qualification |
| Build provenance | SLSA Provenance predicate in an in-toto Statement | **Adopt** | **Existing delivery** where currently emitted; otherwise a build-pipeline gap | RHAI policy selects trusted builders and required provenance fields but does not redefine the predicate |
| Raw CI and QE evidence | Original test results plus an in-toto test-result statement where currently produced | **Adapt** | **Existing delivery** where available | Stable identity and references may be added without replacing the original evidence system |
| Product qualification decision | in-toto Statement with an RHAI qualification predicate | **Adapt** | **Derived publication** | Tested graph, environment, evidence digests, expiration, and qualification decision |
| Security advisory input | Product Security's authoritative CSAF, OSV, or CycloneDX VEX documents | **Adapt** | **Existing delivery** | Mapping advisories and security floors into product resolution policy without copying the entire advisory into a release record |
| Channel and availability discovery | OCI tags or a small signed discovery index resolving to immutable release and promotion digests | **Adapt** | **Derived publication** | Channel names, visibility, advisory reason, and availability policy remain product concepts |

SBOM and provenance documents are evidence about artifacts. Neither determines that a component combination is qualified, supported, safe to migrate, or assigned to a particular manager. Those decisions remain in product release and promotion data.

For security information, the installer should consume the format already published by Red Hat Product Security. [CSAF](https://docs.oasis-open.org/csaf/csaf/v2.1/csd03/csaf-v2.1-csd03.html), [OSV](https://ossf.github.io/osv-schema/), and CycloneDX VEX all have useful ecosystems; the installer should not create a fourth advisory vocabulary.

## 5. Customer intent and executable plans

| Data family | Selected representation | Format | Origin | RHAI-specific content |
| --- | --- | --- | --- | --- |
| Customer configuration | Versioned JSON Schema document with YAML and JSON authoring support | **Custom** | **New installer runtime** | Supported product configuration, capability selection, external-service references, and approved overrides |
| Component configuration | Component contract plus Helm `values.schema.json` or controller API schemas | **Adapt** | Component APIs are **existing delivery**; product constraints are a **new installer release contract** | The component owns its accepted surface; the product contract determines which subset and defaults are supported |
| Plan bundle | Canonical JSON Schema document, RFC 8785 digest, and typed OCI artifact | **Custom** | **New installer runtime** | Observed-state capture, normalized intent, exact actions, artifacts, ownership, permissions, mirror mapping, rendered GitOps metadata, postconditions, recovery boundaries, and target identity |
| Interactive confirmation | Compact operation metadata binding the user action to the displayed plan digest | **Custom** | **New installer runtime** | User, invocation, time, target, and confirmation mechanism appropriate to the local workflow |
| Separated approval | in-toto Statement with an RHAI plan-approval predicate in DSSE or a Sigstore bundle | **Adapt** | **New installer runtime** | Approved plan digest, target scope, approver identity, policy context, validity, and revocation references |
| Rendered GitOps resources | Kubernetes YAML, standard Argo CD APIs, and a digest-pinned plan bundle | **Adapt** | **New installer runtime** generated from the approved plan bundle | Run identity, approved stage, finite Jobs, stage RBAC, promotion gates, and expected postconditions |

The saved plan remains product-specific because no generic workflow format expresses Kubernetes ownership transfer, product support state, rollback boundaries, migration fencing, and qualification gates together. Generic workflow engines may execute a plan but must not redefine its meaning.

## 6. Observed and cluster-resident data

| Data family | Selected representation | Format | Origin | RHAI-specific content |
| --- | --- | --- | --- | --- |
| Kubernetes resources and discovery | Native Kubernetes JSON returned by discovery and dynamic clients | **Adopt** | **Observed external state** | The installer selects relevant fields and records digests or redacted snapshots outside the API when needed |
| Resource identity | API group, version, kind, namespace, name, UID, and resource version | **Adopt** | **Observed external state** | Installation and component association where Kubernetes labels or ownership are insufficient |
| Field ownership | Kubernetes Server-Side Apply managed fields and stable field-manager names | **Adopt** | **Observed external state** | The RHAI ownership policy interprets conflicts and declares permitted managers |
| Health summary | Kubernetes Conditions conventions | **Adapt** | **New installer runtime** derived from **observed external state** | Stable RHAI condition types, reason codes, severity, subject identity, and available actions |
| `RHAIInstallation` | Kubernetes custom resource with structural OpenAPI, `spec`, `status`, and Conditions | **Custom** | **New installer runtime** | Compact committed product identity, summaries, checksums, support state, and immutable artifact references |
| `RHAIOperation` | Kubernetes custom resource with structural OpenAPI, `spec`, `status`, and Conditions | **Custom** | **New installer runtime** | Compact plan reference, checkpoint, fencing state, conditions, recovery actions, and stage-result references |
| Mutation lock | `coordination.k8s.io/v1` Lease | **Adopt** | **New installer runtime** | Scope naming and fencing-epoch convention |

Kubernetes custom resources deliberately use Kubernetes API conventions instead of the portable-document envelope. They remain compact control records; complete plans, snapshots, rendered resources, detailed evidence, and logs stay in the artifact store.

## 7. Operation, evidence, and support data

| Data family | Selected representation | Format | Origin | RHAI-specific content |
| --- | --- | --- | --- | --- |
| Installation snapshot | Canonical JSON Schema document packaged as a typed OCI artifact | **Custom** | **New installer runtime** | Complete last-committed graph, managers, configuration checksums, ownership summary, and recovery state |
| Stage result | Canonical JSON Schema document packaged as a typed OCI artifact | **Custom** | **New installer runtime** | Observed preconditions, actions, postconditions, checkpoint, ownership transfer, concise operation summary, outcome, recovery actions, and evidence references |
| Support- or qualification-gating result | in-toto Statement referring to the stage result or tested product subjects | **Adapt** | Runtime gates are **new installer runtime**; release qualification is a **derived publication** | RHAI verification or qualification predicate and policy decision |
| Detailed logs and traces | OpenTelemetry data model and OTLP-compatible export where available | **Adopt** | **New installer runtime** or referenced existing platform telemetry | RHAI resource attributes, redaction, correlation identifiers, and retention policy |
| Test output | Upstream test-result attestation where compatible; original tool output retained by digest | **Adapt** | Existing CI or QE output is **existing delivery**; installer probes are **new installer runtime** | Stable mapping from tests to component, graph, transition, environment, and product gate |
| Support bundle | Versioned RHAI index plus referenced files, optionally packaged as an OCI artifact or compressed archive | **Custom** | **New installer runtime** assembled from referenced and newly collected evidence | Collection policy, provenance, redaction report, subjects, checksums, and missing-data reasons |
| Software inventory | Existing SPDX or CycloneDX document attached to the relevant artifact or referenced from an installation snapshot | **Adopt** | **Existing delivery** | Installer correlation references only; the installer does not regenerate the authoritative SBOM |

Not every operation result needs a signature. All results require content-digest verification. Results that authorize promotion, establish product qualification, bind an independent approval, or cross a trust boundary should additionally use an in-toto/DSSE attestation under the applicable trust policy.

## 8. Open Component Model evaluation

The [Open Component Model component descriptor](https://ocm.software/main/docs/reference/component-descriptor/) already models component versions, resources, dependencies, access locations, labels, digests, and signatures. OCM also supports moving a component and its resources across registry and air-gap boundaries without changing component identity.

That overlaps with the artifact section of the proposed component release and some disconnected mirroring requirements. It does not directly define RHAI configuration, health, RBAC, manager assignment, migration, rollback, support, or product qualification semantics.

Before adopting OCM, build one prototype that represents:

1. One chart-only component.
2. One component containing a runtime controller and CRDs.
3. Images, Helm chart, CRD lifecycle metadata, SBOM, provenance, and support collector as resources of one component release.
4. A dependency on a shared service or another component.
5. Replication from a connected registry into a disconnected registry.
6. Signature verification before and after replication.
7. A referenced RHAI lifecycle contract without embedding arbitrary unvalidated labels.

Adopt OCM only if the prototype demonstrates stable Go tooling, registry interoperability, offline transport, schema evolution, acceptable operational complexity, and a clean boundary between OCM resource description and RHAI lifecycle policy. Otherwise retain a smaller consolidated RHAI component release built on OCI descriptors.

OCM should not become the parent product release or promotion model merely because it can express component references. Independent variant promotion, compatibility envelopes, manager assignments, and customer-visible product identity remain RHAI product semantics.

## 9. Boundaries on format reuse

- **OCI is not a payload schema.** It supplies storage, digests, media types, indexes, and relationships.
- **An SBOM is not the supported product graph.** It inventories software but does not declare qualification, manager ownership, migration safety, or recovery guarantees.
- **SLSA provenance is not product qualification.** It proves how an artifact was built, subject to its provenance level and trust policy.
- **Helm dependencies are not the product dependency or compatibility graph.** They cannot represent the complete support and migration model.
- **OpenTelemetry is not the operation journal.** Telemetry can be sampled, exported, or unavailable without changing durable checkpoints.
- **Git is not execution truth.** It stores reviewed desired stages; Leases, observed conditions, operation status, and result artifacts remain operational state.
- **Kubernetes CRDs are not large document containers.** They provide compact control APIs and references.
- **Generic workflow formats are not plan semantics.** The RHAI plan controls lifecycle meaning even when another system schedules its finite stages.

These boundaries prevent nominal standards reuse from recreating the coupling or ambiguity that the installer architecture is intended to remove.

## 10. Proposed implementation sequence

1. Inventory existing component and product delivery outputs, their systems of record, formats, identities, signatures, retention, access, architecture coverage, and gaps.
2. Define the shared identifier, OCI descriptor, time, condition, redaction, and artifact-reference types used by RHAI schemas.
3. Define the JSON Schema, RFC 8785 profile, canonical digest test vectors, media-type naming rules, and schema compatibility policy.
4. Prototype an OCM component descriptor and a minimal OCI-descriptor-based alternative using the same component.
5. Publish sample product release, variant manifest, promotion attestation, component release, plan bundle, installation snapshot, and stage result as OCI artifacts that reference existing images and SBOMs.
6. Attach one existing SBOM and available provenance, then create one new qualification attestation through OCI referrers without repackaging the source artifacts.
7. Mirror the complete graph into a disconnected registry and verify that every content and signature identity is preserved.
8. Generate compact `RHAIInstallation` and `RHAIOperation` objects referencing those artifacts and enforce size budgets.
9. Add cross-version compatibility tests before any schema is treated as stable.

## 11. Important open questions

1. What artifacts and evidence does every component delivery pipeline already produce, and where are the coverage and retention gaps?
2. Which SBOM standard and version is authoritative in Red Hat build and release pipelines: SPDX, CycloneDX, or a required mapping between them?
3. Does OCM provide enough value and ecosystem maturity to become the component resource descriptor?
4. Should compatibility envelopes adopt VERS or retain component-ecosystem-native range syntax while always publishing exact qualified alternatives?
5. Which RHAI media-type namespace and permanent schema URLs will be used?
6. What numeric and Unicode restrictions are required for the RFC 8785 canonical JSON profile?
7. Which promotion, qualification, plan-approval, and verification predicates require DSSE signatures, and which trust roots apply in disconnected environments?
8. Which Product Security format is authoritative for installer resolution and advisory presentation?
9. Which evidence types use the upstream in-toto test-result predicate and which require an RHAI-specific predicate?
10. Which artifact relationships must work on registries lacking a complete OCI 1.1 referrers implementation?

## 12. Related documents

- [Installer data overview](installer-data-overview.md)
- [Installer data storage design](installer-data-storage-design.md)
- [Illustrative KServe data artifacts](examples/kserve/README.md)
- [Installer architecture](../architecture/installer-architecture.md)
- [Independent variant promotion](../architecture/independent-variant-promotion-decision.md)
- [Modular-operator component migration](../architecture/modular-operator-component-migration.md)
