---
title: RHAI Terminal UI Proposal
status: draft
date: 2026-12-08
role: proposed user-visible interface contract
---

# RHAI terminal UI proposal

Run `rhai [--context NAME]` in a terminal to open Home. Its workflows cover installation, upgrade and configuration, migration and recovery, status, diagnosis, mirror preparation, and support-bundle collection. The TUI is a Bubble Tea v2 adapter over the same [shared installer core](../architecture/installer-architecture.md) used by the [Cobra CLI](cli-interface.md). It does not shell out to `rhai` or parse CLI output.

The preview below uses pilot fixtures to show product, cluster, and component selection followed by plan review. Highlighted keys show the administrator's input. The pilot images show only a subset of the full navigation proposed here.

Terminology follows the [shared glossary](../glossary.md). The screenshots and animation are illustrative; the written shared-core and interaction contracts define the proposal.

<img src="images/tui-install.gif" alt="Animated install walkthrough. The administrator chooses OpenShift AI and demo-direct, toggles model serving with Space, and reviews the dependencies before confirming." width="990">

[Why a TUI?](#why-a-tui) · [Start at Home](#start-at-home) · [Choose a cluster](#choose-a-cluster) · [Choose components](#choose-components) · [Review and approve a plan](#review-and-approve-a-plan) · [Track progress](#track-progress) · [Upgrade and migrate](#upgrade-and-migrate) · [Diagnose and recover](#diagnose-and-recover) · [Disconnected and support workflows](#disconnected-and-support-workflows) · [Shared-core contract](#shared-core-contract) · [Go implementation](#go-implementation)

## Why a TUI?

The TUI ships inside the Go `rhai` binary, so installing or updating the CLI also installs or updates the screens. An administrator can run it in a local terminal or interactive SSH session on a bastion using the kubeconfig already available there. It requires no web server or browser connection.

The interface makes available actions and consequences visible without requiring the administrator to remember commands. Pickers show valid products and capabilities, review screens show dependencies and ownership changes, and recovery screens offer only actions valid for the recorded checkpoint. Administrators can explore choices and leave before approving any cluster change.

## Start at Home

```bash
rhai
```

<img src="images/tui-home.png" alt="Home screen with Install a product focused. View installation status and Diagnose a problem are the other choices." width="990">

Run `rhai install`, `rhai upgrade`, or `rhai migrate` to start directly in the corresponding workflow. Supplied choices skip their pickers. Both entry points use the same review and digest confirmation screens. The pilot image shows three actions. The complete Home screen provides:

- Install a product
- Upgrade or configure an installation
- Migrate an OLM-managed installation
- View installation status
- Diagnose or recover a run
- Prepare an image inventory
- Collect or inspect a support bundle

Opening the TUI and browsing these choices are read-only. A write can begin only after a plan and its canonical digest have been reviewed and approved. From Home, **Esc** returns to the shell.

## Choose a cluster

<img src="images/tui-context.png" alt="OpenShift AI cluster picker. The cursor highlights demo-direct and its API server. A second row lists demo-gitops." width="990">

Check the API address before accepting the highlighted context. The current kubeconfig context is initially selected when available. With no current context, choose a row explicitly. With no configured contexts, the picker explains how to configure kubeconfig. A context supplied with `--context NAME` skips this screen and still appears in every review and confirmation view.

## Choose components

<img src="images/tui-components.png" alt="Component picker for demo-direct. Core is required, Model serving is checked and focused, and AutoRAG and OpenShell are unchecked." width="990">

**Core** is required. Use the arrow keys to focus an optional component and **Space** to toggle its checkbox. The example catalog offers **Model serving**, **AutoRAG**, and **OpenShell**. Select **Model serving** and press **Enter** to ask the shared planner to resolve dependencies and preflight the selected cluster.

The picker renders only capabilities in the selected signed parent release and promoted variant. Any illustrative prerelease entry is assumed to have reached Technology Preview and completed installer integration. Developer Preview (Experimental) software never appears in the picker, status screens, diagnosis, or support workflows, even when independently installed on the cluster.

Upgrade and configuration flows start with the installed selection and show additions, removals, and changed settings. Migration starts with every selected component and shared service in the discovered OLM-managed installation; it does not offer component-by-component commit decisions.

## Review and approve a plan

<img src="images/tui-review.png" alt="Review for demo-direct showing the core, KServe, and cert-manager to install, a shared gateway to reuse, and no blockers. Back has focus." width="990">

The review shows the exact plan identifier, target cluster and installation, source and target product versions, normalized architecture and accelerator variants, parent, variant, and promotion digests, resource and ownership changes, privileges, dependencies to install or reuse, blockers, required lock scopes, and the full canonical plan digest. A details view shows dependency health and topology. **Back** revises the selection and asks the core to create a new plan. Any change to executable inputs or actions changes the digest and invalidates the previous confirmation.

When no blocker remains, the action button names the operation and target, such as **Install on demo-direct**. Selecting it opens a final confirmation that repeats the cluster, operation, and full digest. Confirmation binds approval to that exact digest. Irreversible stages and support-status changes require their own explicit confirmation at the point identified by the plan. Canceling or leaving review makes no cluster change.

For an Argo CD plan, approval enables **Render GitOps stages** instead of direct execution. The TUI writes the same immutable, digest-pinned stage bundles as `rhai render`; it does not directly mutate resources owned by GitOps.

## Track progress

After confirmation, the progress screen renders typed events emitted by the shared core. It shows the active stage, completed and pending actions, acquired Lease scopes, and any waiting, retry, or verification state. Platform readiness and independent workload verification remain separate outcomes.

Closing the TUI does not cancel the cluster operation and does not invent a paused state. An in-cluster stage Job continues independently; a direct operation can be recovered or retried from its last durable journal step. On reopening, **View installation status** reconciles live resources with the journal and shows the safe next action. If another process holds a required Lease, the view identifies the scope, operation, holder, run ID, and expiry when available. A lost Lease, changed fencing epoch, or journal conflict stops further mutations and sends the user to recovery.

## Upgrade and migrate

Upgrade uses the same selection, plan, digest review, and execution flow as install. Target selection can filter qualified product releases by channel or security advisory. Security fixes resolve to z-stream releases. An early-access channel may contain installer-managed Technology Preview components but excludes Developer Preview software. The review shows `current → target` even for a same-version configuration change and follows the installation's current owner. For an incremental release it shows the product version, channel, release reason or advisory, and separate **Direct changes**, **Transitive changes**, and **Retained** groups. The TUI does not offer arbitrary component versions outside a signed product release.

The retained group shows each observed component version and whether it is the release default or another exact qualified artifact. The review also shows the version-pair recovery class (`in_place`, `restore`, or `forward_only`), rollback boundary, retained source artifacts, and any recovery point, recovery time, or data-loss statement. A retained component must have no apply, restart, migration, or Helm revision in the plan. If a dependency, security floor, denied version, or shared contract requires a change, the TUI places it under **Transitive changes** and explains the constraint. GitOps-owned changes are rendered for the owning application.

An `in_place` upgrade records `prepared`, `applied`, and `verified` while the source remains the last committed release. At `verified`, the run view offers **Commit upgrade**, **Roll back upgrade**, and **Refresh verification**. Rollback resumes and verifies the pinned source release; it does not merely invoke Helm history. A `restore` or `forward_only` upgrade shows the tested recovery procedure instead of offering an in-place rollback action, and requires explicit confirmation at its declared boundary.

Migration is one installation-wide run. Component and dependency-group actions appear as internal progress, while the durable lifecycle uses these checkpoints:

- `prepared`: the plan and rollback prerequisites are recorded.
- `adopted`: ownership transfer has begun and installation-level rollback remains open.
- `verified`: all required managers, shared services, preservation checks, webhooks, and workload probes passed.
- `committed`: one global commit point finalized target ownership and closed rollback.
- `rolled_back`: source management and workloads were restored and verified.

At `verified`, the run view offers **Commit installation**, **Roll back installation**, and **Refresh verification**. It displays aggregate probe evidence and the plan digest before confirmation. Commit and rollback reacquire the run's required Leases and recheck fencing, the journal, live ownership, and evidence. There is no per-component commit.

## Diagnose and recover

From Home, choose **Diagnose or recover a run** and select the target. From installation status, select a failed or interrupted run and choose **Diagnose**. The example screen shows where migration stopped and the action available for that run.

<img src="images/tui-doctor.png" alt="Doctor identifies TARGET_APPLY_FAILED at the adopted checkpoint and displays a rollback command for demo-olm-rollback and run mig-demo-03." width="990">

The screen includes the context, installation, run ID, plan digest, recovery class and boundary, last durable checkpoint, failure reason, and available recovery actions. It may also show the equivalent CLI command for use in automation or a different terminal. Recovery calls the same core methods used by `rhai upgrade` or `rhai migrate` recovery commands; it never reconstructs behavior from the displayed command. [Upgrade recovery contract](cli-interface.md#upgrade-recovery-contract) · [Migration checkpoints and recovery rules](cli-interface.md#migration-checkpoints)

## Disconnected and support workflows

**Prepare an image inventory** selects a pinned parent release and promoted architecture and accelerator variant, configuration, registry, and optional OLM source inventory. It previews target and rollback artifacts, shows a size estimate when catalog metadata provides one, and writes the same digest-pinned inventory as `rhai images`. Inventory generation requires no cluster or registry connection. Mirror verification remains part of target-cluster preflight.

**Collect a support bundle** first previews contents and redactions, then writes the archive after confirmation. **Inspect a support bundle** is local and read-only. These flows use the same typed requests and results as their CLI equivalents and never display secret values.

Status, diagnosis, image inventory, and support-bundle views remain scoped to installer-managed inventory. They do not discover or classify Developer Preview software. Adding Developer Preview software therefore does not alter the TUI's support verdict for the managed base installation.

## Shared-core contract

The CLI and TUI differ only in interaction and presentation:

- Both create the same typed install, upgrade, migration, recovery, image, and support requests.
- Both receive the same typed plans, diagnostics, progress events, checkpoints, and results.
- The core alone owns discovery, validation, canonical encoding, `planDigest`, approval checks, Lease coordination, execution, journaling, and recovery rules.
- The TUI never shells out to the CLI, parses terminal text, or maintains separate lifecycle logic.
- Equivalent requests must yield the same plan digest, blockers and reason codes, mutation scopes, and final state in contract tests.

## Go implementation

Use **Go with Bubble Tea v2** for screen state, keyboard focus, navigation, and rendering. **Cobra** parses the command and flags, then routes interactive requests to Home or the selected Bubble Tea workflow. Keep shared-core packages independent of Cobra, Bubble Tea, terminal capabilities, and rendered text.

Keep navigation responsive during discovery and cluster operations. Bubble Tea commands call core APIs asynchronously and convert typed core events into Bubble Tea messages. Returning **Back** changes the request and obtains a new plan. Confirming a plan passes its displayed digest through the core approval API. Progress subscribes to the same event stream used by CLI progress rendering.

Check both stdin and stdout before launching a screen. Bare `rhai` prints root help to stdout and exits zero if either is redirected. Explicit commands keep their own output and approval rules. [Command behavior](cli-interface.md#choose-how-to-run-an-operation) Support terminals without color, do not rely on color alone for state, keep the focused control visible, expose all actions by keyboard, and preserve full identifiers in a details view even when a narrow layout abbreviates them.

## Design references

- Bubble Tea documents the Go model, update, and view functions and the commands that return messages for asynchronous work. [Bubble Tea v2](https://pkg.go.dev/charm.land/bubbletea/v2)
- Cobra provides the command tree, flag parsing, and help used to expose the TUI alongside the other Go CLI commands. [Cobra](https://github.com/spf13/cobra)
- OpenCode lets users discover actions available in the current view and backs out of shell mode with Esc. RHAI applies those ideas with a short footer that names the available keys and where Back leads. [OpenCode TUI](https://opencode.ai/docs/cli/tui/)
- Codex shows the active working directory near the top and presents named choices for review. RHAI uses that space for the cluster and API server and puts the target name in the installation action. [Codex CLI](https://learn.chatgpt.com/docs/codex/cli)
