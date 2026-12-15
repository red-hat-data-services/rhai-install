---
name: rhai-dependency-inventory
description: "Use when building, refreshing, updating, or migrating a RHAI dependency inventory (docs/inventory/ by default), or answering read-only who-depends, requires, provides, or consumes-what questions: trace module composition, operator prerequisites, webhooks, related images (RELATED_IMAGE_*), and provided/consumed APIs from odh-gitops charts, ADRs, and component sources at a chosen ref. Not for package/SBOM audits, cluster installs or diagnostics, installer code, or authoring other skills."
---

# RHAI dependency inventory

Produce, maintain, or migrate the repository's compact catalog:
`dependencies.yaml` and `dependencies.md` under `docs/inventory/`, grouped into
`platform`, `accelerators`, and `modules`. `docs/inventory/` is the default
location; an explicit request may name a different destination, and in a
repository that already has a catalog, use its established location instead.
If only one of the two files exists, or they live in different places, treat
that as an anomaly and ask rather than guessing which is authoritative.
The catalog records, per module: **external operator prerequisites** (with
installation refs), **directly consumed external APIs**, **functional
components** with their **provided Kubernetes APIs**, the module's aggregated
**provides**, **webhooks** (compact resource-based interception records),
**`RELATED_IMAGE_*` inputs** actually consumed, and per-field research
**coverage**. It is research input for the future `rhai` installer and is
never a qualified or installable release catalog.

## Hard limits

- **Write boundary.** An explicit inventory-write request authorizes only the
  two catalog files at the established or requested inventory location
  (`docs/inventory/` by default). Nothing else in the project tree.
  Never stage, commit, push, or publish automatically.
- **Input compatibility.** Check the live pair's schema before any write.
  An ordinary selected update or refresh against the legacy `components`
  schema stops with both files unchanged and requests explicit
  whole-catalog migration authorization. Mixed or partially migrated input
  (both top-level aliases present, YAML/Markdown disagreeing on schema, or
  entries mixing old and new structures) stops for an authoritative baseline
  or repair decision — never silently enrich, guess precedence, or partially
  write. A fresh build with no existing catalog uses the current schema
  directly. Read-only questions face no gate but must label legacy answers
  and report missing-module-field answers as unavailable, not populate them.
- **Selected updates preserve unrelated facts.** Capture the baseline first.
  Shared platform-definition changes, accelerator-wide changes, and
  inline⇄platform promotion affect unselected modules — list affected users
  and ask first, counting distinct modules (two children of one module do
  not count twice). The same protection covers every unselected module's
  composition, provides, webhooks, images, and coverage. A selected child
  update recomputes only its parent module's aggregate provides/coverage
  within the selected module.
- **No invented facts.** Unknown install mechanisms, refs, channels, API
  owners, purposes, and coverage stay unclaimed with a short local note.
  An OLM channel is not a version; a Helm appVersion or image tag is not a
  chart version; an error message saying "install operator X" is not proof X
  supplies an API; a bundled-but-unreachable CRD is not an integrated API.
  An unknown image value stays `null`; an unset value and unexamined evidence
  are different facts, carried by the value and the coverage status.
- **No cluster, registry, source-repository, or deployment mutation.**
  Research is source analysis only. Reference checkouts are read-only; never
  refresh, fork, or edit them. Image values resolve from frozen sources only.
- **Scratch stays ignored.** Research notes, raw webhook evidence, rehearsals,
  and old→new projection correspondences go to disposable scratch verified
  with `git check-ignore -v <path>`. If no ignored location is evident, ask;
  never edit ignore configuration to make one.

## Workflow

1. **Establish the request.** Which operation — build, refresh, selected
   update (module or child), or explicit legacy migration — and which
   release/refs? Ask when the baseline is ambiguous; never mix version lines.
   Classify the live pair per the input-compatibility gate before writing.
   Confirm the scratch location is ignored.
2. **Load the guide and sources** per
   [inventory-guide.md](references/inventory-guide.md). It defines the
   discovery procedures, the exact output schema, projection/notation rules,
   and the factual pitfalls already hit (API ownership, aggregation gaps,
   rule-resource projection, compact-webhook lossiness, migration gates).
3. **Derive facts:** module roster; functional-component composition with
   purposes and activation conditions; producer-proven provided APIs at child
   and module level; flat external dependency closure with inherited
   conditions; install refs; `consumes` (direct external use); compact
   webhooks (type, intercepted resources, delivered targets, one-sentence
   descriptions); `RELATED_IMAGE_*` consumer lists; and per-field
   coverage (`complete`/`partial`/`unknown` for components, provides,
   webhooks, images).
4. **Write the two files** in the grouped format; render the Markdown from
   the same facts so per-module parity is structural.
5. **Check and report** (exit criteria): run the guide's full checklist —
   structure, schema, notation, coverage, and YAML/Markdown parity per
   module, component, aggregate, and webhook record — plus the regression
   spot-checks against source facts. After any update operation, diff
   unselected facts against baseline; only explicitly authorized changes may
   differ. Report what changed per module/child/API/record, which coverage
   statuses are not `complete` and why, and what remains unknown. Keep the
   evidence log in scratch unless asked.

## Read-only questions

"Who depends on / requires X?" and "who provides / consumes X?" are answerable
without writes: report module-level effective dependency classifications
(required/conditional/optional) with every applicable `when`; resolve
providers via child provides, module provides, and dependency definitions
(distinguishing child ownership from the parent aggregate); report recorded
`consumes` for API use and webhook interception records as distinct facts —
supporting reads live in scratch evidence, not the published catalog. Flattened closure lists no direct paths — never attribute a
module prerequisite to each child, never reconstruct chains from sibling
order, never turn API use into an install requirement. Answer from the
current catalog pair, using same-baseline sources only for missing detail;
bound negative answers to the searched scope. Guidance and full query
recipes: [inventory-guide.md](references/inventory-guide.md).

## Rehearsal and evals when changing this skill

When authoring or materially changing this skill, rehearse it:
[evals/evals.json](evals/evals.json) defines the regression scenarios
(fresh build, no-change refresh, shared-impact approval, alternative-install
transitivity, API attribution traps, routing limits, interception surface
with image classification, moved handlers, unknowns/conflicts/coverage,
module composition and aggregation, legacy migration gates, and read-only
relationship questions). Run the build, migration, selected-update and
negative cases with scratch fixtures; walk the rest against the guide.

## Routing exclusions

Do not use this skill for: application package dependency audits or SBOMs,
cluster installation/upgrade/diagnostics (use installer/deployment skills),
implementing the `rhai` CLI, or creating/modifying skills (use whatever
skill-authoring guidance your environment provides). An explanation-only
question reads sources and the catalog but does not rewrite either.
