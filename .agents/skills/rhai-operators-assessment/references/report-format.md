# Report format and index contract

Provenance: user-approved contract 2026-12-15; human-first amendment
2026-12-16. This reference is the skill's self-contained normative copy.

## Purpose

A report must first **explain** — what the component is, how it works, why
an operator is involved, what could replace it, and what remains uncertain —
so a general engineering reader understands both the component and the
verdict without decoding any table. The evidence appendix then substantiates
that explanation for agents and reviewers, and its tables must themselves be
understandable: narrow, plainly headed, one point per row.

> **All reports are assessments, not decisions.** The template includes
> this disclaimer; do not remove it.

## Layout

- Index: `docs/research/operators.md` in the target repository.
- Reports: `docs/research/operators/<component>.md`, lowercase kebab-case
  logical component ID. One report per logical component, however many
  repositories.
- Composite components: one report; module wrapper, domain controllers and
  functional children are separately attributed owners inside it. Never
  duplicate constituent findings as child reports. External prerequisites
  are dependencies, not owned children.
- Exclude the umbrella RHAI/ODH platform operator as a subject; read its
  source for composition and contracts.
- The index links to this skill; each report links back via
  `../operators.md`.

## Frontmatter (exact keys)

```yaml
---
component: <slug>
title: <human title>
assessment_status: complete|partial|unassessed
assessed_on: YYYY-MM-DD
summary_scope: full-component
summary_scenarios: [<ids>]   # nonempty; resolves to appendix scenario records
chart_only_today: equivalent|not-equivalent|undetermined
replacement: chart-only|chart-with-lifecycle-automation|component-controller-remains|undetermined
confidence: high|medium|low|unassessed
evidence_basis: source-only|source-and-static-render|runtime-validated
---
```

- `assessment_status: complete` means every repository and path the
  assessment committed to inspect (the source overview) was read at its
  frozen ref; a dirty/unreadable committed source makes affected claims gaps
  and the status `partial`. When a checkout is dirty but the committed blob
  at the frozen ref is readable and used, claims from the blob are covered
  and working-tree-dependent claims are gaps. `complete` never implies
  runtime qualification.
- `chart_only_today` compares against the **actually identified existing
  chart** (recorded in the scenario record). If no chart is identified, use
  `undetermined` and name the absence — never score a hypothetical chart as
  today's equivalence. The target-model `replacement` verdict is independent.
- A mutable image tag proves nothing about deployed bytes; record image
  evidence separately from source revisions.
- `assessed_on` is the assessment date; per-repo observation dates live in
  the source overview.
- `confidence` is evidence strength for the stated conclusion (including
  confident negatives), not success probability. High source confidence does
  not mean a replacement was built, deployed, or qualified.
- `evidence_basis: runtime-validated` requires real recorded runtime evidence.

## Human-facing body (exact level-two headings)

1. `## What this component does` — purpose, users, and what they get.
   Introduce the principal parts by name and role; expand terminology on
   first use.
2. `## How it works` — a concrete end-to-end walk-through in ordinary
   language: installation, what a user submits, what runs afterwards,
   storage/integrations, changes/upgrades, removal. For composites: who
   installs whom, who operates applications, what the parts exchange, why
   ordering matters. Shared packaging alone proves no data dependency.
3. `## Why it has an operator` — the actual jobs and why somebody must do
   them; installing resources vs. reacting to later changes vs. steps needed
   only during upgrade/removal; the module wrapper vs. the controllers
   beneath it.
4. `## What could replace the operator` — which jobs Helm/configuration
   cover today, which could move to installer/upgrade tooling, which still
   need an active owner; existing mechanisms vs. proposals and required
   changes. An optional compact table (`Work | Who does it | Alternative |
   Limitation`) must not be the sole explanation.
5. `## Conclusion and open questions` — plainly: is the current chart
   sufficient, what could replace the operator after changes, what must
   stay running, why; scope and optional-feature differences in ordinary
   words; confidence and the practical consequence of unresolved evidence;
   what was actually checked vs. what still needs testing or a decision.

A small diagram may help but never replaces the prose. No prescribed line
count; favor a short coherent account over repeated summaries. Never expose
duty IDs, source aliases, or verdict enums as a prerequisite for
understanding the body.

6. `## Evidence appendix (for agents and reviewers)` — exact level-three
   subsections below.

## Evidence appendix (exact level-three headings)

- `### Assessment scenarios and verdict projection` — one labeled record per
  scenario ID (see below); formal projection and aggregation rationale.
- `### Component boundary and sources` — constituent roles, immutable
  refs/dates; inventory soundness records.
