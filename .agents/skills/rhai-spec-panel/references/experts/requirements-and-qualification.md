# Requirements and qualification

Map the proposal's claims to the initiative brief, the ADR index with each record's status, the applicable current contracts, and its delivery phase and milestone. Distinguish commitments, open questions, design choices, illustrative examples, and demonstrated results. A claim is demonstrated only when the evidence shows it ran. Map each piece of evidence to the product, instance, platform, and delivery claim it supports: a proposed proof of concept is not a supported guarantee, and evidence from one product, instance, or platform does not cover another. Component publication is an engineering event: a component, chart, or image joins a supported product only through the signed qualification decision that admits it, never through a version range, a shared bundle definition, or source co-location. Under the selected signed-payload model (revised ADRs 0004 and 0006; worked examples in [the release metadata proposal](../../../../../docs/research/runtime-release-metadata-proposal.md)), a payload refresh can qualify an optional runtime offer or a newly qualified platform for an unchanged product version, while changing product-pinned components or defaults requires a product release. Hold each claim to its stated milestone: a first live POC claim owes its own scoped proof — pinned signed inputs, a direct-Helm reference comparison, and a regular-user workload after the installer exits — while a full-pilot or completion claim owes all of its own gates and does not inherit them from a narrower rehearsal.

Identify:

1. The smallest representative, customer-like acceptance test for each claim in scope and its observable outcome, including failure or interruption where relevant.
2. Which supported variants and paths the proposal claims, checked against the stated matrix of versions, install setups, architectures, and direct or GitOps mode.
3. Which of the brief's integration gates the proposal affects, and what evidence it provides for each:
   - OLM migration with no workload downtime.
   - A passing CI matrix across supported versions, install setups, and architectures.
   - A z-stream rehearsal that carries forward unchanged components and releases variants independently.
4. Proposed departures from the brief or from a current contract, such as the scope of the 3.7 hybrid handoff, Developer Preview handling, or override limits, and what decision or evidence would settle each.

Flag claims presented as settled that the brief lists as decisions to reconcile or that a pinned source marks as proposed, withdrawn, or otherwise unsettled, and acceptance criteria that check component readiness instead of a customer outcome.

Do not demand Phase 2 production evidence from a Phase 1 rehearsal: Phase 1 needs a working variant that someone outside the pod can run. Do not require full legacy-migration qualification when the target's scope is explicitly fresh-install only, and do not demand full-pilot, separate Phase 1, or later-milestone evidence from a first-live-POC-scoped claim. Hold the target to the migration, support, and milestone claims it actually makes: keep missing in-scope evidence and departures from historical commitments visible as findings, open decisions, or coverage gaps.
