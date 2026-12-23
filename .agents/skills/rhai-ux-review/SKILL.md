---
name: rhai-ux-review
description: Audit RHAI CLI and TUI usability, accessibility and automation. Use for command design reviews, guided journeys, terminal screenshots, visual comparisons and PRs that change user decisions, feedback or recovery.
---

# RHAI UX review

Evaluate whether an administrator can identify the target, predict the effect of an action and recover from an interruption. Start with the user's task and the specific decision they need to make. A visual critique can focus on one screen.

## Choose the review scope

For a full CLI and TUI audit, use all four local guides on the same task. For a focused request, read only the relevant guides. Each guide credits its inspiration and works offline without installing another skill.

| User question | Guide | Evidence to bring back |
| --- | --- | --- |
| Can I discover and script this command? | [Command design](references/command-design.md) | Help path, invocation, inputs, streams and outcome |
| Can I operate this screen in my terminal? | [Terminal interaction and accessibility](references/terminal-interaction.md) | Keys, focus, dimensions, redraw and exit behavior |
| Where will an administrator get stuck? | [Usability walkthrough](references/usability.md) | Decision, expectation, feedback and recovery |
| Which layout makes the decision clearer? | [Visual review and comparison](references/visual-review.md) | Annotated evidence, comparable ratings and a concrete revision |

Apply the RHAI checks below to the requested scope. Merge overlapping observations into one finding per user problem. A hidden confirmation target matters more than a high visual score.

## Establish the evidence

- Identify the requested revision or PR, including relevant local edits when reviewing the working tree. For a PR, compare the head with its merge base. Trace changed behavior to the diff before calling it a regression. Review other revisions without switching the user's checkout.
- For the runnable mock, consult the [mock guide](../../../cmd/rhai/README.md), [generated reference](../../../cmd/rhai/reference.md) and relevant source and tests under `cmd/rhai/internal/cli` and `cmd/rhai/internal/mock` in that revision.
- For design intent, choose the relevant [interface](../../../docs/cli/cli-interface.md), [TUI](../../../docs/cli/cli-tui.md) or [automation and recovery contract](../../../docs/cli/cli-automation-and-recovery.md). Use the [pilot](../../../docs/pilot-proposal.md) for qualification scope. Distinguish observed behavior, proposed behavior and unverified assumptions. A proposal can identify a design gap without proving a regression.
- For screenshots, record the visible state and dimensions if known. Do not infer keyboard behavior, exit codes or an unseen approval step. For documentation alone, describe a walkthrough and identify what needs runtime verification.

## Walk the relevant journey

For a workflow review, follow a common path and a credible failure or reversal. At each decision record what the user can see, what they can do and what is carried forward. Choose examples supported by the target revision.

| Starting point | Questions to test |
| --- | --- |
| Empty cluster or existing installation | Can the user see the cluster, product, installation and owner before acting? Does the recommended action match discovery? Can someone who started the wrong task continue without carrying stale consent or output paths? |
| Feature bundles and prerequisites | Can users distinguish selected, required and blocked bundles after filtering? Is the reason and remedy visible? Does retry preserve valid choices and recheck state? Does the plan distinguish reuse, administrator action and explicit provisioning consent? |
| Review, approval and execution | Can users distinguish a preview, saving a plan, writing GitOps files and changing an installation? Are the target, material changes, approval digest and rollback boundary legible before confirmation? Can they safely back out? |
| Migration or interrupted operation | Do status, diagnosis and the TUI agree on the run, checkpoint and eligible next action? Can users distinguish a paused run from a failure and workload verification from platform readiness? |
| Headless operation | Can users discover the path from `rhai --help`? Compare equivalent CLI and TUI decisions on identical inputs. Check prompts, stdout, stderr, exit status, JSON parsing and copyable next steps. Verify the plan digest only when state and executable inputs match. |

Prefer the smallest change that removes friction. Check whether discovery, a clearer default or a better next action solves the problem before proposing another flag. Keep an explicit choice when the target is ambiguous or approval is required.

## Gather runtime evidence when appropriate

Skip execution for documents, screenshots or static reviews. For a runtime review, work in a disposable shell from the repository root. Set `review_target=working-tree` for local edits or set `review_target` to the verified full commit ID for a PR head or historical revision. If unavailable, report the evidence gap. Use the same source for inspection, build and tests.

```sh
review_dir="$(mktemp -d)" || exit 1
case "${review_target:?select working-tree or the reviewed commit}" in
  working-tree) source_dir="$PWD" ;;
  *)
    source_dir="$review_dir/source"
    mkdir "$source_dir" || exit 1
    git archive -o "$review_dir/source.tar" "$review_target" || exit 1
    tar -xf "$review_dir/source.tar" -C "$source_dir" || exit 1
    ;;
esac
cd "$source_dir" || exit 1
```

Verify the selected revision supports offline fixtures and use `--demo` explicitly when available. For older fixture-only revisions without the flag, omit it only after confirming that they cannot access a cluster. Check release and fixture names in that revision. Keep outputs in the temporary directory and start each independent scenario with a fresh state path. Do not use a real cluster or the user's existing mock state.

```sh
export RHAI_MOCK_STATE="$review_dir/status.json"
go -C cmd/rhai build -o "$review_dir/rhai" . || exit 1
"$review_dir/rhai" --help
"$review_dir/rhai" --demo status --context demo-helm --format json
export RHAI_MOCK_STATE="$review_dir/preview.json"
"$review_dir/rhai" --demo install --context demo-direct --release 3.7.0 --dry-run --format json
export RHAI_MOCK_STATE="$review_dir/conflict.json"
conflict_exit=0
"$review_dir/rhai" --demo install --context demo-helm --release 3.7.1 --dry-run --format json \
  >"$review_dir/out.json" 2>"$review_dir/err.txt" || conflict_exit=$?
```

Inspect `conflict_exit`, parse `out.json` and check `err.txt` separately. The current mock should return exit 1 and `DEPLOYER_CONFLICT` without writing state. Omitting the release tests missing input instead. For guided behavior, use a terminal or PTY and check whether the alternative preserves the selected cluster and preview intent.

For targeted evidence, select tests from the reviewed revision. For example, run the following for operation mismatch and compact layouts. Confirm the expected tests actually ran.

```sh
go -C cmd/rhai test -count=1 -v ./internal/cli -run 'TestGuidedOperationMismatch|TestCriticalContentAtTerminalSizes'
```

## Report actionable findings

Lead with the most consequential problems. Use **blocker** for an unsafe or impossible task, **major** for a misleading choice or significant workaround, and **minor** for recoverable friction. For each finding give the scenario, evidence with a source location or screen, user impact, smallest proposed fix and a regression check with an observable result. Separate preferences from defects. If no issue is supported, say what passed and what remains untested.

Return the review in chat unless the user requests another destination. Keep review-only tasks free of repository edits and PR comments. A flow preview or implementation change is a separate deliverable.
