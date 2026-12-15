---
title: "ADR 0002: Use this repository as the installer POC monorepo"
status: proposed
date: 2026-12-15
role: architecture decision record
---

# ADR 0002: Use this repository as the installer POC monorepo

This record proposes where the installer proof of concept (POC) is developed: this repository becomes the monorepo for the work on the CLI, including the Helm chart sources the installer project maintains and the feature-bundle content. It decides a repository location for the POC, not a product release model. Terminology follows the [shared glossary](../glossary.md). Like every document in this repository, it is a draft under broader review; nothing here is accepted architecture until review ratifies it.

## Proposed decision

Develop the installer POC in this repository as a monorepo.

- The POC work on the `rhai` CLI lives here: the command-line interface, the shared installer core it is built on, and the proposed TUI adapter.
- The Helm chart sources the installer project itself maintains live here. This is where the installer's own charts are developed; it is not a mandate to move every component's application code or every upstream chart into this repository.
- The actual feature-bundle content lives here: the definitions that compose a product release from feature bundles, component releases, and dependencies, as proposed in [feature bundles and product composition](../architecture/feature-bundles-and-product-composition.md).
- The POC's remaining composition deliverables live here beside the bundle content: the parent product release, promoted variant manifests, and promotion records proposed by the [installer architecture](../architecture/installer-architecture.md). Built, deployable artifacts are published to registries and pinned by digest; the repository holds their definitions, not the artifacts.
- Component application implementations stay in their own repositories. This decision is about co-locating installer-facing work — CLI, project-maintained charts, and bundle content — not about consolidating component source.
- This is a POC arrangement. It implies nothing about productization: no release model, versioning scheme, distribution channel, or release coupling between CLI, charts, and bundle content is decided here, and none should be inferred from co-location.

## Context and decision drivers

The initiative calls for a shared architecture, charts and a versioned release record, a CLI, migration support, lifecycle CI, and installation documentation. Phase 1 proves a working variant; the [pilot](../pilot-proposal.md) turns the proposals in this repository into something an administrator can run. Moving from proposals to a working POC means three streams of work must now exist as code:

- A CLI with a shared installer core, specified by the [CLI interface](../cli/cli-interface.md) and the [implementation language decision](../architecture/cli-implementation-language-decision.md).
- Helm chart sources that install the components, within the chart boundaries proposed by the architecture.
- Feature-bundle content that selects components and dependencies, per the composition model.

These streams change together. The CLI renders plans against what the charts can install; the bundle content selects the components those charts deploy; the pilot demos exercise all three at once. During a POC, the boundaries between them are still being discovered, and every cross-stream change would otherwise cross a repository boundary too. The architecture proposals that define these contracts already live here, and the pilot's evidence is recorded here.

## Options considered

### Co-locate CLI, charts, and bundle content in this repository

The repository that already holds the architecture proposals also holds the POC implementation of those proposals. Cross-stream changes are one pull request and one review; the documents and the code that implements them keep each other honest.

### Use separate repositories for the CLI, charts, and bundle content

A repository per stream gives each its own lifecycle, permissions, and release cadence from day one. But the POC has no stable public boundaries to organize around yet — the chart boundaries, bundle schema, and core/adapter split are themselves under review — so the split would encode guesses as structure, and every coordinated pilot change would pay cross-repository coordination and discovery costs during the phase that can least afford them.

### Keep this repository documentation-only and develop the POC elsewhere

The proposals stay here; the implementation moves to one or more new repositories. This preserves the repository's current shape, but the documents and their implementation drift apart, every proposal link about the pilot would point away from the work, and the repository would become an archive of proposals rather than the initiative's working home.

## Why co-location

The POC's value is a working, reviewable whole: a CLI that plans, charts that install, and bundle content that composes. Co-locating them makes each cross-stream change visible in one review and keeps the proposals next to the code that either confirms or falsifies them. The costs of co-location — a mixed-content repository needing clear layout and ownership discipline — are real but are POC-management problems, while the costs of premature separation are architecture problems: fixed structure around unsettled boundaries.

## Consequences

### Positive

- One entry point for contributors: proposals, implementation, and pilot evidence sit together.
- Cross-stream POC changes are proposed, reviewed, and validated as a whole.
- Divergence between a proposal and its implementation becomes visible in the same repository instead of across repositories.
- The pilot demos can be reproduced from a single checkout.

### Negative

- The repository grows beyond documentation and must eventually adopt explicit layout and ownership boundaries between the CLI, charts, and bundle content; that layout is deliberately not decided here.
- The line between project-maintained charts or bundle content and component application code must be kept explicit, or the repository accretes component source it did not decide to hold.
- The presence of running code can be misread as productization or as ratification of the draft proposals; neither follows from this decision.
- If the streams later gain genuinely independent lifecycles, content may need to move out again, and moving code is more expensive than not yet splitting it.

## Adoption conditions

- Component application code is not moved into this repository as part of adopting this decision; only the CLI, the project-maintained chart sources, and the feature-bundle content are in scope.
- The repository's layout, module structure, and build story are proposed separately when the first implementation lands, rather than improvised alongside it.
- Every draft status warning continues to apply to the proposals regardless of implementation presence.

## Relationship to existing work

This record decides only where the POC lives. It does not change [ADR 0001](0001-migration-options.md), the installer architecture, or the feature-bundle composition model; it relies on them as the drafts under review that the POC implements. The [pilot](../pilot-proposal.md) is unaffected beyond where its deliverables are developed.

## Deferred design work

The `FeatureBundle` custom resource originally proposed as a runtime-companion projection surface no longer forms part of the direction under review: [ADR 0003](0003-helm-orchestration-and-journal.md) removes it, and this record's bundle content is composition metadata that selects components and dependencies — not a Kubernetes API. Repository layout, release model, versioning, distribution, and any productization of the POC remain open items for follow-up proposals.
