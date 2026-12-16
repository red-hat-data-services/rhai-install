---
name: rhai-operators-assessment
description: "Use when creating, refreshing, or answering questions about RHAI/ODH component operator-replaceability assessments under docs/research/operators/ (one composite report per logical component plus the docs/research/operators.md index), or when deciding whether a component's operator duties are chart-renderable, lifecycle procedures, generic reconciliation, or genuinely bespoke. Not for dependency inventories (use rhai-dependency-inventory), cluster installs, or implementing replacements."
---

# RHAI operator assessment

Assess one logical RHAI/ODH component — module operator, domain controllers,
runtime operands, and their interactions — and decide which duties require a
live controller versus chart/install-time/CLI/generic mechanisms. Publish one
report per logical component plus one index row. Evidence is source analysis;
no deployment, no capability loss approved, no predetermined keep/remove
answer.

> **All outputs are assessments, not decisions.** Nothing produced by this
> skill has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product and
> engineering sign-off. Every report and the index carry this disclaimer.

## Outputs and authority

- Default outputs: `docs/research/operators/<component>.md` and the matching
  row in `docs/research/operators.md` (both relative to the target
  repository).
- Read-only questions never authorize report/index writes.
- Update only the selected component's report and row; preserve unrelated
  rows. A repeated unchanged-input refresh is semantically idempotent.
- Never stage, commit, push, or publish merely because the skill ran; the
  caller's task instructions own commits.

## Workflow

1. **Establish the request.** Which component, which operation (assess,
   refresh, read-only question), which refs? Default baseline is latest
   observed default-branch heads; explicit user refs override. Freeze and date
   every source. Ask when the boundary is ambiguous; never mix version lines.
   Confirm scratch under ignored `.context/tmp/`.
2. **Bind the boundary and sources** per the
   [analysis guide](references/analysis-guide.md): constituents from current
   registrations and active deployment paths (inventory YAML/maps are leads,
   not proof), module operator included, umbrella platform operator excluded
   as a subject but read for contracts. Composite = one report with
   per-constituent attribution. **Decompose subcomponents**: identify every
   controller the module installs, the CRs each manages, and whether those
   CRs are singleton or multi-instance — a singleton module CR does not
   make the module simple. Consult the
   [platform knowledge](references/platform-knowledge.md) for known
   subcomponent structures, composite traps, upstream/RHAI-only rosters,
   and inventory-soundness findings from the 2026-12 survey. Reuse and
   cross-check inventory facts per the guide's soundness rules.
3. **Derive facts.** Follow registration, gates, watches/caches, RBAC,
   rendering, ownership, runtime readers, consumers, and both ends of every
   inter-component contract (config projection, APIs, data, cleanup
   handshakes). Trace delegated framework behavior at the module's actually
   selected library versions. Separate facts / feasibility / proposals /
   missing evidence.
4. **Classify and test every duty** per the guide: rendering, lifecycle
   procedure, reconciliation, application-runtime; then the genuineness test
   for reconciliation-shaped duties (what converges on what event; application
   property; platform contract). Retention requires showing why alternatives
   fail; removal requires showing the replacement owner.
5. **Evaluate each CRD's value** per the guide: does it express user
   intent (a genuine abstraction) or just wrap configuration? Who creates
   instances (end users vs admins)? Does anything else read the CRD?
   A CRD that fails the value test should be replaced by Helm + Argo CD,
   regardless of controller complexity.
6. **Determine the disposal mechanism** per the guide: the upstream
   relationship is a **weight, not a gate** — evaluate all controllers
   through the CRD value test and Deployment-wrapper test normally, but
   the disposal decision weighs the divergence cost of replacing an
   upstream project (fork maintenance, missed fixes, lost community
   testing). RHAI-only controllers have zero divergence cost. Record the
   upstream relationship and divergence cost per subcomponent.
7. **Write the report** in the [report format](references/report-format.md)
   from the [template](assets/report-template.md): a human-facing body that
   explains the component (what it does → how it works → why it has an
   operator → what could replace it → conclusion and open questions), then
   the evidence appendix with scenario records and narrow, plainly headed
   tables (at most four columns) whose details live in labeled notes.
   Full evidence coverage is unchanged by the presentation.
8. **Update the index** as a projection of the report's frontmatter and
   summary — never a separate assessment. The index carries: the
   assessment disclaimer, the analysis framework, the gist table (Helm
   likelihood per component), subcomponent findings, de-operatorization
   examples (both `rhai` and `helm`, `--namespace` always required),
   database consolidation, global configuration, the upstream/RHAI-only
   roster, and the architectural conclusion. See the
   [report format](references/report-format.md) index contract for the
   exact section order.
9. **Check and report.** Validate frontmatter enums, headings, scenario IDs,
   index parity, and Markdown; cite immutable source paths for material
   claims; bound negatives to searched scope. State which checks ran and which
   are proposals. Read the human body as a fresh reader would: it must
   explain the component and the verdict without the appendix or internal
   IDs, and its claims must not be stronger than the appendix evidence.

## Hard limits

- No cluster/registry/source mutation; reference checkouts are read-only.
- Missing evidence is a named gap — never a fabricated fact, an invented
  chart, a manufactured compatible release, or a silently expanded scope.
- Helm-installing a retained operator is not replacement; removing a module
  wrapper is not removing the domain controller beneath it.
- Do not rewrite dependency inventories or architecture documents; record
  soundness findings in the report instead.

## Evals

When changing this skill, rehearse [evals/evals.json](evals/evals.json)
against the bundled fixtures. Rehearsals redirect all outputs to ignored
scratch, never `research/`; where an eval prompt and its fixture disagree on
behavior, the fixture is the source of truth and the prompt governs
procedure.
