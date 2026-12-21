---
title: OpenShift AI CLI Automation and Recovery Contract
status: draft
date: 2026-12-09
role: proposed automation and lifecycle contract
---

# OpenShift AI CLI automation and recovery contract

This draft defines the shared plan, execution, and recovery behavior for the CLI, TUI, and automation. Use the [CLI interface](cli-interface.md) for commands and output, the [quickstart](cli-walkthrough.md#quickstart) for a first workflow, and the [installer architecture](../architecture/installer-architecture.md) for the system design.

[Preview modes](#choose-how-to-run-an-operation) · [Saved plans and CI](#saved-plans-and-ci-workflow) · [GitOps](#gitops-execution) · [Compatibility and recovery](#compatibility-and-recovery-contracts) · [Implementation and documentation](#go-implementation-and-documentation)

## Choose how to run an operation

Installation, conversion, return, upgrade and removal each resolve their own plan. Home and the corresponding lifecycle command open the same guided workflow. Supplied inputs skip their pickers. Confirm a direct plan to execute it. For GitOps, confirm the destination to render files locally. Git review approves the rendered change, including the plan digest. Saving a plan never authorizes cluster writes. Changing executable inputs requires a new review.

For a direct `install`, `convert`, `upgrade` or `remove`, `--yes` authorizes the exact plan resolved by that invocation without prompting, including in CI. Supply all required inputs, including an explicit context and an unambiguous installation or product and target; a single product may be inferred from the selected release source. Removal always requires an explicit context and either the installation ID or the unused provider ID. Missing choices fail instead of prompting. Without `--yes`, a non-interactive direct invocation cannot start a mutation. This does not provide independent review of a saved plan. Use the saved-plan workflow when a separate approval is required. `--yes` does not bypass preflight, drift, ownership, or recovery checks and cannot be combined with `--dry-run`, `--output`, or GitOps deployment.

For a migration to several products, a single-product `--yes` cannot expand the approved scope. In automation save and [approve the complete plan](#saved-plans-and-ci-workflow). The plan includes every source and target release, the ownership handoffs, all required Leases, the workload probes and one commit and recovery boundary. Recheck the complete set of target installations before activation. The [deferred provider experiment](../architecture/variant-promotion.md#shared-provider-patches) would use the same aggregate approval with an unchanged provider owner. A change requires a new plan.

Before workload or ownership changes, record the approved `planDigest` and `approvalMode` in the durable run journal. Use `interactive` for direct CLI or TUI confirmation, `cli-yes` for `--yes` and `external` for a digest supplied from the customer's approval record, including reviewed Git. The mode alone cannot identify the reviewer. Resume preserves the recorded approval. A preview, local render or failure before a run starts creates no approval record.

For a [fresh installation](../architecture/installer-architecture.md#151-fresh-installation), the plan identifies the regular-user probes, expected results and approved image inventory. Direct execution and the GitOps commit stage require fresh results for this run and plan, including matching running digests. Neither approval nor workload readiness satisfies this check. On failure, retain the checkpoint and report how to correct the cause and retry verification through the owning deployer.

By default, a direct `in_place` upgrade or migration commits after all required verification and fresh evidence pass. Its preview states that commit closes the rollback window. Use `--pause` to leave the run at `verified` for a separate commit or rollback; record this choice in the plan and its digest. An approved saved plan follows its recorded choice. A failed or blocked verification does not commit and reports the available recovery actions. After interruption, `resume` follows the same recorded choice; a plan set to pause never commits on resume. Other recovery classes retain their declared boundary and approval requirements; if an additional decision is required, unattended execution stops before crossing that boundary.

A dry run prints the preview and exits. In a terminal it opens only pickers for missing choices. JSON output and invocations with redirected stdin or stdout never prompt or open screens; missing non-interactive inputs exit `2`. Direct invocations of `rhai status`, `rhai doctor`, and `rhai --help` use ordinary command output.

| Intent | Invocation | Effect |
| --- | --- | --- |
| Inspect changes | `install`, `convert` or `upgrade` with `--dry-run` | Print a preview. |
| Save a plan for review | Use `--output FILE` on install, conversion, upgrade or removal | Write one redacted JSON plan for either deployer. |
| Execute a reviewed direct plan | `rhai apply PLAN` | Verify approval and live state before changing the target. |
| Render an Argo CD plan | `rhai apply PLAN --render-to DIR` | Check the saved plan and write local files for Git review. |
| Run a reviewed GitOps step | `rhai apply PLAN --stage ID --context NAME --approved-digest DIGEST` | Perform one eligible lifecycle step using the caller's credentials. |

On lifecycle commands, `--output FILE` implies `--dry-run`. Specifying both produces the same plan. Saving a preview never applies a change or renders stages. When also exporting an install selection with `--save-config`, use a different file.

In a terminal, `rhai apply PLAN` offers a directory picker for an Argo CD plan. In automation, use `--render-to DIR` for local output or `--stage ID` for a live GitOps step. Only the live step requires the digest from Git review. Direct plans reject either flag.

Reject conflicting flags, overlapping paths, unrelated files and existing stage directories before touching files. The destination type never depends on its name. Unknown or conflicting ownership blocks planning.

All forms use the same planner and redact secrets in terminals and CI. JSON previews include the target, changes, dependencies, blockers, and, on success, the plan digest. A successful preview exits `0`; a blocked preview exits `1`. A dry run does not authorize execution; save and review a plan to apply changes later. See the [CI examples](cli-walkthrough.md#review-and-apply-from-ci).

### When a preview is blocked

A blocked preview names the target, explains the problem, confirms the cluster was untouched, and gives a specific correction. For invalid configuration, identify the file, key, and line when known, including in JSON. For missing permissions or customer inputs, identify the affected resource or check and the required action. For an incompatible dependency, identify the resource, its observed and supported versions, owner when known, and resolution.

In a guided session, keep the current choices. Offer **Edit selection** for picker choices and, when a config file caused the blocker, **Edit config** to open that file in the configured editor. If no editor is available, show its path and correction. **Retry checks** reloads the config, rediscovers providers, and rebuilds the preview. Also offer **Save selection and exit** when there are reusable choices, and **Exit**. Saving uses the existing config format, retains explicit dependency provisioning choices, and prints the command to reopen it. It saves secret references only. A retry that passes returns to review before cluster changes. On success, a dry run ends at the preview and saves the plan if `--output FILE` was supplied. In CI or JSON mode, report the correction and exit without prompting.

For a missing shared provider, follow the [provisioning rules](cli-interface.md#provision-missing-dependency-providers). For a missing installer-managed dependency that is not shared, the CLI automatically adds the install action to the plan without requiring a `dependencyProvisioning` entry. Preflight makes no cluster changes. Installation occurs only when the approved plan runs.

When a missing dependency blocks planning, report its ID, affected bundles, reason code, and next action. An administrator can install a qualified provider or, where policy permits, grant the execution identity the reported permissions. Retry after either correction. If the executable plan changes, such as when an administrator installs a provider the plan previously proposed to create, review and approve the new digest.

## Saved plans and CI workflow

### Contents and execution

Guided commands, automation, and the TUI use the same planner and executors. Planning discovers live state and records the proposed changes. The core canonically encodes the executable plan content and computes its digest without including the digest or approval envelope themselves. Any change to executable inputs or actions changes the digest. Plan files include references to secrets and omit their values.

Every digest-bound plan records a canonical cluster identity provider, type, and value; the kubeconfig context and API endpoint are display hints only. On OpenShift the provider is `ClusterVersion/version` at `spec.clusterID`. On a qualified non-OpenShift Kubernetes distribution it is the immutable UID of the pre-existing `kube-system` Namespace. Planning must read the provider selected for that distribution and fail closed if it is missing or unreadable; it may not silently substitute a context name or API URL. A distribution adapter may define another stable provider only when the signed product release qualifies it and both execution modes implement the same check.

Before rendering or executing, validate the envelope and recompute the canonical digest. Compare it with the embedded digest and any supplied approval. A mismatch blocks both output and cluster changes. Use [the payload pinned by the plan](../architecture/installer-architecture.md#119-payload-verification). Check the signature, minimum CLI version and referenced digests. A newer publication does not change this plan. Recheck the live cluster before mutation. If the reviewed selection, inventory or relevant preconditions change, replan and review the new digest. On retry, account for completed steps in the journal.

After saving a plan, print its actual path, full digest, and the applicable `rhai apply` command. Interactive `apply` presents the validated saved plan and digest before confirmation, without replanning; see the [apply example](cli-interface.md#rhai-apply). If execution stops partway, the result and subsequent status read identify the existing run or saved plan needed for recovery.

A plan is a versioned `rhai` artifact. It records:

- **Target and release.** The operation, deployer, product, named profile when applicable, installation, kubeconfig context, canonical cluster identity type and value, source and target product versions, normalized variants, release channel and reason, and advisory identifiers. Identify the selected features, runtime names and versions, changed deployments and retained peers. For a transition path, record `requestedTargetRelease`, the one-based `currentHop`, and `transitionPath` with each hop's source, target, recovery class, and boundary.
- **Artifacts and components.** Payload, product and qualification attachment digests, selected scope, applicable rules, exact observed platform versions and effective feature bundles with inclusion reasons. Record exact component releases, artifact digests, qualification and directly changed, transitively changed and retained components.
- **Changes and preconditions.** Normalized inputs and each deployment's effective source and target configuration digests, proposed resource actions, dependency requirements, inclusion reasons, resolved provider modes and lifecycle owners, install and reuse actions, remaining consumers, retention rules, customer inputs, current owner and relevant state, and required installation and shared-dependency lock scopes.
- **Dependency provisioning.** Explicit provisioning choices for applicable dependencies and the resulting actions, including the exact provider to create or reuse, any installation permissions required of the execution identity, and readiness gates for consumers.
- **Verification and recovery.** Stage IDs, dependencies, gates, verification criteria, automatic commit or pause choice, `recoveryClass`, `rollbackBoundary`, retained source artifacts, backup or forward-recovery requirements, and canonical `planDigest`. A migration plan also records the complete installation handoff, resources to preserve, component journal steps, checkpoints, and rollback prerequisites.

Automation mutates the cluster using the original saved plan with an independent approval binding. Plans with blocked checks are ineligible for execution.

Summarize the effective selection and material changes before approval. Make affected resources, identified by kind, namespace when applicable, and name, and redacted before and after values available in preview details. Mark a plan with no changes explicitly so operators and CI can distinguish it from a blocked plan. See the [preview and progress output rules](cli-interface.md#output-and-exit-status).

#### Execute an approved plan

The approved digest authorizes the exact saved actions. The plan determines the operation, product, release, configuration, deployer, and required mutation scopes. For a direct plan, `apply` uses the context selected by `--context`, or the current kubeconfig context if omitted. If neither is available, report the missing context and stop with guidance to supply `--context`. The execution context may have a different name from the planning context; it does not change the plan or its digest. `apply` also accepts runtime controls such as `--timeout` and `--format`. Before direct changes, the executor:

1. Verifies the approval binding.
2. Reads the selected cluster identity provider and compares its type and value with the plan. Show the selected context and canonical identity. If either differs, report `CLUSTER_ID_MISMATCH` with the expected and observed identity. If it cannot be read, report the cause, such as missing access. Stop in either case before any cluster writes, including Lease acquisition.
3. Acquires every installation and shared-dependency Lease in deterministic name order and records each fencing epoch. If any scope is unavailable, it releases all acquired Leases.
4. Rechecks cluster identity, current owner, permissions, artifacts, and relevant state. If the identity differs or cannot be verified, release the acquired Leases and stop before further mutations. Report `CLUSTER_ID_MISMATCH` when it differs.
5. For a fresh install, reserves the [cluster-wide installation ID](../architecture/installer-architecture.md#116-installation-record-and-migration-journal) after these checks pass.

Block a tampered or stale plan before workload or ownership writes and print the exact recovery or replan action. When Argo CD owns resources targeted by a direct plan, report `DEPLOYER_CONFLICT` and identify the owning application.

Recheck provisioning policy, provider state, and the execution identity's permissions before dependency writes. If a provider appears after review and changes the planned action, report `PLAN_STALE` and require a new plan. Wait for a newly provisioned provider to pass its declared readiness checks before applying its consumers.

If a conflicting operation holds a Lease, report `OPERATION_IN_PROGRESS` before changing workloads. Identify the scope, holder, run ID and expiry and show the corresponding `rhai status` command. Renew each Lease throughout the stage. Stop issuing writes on detected renewal failure, epoch mismatch or journal conflict. A request can still land after the last check. Follow the [takeover rules](../architecture/installer-architecture.md#lease-loss-and-takeover) before a direct retry or a replacement GitOps runner. Block writes if the previous executor might still interfere.

Under the required Leases, check the committed record or tombstone and active journals for [unfinished provider membership updates](../architecture/installer-architecture.md#provider-membership). If another committed run has yet to record completion of those updates for this installation or provider, report `STAGE_BLOCKED` with that run ID and its [recovery action](#retry-or-resume). Block workload changes, GitOps sync and commit even when the new plan preserves membership.

#### Retry or resume

Each run records the canonical cluster identity type and value from its approved plan. Before continuing, `resume`, `commit`, and `rollback` read the qualified provider and compare both fields with the run. Report `CLUSTER_ID_MISMATCH` with the expected and observed identity when they differ, or the cause when it cannot be read. Both conditions block recovery before any cluster writes, including Lease acquisition. A run absent from the selected cluster is reported as not found; the CLI does not search other clusters. After [excluding the previous writer](../architecture/installer-architecture.md#lease-loss-and-takeover), recovery reacquires the plan's required Leases in deterministic order, records fresh fencing epochs, rechecks identity, and uses journal `resourceVersion` compare-and-swap. Non-interactive recovery requires an explicit context and run ID; the run-local identity check verifies consistency with that selected run.

An interrupted or partial apply reports completed and pending actions. Reapplying an install or upgrade plan rechecks recorded progress against live state and retries unfinished actions if the plan still applies. The journal records what the approved run decided and completed; current state comes from native Helm release records in direct mode or the recorded independently reconcilable application identity, source revision, and observed sync identity in GitOps mode, plus live workload evidence in both, never from a journal copy ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)). Resume, rollback, and commit reconcile those fresh observations before mutation. If unrelated drift invalidates the remaining work, require a new plan. A repeated successful apply reports completion without changing the cluster.

After a commit with unfinished provider membership updates, use `rhai resume` for the original direct run or rerun its eligible GitOps step with the reviewed plan and digest. Under fresh Leases, match the committed installation record or tombstone to that run. Skip matching entries, preserve other consumers and stop on conflict. Verify membership and record completion in the journal before cleanup or a competing run can proceed.

Use `rhai rollback` for both a pending rollback and a post-commit conversion return. Only the pending action may execute directly with the original run ID in automation. For a committed conversion, require a separately reviewed plan and digest. Never switch an in-flight or retried rollback to a new reverse handoff automatically. A previously approved plan cannot authorize a fresh run. [Rollback usage](cli-interface.md#rhai-resume-rhai-commit-and-rhai-rollback)

For a multi-product migration or experimental shared-provider patch, check the [aggregate state](../architecture/installer-architecture.md#aggregate-commit) before acting on the last checkpoint. During `rolling_back`, reject commit and any attempt to replay the forward plan. After interruption, repeat `rhai rollback` for the same direct run or retry the approved recovery stage with the same GitOps plan and digest. A direct `resume` can only continue that rollback. [Status and eligible actions](cli-interface.md#rhai-status)

When a conversion or return creates or finds a migration run, include its run ID in the result (`runId` in JSON). Once that run exists for the plan, reapplying the plan reports the existing run and its next action. Use `rhai resume` for direct runs or the eligible [GitOps step](#gitops-stages-and-recovery) for Argo CD.

See [review and apply from CI](cli-walkthrough.md#review-and-apply-from-ci) for an end-to-end example.

#### GitOps and disconnected execution

For GitOps installation, select `--deployer argocd`. Upgrade infers the existing owner or accepts an explicit target deployer when a supported handoff needs one. Unknown or conflicting ownership blocks planning. Preserve an existing owning application in the plan; for a new GitOps target, identify the target application in the reviewed Git configuration before sync. Render the resolved plan interactively or use `rhai apply PLAN --render-to DIR` before Git review. The [GitOps execution contract](#gitops-execution) defines stage progression, ownership, and recovery.

For a disconnected operation, derive the mirror inventory from the signed snapshot, product and qualification attachment. Include the payload signature, charts, controller-launched images, Jobs and all required verification and recovery artifacts. The pipeline's SBOMs and provenance records are optional mirror content. For equivalent inputs and source state, direct and GitOps plans resolve the same feature bundles, qualified component releases, dependencies, artifacts and lifecycle stages. Deployer and target identities can change the plan digest.

For a managed change, use the same local release descriptor and desired configuration for [`rhai images`](cli-interface.md#rhai-images) and upgrade planning. Check the installed product, scope, feature selection, artifact digests and publisher values against the descriptor and eligible sources in the signed release. Validate customer inputs and compare the live configuration digest with the committed record. Preserve the earlier snapshot and attachment digests for audit. Verify the source, target and recovery inventories in the mirror. A state or inventory mismatch blocks writes.

### Writing a plan for CI

Supply inputs explicitly and stop the job if planning fails. Pass the saved plan and its independently recorded approval digest to the execution job as a protected input; do not derive the approval again from the plan there. See the [CI example](cli-walkthrough.md#review-and-apply-from-ci).

A successful preview exits `0`, including when the change set is empty. With `--output FILE`, a successful empty plan replaces the previous artifact and applies as a no-op. A blocked preview exits `1` and reports the blocker.

Treat a plan-file destination as belonging to the current planning attempt:

1. Before preflight, invalidate any previous executable plan at that path. Reject an unrelated existing file without modifying it.
2. If the destination cannot be invalidated, stop immediately with a file error. The old file may still exist and the caller must discard it.
3. Publish the complete new plan atomically only on success. On a blocked preview, the path must be absent or contain a non-executable blocked result that `apply` rejects.

Invalid command syntax leaves existing files untouched. In the guided picker, cancelling or switching tasks before preflight preserves the old file. A request for `--output FILE` exits with status 1 if the session ends without saving a new plan there. CI must check the planner’s exit status before passing the artifact to another job. Use distinct paths for concurrent planning attempts.

### Stale plan example

A stale plan instead produces a blocked result and exit `1`:

```bash
rhai apply upgrade.json --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
```

```text
Blocked          PLAN_STALE · model-serving configuration changed after review
Cluster writes   0
Next             rhai upgrade --context demo-direct --installation rhoai-default --release 3.7.1 --dry-run --output upgrade.json
```

## GitOps execution

Argo CD owns the chart resources. An administrator or CI runner uses the same finite executor as direct mode for journal updates, CRD preparation, data migration, verification and commit. The customer manages the runner's credentials, including any elevated permissions during the change. The generated bundle contains no runner credentials, runner RBAC or mechanism that starts a privileged installer on sync.

### GitOps workflow

1. **Render locally.** Select `--deployer argocd` or infer the existing owner. Save the plan and use [`rhai apply PLAN --render-to DIR`](cli-interface.md#rhai-apply) or the guided directory picker. The renderer writes the plan, run ID, digest-pinned chart declarations, normalized values, ownership boundaries, stage IDs and prerequisites. It never writes to the cluster.
2. **Review once in Git.** Review the complete change, including the target, plan digest, rendered inputs and recovery boundary. Keep sync paused or restrict the application to eligible declarations. Bind the approved Git revision to the plan digest in the customer review record. The runner and Argo CD use that revision. Supply the reviewed digest independently of the plan file. Changing the plan or rendered inputs requires another review.
3. **Initialize and prepare.** Run `rhai apply PLAN --stage initialize --context NAME --approved-digest DIGEST` [before sync](#gitops-run-initialization). Run each required preparation step the same way, substituting its ID. For example, establish the required CRDs and verify the APIs before syncing their consumers.
4. **Sync and verify.** Release only eligible declarations to Argo CD. Compare the observed application, source revision, chart and values digests, ownership and health with the plan. Run remaining steps in dependency order. A successful sync alone cannot commit the installation.

### GitOps run initialization

Verify the reviewed digest, [pinned payload](../architecture/installer-architecture.md#119-payload-verification), cluster identity and permissions using the caller's credentials. Follow the [direct executor checks](#execute-an-approved-plan) for Leases, live prerequisites and installation reservations. Confirm that the customer has selected this run and revision and that the application targets the recorded cluster.

Only `initialize` on a new run may create the journal. For a given cluster and approved plan digest, reuse the same run ID on every invocation. Under the required Leases, create its ConfigMap at sequence zero with the run, cluster and installation IDs, plan digest, `external` approval mode, Lease epochs and expected first step. On conflict or retry, read and validate the existing record. Never reset it. Missing history on retry, conflicting identities or uncertain initialization block progress and sync until reconciled.

### GitOps stages and recovery

For each finite step, the caller uses [`apply --stage`](cli-interface.md#gitops-lifecycle-steps) with the same reviewed plan and digest. The customer's workflow checks that the selected revision still matches the approved change and the rendered inputs match the plan. The executor checks the observed application revision at each sync boundary. Verify cluster identity before any write, acquire and renew the required Leases, check the journal sequence and prerequisites, then recheck permissions, ownership, digests and live state. Check provider readiness before its consumers. Use only the privileges needed for this step. The customer controls their duration and removal.

Perform only the declared work, verify its postconditions, update the journal using `resourceVersion` compare-and-swap and exit. On interruption, follow [Lease takeover](../architecture/installer-architecture.md#lease-loss-and-takeover) and reconcile outstanding work with live state before retrying. Repeating a completed step reports the result without repeating its writes. An unexpected step or stale revision blocks advancement. `rhai status` and `rhai doctor` identify the checkpoint, blocker and eligible next action.

Run the plan's commit step only after all required results and fresh workload evidence pass. For an eligible rollback, hold sync and follow the same run's recovery steps and boundary. Restore the reviewed source declarations through Git before resuming source reconciliation. Verify the observed state. After commit, use the declared recovery procedure. Neither a Git revert nor replay of an old plan can reset the journal.

[Migration stages and background work](#migration-stages) follow the same contract. Each hop of a multi-hop path has a separate plan, approval, run and commit. After a hop commits and its next-upgrade prerequisites pass, render and review the next hop against live state.

### GitOps ownership and operational state

The plan identifies one independently reconcilable owning Application or ApplicationSet child for every targetable component or provider deployment, including its tracking and prune scope, resource ownership, source revision, and handoff steps. A source inside a multi-source Application is not an independent lifecycle boundary. The reviewed Git state contains digest-pinned chart sources, normalized values, and product-side bindings for steady state; Argo CD owns their rendered fields. The administrator or CI executor owns only the finite fields declared by its stage. Run journals, Leases, fencing epochs, and customer- or provider-owned fields are excluded from application pruning and drift overwrite. A chart resource removed by an upgrade remains until the plan classifies it as delete, retain, orphan, or transfer and the corresponding stage passes.

For an OLM source already managed through GitOps, the plan inventories the owning applications and exact `Subscription`, `OperatorGroup`, `DataScienceCluster`, `DSCInitialization`, and module declarations in Git. The reviewed transition patch suspends or narrows those declarations before source fencing, prevents their controller from recreating the old writer, and protects resources marked for retention. Target declarations become active only at their named stage. Commit removes obsolete source declarations only after aggregate verification. Rollback follows the [per-writer recovery procedure](../architecture/modular-operator-component-migration.md#17-rollback-and-commit-point). Restore source ownership while reconciliation remains fenced, then re-enable the source through reviewed Git, verify sync and prove reconciliation of a controlled change. The active GitOps reconciler is part of both the forward and rollback qualification tests.

The direct-operation automatic commit default does not advance GitOps steps. Exclude live operational records from Git reconciliation and pruning so the runner can initialize and advance the journal under the [required Leases](#execute-an-approved-plan).

Before each mutation, recheck the target cluster, ownership, permissions, artifact digests, and relevant live state. If ownership conflicts with a direct plan, report `DEPLOYER_CONFLICT`, identify the owning application, and make no workload or ownership writes. A stale or otherwise invalid plan requires a new review. Generated configuration and diagnostics include secret references only, not credential values.

The exact rendered directory layout remains subject to the follow-on pilot. The architecture qualification requires an externally runnable rehearsal that generates the reviewed artifacts, installs them through an active reconciler, uses a product patch to update one runtime default without syncing or pruning its peer, injects drift and a stage failure, performs rollback, and proves the final installation record, workload behavior, and field ownership match the direct-mode contract.

## Compatibility and recovery contracts

The following checkpoints describe an `in_place` upgrade and a migration.

```text
Upgrade     prepared → applied → verified → committed
Migration   prepared → adopted → verified → committed
```

An eligible run can roll back before commit. Availability depends on its recovery contract and checkpoint.

### Supported transition paths

The release lists eligible source product digests, required stops, prerequisites and each hop's recovery contract. For a version change, the planner resolves a path for the installed product, variant, and requested target. It does not infer a path from version order. If a path or required metadata is unavailable, stop before writes and explain the blocker. For a new same-release plan, match the installed product digest to the selected payload. Apply its normal scope rules without requiring an upgrade path to itself. If the installed release is [withdrawn](../architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release), include the warning in the plan. For recovery use the existing plan's pinned payload and checkpoint.

The preview shows the final requested target and the complete path. The executable plan records the selected path and describes execution of the current hop only, including its exact artifacts, actions, gates, and recovery boundary. Approval authorizes that hop. After it commits and its next-upgrade prerequisites pass, discover live state again and create a separately reviewed plan for the next hop. A changed path or plan requires fresh approval. Each hop has its own run and commit point; rollback is governed by that hop's contract and does not undo earlier committed hops.

Persist the requested target and path with the run so status can explain progress and the next action after a client exits. When no run is active, installation status can report the latest incomplete path from the recorded run, including work continuing after commit. Start any Helm upgrade path separately after conversion commits. For disconnected use, make each hop's required release, migration, source, and recovery artifacts available in the prepared mirror and verify them before that hop starts.

### Migration stages

Each transition declares its stages and their dependencies, verification criteria, and effect on cutover, commit, cleanup, and the next upgrade. A stage can be implemented by a migration Job when application-specific work is required.

| Stage | Purpose |
| --- | --- |
| **Blocking** | Work that must pass before its declared gate, such as cutover or commit. |
| **Cutover** | Transfer ownership or route workloads to the target, then verify the handoff. |
| **Background** | Work that can run while the service operates. Its contract states whether it must finish before commit or a later upgrade. |
| **Cleanup** | Retire source artifacts when the applicable commit and retention conditions allow it. |

Report stage progress and failures separately from platform readiness and workload verification. A running or failed background stage blocks the next hop when its contract requires completion. If eligibility cannot be determined, report it as unknown and do not execute the next hop. A next-hop preview reports `STAGE_BLOCKED` and exits `1` while its required stage is incomplete or unverified; it does not publish an executable plan. Background work may continue after commit only when the transition contract permits it; the committed release does not imply that all background work is finished.

Record migration Job identity, digest-pinned artifacts, state, and results with the run. Jobs use scoped permissions and durable, idempotent progress. On retry, check live state and the last completed step without duplicating active or completed work.

An executor releases its Leases while waiting for independent background work or a human decision, then reacquires them and checks their epochs before its next mutation. Any background writer acquires and renews its required Leases and checks their epochs before writes. Do not release a scope while outstanding work can write under the old epoch. The same stage gates apply to direct execution and GitOps. [Status fields](cli-interface.md#rhai-status) · [GitOps execution](#gitops-stages-and-recovery)

### Optional revisioned rollout

A qualified component may declare a side-by-side rollout with pinned source and target revisions, workload assignment or routing, compatibility checks, verification, rollback, and cleanup conditions. The plan and status identify the affected component and revisions and show how workloads move. Shared APIs, webhooks, data, and resources must remain compatible; separate revisions alone do not establish rollback safety.

Use the transition's declared recovery class and installation-level commit boundary. Retain the source revision until its rollback and cleanup conditions permit removal. Components without a qualified revisioned contract follow their declared transition strategy.

### Component compatibility envelope

Check the whole installation, requested changes and recovery against the [signed scope rules](../architecture/variant-promotion.md) before writes.

- **Product bindings.** Resolve each product-managed component and dependency to its exact pinned release and executable digests. Check every consumer. If the binding fails, report the conflict and a qualified product upgrade or remediation. A version range cannot authorize a substitute.
- **Managed providers.** Reject reuse across installations. The [deferred provider experiment](../architecture/variant-promotion.md#shared-provider-patches) requires one jointly tested release and one [aggregate commit](../architecture/installer-architecture.md#aggregate-commit).
- **Configuration.** Check local inputs against the signed schema and bounds. Record the normalized effective configuration digest for each deployment using secret references only. Recheck these digests before mutation and store the resulting digests at commit.
- **Runtime choices.** Use the applicable product defaults. Only the deferred offer experiment uses [`runtimeSelections`](cli-interface.md#runtime-selections) for explicit choices by feature, runtime name and version on the selected platform. On upgrade, retain installed choices only where the transition permits it. Show any required replacement for review. Follow the [retention and recovery rules](../architecture/variant-promotion.md#retirement-and-recovery) for retired offers.
- **Customer infrastructure.** Validate the existing provider against the signed capabilities, APIs and version constraints. Report missing prerequisites to the owner. Never change an external provider to resolve a conflict.

Report each resolved version as `default`, `qualified` or `unsupported`. Report unrecognized changes as drift. A published component or an independently changed deployment alone cannot establish support. Skip deployments whose recorded and observed state already matches the approved target. Commit only after the complete graph passes ownership, security, health and workload checks.

### Upgrade recovery contract

Every supported source-to-target pair declares one recovery class in its release record and saved plan:

- `in_place`: the pinned source release can resume without restoring application data. The preferred compatibility window is the target and immediately previous release.
- `restore`: recovery requires a tested backup restore. The preview states the recovery point objective, recovery time objective, and data that may be lost.
- `forward_only`: rollback is unsafe after the displayed irreversible boundary. The preview states the tested forward-recovery action.

An `in_place` upgrade records `prepared`, `applied`, and `verified` while the source remains the last committed release. Source controllers and artifacts remain available, and irreversible cleanup is prohibited. The default commits after verification. A plan with `--pause` stops at `verified` and prints `rhai commit` and `rhai rollback` with the context and run ID. Either commit rechecks fresh target and workload evidence and records the target as the committed release. Cleanup waits for [verified completion of any provider membership updates](#retry-or-resume). Rollback stops target writers, resumes the pinned source release against compatible APIs and data, verifies the source control plane and workload, and records `rolled_back`.

`resume`, `commit`, and `rollback` follow the [run-selection and execution rules](cli-interface.md#rhai-resume-rhai-commit-and-rhai-rollback). A `restore` or `forward_only` plan does not present an in-place rollback command; it requires explicit approval immediately before crossing its declared boundary and reports the tested restore or forward-recovery procedure instead.

### Migration checkpoints

Under [ADR 0005](../adr/0005-same-minor-olm-helm-conversion.md), use the supported OLM path to reach the transition release. Review conversion separately. Qualify the exact source state, same-minor target product, payload, explicit handoff rule and retained workload identities and digests. Resolve DSC and DSCI mappings before mutation. Reject product splitting, data migration and changes to APIs or endpoints. Verify that the source writers can be fenced and restored while workloads and webhooks remain available. Establish independent probe baselines before handoff. The prototype uses `convert` and `apply`. Direct execution commits after verification unless the plan specifies `--pause`.

Conversion, rollback and return must preserve running application workloads, including sidecars, effective configuration and trust inputs. Reject any change that would roll, recreate or restart them, even indirectly through shared Secrets, ConfigMaps or controller reactions.

[ADR 0010](../adr/0010-standardize-certificate-management.md#adopt-gradually) permits only the planned certificate and trust changes and necessary rolling restarts of explicitly qualified controllers and webhooks that serve no application traffic. Treat mixed-role processes as application workloads. Block unclassified changes before mutation. Keep legacy issuance, renewal and trust distribution available while consumers depend on them.

Before approving conversion, disclose both limits on return. In the mock, JSON previews and approved results expose `returnNotice` and `closesReturn` where applicable. Direct self-approval also prints the notice to stderr before execution. After commit, a new reviewed plan may restore pinned OLM management until the qualified support period ends or a Helm operation changes managed state, whichever happens first. That operation warns before approval and uses its own recovery contract. Preview, approval, Git staging, reads, accepted workload writes and no-ops keep the window open. The first change to Helm-managed state, including a runtime update, ends eligibility even if the run is interrupted before journal acknowledgement or later rolled back. Preserve recovery content, including disconnected mirrors, for its duration. Recheck eligibility and fence Helm writers before reactivating OLM. Verify source reconciliation and all accepted writes without restoring application data.

| What `status` shows | What it means | Available action |
| --- | --- | --- |
| `prepared`, interrupted | The plan and recovery prerequisites were recorded. Individual writers may still be active or partially fenced. | Resume or, when eligible, [roll back by writer state](../architecture/modular-operator-component-migration.md#17-rollback-and-commit-point). |
| `adopted`, interrupted | Ownership transfer started for one or more components; installation-level rollback remains open. | Resume from the checkpoint or roll back. |
| `failed`, checkpoint `adopted` | Adoption completed before a later step failed. | Follow the reported recovery command, or use `rhai doctor` if more diagnosis is needed. |
| `verified` | Every selected target manager, preservation check, webhook, shared service, and independent workload check passed. | Commit the complete installation, roll back while available, or resume to refresh evidence. |
| `committed` | The target owns the installation. Pre-commit rollback has closed. | Retry pending cleanup or review a separate return plan if eligible. |
| `rolled_back` | Source management and the workload have been verified. | Recovery is complete. Repeating rollback makes no further changes. |

See the [failed-run status example](cli-interface.md#rhai-status) for a recovery command.

At a verified checkpoint with no rollback in progress, `resume` rechecks live state and evaluates fresh probe evidence for the same run without repeating cutover. It commits only if the plan authorized automatic commit; a paused plan remains paused. If evidence is missing, stale, or failing, report the blocker and the available next actions. A failed run retains the last successful checkpoint and reports rollback availability separately. Before commit, rollback restores the pinned source manager in place, proves source reconciliation, verifies resource preservation without restoring application data, and repeats the workload check.

`commit` requires a verified run and fresh, passing aggregate probe evidence for the same run. Probe results record each workload identity, timestamps, observed outcomes, and measurements used to evaluate the plan’s thresholds. For an inference endpoint these include the endpoint identity, request and error counts, and latency. Commit checks every required result, rechecks ownership and health across the selected installation, then records the single commit point before retiring only the source resources for transferred components. Only for a separately approved hybrid bridge, the RHOAI operator and its OLM resources remain for components still assigned to it. Cluster OLM and unrelated operators are always retained. A supported direct migration keeps installation-level in-place rollback available until that commit succeeds. Following the commit point, a repeated commit can retry only unfinished source cleanup. Keep independent probes running through commit or completed rollback and record the final observation windows.

See [migrate from OLM and commit](cli-walkthrough.md#migrate-from-olm-and-commit) for the guided handoff or [migration from a saved plan](cli-walkthrough.md#migration-from-a-saved-plan) for the CI sequence.

## Go implementation and documentation

The CLI and TUI share a Go installer core for planning and execution. The choice of Go, Cobra, and Bubble Tea v2 is explained in the [CLI Implementation Language Decision](../adr/0007-cli-implementation-language.md).

- Generate the Markdown command reference from the Cobra command tree, check it for drift in CI, and publish it with the corresponding CLI release.
- Publish versioned JSON schemas for saved plans and command output when those contracts stabilize.

## References

See the [CLI interface references](cli-interface.md#references) for the practices that informed this contract.

- GitLab documents [required upgrade stops](https://docs.gitlab.com/update/upgrade_paths/) and completion of background migrations between them.
- DataHub describes [blocking and non-blocking update Jobs](https://docs.datahub.com/docs/deploy/rendered-manifest-upgrade).
- Istio documents [revisioned canary upgrades](https://istio.io/latest/docs/setup/upgrade/canary/).