- `### Current deployment and scope` — APIs/CRD-definition vs instance
  scope, **cardinality per subcomponent** (singleton vs multi-instance CRs
  and the trigger implication), **CRD value assessment per subcomponent**
  (does the CRD express user intent or just wrap configuration? who
  creates instances and how often? does anything else read the CRD?),
  **disposal mechanism per subcomponent** (Argo CD for static config or
  CRDs that fail the value test — but only once the
  `Reconciliation necessity and alternatives` table lists every
  remaining controller duty (migrations, credential rotation, gating,
  cluster-state reaction) with an established alternative and its
  status; a duty without an established alternative keeps the
  controller; upstream stays — only after the report
  assesses the community's activity and the divergence cost of
  replacement, since upstream ownership is a weight, not a gate;
  genuinely complex stays.
  No shared companion — if configs are static they go in Git; if dynamic
  the upstream controller or RHAI companion already handles them), watches/caches, RBAC, shared names, storage, exposure,
  consumers.
- `### Component interactions and lifecycle ordering` —
  `From → to | What is exchanged | Why it matters` rows with the full
  protocol (ownership, update semantics, failure behavior, ordered steps)
  in a note under each row.
- `### Duty inventory` — `Work | Owner | Type | What it does` rows; trigger,
  inputs, state, outputs, gates and citations in per-duty notes.
- `### Reconciliation necessity and alternatives` —
  `Duty | Ongoing need | Alternative | Status` rows with behavior/security
  changes and gaps in notes.
- `### Lifecycle, security and integration contracts` — short prose bullets;
  evidenced "not applicable" where a family is absent.
- `### OpenShift and vanilla Kubernetes portability` —
  `Feature | Kubernetes option | Required change | Caveat` rows.
- `### Namespace version independence and ownership handoff` — prose or a
  narrow table; greenfield vs takeover (SSA ownership, owner-ref GC,
  field-manager conflicts, competing writers).
- `### Residual machinery and required changes` — retained/alternative
  owners, change dependencies, product trade-offs requiring approval.
- `### Evidence gaps and next validation` — performed checks recorded
  separately from proposed POC; falsifiable checks (setup, stimulus,
  expected observation, failure criterion).

## Simple audit tables

Use tables to compare concise findings, not to store the investigation.

- **At most four columns; three when sufficient.** (The index's five
  columns are fixed and unaffected.) One row = one duty/resource/
  interaction/finding; split mixed rows.
- Plain headers, meaningful names, short statements. An internal ID may
  accompany a name but must never be the only clue.
- Do not compress seven columns into paragraph-sized cells. Long
  assumptions, paths/SHAs, permissions and protocols go in labeled notes or
  key-value records immediately below the row, linked unambiguously.
- A table must preserve the distinction between observed behavior, an
  existing alternative, and an unproven proposal.
- Simplification is display, not deletion: every required evidence field
  (owner, trigger, gates, state, evidence, uncertainty) survives in the
  notes/records.

Scenario **records** replace the seven-column scenario table. Each record
keeps: exact source aliases/SHAs, identified chart repo/path/ref (or explicit
absence), capability/profile gates, bounds/assumptions (default/support/
proposal), chart-only verdict, target verdict, confidence. For a complex
interaction such as removal, give readable numbered steps (who requests,
who acknowledges, what stops before deletion, what survives) with exact
technical keys in a small note beneath.

Example duty row: "Restart after a password change | Component operator |
Shared restart helper | Not verified yet" — its linked record holds the
exact Secret reference, event, restart/reload behavior and source. The
shorter row must not present the helper as equivalent.

## Scenario aggregation

Latest-development and module-bundled source pairs are separate scenarios;
never blend them into an invented coherent release or chart. Split
scenarios where capability or source differences change the outcome; state
unchecked combinations; never invent supported combinations or silently
omit optional capabilities.

Top-level frontmatter is the conservative projection over
`summary_scenarios`, and each scenario follows the same rule: a proven
necessary component-specific controller in any included capability ⇒
`component-controller-remains`; else, if the only candidate owner for a
required ongoing duty is an **unverified proposal**, that scenario is
material-unresolved ⇒ `undetermined`; else the strongest residual owner
decides. Shared runtime and lifecycle automation both project to
`chart-with-lifecycle-automation`, alone or combined; only a scenario
whose residual duties are covered by manifests and built-in controllers
alone projects to `chart-only`. Implemented owners and
source-supported candidates may ground a positive verdict with confidence
justified by that evidence. A scenario whose required consumer cannot
implement a protocol is `undetermined` with the incompatibility as the
blocker — or `component-controller-remains` where the orchestrating side is
proven necessary. List required lifecycle automation even with shared
runtime.

- `chart_only_today`: one demonstrated non-equivalent included scenario ⇒
  `not-equivalent`; only all-equivalent ⇒ `equivalent`; else `undetermined`.
- Portability gaps do not by themselves change a verdict; they live in the
  portability subsection and evidence gaps. Only when no portable target
  exists for a required capability does portability become an index blocker.
- Inventory pairs that agree with each other but were not verified against
  source are recorded as `unverified` — agreement is not verification.
- `summary_scope`: `full-component` (the only defined scope; a narrower
  scope must be added to this enum before use).

## Replacement categories

