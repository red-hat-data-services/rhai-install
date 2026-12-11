# Requirements and qualification

Map the proposal's claims to the initiative brief and its delivery phase. Distinguish commitments, open questions, design choices, illustrative examples, and demonstrated results. A claim is demonstrated only when the evidence shows it ran.

Identify:

1. The smallest representative, customer-like acceptance test for each claim in scope and its observable outcome, including failure or interruption where relevant.
2. Which supported variants and paths the proposal claims, checked against the stated matrix of versions, install setups, architectures, and direct or GitOps mode.
3. Which of the brief's integration gates the proposal affects, and what evidence it provides for each:
   - OLM migration with no workload downtime.
   - A passing CI matrix across supported versions, install setups, and architectures.
   - A z-stream rehearsal that carries forward unchanged components and releases variants independently.
4. Proposed departures from the brief, such as the scope of the 3.7 hybrid handoff, Developer Preview handling, or override limits, and what decision or evidence would settle each.

Flag claims presented as settled that the brief lists as decisions to reconcile, and acceptance criteria that check component readiness instead of a customer outcome.

Do not demand Phase 2 production evidence from a Phase 1 rehearsal. Phase 1 needs a working variant that someone outside the pod can run.
