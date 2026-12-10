---
name: rhai-dependency-inventory
description: "Use when building, refreshing, or selectively updating a RHAI dependency inventory (docs/inventory/ by default), or answering a dependency question read-only: trace component operator prerequisites from odh-gitops charts, ADRs, architecture-context, and component sources at a chosen ref; flatten transitive dependencies; attribute provided/consumed external APIs. Not for package/SBOM audits, cluster installs or diagnostics, installer code, or authoring other skills."
---

# RHAI dependency inventory

Produce or maintain the repository's compact component dependency catalog:
`dependencies.yaml` and `dependencies.md` under `docs/inventory/`, grouped into
`platform`, `accelerators`, and `components`. `docs/inventory/` is the default
location; an explicit request may name a different destination, and in a
repository that already has a catalog, use its established location instead.
If only one of the two files exists, or they live in different places, treat
that as an anomaly and ask rather than guessing which is authoritative. The catalog records **external
operator prerequisites** (with their installation refs) and **external APIs**
(provided by dependencies, directly consumed by components) as research input
for the future `rhai` installer. It is never a qualified or installable release
catalog.

## Hard limits

- **Write boundary.** An explicit inventory-write request authorizes only the
  two catalog files at the established or requested inventory location
  (`docs/inventory/` by default). Nothing else in the project tree.
  Never stage, commit, push, or publish automatically.
- **Selected updates preserve unrelated facts.** Capture the baseline first.
  Changing a shared platform definition, its refs/provides, or an
  accelerator-wide `requirement`/`when` affects unselected components. So does
  **promoting a single-consumer inline definition to platform, or demoting a
  platform definition back to inline**, because another component now needs it
  or no longer does — unselected components gain or lose definitions either
  way. List the affected users and ask before expanding the write scope.
  Without approval, keep both files unchanged and report the blocker.
- **No invented facts.** Unknown install mechanisms, refs, channels, and API
  owners stay unclaimed with a short local note. An OLM channel is not an exact
  version; a Helm appVersion or image tag is not a chart version; a Provider
  error message saying "install operator X" is not proof X supplies an API.
- **No cluster, registry, source-repository, or deployment mutation.** Research
  is source analysis only. Reference checkouts are read-only; never refresh,
  fork, or edit them for inventory work.
- **Scratch stays ignored.** Research notes and rehearsals go to disposable
  scratch that you have verified is ignored (`git check-ignore -v <path>`);
  pick the scratch convention your environment provides — do not assume a
  specific directory name. If no ignored scratch location is evident, ask for
  an approved one; never edit `.gitignore`, local exclusions, or global
  configuration to make a location ignored.

## Workflow

1. **Establish the request.** Determine which operation — **build** (create the
   catalog from sources), **refresh** (re-derive against a newer baseline), or
   **selected update** (one or more named components) — and which release/refs
   to study. If the baseline is unspecified or ambiguous, ask; never guess a
   release or mix version lines. Confirm the scratch location is ignored before
   writing any notes.
2. **Load the guide and research sources** per
   [inventory-guide.md](references/inventory-guide.md). It defines the discovery
   procedure, the exact output schema, and the factual pitfalls this workflow
   has already hit (API ownership, aggregated APIs, conditional transitive
   closure, install-mechanism alternatives).
3. **Derive facts:** component roster, flat operator dependency closure
   (prerequisites of prerequisites as siblings, with conditions inherited),
   install refs, `provides` (supplier-proven), and `consumes` (directly used).
4. **Write the two files** in the grouped format; render the Markdown from the
   same facts so per-component parity is structural.
5. **Check and report** (exit criteria):
   - YAML parses with a duplicate-key-rejecting loader; three groups present;
     platform references resolve uniquely and carry no refs/provides; inline
     entries carry refs+provides; no inline name collides with or repeats
     across components (repeats mean a missed promotion — see the gate above);
     refs/versions use the correct semantics; conditional entries all carry
     `when`; requirement values in the allowed set; `provides`/`consumes`
     sorted, unique, exact `plural.group`. The guide's checklist, not this
     summary, is the authoritative check list.
   - Flat closure spot-checks against source facts (the guide's regression
     list); a parser cannot establish semantic completeness.
   - YAML/Markdown parity per definition/component, not just string presence.
   - After a selected update: diff unselected facts against baseline — only
     approved shared/accelerator impacts may differ.
   - Report briefly: what changed per component/definition/API and what remains
     unknown. Keep the evidence log in scratch unless asked.

## Rehearsal and evals when changing this skill

When authoring or materially changing this skill, rehearse it:
[evals/evals.json](evals/evals.json) defines the six regression scenarios
(fresh build from a synthetic fixture, no-change refresh, shared-impact
approval, alternative-install transitivity, API attribution traps, and routing
limits). Run the build and selected-update cases with scratch fixtures; the
refresh case may run against the repository's real baseline — the untouched
git state is its safety net, and the live catalog files must end unchanged;
walk the others through mentally against the current guide.

## Routing exclusions

Do not use this skill for: application package dependency audits or SBOMs,
cluster installation/upgrade/diagnostics (use installer/deployment skills),
implementing the `rhai` CLI, or creating/modifying skills (use whatever
skill-authoring guidance your environment provides).
An explanation-only question about dependencies reads sources but does not
rewrite the catalog.
