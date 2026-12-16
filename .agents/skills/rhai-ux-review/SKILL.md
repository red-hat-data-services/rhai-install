---
name: rhai-ux-review
description: Review the RHAI installer CLI and terminal UI for usability, accessibility and consistency with automation. Use for critiques of rhai commands, guided journeys, terminal screenshots or PRs that change user decisions, feedback or recovery.
---

# RHAI UX review

Evaluate whether an administrator can identify the target, predict the effect of an action and recover from an interruption. Start with the user's task and the specific decision they need to make. A visual critique can focus on one screen.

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

## Inspect terminal behavior

For layout changes, review a typical 80×24 terminal and a narrow 60×18 pane when possible. Follow focus through resize, scrolling, filtering, help, Enter, Space, Esc and exit as applicable. Check that the highlighted action matches what the key actually does.

- Check focus, selection, dependency and error states with color disabled. Verify essential text survives wrapping and truncation. Count display cells for Unicode artwork.
- On the first picker, check Red Hat OpenShift AI identity and the local-demo label. Give the cluster, primary action and key hints priority over artwork. Check the compact header after selection and the documented artwork behavior on return.
- For PyCharm reports, check the JetBrains terminal fallback and inspect exit for stray graphics responses. Distinguish simulated tests from a session observed in the IDE.

## Gather runtime evidence when appropriate

For an implementation review, first verify that the selected build uses only local fixtures. Use the selected revision's own tests and a fresh state path for each independent scenario. Keep outputs in a temporary directory. Do not use a real cluster or the user's existing mock state. Skip execution when the task is limited to documents, screenshots or static review.

These examples run from the repository root in a disposable shell.

```sh
review_dir="$(mktemp -d)" || exit 1
export RHAI_MOCK_STATE="$review_dir/state.json"
go -C cmd/rhai build -o "$review_dir/rhai" . || exit 1
"$review_dir/rhai" --help
"$review_dir/rhai" status --context demo-helm --format json
"$review_dir/rhai" install --context demo-direct --release 3.7.0 --dry-run --format json
```

Use a terminal or PTY for interactive observations. With redirected streams use `--format json` on supported commands and capture stdout, stderr and the exit code separately. For example, try `install` on `demo-helm`. An unattended request should report a conflict without changing state. A guided run can offer a way forward. Check that the user keeps the same target and that a preview stays read-only.

For targeted evidence, select tests from the reviewed revision. For example, run the following for operation mismatch and compact layouts. Confirm the expected tests actually ran.

```sh
go -C cmd/rhai test -count=1 -v ./internal/cli -run 'TestGuidedOperationMismatch|TestCriticalContentAtTerminalSizes'
```

## Report actionable findings

Lead with the most consequential problems. Use **blocker** for an unsafe or impossible task, **major** for a misleading choice or significant workaround, and **minor** for recoverable friction. For each finding give the scenario, evidence with a source location or screen, user impact, smallest proposed fix and a regression check with an observable result. Separate preferences from defects. If no issue is supported, say what passed and what remains untested.

Return the review in chat unless the user requests another destination. Keep review-only tasks free of repository edits and PR comments. A flow preview or implementation change is a separate deliverable.