| Value | Display | Meaning |
| --- | --- | --- |
| `chart-only` | Chart only | Manifests + install-time values cover duties; no special lifecycle automation or replacement live owner |
| `chart-with-lifecycle-automation` | Chart + lifecycle automation | No component-specific controller remains; residual duties covered by CLI/pipeline/Job orchestration and/or a shared runtime (Argo CD self-heal, Reloader) |
| `component-controller-remains` | Component-specific controller remains | ≥1 necessary domain-specific reconciliation duty still needs such a controller |
| `undetermined` | Undetermined | Required evidence or a material decision is missing |

GitOps self-heal counts as shared runtime when it supplies required ongoing
behavior beyond direct Helm and built-in Kubernetes controllers. A
shared-runtime residual, alone or combined with lifecycle automation,
projects to `chart-with-lifecycle-automation`. Existing
built-in controllers are the normal chart baseline. Helm-installing an
unchanged operator/hook/companion is not replacement.

## Writing and fidelity rules

- Lead with what the software does, not the classification system.
- Concrete subjects and verbs: who creates, reads, changes, runs, waits,
  deletes what — and why. Prefer "steps during upgrade" to
  "window-scoped lifecycle procedure"; prefer "a program still has to
  respond when users create a workload" to "a genuine domain-reconciliation
  duty remains."
- An uncertain replacement means "we have not demonstrated X yet," never
  "the operator is unnecessary" or "this can never work."
- A chart that installs a controller does not eliminate its runtime work; a
  sidecar/generic helper is still active machinery.
- Simplification must not introduce false claims, stronger conclusions, or
  contradictions (e.g. "the chart does none of these jobs" when the list
  includes deploying the workload). Preserve conditionals and feature gates.
- Plain language never approves feature loss or weakened security.

## Index contract

`docs/research/operators.md` is the definitive findings document. It
contains the following sections in order:

### 1. Assessment disclaimer

> **These are assessments, not decisions.** Every report and the index
> carry this disclaimer. Do not remove it.

### 2. Analysis framework

Brief description of the four lenses (CRD value, Deployment-wrapper,
disposal, database consolidation). Links to this skill.

### 3. The gist: can each component become just a Helm chart?

A digestible summary table — the first thing a reader sees:

`Component | Helm likelihood | What stays | Why`

- **Helm likelihood**: HIGH (pure Helm + Argo CD), MEDIUM (replaceable
  with modest divergence cost), LOW (wrapper Helm-able but upstream
  controller stays), VERY LOW (multiple controllers must stay).
- **What stays**: the controller or controllers that cannot be replaced
  (upstream name + community size, or RHAI companion name).
- **Why**: one sentence explaining the verdict.

Follow with a one-paragraph summary: "~N can become pure Helm, ~N lose
their wrapper but keep the upstream controller, ~N genuinely need
controllers."

### 4. Subcomponent findings

The detailed analysis:

- **CRDs that earn their place** (table with CRD, why it earns its
  place, what the controller does)
- **Deployment-wrapper CRDs** (table with CRD, what it renders, Helm
  equivalent)
- **CRDs that should not exist** (list)

### 5. De-operatorization examples

Concrete before/after for each HIGH-likelihood component. For every
component, show BOTH:

- **After (CLI)**: `rhai install <component> --namespace <ns>`
- **After (Helm)**: `helm install <name> ./charts/<chart> --namespace <ns> --set ...`

Rules:

- `--namespace` is ALWAYS required — both CLI and Helm; no silent
  defaults.
- CLI and Helm are shown side by side for every component, never one
  or the other.
- Note what the CLI does beyond Helm (dependency resolution, database
  provisioning, migrations, global config).
- Note what the operator did that neither covers (rotation → Reloader,
  status → Argo CD health, etc.).
- MLflow is NOT a singleton — it takes `--namespace` like any other
  multi-instance component.

End with a "what all have in common" section: the operator was doing
`CR spec → render → apply`; the CLI does `resolve deps → provision →
render → register`; Helm does `values → render → apply`; Argo CD does
sync + health + self-heal.

### 6. Database consolidation

Table of components that carry their own database templates and what
they consolidate to. Include the three options (external, shared
singleton, Database Service) and the conditional dependency resolution
pattern.

### 7. Global cluster configuration

Table of value types (static, dynamic, secrets, CLI-resolved) and
where each goes when the platform operator retires.

### 8. Upstream vs RHAI-only

The roster with community sizes and divergence costs. Include the
"mixed case" (platform companions like odh-model-controller).

### 9. The architectural conclusion

The bottom line: ~12 CRDs earn their place, ~18 are indirection
layers. Fewer, better CRDs beat many thin wrappers. No new
infrastructure. Target architecture in bullet form.

---

For the detailed per-component rows:

`Component | Findings | Cardinality | Replaceability | Confidence | Remaining machinery / blocker`

- Component cells carry only the component name; the Findings cell links
  the report (`operators/<slug>.md`). Scope and baseline labels live in the
  report, not the index cell.
- One row per assessed component; no fabricated scores for unassessed
  components; updating one component preserves unrelated rows.
