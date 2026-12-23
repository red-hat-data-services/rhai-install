---
title: RHAI Terminal UI Proposal
status: draft
date: 2026-12-09
role: proposed user-visible interface contract
---

# RHAI terminal UI proposal

Run `rhai` in a terminal to choose a cluster or `rhai --context NAME` to open its actions directly. Its workflows cover installation, upgrades and OLM handoffs, recovery, status, diagnosis, mirror preparation, and support-bundle collection. The TUI is a Bubble Tea v2 adapter over the same [shared installer core](../architecture/installer-architecture.md) used by the [Cobra CLI](cli-interface.md). It does not shell out to `rhai` or parse CLI output.

Start with the [current cluster-first flow](#start-at-home) or [try the local mock](../../cmd/rhai/README.md). The screenshots illustrate selected decisions. See the [glossary](../glossary.md) for terminology.

<details>
<summary>Earlier prototype animation with a different starting screen</summary>

This recording starts with an action and product. The current proposal starts with a cluster and asks for the product only when needed.

<img src="images/tui-install.gif" alt="Earlier install flow showing product and cluster selection, model serving selection and dependency review." width="990">

</details>

[Why a TUI?](#why-a-tui) · [Start at Home](#start-at-home) · [Choose a cluster](#choose-a-cluster) · [Choose feature bundles](#choose-feature-bundles) · [Review and approve a plan](#review-and-approve-a-plan) · [Track progress](#track-progress) · [Upgrade and OLM handoff](#upgrade-and-olm-handoff) · [Diagnose and recover](#diagnose-and-recover) · [Disconnected and support workflows](#disconnected-and-support-workflows) · [Shared-core contract](#shared-core-contract) · [Go implementation](#go-implementation)

## Why a TUI?

The TUI ships inside the Go `rhai` binary, so installing or updating the CLI also installs or updates the screens. An administrator can run it in a local terminal or interactive SSH session on a bastion using the kubeconfig already available there. It requires no web server or browser connection.

The interface makes available actions and consequences visible without requiring the administrator to remember commands. Pickers show valid products and feature bundles, review screens show dependencies and ownership changes, and recovery screens offer only actions valid for the recorded checkpoint. Administrators can explore choices and leave before approving any cluster change.

## Start at Home

```bash
rhai
```

Home opens the cluster picker. Check the highlighted cluster and its API address, then press **Enter** to see available actions. Use **/** to filter the list. Press **f** for file tools that need no cluster, including image inventory preparation and inspection of a saved support bundle.

After selection, the welcome artwork disappears. The mock keeps a compact product header where space permits and uses the same focus marker and keyboard hints throughout the workflow. The selected cluster determines the next step.

- On an empty cluster, choose **Start installation** or **Review prerequisites**. Start with the recommended release and offer **Esc** from the bundle picker to change it.
- On an installed cluster, manage feature bundles at the current release. For a single eligible patch, show the target and go straight to review with the installed selection. Offer a release picker when several upgrades are available. An Argo CD installation offers stage generation.
- For a handoff, review the migration or adoption target. If the Agent Sandbox provider blocks adoption, review prerequisites and retry after administrator action.
- For an interrupted or paused run, review the available recovery actions.
- For any cluster, inspect status, run diagnostics, collect a support bundle, or choose **Switch cluster**.

Run `rhai install` or `rhai upgrade` to start directly in the corresponding workflow. Supplied choices skip their pickers. If the cluster requires a different operation, the TUI offers it for explicit selection. Browsing is read-only. A write can begin only after a plan and its canonical digest have been reviewed and approved. From the unfiltered Home screen, **Esc** returns to the shell.

## Choose a cluster

<img src="images/tui-context.png" alt="OpenShift AI cluster picker. The cursor highlights demo-direct and its API server. A second row lists demo-gitops." width="990">

Each row represents a kubeconfig context. Contexts for the same cluster appear together so you can compare namespaces and configured users. **Current** marks the active kubeconfig context and **>** marks the highlighted row. The cursor starts on the current context when available. Check the API address or press **d** for the full context details before pressing **Enter** to inspect the cluster. Browsing the list and viewing context details use local kubeconfig only. With no current context, choose a row explicitly. With no configured contexts, the picker explains how to configure kubeconfig. A context supplied with `--context NAME` skips this screen and still appears in every review and confirmation view.

## Choose feature bundles

<img src="images/tui-components.png" alt="Feature bundle picker for demo-direct. Model serving is checked and focused. Optimized inference is unchecked and requires Model serving." width="990">

The image shows a subset of the [mock release catalog](../../cmd/rhai/reference.md#feature-bundles-by-release). For a serving-only rehearsal, keep **Model serving** checked and use the arrow keys and **Space** to clear the other defaults. **Optimized inference** requires Model serving. Press **Enter** to resolve dependencies and check the cluster. The product foundation appears in the plan.

The picker uses the verified product, selected qualification, and any selected named profile. For a release with several named compositions, use its designated default or ask for a choice. A release without profiles uses its product composition without a profile screen. Show required bundles as fixed and default bundles as initially selected. Any illustrative prerelease entry is assumed to have reached Technology Preview and completed installer integration. Developer Preview (Experimental) software never appears in the picker, status screens, diagnosis, or support workflows, even when independently installed on the cluster. The read-only [feature bundle list](cli-interface.md#rhai-bundles) is also available without opening the TUI.

Upgrade and configuration flows start with the committed bundle selection and show additions, removals, affected workloads, and remaining consumers of shared providers. In the deferred runtime experiment, show the installed registration and default separately from available alternatives. Keep the installed choice until the user selects a qualified replacement. Explain a retired choice and its allowed next actions. A new offer never preselects an update.

Migration maps the discovered source to the target composition, supported configuration, and dependency choices. Unresolved mappings block handoff. Each operation has one installation-level commit decision.

### Resolve a missing provider

Show the affected bundle, who owns its prerequisite and what the administrator can do next. Keep the current selection through **Retry checks**.

| Discovery result | Guided behavior |
| --- | --- |
| Compatible provider | Show reuse and the existing owner in the plan. Skip the provisioning prompt. |
| Missing customer-owned OLM provider | Show the package, channel, operator namespace, target namespaces and required APIs. Ask the administrator to install it and offer **Retry checks**. Never offer to create a Subscription. |
| Missing installer-managed Helm provider | When the release, policy and permissions allow it, offer **Add to plan** or **I’ll ask my administrator**. Otherwise explain the administrator action. Show the readiness check and require final plan approval. |
| Incomplete discovery, incompatible provider or unclear ownership | Explain the failed check and how to resolve it before retrying. |

Keep ownership and the proposed action visible at review. Use **Details** for the exact permissions and readiness checks. The [provider contract](cli-interface.md#provision-missing-dependency-providers) applies to both interfaces.

The [local OpenShell demo](../../cmd/rhai/README.md#preview-openshell-adoption) simulates Subscription creation. The [live pilot](../pilot-proposal.md#2-pass-connected-direct-installation) requires customer ownership of OLM providers even with `allow-install`.

## Review and approve a plan

<img src="images/tui-review.png" alt="Review for demo-direct showing the core, KServe, and cert-manager to install, a shared gateway to reuse, and no blockers. Back has focus." width="990">

The review summarizes the target, any named profile, selected and transitive feature bundles, material changes, provider ownership, blockers, recovery boundary, and commit behavior, and shows the full canonical plan digest. Press **d** for details of the same plan, including selection reasons, exact component artifacts, dependency providers and owners, resource changes, and lock scopes. The [CLI output rules](cli-interface.md#output-and-exit-status) identify what must remain visible before approval. Keep the removal summary and output destination visible alongside the approval action, even when other details scroll.

**Edit options** opens the applicable release, bundle, deployer and pause choices. Cancel a picker with **Esc** to restore the reviewed plan and return to **Edit options**. Clear any filter first. A release edit preserves compatible bundle selections, the deployer and the pause setting. List unavailable selections and default to **Keep current release**. Drop them only with explicit confirmation. Same-release configuration keeps the release fixed.

**Save plan** writes the reviewed JSON to a new file and exits. An invalid path stays editable. Keep the insertion point visible when a long path scrolls. **Back** leaves review without approval. A saved plan opened with `apply` cannot be edited. Any change to executable inputs or actions changes the digest and invalidates the previous confirmation.

When preflight is blocked, offer the applicable **Edit selection**, **Edit config**, and **Retry checks** actions described in the [blocked-preview contract](cli-automation-and-recovery.md#when-a-preview-is-blocked). Managed dependencies to be installed remain part of the reviewed plan.

When no blocker remains, the action button names the operation and target, such as **Install on demo-direct**. Selecting it confirms the reviewed plan and its displayed digest; no second confirmation screen is needed. Irreversible stages and support-status changes require their own explicit confirmation at the point identified by the plan. Canceling or leaving review makes no cluster change.

Guided installation, upgrade and `rhai apply PLAN` use the same Argo CD directory picker. Select **Choose GitOps directory** and enter a path. Enter accepts the path and Esc cancels it. Both return to review without writing files. Show the local destination alongside **Render GitOps stages** before confirmation. Use **Change GitOps directory** to correct the path before rendering. If the destination already exists or cannot be written, edit the path and confirm again. The plan and digest stay the same. A rejected directory leaves the selection export pending so that the saved configuration reflects the final plan. A saved plan opened with `rhai apply PLAN --render-to DIR` already supplies the destination. The TUI writes the same immutable, digest-pinned stage bundles as `rhai apply`. Git review approves the rendered change. The administrator or CI runner initializes the journal and prepares any prerequisites before releasing sync to Argo CD. Rendering alone leaves the cluster unchanged. [GitOps execution](cli-automation-and-recovery.md#gitops-execution)

## Track progress

After confirmation, the progress screen renders typed events emitted by the shared core. It shows the active stage, completed and pending actions, acquired Lease scopes, and any waiting, retry, or verification state. Platform readiness and independent workload verification remain separate outcomes. For a fresh install, show the regular-user probe and running digest checks before completion. If either is missing or fails, show the uncommitted run and its recovery action.

Show migration stage type and progress, including background work that blocks the next upgrade. For revisioned rollouts, show the component revisions and workload assignment or routing when known. [Stage and rollout contracts](cli-automation-and-recovery.md#migration-stages)

Closing the TUI does not cancel the cluster operation and does not invent a paused state. Argo CD continues reconciling active declarations. Recover an interrupted direct run or finite GitOps step from the journal after checking live state. On reopening, **View installation status** reconciles live resources with the journal and shows the safe next action. If another process holds a required Lease, the view identifies the scope, operation, holder, run ID, and expiry when available. On detected Lease loss, a changed epoch or a journal conflict, stop issuing new writes. Show the previous holder and any unresolved writes. Block [takeover](../architecture/installer-architecture.md#lease-loss-and-takeover) while exclusion is uncertain.

For a single installation, **Last committed installation** shows the product name, version, and management method. Press **d** in status or plan review to see the installation ID and press **d** again to return to the summary. If several installations match, show each ID alongside its product and version so the administrator can distinguish them. Show any [withdrawal warning](cli-interface.md#rhai-status) from the consulted payload with the reason and advisory. Distinguish no listed fix from a fix outside this installation’s scope or source. Offer only an eligible fix.

For a failed or blocked run, the status view shows the recorded fault, affected resource when known, and available recovery action. It offers **Diagnose** when more information is needed or recovery eligibility is unverified. [CLI status](cli-interface.md#rhai-status)

## Upgrade and OLM handoff

Upgrade uses the same selection, plan, digest review, and execution flow as install. Target selection can filter qualified releases by channel or security advisory. Product upgrades show `current → target`. A same-release change shows the current release once, **Review configuration** and **Apply configuration**. For an incremental release it summarizes direct, transitive, and retained components; details show their versions and qualification and explain constraints behind transitive changes. Deployment follows the discovered owner; GitOps-owned changes are rendered for its application.

Show each CPU platform, its supported bounds and the general, targeted or pending availability of each accelerator scope. A targeted fix must identify eligible sources and explain outstanding remediation. Only a matching qualified scope is selectable. Keep withdrawn versions visible and unavailable for new installs, upgrade hops and conversion targets. For an installed [withdrawn release](../architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release), offer all in-place changes the scope permits. Show the warning and advisory at plan review. In the deferred [shared-provider experiment](../architecture/variant-promotion.md#shared-provider-patches), show all affected installations and require one confirmation for the complete plan. Keep the provider under the existing owner.

In the deferred runtime experiment, show applicable defaults, installed versions and selectable offers for the chosen feature and platform. Use the same [runtime selections](cli-interface.md#runtime-selections) as YAML. Require an explicit selection to change a registration. Show the registration that changes and which peers stay in place. Explain any [retired offer](../architecture/variant-promotion.md#retirement-and-recovery) and why it can be retained or must be replaced. Block unlisted moves and choices outside the selected scope.

When a target needs intermediate releases, show the full path, required stops, and recovery boundary for each hop. Identify the current hop as the only one being approved, then offer the next plan after its prerequisites pass. [Transition paths](cli-automation-and-recovery.md#supported-transition-paths)

When the target qualifies standalone Helm adoption, show the discovered Helm release, settings and resources to preserve, and the new owner in the upgrade review. Show shared provider actions separately. [Standalone Helm adoption](cli-interface.md#adopt-a-standalone-helm-release)

The review also shows the recovery class, rollback boundary, retained source artifacts, and any recovery point, recovery time, or data-loss statement. For a direct `in_place` upgrade, show that successful verification automatically commits and closes the rollback window. Offer a choice to pause before commit; a paused run offers **Commit upgrade**, **Roll back upgrade**, and **Refresh verification**. A `restore` or `forward_only` upgrade shows its recovery procedure and requires confirmation at the declared boundary. See the [compatibility and recovery contracts](cli-automation-and-recovery.md#compatibility-and-recovery-contracts).

For an OLM source, explain any required external upgrade or qualification blocker. **Convert OLM to Helm** goes directly to review for a single qualified pair with the installed selection fixed. Show retained identities and digests in details, both managers, the pause choice and the two limits on return before approval. A paused run offers commit or rollback. After commit, **Roll back to OLM** opens a fresh review while eligible. Show the support deadline and warn when a proposed Helm change will end eligibility. Reads and no-ops preserve it. [Migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints)

## Diagnose and recover

Select the cluster, then choose **Run diagnostics** or a recovery action for the current checkpoint. From installation status, select a failed or interrupted run and choose **Diagnose**. The example screen shows where migration stopped and the action available for that run.

<img src="images/tui-doctor.png" alt="Doctor identifies TARGET_APPLY_FAILED at the adopted checkpoint and displays a rollback command for demo-olm-rollback and run mig-demo-03." width="990">

The screen includes the context, installation, run ID, plan digest, recovery class and boundary, last durable checkpoint, failure reason, and available recovery actions. It may also show the equivalent CLI command for use in automation or a different terminal. Recovery calls the same core methods used by `rhai resume`, `rhai commit`, and `rhai rollback`; it never reconstructs behavior from the displayed command. [Upgrade recovery contract](cli-automation-and-recovery.md#upgrade-recovery-contract) · [Migration checkpoints and recovery rules](cli-automation-and-recovery.md#migration-checkpoints)

For an interrupted [aggregate rollback](cli-interface.md#rhai-status), show `rolling_back` alongside the last checkpoint and the outstanding source checks. Offer recovery through the recorded deployer when eligible. Hide **Commit** even if the last checkpoint was `verified`.

## Disconnected and support workflows

**Prepare an image inventory** asks for the operation, product, qualified platform, configuration and registry. For a managed change, require a local descriptor identifying the recorded source, requested target and signed release rules. Show the recorded source, retained peers, target and rollback artifacts before export. For OLM conversion, require the local OLM source inventory. Reject missing or ambiguous inputs. Show a size estimate when available. Write the same offline inventory as [`rhai images`](cli-interface.md#rhai-images) without contacting the cluster or registry. Preflight checks the live source and mirror.

**Collect a support bundle** first previews contents and redactions, then writes the archive after confirmation. A dry run can save that preview as JSON without collecting an archive. **Inspect a support bundle** is local and read-only. These flows use the same typed requests and results as their CLI equivalents and never display secret values.

Status, diagnosis, inventory, and support views cover installer-managed resources. Developer Preview software is not discovered or classified and does not alter the managed installation's support verdict.

## Shared-core contract

The [shared installer core](../architecture/installer-architecture.md) owns planning, execution, and recovery for both interfaces. Contract tests verify that equivalent CLI and TUI requests produce the same plan digest, blockers, reason codes, mutation scopes, and final state.

## Go implementation

For the rationale behind Bubble Tea v2 and the shared installer core, see the [CLI Implementation Language Decision](../adr/0007-cli-implementation-language.md).

- **Terminal detection.** Open a screen only when both stdin and stdout are terminals. If either is redirected, bare `rhai` prints root help to stdout and exits `0`. [Command behavior](cli-automation-and-recovery.md#choose-how-to-run-an-operation)
- **Keyboard and color.** Honor `NO_COLOR`. Use distinct focus and selection markers in monochrome, such as `>` for focus and `[x]` for selection. Keep all actions keyboard-accessible and full identifiers available in the details view on narrow terminals.
- **Async cancellation.** When **Esc** or **Back** leaves discovery, preflight, or planning, cancel the pending request and ignore late results from that screen.

## Design references

- Cobra provides the command tree, flag parsing, and help used to expose the TUI alongside the other Go CLI commands. [Cobra](https://github.com/spf13/cobra)
- OpenCode lets users discover actions available in the current view and backs out of shell mode with Esc. RHAI applies those ideas with a short footer that names the available keys and where Back leads. [OpenCode TUI](https://opencode.ai/docs/cli/tui/)
- Codex shows the active working directory near the top and presents named choices for review. RHAI uses that space for the cluster and API server and puts the target name in the installation action. [Codex CLI](https://learn.chatgpt.com/docs/codex/cli)
