---
title: "ADR 0009: Adopt product composition and signed payload release metadata"
status: accepted
date: 2026-12-18
role: architecture decision record
---

# ADR 0009: Adopt product composition and signed payload release metadata

> **Accepted on 2026-12-18** by repository owner decision. Acceptance records the architectural direction. It does not claim live pilot evidence, finalized schemas, or measured delivery savings; those remain gated below.

## Context

Runtime delivery and product releases move at different speeds. An OpenShift AI `3.8.2` release (illustrative) runs KServe `0.15.0` with NVIDIA and AMD serving registrations. A new `vllm-nvidia@2.7.1` chart that needs no controller, shared API or provider change should not force a whole product version before customers can use it.

[ADR 0006](0006-independent-variant-promotion.md) answered staggered platform qualification with three signed artifacts — parent product release, variant manifest and promotion record. That model keeps product identity immutable but requires a new product version to qualify any newly published executable choice, including a compatible optional runtime on an already-qualified platform.

The [product composition and release metadata](../architecture/product-composition-and-release-metadata.md) design compared the two models across publication, qualification, update planning, reproduction and maintenance, and proposed the alternative this record accepts.

## Decision

Adopt the product composition and release metadata model:

1. An immutable **Product** release defines the composition: required, default and optional feature bindings, exact bound component versions, runtime defaults and support policy. Its digest never changes after publication.
2. A signed immutable **Payload** snapshot references product releases by digest, lists their qualified platforms, binds one qualification attachment per product entry and lists the exact active runtime offers. A new snapshot changes availability; it never changes a published product.
3. A **qualification attachment** records the approved scopes: platform, accelerator requirements, applicable runtime names, exact executable inventories, controlled values, environment requirements, supported source and target digests, retention, recovery and evidence. Separate partial approvals never combine into a mixed scope.
4. A runtime is a **Component**. An offer makes one exact runtime release selectable for one product, feature and platform within its signed scope. Offers cannot change the controller, shared APIs or provider ownership; those require a product release and a qualified transition.
5. The publisher decides which combinations are supported and publishes them in the signed snapshot. The CLI verifies that the decision applies to the requested target and live installation, pins the snapshot, product, attachment, decision and selected artifact digests in the plan and installation record, and never reconstructs compatibility from version order.
6. One signed multi-product snapshot is the discovery entry point. Independent per-product payloads behind a discovery catalog remain the documented alternative if signing authorities must differ or rehearsals show repeated cross-product delays.
7. Publication changes availability, not cluster state. Only a customer-approved operation changes the cluster, under the existing plan, approval, admission, trust and recovery contracts.

Feature selection uses three policies bound per product feature: `required` features cannot be deselected, `default` features start selected and may be deselected subject to dependencies and qualification, and `optional` features are selected only on request. Runtime defaults choose component versions within an enabled feature; they do not enable the feature.

### Supersession

- [ADR 0006](0006-independent-variant-promotion.md) is **superseded in full**. Parent product releases, variant manifests and promotion records are replaced by Product releases, Payload snapshots and qualification attachments. Its [artifact contract](../architecture/variant-promotion.md) is retained as history.
- [ADR 0004](0004-product-scoped-installation.md) is **amended only in its release-authority clauses**. Its parent, variant and promotion artifact split is replaced by this model, and its rule that qualifying a newly published component release requires a new product release gains one narrow exception: a compatible optional runtime within an approved feature's scope may be qualified through a payload refresh. Everything else in ADR 0004 — product-scoped installation, managed-unit scope and instance identity, customer-owned integrations, and the removal of privileged assembly controllers — stands unchanged and remains `proposed` pending its own review.

## Alternatives considered

- **Keep the ADR 0006 three-artifact model.** It handles staggered platform qualification cleanly and keeps identity immutable, but couples every compatible runtime choice to a new product version and publishes three artifacts per change.
- **Wait for full variant qualification before shipping.** Couples all delivery dates to the slowest lane; already rejected by ADR 0006 and unchanged here.
- **Independent per-product payloads with a discovery catalog.** Viable and kept as the documented reconsideration path; deferred while one authority can sign for all products.

## Consequences

### Positive

- Runtime cadence decouples from product version while composition and defaults stay pinned.
- One discovery entry point; a mirror exports a selected subset.
- Platform availability becomes a payload fact rather than a promotion race, and each offer is an auditable support decision.
- Explicit approved scopes prevent combining partial approvals or silently dropping a registration to make a plan fit.

### Negative

- The publisher maintains offer lifecycle: qualification, retirement, and maintenance continuity for every supported installation in a scope, including retired offers still in use.
- Every supported installation in a scope needs a qualified path before a maintenance release ships.
- Joint evidence requirements may erode the expected savings; no reduction in qualification time has been demonstrated.
- Offline freshness needs a channel revision and expiry mechanism that is not yet decided.

## Evidence gates and reconsideration

Acceptance is a direction, not a validation claim. Before this model is claimed in production:

1. Finalize the schemas (YAML and JSON), the qualification attachment wire format and the CLI's release-identity JSON projection. All current examples are illustrative.
2. Pilot rehearsals measure build-to-availability time, artifacts, approvals and affected deployments for the same runtime change under both models; count eligible, joint-test, reused and withheld combinations per release; and exercise the evidence table in the [design](../architecture/product-composition-and-release-metadata.md#appendix--research-and-pilot-acceptance).
3. Decide offline channel revision and expiry, clock trust, bootstrap and emergency revocation before claiming current offline availability.
4. If the measured saving is small or most changes require joint tests with most peers, reconsider this direction; the superseded model's mechanics remain documented for that case.
