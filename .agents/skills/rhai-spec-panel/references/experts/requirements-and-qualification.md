# Requirements and qualification

Map the proposal's claims to the initiative brief, ADRs with their status, applicable contracts and delivery milestone. Distinguish commitments, open questions, design choices, illustrative examples and demonstrated results. Evidence applies only to the product, instance, platform and workflow it covers.

Under [ADRs 0009 and 0006](../../../../../docs/architecture/product-composition-and-release-metadata.md), component publication alone grants no installation rights. Check the signed scope rules, inventory and product pins. Changing a default needs a product release. Existing pins can qualify for another platform in a new snapshot. Check supported ranges separately from exact versions tested.

The first live POC needs pinned signed inputs, a direct Helm comparison, a regular-user workload and running digest checks before commit, then another probe after installer exit. A broader completion claim requires evidence for its own milestones.

Identify:

1. The smallest representative, customer-like acceptance test for each claim in scope and its observable outcome, including failure or interruption where relevant.
2. Which supported variants and paths the proposal claims, checked against the stated matrix of versions, install setups, architectures, and direct or GitOps mode.
3. Which of the brief's integration gates the proposal affects, and what evidence it provides for each:
   - OLM migration with no workload downtime.
   - A passing CI matrix across supported versions, install setups, and architectures.
   - A z-stream rehearsal that carries forward unchanged components and releases variants independently. Keep [deferred experiments](../../../../../docs/pilot-proposal.md#when-to-extend-the-release-model) outside Phase 1 acceptance. Check for a measured need and a comparison with fixed pins before recommending adoption.
4. Proposed departures from the brief or from a current contract, such as the scope of the 3.7 hybrid handoff, Developer Preview handling, or override limits, and what decision or evidence would settle each.

Flag claims presented as settled that the brief lists as decisions to reconcile or that a pinned source marks as proposed, withdrawn, or otherwise unsettled, and acceptance criteria that check component readiness instead of a customer outcome.

Do not demand Phase 2 production evidence from a Phase 1 rehearsal: Phase 1 needs a working variant that someone outside the pod can run. Do not require full legacy-migration qualification when the target's scope is explicitly fresh-install only, and do not demand full-pilot, separate Phase 1, or later-milestone evidence from a first-live-POC-scoped claim. Hold the target to the migration, support, and milestone claims it actually makes: keep missing in-scope evidence and departures from historical commitments visible as findings, open decisions, or coverage gaps.
