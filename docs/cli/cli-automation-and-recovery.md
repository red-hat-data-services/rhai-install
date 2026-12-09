---
title: OpenShift AI CLI Automation and Recovery Contract
status: draft
date: 2026-12-09
role: proposed automation and lifecycle contract
---

# OpenShift AI CLI automation and recovery contract

This draft defines the shared plan, execution, and recovery behavior for the CLI, TUI, and automation. Use the [CLI interface](cli-interface.md) for commands and output, the [quickstart](cli-quickstart.md) for a first workflow, and the [installer architecture](../architecture/installer-architecture.md) for the system design.

[Preview modes](#choose-how-to-run-an-operation) · [Saved plans and CI](#saved-plans-and-ci-workflow) · [Compatibility and recovery](#compatibility-and-recovery-contracts) · [Implementation and documentation](#go-implementation-and-documentation)

## Choose how to run an operation

Every install, upgrade, and migration resolves a plan. In an interactive terminal, choose a task from Home or run `rhai install`, `rhai upgrade`, or `rhai migrate` to enter the same Bubble Tea workflow directly. Supplied inputs skip their pickers. Even with all inputs supplied, a guided mutation opens review and requires confirmation of the displayed canonical digest. Any executable change requires a fresh review.

For either preview mode, a fully specified command prints the result and exits. If an interactive terminal preview needs choices, it opens only the missing pickers before displaying the result. JSON output and invocations with redirected stdin or stdout never open screens or prompt. Non-interactive previews require the same explicit inputs as CI planning; report missing required inputs and exit `2`. Direct invocations of `rhai status`, `rhai doctor`, and `rhai --help` use ordinary command output.

- `--dry-run` displays the preview in text or JSON and exits without saving a plan file or changing the cluster. It works in a terminal, a redirected shell, and CI.
- `--output FILE` previews the change, writes the resolved plan as human-readable, secret-redacted JSON on success, and exits before execution. It works in the terminal and in CI. For non-interactive planning, supply all required inputs.
- Combining `--dry-run` with `--output FILE` is invalid usage (exit `2`).

Both modes use the same planner and redact secret values. JSON previews include the target, proposed changes, dependencies, blockers, and the plan digest when planning succeeds. A successful preview exits `0`; a blocked preview exits `1`. A dry-run preview does not authorize execution. To apply changes later, save and review a plan. See the [CI examples](cli-walkthrough.md#review-and-apply-from-ci).

### When a preview is blocked

A blocked preview names the target, explains the problem in plain language, states that the cluster was untouched, and gives one specific correction. For invalid configuration, identify the file, key, and line when known. Include the same location in JSON diagnostics. For a missing permission or incompatible service, identify the affected resource and the action the administrator can take.

In a guided session, keep the current choices. After a correction, **Retry checks** reloads any edited config and rebuilds the preview. Offer **Edit selection** for picker choices, **Save selection and exit** when there are reusable choices, and **Exit**. Saving uses the existing config format and prints the command to reopen it. It saves secret references only. A retry that passes returns to review and still requires explicit confirmation before cluster changes. On success, a dry run ends at the preview and `--output FILE` saves the plan. In CI or JSON mode, report the correction and exit without prompting.

## Saved plans and CI workflow

### Contents and execution

Guided commands, automation, and the TUI use the same planner and executors. Planning discovers live state and records the proposed changes. The core canonically encodes the executable payload and computes its digest without including the digest or approval envelope themselves. Any change to executable inputs or actions changes the digest. Plan files include references to secrets and omit their values.

Before applying or rendering a saved plan, validate its envelope, recompute the payload digest, and compare it with the embedded digest and approval. A mismatch blocks cluster changes and GitOps output.

After saving a plan, print its actual path, full digest, and the applicable apply or render command. Guided execution shows the plan and digest inline before confirmation. If execution stops partway, the result and subsequent status read identify the existing run or saved plan needed for recovery.

A plan is a versioned `rhai` artifact. It records:

- **Target and release.** The operation, deployer, product, installation, kubeconfig context, cluster identity, source and target product versions, normalized variants, release channel and reason, and advisory identifiers.
- **Artifacts and components.** Parent-release, variant-manifest, and promotion-record digests. Resolved component versions, digests, and qualification status. Directly changed, transitively changed, and retained component sets.
- **Changes and preconditions.** Normalized inputs, proposed resource actions, dependency installs and reuse, customer inputs, current owner and relevant state, and required installation and shared-dependency lock scopes.
- **Verification and recovery.** Verification criteria, `recoveryClass`, `rollbackBoundary`, retained source artifacts, backup or forward-recovery requirements, and canonical `planDigest`. A migration plan also records the complete installation handoff, resources to preserve, component journal steps, checkpoints, and rollback prerequisites.

Automation executes the original saved plan artifact with an independent approval binding. Plans with blocked checks are ineligible for execution. An incompatible dependency diagnostic includes observed and supported versions, the owner when known, and the resolution. Missing permissions or customer inputs identify the affected check and the action required.

Show the effective selection and a summary of planned resource changes. Identify affected resources by kind, namespace when applicable, and name. For updates, show the relevant before and after values with secrets redacted. Mark a plan with no changes explicitly so operators and CI can distinguish it from a blocked plan.

#### Execute an approved plan

The approved digest authorizes the exact saved actions. The plan determines the operation, product, release, configuration, deployer, and required mutation scopes. `apply` accepts runtime controls such as `--timeout` and `--format`. Before changes, the executor:

1. Verifies the approval binding.
2. Acquires every installation and shared-dependency Lease in deterministic name order and records each fencing epoch. If any scope is unavailable, it releases all acquired Leases.
3. Rechecks context resolution, cluster identity, current owner, permissions, artifacts, and relevant state.

Block a tampered or stale plan before workload or ownership writes and print the exact recovery or replan action. When Argo CD owns resources targeted by a direct plan, report `DEPLOYER_CONFLICT` and identify the owning application.

If a conflicting operation holds a Lease, report `OPERATION_IN_PROGRESS` without starting another write. Identify the scope, active operation, holder, run ID, and expiry when available, and tell the administrator which `rhai status` command to run. Holders renew Leases while a stage runs. Lease-renewal failure, a changed fencing epoch, or a conflicting journal `resourceVersion` stops the core before its next Kubernetes mutation. A replacement process may take an expired Lease only after reconciling live state with the last durable journal step.

#### Retry or resume

Before continuing, `resume`, `commit`, and `rollback` reacquire the plan's required Leases in deterministic order, record fresh fencing epochs, and use journal `resourceVersion` compare-and-swap.

An interrupted or partial apply reports completed and pending actions. Reapplying an install or upgrade plan rechecks recorded progress against live state and retries unfinished actions if the plan still applies. If unrelated drift invalidates the remaining work, require a new plan. A repeated successful apply reports completion without changing the cluster.

When migration execution creates or finds a run, include its run ID in the result (`runId` in JSON). Once a migration run exists for the plan, reapplying the plan reports the existing run and its next action. Use `rhai resume` to continue it.

See [review and apply from CI](cli-walkthrough.md#review-and-apply-from-ci) for an end-to-end example.

#### GitOps and disconnected execution

For GitOps, select `--deployer argocd` while planning, inspect the plan, approve its digest, and pass both to `rhai render`. The plan selects the render format. `apply` accepts direct plans, and `render` accepts GitOps plans. The output contains immutable stage bundles plus the desired run ID, plan digest, and current stage.

A digest-pinned stage Job acquires the required Leases, writes the durable journal result, and exits. Advancing or committing requires passing prerequisite journal results and a reviewed Git change to the desired stage. Rollback also uses a reviewed Git change and may start from an eligible failed or interrupted checkpoint after checking its recovery prerequisites. Stage-scoped RBAC is removed as the stage advances. Argo CD must not prune or overwrite Lease, fencing-epoch, or observed journal fields.

For a disconnected operation, use pinned parent, variant, and promotion artifacts with the prepared registry. Preflight checks dependency and Job artifacts by digest, including source and rollback artifacts for migration.

### Writing a plan for CI

Supply the inputs explicitly and stop the job if planning fails. After approval, pass the plan and its independently recorded digest to the execution job as a protected input. Do not derive the approval digest again from the plan in the execution job. A trusted signed approval attestation can carry the same binding. The CLI rechecks the approval binding, target, required locks, and live state before changing the installation. See the [CI quickstart](cli-quickstart.md#review-and-apply-in-ci) and [CI rehearsal](cli-walkthrough.md#review-and-apply-from-ci).

A successful preview exits `0`, including when the change set is empty. With `--output`, a successful empty plan replaces the previous artifact and applies as a no-op. A blocked preview exits `1` and reports the blocker.

Treat the `--output FILE` destination as belonging to the current planning attempt:

1. Before preflight, invalidate any previous executable plan at that path. Reject an unrelated existing file without modifying it.
2. If the destination cannot be invalidated, stop immediately with a file error. The old file may still exist and the caller must discard it.
3. Publish the complete new plan atomically only on success. On a blocked preview, the path must be absent or contain a non-executable blocked result that `apply` rejects.

CI must check the planner’s exit status before passing the artifact to another job. Use distinct paths for concurrent planning attempts.

### Stale plan example

A stale plan instead produces a blocked result and exit `1`:

```text
$ rhai apply upgrade.json --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Blocked          PLAN_STALE · model-serving configuration changed after review
Cluster writes   0
Next             rhai upgrade --context demo-direct --installation serving-a --version 0.1.0-demo.2 --output upgrade.json
```

## Compatibility and recovery contracts

The following checkpoints describe an `in_place` upgrade and a migration.

```text
Upgrade     prepared → applied → verified → committed
Migration   prepared → adopted → verified → committed
```

An eligible run can roll back before commit. Availability depends on its recovery contract and checkpoint.

### Component compatibility envelope

Each product release declares one default exact version and digest for every component plus an exact qualified set containing that default and any permitted alternatives. New installations use the default. During upgrade, an observed component already in the qualified set is retained unless a dependency, security minimum, denied version, or explicit configuration change requires another version.

Semantic-version ranges may express compatibility constraints, but they never admit an artifact that is absent from the exact qualified list. The CLI reports each resolved component version and one of `default`, `qualified`, or `unsupported`. A version outside the envelope blocks commit and provides a qualified target or corrective action; the installer does not silently downgrade it.

An individually qualified component is not sufficient when the complete combination violates a cross-component constraint or lacks required qualification evidence. In that case, report the conflicting versions and the tested combinations or corrective target; do not imply that all combinations in the per-component lists are supported.

If the customer independently upgraded an installer-managed component to an exact qualified artifact, `rhai upgrade` may produce no action for that component. This retention rule does not adopt Developer Preview software. The installation is recorded as the target product release only after the entire managed component graph, required security floors, health checks, and workload verification satisfy the target and the administrator commits the run. Expanding the qualified list requires a new immutable product version and release record.

### Upgrade recovery contract

Every supported source-to-target pair declares one recovery class in its release record and saved plan:

- `in_place`: the pinned source release can resume without restoring application data. The preferred compatibility window is the target and immediately previous release.
- `restore`: recovery requires a tested backup restore. The preview states the recovery point objective, recovery time objective, and data that may be lost.
- `forward_only`: rollback is unsafe after the displayed irreversible boundary. The preview states the tested forward-recovery action.

An `in_place` upgrade records `prepared`, `applied`, and `verified` while the source remains the last committed release. Source controllers and artifacts remain available, and irreversible cleanup is prohibited. At `verified`, the command stops and prints `rhai commit` and `rhai rollback` with the context and run ID. Commit rechecks fresh target and workload evidence, records the target as the committed release, and permits cleanup. Rollback stops target writers, resumes the pinned source release against compatible APIs and data, verifies the source control plane and workload, and records `rolled_back`.

`resume`, `commit`, and `rollback` follow the [run-selection and execution rules](cli-interface.md#rhai-resume-rhai-commit-and-rhai-rollback). A `restore` or `forward_only` plan does not present an in-place rollback command; it requires explicit approval immediately before crossing its declared boundary and reports the tested restore or forward-recovery procedure instead.

### Migration checkpoints

Migration starts with the approved Operator Lifecycle Manager (OLM) source and pinned target. One run covers every component and shared service in the target manager map; component and dependency-group progress is recorded as internal journal steps and does not close rollback independently. Components assigned to the RHOAI operator remain under it. Before cutover, verify that the source reconcilers being transferred can be stopped and restored while workloads continue operating and their required resources and applicable webhooks remain available. Establish independent probe baselines before handoff. Guided `migrate` and `apply` run preparation and cutover internally, record checkpoints on the cluster, and stop after installation-level verification.

| What `status` shows | What it means | Available action |
| --- | --- | --- |
| `prepared`, interrupted | The plan and rollback prerequisites were recorded. | Use `rhai resume` to continue. |
| `adopted`, interrupted | Ownership transfer started for one or more components; installation-level rollback remains open. | Resume from the checkpoint or roll back. |
| `failed`, checkpoint `adopted` | Adoption completed before a later step failed. | Follow the reported recovery command, or use `rhai doctor` if more diagnosis is needed. |
| `verified` | Every selected target manager, preservation check, webhook, shared service, and independent workload check passed. | Commit the complete installation, roll back while available, or resume to refresh evidence. |
| `committed` | Target ownership for the complete installation is final. The rollback window has closed. | Repeat commit if source cleanup is pending. |
| `rolled_back` | Source management and the workload have been verified. | Recovery is complete. Repeating rollback makes no further changes. |

See the [failed-run status example](cli-interface.md#rhai-status) for a recovery command.

At a verified checkpoint, `resume` rechecks live state and evaluates fresh probe evidence for the same run without repeating cutover or committing. If evidence is missing, stale, or failing, report the blocker and the available next actions. A failed run retains the last successful checkpoint and reports rollback availability separately. Before commit, rollback restores the pinned source manager in place, proves source reconciliation, verifies resource preservation without restoring application data, and repeats the workload check.

`commit` requires a verified run and fresh, passing aggregate probe evidence for the same run. Probe results record each workload identity, timestamps, observed outcomes, and measurements used to evaluate the plan’s thresholds. For an inference endpoint these include the endpoint identity, request and error counts, and latency. Commit checks every required result, rechecks ownership and health across the selected installation, then records the single commit point before retiring only the source resources for transferred components. For a hybrid target, the RHOAI operator and its OLM resources remain for components still assigned to it. Cluster OLM and unrelated operators are always retained. A supported direct migration keeps installation-level in-place rollback available until that commit succeeds. Following the commit point, a repeated commit can retry only unfinished source cleanup. Keep independent probes running through commit or completed rollback and record the final observation windows.

See [migrate from OLM and commit](cli-walkthrough.md#migrate-from-olm-and-commit) for the guided handoff or [migration from a saved plan](cli-walkthrough.md#migration-from-a-saved-plan) for the CI sequence.

## Go implementation and documentation

The CLI and TUI share a Go installer core for planning and execution. The choice of Go, Cobra, and Bubble Tea v2 is explained in the [CLI Implementation Language Decision](../architecture/cli-implementation-language-decision.md).

- Generate the Markdown command reference from the Cobra command tree, check it for drift in CI, and publish it with the corresponding CLI release.
- Publish versioned JSON schemas for saved plans and command output when those contracts stabilize.

## References

See the [CLI interface references](cli-interface.md#references) for the practices that informed this contract.
