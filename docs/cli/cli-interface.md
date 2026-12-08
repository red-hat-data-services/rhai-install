# OpenShift AI CLI interface

Use this specification to implement or integrate with `rhai`. It defines the Go CLI’s command syntax, inputs, state changes, and output guarantees. For end-to-end rehearsals, use the [CLI walkthrough](cli-walkthrough.md).

## Command overview

If you are unsure what is installed or who manages it, run `rhai status`. To install a product for the first time on this cluster, run `rhai install`. The commands below illustrate the proposed interface. Linked task names open the full reference.

| Task | Example command | What happens |
| --- | --- | --- |
| [Inspect the cluster](#rhai-status) | `rhai status` | Shows installations, who manages them, workload verification, and the next available action. Read-only. |
| [Diagnose a fault](#rhai-doctor) | `rhai doctor` | Runs read-only checks and identifies the affected resource and next recovery step when known. |
| [Open the terminal UI](cli-tui.md) | `rhai tui` | Opens a keyboard-driven menu for installation, status, and diagnosis. |
| [Install a product](#install-a-product) | `rhai install` | Choose a product, cluster, and capabilities. Review dependencies and confirm before installation. |
| [Upgrade a Helm release](#rhai-upgrade) | `rhai upgrade --version 0.1.0-demo.2` | Reviews the changes from the installed release to the target and asks for confirmation. |
| [Migrate from OLM](#rhai-migrate) | `rhai migrate --version 0.1.0-demo.2` | Reviews the ownership handoff. After confirmation, runs it and pauses at verification for commit or rollback. |

**Preview and reuse a plan.** Add `--plan` to install, upgrade, or migrate for a preview without cluster writes.

| Task | Example command | What happens |
| --- | --- | --- |
| [Save a plan in a terminal](#choose-how-to-run-an-operation) | `rhai install --plan --output install.json` | Collects the installation choices and saves the resolved plan after preflight passes. |
| [Inspect it](#work-with-a-saved-plan) | `rhai show install.json` | Displays the recorded target and changes locally. |
| [Apply it](#work-with-a-saved-plan) | `rhai apply install.json` | Rechecks the cluster and executes the reviewed direct plan. A stale plan blocks writes. |
| [Render for Argo CD](#work-with-a-saved-plan) | `rhai render gitops-plan.json --output ./gitops/` | Writes pinned configuration from a plan created with `--deployer argocd` for review in Git. |

**Recover a migration.** Copy the context and run ID printed by `rhai status`. The examples below use one illustrative run.

| Task | Example command | What happens |
| --- | --- | --- |
| [Resume](#migration-checkpoints) | `rhai migrate resume --context demo-olm --run mig-demo-01` | Continues from the recorded checkpoint or refreshes verification evidence. |
| [Commit](#migration-checkpoints) | `rhai migrate commit --context demo-olm --run mig-demo-01` | Rechecks a verified handoff, finalizes Helm ownership, and closes the rollback window. |
| [Roll back](#migration-checkpoints) | `rhai migrate rollback --context demo-olm --run mig-demo-01` | Restores OLM management while rollback is available and verifies the workload. |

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

**Terminal.** Run `rhai install`, `rhai upgrade`, or `rhai migrate` to review a plan and confirm before execution. Add `--plan` to stop after review. A terminal preview can still prompt for choices. Add `--output FILE` to write the plan locally without changing the cluster.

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
| One migration | `rhai status --context demo-olm --run mig-demo-01` | Source, target, committed release, checkpoint, and eligible recovery commands. |
| Downloaded CI evidence | `rhai status --evidence zstream-evidence.json` | Component and architecture results from the file. Works offline. |

**For automation.** Exit `0` means the read succeeded, including when a run failed, several installations matched, or nothing is installed. Inspect the reported state and next action before proceeding. An incomplete discovery or unknown run exits `1`. Combining `--evidence` with cluster selectors exits `2`.

```text
$ rhai status --context demo-direct
Target           demo-direct · OpenShift AI · serving-a
Release          serving · namespace redhat-ods-applications · revision 1 · 0.1.0-demo.1
Management       Helm · direct
Platform         ready
Workload         unverified
Next             rhai upgrade --context demo-direct --installation serving-a
```

Cluster discovery uses the current kubeconfig context by default. Filter by product with `--product` or select an active or completed run with `--run`. A run outside the product filter fails lookup. For Helm installations, include the release name, namespace, and revision when known. For a run, include the last recorded activity and checkpoint. Select one matching active run automatically. When several match, list their IDs and installations.

For a migration run, show the pinned OLM source, Helm target, last committed release, checkpoint, and eligible actions together. The source stays the last committed release through verification and rollback. At commit, report the Helm target as committed even if source cleanup is pending. In status JSON, include `sourceRelease`, `targetRelease`, `committedRelease`, and the full `targetInventoryDigest` from the reviewed plan so CI can match this run to its target inventory.

For multiple installations, show each ID with its product, namespace, version, and owner. Suggested installation commands include the context and installation ID. Recovery commands include the context and run ID.

| Discovered state | Next action |
| --- | --- |
| Product absent | Suggest `rhai install` after discovery confirms absence. |
| Discovery incomplete | Report what prevented discovery and how to retry. |
| Helm managed | Suggest a supported upgrade or identify the owning GitOps application. |
| Install or upgrade incomplete | Identify unfinished work and give the retry or replan command. |
| OLM managed | Suggest a supported migration or report the blocker. |
| Migration in progress, interrupted, or verified | Show the checkpoint and the actions available in the [migration checkpoints](#migration-checkpoints). |

**Local evidence.** `rhai status --evidence FILE` reports component digests, rebuild and test results, and publication by architecture. A valid file exits `0` even if it records a failed or pending check. An unreadable or invalid file exits `1`. Cluster selectors are `--context`, `--product`, and `--run`.

```text
$ rhai status --evidence zstream-evidence.json
Publication      amd64 published · arm64 pending
```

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
Next             Run the install again without --plan to review and confirm.
```

Guided install asks for the product, the target kubeconfig context, and then the capabilities. For each available context, show its name and API server. Enter accepts the current context when it is available. If there is no current context, ask for an explicit choice. If none are configured, explain how to configure kubeconfig and stop. The selected context applies to this invocation and its saved plan. Show the context name and API server again in the preview before confirmation. OpenShift AI starts with the minimal core. In a terminal, `--plan` still offers the pickers and exits after the preview. Guided execution asks for confirmation after review. Cancelling leaves the cluster untouched.

The selected product release record declares its capability catalog. Use it for picker choices and for validating `--enable` and saved configurations, including with a disconnected release source. Revalidate the effective selection against the target on upgrade. If a capability is unavailable, name it and the target release, block writes, and offer to revise the selection or choose a compatible release.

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

**Usage** `rhai upgrade [--installation ID] [--version VERSION] [--release FILE] [--config FILE] [--plan [--output FILE]]`.

```text
$ rhai upgrade --context demo-direct --version 0.1.0-demo.2 --plan --output upgrade.json
Target           demo-direct · serving-a · 0.1.0-demo.1 → 0.1.0-demo.2
Changes          update KServe · reuse shared gateway
Blockers         none
Saved            upgrade.json
Review           rhai show upgrade.json
After review     rhai apply upgrade.json
```

| Invocation | Target selection and result |
| --- | --- |
| `rhai upgrade` | In a terminal, choose a supported target release for the installation. If none is available, show the installed version and explain why. |
| `rhai upgrade --config FILE` | Change settings on the installed release. Add a target version or release record to upgrade and change settings together. |
| `rhai upgrade --version VERSION` | Preview the change to the selected release and confirm to execute. Keep installed capabilities unless the administrator changes them. |

Show the installed and target releases as `current → target` in every preview, including a same-release configuration update. Upgrade follows the current owner and directs GitOps-managed changes to the owning application. To select a target, use `--installation ID` from status when several installations match. Interactive use offers a choice. Non-interactive planning requires an explicit context and an unambiguous installation. Specify the target release for a version change or migration.

After execution, report the resulting release, readiness, and workload check. For same-release configuration updates, see [image override rules](#image-overrides-and-hardware-profiles) and the [worked configuration example](cli-walkthrough.md#devops-example-with-custom-component-images). For drift after review, see the [stale plan example](#stale-plan-example).

## rhai migrate

**Usage** `rhai migrate [--installation ID] [--version VERSION] [--release FILE] [--from-olm FILE] [--registry HOST] [--config FILE] [--plan [--output FILE]]`. Discover the OLM source, resolve a supported target, and identify settings that need mapping. When several installations match, choose one in the picker or supply its ID. When supplied together, `--version` and `--release` must identify the same release.

**Terminal.** Confirm the plan to start the ownership handoff. Verification pauses for a separate commit or rollback.

```text
$ rhai migrate --context demo-olm --version 0.1.0-demo.2
Target           demo-olm · pinned OLM source → 0.1.0-demo.2
Changes          hand off approved resources to Helm
Blockers         none
Next             Start handoff and pause after verification? [y/N]
> y
Run              mig-demo-01 · verified
Commit           rhai migrate commit --context demo-olm --run mig-demo-01
Rollback         rhai migrate rollback --context demo-olm --run mig-demo-01
```

**CI.** Preview with an explicit context, an unambiguous installation, and a resolved target. Apply the resulting saved plan to start the handoff. [Saved migration plan example](cli-walkthrough.md#migration-from-a-saved-plan)

### Migration checkpoints

Migration starts with the approved Operator Lifecycle Manager (OLM) source and pinned target. Before cutover, verify that the source operator can be stopped and restored while the workload continues operating and its required resources and applicable webhooks remain available. Establish an independent probe baseline before handoff. Guided `migrate` and `apply` run preparation and cutover internally, record checkpoints on the cluster, and stop after verification.

| What `status` shows | What it means | Available action |
| --- | --- | --- |
| `prepared`, interrupted | The plan and rollback prerequisites were recorded. | Use `rhai migrate resume` to continue. |
| `adopted`, interrupted | Ownership transfer started. | Resume from the checkpoint, or roll back if offered. |
| `failed`, checkpoint `adopted` | Adoption completed before a later step failed. | Diagnose the failing step with `rhai doctor`. Follow the reported recovery command. |
| `verified` | The target applied a change and preservation, webhook, and workload checks passed. | Commit to finalize, roll back while available, or resume to refresh evidence. |
| `committed` | Helm ownership is final. The rollback window has closed. | Repeat commit if source cleanup is pending. |
| `rolled_back` | Source management and the workload have been verified. | Recovery is complete. Repeating rollback makes no further changes. |

This excerpt shows the recovery fields after a partial chart apply. Copy the command for the run you inspected. [Recovery walkthrough](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit)

```text
$ rhai status --context demo-olm-rollback --run mig-demo-03
Run              mig-demo-03 · failed
Checkpoint       adopted
Reason           TARGET_APPLY_FAILED
Rollback         rhai migrate rollback --context demo-olm-rollback --run mig-demo-03
```

`resume` checks the saved plan and live ownership before continuing. With no run ID in an interactive terminal, it uses the current or explicitly selected context. If exactly one run can resume, show its target, run ID, and next action and ask for confirmation. If several match, list their IDs and require a choice via `--run`. Non-interactive resume requires `--context` and `--run`. Commit and rollback always require a run ID and require `--context` in non-interactive use. Status prints commands with both values filled in.

At a verified checkpoint, `resume` rechecks live state and evaluates fresh probe evidence for the same run without repeating cutover or committing. If evidence is missing, stale, or failing, report the blocker and the available next actions. A failed run retains the last successful checkpoint and reports rollback availability separately. While rollback is available, restore the pinned source manager, verify resource preservation, and repeat the workload check.

`commit` requires a verified run and fresh, passing probe evidence for the same run and workload. The probe runner records the workload identity, timestamps, observed outcomes, and measurements used to evaluate the plan’s thresholds. For an inference endpoint these include the endpoint identity, request and error counts, and latency. Commit checks that evidence against the agreed thresholds, rechecks live ownership and health, then records the commit point before retiring source management resources. A failure before the commit point leaves rollback available if live state permits it. Following the commit point, a repeated commit can retry only unfinished source cleanup. Keep the independent probe running through commit or completed rollback and record the final observation window.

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
  "checkpoint": "verified",
  "commitEligible": true,
  "rollbackAvailable": true
}
```

Exit `0` here means verification passed. The operator still decides whether to commit or roll back. Commit rechecks the evidence at execution time.

## Work with a saved plan

`show` reads a local plan. Passing a direct plan to `apply` authorizes cluster changes immediately after its live checks pass. For an Argo CD plan, `render` writes files for review in Git.

| Usage | Behavior |
| --- | --- |
| `rhai show PLAN [--format text\|json]` | Inspect the recorded changes locally. |
| `rhai apply PLAN` | Approve and execute the recorded direct operation against its pinned cluster. |
| `rhai render PLAN --output DIR` | Write a GitOps plan’s pinned configuration to disk for review in Git and sync through Argo CD. |

```text
$ rhai show upgrade.json
Target           demo-direct · serving-a · 0.1.0-demo.1 → 0.1.0-demo.2
Changes          update Deployment/kserve-controller-manager in redhat-ods-applications
                 keep the existing gateway and core image
Blockers         none at planning time
Next             rhai apply upgrade.json

$ rhai apply upgrade.json
Release          serving · 0.1.0-demo.2 · revision 2
Platform         ready
Workload         independent inference check passed
```

```text
$ rhai render gitops-plan.json --output ./gitops/
Output           ./gitops/
Next             Review the configuration in Git, then sync through Argo CD.
```

### Stale plan example

A stale plan instead produces a blocked result and exit `1`:

```text
$ rhai apply upgrade.json
Blocked          PLAN_STALE · model-serving configuration changed after review
Cluster writes   0
Next             rhai upgrade --context demo-direct --installation serving-a --version 0.1.0-demo.2 --plan --output upgrade.json
```

Guided commands and automation use the same planner and executor. Planning discovers live state and records the proposed changes. Plan files include references to secrets and omit their values.

Use `--plan` without `--output` for a read-only preview. With `--plan --output FILE`, the CLI saves the plan and prints the next commands using the actual filename. For example, after saving a direct upgrade plan as `upgrade.json`, print `Review: rhai show upgrade.json` and `Apply after review: rhai apply upgrade.json`. For a GitOps plan, print the render command in place of apply. Guided execution shows the plan inline before confirmation. If execution stops partway, the result and subsequent status read identify the existing run or saved plan needed for recovery.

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

After approval, pass that same artifact to the execution job. Passing the file to `apply` authorizes the direct operation. The CLI rechecks the recorded target and live state before changing the installation. [CI walkthrough](cli-walkthrough.md#review-and-apply-from-ci)

```bash
rhai apply install.json --format json
```

A successful preview exits `0`, including when the change set is empty. With `--output`, a successful empty plan replaces the previous artifact and applies as a no-op. A blocked preview exits `1` and reports the blocker. With `--output FILE`, treat the destination as belonging to this planning attempt. Before preflight, invalidate any previous executable plan there. Reject an unrelated existing file without modifying it. Publish the complete new plan atomically only on success. On a blocked preview, the path must be absent or contain a non-executable blocked result that `apply` rejects. If the destination cannot be invalidated, stop immediately with a file error. In that case, the old file may still exist and the caller must discard it. CI must check the planner’s exit status before passing the artifact to another job. Use distinct paths for concurrent planning attempts.

### Contents and execution

A plan is a versioned `rhai` artifact. It records the operation and deployer, selected product and installation, kubeconfig context and cluster identity, source and target releases, pinned charts and image digests, normalized inputs, current owner and relevant state, proposed resource actions, and verification criteria. Include dependency installs, compatible dependencies to reuse, and customer inputs. For migration, also record the ownership handoff, resources to preserve, checkpoints, and rollback prerequisites.

`show` can inspect a plan even if the cluster is unreachable. Its JSON output is for review and uses the public output schema. Automation should execute the original saved plan artifact. Plans with blocked checks are ineligible for execution. An incompatible dependency diagnostic includes observed and supported versions, the owner when known, and the resolution. Missing permissions or customer inputs identify the affected check and the action required.

Show the effective selection and a summary of planned resource changes. Identify affected resources by kind, namespace when applicable, and name. For updates, show the relevant before and after values with secrets redacted. Mark a plan with no changes explicitly so operators and CI can distinguish it from a blocked plan.

Passing a saved plan to `apply` approves the recorded actions. The plan determines the operation, product, release, configuration, and deployer. `apply` accepts runtime controls such as `--timeout` and `--format`. Before changes, acquire the relevant write lock and recheck context resolution, cluster identity, current owner, permissions, artifacts, and relevant state. Block a stale plan before workload or ownership writes and print the exact command to replan. Check the current deployer before reporting other drift. When Argo CD owns the resources targeted by a direct plan, report `DEPLOYER_CONFLICT` and identify the owning application. Coordinate operations that touch the same installation or shared dependency.

If a conflicting operation holds the lock, report `OPERATION_IN_PROGRESS` without starting another write. Identify the active operation and run ID when available, and tell the administrator which `rhai status` command to run.

An interrupted or partial apply reports completed and pending actions. Reapplying an install or upgrade plan rechecks recorded progress against live state and retries unfinished actions if the plan still applies. If unrelated drift invalidates the remaining work, require a new plan. When migration execution creates or finds a run, include its run ID in the result (`runId` in JSON). Once a migration run exists for the plan, reapplying the plan reports the existing run and its next action. Use `migrate resume` to continue it. A repeated successful apply reports completion without changing the cluster.

See [review and apply from CI](cli-walkthrough.md#review-and-apply-from-ci) for an end-to-end example.

For GitOps, select `--deployer argocd` while planning, inspect the plan, and pass it to `rhai render`. The plan selects the render format. `apply` accepts direct plans, and `render` accepts GitOps plans. Review the generated configuration in Git before syncing. For a disconnected operation, use a pinned release record and prepared registry. Preflight checks the selected dependency and job artifacts by digest, including the source and rollback artifacts when planning a disconnected migration.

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

These options apply to install, upgrade, and migrate.

| Option | Behavior |
| --- | --- |
| `--version VERSION` | Select a release of the chosen product. A guided connected install starts with its default release. |
| `--release FILE` | Use a pinned release record from a prepared source. If a version is also supplied, both must identify the same release. |
| `--registry HOST` | Resolve artifacts from a prepared registry for disconnected use. Connected installation is the default. |
| `--plan [--output FILE]` | Preview without cluster writes. Add an output path to save the plan. These operations accept `--output` only with `--plan`. CI and JSON mode use this path to plan without prompts. |

### Shared options

| Option | Behavior |
| --- | --- |
| `--context NAME` | Select a kubeconfig context. For guided install, supplying this flag skips the context picker. Other guided operations and cluster reads default to the current context. CI planning requires an explicit context. Saved plans carry their context. |
| `--format text\|json` | Choose the result format on reporting commands. Text is the default. JSON suppresses prompts. |
| `--timeout DURATION` | Override a cluster operation’s deadline using a Go duration such as `5m`. |
| `--help` | Show command-specific usage, flags, examples, and when writes begin. Works offline. |

### Image overrides and hardware profiles

For image overrides, omitted keys retain their current values. An explicit `null` restores the pinned release digest. On upgrade, carry forward supported overrides and block unresolved ones for review. Reject invalid digests. The plan shows the effective and previous digests. Plan hardware profile imports by name, keep identical profiles in place, preview changes to same-name profiles, and wait for the profile API and namespace before import. A failed profile import after the platform becomes ready reports the failed profile separately and provides the retry or replan command. During migration, map supported OLM CSV overrides by name, report which digests carry forward, and preserve existing profiles by default. Block unresolved overrides until the administrator supplies a mapping or explicitly selects the release default.

## Output and exit status

Human-readable plans use **Target**, **Changes**, **Blockers**, and **Next**. The result shows platform readiness separately from workload verification. Successful installation can therefore report a ready platform while a regular user still needs to verify the selected workload.

`--format json` writes a single result object to stdout when a result can be produced. Progress and diagnostic text go to stderr. JSON and redirected output use plain text for progress, without spinners, paging, or terminal escape sequences. Invalid command syntax or an early startup failure can exit with only a stderr message. Start with `schemaVersion: 1`. Additive optional fields can be introduced within a version. Consumers should tolerate additional fields and reject unsupported versions. Use structured `reason` and `nextAction` values for automation. `nextCommand` is for operator review.

| Exit | Meaning |
| --- | --- |
| `0` | Command succeeded. A successful `status` read can report a failed run. `show` can successfully inspect a blocked result. A successful preview with zero changes also exits zero. |
| `1` | Operation blocked, failed, timed out, or could not complete discovery. `doctor` uses this code when it detects a fault. |
| `2` | Invalid command usage, flag, or combination of arguments. |

See the [failed migration example](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit) for a status result in JSON.

Use `PLAN_STALE` when live state invalidates a reviewed plan, `DEPLOYER_CONFLICT` for an ownership mismatch, and `TARGET_APPLY_FAILED` for failed target application during migration.

## Go implementation and documentation

Use one command definition for flag validation, usage, and help. Cobra is the proposed Go command library. Use the command overview’s task groups in root help, with additional utilities under advanced commands. Generate a Markdown reference from the command tree and publish it with the corresponding CLI release. Keep the walkthrough for administrator workflows and this spec for behavior that generated help cannot capture. Define typed Go results and publish versioned JSON schemas when the plan and output contracts stabilize.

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
