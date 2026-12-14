---
name: cli-flow-preview
description: Summarize and preview CLI flow changes in a rhai branch or pull request, using the current interface and lifecycle contracts.
---

# CLI flow preview

Summarize the user-visible `rhai` flows affected by a change and create a concise, evidence-based preview. This is documentation, not a CLI implementation or a test against a cluster.

## Select and review the source

- Use the requested repository, branch, commit, or pull request. If none is specified, use the current working tree, including relevant uncommitted changes. Record the source revision or PR and whether uncommitted content was included.
- For a PR, inspect its actual head. Read sources for each side independently; do not switch branches or alter the user's working tree. Note if a local or remote source is unavailable.
- Identify the changed files and map relevant changes to CLI scenarios before selecting examples. Inspect changes to architecture, release artifacts, schemas, and operational requirements as well as CLI documents; they may affect a flow without changing command syntax.
- Find the applicable documents in that snapshot. Use the CLI interface for command syntax and documented outputs, the automation and recovery contract for execution rules, and the pilot proposal for scenario coverage. Consult the TUI and installer architecture when relevant. The walkthrough is an optional cross-check, not a required source. Use each document's stated role and precedence; report conflicts with links rather than silently choosing a behavior.
- Do not use a previously generated preview as the source of truth. Follow relevant repository instructions and preserve unrelated user changes.

### Compare with main

When generating a preview, compare the target's source documents directly with the current `main` documents, unless the user selects another baseline. Read the remote's current `main` when available. If only a local `main` is available, identify that limitation rather than presenting it as current remote state. Use the interface, automation and recovery contract, pilot proposal, and other relevant contracts on both sides. No baseline preview file or pinned baseline commit is required.

For a PR, distinguish changes introduced by the PR from upstream changes missing because its branch is behind `main`; do not attribute baseline-only differences to the PR. If history or source access is insufficient, say so rather than assigning a cause.

Print a brief summary of verified user-visible changes and conflicts, grouped by affected scenario, with links to both sources. Identify the target, baseline, and direction of comparison, including uncommitted target changes. Label indirect implications as such, identify added or removed scenarios only when verified, and report uncertainty when evidence is incomplete. Do not label a flow unchanged unless its relevant behavior has been checked; never mix commands, run IDs, or outputs from different revisions.

Do not write comparison notes or a diff into a preview or another file unless the user explicitly asks to save them. If the user also asks for a preview, keep that document focused on the selected revision and report the comparison separately in the response.

## Build the preview

- By default, preview only scenarios affected by the change. Cover explicitly requested scenarios even when they are unchanged; provide a complete lifecycle preview when requested. Consider status and diagnosis, fresh install, Helm upgrade, OLM migration, resume and rollback, saved plans and CI, GitOps, and disconnected installation. Include a scenario only when the source supports it; identify important gaps without inventing a workflow.
- Keep each flow short and show documented commands and outputs, with choices, confirmation, and recovery when relevant. Use supported syntax and keep inputs, run IDs, digests, and results consistent with the same scenario and revision. When no example output is documented, describe the expected behavior without inventing output. Keep plan review and approval separate from execution where the contract requires them.
- Cite the source for each scenario with a working relative link or a commit-specific link. Distinguish commands from example output, and mark excerpts and illustrative or unimplemented behavior clearly. Never claim that commands were run or that a cluster operation succeeded unless verified independently.
- If source documents conflict, describe the affected scenario and competing statements with links; do not present an unsupported reconciliation as the final interface. Separate any recommendation from documented behavior.

## Deliver and verify

When asked to create a preview, write `docs/cli/cli-preview.md` in the selected working tree unless the user specifies another destination, following the repository's draft conventions. If the review confirms no CLI flow impact, say so and leave any existing preview untouched unless the user explicitly requests scenarios or a full preview. If the impact cannot be determined, report the uncertainty instead of claiming there is no impact. When the requested source is another revision, use the destination requested by the user or an isolated temporary location; do not overwrite the current branch with another revision's preview without authorization. A comparison or analysis alone does not require writing a file.

Before delivery, check scenario commands against the interface, pair each output with the correct command and run, verify confirmation and approval steps, and check links and Markdown rendering. Call out unresolved conflicts and any source or verification limitations. Do not execute the documented CLI commands, contact a cluster, commit, push, or configure CI unless separately requested.

## Regression scenarios

When materially changing this skill, exercise relevant [regression scenarios](evals/evals.json) using isolated fixtures. Check change attribution, evidence, preview scope, and preservation of existing files; validate the skill separately with the available skill validator.
