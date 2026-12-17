---
component: <kebab-case-slug>
title: <Human title> operator assessment
assessment_status: partial
assessed_on: YYYY-MM-DD
summary_scope: full-component
summary_scenarios: [<scenario-ids>]
chart_only_today: undetermined
replacement: undetermined
confidence: low
evidence_basis: source-only
---

# <Component> operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

One sentence: what was assessed (component, sources, date) and that this is
source analysis — nothing deployed, no capability loss approved. The body
below stands alone; the appendix substantiates it.

## What this component does

Explain in ordinary language: what problem the component solves, who uses
it, and what those users actually see or do. Name the principal parts and
give each a one-phrase role. Expand any term a general engineer might not
know on first use.

## How it works

Walk through one concrete end-to-end story:

1. What the installer does (who deploys what, from where).
2. What a user does (what they create or submit, in which namespace).
3. What happens next (which part reacts, what it builds or serves).
4. Where data lives (databases, object storage, credentials).
5. What happens on change/upgrade, and on removal (who waits for what,
   what is kept).

For composites: who installs whom, who operates the applications, what the
parts exchange, and why the order matters. Say plainly when two parts are
merely installed together with no direct dependency.

A small diagram may help; it cannot replace these steps.

## Why it has an operator

List the actual jobs in plain words, each with *why somebody must do it*:

- <Job — e.g. "deploy the server and its routes"> — because <reason>.
- <Job that reacts to later events — e.g. "restart the server when its
  database password rotates"> — because <what breaks otherwise>.
- <Job only needed during upgrade/removal — e.g. "run schema migrations
  with the servers stopped"> — because <safety consequence>.

Separate the module wrapper (installer) from the controllers beneath it,
and say which jobs belong to which.

## What could replace the operator

For each job above, say where it could live instead — chart values,
installer/upgrade tooling, a generic helper (named), or "must keep running
as-is" — and what change that requires. Mark clearly what exists today,
what is a source-supported candidate, and what is only proposed.

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| <job> | <current owner> | <alternative or "none identified"> | <gap or caveat in a few words> |

The table summarizes; the prose above remains the explanation.

## Conclusion and open questions

Answer plainly: Does the chart alone suffice today? After which changes
could the operator go, and what must keep running regardless? What is
still unproven or needs a product decision, and what would break if a
replacement were done incompletely? State scope (default vs optional
features) in ordinary words.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario <ID>** — <human label>

- Sources: <alias@sha, chart repo/path/ref or "none identified">
- Capabilities/profile: <gates and defaults>
- Bounds: <support/proposal status; not-a-qualified-release caveats>
- Chart-only today: <verdict>; Replacement: <verdict>; Confidence: <level>

Projection and aggregation rationale over `summary_scenarios`.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |

Boundary decisions, rejected/missing sources, pin-vs-HEAD differences, and
inventory soundness records as labeled notes.

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |

CRD-definition vs instance scope, watches/caches, permissions and consumers
in notes under the rows that need them.

### Component interactions and lifecycle ordering

| From → to | What is exchanged | Why it matters |
| --- | --- | --- |

Under each row that has ordering/failure semantics, a note with the
numbered protocol and exact keys.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |

Per-duty notes: trigger/inputs, desired/observed state, outputs, gates,
evidence. Type is `rendering` | `lifecycle-procedure` | `reconciliation` |
`application-runtime`.

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |

Behavior/security changes and evidence gaps in notes.

### Lifecycle, security and integration contracts

- Migration/failure/recovery: <or evidenced "not applicable">.
- Secret/CA delivery and reload: <...>.
- Authorization: <...>.
- Status/discovery: <...>.
- Deletion/retention: <...>.

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |

### Namespace version independence and ownership handoff

Blockers and multi-instance analysis; greenfield vs takeover (SSA
ownership, owner-ref GC, field-manager conflicts, competing writers).

### Residual machinery and required changes

Retained/alternative owners, change dependencies, product trade-offs
requiring approval.

### Evidence gaps and next validation

- <Open question> → <check: setup, stimulus, expected observation, failure
  criterion>.

Performed checks (static/render only) vs proposed POC, labeled unexecuted.
