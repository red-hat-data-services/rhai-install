---
title: OpenShift AI CLI Interface
status: draft
date: 2026-12-09
role: proposed user-visible interface contract
---

# OpenShift AI CLI interface

This draft defines `rhai` command syntax, inputs, and output guarantees. The CLI and TUI use the same [installer core](../architecture/installer-architecture.md). Feature and product-profile terminology follows the proposed [feature packaging design](https://github.com/red-hat-data-services/rhai-install/pull/9), which is under review.

<a id="how-to-review-this-document"></a>

## How to use this document

Start with the [execution modes](#execution-modes) and [command overview](#command-overview). Each [command entry](#command-reference) includes syntax and an example. The [shared rules](#shared-rules) cover options and output. The [walkthrough](cli-walkthrough.md) provides a [quickstart](cli-walkthrough.md#quickstart) and illustrative rehearsals. The [automation and recovery contract](cli-automation-and-recovery.md) defines plans and execution; the [TUI proposal](cli-tui.md) covers screens. Terminology follows the [shared glossary](../glossary.md).

## Execution modes

Choose how to install or upgrade, including an OLM handoff:

| Goal | Example command | Result |
| --- | --- | --- |
| Guided run | `rhai install` | Review and confirm in the terminal. |
| Unattended run | `rhai upgrade --context demo-direct --release 0.1.0-demo.2 --yes` | Execute without prompting after preflight passes. |
| Preview | `rhai upgrade --release 0.1.0-demo.2 --dry-run` | Show the plan without changing the cluster. Add `--output upgrade.json` to save it for review and later execution. |
| Save a direct plan | `rhai upgrade --release 0.1.0-demo.2 --output upgrade.json` | Preview and save a direct plan without changing the cluster. |
| Generate GitOps stages | `rhai install --deployer argocd --output ./gitops/` | Review and confirm the plan, then write staged configuration locally. |

Apply a separately reviewed plan with `rhai apply upgrade.json --approved-digest "$APPROVED_PLAN_DIGEST"`. By default, a direct `in_place` upgrade or migration commits after verification succeeds; `--pause-before-commit` keeps the rollback window open for a separate decision. [Execution and recovery rules](cli-automation-and-recovery.md#choose-how-to-run-an-operation) · [GitOps](cli-automation-and-recovery.md#gitops-execution)

## Command overview

If you are unsure what is installed or who manages it, run `rhai status`. To install a product for the first time on this cluster, run `rhai install`. The commands below illustrate the proposed interface. Linked task names open the full reference.

**Lifecycle and recovery**

| Example command | Task | What happens |
| --- | --- | --- |
| `rhai status` | [Inspect the cluster](#rhai-status) | Shows installations, who manages them, workload verification, and the next available action. Read-only. |
| `rhai status --run upg-demo-01 --watch` | [Watch a run](#rhai-status) | Follows progress until the run needs a decision, fails, or finishes its required work. |
| `rhai doctor` | [Diagnose a fault](#rhai-doctor) | Runs read-only checks and identifies the affected resource and next recovery step when known. |
| `rhai features --release 0.1.0-demo.1` | [List features](#rhai-features) | Lists the selected product profile's features from release metadata without contacting a cluster. |
| `rhai` | [Open the terminal UI](cli-tui.md) | Opens Home when stdin and stdout are terminals. If either is redirected, prints root help to stdout and exits zero. |
| `rhai install` | [Install a product](#rhai-install) | Select a product, cluster, and features. Review dependencies and confirm before installation. |
| `rhai upgrade --release 0.1.0-demo.2` | [Upgrade an installation](#rhai-upgrade) | Reviews changes, including any OLM handoff, then commits after verification passes. |
| `rhai resume --context demo-olm --run mig-demo-01` | [Resume](#rhai-resume-rhai-commit-and-rhai-rollback) | Continues from the recorded checkpoint or refreshes verification evidence. |
| `rhai commit --context demo-direct --run upg-demo-01` | [Commit](#rhai-resume-rhai-commit-and-rhai-rollback) | Rechecks the verified target and commits the run. |
| `rhai rollback --context demo-olm --run mig-demo-01` | [Roll back](#rhai-resume-rhai-commit-and-rhai-rollback) | Restores and verifies the source while the rollback window is open. |

Copy the context and run ID printed by `rhai status`. The recovery commands work for upgrades and migrations.

**Plans, offline work, and diagnostics**

Use `--dry-run` to preview changes. Add `--output FILE` to save a reviewable plan. For a direct operation, `--output FILE` alone also saves a plan. These modes do not change the cluster.

| Example command | Task | What happens |
| --- | --- | --- |
| `rhai install --dry-run --output install.json` | [Save a plan for review](cli-automation-and-recovery.md#choose-how-to-run-an-operation) | Collects the installation choices and saves the resolved plan after preflight passes. |
| `cat install.json` | [Inspect raw JSON](#rhai-apply) | Displays the recorded plan and changes locally. |
| `rhai apply install.json --approved-digest sha256:...` | [Apply it](#rhai-apply) | Verifies approval of the exact plan digest, rechecks the cluster, and executes the direct plan. |
| `rhai apply gitops-plan.json --approved-digest sha256:... --output ./gitops/` | [Generate for Argo CD](#rhai-apply) | Verifies approval and writes staged, pinned GitOps configuration. |
| `rhai images --help` | [Find mirror inventory options](#rhai-images) | Shows the inputs for generating a pinned mirror inventory. Add `--from-olm source.yaml` to include rollback artifacts for migration. |
| `rhai support-bundle collect --output run.tar.gz` | [Collect diagnostics](#rhai-support-bundle) | Writes a redacted archive. Use `--dry-run` to inspect its proposed contents first. |
| `rhai support-bundle analyze run.tar.gz` | [Analyze a bundle](#rhai-support-bundle) | Reads the saved diagnostic evidence locally. |
| `rhai version` | [Check the CLI build](#rhai-version) | Reports the CLI build and supported artifact versions. |
| `rhai completion zsh` | [Enable shell completion](#rhai-completion) | Prints a completion script for the selected shell. |
| `rhai status --context demo-olm --format json` | [Read status in CI](#output-and-exit-status) | Writes one versioned JSON result. Exit zero means discovery succeeded, even when the reported run failed. |

Commands appear in Bash blocks; the following text blocks show example output.

## Command reference

### rhai features

List the features allowed by a product profile in a release. This is read-only and does not contact a cluster.

**Usage** `rhai features [--product ID] [--profile ID] [--release REF] [--format text|json]`

```bash
rhai features --product openshift-ai --release 0.1.0-demo.1
```

```text
Product          OpenShift AI · 0.1.0-demo.1
Profile          openshift-ai
Available        model-serving
```

The example is illustrative. The command uses the connected default release unless `--release` selects a version or local bundle. It lists the profile's available features at Technology Preview or later, one per line. This describes the profile, not an installation; use `rhai status` to see installed features. If a product or profile is ambiguous, report the choices and require `--product` or `--profile`; do not prompt. A local bundle with the required verified metadata works without network access. Unavailable or incomplete metadata, including unknown support levels, is an error, not an empty catalog. A listed feature is allowed by that product profile; platform, variant, provider, entitlement, and cluster compatibility are checked during planning, not inferred from this list. JSON uses the versioned result format with `product`, `productProfile`, `productVersion`, and a `features` array. Each feature has a stable `id`, `required`, `selectedByDefault`, and `supportLevel` from the release. Required features are included by default.

### rhai status

`status` is read-only and never prompts. Use it to discover installations, inspect a run, or read downloaded release evidence.

**Usage**

```text
rhai status [--context NAME] [--product ID] [--installation ID] [--run ID] [--watch] [--timeout DURATION] [--format text|json]
rhai status --evidence FILE [--format text|json]
```

| What to inspect | Example | Result |
| --- | --- | --- |
| Current cluster | `rhai status` | Installations, owners, readiness, workload verification, and available actions. |
| One installation | `rhai status --context demo-direct --installation serving-a` | Status and available actions for that installation. |
| One upgrade or migration | `rhai status --context demo-direct --run upg-demo-01` | Source, target, committed release, recovery class and boundary, checkpoint, and eligible recovery commands. |
| Watch one run | `rhai status --context demo-direct --run upg-demo-01 --watch --timeout 10m` | Follow the run and any background stage required before the next upgrade. |
| Downloaded CI evidence | `rhai status --evidence zstream-evidence.json` | Component and architecture results from the file. Works offline. |

**For automation.** Exit `0` means the read succeeded, including when a run failed, several installations matched, or nothing is installed. Inspect the reported state and next action before proceeding. An incomplete discovery, unknown run, or unmatched installation selector exits `1`. Combining `--evidence` with cluster selectors exits `2`.

**Watch.** `--watch` requires `--run ID`, follows that run without prompting, and cannot be combined with `--evidence`. It reports changes until the run fails, rolls back, pauses for a decision, or commits and all stages required before the next upgrade have succeeded. A failed required stage also ends the watch; unknown or incomplete required stages keep it waiting. Other background work may continue after the watch ends. By default, wait for one of those outcomes; `--timeout` bounds the wait. A timeout exits `1` and reports the last observed state. A completed watch exits `0` when the read succeeds, even if it reports a failed run or stage; CI must inspect the final result. With `--format json`, progress goes to stderr and stdout contains one final result object. Stopping the watch does not cancel the run.

For example, CI can wait for a committed hop and check eligibility for the next one:

```bash
set -o pipefail
rhai status --context demo-direct --run upg-demo-01 --watch --timeout 30m --format json |
  jq -e '(.checkpoint == "committed") and (.state != "failed") and (.nextUpgradeEligible == true)'
```

This check does not approve the next hop.

```bash
rhai status --context demo-direct
```

```text
Target           demo-direct · OpenShift AI · serving-a
Product profile  openshift-ai
Release          serving · namespace redhat-ods-applications · revision 1 · 0.1.0-demo.1
Channel          early-access
Components       KServe 1.4.2 · MLflow 2.15.0 · platform core 0.1.0
Features         Model serving · ready
Support          supported · all observed component digests qualified for 0.1.0-demo.1
Management       Helm · direct
Platform         ready
Workload         unverified
Next             rhai upgrade --context demo-direct --installation serving-a
```

This excerpt shows the recovery fields after a partial chart apply. Copy the command for the run you inspected. [Recovery walkthrough](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit)

```bash
rhai status --context demo-olm-rollback --run mig-demo-03
```

```text
Run              mig-demo-03 · failed
Checkpoint       adopted
Fault            TARGET_APPLY_FAILED · target chart apply failed
Resource         Deployment/kserve-controller-manager · redhat-ods-applications
Next             rhai rollback --context demo-olm-rollback --run mig-demo-03
```

This illustrative run has committed its first hop, but background work must finish before the next one:

```bash
rhai status --context demo-direct --run upg-demo-01
```

```text
Run              upg-demo-01 · committed
Path             3.6.0 → 3.7.0 → 3.8.0 · hop 1 committed
Background       data migration running
Next upgrade     STAGE_BLOCKED · data migration must complete
Next             rhai status --context demo-direct --run upg-demo-01 --watch
```

**Cluster and installation fields**

- Cluster discovery defaults to the current kubeconfig context. Filter by product with `--product` or select an installation with `--installation`. If the installation is unknown or the product and installation do not match, report the lookup failure instead of suggesting a fresh install. A run outside either filter fails lookup.
- For Helm installations, include the release name, namespace, revision, product version, normalized architecture and accelerator variant, parent-release digest, variant-manifest digest, promotion-record digest, channel, resolved component versions, and support verdict when known.
- Show the product profile and selected features with readiness when known. Show resolved feature packages and capability providers, their ownership and health in details; unavailable evidence is unverified. Feature readiness does not by itself verify a user's workload.
- For multiple installations, list each ID with its product, namespace, version, and owner. Suggested installation commands include the context and installation ID.

**Run and fault fields**

- Include the last recorded activity, checkpoint, plan digest, and approval mode. Select an active or completed run with `--run`. Select one matching active run automatically; when several match, list their IDs and installations.
- For an upgrade or migration run, show the source, target, last committed release, resolved variants, component versions and digests, qualification status, recovery class and boundary, plan digest, checkpoint, and eligible actions. While a run is active, show its required lock scopes and the holder and expiry of any acquired Lease.
- For a transition path, show the requested final target, current hop, remaining hops, and whether the next upgrade is eligible. Show each migration stage's type and state, any known Job reference, blocking reason, and next action. When a revisioned rollout is used, show the component revisions and their routing or workload assignment when known.
- The source stays the last committed release through verification and rollback. At commit, report the target as committed even if source cleanup is pending.
- For a failed or blocked run, show the recorded reason, a plain-language description, the affected resource's kind, namespace, and name when known, the last checkpoint, and the eligible next action. Print the exact recovery command with context and run ID when eligibility is known.
- When more diagnosis is needed or recovery eligibility is unverified, say so and suggest `rhai doctor` with the context and run ID. For a GitOps-owned run, identify the owning application and the Git action needed. Status reports available evidence without running additional diagnostic checks. A recovery command rechecks eligibility before making changes.

**JSON fields**

For each installation, include `productProfile`, `selectedFeatures`, `featurePackages`, and `resolvedProviders`. Selected feature entries identify the feature and its readiness; package entries identify the package and digest; provider entries identify the required capability, selected provider, and its management mode and owner. Report unknown values as unverified or `null` rather than assuming health or ownership. For a legacy OLM source without a recorded profile, report that state as unknown; do not present the planned target selection as the committed source.

For a selected run, include `planDigest` and `approvalMode`. For an upgrade or migration run, also include:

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
| OLM managed | Suggest `rhai upgrade` for a supported handoff or report the blocker. |
| Migration in progress, interrupted, or verified | Show the checkpoint and the actions available in the [migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints). |

**Local evidence.** `rhai status --evidence FILE` reports component digests, rebuild and test results, and publication by architecture. A valid file exits `0` even if it records a failed or pending check. An unreadable or invalid file exits `1`. Cluster selectors are `--context`, `--product`, `--installation`, and `--run`.

```bash
rhai status --evidence zstream-evidence.json
```

```text
Publication      amd64 published · arm64 pending
```

### rhai doctor

**Usage** `rhai doctor [--context NAME] [--installation ID] [--run ID]`. Run read-only diagnostic checks on a cluster, installation, or run. `--installation` scopes installation checks. If both selectors are supplied, the run must belong to that installation. An unknown installation or mismatched run exits `1`.

```bash
rhai doctor --context demo-olm-rollback --run mig-demo-03
```

```text
Target           demo-olm-rollback · mig-demo-03
Fault            TARGET_APPLY_FAILED · target chart apply failed
Checkpoint       adopted
Recovery         source management can be restored
Next             rhai rollback --context demo-olm-rollback --run mig-demo-03
```

`doctor` reports the evidence it found, marks permission-limited checks as unverified, and prints the next recovery command when it can determine one. A blocker names the affected resource, issue, and next action. Where known, identify the affected features and shared provider. See the [diagnosis example](cli-walkthrough.md#diagnose-a-fault-with-rhai-doctor).

A detected fault exits `1`. See [exit codes](#output-and-exit-status) and [support bundle collection](#rhai-support-bundle).

<a id="install-a-product"></a>

### rhai install

Install a product on a selected cluster. In a terminal, cluster changes begin after you confirm the reviewed direct install. A dry run exits before installation.

**Usage**

```text
rhai install [--context NAME] [--product ID] [--profile ID] [--release REF]
  [--enable FEATURE]... [--config FILE] [--save-config FILE]
  [--deployer direct|argocd] [--registry HOST]
  [--yes | --dry-run [--output FILE] | --output PATH]
```

See the [fresh install walkthrough](cli-walkthrough.md#fresh-direct-install) and [shared options](#options-and-input-resolution).

```bash
rhai install --product openshift-ai --context demo-direct --release 0.1.0-demo.1 --enable model-serving --dry-run
```

```text
Target           OpenShift AI · demo-direct (api.demo-direct.invalid) · 0.1.0-demo.1 · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Product profile  openshift-ai
Features         model-serving
Changes          install core, KServe, and pinned cert-manager · reuse shared gateway
Blockers         none
Plan digest      sha256:2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b
Next             rhai install --product openshift-ai --context demo-direct --release 0.1.0-demo.1 --enable model-serving
```

**Guided install**

- Choose the kubeconfig context and features. Use the configured release catalog or the supplied release source; in disconnected mode, select the prepared source before choosing a product. If no product is supplied, select the only product automatically or choose among several. If the source is unavailable or identifies none, report the issue and stop. If no product profile is supplied, select its designated default or sole profile; otherwise ask for a choice. The initial OpenShift AI pilot profile defaults to the minimal core.
- Show each context's name and API server. Enter accepts the current context when available; otherwise require an explicit choice. If none are configured, explain how to configure kubeconfig and stop.
- Apply the chosen context to the invocation and saved plan. Show the context, API server, and canonical plan digest in the preview. Record confirmation of the digest before execution. Cancellation leaves the cluster untouched.

**Feature validation**

- The selected parent release, product profile, and promoted variant declare the catalog used for picker choices, `--enable`, and saved configurations, including disconnected sources. A feature resolves to qualified packages, components, and required capability providers; it is not necessarily one chart.
- The catalog contains installer-managed features at Technology Preview or later. Developer Preview features are excluded, even when similarly named.
- Revalidate the selection against the target. If a feature is unavailable, identify it and the target release, profile, and variant, block writes, and offer a revised selection or compatible release.

| Install option | Behavior |
| --- | --- |
| `--product ID` | Select a product explicitly. The proposed OpenShift AI identifier is `openshift-ai`. |
| `--profile ID` | Select a product profile when another supported profile is wanted or no default is available. This is distinct from a hardware profile. |
| `--enable FEATURE` | Add a feature to the profile's default selection. Repeat the flag for multiple features. An explicit selection skips the feature picker. |
| `--config FILE` | Read the product, `productProfile`, `features`, named image overrides, and hardware profile inputs from YAML. Conflicting flags and file selections, unknown IDs, or override names block execution. |
| `--save-config FILE` | Export the product, product profile, and selected optional features for reuse, including secret references. Omit secret values. |
| `--deployer direct\|argocd` | Use direct installation by default or choose Argo CD to generate GitOps configuration. |

**Automation and results**

- Non-interactive planning, including JSON output, requires `--context NAME`, an unambiguous product and product profile, and a pinned release. Infer a single product and a default or sole profile; otherwise supply the missing selector or config. If the source cannot be read or identifies no product, report the issue and stop. With no feature selection, use the profile's required and default features; an explicit empty `features` list requests only required features.
- To run a direct install without prompting, supply the required inputs and `--yes`:

  ```bash
  rhai install --context demo-direct \
    --release 0.1.0-demo.1 --enable model-serving --yes
  ```

- This example assumes the release source identifies only OpenShift AI. The preview still shows the selected product.
- A completed install reports installed and reused dependencies, platform readiness, and workload verification. If the workload is unverified, give the actual regular-user verification command when it is known and usable, or link to the feature's verification instructions. Do not present a readiness check as proof that the workload works.

For a blocked preview, see [correct and retry](cli-automation-and-recovery.md#when-a-preview-is-blocked). For scripts, see [release and preview options](#options-and-input-resolution).

### rhai upgrade

Upgrade an existing installation or update its configuration. The CLI discovers its managers and resolves the appropriate transition, including an OLM handoff when required. Guided execution requires confirmation. The preview below only writes the local plan. [Helm-to-Helm walkthrough](cli-walkthrough.md#helm-to-helm-upgrade) · [OLM handoff](#olm-handoff)

**Usage**

```text
rhai upgrade [--context NAME] [--installation ID] [--profile ID] [--release REF]
  [--enable FEATURE]... [--disable FEATURE]... [--channel CHANNEL] [--advisory ID]
  [--from-olm FILE] [--registry HOST] [--config FILE] [--deployer direct|argocd]
  [--pause-before-commit] [--yes | --dry-run [--output FILE] | --output PATH]
```

[Release selection and shared options](#options-and-input-resolution)

```bash
rhai upgrade --context demo-direct --release 0.1.0-demo.2 --dry-run --output upgrade.json
```

```text
Target           demo-direct · serving-a · 0.1.0-demo.1 → 0.1.0-demo.2
Product          OpenShift AI · api.demo-direct.invalid · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Product profile  openshift-ai
Features         model-serving · retained
Changes          update KServe · retain other selected components
Recovery         in_place · automatic commit after verification closes rollback window
Blockers         none · Technology Preview component refresh
Plan digest      sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Saved            upgrade.json
Next             rhai apply upgrade.json --context demo-direct
```

Add `--verbose` to the preview command to include the component and resource details. The suggested apply command confirms the reviewed digest interactively; CI supplies its independently approved digest instead.

| Invocation | Target selection and result |
| --- | --- |
| `rhai upgrade` | In a terminal, choose a supported target release for the installation. If none is available, show the installed version and explain why. |
| `rhai upgrade --config FILE` | Change settings on an installer-managed release, or supply mappings for an OLM handoff. Add a target release to upgrade and change settings together. |
| `rhai upgrade --enable FEATURE` | Add an allowed feature to the installed selection on the current release, or on the selected target release if one is supplied. |
| `rhai upgrade --disable FEATURE` | Remove an installed optional feature. Repeat the flag to remove multiple features; combine it with `--release` to remove them during an upgrade. |
| `rhai upgrade --release REF` | Preview the selected product release and confirm to execute. Keep installed features unless the administrator changes them. |
| `rhai upgrade --channel early-access` | Choose a qualified, installer-managed product release from that channel. This channel may contain Technology Preview components but never Developer Preview software. The target remains an immutable product release, not an arbitrary component build. |
| `rhai upgrade --advisory ID` | Resolve the newest qualified z-stream release for the current installation that remediates the named security advisory. Show the advisory and affected components before confirmation. |

**Selection and preview**

- By default, an `in_place` upgrade commits after verification passes. Use `--pause-before-commit` to review the verified run and choose commit or rollback separately.
- Retain a recorded product profile; a `--profile` or `productProfile` in the config must match it. For an OLM source without a recorded profile, select or infer a compatible target profile as described in the [handoff](#olm-handoff). If the target does not support the profile or a retained feature, stop before writes and identify a supported target or transition. An explicit feature removal can be combined with the upgrade, including when the target no longer offers that feature. Resolve removals against the installed selection and validate the resulting selection against the target release and variant. `--enable` does not select an arbitrary package version.
- Show additions and removals, affected workloads, data, providers, and remaining consumers before confirmation. Block removal of a required feature, a feature required by another selected feature, or any other unsafe or unsupported removal. Never remove customer data or a customer-managed provider merely because a feature is disabled.
- Show the installed and target releases as `current → target` in every preview, including a same-release configuration update. Discover whether the transition changes managers and show the source and target owners, affected resources, and recovery boundary before confirmation. A same-version ownership handoff is a change, not a no-op, and is allowed only when release metadata declares a qualified transition. Block unknown ownership, unsupported paths, and unresolved mappings before writes. `rhai apply` executes direct plans and generates stages for Argo CD plans.
- When several installations match, interactive use offers a choice; use `--installation ID` from status to select one. Non-interactive planning requires an explicit context and an unambiguous installation.
- Resolve a pinned target release for a version change or handoff. In non-interactive use, supply the target or an applicable release-discovery filter.

For a GitOps-managed installation, save an upgrade plan:

```bash
rhai upgrade --context demo-gitops --release 0.1.0-demo.2 \
  --dry-run --output gitops-upgrade.json
```

After independent review and approval, render it:

```bash
rhai apply gitops-upgrade.json --approved-digest "$APPROVED_PLAN_DIGEST" --output ./gitops/
```

**Multi-hop targets**

When the requested target requires intermediate releases, show the full supported path, required stops, and each hop's recovery class and boundary. The preview and saved plan describe execution of the first hop only; approval authorizes that hop. After it commits and its next-upgrade prerequisites pass, resolve and review a new plan for the next hop. If no supported path is available, explain the blocker before writes. See [transition paths](cli-automation-and-recovery.md#supported-transition-paths).

For example, the versions and migration below are illustrative; they do not assert a supported OpenShift AI upgrade path.

```bash
rhai upgrade --context demo-direct --release 3.8.0 --dry-run
```

```text
Target            OpenShift AI · demo-direct (api.demo-direct.invalid) · serving-a · amd64/cpu
Cluster ID        11111111-2222-4333-8444-555555555555
Product profile   openshift-ai
Features          model-serving · retained
Requested target  3.8.0
Path              3.6.0 → 3.7.0 → 3.8.0
This plan         3.6.0 → 3.7.0 · in_place
Changes           update selected components for 3.7.0
Commit            automatic after verification · rollback window then closes
Next hop          3.7.0 → 3.8.0 · restore · backup required, potential data loss
Prerequisite      finish the 3.7.0 background migration before the next hop
Blockers          none for this hop
Plan digest       sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Next              rhai upgrade --context demo-direct --installation serving-a --release 3.8.0
```

**Incremental changes and results**

- For an incremental release, show its product version, normalized variant, channel, reason or advisory, and a summary of directly changed, transitively changed, and retained components. The detailed view lists each set.
- Compute the smallest qualified closure from the signed parent and promoted child. A retained component receives no apply, restart, migration, or Helm revision unless a required action is classified and explained as transitive. Arbitrary component versions outside a qualified product release are unavailable.
- After execution, report the run ID, checkpoint, committed release, recovery class, readiness, workload check, and next recovery command.

For same-release configuration updates, see [image override rules](#image-overrides-and-hardware-profiles) and the [worked configuration example](cli-walkthrough.md#devops-example-with-custom-component-images). For drift after review, see the [stale plan example](cli-automation-and-recovery.md#stale-plan-example).

The [component compatibility envelope](cli-automation-and-recovery.md#component-compatibility-envelope) and [upgrade recovery contract](cli-automation-and-recovery.md#upgrade-recovery-contract) define supported versions and recovery.

#### OLM handoff

For an OLM-managed source, `rhai upgrade` discovers the source, resolves a supported target, and identifies settings that need mapping. It uses the same workflow for a qualified hybrid transition that transfers additional OLM-managed components. The handoff remains part of the reviewed plan, not a separate command.

**Target selection**

- When several installations match, choose one in the picker or supply its ID.
- Map the discovered source settings and resources to the target profile, features, and providers. If the source has no recorded profile, use one selected by `--profile` or config; if neither is supplied, infer a unique compatible profile or use a compatible default or sole profile. When the choice remains ambiguous, prompt interactively or require `--profile` in automation. Show preserved state and block unresolved or conflicting mappings before ownership changes.
- Infer Argo CD when the source has one verified owning application. For an unambiguously direct source, use direct deployment by default. If ownership is unknown or conflicting, stop and report how to resolve it.
- Use `--deployer direct|argocd` to select the target when a supported handoff needs a different deployment method. Preview the source and target owners and block any unsupported ownership transfer. In a guided session, offer the choice when it is needed; non-interactive use must supply it explicitly in that case. Other upgrades follow the current owner and reject a conflicting deployer.
- For a disconnected OLM handoff, `--from-olm FILE` is required to supply the exact source and rollback inventory. Match it to the discovered OLM build before writes; reject it when no OLM handoff applies.

For example, request a GitOps target for a direct OLM source with `rhai upgrade --context demo-olm --release 0.1.0-demo.2 --deployer argocd --output ./gitops/`. Review and confirm the plan to generate stages, then review and sync them through Git. To approve a saved plan separately, use `--dry-run --output migration-gitops.json` and then `rhai apply`.

**Terminal.** Confirm one plan to start the installation-wide handoff. A direct run commits after verification passes; `--pause-before-commit` leaves the verified run available for a separate decision. A GitOps plan is rendered for review and execution through Argo CD. Component progress is journaled inside the run. A hybrid target may transfer some components while retaining the RHOAI operator for the rest.

Show the handoff and its source and target managers in the plan even when the product version is unchanged. With `--yes`, print that summary before writes; the flag authorizes the entire resolved plan, including the handoff.

```bash
rhai upgrade --context demo-olm --release 0.1.0-demo.2
```

```text
Target           OpenShift AI · demo-olm (api.demo-olm.invalid) · serving-a · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Product profile  openshift-ai
Release          pinned OLM source → 0.1.0-demo.2
Features         model-serving · mapped from source
Changes          hand off the selected installation to approved target managers
Commit           automatic after verification · rollback window then closes
Blockers         none
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Review           [ Back ]    Start handoff on demo-olm

After confirmation
Run              mig-demo-01 · committed
Approval         interactive
Workload         independent verification passed
Rollback window  closed
```

**CI.** Use `--dry-run --output FILE` with an explicit context, an unambiguous installation, and a resolved target. Apply a direct plan to start the handoff; for a GitOps plan, apply with `--output DIR`, then review and sync the stages. [Saved migration plan example](cli-walkthrough.md#migration-from-a-saved-plan)

For a direct unattended migration without a separate saved-plan review:

```bash
rhai upgrade --context demo-olm --release 0.1.0-demo.2 --yes
```

```text
Source           pinned OLM-managed installation
Target           0.1.0-demo.2 · declared target managers
Changes          hand off approved resources to target managers
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Approval         cli-yes
Run              mig-demo-02 · committed
```

It commits after successful verification. Add `--pause-before-commit` when a separate decision is needed.

Combine both flags to run unattended through verification, then pause:

```bash
rhai upgrade --context demo-olm --release 0.1.0-demo.2 --yes --pause-before-commit
```

Once all required checks pass, inspect the reported run and use `rhai commit` or `rhai rollback` as appropriate.

If the target requires further hops after the OLM handoff, show the complete supported path and review only the handoff in this plan. Once it commits and its prerequisites pass, use `rhai upgrade` to plan the next hop.

For checkpoints and recovery conditions, see the [migration contract](cli-automation-and-recovery.md#migration-checkpoints).

#### Migration result for CI

For an unattended `--yes --format json` run, this successful result excerpt shows the self-approval mode:

```json
{
  "schemaVersion": 1,
  "runId": "mig-demo-02",
  "planDigest": "sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1",
  "approvalMode": "cli-yes",
  "checkpoint": "committed"
}
```

For a plan saved with `--pause-before-commit`, `rhai apply migration.json --approved-digest "$APPROVED_PLAN_DIGEST" --format json` can return:

```json
{
  "schemaVersion": 1,
  "context": "demo-olm",
  "product": "openshift-ai",
  "installationId": "serving-a",
  "runId": "mig-demo-01",
  "planDigest": "sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1",
  "approvalMode": "external",
  "checkpoint": "verified",
  "commitEligible": true,
  "rollbackAvailable": true
}
```

Exit `0` here means verification passed. The operator still decides whether to commit or roll back. Commit rechecks the evidence at execution time.

<a id="work-with-a-saved-plan"></a>

### rhai apply

`rhai apply` executes a direct plan against the cluster or writes a GitOps plan's stages locally for review and a later Argo CD sync. The plan determines the deployer.

For a direct plan, `apply --context` selects the connection; otherwise it uses the current kubeconfig context. The planning context recorded in the plan is a display hint. A different context name is allowed when it reaches the same recorded OpenShift cluster ID. Apply reports the selected context and cluster ID and verifies the ID before cluster writes, including Lease acquisition. See [plan execution](cli-automation-and-recovery.md#execute-an-approved-plan).

Before confirmation, interactive `apply` validates the saved plan and displays its human-readable target, changes, recovery behavior, and full digest. Use `--verbose` for the same plan's redacted details. Confirmation authorizes that exact plan; `apply` does not generate a new one and rechecks live state before direct writes. Inspecting the JSON with `cat`, `jq`, or an editor is optional. Non-interactive or JSON execution requires `--approved-digest DIGEST` or a configured signed policy or CI attestation bound to the same digest. See the [saved-plan execution contract](cli-automation-and-recovery.md#contents-and-execution) for validation and recovery rules.

| Usage | Behavior |
| --- | --- |
| `rhai apply PLAN [--context NAME] [--approved-digest DIGEST] [--output DIR]` | Verify approval. Execute a direct plan without `--output`, or generate a GitOps plan's pinned stages with `--output DIR`. |

For GitOps, `apply` validates the saved plan and approval without contacting the cluster. A direct plan with `--output` or a GitOps plan without `--output` exits `2` before contacting the cluster or writing the destination. GitOps stage Jobs recheck the cluster identity, ownership, and live preconditions before mutation.

For the saved upgrade plan above, interactive review shows the recorded changes again:

```bash
rhai apply upgrade.json --context demo-direct
```

```text
Target           demo-direct · serving-a · 0.1.0-demo.1 → 0.1.0-demo.2
Product          OpenShift AI · api.demo-direct.invalid · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555 · planned
Product profile  openshift-ai
Features         model-serving · retained
Changes          update KServe · retain other selected components
Recovery         in_place · automatic commit after verification closes rollback window
Blockers         none · Technology Preview component refresh
Plan digest      sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Review           [ Back ]    Apply on demo-direct
```

The example applies a plan created with `demo-direct` using another context for the same cluster:

```bash
rhai apply upgrade.json --context ci-direct --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
```

```text
Context          ci-direct
Cluster ID       11111111-2222-4333-8444-555555555555 · matches plan
Release          serving · 0.1.0-demo.2 · revision 2
Platform         ready
Workload         independent inference check passed
```

```bash
rhai apply gitops-plan.json --approved-digest sha256:b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711 --output ./gitops/
```

```text
Output           ./gitops/
Next             Review the configuration in Git, then sync through Argo CD.
```

See the [GitOps execution contract](cli-automation-and-recovery.md#gitops-execution) for stage progression and recovery.

<a id="recover-a-run"></a>

### rhai resume, rhai commit, and rhai rollback

**Usage**

```text
rhai resume [--context NAME] [--run ID]
rhai commit [--context NAME] [--run ID]
rhai rollback [--context NAME] [--run ID]
```

```bash
rhai rollback --context demo-olm-rollback
```

```text
Target           demo-olm-rollback · serving-a
Run              mig-demo-03 · eligible for rollback
Confirm          restore source management? [y/N]
> y
Source           pinned Operator active and verified managing the fixture
Checkpoint       rolled_back
```

The run journal identifies the operation. The CLI checks the recorded plan, checkpoint, recovery class, owner, and live state before presenting or executing an action. It verifies that the selected cluster ID matches the run's recorded ID before recovery writes. An unknown run or ineligible action exits nonzero with the next available action. For GitOps-owned runs, direct the administrator to the owning application and the reviewed Git stage change. The [upgrade recovery contract](cli-automation-and-recovery.md#upgrade-recovery-contract) and [migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints) define the actions available for each operation.

`resume` checks the saved plan digest, durable journal, and live ownership before continuing. For interactive `resume`, `commit`, or `rollback` without `--run`, search the current or selected context for runs with an actionable step for that command. Exclude completed runs, except when cleanup is pending. If exactly one matches, show its context, installation, run ID, and intended action and ask for confirmation. If several match, list them and require `--run`; if discovery is incomplete or none match, stop and explain. An explicit run ID can still be used to repeat a completed action. Non-interactive use requires both `--context` and `--run`. Status prints commands with both values filled in. See the [recovery execution rules](cli-automation-and-recovery.md#retry-or-resume).

### rhai images

**Usage** `rhai images --release REF [--from-olm FILE] --config FILE --registry HOST --output FILE`. Generate an inventory of pinned charts, images, dependencies, and jobs for the selected features and their providers. Use it to prepare the mirror before disconnected preflight. [Mirror preparation walkthrough](cli-walkthrough.md#disconnected-mirror-preparation-and-verification)

```bash
rhai images --release ./release.yaml --config serving.yaml \
  --registry mirror.demo.invalid --output mirror-images.json
```

```text
Inventory        mirror-images.json
Registry         mirror.demo.invalid
```

For disconnected migration, pass a local source inventory with `--from-olm FILE`. It identifies the exact OLM source build and the pinned artifacts required to restore it. Generate the combined inventory offline from the two local records and selected configuration. Label each entry as target, rollback, or both. Inventory generation requires no cluster or registry connection. A release version must resolve from a local catalog; if it is unavailable, supply a local release path.

For a multi-hop path, prepare the mirror for each hop, including its required migration, source, and recovery artifacts. Generate inventories from the pinned release records and verify each hop's artifacts before executing it.

Use `rhai upgrade --dry-run --from-olm FILE --release REF --registry HOST` against the target context to check the prepared mirror. Require the source inventory for disconnected migration and match it to the discovered OLM build. Use the same artifact resolution as `rhai images`. A missing artifact or digest mismatch blocks cutover. Name the artifact, its purpose, expected digest, observed digest (or `missing`), and how to repair the mirror.

<a id="support-bundles"></a>

### rhai support-bundle

**Usage** `rhai support-bundle collect [--context NAME] [--run ID] [--dry-run] [--output FILE]`. Use `--dry-run` to preview the proposed contents and redactions without collecting an archive. With `--dry-run --output FILE`, save the redacted preview as JSON, not an archive. Without `--dry-run`, `--output FILE` is required and writes the redacted archive. If neither is supplied, exit `2` without collecting. Use `rhai support-bundle analyze FILE` to inspect an archive locally.

Collection is limited to the base installation, its installer-managed components and dependencies, and the selected run. It does not discover, identify, or intentionally collect Developer Preview resources or namespaces. This example uses a separate paused run.

```bash
rhai support-bundle collect --context demo-olm --run mig-demo-04 --dry-run
```

```text
Contents         plan, release IDs, checkpoints, events, probe summary
Redaction        credentials and workload data omitted
```

```bash
rhai support-bundle collect --context demo-olm --run mig-demo-04 --dry-run --output bundle-preview.json
```

```text
Preview          bundle-preview.json · redacted JSON
```

```bash
rhai support-bundle collect --context demo-olm --run mig-demo-04 --output run.tar.gz
```

```text
Archive          run.tar.gz
```

```bash
rhai support-bundle analyze run.tar.gz
```

```text
Checkpoint       verified
Finding          run was awaiting commit or rollback when the bundle was collected
```

### rhai version

**Usage** `rhai version`

```bash
rhai version
```

```text
CLI build        0.1.0-demo.2
Artifact versions  plan v1
```

The version output identifies the CLI build and supported artifact versions. Use it to check the binary supplied to an administrator or CI runner.

### rhai completion

**Usage** `rhai completion bash|zsh|fish`. Print a shell completion script without contacting a cluster. For example, enable it in the current zsh session with:

```bash
source <(rhai completion zsh)
```

Complete command and option names and kubeconfig contexts. Suggest product profiles, features, installation IDs, run IDs, and release versions when available from local metadata or bounded, read-only discovery. Completion never prompts or changes cluster state; unavailable data yields no suggestions.

## Shared rules

[Options](#options-and-input-resolution) · [Configuration](#image-overrides-and-hardware-profiles) · [Automation and recovery](#automation-and-recovery) · [Output and exit status](#output-and-exit-status)

### Options and input resolution

<a id="select-a-release-and-preview-changes"></a>
<a id="shared-options"></a>

Shared options apply where relevant to each command. `--release` selects a product release for install, upgrade, and image inventory. `--channel` and `--advisory` filter upgrade discovery.

| Group | Option | Behavior |
| --- | --- | --- |
| Global | `--context NAME` | Select a kubeconfig context. For guided install, supplying this flag skips the context picker. Other guided operations, cluster reads, and saved-plan apply default to the current context. CI planning and non-interactive recovery require an explicit context. Saved plans record the planning context as a display hint and verify the cluster ID at execution. |
| Global | `--format text\|json` | Choose the result format on reporting commands. Text is the default. JSON suppresses prompts. |
| Global | `--verbose`, `-v` | Expand preview, interactive apply review, and status details, including feature packages, providers, component changes, resource differences, and lock scopes. |
| Global | `--timeout DURATION` | Override a cluster operation’s deadline using a Go duration such as `5m`. |
| Global | `--help` | Show command-specific usage, flags, examples, and when writes begin. Works offline. |
| Selection | `--profile ID` | Select a product profile for feature discovery, install, or an OLM handoff. For an installation with a recorded profile, an upgrade must retain it. |
| Release selection | `--release REF` | Select a product version from the configured catalog, or supply an explicit local path to a release bundle or descriptor. A guided connected install starts with its default release. |
| Release selection | `--channel CHANNEL` | For upgrade discovery, limit targets to a release-defined channel such as `stable` or `early-access`. An `early-access` release is still installer-managed and may include Technology Preview components; Developer Preview software is excluded. Non-interactive execution still resolves one immutable product version and release record. |
| Release selection | `--advisory ID` | For upgrade discovery, require a qualified z-stream release that remediates the advisory for the current installation. `--channel` can restrict that discovery. |
| Release selection | `--registry HOST` | Resolve artifacts from a prepared registry for disconnected use. Connected installation is the default. |
| Preview and approval | `--dry-run` | Preview a lifecycle change or support-bundle contents without applying changes or collecting the archive. Add `--output FILE` to save the corresponding preview. |
| Preview and approval | `--output PATH` | For lifecycle commands, save a direct plan, or confirm and generate a GitOps directory. With `--dry-run`, save a plan for either deployer. |
| Preview and approval | `--yes` | Authorize the resolved direct-operation plan without a prompt. Supply all required inputs; checks and recovery boundaries still apply. |
| Preview and approval | `--pause-before-commit` | For an `in_place` upgrade or migration, save the choice to pause at `verified` for a separate commit or rollback. Combine with `--yes` for unattended execution up to that checkpoint. |
| Preview and approval | `--approved-digest DIGEST` | Bind a non-interactive `apply` to the exact reviewed plan. It must match the recomputed canonical digest. Interactive execution may confirm the displayed digest instead. |

Resolve a product version such as `0.1.0-demo.2` through the configured catalog. A local release path must be absolute or begin with `./` or `../` (or the platform's equivalent); report a missing path without falling back to the catalog. Reject other references before catalog lookup and suggest `./` for a bare local filename. Reject ambiguous or unresolved references before writes. Resolve either form to the pinned parent release, promoted variant, and promotion record. Combining `--release` with `--channel` or `--advisory` exits `2` before writes; use those filters to discover a target instead.

For lifecycle commands, `--output FILE` without `--dry-run` saves a direct plan; `--output DIR` generates GitOps stages after confirmation when the target deployer is Argo CD. `--dry-run --output FILE` saves a plan for either deployer. Show the resolved deployer, destination, and artifact type before writing; do not infer the type from the path. Other commands use `--output` for their own artifacts. `--format` controls the result printed to stdout. `--save-config` exports an install selection for reuse.

For install, the profile supplies required and default features. `--enable` adds features to those defaults. An explicit `features` list in config replaces the optional selection; `features: []` requests only required features. For upgrade, start with the installed selection unless config supplies a complete `features` list; for an OLM source, map its settings to the target features first and block unresolved mappings. `--enable` adds features and `--disable` removes installed optional features. Reject unknown feature IDs and conflicting flags: the same feature cannot be both enabled and disabled. If flags and config both specify product or product profile, they must agree; when config contains `features`, each enabled feature must be in the list or required, and each disabled feature must be absent. Resolve required features and transitive dependencies in all cases and show the effective selection in the plan. Export the selected optional features, including selected defaults, but do not record automatically included dependencies as independent user choices.

Resolve each capability requirement to a qualified provider and a declared owner. Preview whether it will be installed, reused, or supplied by the customer and why it is needed. Reusing an existing provider does not transfer ownership. Check remaining consumers and retention rules before changing a shared provider; unknown ownership or incompatible providers block writes with an actionable correction.

#### Image overrides and hardware profiles

Explicit defaults do not create a universal override API. The component contract and selected parent release define the named configuration points that may be changed, their value constraints, and settings that remain immutable for security, ownership, or lifecycle reasons. Unknown names, arbitrary Helm values, protected settings, and out-of-policy values block planning before writes.

For a declared image override, omitted keys retain their current values. An explicit `null` restores the pinned variant digest. On upgrade, carry forward an override only when the target contract still declares it and the exact artifact remains qualified; otherwise block it for review. Reject invalid or unqualified digests. The plan shows the effective and previous digests. Direct cluster changes outside the declared surface are reported as drift and are never silently converted into supported configuration.

Plan hardware profile imports by name, keep identical profiles in place, preview changes to same-name profiles, and wait for the profile API and namespace before import. A failed profile import after the platform becomes ready reports the failed profile separately and provides the retry or replan command. During migration, map supported OLM CSV overrides by name, report which qualified digests carry forward, and preserve existing profiles by default. Block unresolved overrides until the administrator supplies a supported mapping or explicitly selects the release default.

#### Developer Preview boundary

Developer Preview (Experimental) software is delivered outside `rhai`. It is excluded from the feature picker, signed release and installation records, resolved component graph, support verdict, status, doctor, upgrade plans, image inventory, and support bundles. Its presence does not by itself make the managed base installation unsupported. Its delivery mechanism and documentation own installation, removal, and diagnostics.

When a feature reaches Technology Preview and becomes installer-managed, its product release defines the supported entry path. The path may require removing the Developer Preview installation, installing into a new namespace, or an explicitly qualified migration. `rhai` must not infer or silently adopt the existing instance. A name, namespace, API, or ownership conflict may block the plan. The diagnostic identifies the conflicting resource and corrective action without claiming that `rhai` manages or has classified the Developer Preview software.

### Automation and recovery

- <a id="choose-how-to-run-an-operation"></a>[Preview modes](cli-automation-and-recovery.md#choose-how-to-run-an-operation) · <a id="when-a-preview-is-blocked"></a>[Blocked previews](cli-automation-and-recovery.md#when-a-preview-is-blocked)
- <a id="saved-plans-and-ci-workflow"></a>[Saved plans and CI](cli-automation-and-recovery.md#saved-plans-and-ci-workflow) · <a id="contents-and-execution"></a>[Execution](cli-automation-and-recovery.md#contents-and-execution) · <a id="writing-a-plan-for-ci"></a>[CI example](cli-automation-and-recovery.md#writing-a-plan-for-ci) · <a id="stale-plan-example"></a>[Stale plans](cli-automation-and-recovery.md#stale-plan-example)
- <a id="compatibility-and-recovery-contracts"></a>[Compatibility and recovery](cli-automation-and-recovery.md#compatibility-and-recovery-contracts) · <a id="component-compatibility-envelope"></a>[Component compatibility](cli-automation-and-recovery.md#component-compatibility-envelope) · <a id="upgrade-recovery-contract"></a>[Upgrade recovery](cli-automation-and-recovery.md#upgrade-recovery-contract) · <a id="migration-checkpoints"></a>[Migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints)
- <a id="implementation-and-distribution"></a><a id="go-implementation-and-documentation"></a>[Implementation and documentation](cli-automation-and-recovery.md#go-implementation-and-documentation) · <a id="build-and-distribution"></a>[Distribution rationale](../architecture/cli-implementation-language-decision.md#performance-and-binary-distribution)

### Output and exit status

Keep the default preview concise: identify the context, API server, cluster ID, product, product profile, installation, release and variant; summarize selected features, material changes, ownership, dependencies, blockers, recovery boundary, and whether commit is automatic or paused, as applicable. Show the full plan digest at approval. Show required stops, hop boundaries, and warnings when applicable; never hide destructive changes, data-loss risks, or required approvals in details. Use `--verbose` or the guided review's **Details** action to inspect the same plan's component graph, resource differences, retained versions and qualification, artifact digests, and lock scopes. The result shows platform readiness separately from workload verification.

When a concrete next action is known, print a copyable command with the relevant context, installation, and run ID. If no safe command can be determined, explain the next step instead. After saving a plan, suggest using interactive `apply` to review it. CI must supply an independently reviewed digest or trusted attestation; printing a plan digest does not constitute independent approval. Never include secret values in commands.

Install, upgrade (including an OLM handoff), apply, and resume show progress for the stages that actually run, including waits, verification, failures, and available recovery actions. In a terminal, use a live checklist; for redirected output, use plain lines. Progress goes to stderr, preserving stdout for the result. If a client exits, a direct operation may need recovery from its recorded checkpoint; in-cluster Jobs continue independently.

`--format json` writes a single result object to stdout when a result can be produced. Progress and diagnostic text go to stderr. JSON and redirected output use plain text for progress, without spinners, paging, or terminal escape sequences. Invalid command syntax or an early startup failure can exit with only a stderr message. Start with `schemaVersion: 1`. Additive optional fields can be introduced within a version. Consumers should tolerate additional fields and reject unsupported versions. Use structured `reason` and `nextAction` values for automation. `nextCommand` is for operator review.

When a mutation result reports a run, include the full `planDigest` and recorded `approvalMode` in JSON and show them in text. The modes are `interactive`, `cli-yes`, and `external`; their meanings and limits are defined in the [approval record](cli-automation-and-recovery.md#choose-how-to-run-an-operation). A failure before a run starts may have no approval record.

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
| `FEATURE_UNAVAILABLE` | A requested or retained feature is not supported by the target profile or variant. | Choose a supported selection or target and preview again. |
| `PROVIDER_CONFLICT` | A required capability has no permitted compatible provider or its ownership cannot be resolved. | Supply a qualified provider or resolve ownership, then preview again. |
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
