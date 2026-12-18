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

Installation, conversion, return and upgrade each resolve their own plan. In a terminal, Home and the corresponding lifecycle command open the same guided workflow. Supplied inputs skip their pickers; one confirmation on the review screen authorizes the displayed plan and digest for execution or GitOps rendering. Saving a plan does not authorize it. Any executable change requires a fresh review.

For a direct `install`, `convert` or `upgrade`, `--yes` authorizes the exact plan resolved by that invocation without prompting, including in CI. Supply all required inputs, including an explicit context and an unambiguous installation or product and target; a single product may be inferred from the selected release source. Missing choices fail instead of prompting. Without `--yes`, a non-interactive direct invocation cannot start a mutation. This does not provide independent review of a saved plan. Use the saved-plan workflow when a separate approval is required. `--yes` does not bypass preflight, drift, ownership, or recovery checks and cannot be combined with `--dry-run`, `--output`, or GitOps deployment.

When a run starts, record the approved `planDigest` and `approvalMode` together in its durable journal before workload or ownership changes. Use `interactive` for CLI or TUI confirmation, `cli-yes` for `--yes`, and `external` for a supplied digest or attestation. The mode identifies the approval path; it does not itself prove independent review or authenticate the approver. An independent approval policy still requires the separately supplied digest or trusted attestation. Resume uses the run's recorded approval and does not silently change its mode. A preview or a failure before a run starts does not create an approval record.

By default, a direct `in_place` upgrade or migration commits after all required verification and fresh evidence pass. Its preview states that commit closes the rollback window. Use `--pause` to leave the run at `verified` for a separate commit or rollback; record this choice in the plan and its digest. An approved saved plan follows its recorded choice. A failed or blocked verification does not commit and reports the available recovery actions. After interruption, `resume` follows the same recorded choice; a plan set to pause never commits on resume. Other recovery classes retain their declared boundary and approval requirements; if an additional decision is required, unattended execution stops before crossing that boundary.

A dry run prints the preview and exits. In a terminal it opens only pickers for missing choices. JSON output and invocations with redirected stdin or stdout never prompt or open screens; missing non-interactive inputs exit `2`. Direct invocations of `rhai status`, `rhai doctor`, and `rhai --help` use ordinary command output.

| Intent | Invocation | Effect |
| --- | --- | --- |
| Inspect changes | `install`, `convert` or `upgrade` with `--dry-run` | Print a preview. |
| Save a plan for review | Use `--output FILE` on install, conversion, upgrade or removal | Write one redacted JSON plan for either deployer. |
| Execute a reviewed direct plan | `rhai apply PLAN` | Verify approval and live state before changing the target. |
| Render a reviewed Argo CD plan | `rhai apply PLAN --render-to DIR` | Verify approval and write local stages. Sync is a separate customer action. |

On lifecycle commands, `--output FILE` implies `--dry-run`. Specifying both produces the same plan. Saving a preview never applies a change or renders stages. When also exporting an install selection with `--save-config`, use a different file.

In a terminal, `rhai apply PLAN` offers a directory picker for an Argo CD plan. Check the destination before confirming. In automation, supply the independently approved digest to `apply` and include `--render-to DIR` for GitOps. Supplying a digest skips interactive review and directory selection.

Before touching any files, reject conflicting preview and approval flags, overlapping output paths, direct `apply` with `--render-to`, and unattended GitOps `apply` without a directory. The destination type never depends on its name. Reject unrelated files and existing stage directories. Unknown or conflicting ownership blocks planning.

