---
title: OpenShift AI CLI Interface
status: draft
date: 2026-12-08
role: proposed user-visible interface contract
---

# OpenShift AI CLI interface

Use this specification to implement or integrate with `rhai`. It defines the Go CLI’s command syntax, inputs, state changes, and output guarantees. The CLI is a thin Cobra adapter over the [shared installer core](../architecture/installer-architecture.md); the TUI invokes the same typed requests, plans, events, and executors. For end-to-end rehearsals, use the [CLI walkthrough](cli-walkthrough.md).

## How to review this document

Use the [shared glossary](../glossary.md) for project terminology. Start with the command overview and execution contract, then review the status, install, upgrade, and migration commands as one lifecycle. The saved-plan sections define the automation and integrity contract. Image inventory, support bundles, shared options, output schemas, and implementation guidance follow. The linked walkthrough is illustrative and does not override this proposed interface contract.

## Command overview

If you are unsure what is installed or who manages it, run `rhai status`. To install a product for the first time on this cluster, run `rhai install`. The commands below illustrate the proposed interface. Linked task names open the full reference.

| Task | Example command | What happens |
| --- | --- | --- |
| [Inspect the cluster](#rhai-status) | `rhai status` | Shows installations, who manages them, workload verification, and the next available action. Read-only. |
| [Diagnose a fault](#rhai-doctor) | `rhai doctor` | Runs read-only checks and identifies the affected resource and next recovery step when known. |
| [Open the terminal UI](cli-tui.md) | `rhai tui` | Opens the keyboard-driven interface for installation, upgrade, migration, recovery, status, mirroring preparation, and support. |
| [Install a product](#install-a-product) | `rhai install` | Choose a product, cluster, and capabilities. Review dependencies and confirm before installation. |
| [Upgrade an installation](#rhai-upgrade) | `rhai upgrade --version 0.1.0-demo.2` | Reviews the version-pair recovery contract and release changes, then asks for confirmation. An in-place upgrade stops at verification for commit or rollback. |
| [Migrate from OLM](#rhai-migrate) | `rhai migrate --version 0.1.0-demo.2` | Reviews the ownership handoff. After confirmation, runs it and stops at verification for commit or rollback. |

**Preview and reuse a plan.** Add `--plan` to install, upgrade, or migrate for a preview without cluster writes.

| Task | Example command | What happens |
| --- | --- | --- |
| [Save a plan in a terminal](#choose-how-to-run-an-operation) | `rhai install --plan --output install.json` | Collects the installation choices and saves the resolved plan after preflight passes. |
| [Inspect it](#work-with-a-saved-plan) | `rhai show install.json` | Displays the recorded plan and changes locally. |
| [Apply it](#work-with-a-saved-plan) | `rhai apply install.json --approved-digest sha256:...` | Verifies approval of the exact plan digest, rechecks the cluster, and executes the direct plan. |
| [Render for Argo CD](#work-with-a-saved-plan) | `rhai render gitops-plan.json --approved-digest sha256:... --output ./gitops/` | Verifies approval and writes staged, pinned GitOps configuration. |

**Recover a migration.** Copy the context and run ID printed by `rhai status`. The examples below use one illustrative run.

| Task | Example command | What happens |
| --- | --- | --- |
| [Resume](#migration-checkpoints) | `rhai migrate resume --context demo-olm --run mig-demo-01` | Continues from the recorded checkpoint or refreshes verification evidence. |
| [Commit](#migration-checkpoints) | `rhai migrate commit --context demo-olm --run mig-demo-01` | Rechecks the verified installation-wide handoff, finalizes target ownership, and closes the rollback window. |
| [Roll back](#migration-checkpoints) | `rhai migrate rollback --context demo-olm --run mig-demo-01` | Restores OLM management while rollback is available and verifies the workload. |

**Recover an upgrade.** An upgrade with `in_place` recovery uses the same explicit decision without pretending that Helm history alone restores APIs or data.

| Task | Example command | What happens |
| --- | --- | --- |
| [Resume](#upgrade-recovery-contract) | `rhai upgrade resume --context demo-direct --run upg-demo-01` | Continues from the recorded upgrade checkpoint or refreshes verification evidence. |
| [Commit](#upgrade-recovery-contract) | `rhai upgrade commit --context demo-direct --run upg-demo-01` | Rechecks the verified target, records it as committed, and closes the in-place rollback window. |
| [Roll back](#upgrade-recovery-contract) | `rhai upgrade rollback --context demo-direct --run upg-demo-01` | Restores the pinned source release while the window is open and verifies the workload. |

**Prepare, troubleshoot, and automate.**

| Task | Example command | What happens |
| --- | --- | --- |
| [Find mirror inventory options](#rhai-images) | `rhai images --help` | Shows the inputs for generating a pinned mirror inventory. Add `--from-olm source.yaml` to include rollback artifacts for migration. |
| [Collect diagnostics](#support-bundles) | `rhai support-bundle collect --output run.tar.gz` | Writes a redacted archive. Use `--preview` to inspect its proposed contents first. |
| [Analyze a bundle](#support-bundles) | `rhai support-bundle analyze run.tar.gz` | Reads the saved diagnostic evidence locally. |
| [Check the CLI build](#rhai-version) | `rhai version` | Reports the CLI build and supported artifact versions. |
| [Read status in CI](#output-and-exit-status) | `rhai status --context demo-olm --format json` | Writes one versioned JSON result. Exit zero means discovery succeeded, even when the reported run failed. |

In the terminal transcripts below, lines beginning with `$` are commands. The following lines show example output.

## Choose how to run an operation

**Terminal.** Run `rhai install`, `rhai upgrade`, or `rhai migrate` to review a plan and confirm its canonical digest before execution. Add `--plan` to stop after review. A terminal preview can still prompt for choices. Add `--output FILE` to write the plan locally without changing the cluster. The confirmation applies only to the displayed digest; any executable change produces a different digest and requires another review.

For automation, use the [CI saved-plan example](#writing-a-plan-for-ci).

## rhai status

`status` is read-only and never prompts. Use it to discover installations, inspect a run, or read downloaded release evidence.

```text
rhai status [--context NAME] [--product ID] [--run ID] [--format text|json]
rhai status --evidence FILE [--format text|json]
```

| What to inspect | Example | Result |
| --- | --- | --- |
| Current cluster | `rhai status` | Installations, owners, readiness, workload verification, and available actions. |
| One upgrade or migration | `rhai status --context demo-direct --run upg-demo-01` | Source, target, committed release, recovery class and boundary, checkpoint, and eligible recovery commands. |
| Downloaded CI evidence | `rhai status --evidence zstream-evidence.json` | Component and architecture results from the file. Works offline. |

**For automation.** Exit `0` means the read succeeded, including when a run failed, several installations matched, or nothing is installed. Inspect the reported state and next action before proceeding. An incomplete discovery or unknown run exits `1`. Combining `--evidence` with cluster selectors exits `2`.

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

Cluster discovery uses the current kubeconfig context by default. Filter by product with `--product` or select an active or completed run with `--run`. A run outside the product filter fails lookup. For Helm installations, include the release name, namespace, revision, product version, normalized architecture and accelerator variant, parent-release digest, variant-manifest digest, promotion-record digest, channel, resolved component versions, and support verdict when known. For a run, include the last recorded activity and checkpoint. Select one matching active run automatically. When several match, list their IDs and installations.

For an upgrade or migration run, show the source, target, last committed release, resolved variants, component versions and digests, qualification status, recovery class and boundary, plan digest, checkpoint, and eligible actions together. While a run is active, also show its required lock scopes and the holder and expiry of any acquired Lease. The source stays the last committed release through verification and rollback. At commit, report the target release as committed even if source cleanup is pending. In status JSON, include `sourceRelease`, `targetRelease`, `committedRelease`, the source, target, and committed parent, variant, and promotion digests, `resolvedComponents` with each component's qualification status and manager, `recoveryClass`, `rollbackBoundary`, `planDigest`, and the full `targetInventoryDigest` from the reviewed plan so CI can match the run to the reviewed proposal and target inventory.

For multiple installations, show each ID with its product, namespace, version, and owner. Suggested installation commands include the context and installation ID. Recovery commands include the context and run ID.

| Discovered state | Next action |
| --- | --- |
| Product absent | Suggest `rhai install` after discovery confirms absence. |
| Discovery incomplete | Report what prevented discovery and how to retry. |
| Target managed | Suggest qualified upgrades in the installed channel, identify applicable security-advisory z-streams, optionally offer installer-managed Technology Preview releases, or identify the owning GitOps application. |
| Qualified hybrid | Report each component manager, keep the RHOAI operator for its assigned components, state that cluster OLM and unrelated operators are retained, and suggest the next qualified product transition. |
| Install incomplete | Identify unfinished work and give the retry or replan command. |
| Upgrade prepared, applied, interrupted, or verified | Show its recovery class and the eligible resume, commit, rollback, restore, or forward-recovery action. |
| OLM managed | Suggest a supported migration or report the blocker. |
| Migration in progress, interrupted, or verified | Show the checkpoint and the actions available in the [migration checkpoints](#migration-checkpoints). |

**Local evidence.** `rhai status --evidence FILE` reports component digests, rebuild and test results, and publication by architecture. A valid file exits `0` even if it records a failed or pending check. An unreadable or invalid file exits `1`. Cluster selectors are `--context`, `--product`, and `--run`.

```text
$ rhai status --evidence zstream-evidence.json
Publication      amd64 published · arm64 pending
```

### Developer Preview boundary

Developer Preview (Experimental) software is outside `rhai`. It does not appear in the capability picker, signed release record, installation record, resolved component graph, support verdict, `rhai status`, `rhai doctor`, upgrade plan, image inventory, or support bundle. `rhai status` remains unaware of it and continues to report the managed base installation. The unsupported status of Developer Preview software does not by itself make that base installation unsupported.

The Developer Preview delivery mechanism and documentation own installation, removal, and diagnostics. When a capability reaches Technology Preview and becomes installer-managed, its product release defines the supported entry path. That path may require removal of the Developer Preview installation, installation into a new namespace, or an explicitly qualified migration. `rhai` must not infer or silently adopt a Developer Preview instance. A generic name, namespace, API, or ownership conflict may still block a Technology Preview plan, but the diagnostic reports the conflicting resource and corrective action rather than claiming that `rhai` manages or has classified Developer Preview software.

## rhai doctor

**Usage** `rhai doctor [--context NAME] [--run ID]`. Run read-only diagnostic checks on a cluster or a specific run.

```text
$ rhai doctor --context demo-olm-rollback --run mig-demo-03
Target           demo-olm-rollback · mig-demo-03
Fault            TARGET_APPLY_FAILED · target chart apply failed
Checkpoint       adopted
Recovery         source management can be restored
Next             rhai migrate rollback --context demo-olm-rollback --run mig-demo-03
```

`doctor` reports the evidence it found, marks permission-limited checks as unverified, and prints the next recovery command when it can determine one. A blocker names the affected resource, issue, and next action. See the [diagnosis example](cli-walkthrough.md#diagnose-a-fault-with-rhai-doctor).

A detected fault exits `1`. See [exit codes](#output-and-exit-status) and [support bundle collection](#support-bundles).

## Install a product

Install a product on a selected cluster. In a terminal, cluster changes begin after you confirm the reviewed direct install. With `--plan`, execution ends at review.

**Usage** `rhai install [options] [--plan [--output FILE]]`. [Fresh install walkthrough](cli-walkthrough.md#fresh-direct-install)

```text
$ rhai install --product openshift-ai --context demo-direct --version 0.1.0-demo.1 --enable model-serving --plan
Target           OpenShift AI · demo-direct (api.demo-direct.invalid) · 0.1.0-demo.1
Changes          install core, KServe, and pinned cert-manager · reuse shared gateway
Blockers         none
Plan digest      sha256:2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b
Next             Run the install again without --plan to review and confirm.
```

Guided install asks for the product, the target kubeconfig context, and then the capabilities. For each available context, show its name and API server. Enter accepts the current context when it is available. If there is no current context, ask for an explicit choice. If none are configured, explain how to configure kubeconfig and stop. The selected context applies to this invocation and its saved plan. Show the context name, API server, and canonical plan digest again in the preview before confirmation. OpenShift AI starts with the minimal core. In a terminal, `--plan` still offers the pickers and exits after the preview. Guided execution records confirmation of the displayed digest. Cancelling leaves the cluster untouched.

The selected parent release and promoted variant declare the capability catalog. Use them for picker choices and for validating `--enable` and saved configurations, including with a disconnected release source. The catalog contains installer-managed capabilities at Technology Preview or later; Developer Preview capabilities are not accepted even if they use a similar name. Revalidate the effective selection against the target on upgrade. If a capability is unavailable, name it and the target release and variant, block writes, and offer to revise the selection or choose a compatible release.

| Install option | Behavior |
| --- | --- |
| `--product ID` | Skip the product picker. The proposed OpenShift AI identifier is `openshift-ai`. |
| `--enable CAPABILITY` | Select an optional capability. Repeat the flag for multiple capabilities. An explicit capability list skips the capability picker. |
| `--config FILE` | Read the product, capabilities, named image overrides, and hardware profile inputs from YAML. If product or capabilities appear both in flags and in the file, the selections must agree. Unknown products, capabilities, or override names block execution. |
| `--save-config FILE` | Export the selection for reuse, including secret references. Omit secret values. |
| `--deployer direct\|argocd` | Use direct installation by default or choose Argo CD to generate GitOps configuration. |

For non-interactive install planning (including JSON output), supply the context with `--context NAME`, the product, and a pinned release. Omitted capabilities and an explicit empty list both select the minimal core. For example, `rhai install --plan --context demo-direct --product openshift-ai --version 0.1.0-demo.1` previews a core-only installation.

A completed install reports installed and reused dependencies, platform readiness, and workload verification. If the workload is unverified, run the check for the selected capability as a regular user. For a blocked preview, see [correct and retry](#when-a-preview-is-blocked). For scripts, see [release and preview options](#select-a-release-and-preview-changes).

## rhai upgrade

Upgrade a Helm release or update its configuration. Guided execution requires confirmation. The preview below only writes the local plan. [Helm-to-Helm walkthrough](cli-walkthrough.md#helm-to-helm-upgrade)

**Usage** `rhai upgrade [--installation ID] [--version VERSION] [--release FILE] [--channel CHANNEL] [--advisory ID] [--config FILE] [--plan [--output FILE]]`.

```text
$ rhai upgrade --context demo-direct --version 0.1.0-demo.2 --plan --output upgrade.json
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
Review           rhai show upgrade.json
After review     rhai apply upgrade.json --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
```

| Invocation | Target selection and result |
| --- | --- |
| `rhai upgrade` | In a terminal, choose a supported target release for the installation. If none is available, show the installed version and explain why. |
| `rhai upgrade --config FILE` | Change settings on the installed release. Add a target version or release record to upgrade and change settings together. |
| `rhai upgrade --version VERSION` | Preview the change to the selected release and confirm to execute. Keep installed capabilities unless the administrator changes them. |
| `rhai upgrade --channel early-access` | Choose a qualified, installer-managed product release from that channel. This channel may contain Technology Preview components but never Developer Preview software. The target remains an immutable product release, not an arbitrary component build. |
| `rhai upgrade --advisory ID` | Resolve the newest qualified z-stream release for the current installation that remediates the named security advisory. Show the advisory and affected components before confirmation. |

Show the installed and target releases as `current → target` in every preview, including a same-release configuration update. Upgrade follows the current owner and directs GitOps-managed changes to the owning application. To select a target, use `--installation ID` from status when several installations match. Interactive use offers a choice. Non-interactive planning requires an explicit context and an unambiguous installation. Specify the target release for a version change or migration.

For an incremental release, show its unique product version, normalized variant, channel, release reason or advisory, and three disjoint sets: directly changed components, transitively required changes, and retained components. The planner computes the smallest qualified closure from the signed parent and promoted child. It must not apply, restart, migrate, or create a Helm revision for a retained component unless the plan classifies a contract-required action as transitive and explains it. There is intentionally no option to install an arbitrary component version outside a qualified product release.

### Component compatibility envelope

Each product release declares one default exact version and digest for every component plus an exact qualified set containing that default and any permitted alternatives. New installations use the default. During upgrade, an observed component already in the qualified set is retained unless a dependency, security minimum, denied version, or explicit configuration change requires another version.

Semantic-version ranges may express compatibility constraints, but they never admit an artifact that is absent from the exact qualified list. The CLI reports each resolved component version and one of `default`, `qualified`, or `unsupported`. A version outside the envelope blocks commit and provides a qualified target or corrective action; the installer does not silently downgrade it.

An individually qualified component is not sufficient when the complete combination violates a cross-component constraint or lacks required qualification evidence. In that case, report the conflicting versions and the tested combinations or corrective target; do not imply that all combinations in the per-component lists are supported.

If the customer independently upgraded an installer-managed component to an exact qualified artifact, `rhai upgrade` may produce no action for that component. This retention rule does not adopt Developer Preview software. The installation is recorded as the target product release only after the entire managed component graph, required security floors, health checks, and workload verification satisfy the target and the administrator commits the run. Expanding the qualified list requires a new immutable product version and release record.

After execution, report the run ID, checkpoint, committed release, recovery class, readiness, workload check, and next recovery command. For same-release configuration updates, see [image override rules](#image-overrides-and-hardware-profiles) and the [worked configuration example](cli-walkthrough.md#devops-example-with-custom-component-images). For drift after review, see the [stale plan example](#stale-plan-example).

### Upgrade recovery contract

Every supported source-to-target pair declares one recovery class in its release record and saved plan:

- `in_place`: the pinned source release can resume without restoring application data. The preferred compatibility window is the target and immediately previous release.
- `restore`: recovery requires a tested backup restore. The preview states the recovery point objective, recovery time objective, and data that may be lost.
- `forward_only`: rollback is unsafe after the displayed irreversible boundary. The preview states the tested forward-recovery action.

An `in_place` upgrade records `prepared`, `applied`, and `verified` while the source remains the last committed release. Source controllers and artifacts remain available, and irreversible cleanup is prohibited. At `verified`, the command stops and prints `rhai upgrade commit` and `rhai upgrade rollback` with the context and run ID. Commit rechecks fresh target and workload evidence, records the target as the committed release, and permits cleanup. Rollback stops target writers, resumes the pinned source release against compatible APIs and data, verifies the source control plane and workload, and records `rolled_back`.

`resume`, `commit`, and `rollback` follow the run-selection, Lease, fencing, and idempotency rules defined for migration. A `restore` or `forward_only` plan does not present an in-place rollback command; it requires explicit approval immediately before crossing its declared boundary and reports the tested restore or forward-recovery procedure instead.

## rhai migrate

**Usage** `rhai migrate [--installation ID] [--version VERSION] [--release FILE] [--from-olm FILE] [--registry HOST] [--config FILE] [--plan [--output FILE]]`. Discover the OLM source, resolve a supported target, and identify settings that need mapping. When several installations match, choose one in the picker or supply its ID. When supplied together, `--version` and `--release` must identify the same release.

**Terminal.** Confirm the plan to start one ownership handoff covering the complete target manager map. Component progress is journaled inside that run. A hybrid target may transfer some components while retaining the RHOAI operator for the rest. Verification stops for one installation-level commit or rollback decision.

```text
$ rhai migrate --context demo-olm --version 0.1.0-demo.2
Target           demo-olm · pinned OLM source → 0.1.0-demo.2
Changes          hand off the selected installation to approved target managers
Blockers         none
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Next             Start handoff and stop after installation verification? [y/N]
> y
Run              mig-demo-01 · verified
Commit           rhai migrate commit --context demo-olm --run mig-demo-01
Rollback         rhai migrate rollback --context demo-olm --run mig-demo-01
```

**CI.** Preview with an explicit context, an unambiguous installation, and a resolved target. Apply the resulting saved plan to start the handoff. [Saved migration plan example](cli-walkthrough.md#migration-from-a-saved-plan)

### Migration checkpoints

Migration starts with the approved Operator Lifecycle Manager (OLM) source and pinned target. One run covers every component and shared service in the target manager map; component and dependency-group progress is recorded as internal journal steps and does not close rollback independently. Components assigned to the RHOAI operator remain under it. Before cutover, verify that the source reconcilers being transferred can be stopped and restored while workloads continue operating and their required resources and applicable webhooks remain available. Establish independent probe baselines before handoff. Guided `migrate` and `apply` run preparation and cutover internally, record checkpoints on the cluster, and stop after installation-level verification.

| What `status` shows | What it means | Available action |
| --- | --- | --- |
| `prepared`, interrupted | The plan and rollback prerequisites were recorded. | Use `rhai migrate resume` to continue. |
| `adopted`, interrupted | Ownership transfer started for one or more components; installation-level rollback remains open. | Resume from the checkpoint or roll back. |
| `failed`, checkpoint `adopted` | Adoption completed before a later step failed. | Diagnose the failing step with `rhai doctor`. Follow the reported recovery command. |
| `verified` | Every selected target manager, preservation check, webhook, shared service, and independent workload check passed. | Commit the complete installation, roll back while available, or resume to refresh evidence. |
| `committed` | Target ownership for the complete installation is final. The rollback window has closed. | Repeat commit if source cleanup is pending. |
| `rolled_back` | Source management and the workload have been verified. | Recovery is complete. Repeating rollback makes no further changes. |

This excerpt shows the recovery fields after a partial chart apply. Copy the command for the run you inspected. [Recovery walkthrough](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit)

```text
$ rhai status --context demo-olm-rollback --run mig-demo-03
Run              mig-demo-03 · failed
Checkpoint       adopted
Reason           TARGET_APPLY_FAILED
Rollback         rhai migrate rollback --context demo-olm-rollback --run mig-demo-03
```

`resume` checks the saved plan digest, durable journal, and live ownership before continuing. With no run ID in an interactive terminal, it uses the current or explicitly selected context. If exactly one run can resume, show its target, run ID, and next action and ask for confirmation. If several match, list their IDs and require a choice via `--run`. Non-interactive resume requires `--context` and `--run`. Commit and rollback always require a run ID and require `--context` in non-interactive use. Status prints commands with both values filled in. Each mutation command reacquires the plan's required Leases in deterministic order, records fresh fencing epochs, and uses journal `resourceVersion` compare-and-swap before continuing.

At a verified checkpoint, `resume` rechecks live state and evaluates fresh probe evidence for the same run without repeating cutover or committing. If evidence is missing, stale, or failing, report the blocker and the available next actions. A failed run retains the last successful checkpoint and reports rollback availability separately. Before commit, rollback restores the pinned source manager in place, proves source reconciliation, verifies resource preservation without restoring application data, and repeats the workload check.

`commit` requires a verified run and fresh, passing aggregate probe evidence for the same run. Probe results record each workload identity, timestamps, observed outcomes, and measurements used to evaluate the plan’s thresholds. For an inference endpoint these include the endpoint identity, request and error counts, and latency. Commit checks every required result, rechecks ownership and health across the selected installation, then records the single commit point before retiring only the source resources for transferred components. For a hybrid target, the RHOAI operator and its OLM resources remain for components still assigned to it. Cluster OLM and unrelated operators are always retained. A supported direct migration keeps installation-level in-place rollback available until that commit succeeds. Following the commit point, a repeated commit can retry only unfinished source cleanup. Keep independent probes running through commit or completed rollback and record the final observation windows.

See [migrate from OLM and commit](cli-walkthrough.md#migrate-from-olm-and-commit) for the guided handoff or [migration from a saved plan](cli-walkthrough.md#migration-from-a-saved-plan) for the CI sequence.

### Migration result for CI

For `rhai apply migration.json --format json`, an example stdout result after successful verification is:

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

## Work with a saved plan

`show` reads a local plan and reports its canonical digest. The plan file is a proposal, not proof of approval. Interactive `apply` and `render` redisplay the digest and require confirmation. Non-interactive or JSON execution requires `--approved-digest DIGEST` or a configured signed policy or CI attestation bound to the same digest.

| Usage | Behavior |
| --- | --- |
| `rhai show PLAN [--format text\|json]` | Inspect the recorded changes and canonical digest locally. |
| `rhai apply PLAN [--approved-digest DIGEST]` | Verify approval, recheck live state, and execute the recorded direct operation. |
| `rhai render PLAN [--approved-digest DIGEST] --output DIR` | Verify approval and write a GitOps plan’s pinned stages for review in Git. |

```text
$ rhai show upgrade.json
Target           demo-direct · serving-a · 0.1.0-demo.1 → 0.1.0-demo.2
Changes          update Deployment/kserve-controller-manager in redhat-ods-applications
                 keep the existing gateway and core image
Blockers         none at planning time
Plan digest      sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Next             rhai apply upgrade.json --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31

$ rhai apply upgrade.json --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Release          serving · 0.1.0-demo.2 · revision 2
Platform         ready
Workload         independent inference check passed
```

```text
$ rhai render gitops-plan.json --approved-digest sha256:b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711 --output ./gitops/
Output           ./gitops/
Next             Review the configuration in Git, then sync through Argo CD.
```

### Stale plan example

A stale plan instead produces a blocked result and exit `1`:

```text
$ rhai apply upgrade.json --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Blocked          PLAN_STALE · model-serving configuration changed after review
Cluster writes   0
Next             rhai upgrade --context demo-direct --installation serving-a --version 0.1.0-demo.2 --plan --output upgrade.json
```

Guided commands, automation, and the TUI use the same planner and executors. Planning discovers live state and records the proposed changes. The core canonically encodes the executable payload and computes its digest without including the digest or approval envelope themselves. Any change to executable inputs or actions changes the digest. Plan files include references to secrets and omit their values.

Use `--plan` without `--output` for a read-only preview. With `--plan --output FILE`, the CLI saves the plan and prints the next commands using the actual filename and full digest. For example, after saving a direct upgrade plan as `upgrade.json`, print `Review: rhai show upgrade.json` and `Apply after review: rhai apply upgrade.json --approved-digest DIGEST`. For a GitOps plan, print the equivalent render command. Guided execution shows the plan and digest inline before confirmation. If execution stops partway, the result and subsequent status read identify the existing run or saved plan needed for recovery.

### When a preview is blocked

A blocked preview names the target, explains the problem in plain language, states that the cluster was untouched, and gives one specific correction. For invalid configuration, identify the file, key, and line when known. Include the same location in JSON diagnostics. For a missing permission or incompatible service, identify the affected resource and the action the administrator can take.

In a guided session, keep the current choices. After a correction, **Retry checks** reloads any edited config and rebuilds the preview. Offer **Edit selection** for picker choices, **Save selection and exit** when there are reusable choices, and **Exit**. Saving uses the existing config format and prints the command to reopen it. It saves secret references only. A retry that passes returns to review and still requires explicit confirmation before cluster changes. With `--plan` it ends at the preview. In CI or JSON mode, report the correction and exit without prompting.

### Writing a plan for CI

Supply the inputs explicitly. This example previews an install and inspects the saved plan. Stop the job if planning fails.

```bash
set -e
rhai install --plan --context demo-direct --product openshift-ai \
  --enable model-serving --version 0.1.0-demo.1 --output install.json
rhai show install.json --format json
```

After approval, pass the plan and its independently recorded digest to the execution job. The example assumes the approval system supplies `APPROVED_PLAN_DIGEST` from the reviewed JSON output as a protected job input; do not derive it again from the plan in the execution job. A trusted signed approval attestation can carry the same binding. The CLI rechecks the approval binding, target, required locks, and live state before changing the installation. [CI walkthrough](cli-walkthrough.md#review-and-apply-from-ci)

```bash
rhai apply install.json --approved-digest "$APPROVED_PLAN_DIGEST" --format json
```

A successful preview exits `0`, including when the change set is empty. With `--output`, a successful empty plan replaces the previous artifact and applies as a no-op. A blocked preview exits `1` and reports the blocker. With `--output FILE`, treat the destination as belonging to this planning attempt. Before preflight, invalidate any previous executable plan there. Reject an unrelated existing file without modifying it. Publish the complete new plan atomically only on success. On a blocked preview, the path must be absent or contain a non-executable blocked result that `apply` rejects. If the destination cannot be invalidated, stop immediately with a file error. In that case, the old file may still exist and the caller must discard it. CI must check the planner’s exit status before passing the artifact to another job. Use distinct paths for concurrent planning attempts.

### Contents and execution

A plan is a versioned `rhai` artifact. It records the operation and deployer, selected product and installation, kubeconfig context and cluster identity, source and target product versions, normalized variants, release channel and reason, advisory identifiers, parent-release, variant-manifest, and promotion-record digests, resolved component versions, digests, and qualification status, directly changed, transitively changed, and retained component sets, normalized inputs, current owner and relevant state, required installation and shared-dependency lock scopes, proposed resource actions, verification criteria, `recoveryClass`, `rollbackBoundary`, retained source artifacts, backup or forward-recovery requirements, and canonical `planDigest`. Include dependency installs, compatible dependencies to reuse, and customer inputs. For migration, also record the complete installation handoff, resources to preserve, component journal steps, checkpoints, and rollback prerequisites.

`show` can inspect a plan even if the cluster is unreachable. It recomputes the digest and rejects a corrupt envelope before rendering it. Its JSON output is for review and uses the public output schema. Automation executes the original saved plan artifact plus an independent approval binding. Plans with blocked checks are ineligible for execution. An incompatible dependency diagnostic includes observed and supported versions, the owner when known, and the resolution. Missing permissions or customer inputs identify the affected check and the action required.

Show the effective selection and a summary of planned resource changes. Identify affected resources by kind, namespace when applicable, and name. For updates, show the relevant before and after values with secrets redacted. Mark a plan with no changes explicitly so operators and CI can distinguish it from a blocked plan.

The approved digest authorizes the exact saved actions. The plan determines the operation, product, release, configuration, deployer, and required mutation scopes. `apply` accepts runtime controls such as `--timeout` and `--format`. Before changes, verify the approval binding; acquire every installation and shared-dependency Lease in deterministic name order; record each fencing epoch; and recheck context resolution, cluster identity, current owner, permissions, artifacts, and relevant state. Release all acquired Leases if any scope is unavailable. Block a tampered or stale plan before workload or ownership writes and print the exact recovery or replan action. When Argo CD owns resources targeted by a direct plan, report `DEPLOYER_CONFLICT` and identify the owning application.

If a conflicting operation holds a Lease, report `OPERATION_IN_PROGRESS` without starting another write. Identify the scope, active operation, holder, run ID, and expiry when available, and tell the administrator which `rhai status` command to run. Holders renew Leases while a stage runs. Lease-renewal failure, a changed fencing epoch, or a conflicting journal `resourceVersion` stops the core before its next Kubernetes mutation. A replacement process may take an expired Lease only after reconciling live state with the last durable journal step.

An interrupted or partial apply reports completed and pending actions. Reapplying an install or upgrade plan rechecks recorded progress against live state and retries unfinished actions if the plan still applies. If unrelated drift invalidates the remaining work, require a new plan. When migration execution creates or finds a run, include its run ID in the result (`runId` in JSON). Once a migration run exists for the plan, reapplying the plan reports the existing run and its next action. Use `migrate resume` to continue it. A repeated successful apply reports completion without changing the cluster.

See [review and apply from CI](cli-walkthrough.md#review-and-apply-from-ci) for an end-to-end example.

For GitOps, select `--deployer argocd` while planning, inspect the plan, approve its digest, and pass both to `rhai render`. The plan selects the render format. `apply` accepts direct plans, and `render` accepts GitOps plans. The output contains immutable stage bundles plus the desired run ID, plan digest, and current stage. A digest-pinned stage Job acquires the required Leases, writes the durable journal result, and exits. Advancing, committing, or rolling back is a reviewed Git change to the desired stage after the previous result passes. Stage-scoped RBAC is removed as the stage advances. Argo CD must not prune or overwrite Lease, fencing-epoch, or observed journal fields. For a disconnected operation, use pinned parent, variant, and promotion artifacts with the prepared registry. Preflight checks dependency and Job artifacts by digest, including source and rollback artifacts for migration.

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

Use `rhai migrate --plan --from-olm FILE --release FILE --registry HOST` against the target context to check the prepared mirror. Require the source inventory for disconnected migration and match it to the discovered OLM build. Use the same artifact resolution as `rhai images`. A missing artifact or digest mismatch blocks cutover. Name the artifact, its purpose, expected digest, observed digest (or `missing`), and how to repair the mirror.

## Support bundles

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

## rhai version

```text
$ rhai version
CLI build        0.1.0-demo.2
Artifact versions  plan v1
```

The version output identifies the CLI build and supported artifact versions. Use it to check the binary supplied to an administrator or CI runner.

## Options and input resolution

### Select a release and preview changes

These are release-selection options. `--version` and `--release` apply to install, upgrade, and migrate; `--channel` and `--advisory` are upgrade-discovery filters.

| Option | Behavior |
| --- | --- |
| `--version VERSION` | Select a release of the chosen product. A guided connected install starts with its default release. |
| `--release FILE` | Use a pinned release bundle or descriptor that resolves an immutable parent, promoted variant, and promotion record from a prepared source. If a version is also supplied, both must identify the same parent release. |
| `--channel CHANNEL` | For upgrade discovery, limit targets to a release-defined channel such as `stable` or `early-access`. An `early-access` release is still installer-managed and may include Technology Preview components; Developer Preview software is excluded. Non-interactive execution still resolves one immutable product version and release record. |
| `--advisory ID` | For upgrade discovery, require a qualified z-stream release that remediates the advisory for the current installation. If combined with another target selector, all selectors must resolve to the same release. |
| `--registry HOST` | Resolve artifacts from a prepared registry for disconnected use. Connected installation is the default. |
| `--plan [--output FILE]` | Preview without cluster writes. Add an output path to save the plan. These operations accept `--output` only with `--plan`. CI and JSON mode use this path to plan without prompts. |

### Shared options

| Option | Behavior |
| --- | --- |
| `--context NAME` | Select a kubeconfig context. For guided install, supplying this flag skips the context picker. Other guided operations and cluster reads default to the current context. CI planning requires an explicit context. Saved plans carry their context. |
| `--approved-digest DIGEST` | Bind a non-interactive `apply` or `render` to the exact reviewed plan. It must match the recomputed canonical digest. Interactive execution may confirm the displayed digest instead. |
| `--format text\|json` | Choose the result format on reporting commands. Text is the default. JSON suppresses prompts. |
| `--timeout DURATION` | Override a cluster operation’s deadline using a Go duration such as `5m`. |
| `--help` | Show command-specific usage, flags, examples, and when writes begin. Works offline. |

### Image overrides and hardware profiles

Explicit defaults do not create a universal override API. The component contract and selected parent release define the named configuration points that may be changed, their value constraints, and settings that remain immutable for security, ownership, or lifecycle reasons. Unknown names, arbitrary Helm values, protected settings, and out-of-policy values block planning before writes.

For a declared image override, omitted keys retain their current values. An explicit `null` restores the pinned variant digest. On upgrade, carry forward an override only when the target contract still declares it and the exact artifact remains qualified; otherwise block it for review. Reject invalid or unqualified digests. The plan shows the effective and previous digests. Direct cluster changes outside the declared surface are reported as drift and are never silently converted into supported configuration.

Plan hardware profile imports by name, keep identical profiles in place, preview changes to same-name profiles, and wait for the profile API and namespace before import. A failed profile import after the platform becomes ready reports the failed profile separately and provides the retry or replan command. During migration, map supported OLM CSV overrides by name, report which qualified digests carry forward, and preserve existing profiles by default. Block unresolved overrides until the administrator supplies a supported mapping or explicitly selects the release default.

## Output and exit status

Human-readable plans use **Target**, **Changes**, **Recovery**, **Boundary**, **Blockers**, **Plan digest**, and **Next** when those fields apply. Incremental upgrades also use **Reason**, **Direct change**, **Transitive**, and **Retained**, with each retained component's resolved version and qualification status available in details. Display the full digest at every approval boundary, even when other views abbreviate it. The result shows platform readiness separately from workload verification. Successful installation can therefore report a ready platform while a regular user still needs to verify the selected workload.

`--format json` writes a single result object to stdout when a result can be produced. Progress and diagnostic text go to stderr. JSON and redirected output use plain text for progress, without spinners, paging, or terminal escape sequences. Invalid command syntax or an early startup failure can exit with only a stderr message. Start with `schemaVersion: 1`. Additive optional fields can be introduced within a version. Consumers should tolerate additional fields and reject unsupported versions. Use structured `reason` and `nextAction` values for automation. `nextCommand` is for operator review.

| Exit | Meaning |
| --- | --- |
| `0` | Command succeeded. A successful `status` read can report a failed run. `show` can successfully inspect a blocked result. A successful preview with zero changes also exits zero. |
| `1` | Operation blocked, failed, timed out, or could not complete discovery. `doctor` uses this code when it detects a fault. |
| `2` | Invalid command usage, flag, or combination of arguments. |

See the [failed migration example](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit) for a status result in JSON.

Use `PLAN_APPROVAL_REQUIRED` when non-interactive execution has no acceptable approval binding, `PLAN_DIGEST_MISMATCH` when the supplied approval or saved envelope does not match the recomputed digest, `PLAN_STALE` when live state invalidates a reviewed plan, `OPERATION_IN_PROGRESS` when another holder owns a required Lease, `LEASE_LOST` when renewal, fencing, or journal compare-and-swap fails, `DEPLOYER_CONFLICT` for an ownership mismatch, and `TARGET_APPLY_FAILED` for failed target application during migration.

## Go implementation and documentation

Keep the installer core independent of Cobra, Bubble Tea, terminal capabilities, and text rendering. It owns discovery, validation, planning, canonical plan encoding, approval verification, Lease coordination, execution, recovery, and typed results and events. Both front ends construct the same typed requests and call these APIs directly; neither parses the other's output or reimplements lifecycle rules.

Cobra owns CLI argument parsing, flag validation, usage, and help, then maps the command to a core request. Bubble Tea v2 owns TUI state and navigation and converts asynchronous core events into messages. Text, JSON, and TUI views render the same typed plan, result, diagnostic, checkpoint, and progress values. Contract tests must prove that equivalent CLI and TUI requests yield the same canonical plan digest, validation reasons, mutation scopes, and final state.

Use the command overview's task groups in root help, with additional utilities under advanced commands. Generate a Markdown reference from the Cobra command tree and publish it with the corresponding CLI release. Keep the walkthrough for administrator workflows and this spec for behavior that generated help cannot capture. Publish versioned JSON schemas when the plan and output contracts stabilize.

Phase 1 may use AI-assisted narrative documentation. Each document still has an accountable owner, receives technical review, and has its acceptance-path commands and examples executed against the build it names. AI-generated prose does not define CLI behavior, release policy, or support commitments; the implementation, schemas, and reviewed architecture do. CI checks generated command reference for drift, and walkthrough rehearsal records the build and fixture used.

## Build and distribution

Use a dedicated repository for the Go source, tests, and CI. Pin the toolchain and track module versions and checksums in `go.mod` and `go.sum`. The proposed distribution path is GitHub Releases with per-platform archives and `SHA256SUMS` on each tag. For a private repository, grant download access to consumers and release asset write access to the publishing job.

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
