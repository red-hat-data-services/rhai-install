---
name: rhai-architecture
description: Compare installer architecture alternatives, review a proposed decision or draft an RHAI ADR. Use for durable design choices and trade-offs affecting ownership, upgrades or recovery.
license: Apache-2.0
---

# RHAI Architecture Decisions

Start with the decision the team needs to make. For a review, evaluate the proposal in place. For a drafting request, follow the local ADR format.

## Establish context

Read the [ADR index](../../../docs/adr/README.md), the relevant records and the affected section of the [initiative brief](../../../docs/initiative-brief.md). Check the status in each record. Distinguish proposals, withdrawn options, observed prototype behavior and live evidence. Trace the customer task through an install, a change and an interruption. Identify the constraints that survive all three.

## Compare options

Include the current approach where viable. Evaluate each option against the same criteria. For a chart boundary decision, use a table like this one.

| Criterion | Evidence to collect for each option |
| --- | --- |
| Customer impact | Existing configuration, identity, workload continuity and required administrator actions |
| Ownership | Who writes the resource now, after handoff and during rollback |
| Operation | What upgrades independently and which consumers must be verified |
| Recovery | Last reversible step, durable evidence and responsible actor |
| Delivery | Implementation effort, maintenance cost and qualification gaps |

For each material trade-off, name a scenario that could change the recommendation. For example, disable one of two consumers of the same provider and check what remains. Use the [pilot](../../../docs/pilot-proposal.md) to identify missing evidence.

## Return a decision or a review

For a review, give the recommendation, alternatives, consequences and evidence gaps with file locations. Identify what would change the verdict. Keep operational steps, CLI flags and sample manifests in their respective contracts.

When asked to write an ADR, check for an existing record on the same choice first. Follow the index numbering and frontmatter, explain the context, proposed decision, options, consequences and reconsideration criteria, and update the index. Start new records as proposed. Link supporting implementation details and explicitly identify any superseded assumption. Do not infer acceptance from implementation progress.

Adapted for this repository from [anthropics/knowledge-work-plugins · architecture](https://github.com/anthropics/knowledge-work-plugins/blob/f25a35d97b8f776bae5361a19172c4d23b7694d6/engineering/skills/architecture/SKILL.md) ([Apache-2.0](../../../LICENSE)). The workflow and examples have been modified for RHAI.