All forms use the same planner and redact secrets in terminals and CI. JSON previews include the target, changes, dependencies, blockers, and, on success, the plan digest. A successful preview exits `0`; a blocked preview exits `1`. A dry run does not authorize execution; save and review a plan to apply changes later. See the [CI examples](cli-walkthrough.md#review-and-apply-from-ci).

### When a preview is blocked

A blocked preview names the target, explains the problem, confirms the cluster was untouched, and gives a specific correction. For invalid configuration, identify the file, key, and line when known, including in JSON. For missing permissions or customer inputs, identify the affected resource or check and the required action. For an incompatible dependency, identify the resource, its observed and supported versions, owner when known, and resolution.

In a guided session, keep the current choices. Offer **Edit selection** for picker choices and, when a config file caused the blocker, **Edit config** to open that file in the configured editor. If no editor is available, show its path and correction. **Retry checks** reloads the config, rediscovers providers, and rebuilds the preview. Also offer **Save selection and exit** when there are reusable choices, and **Exit**. Saving uses the existing config format, retains explicit dependency provisioning choices, and prints the command to reopen it. It saves secret references only. A retry that passes returns to review before cluster changes. On success, a dry run ends at the preview and saves the plan if `--output FILE` was supplied. In CI or JSON mode, report the correction and exit without prompting.

For a missing shared provider, follow the [provisioning rules](cli-interface.md#provision-missing-dependency-providers). For a missing installer-managed dependency that is not shared, the CLI automatically adds the install action to the plan without requiring a `dependencyProvisioning` entry. Preflight makes no cluster changes. Installation occurs only when the approved plan runs.

When a missing dependency blocks planning, report its ID, affected bundles, reason code, and next action. An administrator can install a qualified provider or, where policy permits, grant the execution identity the reported permissions. Retry after either correction. If the executable plan changes, such as when an administrator installs a provider the plan previously proposed to create, review and approve the new digest.

## Saved plans and CI workflow

### Contents and execution

Guided commands, automation, and the TUI use the same planner and executors. Planning discovers live state and records the proposed changes. The core canonically encodes the executable payload and computes its digest without including the digest or approval envelope themselves. Any change to executable inputs or actions changes the digest. Plan files include references to secrets and omit their values.

Every digest-bound plan records a canonical cluster identity provider, type, and value; the kubeconfig context and API endpoint are display hints only. On OpenShift the provider is `ClusterVersion/version` at `spec.clusterID`. On a qualified non-OpenShift Kubernetes distribution it is the immutable UID of the pre-existing `kube-system` Namespace. Planning must read the provider selected for that distribution and fail closed if it is missing or unreadable; it may not silently substitute a context name or API URL. A distribution adapter may define another stable provider only when the signed product release qualifies it and both execution modes implement the same check.

Before applying a saved plan, validate its envelope, recompute the payload digest, and compare it with the embedded digest and approval. A mismatch blocks cluster changes and GitOps output. At live admission, [recheck the selected decision and record the admission snapshot](../architecture/variant-promotion.md#installation-and-status-identity) separately from the immutable reviewed plan. An unrelated publication alone does not invalidate approval.

After saving a plan, print its actual path, full digest, and the applicable `rhai apply` command. Interactive `apply` presents the validated saved plan and digest before confirmation, without replanning; see the [apply example](cli-interface.md#rhai-apply). If execution stops partway, the result and subsequent status read identify the existing run or saved plan needed for recovery.

A plan is a versioned `rhai` artifact. It records:

- **Target and release.** The operation, deployer, product, named profile when applicable, installation, kubeconfig context, canonical cluster identity type and value, source and target product versions, normalized variants, release channel and reason, and advisory identifiers. A named bundle-instance target records the stable installation ID, bundle ID, and instance name plus its resolved namespace and managed units; retained peers are explicit. An omitted or ambiguous instance is non-executable. For a transition path, record `requestedTargetRelease`, the one-based `currentHop`, and `transitionPath` with each hop's source, target, recovery class, and boundary.
- **Artifacts and components.** Reviewed payload, product, qualification attachment, decision and installer trust-policy digests; trust-policy version and install-time verification verdict; requested and effective feature bundle IDs with inclusion reasons, including transitive bundles. Record exact component releases, artifact digests, qualification, and directly changed, transitively changed, and retained components.
- **Changes and preconditions.** Normalized inputs, proposed resource actions, dependency requirements, inclusion reasons, resolved provider modes and lifecycle owners, install and reuse actions, remaining consumers, and retention decisions, customer inputs, current owner and relevant state, and required installation and shared-dependency lock scopes.
- **Dependency provisioning.** Explicit provisioning choices for applicable dependencies and the resulting actions, including the exact provider to create or reuse, any installation permissions required of the execution identity, and readiness gates for consumers.
- **Verification and recovery.** Declared stages, their dependencies, gates, verification criteria, automatic commit or pause choice, `recoveryClass`, `rollbackBoundary`, retained source artifacts, backup or forward-recovery requirements, and canonical `planDigest`. A migration plan also records the complete installation handoff, resources to preserve, component journal steps, checkpoints, and rollback prerequisites.

Automation executes the original saved plan with an independent approval binding. Plans with blocked checks are ineligible for execution.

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

If a conflicting operation holds a Lease, report `OPERATION_IN_PROGRESS` without starting another write. Identify the scope, active operation, holder, run ID, and expiry when available, and tell the administrator which `rhai status` command to run. Holders renew Leases while a stage runs. Lease-renewal failure, a changed fencing epoch, or a conflicting journal `resourceVersion` stops the core before its next Kubernetes mutation. A replacement process may take an expired Lease only after reconciling live state with the last durable journal step.

#### Retry or resume

Each run records the canonical cluster identity type and value from its approved plan. Before continuing, `resume`, `commit`, and `rollback` read the qualified provider and compare both fields with the run. Report `CLUSTER_ID_MISMATCH` with the expected and observed identity when they differ, or the cause when it cannot be read. Both conditions block recovery before any cluster writes, including Lease acquisition. A run absent from the selected cluster is reported as not found; the CLI does not search other clusters. Recovery then reacquires the plan's required Leases in deterministic order, records fresh fencing epochs, rechecks identity, and uses journal `resourceVersion` compare-and-swap. Non-interactive recovery requires an explicit context and run ID; the run-local identity check verifies consistency with that selected run.

An interrupted or partial apply reports completed and pending actions. Reapplying an install or upgrade plan rechecks recorded progress against live state and retries unfinished actions if the plan still applies. The journal records what the approved run decided and completed; current state comes from native Helm release records in direct mode or the recorded independently reconcilable application identity, source revision, and observed sync identity in GitOps mode, plus live workload evidence in both, never from a journal copy ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)). Resume, rollback, and commit reconcile those fresh observations before mutation. If unrelated drift invalidates the remaining work, require a new plan. A repeated successful apply reports completion without changing the cluster.

Use `rhai rollback` for both a pending rollback and a post-commit conversion return. Only the pending action may execute directly with the original run ID in automation. For a committed conversion, require a separately reviewed plan and digest. Never switch an in-flight or retried rollback to a new reverse handoff automatically. A previously approved plan cannot authorize a fresh run. [Rollback usage](cli-interface.md#rhai-resume-rhai-commit-and-rhai-rollback)

When a conversion or return creates or finds a migration run, include its run ID in the result (`runId` in JSON). Once that run exists for the plan, reapplying the plan reports the existing run and its next action. Use `rhai resume` to continue it.

See [review and apply from CI](cli-walkthrough.md#review-and-apply-from-ci) for an end-to-end example.

#### GitOps and disconnected execution

For GitOps installation, select `--deployer argocd`. Upgrade infers the existing owner or accepts an explicit target deployer when a supported handoff needs one. Unknown or conflicting ownership blocks planning. Preserve an existing owning application in the plan; for a new GitOps target, identify the target application in the reviewed Git configuration before sync. Confirm the resolved plan to generate stages interactively, or save and independently approve it before `rhai apply`. The [GitOps execution contract](#gitops-execution) defines stage progression, ownership, and recovery.

For a disconnected operation, resolve the bundle, component, and dependency graph from the signed snapshot, product and qualification attachment. The mirror inventory includes the graph’s required artifacts and Jobs, plus source and recovery artifacts for migration. Preflight checks the prepared registry by digest. For equivalent inputs and source state, direct and GitOps plans resolve the same feature bundles, qualified component releases, dependency choices, artifacts, and lifecycle stages; their plan digests may differ because the deployer and target are plan inputs.

### Writing a plan for CI

Supply inputs explicitly and stop the job if planning fails. Pass the saved plan and its independently recorded approval digest to the execution job as a protected input; do not derive the approval again from the plan there. A trusted signed attestation can carry the same binding. See the [CI example](cli-walkthrough.md#review-and-apply-from-ci).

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

An approved GitOps plan is executed through Argo CD for installation, upgrade, and OLM migration in the Phase 1 reference path. Direct and GitOps plans use the same release resolution, compatibility checks, and lifecycle contract. `rhai apply` executes direct plans and generates steady-state chart declarations plus finite lifecycle stages for GitOps plans. The contract is expressed in terms of required reconciliation, ownership, pruning, and stage capabilities so another reconciler may be qualified later without changing product semantics.

### GitOps workflow

1. **Plan and approve.** Select or infer Argo CD as the deployer, then review its owner, actions, prerequisites, recovery boundary, and digest. Confirm the plan interactively or save it for independent approval.
2. **Generate desired state and stage requests.** After directory selection and confirmation, a guided GitOps run generates pinned chart declarations, normalized values, ownership metadata, and inert finite-stage requests from the confirmed plan. For a saved plan, use `rhai apply PLAN --render-to DIR` with the approved digest. It validates the envelope and approval without contacting the cluster and preserves the approval binding and its mode for the run journal. Generated Git never contains an effective stage RoleBinding, service-account credential, or privileged Job.
3. **Review and initialize.** Publish the generated bundle through Git or OCI. Review the sources, values, bindings, ownership transfers, run ID, plan digest and initial request. Initialize the [run journal](#gitops-run-initialization) before allowing the first workload sync or ownership change.
4. **Sync and authorize.** Sync only eligible steady-state declarations through Argo CD. An administrator or CI system may submit the reviewed stage request with [`rhai stage authorize`](cli-interface.md#rhai-stage-authorize). The customer-owned authorizer checks the live journal, cluster identity and prerequisites under the required Leases. Inspect the durable result and workload evidence before advancing, committing or rolling back through a reviewed Git change and fresh authorization.

### GitOps run initialization

The approved plan names a customer-controlled initializer and its Kubernetes identity. For privileged stages this is the customer-owned stage authorizer using its pre-existing bootstrap identity. For a run with no privileged stages, a designated administrator or CI identity performs the same initialization. Preflight must verify access to the management namespace, required Leases and journal independently of the first Job. Offline generation never writes a journal.

1. Verify the approved plan and original approval binding, current trust policy, canonical cluster identity, reviewed run and initial stage before any cluster write. Acquire the plan's Leases, recheck live prerequisites and verify the installation ID reservation or availability.
2. Only for a new approved run with no prior execution, authorization or terminal history may an absent journal trigger initialization. Create the run ConfigMap once with sequence zero, cluster and installation IDs, run ID, plan digest, original approval mode and binding, Lease epochs and expected first stage ID and digest. Record no completed actions. Bind fresh installation reservations to this run.
3. On a create conflict or retry, reread and validate the existing record. Never overwrite or reset it. The first stage requires the matching sequence-zero record and current epochs. If the first privileged stage follows earlier work, require the matching predecessor results and expected next stage, as for every subsequent stage. A missing journal on resume, inconsistent history or uncertain initialization blocks sync and authorization pending reconciliation. A failed eligibility check creates no grant or Job. Replaying a completed request returns its recorded result.

### GitOps stages and recovery

For a dependency provisioned by a stage Job, the plan identifies the Job's service account and required permissions. The Job checks those permissions and current provisioning policy before dependency writes, regardless of who planned or approved the operation. Use the declared readiness gate before advancing to a stage that applies consumers. If a release includes a runtime companion, its permissions cover only its declared runtime duties. It cannot provision a provider.

Each mutating or verifying stage uses a finite, digest-pinned Job. The signed request binds cluster identity, run ID, plan and stage digests, a one-use nonce, request expiry, a policy-bounded hard grant deadline, cleanup owner, service-account identity and exact RBAC and Job manifests.

Before issuing a new grant, the authorizer verifies the signed inputs, live journal eligibility and current Lease epochs. It must confirm that the current reviewed Git state still selects this run, plan digest and stage request. A superseded or unverifiable selection creates no grant or Job. The authorizer requires durable cleanup acceptance before activating a new authorization with compare-and-swap.

The Job uses an audience-bound, expiring projected token. It verifies the authorization, current Lease epochs, ownership and live state before writes. It performs only its declared work, verifies postconditions, updates the existing journal with `resourceVersion` compare-and-swap and exits. Imperative work uses signed, idempotent Jobs or component migration commands. The original plan approval remains unchanged.

The plan names the customer-owned authorizer, cleanup owner and policy boundary. Preflight uses `SelfSubjectAccessReview` for every required action and scope. Limit grants to disclosed resources, using cluster permissions only for explicit cluster-scoped work. Keep credentials out of Git.

#### Grant creation and cleanup

The qualified backend must enforce one atomic ordering between each resource creation and authorization closure. At the point any namespaced or cluster-wide role, binding, service account or Job becomes effective, the backend must enforce the current authorization epoch, `active` state and unexpired hard deadline. A client-side check before a separate create cannot establish that guarantee.

On completion, failure, cancellation, rollback, loss of the worker or heartbeat, or expiry, the independent cleanup owner atomically changes `active` to `closing`, advances the epoch and consumes the nonce. It rejects further creates and accounts for all in-flight operations before verifying removal. Cleanup never waits for the worker's Lease. It resumes idempotently after interruption and records `terminal` only when no pending creation can take effect and all grants, bindings, service accounts and Jobs are absent.

Replaying Git cannot reactivate a grant. A new attempt requires a fresh stage identity, nonce and digest-bound approval. Background Jobs have their own bounded stages. If the backend cannot enforce these guarantees, preflight blocks privileged stages. Only plans requiring no additional mutation privilege are eligible in that environment.

Advancement and commit require passing prerequisite journal results and a reviewed Git change. Commit also checks the required fresh workload evidence and closes the rollback window. Rollback uses a reviewed Git change and may start from an eligible failed or interrupted checkpoint after checking recovery prerequisites. Before commit, it restores the source management and configuration required by the transition contract; the Git configuration and cluster must agree on the restored state. After commit, use the declared recovery procedure for that boundary.

An interrupted or repeated stage reconciles live state with the journal before continuing, without duplicating completed work or overwriting a newer writer. `rhai status` and `rhai doctor` report a blocked or failed stage's checkpoint, reason, and eligible next action. Neither CLI nor TUI needs to remain open while Argo CD and the Job converge.

Migration Jobs, background work, next-upgrade gates, and optional revisioned rollouts follow the [shared transition contract](#migration-stages). For a multi-hop path, each hop has its own reviewed plan, digest, run, and commit boundary. After hop 1 commits and its next-upgrade prerequisites pass, generate and approve the plan for hop 2. Render its stages, then review a Git change selecting the new run ID, plan digest, and initial stage before Argo CD syncs it. Retain the previous run's journal according to the retention policy.

### GitOps ownership and operational state

The plan identifies one independently reconcilable owning Application or ApplicationSet child for every targetable managed-unit or provider deployment, including its tracking and prune scope, resource ownership, source revision, and handoff steps. A source inside a multi-source Application is not an independent lifecycle boundary. The reviewed Git state contains digest-pinned chart sources, normalized values, and product-side bindings for steady state; Argo CD owns their rendered fields. Lifecycle Jobs own only the finite fields declared by their stage. Run journals, Leases, fencing epochs, and customer- or provider-owned fields are excluded from application pruning and drift overwrite. A chart resource removed by an upgrade remains until the plan classifies it as delete, retain, orphan, or transfer and the corresponding stage passes.

For an OLM source already managed through GitOps, the plan inventories the owning applications and exact `Subscription`, `OperatorGroup`, `DataScienceCluster`, `DSCInitialization`, and module declarations in Git. The reviewed transition patch suspends or narrows those declarations before source fencing, prevents their controller from recreating the old writer, and protects resources marked for retention. Target declarations become active only at their named stage. Commit removes obsolete source declarations only after aggregate verification. Rollback follows the [per-writer recovery procedure](../architecture/modular-operator-component-migration.md#17-rollback-and-commit-point). Restore source ownership while reconciliation remains fenced, then re-enable the source through reviewed Git, verify sync and prove reconciliation of a controlled change. The active GitOps reconciler is part of both the forward and rollback qualification tests.

GitOps stage advancement and commit remain reviewed Git changes; the direct-operation automatic commit default does not advance GitOps stages.

Leases, fencing epochs, and observed journal fields are live operational state, not desired state in Git. Configure the GitOps application so it cannot prune or overwrite them, while allowing the initializer to create the journal and authorized stage Jobs to update it under the required Leases. Stages follow the [shared Lease and fencing rules](#execute-an-approved-plan), including the rules for [background work](#migration-stages).

Before each mutation, recheck the target cluster, ownership, permissions, artifact digests, and relevant live state. If ownership conflicts with a direct plan, report `DEPLOYER_CONFLICT`, identify the owning application, and make no workload or ownership writes. A stale or otherwise invalid plan requires a new review. Generated configuration and diagnostics include secret references only, not credential values.

The exact rendered directory layout remains subject to the follow-on pilot. The application boundary does not: each independently targetable deployment requires its own independently reconcilable Application or ApplicationSet child in the Phase 1 Argo CD path. The architecture qualification requires an externally runnable rehearsal that generates the reviewed artifacts, installs them through an active reconciler, targets one of two instances without syncing or pruning its peer, injects drift and a stage failure, performs rollback, and proves the final installation record, workload behavior, and field ownership match the direct-mode contract.

## Compatibility and recovery contracts

The following checkpoints describe an `in_place` upgrade and a migration.

```text
Upgrade     prepared → applied → verified → committed
Migration   prepared → adopted → verified → committed
```

An eligible run can roll back before commit. Availability depends on its recovery contract and checkpoint.

### Supported transition paths

The publisher supplies machine-readable, pinned transition metadata for qualified source-to-target pairs, including required stops, prerequisites, and each hop's recovery contract. For a version change, the planner resolves a path for the installed product, variant, and requested target. It does not infer a path from version order. If a path or required metadata is unavailable, stop before writes and explain the blocker. A same-release configuration change uses the installed release contract without requiring a transition to itself.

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

An executor releases its Leases while waiting for independent background work or a human decision, then reacquires and fences them before its next mutation. Any background writer acquires and renews its required Leases and checks fencing while it mutates resources. The same stage gates apply to direct execution and GitOps. [Status fields](cli-interface.md#rhai-status) · [GitOps execution](#gitops-stages-and-recovery)

### Optional revisioned rollout

A qualified component may declare a side-by-side rollout with pinned source and target revisions, workload assignment or routing, compatibility checks, verification, rollback, and cleanup conditions. The plan and status identify the affected component and revisions and show how workloads move. Shared APIs, webhooks, data, and resources must remain compatible; separate revisions alone do not establish rollback safety.

Use the transition's declared recovery class and installation-level commit boundary. Retain the source revision until its rollback and cleanup conditions permit removal. Components without a qualified revisioned contract follow their declared transition strategy.

### Component compatibility envelope

The product pins component bindings and runtime defaults. The signed payload lists additional optional runtimes. Match the complete selection to a single [qualification decision](../architecture/variant-promotion.md). The following dependency rules apply only to qualified provider candidates. They never select an optional runtime automatically. New installations use the default when it satisfies every consumer's version constraint — otherwise the resolver selects the newest qualified candidate that does, or blocks planning. When several selected bundles request different versions of one shared dependency, the resolver selects the newest candidate that satisfies every consumer and the exact qualified set and whose complete combination of selected components is qualified; if no candidate forms a qualified complete graph, planning blocks before any dependency or workload write. This competing-request rule takes precedence over the default and the retention rule that follow ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)). During upgrade, an observed component already in the qualified set is retained unless a dependency, security minimum, denied version, or explicit configuration change requires another version.

Semantic-version ranges may express compatibility constraints, but they never admit an artifact that is absent from the exact qualified list. The CLI reports each resolved component version and one of `default`, `qualified`, or `unsupported`. A version outside the envelope blocks commit and provides a qualified target or corrective action; the installer does not silently downgrade it.

An individually qualified component is not sufficient when the complete combination violates a cross-component constraint or lacks required qualification evidence. In that case, report the conflicting versions and the tested combinations or corrective target; do not imply that all combinations in the per-component lists are supported.

If the customer independently upgraded an installer-managed component to an exact qualified artifact, `rhai upgrade` may produce no action for that component. This retention rule does not adopt Developer Preview software. The installation is recorded as the target product release only after the entire managed component graph, required security floors, health checks, and workload verification satisfy the target and the run commits. New product pins require a new version. A new signed snapshot can offer an optional runtime for an existing feature. Follow the [retention and recovery rules](../architecture/variant-promotion.md#retirement-and-recovery) for installed offers.

### Upgrade recovery contract

Every supported source-to-target pair declares one recovery class in its release record and saved plan:

- `in_place`: the pinned source release can resume without restoring application data. The preferred compatibility window is the target and immediately previous release.
- `restore`: recovery requires a tested backup restore. The preview states the recovery point objective, recovery time objective, and data that may be lost.
- `forward_only`: rollback is unsafe after the displayed irreversible boundary. The preview states the tested forward-recovery action.

An `in_place` upgrade records `prepared`, `applied`, and `verified` while the source remains the last committed release. Source controllers and artifacts remain available, and irreversible cleanup is prohibited. The default commits after verification; a plan with `--pause` stops at `verified` and prints `rhai commit` and `rhai rollback` with the context and run ID. Either commit rechecks fresh target and workload evidence, records the target as the committed release, and permits cleanup. Rollback stops target writers, resumes the pinned source release against compatible APIs and data, verifies the source control plane and workload, and records `rolled_back`.

`resume`, `commit`, and `rollback` follow the [run-selection and execution rules](cli-interface.md#rhai-resume-rhai-commit-and-rhai-rollback). A `restore` or `forward_only` plan does not present an in-place rollback command; it requires explicit approval immediately before crossing its declared boundary and reports the tested restore or forward-recovery procedure instead.

### Migration checkpoints

Under [ADR 0005](../adr/0005-same-minor-olm-helm-conversion.md), use the supported OLM path to reach the transition release. Review conversion separately. Qualify the exact source state, same-minor target product, payload, qualification decision and retained workload identities and digests. Resolve DSC and DSCI mappings before mutation. Reject product splitting, data migration or any change to effective configuration, APIs or endpoints, except the qualified control-plane certificate and trust changes permitted by [ADR 0009](../adr/0009-standardize-certificate-management.md). Reject application workload rollouts and restarts. Permit only the rolling restarts of explicitly identified control planes that those qualified changes require. Verify that the source writers can be fenced and restored while workloads and webhooks remain available. Establish independent probe baselines before handoff. The prototype uses `convert` and `apply`. Direct execution commits after verification unless the plan specifies `--pause`.

Before approving conversion, disclose both limits on return. In the mock, JSON previews and approved results expose `returnNotice` and `closesReturn` where applicable. Direct self-approval also prints the notice to stderr before execution. After commit, a new reviewed plan may restore pinned OLM management until the qualified support period ends or a Helm operation changes managed state, whichever happens first. That operation warns before approval and uses its own recovery contract. Reads, accepted workload writes and no-ops keep the window open. Preserve recovery content, including disconnected mirrors, for its duration. Recheck eligibility and fence Helm writers before reactivating OLM. Verify source reconciliation and all accepted writes without restoring application data.

| What `status` shows | What it means | Available action |
| --- | --- | --- |
| `prepared`, interrupted | The plan and recovery prerequisites were recorded. Individual writers may still be active or partially fenced. | Resume or, when eligible, [roll back by writer state](../architecture/modular-operator-component-migration.md#17-rollback-and-commit-point). |
| `adopted`, interrupted | Ownership transfer started for one or more components; installation-level rollback remains open. | Resume from the checkpoint or roll back. |
| `failed`, checkpoint `adopted` | Adoption completed before a later step failed. | Follow the reported recovery command, or use `rhai doctor` if more diagnosis is needed. |
| `verified` | Every selected target manager, preservation check, webhook, shared service, and independent workload check passed. | Commit the complete installation, roll back while available, or resume to refresh evidence. |
| `committed` | The target owns the installation. Pre-commit rollback has closed. | Retry pending cleanup or review a separate return plan if eligible. |
| `rolled_back` | Source management and the workload have been verified. | Recovery is complete. Repeating rollback makes no further changes. |

See the [failed-run status example](cli-interface.md#rhai-status) for a recovery command.

At a verified checkpoint, `resume` rechecks live state and evaluates fresh probe evidence for the same run without repeating cutover. It commits only if the plan authorized automatic commit; a paused plan remains paused. If evidence is missing, stale, or failing, report the blocker and the available next actions. A failed run retains the last successful checkpoint and reports rollback availability separately. Before commit, rollback restores the pinned source manager in place, proves source reconciliation, verifies resource preservation without restoring application data, and repeats the workload check.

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
