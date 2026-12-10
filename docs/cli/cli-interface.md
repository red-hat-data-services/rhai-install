---
title: OpenShift AI CLI Interface
status: draft
date: 2026-12-09
role: proposed user-visible interface contract
---

# OpenShift AI CLI interface

This draft defines `rhai` command syntax, inputs, and output guarantees. The CLI and TUI use the same [installer core](../architecture/installer-architecture.md).

<a id="how-to-review-this-document"></a>

## How to use this document

Start with the [command overview](#command-overview). Each [command entry](#command-reference) includes syntax and an example. The [shared rules](#shared-rules) cover options and output. The [walkthrough](cli-walkthrough.md) provides a [quickstart](cli-walkthrough.md#quickstart) and illustrative rehearsals. The [automation and recovery contract](cli-automation-and-recovery.md) defines plans and execution; the [TUI proposal](cli-tui.md) covers screens. Terminology follows the [shared glossary](../glossary.md).

## Command overview

If you are unsure what is installed or who manages it, run `rhai status`. To install a product for the first time on this cluster, run `rhai install`. The commands below illustrate the proposed interface. Linked task names open the full reference.

**Lifecycle and recovery**

| Example command | Task | What happens |
| --- | --- | --- |
| `rhai status` | [Inspect the cluster](#rhai-status) | Shows installations, who manages them, workload verification, and the next available action. Read-only. |
| `rhai doctor` | [Diagnose a fault](#rhai-doctor) | Runs read-only checks and identifies the affected resource and next recovery step when known. |
| `rhai` | [Open the terminal UI](cli-tui.md) | Opens Home when stdin and stdout are terminals. If either is redirected, prints root help to stdout and exits zero. |
| `rhai install` | [Install a product](#rhai-install) | Choose a product, cluster, and capabilities. Review dependencies and confirm before installation. |
| `rhai upgrade --version 0.1.0-demo.2` | [Upgrade an installation](#rhai-upgrade) | Reviews the version-pair recovery contract and release changes, then asks for confirmation. An in-place upgrade stops at verification for commit or rollback. |
| `rhai migrate --version 0.1.0-demo.2` | [Migrate from OLM](#rhai-migrate) | Reviews the ownership handoff. After confirmation, runs it and stops at verification for commit or rollback. |
| `rhai resume --context demo-olm --run mig-demo-01` | [Resume](#rhai-resume-rhai-commit-and-rhai-rollback) | Continues from the recorded checkpoint or refreshes verification evidence. |
| `rhai commit --context demo-direct --run upg-demo-01` | [Commit](#rhai-resume-rhai-commit-and-rhai-rollback) | Rechecks the verified target and commits the run. |
| `rhai rollback --context demo-olm --run mig-demo-01` | [Roll back](#rhai-resume-rhai-commit-and-rhai-rollback) | Restores and verifies the source while the rollback window is open. |

Copy the context and run ID printed by `rhai status`. The recovery commands work for upgrades and migrations.

**Plans, offline work, and diagnostics**

Use `--dry-run` to preview changes or `--output FILE` to save a reviewable plan. Both exit before cluster writes.

| Example command | Task | What happens |
| --- | --- | --- |
| `rhai install --output install.json` | [Save a plan for review](cli-automation-and-recovery.md#choose-how-to-run-an-operation) | Collects the installation choices and saves the resolved plan after preflight passes. |
| `cat install.json` | [Inspect it](#rhai-apply-and-rhai-render) | Displays the recorded plan and changes locally. |
| `rhai apply install.json --approved-digest sha256:...` | [Apply it](#rhai-apply-and-rhai-render) | Verifies approval of the exact plan digest, rechecks the cluster, and executes the direct plan. |
| `rhai render gitops-plan.json --approved-digest sha256:... --output ./gitops/` | [Render for Argo CD](#rhai-apply-and-rhai-render) | Verifies approval and writes staged, pinned GitOps configuration. |
| `rhai images --help` | [Find mirror inventory options](#rhai-images) | Shows the inputs for generating a pinned mirror inventory. Add `--from-olm source.yaml` to include rollback artifacts for migration. |
| `rhai support-bundle collect --output run.tar.gz` | [Collect diagnostics](#rhai-support-bundle) | Writes a redacted archive. Use `--preview` to inspect its proposed contents first. |
| `rhai support-bundle analyze run.tar.gz` | [Analyze a bundle](#rhai-support-bundle) | Reads the saved diagnostic evidence locally. |
| `rhai version` | [Check the CLI build](#rhai-version) | Reports the CLI build and supported artifact versions. |
| `rhai status --context demo-olm --format json` | [Read status in CI](#output-and-exit-status) | Writes one versioned JSON result. Exit zero means discovery succeeded, even when the reported run failed. |

In the terminal transcripts below, lines beginning with `$` are commands. The following lines show example output.

## Command reference

### rhai status

`status` is read-only and never prompts. Use it to discover installations, inspect a run, or read downloaded release evidence.

**Usage**

```text
rhai status [--context NAME] [--product ID] [--installation ID] [--run ID] [--format text|json]
rhai status --evidence FILE [--format text|json]
```

| What to inspect | Example | Result |
| --- | --- | --- |
| Current cluster | `rhai status` | Installations, owners, readiness, workload verification, and available actions. |
| One installation | `rhai status --context demo-direct --installation serving-a` | Status and available actions for that installation. |
| One upgrade or migration | `rhai status --context demo-direct --run upg-demo-01` | Source, target, committed release, recovery class and boundary, checkpoint, and eligible recovery commands. |
| Downloaded CI evidence | `rhai status --evidence zstream-evidence.json` | Component and architecture results from the file. Works offline. |

**For automation.** Exit `0` means the read succeeded, including when a run failed, several installations matched, or nothing is installed. Inspect the reported state and next action before proceeding. An incomplete discovery, unknown run, or unmatched installation selector exits `1`. Combining `--evidence` with cluster selectors exits `2`.

```text
$ rhai status --context demo-direct
Target           demo-direct · OpenShift AI · serving-a
Release          serving · namespace redhat-ods-applications · revision 1 · 0.1.0-demo.1
Channel          early-access
Components       KServe 1.4.2 · MLflow 2.15.0 · platform core 0.1.0
Support          supported · all observed component digests qualified for 0.1.0-demo.1
Management       Helm · direct
Platform         ready
Workload         unverified
Next             rhai upgrade --context demo-direct --installation serving-a
```

This excerpt shows the recovery fields after a partial chart apply. Copy the command for the run you inspected. [Recovery walkthrough](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit)

```text
$ rhai status --context demo-olm-rollback --run mig-demo-03
Run              mig-demo-03 · failed
Checkpoint       adopted
Fault            TARGET_APPLY_FAILED · target chart apply failed
Resource         Deployment/kserve-controller-manager · redhat-ods-applications
Next             rhai rollback --context demo-olm-rollback --run mig-demo-03
```

This illustrative run has committed its first hop, but background work must finish before the next one:

```text
$ rhai status --context demo-direct --run upg-demo-01
Run              upg-demo-01 · committed
Path             3.6.0 → 3.7.0 → 3.8.0 · hop 1 committed
Background       data migration running
Next upgrade     STAGE_BLOCKED · data migration must complete
Next             rhai status --context demo-direct --run upg-demo-01
```

**Cluster and installation fields**

- Cluster discovery defaults to the current kubeconfig context. Filter by product with `--product` or select an installation with `--installation`. If the installation is unknown or the product and installation do not match, report the lookup failure instead of suggesting a fresh install. A run outside either filter fails lookup.
- For Helm installations, include the release name, namespace, revision, product version, normalized architecture and accelerator variant, parent-release digest, variant-manifest digest, promotion-record digest, channel, resolved component versions, and support verdict when known.
- For multiple installations, list each ID with its product, namespace, version, and owner. Suggested installation commands include the context and installation ID.

**Run and fault fields**

- Include the last recorded activity and checkpoint. Select an active or completed run with `--run`. Select one matching active run automatically; when several match, list their IDs and installations.
- For an upgrade or migration run, show the source, target, last committed release, resolved variants, component versions and digests, qualification status, recovery class and boundary, plan digest, checkpoint, and eligible actions. While a run is active, show its required lock scopes and the holder and expiry of any acquired Lease.
- For a transition path, show the requested final target, current hop, remaining hops, and whether the next upgrade is eligible. Show each migration stage's type and state, any known Job reference, blocking reason, and next action. When a revisioned rollout is used, show the component revisions and their routing or workload assignment when known.
- The source stays the last committed release through verification and rollback. At commit, report the target as committed even if source cleanup is pending.
- For a failed or blocked run, show the recorded reason, a plain-language description, the affected resource's kind, namespace, and name when known, the last checkpoint, and the eligible next action. Print the exact recovery command with context and run ID when eligibility is known.
- When more diagnosis is needed or recovery eligibility is unverified, say so and suggest `rhai doctor` with the context and run ID. For a GitOps-owned run, identify the owning application and the Git action needed. Status reports available evidence without running additional diagnostic checks. A recovery command rechecks eligibility before making changes.

**JSON fields**

For an upgrade or migration run, include:

- **Release identities:** `sourceRelease`, `targetRelease`, `committedRelease`, and the source, target, and committed parent, variant, and promotion digests. Use `null` for unavailable or inapplicable identities, such as parent, variant, or promotion digests for a legacy OLM source.
- **Components:** `resolvedComponents`, including each component's qualification status and manager.
- **Recovery and plan:** `recoveryClass`, `rollbackBoundary`, `planDigest`, and the full `targetInventoryDigest` from the reviewed plan. CI can use the digests to match the run to the reviewed proposal and target inventory.
- **Transition progress:** When applicable, include `requestedTargetRelease`, the one-based `currentHop`, and a `transitionPath` array with `sourceRelease`, `targetRelease`, `recoveryClass`, and `rollbackBoundary` for each hop. Include `stages` with each stage's `type` (`blocking`, `cutover`, `background`, or `cleanup`), `state` (`pending`, `running`, `succeeded`, `failed`, or `unknown`), and `jobRef` (`namespace` and `name`) when available. Set `nextUpgradeEligible` to `true`, `false`, or `null` when eligibility is unknown, and include the reason code in `nextUpgradeBlocker` when known.

For a fault, use `reason` and `message`. Include `affectedResource` with `kind`, `name`, and `namespace` when known. Omit `namespace` for cluster-scoped resources and `affectedResource` when the resource is unknown. Use `nextAction` and `nextCommand` for the available action. When eligibility cannot be determined, set `nextAction` to `diagnose` and point `nextCommand` to `rhai doctor`.

| Discovered state | Next action |
| --- | --- |
| Product absent | Suggest `rhai install` after discovery confirms absence. |
| Discovery incomplete | Report what prevented discovery and how to retry. |
| Target managed | Suggest qualified upgrades in the installed channel, identify applicable security-advisory z-streams, optionally offer installer-managed Technology Preview releases, or identify the owning GitOps application. |
| Qualified hybrid | Report each component manager, keep the RHOAI operator for its assigned components, state that cluster OLM and unrelated operators are retained, and suggest the next qualified product transition. |
| Install incomplete | Identify unfinished work and give the retry or replan command. |
| Upgrade prepared, applied, interrupted, or verified | Show its recovery class and the eligible resume, commit, rollback, restore, or forward-recovery action. |
| OLM managed | Suggest a supported migration or report the blocker. |
| Migration in progress, interrupted, or verified | Show the checkpoint and the actions available in the [migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints). |

**Local evidence.** `rhai status --evidence FILE` reports component digests, rebuild and test results, and publication by architecture. A valid file exits `0` even if it records a failed or pending check. An unreadable or invalid file exits `1`. Cluster selectors are `--context`, `--product`, `--installation`, and `--run`.

```text
$ rhai status --evidence zstream-evidence.json
Publication      amd64 published · arm64 pending
```

### rhai doctor

**Usage** `rhai doctor [--context NAME] [--installation ID] [--run ID]`. Run read-only diagnostic checks on a cluster, installation, or run. `--installation` scopes installation checks. If both selectors are supplied, the run must belong to that installation. An unknown installation or mismatched run exits `1`.

```text
$ rhai doctor --context demo-olm-rollback --run mig-demo-03
Target           demo-olm-rollback · mig-demo-03
Fault            TARGET_APPLY_FAILED · target chart apply failed
Checkpoint       adopted
Recovery         source management can be restored
Next             rhai rollback --context demo-olm-rollback --run mig-demo-03
```

`doctor` reports the evidence it found, marks permission-limited checks as unverified, and prints the next recovery command when it can determine one. A blocker names the affected resource, issue, and next action. See the [diagnosis example](cli-walkthrough.md#diagnose-a-fault-with-rhai-doctor).

A detected fault exits `1`. See [exit codes](#output-and-exit-status) and [support bundle collection](#rhai-support-bundle).

<a id="install-a-product"></a>

### rhai install

Install a product on a selected cluster. In a terminal, cluster changes begin after you confirm the reviewed direct install. Both preview modes exit before installation.

**Usage**

```text
rhai install [--context NAME] [--product ID] [--version VERSION] [--release FILE]
  [--enable CAPABILITY]... [--config FILE] [--save-config FILE]
  [--deployer direct|argocd] [--registry HOST] [--dry-run | --output FILE]
```

See the [fresh install walkthrough](cli-walkthrough.md#fresh-direct-install) and [shared options](#options-and-input-resolution).

```text
$ rhai install --product openshift-ai --context demo-direct --version 0.1.0-demo.1 --enable model-serving --dry-run
Target           OpenShift AI · demo-direct (api.demo-direct.invalid) · 0.1.0-demo.1
Changes          install core, KServe, and pinned cert-manager · reuse shared gateway
Blockers         none
Plan digest      sha256:2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b
Next             Run the install again without --dry-run to review and confirm.
```

**Guided install**

- Choose the product, kubeconfig context, and capabilities. OpenShift AI starts with the minimal core.
- Show each context's name and API server. Enter accepts the current context when available; otherwise require an explicit choice. If none are configured, explain how to configure kubeconfig and stop.
- Apply the chosen context to the invocation and saved plan. Show the context, API server, and canonical plan digest in the preview. Record confirmation of the digest before execution. Cancellation leaves the cluster untouched.

**Capability validation**

- The selected parent release and promoted variant declare the catalog used for picker choices, `--enable`, and saved configurations, including disconnected sources.
- The catalog contains installer-managed capabilities at Technology Preview or later. Developer Preview capabilities are excluded, even when similarly named.
- Revalidate the selection against the upgrade target. If a capability is unavailable, identify it and the target release and variant, block writes, and offer a revised selection or compatible release.

| Install option | Behavior |
| --- | --- |
| `--product ID` | Skip the product picker. The proposed OpenShift AI identifier is `openshift-ai`. |
| `--enable CAPABILITY` | Select an optional capability. Repeat the flag for multiple capabilities. An explicit capability list skips the capability picker. |
| `--config FILE` | Read the product, capabilities, named image overrides, and hardware profile inputs from YAML. If product or capabilities appear both in flags and in the file, the selections must agree. Unknown products, capabilities, or override names block execution. |
| `--save-config FILE` | Export the selection for reuse, including secret references. Omit secret values. |
| `--deployer direct\|argocd` | Use direct installation by default or choose Argo CD to generate GitOps configuration. |

**Automation and results**

- Non-interactive planning, including JSON output, requires `--context NAME`, the product, and a pinned release. Omitted capabilities and an explicit empty list both select the minimal core. For example, `rhai install --context demo-direct --product openshift-ai --version 0.1.0-demo.1 --output core.json` saves a core-only plan.
- A completed install reports installed and reused dependencies, platform readiness, and workload verification. If the workload is unverified, check the selected capability as a regular user.

For a blocked preview, see [correct and retry](cli-automation-and-recovery.md#when-a-preview-is-blocked). For scripts, see [release and preview options](#options-and-input-resolution).

### rhai upgrade

Upgrade a Helm release or update its configuration. Guided execution requires confirmation. The preview below only writes the local plan. [Helm-to-Helm walkthrough](cli-walkthrough.md#helm-to-helm-upgrade)

**Usage**

```text
rhai upgrade [--context NAME] [--installation ID] [--version VERSION] [--release FILE]
  [--channel CHANNEL] [--advisory ID] [--registry HOST] [--config FILE]
  [--dry-run | --output FILE]
```

[Release selection and shared options](#options-and-input-resolution)

```text
$ rhai upgrade --context demo-direct --version 0.1.0-demo.2 --output upgrade.json
Target           demo-direct · serving-a · 0.1.0-demo.1 → 0.1.0-demo.2
Reason           Technology Preview component refresh
Direct change    KServe
Transitive       none
Retained         MLflow 2.15.0 (qualified) · platform core · shared gateway · all other selected components
Recovery         in_place · source artifacts retained until explicit commit
Boundary         after target verification and administrator commit
Blockers         none
Plan digest      sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Saved            upgrade.json
Review           cat upgrade.json
After review     rhai apply upgrade.json --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
```

| Invocation | Target selection and result |
| --- | --- |
| `rhai upgrade` | In a terminal, choose a supported target release for the installation. If none is available, show the installed version and explain why. |
| `rhai upgrade --config FILE` | Change settings on the installed release. Add a target version or release record to upgrade and change settings together. |
| `rhai upgrade --version VERSION` | Preview the change to the selected release and confirm to execute. Keep installed capabilities unless the administrator changes them. |
| `rhai upgrade --channel early-access` | Choose a qualified, installer-managed product release from that channel. This channel may contain Technology Preview components but never Developer Preview software. The target remains an immutable product release, not an arbitrary component build. |
| `rhai upgrade --advisory ID` | Resolve the newest qualified z-stream release for the current installation that remediates the named security advisory. Show the advisory and affected components before confirmation. |

**Selection and preview**

- Show the installed and target releases as `current → target` in every preview, including a same-release configuration update. Follow the current owner and direct GitOps-managed changes to the owning application.
- When several installations match, interactive use offers a choice; use `--installation ID` from status to select one. Non-interactive planning requires an explicit context and an unambiguous installation.
- Specify the target release for a version change or migration.

**Multi-hop targets**

When the requested target requires intermediate releases, show the full supported path, required stops, and each hop's recovery class and boundary. The preview and saved plan describe execution of the first hop only; approval authorizes that hop. After it commits and its next-upgrade prerequisites pass, resolve and review a new plan for the next hop. If no supported path is available, explain the blocker before writes. See [transition paths](cli-automation-and-recovery.md#supported-transition-paths).

For example, the versions and migration below are illustrative; they do not assert a supported OpenShift AI upgrade path.

```text
$ rhai upgrade --context demo-direct --version 3.8.0 --dry-run
Requested target  3.8.0
Path              3.6.0 → 3.7.0 → 3.8.0
This plan         3.6.0 → 3.7.0 · in_place
Next hop          3.7.0 → 3.8.0 · restore · review after 3.7.0 commits
Prerequisite      finish the 3.7.0 background migration before the next hop
Next              Run the upgrade without --dry-run to review the first hop.
```

**Incremental changes and results**

- For an incremental release, show its unique product version, normalized variant, channel, reason or advisory, and three disjoint sets: directly changed components, transitively required changes, and retained components.
- Compute the smallest qualified closure from the signed parent and promoted child. A retained component receives no apply, restart, migration, or Helm revision unless a required action is classified and explained as transitive. Arbitrary component versions outside a qualified product release are unavailable.
- After execution, report the run ID, checkpoint, committed release, recovery class, readiness, workload check, and next recovery command.

For same-release configuration updates, see [image override rules](#image-overrides-and-hardware-profiles) and the [worked configuration example](cli-walkthrough.md#devops-example-with-custom-component-images). For drift after review, see the [stale plan example](cli-automation-and-recovery.md#stale-plan-example).

The [component compatibility envelope](cli-automation-and-recovery.md#component-compatibility-envelope) and [upgrade recovery contract](cli-automation-and-recovery.md#upgrade-recovery-contract) define supported versions and recovery.

### rhai migrate

Discover the OLM source, resolve a supported target, and identify settings that need mapping.

**Usage**

```text
rhai migrate [--context NAME] [--installation ID] [--version VERSION] [--release FILE]
  [--from-olm FILE] [--registry HOST] [--config FILE] [--dry-run | --output FILE]
```

[Release selection and shared options](#options-and-input-resolution)

**Target selection**

- When several installations match, choose one in the picker or supply its ID.
- When supplied together, `--version` and `--release` must identify the same release.

**Terminal.** Confirm the plan to start one ownership handoff covering the complete target manager map. Component progress is journaled inside that run. A hybrid target may transfer some components while retaining the RHOAI operator for the rest. Verification stops for one installation-level commit or rollback decision.

```text
$ rhai migrate --context demo-olm --version 0.1.0-demo.2
Target           demo-olm · pinned OLM source → 0.1.0-demo.2
Changes          hand off the selected installation to approved target managers
Blockers         none
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Review           [ Back ]    Start handoff on demo-olm

After confirmation
Run              mig-demo-01 · verified
Commit           rhai commit --context demo-olm --run mig-demo-01
Rollback         rhai rollback --context demo-olm --run mig-demo-01
```

**CI.** Preview with an explicit context, an unambiguous installation, and a resolved target. Apply the resulting saved plan to start the handoff. [Saved migration plan example](cli-walkthrough.md#migration-from-a-saved-plan)

If the target requires further hops after the OLM handoff, show the complete supported path and review only the handoff in this plan. Once it commits and its prerequisites pass, use `rhai upgrade` to plan the next hop.

For checkpoints and recovery conditions, see the [migration contract](cli-automation-and-recovery.md#migration-checkpoints).

#### Migration result for CI

This excerpt shows the recovery fields after a partial chart apply. Copy the command for the run you inspected. [Recovery walkthrough](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit)

```text
$ rhai status --context demo-olm-rollback --run mig-demo-03
Run              mig-demo-03 · failed
Checkpoint       adopted
Reason           TARGET_APPLY_FAILED
Rollback         rhai migrate rollback --context demo-olm-rollback --run mig-demo-03
```

`resume` checks the saved plan digest, durable journal, and live ownership before continuing. With no run ID in an interactive terminal, it uses the current or explicitly selected context. If exactly one run can resume, show its target, run ID, and next action and ask for confirmation. If several match, list their IDs and require a choice via `--run`. Non-interactive resume requires `--context` and `--run`. Commit and rollback always require a run ID and require `--context` in non-interactive use. Status prints commands with both values filled in. Each mutation command reacquires the plan's required Leases in deterministic order, records fresh fencing epochs, and uses operation-record `resourceVersion` compare-and-swap before continuing.

At a verified checkpoint, `resume` rechecks live state and evaluates fresh probe evidence for the same run without repeating cutover or committing. If evidence is missing, stale, or failing, report the blocker and the available next actions. A failed run retains the last successful checkpoint and reports rollback availability separately. Before commit, rollback restores the pinned source manager in place, proves source reconciliation, verifies resource preservation without restoring application data, and repeats the workload check.

`commit` requires a verified run and fresh, passing aggregate probe evidence for the same run. Probe results record each workload identity, timestamps, observed outcomes, and measurements used to evaluate the plan’s thresholds. For an inference endpoint these include the endpoint identity, request and error counts, and latency. Commit checks every required result, rechecks ownership and health across the selected installation, then records the single commit point before retiring only the source resources for transferred components. For a hybrid target, the RHOAI operator and its OLM resources remain for components still assigned to it. Cluster OLM and unrelated operators are always retained. A supported direct migration keeps installation-level in-place rollback available until that commit succeeds. Following the commit point, a repeated commit can retry only unfinished source cleanup. Keep independent probes running through commit or completed rollback and record the final observation windows.

See [migrate from OLM and commit](cli-walkthrough.md#migrate-from-olm-and-commit) for the guided handoff or [migration from a saved plan](cli-walkthrough.md#migration-from-a-saved-plan) for the CI sequence.

### Migration result for CI

For `rhai apply migration.json --approved-digest "$APPROVED_PLAN_DIGEST" --format json`, an example stdout result after successful verification is:

```json
{
  "schemaVersion": 1,
  "context": "demo-olm",
  "product": "openshift-ai",
  "installationId": "serving-a",
  "runId": "mig-demo-01",
  "planDigest": "sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1",
  "checkpoint": "verified",
  "commitEligible": true,
  "rollbackAvailable": true
}
```

Exit `0` here means verification passed. The operator still decides whether to commit or roll back. Commit rechecks the evidence at execution time.

<a id="work-with-a-saved-plan"></a>

### rhai apply and rhai render

`rhai apply` executes a direct plan against the cluster. `rhai render` writes GitOps configuration locally for review and a later Argo CD sync.

For `apply`, `--context` selects the connection; otherwise it uses the current kubeconfig context. The planning context recorded in the plan is a display hint. A different context name is allowed when it reaches the same recorded OpenShift cluster ID. Apply reports the selected context and cluster ID and verifies the ID before cluster writes, including Lease acquisition. See [plan execution](cli-automation-and-recovery.md#execute-an-approved-plan).

Inspect the saved JSON with `cat`, `jq`, or an editor. Interactive execution displays the verified digest for confirmation. Non-interactive or JSON execution requires `--approved-digest DIGEST` or a configured signed policy or CI attestation bound to the same digest. See the [saved-plan execution contract](cli-automation-and-recovery.md#contents-and-execution) for validation and recovery rules.

| Usage | Behavior |
| --- | --- |
| `rhai apply PLAN [--context NAME] [--approved-digest DIGEST]` | Verify approval, recheck live state, and execute the recorded direct operation. |
| `rhai render PLAN [--approved-digest DIGEST] --output DIR` | Verify approval and write a GitOps plan’s pinned stages for review in Git. |

The example applies a plan created with `demo-direct` using another context for the same cluster:

```text
$ rhai apply upgrade.json --context ci-direct --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Context          ci-direct
Cluster ID       11111111-2222-4333-8444-555555555555 · matches plan
Release          serving · 0.1.0-demo.2 · revision 2
Platform         ready
Workload         independent inference check passed
```

```text
$ rhai render gitops-plan.json --approved-digest sha256:b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711 --output ./gitops/
Output           ./gitops/
Next             Review the configuration in Git, then sync through Argo CD.
```

See the [GitOps execution contract](cli-automation-and-recovery.md#gitops-execution) for stage progression and recovery.

<a id="recover-a-run"></a>

### rhai resume, rhai commit, and rhai rollback

**Usage**

```text
rhai resume [--context NAME] [--run ID]
rhai commit [--context NAME] --run ID
rhai rollback [--context NAME] --run ID
```

```text
$ rhai rollback --context demo-olm-rollback --run mig-demo-03
Source           pinned Operator active and verified managing the fixture
Checkpoint       rolled_back
```

The run journal identifies the operation. The CLI checks the recorded plan, checkpoint, recovery class, owner, and live state before presenting or executing an action. It verifies that the selected cluster ID matches the run's recorded ID before recovery writes. An unknown run or ineligible action exits nonzero with the next available action. For GitOps-owned runs, direct the administrator to the owning application and the reviewed Git stage change. The [upgrade recovery contract](cli-automation-and-recovery.md#upgrade-recovery-contract) and [migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints) define the actions available for each operation.

`resume` checks the saved plan digest, durable journal, and live ownership before continuing. With no run ID in an interactive terminal, it uses the current or explicitly selected context. If exactly one run can resume, show its target, run ID, and next action and ask for confirmation. If several match, list their IDs and require a choice via `--run`. Non-interactive resume requires `--context` and `--run`. Commit and rollback always require a run ID and require `--context` in non-interactive use. Status prints commands with both values filled in. See the [recovery execution rules](cli-automation-and-recovery.md#retry-or-resume).

A plan is a versioned `rhai` artifact. It records the operation and deployer, selected product and installation, kubeconfig context and cluster identity, source and target product versions, normalized variants, release channel and reason, advisory identifiers, parent-release, variant-manifest, and promotion-record digests, resolved component versions, digests, and qualification status, directly changed, transitively changed, and retained component sets, normalized inputs, current owner and relevant state, required installation and shared-dependency lock scopes, proposed resource actions, verification criteria, `recoveryClass`, `rollbackBoundary`, retained source artifacts, backup or forward-recovery requirements, and canonical `planDigest`. Include dependency installs, compatible dependencies to reuse, and customer inputs. For migration, also record the complete installation handoff, resources to preserve, component journal steps, checkpoints, and rollback prerequisites.

Automation executes the original saved plan artifact with an independent approval binding. Plans with blocked checks are ineligible for execution. An incompatible dependency diagnostic includes observed and supported versions, the owner when known, and the resolution. Missing permissions or customer inputs identify the affected check and the action required.

Show the effective selection and a summary of planned resource changes. Identify affected resources by kind, namespace when applicable, and name. For updates, show the relevant before and after values with secrets redacted. Mark a plan with no changes explicitly so operators and CI can distinguish it from a blocked plan.

The approved digest authorizes the exact saved actions. The plan determines the operation, product, release, configuration, deployer, and required mutation scopes. `apply` accepts runtime controls such as `--timeout` and `--format`. Before changes, verify the approval binding; acquire every installation and shared-dependency Lease in deterministic name order; record each fencing epoch; and recheck context resolution, cluster identity, current owner, permissions, artifacts, and relevant state. Release all acquired Leases if any scope is unavailable. Block a tampered or stale plan before workload or ownership writes and print the exact recovery or replan action. When Argo CD owns resources targeted by a direct plan, report `DEPLOYER_CONFLICT` and identify the owning application.

If a conflicting operation holds a Lease, report `OPERATION_IN_PROGRESS` without starting another write. Identify the scope, active operation, holder, run ID, and expiry when available, and tell the administrator which `rhai status` command to run. Holders renew Leases while a stage runs. Lease-renewal failure, a changed fencing epoch, or a conflicting operation-record `resourceVersion` stops the core before its next Kubernetes mutation. A replacement process may take an expired Lease only after reconciling live state with the last durable journal step.

An interrupted or partial apply reports completed and pending actions. Reapplying an install or upgrade plan rechecks recorded progress against live state and retries unfinished actions if the plan still applies. If unrelated drift invalidates the remaining work, require a new plan. When migration execution creates or finds a run, include its run ID in the result (`runId` in JSON). Once a migration run exists for the plan, reapplying the plan reports the existing run and its next action. Use `migrate resume` to continue it. A repeated successful apply reports completion without changing the cluster.

See [review and apply from CI](cli-walkthrough.md#review-and-apply-from-ci) for an end-to-end example.

For GitOps, select `--deployer argocd` while planning, inspect the plan, approve its digest, and pass both to `rhai render`. The plan selects the render format. `apply` accepts direct plans, and `render` accepts GitOps plans. The output contains immutable stage bundles plus the desired run ID, plan digest, and current stage. A digest-pinned stage Job acquires the required Leases, publishes the durable stage result, advances the operation record, and exits. Advancing, committing, or rolling back is a reviewed Git change to the desired stage after the previous result passes. Stage-scoped RBAC is removed as the stage advances. Argo CD must not prune or overwrite Lease, fencing-epoch, or observed operation-record fields. For a disconnected operation, use pinned parent, variant, and promotion artifacts with the prepared registry. Preflight checks dependency and Job artifacts by digest, including source and rollback artifacts for migration.

## rhai images

**Usage** `rhai images --release FILE [--from-olm FILE] --config FILE --registry HOST --output FILE`. Generate an inventory of pinned charts, images, dependencies, and jobs for the selected capabilities. Use it to prepare the mirror before disconnected preflight. [Mirror preparation walkthrough](cli-walkthrough.md#disconnected-mirror-preparation-and-verification)

```bash
rhai images --release release.yaml --config serving.yaml \
  --registry mirror.demo.invalid --output mirror-images.json
```

```text
Inventory        mirror-images.json
Registry         mirror.demo.invalid
```

For disconnected migration, pass a local source inventory with `--from-olm FILE`. It identifies the exact OLM source build and the pinned artifacts required to restore it. Generate the combined inventory offline from the two local records and selected configuration. Label each entry as target, rollback, or both. Inventory generation requires no cluster or registry connection.

For a multi-hop path, prepare the mirror for each hop, including its required migration, source, and recovery artifacts. Generate inventories from the pinned release records and verify each hop's artifacts before executing it.

Use `rhai migrate --dry-run --from-olm FILE --release FILE --registry HOST` against the target context to check the prepared mirror. Require the source inventory for disconnected migration and match it to the discovered OLM build. Use the same artifact resolution as `rhai images`. A missing artifact or digest mismatch blocks cutover. Name the artifact, its purpose, expected digest, observed digest (or `missing`), and how to repair the mirror.

<a id="support-bundles"></a>

### rhai support-bundle

**Usage** `rhai support-bundle collect [--context NAME] [--run ID]` with either `--preview` or `--output FILE`. Preview the proposed contents and redactions or write the redacted archive. Use `rhai support-bundle analyze FILE` to inspect it locally.

Collection is limited to the base installation, its installer-managed components and dependencies, and the selected run. It does not discover, identify, or intentionally collect Developer Preview resources or namespaces.

```text
$ rhai support-bundle collect --context demo-olm --run mig-demo-01 --preview
Contents         plan, release IDs, checkpoints, events, probe summary
Redaction        credentials and workload data omitted

$ rhai support-bundle collect --context demo-olm --run mig-demo-01 --output run.tar.gz
Archive          run.tar.gz

$ rhai support-bundle analyze run.tar.gz
Checkpoint       verified
Finding          run was awaiting commit or rollback when the bundle was collected
```

### rhai version

**Usage** `rhai version`

```text
$ rhai version
CLI build        0.1.0-demo.2
Artifact versions  plan v1
```

The version output identifies the CLI build and supported artifact versions. Use it to check the binary supplied to an administrator or CI runner.

## Shared rules

[Options](#options-and-input-resolution) · [Configuration](#image-overrides-and-hardware-profiles) · [Automation and recovery](#automation-and-recovery) · [Output and exit status](#output-and-exit-status)

### Options and input resolution

<a id="select-a-release-and-preview-changes"></a>
<a id="shared-options"></a>

Shared options apply where relevant to each command. `--version` and `--release` apply to install, upgrade, and migrate. `--channel` and `--advisory` filter upgrade discovery.

| Group | Option | Behavior |
| --- | --- | --- |
| Global | `--context NAME` | Select a kubeconfig context. For guided install, supplying this flag skips the context picker. Other guided operations, cluster reads, and saved-plan apply default to the current context. CI planning and non-interactive recovery require an explicit context. Saved plans record the planning context as a display hint and verify the cluster ID at execution. |
| Global | `--format text\|json` | Choose the result format on reporting commands. Text is the default. JSON suppresses prompts. |
| Global | `--timeout DURATION` | Override a cluster operation’s deadline using a Go duration such as `5m`. |
| Global | `--help` | Show command-specific usage, flags, examples, and when writes begin. Works offline. |
| Release selection | `--version VERSION` | Select a release of the chosen product. A guided connected install starts with its default release. |
| Release selection | `--release FILE` | Use a pinned release bundle or descriptor that resolves an immutable parent, promoted variant, and promotion record from a prepared source. If a version is also supplied, both must identify the same parent release. |
| Release selection | `--channel CHANNEL` | For upgrade discovery, limit targets to a release-defined channel such as `stable` or `early-access`. An `early-access` release is still installer-managed and may include Technology Preview components; Developer Preview software is excluded. Non-interactive execution still resolves one immutable product version and release record. |
| Release selection | `--advisory ID` | For upgrade discovery, require a qualified z-stream release that remediates the advisory for the current installation. If combined with another target selector, all selectors must resolve to the same release. |
| Release selection | `--registry HOST` | Resolve artifacts from a prepared registry for disconnected use. Connected installation is the default. |
| Preview and approval | `--dry-run` | Preview in text or JSON without saving a plan or applying changes. |
| Preview and approval | `--output FILE` | Preview and save a plan for review or CI. Mutually exclusive with `--dry-run`. |
| Preview and approval | `--approved-digest DIGEST` | Bind a non-interactive `apply` or `render` to the exact reviewed plan. It must match the recomputed canonical digest. Interactive execution may confirm the displayed digest instead. |

#### Image overrides and hardware profiles

Explicit defaults do not create a universal override API. The component contract and selected parent release define the named configuration points that may be changed, their value constraints, and settings that remain immutable for security, ownership, or lifecycle reasons. Unknown names, arbitrary Helm values, protected settings, and out-of-policy values block planning before writes.

For a declared image override, omitted keys retain their current values. An explicit `null` restores the pinned variant digest. On upgrade, carry forward an override only when the target contract still declares it and the exact artifact remains qualified; otherwise block it for review. Reject invalid or unqualified digests. The plan shows the effective and previous digests. Direct cluster changes outside the declared surface are reported as drift and are never silently converted into supported configuration.

Plan hardware profile imports by name, keep identical profiles in place, preview changes to same-name profiles, and wait for the profile API and namespace before import. A failed profile import after the platform becomes ready reports the failed profile separately and provides the retry or replan command. During migration, map supported OLM CSV overrides by name, report which qualified digests carry forward, and preserve existing profiles by default. Block unresolved overrides until the administrator supplies a supported mapping or explicitly selects the release default.

#### Developer Preview boundary

Developer Preview (Experimental) software is delivered outside `rhai`. It is excluded from the capability picker, signed release and installation records, resolved component graph, support verdict, status, doctor, upgrade plans, image inventory, and support bundles. Its presence does not by itself make the managed base installation unsupported. Its delivery mechanism and documentation own installation, removal, and diagnostics.

When a capability reaches Technology Preview and becomes installer-managed, its product release defines the supported entry path. The path may require removing the Developer Preview installation, installing into a new namespace, or an explicitly qualified migration. `rhai` must not infer or silently adopt the existing instance. A name, namespace, API, or ownership conflict may block the plan. The diagnostic identifies the conflicting resource and corrective action without claiming that `rhai` manages or has classified the Developer Preview software.

### Automation and recovery

- <a id="choose-how-to-run-an-operation"></a>[Preview modes](cli-automation-and-recovery.md#choose-how-to-run-an-operation) · <a id="when-a-preview-is-blocked"></a>[Blocked previews](cli-automation-and-recovery.md#when-a-preview-is-blocked)
- <a id="saved-plans-and-ci-workflow"></a>[Saved plans and CI](cli-automation-and-recovery.md#saved-plans-and-ci-workflow) · <a id="contents-and-execution"></a>[Execution](cli-automation-and-recovery.md#contents-and-execution) · <a id="writing-a-plan-for-ci"></a>[CI example](cli-automation-and-recovery.md#writing-a-plan-for-ci) · <a id="stale-plan-example"></a>[Stale plans](cli-automation-and-recovery.md#stale-plan-example)
- <a id="compatibility-and-recovery-contracts"></a>[Compatibility and recovery](cli-automation-and-recovery.md#compatibility-and-recovery-contracts) · <a id="component-compatibility-envelope"></a>[Component compatibility](cli-automation-and-recovery.md#component-compatibility-envelope) · <a id="upgrade-recovery-contract"></a>[Upgrade recovery](cli-automation-and-recovery.md#upgrade-recovery-contract) · <a id="migration-checkpoints"></a>[Migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints)
- <a id="implementation-and-distribution"></a><a id="go-implementation-and-documentation"></a>[Implementation and documentation](cli-automation-and-recovery.md#go-implementation-and-documentation) · <a id="build-and-distribution"></a>[Distribution rationale](../architecture/cli-implementation-language-decision.md#performance-and-binary-distribution)

### Output and exit status

Human-readable plans use **Target**, **Changes**, **Recovery**, **Boundary**, **Blockers**, **Plan digest**, and **Next** when those fields apply. Incremental upgrades also use **Reason**, **Direct change**, **Transitive**, and **Retained**, with each retained component's resolved version and qualification status available in details. Display the full digest at every approval boundary, even when other views abbreviate it. The result shows platform readiness separately from workload verification. Successful installation can therefore report a ready platform while a regular user still needs to verify the selected workload.

`--format json` writes a single result object to stdout when a result can be produced. Progress and diagnostic text go to stderr. JSON and redirected output use plain text for progress, without spinners, paging, or terminal escape sequences. Invalid command syntax or an early startup failure can exit with only a stderr message. Start with `schemaVersion: 1`. Additive optional fields can be introduced within a version. Consumers should tolerate additional fields and reject unsupported versions. Use structured `reason` and `nextAction` values for automation. `nextCommand` is for operator review.

| Exit | Meaning |
| --- | --- |
| `0` | Command succeeded. A successful `status` read can report a failed run. A successful preview with zero changes also exits zero. |
| `1` | Operation blocked, failed, timed out, or could not complete discovery. `doctor` uses this code when it detects a fault. |
| `2` | Invalid command usage, flag, or combination of arguments. |

See the [failed migration example](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit) for a status result in JSON.

Reason codes describe the reported condition.

| Reason code | Trigger | Required action |
| --- | --- | --- |
| `PLAN_APPROVAL_REQUIRED` | Non-interactive execution has no acceptable approval binding. | Obtain approval for the reviewed plan digest. |
| `PLAN_DIGEST_MISMATCH` | The supplied approval or saved envelope does not match the recomputed digest. | Use the reviewed plan and matching approval. Review and approve a new plan if it changed. |
| `CLUSTER_ID_MISMATCH` | The selected cluster ID differs from the ID recorded in the plan or run. | Select a context for the recorded cluster, or create and approve a new plan for the intended cluster. |
| `PLAN_STALE` | Live state invalidates the reviewed plan. | Create and review a new plan. |
| `OPERATION_IN_PROGRESS` | Another holder owns a required Lease. | Inspect `rhai status` for the holder and next action. |
| `LEASE_LOST` | Lease renewal, fencing, or journal compare-and-swap fails. | Inspect the run and follow its reported recovery action. |
| `DEPLOYER_CONFLICT` | Resource ownership conflicts with the proposed deployer. | Follow the owning application's workflow. |
| `TARGET_APPLY_FAILED` | Applying the target release failed during migration. | Inspect the run and follow its reported recovery action. |
| `STAGE_BLOCKED` | A required stage has not passed or cannot be verified, blocking an operation or the next upgrade. | Inspect the stage; wait if it is running or follow its reported recovery action. |
| `TRANSITION_PATH_UNAVAILABLE` | No qualified path or required transition metadata is available for the requested target. | Choose a supported target or provide the required release metadata, then replan. |

A blocked operation exits `1`. A successful `status` read can report `STAGE_BLOCKED` and still exit `0`.

## References

- Terraform’s plan, inspect, and apply workflow informed the saved-plan commands. [Terraform plan](https://developer.hashicorp.com/terraform/cli/commands/plan) · [Terraform show](https://developer.hashicorp.com/terraform/cli/commands/show) · [Terraform apply](https://developer.hashicorp.com/terraform/cli/commands/apply)
- Terraform’s versioned JSON representation informed the machine-readable output contract. [Terraform JSON output format](https://developer.hashicorp.com/terraform/internals/json-format)
- Cobra documents how to generate a Markdown reference from a Go command tree. [Cobra Markdown generation](https://github.com/spf13/cobra/blob/main/site/content/docgen/md.md)
- GitHub CLI shows parent commands and subcommands in its manual. Kubernetes pairs a syntax synopsis with an operation index. [GitHub CLI manual](https://cli.github.com/manual/gh) · [kubectl reference](https://kubernetes.io/docs/reference/kubectl/)
- GitHub CLI documents terminal and machine-readable output controls. [GitHub CLI environment](https://cli.github.com/manual/gh_help_environment) · [GitHub CLI formatting](https://cli.github.com/manual/gh_help_formatting)
- Docker Compose shows the resolved configuration, and `kubectl diff` shows changes against live state. [Docker Compose config](https://docs.docker.com/reference/cli/docker/compose/config/) · [kubectl diff](https://kubernetes.io/docs/reference/generated/kubectl/kubectl-commands#diff)
- Helm reports release identity and progress. Terraform stops competing writes when state locking fails. [Helm status](https://helm.sh/docs/helm/helm_status/) · [Terraform state locking](https://developer.hashicorp.com/terraform/language/state/locking)
- Red Hat and Open Data Hub document migration readiness, component health checks, and dependency resolution. [Red Hat pre-upgrade checks](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/upgrading_openshift_ai_self-managed/pre-upgrade-checks-for-openshift-ai_upgrade) · [ODH CLI lint design](https://github.com/opendatahub-io/odh-cli/blob/main/docs/lint/architecture.md) · [Red Hat component migration actions](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/assess_and_plan_for_migration_from_openshift_ai_2.25.10_and_later_to_3.5/migration-deploy-a-pod_rhoai-migration) · [Red Hat Helm and GitOps guide](https://developers.redhat.com/articles/2026/08/26/automating-red-hat-openshift-ai-installations-with-helm-and-gitops#how_dependency_resolution_works)
- OpenShift reports upgrade progress separately from initiation. Cilium documents bounded readiness waits and separate diagnostic collection. [OpenShift update documentation](https://docs.redhat.com/en/documentation/openshift_container_platform/4.19/html-multi/updating_clusters/performing-a-cluster-update) · [Cilium installation](https://docs.cilium.io/en/stable/gettingstarted/k8s-install-default/) · [Cilium troubleshooting](https://docs.cilium.io/en/stable/operations/troubleshooting/)
- Release distribution references include GitHub release assets and Red Hat’s versioned `oc` downloads. [GitHub release access](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases) · [Publishing release assets](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository) · [OpenShift CLI installation](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/cli_tools/openshift-cli-oc) · [Versioned client archive](https://docs.redhat.com/en/documentation/openshift_container_platform/4.17/html/deploying_installer-provisioned_clusters_on_bare_metal/ipi-install-installation-workflow)
- GitHub CLI documents command exit behavior. [GitHub CLI exit codes](https://cli.github.com/manual/gh_help_exit-codes)
