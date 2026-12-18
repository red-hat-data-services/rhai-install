# Report template

Return one GitHub-flavored Markdown body. Use the same body in chat, as a PR comment, or in an Actions job summary. In automation, pass the body as data to the calling workflow. The calling workflow handles publication.

## Finding severity

- **Required** when pinned evidence shows a supported customer or delivery path fails, or a claim the target makes cannot be assessed from its evidence.
- **Advisory** when the finding improves the change without blocking the reviewed scope. Advisory findings never change the verdict.

Each Required finding must cite the baseline text or target claim it traces to; at synthesis, demote any that cannot. A demand for evidence the target never claimed is Advisory or a coverage gap, never Required.

## Verdict

- **Changes required** when at least one Required finding is established. Report material coverage gaps even when an established finding already requires changes.
- **Provisional** when missing baseline or artifact evidence, a selected expert that could not run independently, or a material unresolved disagreement prevents a confident verdict and no established finding requires changes. A role dropped by the panel cap does not by itself make the verdict Provisional, because the cap never drops the role that owns the main risk.
- **Ready** when the reviewed scope has adequate coverage and no Required findings. Use this verdict for the scope stated in the report.

## Template

```markdown
## RHAI Spec Panel · <Ready | Changes required | Provisional>

- **Reviewed** <PR and base/head SHAs, or document and revision; the milestone, product and instance scope and delivery or qualification claims the target states>
- **Baseline** <initiative brief, glossary, and ADR index links at the revisions used, the applicable contracts with their statuses and pinned revisions, any caller-pinned attributed sources recorded as such, and material conflicts or unresolved source-status questions>

<One or two sentences explaining the verdict and its most important consequence.>

### Findings

1. **F1 · <Required | Advisory> · <specific problem>** · <contributing expert roles>
   - **Evidence** <commit permalink and line, or document section>
   - **Impact** <who is affected and what fails or remains undemonstrated>
   - **Resolve** <smallest correction or evidence needed>

### Expert assessments

| Expert | Assessment |
|---|---|
| <Role> | <One sentence on what they checked and concluded. Cite F1 or another finding ID when applicable.> |

### Open decisions

- <Material unresolved tradeoff or dissent, and what would settle it.>

### Coverage gaps

- <Missing evidence, unavailable roles, or checks still needed.>
```

## Writing rules

- Order Required findings before Advisory ones. Assign one ID per deduplicated finding and credit its contributing roles.
- Write "No material findings" under Findings when no finding survives synthesis.
- For each expert that completed the review, give one sentence stating what they checked and the result, including when there was no finding. Use finding IDs for shared concerns.
- Put an unavailable review and each triggered role dropped by the panel cap in coverage gaps, and material dissent in open decisions. Omit expert assessments, open decisions, and coverage gaps when their sections would be empty.
- When a PR triggers more than five roles, add an Advisory finding that names the areas spanned and suggests splitting the change, or notes why one unit is required.
- Use commit-pinned links or repository-relative locations. State when the target is unpublished or when a requested check could only be assessed from partial evidence.
- In comments that may be shared, cite evidence that the audience can access and summarize restricted sources using the repository brief.
- Prefer links to lengthy excerpts and keep only findings that affect a customer, supported path, or delivery decision.
