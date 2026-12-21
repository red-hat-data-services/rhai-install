---
title: CLI Walkthrough
status: draft
date: 2026-12-09
role: illustrative, non-normative walkthrough
---

# CLI walkthrough

**Running the code in this repository?** Use the [local mock walkthrough](../../cmd/rhai/README.md) and [generated reference](../../cmd/rhai/reference.md). The mock reads fixtures and cannot verify a real workload.

This document rehearses the proposed [OpenShift AI Model serving pilot](../pilot-proposal.md#selected-pilot-bundles). It illustrates future commands, versions and results. The [CLI interface](cli-interface.md) defines proposed syntax and output. The [automation and recovery contract](cli-automation-and-recovery.md) defines execution and approval.

## How to review this document

Try the quickstart on a resettable pilot environment. For a particular task, jump to its scenario and check the [required inputs](#pilot-test-setup) first. Use the [glossary](../glossary.md) for project terminology.

**Jump to a workflow** · [Quickstart](#quickstart) · [Try the terminal UI](cli-tui.md#start-at-home) · [Status](#start-with-rhai-status) · [Doctor](#diagnose-a-fault-with-rhai-doctor) · [Fresh install](#fresh-direct-install) · [Helm upgrade](#helm-to-helm-upgrade) · [Migrate and commit](#migrate-from-olm-and-commit) · [Resume or roll back](#resume-an-interrupted-run-or-roll-back-before-commit) · [CI](#review-and-apply-from-ci)

## Quickstart

Use a pilot build and a configured kubeconfig. Replace the sample contexts and versions with the ones from the pilot runbook. The examples below are independent starting points.

### Check the CLI and cluster

```bash
rhai version
rhai status --context demo-direct
```

Check the cluster and API server. If discovery fails, [diagnose the failure](#diagnose-a-fault-with-rhai-doctor) before attempting an install. If a run is pending, [inspect its recovery options](#resume-an-interrupted-run-or-roll-back-before-commit). For an existing installation, check its owner and [preview the upgrade](#upgrade-an-installation).

### Install interactively

On an empty cluster, start `rhai --context demo-direct` and choose **Start installation**. Select OpenShift AI if prompted and choose `3.7.0`. For the serving-only rehearsal, keep **Model serving** and clear the other optional defaults. Check the foundation, dependencies, ownership and digest before confirming. Use the [regular-user probe](../pilot-proposal.md#3-prove-the-customer-outcomes) before commit and repeat it after the installer exits.

### Preview or save a plan

For the serving-only install, create `./serving.yaml`. The example release declares `cert-manager` as a shared dependency with a qualified Helm install path. The reset fixture lacks that provider and already has a compatible gateway. This file allows the missing provider install when policy and permissions permit it. The choice applies only to this proposed fixture.

```yaml
product: openshift-ai
featureBundles: [model-serving]
dependencyProvisioning:
  cert-manager: allow-install
```

```bash
rhai install --context demo-direct --product openshift-ai \
  --release 3.7.0 --config ./serving.yaml --dry-run
```

This previews the changes. Replace `--dry-run` with `--output install.json` to save the preview for review. Continue with [independent approval in CI](#review-and-apply-from-ci) or [GitOps stage generation](#gitops-ownership-test) for an Argo CD deployment.

### Upgrade an installation

On a separate fixture with OpenShift AI `3.7.0` managed by Helm, inspect the target and preview the patch.

```bash
rhai status --context demo-helm
rhai upgrade --context demo-helm --release 3.7.1 --dry-run
```

For an OLM source, follow the [handoff rehearsal](#migrate-from-olm-and-commit). A direct in-place upgrade normally commits after verification. To retain the rollback option, select `--pause` when planning. Use the run ID and eligible actions returned by [status](#start-with-rhai-status).

## Pilot test setup

This walkthrough uses model serving as its example workload. Use a pilot CLI build, one agreed OpenShift version, and the fixtures below. The fixture handoff must include the pinned releases, a model deployment command for the regular user, the expected prediction, probe setup, and the reset and fault-injection instructions for the selected cluster. The commands and outputs illustrate the proposed interface. Substitute the contexts, release versions, and run IDs from your environment.

| Scenario | Setup |
| --- | --- |
| Fresh install and Helm upgrade | Start with an empty `demo-direct` context. Select OpenShift AI, install the pinned base candidate (`3.7.0`), then upgrade to the pinned target (`3.7.1`). |
| OLM migration and recovery | Use resettable `demo-olm` and `demo-olm-rollback` contexts with the same `3.7.0` OLM source and a live endpoint. Convert management on that release without changing the workload. Reset the source between commit, resume, and rollback scenarios. |
| Shared workload | Use a lightweight ONNX model, a known-good prediction and an independent probe with a regular-user identity. Set up the probe before installing. Supply the model artifact and required customer-owned inputs. Include Dashboard if the fixture requires it. |

Use the reviewed-plan commands for CI and the selected kubeconfig context for guided runs. The example versions are fixture inputs. The [migration milestone](../pilot-proposal.md#5-exercise-the-openshift-ai-migration-lane) leaves the 3.7 bridge decision open.

## Start with `rhai status`

Check the fixture before choosing an operation.

```bash
rhai status --context demo-direct
```

On the fresh-install fixture, expect a result like this:

```text
Context          demo-direct
Installation     OpenShift AI absent
Next             rhai install --context demo-direct
```

## Diagnose a fault with `rhai doctor`

Check the fresh-install fixture with the first command. Use the second command after the [rollback rehearsal](#resume-an-interrupted-run-or-roll-back-before-commit) has produced a failed run and before rolling it back.

```bash
rhai doctor --context demo-direct
rhai doctor --context demo-olm-rollback --run mig-demo-03
```

Example result from the controlled migration failure:

```text
Target           OpenShift AI · demo-olm-rollback · mig-demo-03
Fault            TARGET_APPLY_FAILED · target chart apply failed
Checkpoint       adopted · ownership handoff recorded
Commit           blocked
Rollback         available
Next             rhai rollback --context demo-olm-rollback --run mig-demo-03
```

For the support rehearsal, use the fixture’s diagnostic identity. Preview and collect a redacted bundle, then analyze it locally.

```bash
run_id='mig-demo-03'
rhai support collect --context demo-olm-rollback --run "$run_id" --dry-run
rhai support collect --context demo-olm-rollback --run "$run_id" \
  --output ./mig-demo-03.tar.gz
rhai support analyze ./mig-demo-03.tar.gz
```

If the analysis confirms the failure and an open rollback window, run the recovery command from the diagnostic result.

## Rehearse the lifecycle

Use the same inference check for fresh install, upgrade, migration, and rollback.

### Fresh direct install

On an existing cluster without OpenShift AI, `rhai status` suggests `rhai install`. Select the demo-direct cluster and keep only Model serving selected. This example uses cert-manager as the missing dependency and reuses a shared gateway. Check the provider ID and version against the pilot fixture. In the guided flow, select **Add to plan** for the qualified Helm provider. Review the complete plan before approving installation. For a customer-owned OLM provider, follow the [administrator handoff](cli-tui.md#resolve-a-missing-provider) instead.

To rehearse the picker and preview without installing, run `rhai install --dry-run`. For the guided installation, run:

```bash
rhai install --release 3.7.0
```

<details>
<summary>Install picker and preview</summary>

Run `rhai`, choose **demo-direct**, check the displayed API server, then choose **Start installation** and `3.7.0`. The direct command opens the same workflow with the release selected. Use `--context demo-direct` to skip the cluster picker. Leave **Model serving** checked and use **Space** to clear **Data science workspaces** and **Model registry and catalog**. Press **Enter** to review the selection and product foundation. [Shared screens and keyboard controls](cli-tui.md#start-at-home)

In review, **Back** is focused. Check the cluster and full plan digest, then select **Install on demo-direct** to confirm. The excerpts below show the review and resulting installation.

```text
Target           OpenShift AI · demo-direct (api.demo-direct.invalid) · 3.7.0 · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Feature bundles  model-serving
Changes          install core, KServe, and pinned cert-manager · reuse shared gateway
Blockers         none
Plan digest      sha256:2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b
Review           [ Back ]    Install on demo-direct

After confirmation
Approval         interactive
Dependencies     cert-manager installed and ready · shared gateway reused
Platform         ready for model serving
Workload         expected prediction returned · running image digests verified
Installation     committed
```

</details>

While the installer waits for verification, run the fixture as a regular user. The verifier checks the prediction and running digests before commit. Repeat the prediction after elevated installer access ends. Include both checks in the demo handoff.

On a reset fixture, withhold the prediction result. The direct command must exit `1` when verification times out, show the run ID and leave the installation uncommitted. Restore the probe and follow the reported recovery action. Check that the run requires fresh evidence before it commits.

Use separate reset fixtures for the dependency checks. Repeat the install with a compatible dependency already present, then with an incompatible version. Confirm the first run reuses the dependency and the second stops before any writes. Repeat with a required customer input missing and check the setup instruction.

### Helm-to-Helm upgrade

Start with Helm candidate `3.7.0` installed on `demo-direct`, model serving enabled, and the fixture model returning the expected prediction. Start the independent probe and record a baseline prediction. Leave the probe running while you upgrade. Run the guided upgrade and select the supported target shown below. In the preview, check that KServe changes and the installed selection carries forward.

```bash
rhai upgrade --context demo-direct
```

<details>
<summary>Upgrade preview and result</summary>

Press **d** for details of direct, transitive, and retained changes.

```text
Choose target    3.7.1
Target           demo-direct · 3.7.0 → 3.7.1
Product          OpenShift AI · api.demo-direct.invalid · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Feature bundles  model-serving · retained
Changes          update KServe · retain other selected components
Recovery         in_place · automatic commit after verification closes rollback window
Blockers         none · Technology Preview component refresh
Plan digest      sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Review           [ Back ]    Upgrade on demo-direct

After confirmation
Run              upg-demo-01 · committed
Approval         interactive
Last committed   3.7.1
Platform         ready
Workload         independent inference check passed
Rollback window  closed
```

</details>

Run the independent workload check before, during, and after the upgrade. Compare deployed artifact digests with the target release record. Record the Helm revisions, workload templates, pod UIDs and cluster events, managed fields, and digests of retained components; the installer must not change them or cause a restart. Verify that the source remains committed until fresh verification passes and the target is committed.

```text
Run              upg-demo-01 · committed
Last committed   3.7.1
Recovery         in_place window closed · use the release contract for post-commit recovery
```

#### Rehearse a multi-hop upgrade

<details>
<summary>Two hops with a background migration gate</summary>

Use a resettable Helm fixture whose pinned release metadata declares `3.7.0 → 3.7.1 → 3.8.0`, with `in_place` recovery for both hops. The fixture must allow the first hop's background migration to run after commit and require its completion before the second hop. Start the independent workload probe and maintain it through both hops. These versions and the path are illustrative; they do not establish a supported release path. Substitute the run IDs returned by the CLI.

Create and review the first hop's plan:

```bash
rhai upgrade --context demo-direct --installation rhoai-default \
  --release 3.8.0 --pause --dry-run --output ./hop-1.json
jq . ./hop-1.json
```

Verify that the plan shows the full path, executes only `3.7.0 → 3.7.1`, and records the background gate. After independently approving its digest, apply the first plan:

```bash
rhai apply ./hop-1.json --approved-digest "$APPROVED_HOP_1_DIGEST"
rhai status --context demo-direct --run upg-demo-11
```

The apply result must reach `verified` and report `upg-demo-11`. Review the passing workload evidence, then commit:

```bash
rhai commit --context demo-direct --run upg-demo-11
rhai status --context demo-direct --run upg-demo-11
```

While the background migration is running, status reports the committed hop and the gate:

```text
Run              upg-demo-11 · committed
Background       data migration running
Next upgrade     STAGE_BLOCKED · data migration must complete
```

Status exits `0` because the read succeeded. A preview of the next hop exits `1` with `STAGE_BLOCKED` and makes no cluster writes:

```bash
rhai upgrade --context demo-direct --installation rhoai-default \
  --release 3.8.0 --dry-run
```

Allow the fixture's background migration to finish and use `rhai status --context demo-direct --run upg-demo-11` to confirm the next upgrade is eligible. Generate a new plan against live state, review its `3.7.1 → 3.8.0` changes, and obtain a separate approval for its digest:

```bash
rhai upgrade --context demo-direct --installation rhoai-default \
  --release 3.8.0 --pause --dry-run --output ./hop-2.json
jq . ./hop-2.json
rhai apply ./hop-2.json --approved-digest "$APPROVED_HOP_2_DIGEST"
```

Confirm the second run reaches `verified`, repeat the workload check, and commit using its reported run ID. Verify that rollback is governed by the second hop's contract and cannot undo the first committed hop.

</details>

#### Rehearse upgrade rollback

On a reset copy of the same fixture, repeat the upgrade with `--pause` as `upg-demo-02`, then roll back before commit:

```bash
rhai rollback --context demo-direct --run upg-demo-02
rhai status --context demo-direct --run upg-demo-02
```

```text
Run              upg-demo-02 · rolled_back
Last committed   3.7.0
Source           pinned controllers active and verified
Workload         independent inference check passed
Data restore     not required
```

Make a controlled configuration change supported by the source release and verify that its controller reconciles it. Repeating rollback must make no additional changes. A candidate passes this rehearsal only if rollback resumes the source release against the live compatible state; restoring a backup is a different `restore` recovery class and does not satisfy the `in_place` result.

#### Component-scoped security update

Repeat the workflow with a qualified z-stream release published for an illustrative security advisory. The advisory resolves an immutable product release; it does not install an arbitrary component build.

```bash
rhai upgrade --context demo-direct --advisory RHSA-DEMO-0001 --dry-run
```

```text
Target           OpenShift AI · 3.7.1 → 3.7.2
Reason           security advisory RHSA-DEMO-0001
Direct change    KServe controller image
Transitive       none
Retained         platform core · shared gateway · all other selected components
Recovery         in_place
Blockers         none
Next             run without --dry-run to review and confirm this z-stream release
```

Apply the z-stream on a reset fixture, verify the remediated digest, exercise the affected workload and integration boundaries, and complete both commit and rollback runs. Prove that retained component Helm revisions, workload templates, digests, and managed fields did not change and that the installer caused no unrelated pod restart. If compatibility resolution adds a CRD, shared service, or dependent component, it must appear under **Transitive** with the constraint that required it; an unexplained extra change fails the rehearsal.

#### Check a withdrawn release

Use the [withdrawal example](../architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) with RHAI Inference `1.2.0` installed. Configure a signed payload that marks it withdrawn with no `fixedVersion`. Run these proposed pilot commands again when the next payload lists a fix.

```bash
rhai product list --product rhai-inference
rhai status --context demo-inference --installation rhai-inference-default
rhai upgrade --context demo-inference --installation rhai-inference-default \
  --advisory EXAMPLE-001 --dry-run
```

| Payload and installation | Expected result |
| --- | --- |
| Withdrawal only | Discovery and status show the risk of model store corruption and advisory `EXAMPLE-001`. Status identifies the consulted payload. The preview reports no fix in this payload and makes no writes. |
| Fix listed but this source or scope is excluded | Report the blocker and remediation. Do not offer the fix or produce an executable plan. |
| `1.2.1` qualified for this installation | Check the installed product digest against `upgradeFrom` and show the `firstStoreWrite` boundary. Interrupt a rehearsal after that write. Recovery must continue `resumeStoreRepair` and verify the workload. |

The withdrawal itself leaves workloads running. On an empty cluster, requesting `1.2.0` must fail with `RELEASE_WITHDRAWN` before writes. Also test a qualified OLM handoff on a separate fixture whose target is now withdrawn. Block conversion before changing either manager, even at the same version. Repeat discovery and status with a mirror from before the withdrawal. Neither can report it. A saved plan pinned to that older payload still uses the rules it recorded.

**Check an installed feature.** RHAI Inference requires serving, so disabling it must fail. For the permitted case, use a separate `demo-withdrawn` fixture with [OpenShift AI `3.8.2`](../architecture/product-composition-and-release-metadata.md#openshift-ai-with-serving-and-workbenches), both optional features enabled and a new payload withdrawing that version. Keep the mixed GPU scope and existing Helm owner. Start with `featureChanges: [enable, disable]` and a storage setting that the input schema allows customers to change for workbenches.

```bash
rhai upgrade --context demo-withdrawn --installation rhoai-default \
  --disable gpu-model-serving --dry-run
```

The plan should show the withdrawal warning and advisory, with workbenches retained. Run the command again without `--dry-run`, confirm the change and verify workbenches. Reset the fixture to the indicated starting point and create a fresh plan for each check. Every permitted change must show the warning before confirmation.

| Starting point | Request | Expected result |
| --- | --- | --- |
| Both features enabled | Change the permitted workbench storage setting with `--config`. | Allow the edit and keep both features. |
| Both features enabled | Combine the same settings edit with `--disable gpu-model-serving`. | Apply both changes in one reviewed plan and verify workbenches. |
| Serving disabled | Run `rhai upgrade` with `--enable gpu-model-serving`. | Allow serving again under the same scope rules. |
| Serving disabled, newer payload with `featureChanges: [disable]` | Repeat the enable request using the newer payload. | Reject before writes. This scope now blocks enabling any optional feature, including serving. |
| Either feature selection | Review and confirm uninstall. | Preserve retained data under the usual removal rules. |

#### Update a runtime at the same product version

This [deferred offer experiment](../pilot-proposal.md#when-to-extend-the-release-model) uses the [mixed GPU example](../architecture/product-composition-and-release-metadata.md#which-runtimes-can-coexist). Start with OpenShift AI `3.8.2`, serving enabled, NVIDIA `2.5.0` and AMD `2.4.0` on AMD64. Resolve the product from snapshot D. The local demo does not implement this fixture. In the [guided upgrade](cli-tui.md#upgrade-and-olm-handoff), keep the product version and choose `vllm-nvidia@2.7.1` for `gpu-model-serving`.

Save this [runtime selection](cli-interface.md#runtime-selections) as `./nvidia.yaml`. The installed feature selection and AMD registration carry forward.

```yaml
product: openshift-ai
runtimeSelections:
  - feature: gpu-model-serving
    name: vllm-nvidia
    version: "2.7.1"
```

Preview the change without a prompt.

```bash
rhai upgrade --context serving-amd64 --installation rhoai-default \
  --release 3.8.2 --config ./nvidia.yaml --dry-run
```

```text
Target           OpenShift AI · 3.8.2 · Apply configuration
Direct change    vllm-nvidia 2.5.0 → 2.7.1
Transitive       none
Retained         KServe 0.15.0 · vllm-amd 2.4.0
Blockers         none
Writes           0
```

Save the same request as a plan for CI.

```bash
rhai upgrade --context serving-amd64 --installation rhoai-default \
  --release 3.8.2 --config ./nvidia.yaml --format json \
  --output ./nvidia-plan.json
```

Check that the saved plan and guided preview show the same update and unchanged peers. The command writes a local plan and makes no cluster changes. Review its scope, applicable rules, digests and recovery boundary before [applying it through the recorded deployer](cli-automation-and-recovery.md#saved-plans-and-ci-workflow).

Probe both predictors as a regular user and check the running image digests. Verify that KServe and AMD keep their revisions. On a separate run, pause before commit and recover the original NVIDIA registration. Repeat the preview with a duplicate NVIDIA entry, then with only separate NVIDIA and AMD scopes. Each must block before writes.

<details>
<summary>Stale plan rehearsal</summary>

Reset the upgrade fixture to the base release, then save and inspect an upgrade plan.

```bash
rhai upgrade --context demo-direct --release 3.7.1 \
  --dry-run --output ./stale-upgrade-plan.json
cat ./stale-upgrade-plan.json
```

Then change the installation settings before applying it. The plan is stale, and the CLI names the change that requires a new review.

Use the digest recorded by the review. The example below abbreviates the separate approval-system handoff as an environment variable.

```bash
rhai apply ./stale-upgrade-plan.json \
  --approved-digest "$APPROVED_PLAN_DIGEST"
```

```text
Apply            blocked · PLAN_STALE
Context          demo-direct (api.demo-direct.invalid)
Changed          model serving configuration has changed since review
Writes           0
Next             rhai upgrade --context demo-direct --release 3.7.1 --dry-run --output ./upgrade-plan.json
```

</details>

#### Add or remove a feature bundle

First preview a fresh install selecting only `optimized-inference` on a clean context with a pinned pilot release. Verify that the plan includes `model-serving` transitively and explains the relationship. On a separate reset fixture with model serving installed, preview adding optimized inference:

```bash
rhai upgrade --context demo-direct --enable optimized-inference --dry-run
```

Check that the plan explains the dependency on model serving and identifies only the components and providers in the qualified change closure. Verify that unrelated qualified releases are retained. To apply the change, run the command without `--dry-run` and confirm the new plan. To preview removing that feature bundle afterward:

```bash
rhai upgrade --context demo-direct --disable optimized-inference --dry-run
```

The preview shows affected workloads, retained model data, and remaining dependency consumers. Verify that model serving and providers it still consumes remain in place.

#### Preview standalone OpenShell adoption

A customer installed the OpenShell Technology Preview with a standalone Helm chart alongside OpenShift AI 3.6. The live pilot [defers standalone adoption](../pilot-proposal.md#explicitly-deferred). In this mock scenario, the 3.7 fixture adopts that release directly into Agent Ops (`agent-ops`). The user selects the bundle and reviews the components supplied by the target release. The same selection applies if a future release adds a runtime companion.

```bash
rhai upgrade --context demo-openshell --release 3.7.0 \
  --enable agent-ops --dry-run
```

Review the standalone OpenShell release, preserved settings and resources, new owner and recovery boundary. Check the [Agent Sandbox provider decision](cli-tui.md#resolve-a-missing-provider) separately. For example, a missing customer-owned OLM provider should lead to administrator instructions and **Retry checks**. Only the local mock simulates creating an OLM Subscription.

To preview the same change in CI when the provider may be absent, save only the provisioning choice in `openshell-adoption.yaml`. With `featureBundles` omitted, `rhai upgrade` starts from the installation's committed requested selection. The `--enable agent-ops` flag adds the bundle to that selection.

```yaml
dependencyProvisioning:
  agent-sandbox-api: allow-install
```

```bash
rhai upgrade --context demo-openshell --release 3.7.0 \
  --enable agent-ops --config ./openshell-adoption.yaml \
  --dry-run --output ./openshell-adoption-plan.json --format json
```

If policy and permissions allow provisioning, the saved plan records the exact provider, owner, and readiness gate alongside the Helm adoption. With the provider absent and the config entry omitted, the unattended preview exits `1` with `DEPENDENCY_PROVISIONING_REQUIRED` when the install would otherwise be allowed. Use `reuse-only` to require an administrator-provided dependency. All previews leave the cluster untouched. [Review and apply from CI](#review-and-apply-from-ci)

#### Upgrade with an unavailable feature bundle

In a separate hypothetical test, install AI pipelines on `3.7.1` and deliberately omit it from a test catalog for `3.8.0`. This tests the blocker without implying a planned removal.

```bash
rhai upgrade --context demo-direct --release 3.8.0 --dry-run
```

```text
Target           OpenShift AI · demo-direct · 3.7.1 → 3.8.0
Changes          current selection includes AI pipelines
Blockers         AI pipelines is unavailable in the target release
Next             choose a release that supports AI pipelines, or revise the selection and review again
Writes           0
```

If the removal is supported, explicitly remove AI pipelines in the same upgrade plan:

```bash
rhai upgrade --context demo-direct --release 3.8.0 \
  --disable ai-pipelines --dry-run
```

Review the effects on workloads, data, and shared providers. The plan blocks if the feature bundle is required or its removal is unsafe.

#### DevOps example with custom component images

For this separate install rehearsal, reset the fixture and prepare the example config and hardware profile directory below. Today DevOps exports the `rhods-operator` CSV, runs an OLM setup and profile restore script, then patches AutoML, AutoRAG, and Pipelines image variables by array position. The proposed CLI uses one configuration for the selected product, its feature bundles, named image overrides, and hardware profile import.

```bash
rhai install --context demo-direct --release 3.7.0-ea.1 --config ./dev-install.yaml
```

On an existing Helm installation, edit the config and run `rhai upgrade --config ./dev-install.yaml` to update the same release.

<details>
<summary>Example configuration, override rules, and profile recovery</summary>

Example `dev-install.yaml`. The candidate version, feature bundle names, configuration keys, and digest placeholders illustrate the proposed interface. The fixture must declare the bundles, their component and dependency mappings, and the named override points. Supply full image digests.

```yaml
product: openshift-ai

featureBundles:
  - model-optimization
  - agentic-ai
  - ai-pipelines

imageOverrides:
  automl: quay.io/opendatahub/odh-automl@sha256:...
  autorag: quay.io/opendatahub/odh-autorag@sha256:...
  pipelines-components: quay.io/opendatahub/odh-pipelines-components@sha256:...

hardwareProfiles:
  importFrom: ./profiles/
```

To rehearse a blocked preview, use valid digests except for the AutoRAG entry. Run the install with the config above. The proposed message is:

```text
Target           OpenShift AI · demo-direct
Blocked          The AutoRAG image digest is incomplete. No cluster changes were made.
Location         dev-install.yaml:10 · imageOverrides.autorag
Fix              Replace the digest with sha256: followed by 64 hexadecimal characters.
Next             Fix the file, then choose Retry checks or Exit.
```

Correct the file and select **Retry checks**. Check that the preview still includes the other two image selections and asks for confirmation before installation.

In a separate run, interrupt profile import after the platform is ready. Run the retry command printed in the result, using the plan path it supplies. See [configuration rules](cli-interface.md#image-overrides-and-hardware-profiles) for overrides and profile preservation.

In the rehearsal, verify the three digests in the workloads that use them. Change one digest and confirm the other two stay pinned. Recover a failed profile import and verify the profile is available without reinstalling healthy components.

</details>

### Migrate from OLM and commit

Complete the [OpenShift AI migration and probe setup](../pilot-proposal.md#5-exercise-the-openshift-ai-migration-lane). Record the request rate, timeout, observation window, and p99 limit from the baseline. Start the independent probe with retries disabled and leave it running through commit or rollback. Use the target suggested by `rhai status` and review the handoff and the resources to preserve.

First reach the transition version through OLM. Use the [mock rehearsal](../../cmd/rhai/README.md#rehearse-olm-handoff-and-recovery) to compare an earlier release, a digest mismatch and a qualified source. Only an explicitly qualified pair within one product minor may proceed. In this pilot example compare every observed workload identity and executable digest with the retained plan inventory. Reject any application workload restart, rollout, configuration or API change, and any control-plane change beyond the qualified certificate and trust changes permitted by [ADR 0010](../adr/0010-standardize-certificate-management.md) and the rolling restarts they require. Management-machinery changes are permitted only through the qualified handoff in [ADR 0005](../adr/0005-same-minor-olm-helm-conversion.md). The proposed command names and example dates are provisional.

```bash
rhai convert --context demo-olm --release 3.7.0
```

<details>
<summary>Migration preview and evidence required for commit</summary>

Press **d** to inspect details such as the required lock scopes.

```text
Target           OpenShift AI · demo-olm (api.demo-olm.invalid) · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Release          3.7.0 · OLM → Helm
Return to OLM    until 2027-06-01 or the next managed Helm change
Feature bundles  model-serving · mapped from source
Changes          hand off the complete installation to its declared target managers
                 preserve CRDs, customer resources, data, and shared services
Commit           automatic after verification · rollback to OLM then requires a new plan
Blockers         none · CRD, gateway, and webhook preflight passed
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Review           [ Back ]    Start handoff on demo-olm

After confirmation
Run              mig-demo-01
Approval         interactive
Cutover          source reconcilers suspended · approved UIDs adopted by target managers
Verification     all selected managers and shared services verified
                 installed component identities and digests retained · resources, data, and webhooks verified
Workload         600 requests during cutover · zero errors, timeouts, resets, or wrong predictions
Latency          p99 41 ms baseline → 49 ms cutover · limit 75 ms
Checkpoint       committed · rollback to OLM requires a new plan
```

</details>

In a new terminal, run `rhai status --context demo-olm` to inspect the result. The following example uses an illustrative source patch.

```text
Run              mig-demo-01
Source           OLM · 3.7.0
Target           release 3.7.0 · declared target managers
Last committed   release 3.7.0 · declared target managers
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Checkpoint       committed · rollback to OLM requires a new plan
```

With the probe still running, inspect the completed run.

```bash
rhai status --context demo-olm --run mig-demo-01
```

```text
Run              mig-demo-01 · committed
Last committed   release 3.7.0 · declared target managers
Management       direct · pinned recovery content retained
Platform         ready
Workload         inference checks passed through verification
Rollback to OLM  new plan required · until 2027-06-01 or the next managed Helm change
```

Check the probe’s final window to confirm continuity through commit. On separate copies of this committed baseline, compare the two choices below.

```bash
rhai rollback --context demo-olm --run mig-demo-01 --dry-run
rhai upgrade --context demo-olm --release 3.7.1 --dry-run
```

On one copy, accept a workload write and run a no-op. Confirm that return remains available, review the reverse handoff and execute it as a new run. Verify the write, original workload digests and OLM reconciliation. On the other copy, check the warning before approving the patch. Confirm that return becomes unavailable when the change starts. Also exercise expiry with no intervening change.

In a separate run, use `--pause`, stop the probe after verification, and let the evidence expire. Confirm commit is blocked and the source management resources remain available for rollback. When fresh probe evidence is available, run the `rhai resume` command printed by `status`. Check that it refreshes the evidence without repeating the handoff and leaves the run awaiting commit or rollback.

### Resume an interrupted run or roll back before commit

In separate runs, interrupt the client and inject a partial apply failure. Use the run ID and checkpoint that `rhai status` reports to choose the recovery command.

<details>
<summary>Resume and rollback rehearsals</summary>

Use the rollback fixture and a reviewed saved plan. Arrange the interruption and fault injection in the fixture.

```bash
rhai convert --context demo-olm-rollback --release 3.7.0 \
  --pause --dry-run --output ./resume-plan.json
```

Review the handoff plan and record its full digest in the approval system, then start the run with that independent binding.

```bash
cat ./resume-plan.json
rhai apply ./resume-plan.json --context demo-olm-rollback --approved-digest "$APPROVED_PLAN_DIGEST"
```

Interrupt the client after adoption. In a new terminal, use `status` to find the run and its recovery commands.

```bash
rhai status --context demo-olm-rollback
```

```text
Context          demo-olm-rollback (api.demo-olm-rollback.invalid)
Run              mig-demo-02
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Approval         external
Checkpoint       adopted
Platform         cutover incomplete
Workload         unverified · migration verification pending
Resume           rhai resume --context demo-olm-rollback --run mig-demo-02
Rollback         rhai rollback --context demo-olm-rollback --run mig-demo-02
```

For this interactive rehearsal, omit the run ID. Confirm that the CLI shows `mig-demo-02` and asks before resuming. In CI, use the full command printed by status.

```bash
rhai resume --context demo-olm-rollback
```

```text
Target           OpenShift AI · demo-olm-rollback · mig-demo-02
Review           [ Back ]    Resume mig-demo-02

After confirmation
Resume           plan and live state rechecked
Locks            installation and shared-dependency Leases reacquired with fresh fencing epochs
Already done     source reconcilers suspended · completed component journal steps retained
Continuing       apply unfinished actions from the pinned target release
Checkpoint       verified · awaiting explicit commit or rollback
```

Reset the fixture to the pinned OLM baseline. Start the probes and inject a partial chart apply failure for `Deployment/kserve-controller-manager` in `redhat-ods-applications`. The failed run does not auto-commit; if resumed, it can commit only after its required checks pass and its plan permits automatic commit.

```bash
rhai convert --context demo-olm-rollback --release 3.7.0 \
  --dry-run --output ./partial-apply-plan.json
```

Review the handoff plan and approve its digest, then start the run.

```bash
cat ./partial-apply-plan.json
rhai apply ./partial-apply-plan.json --context demo-olm-rollback --approved-digest "$APPROVED_PLAN_DIGEST"
```

Inspect the failed run with `rhai status --context demo-olm-rollback --run mig-demo-03`. Compare its recorded fault, affected resource, and eligible next command with the [status example](cli-interface.md#rhai-status). Status does not run additional diagnostics.

Run `rhai doctor --context demo-olm-rollback --run mig-demo-03` when the cause or recovery action needs further investigation. Save the failed checkpoint and probe results, then roll back.

```bash
rhai status --context demo-olm-rollback --run mig-demo-03 --format json
```

The following excerpt highlights the failure and recovery fields. The complete status result also includes the release identities, component details, and recovery contract described in the [status reference](cli-interface.md#rhai-status).

```json
{
  "schemaVersion": 1,
  "context": "demo-olm-rollback",
  "product": "openshift-ai",
  "installationId": "rhoai-default",
  "runId": "mig-demo-03",
  "planDigest": "sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1",
  "approvalMode": "external",
  "sourceRelease": "3.7.0",
  "targetRelease": "3.7.0",
  "committedRelease": "3.7.0",
  "targetInventoryDigest": "sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1",
  "lastActivityTime": "2026-12-08T09:15:00Z",
  "state": "failed",
  "platformReadiness": "unverified",
  "workloadVerification": "unverified",
  "checkpoint": "adopted",
  "reason": "TARGET_APPLY_FAILED",
  "message": "target chart apply failed",
  "affectedResource": {
    "kind": "Deployment",
    "namespace": "redhat-ods-applications",
    "name": "kserve-controller-manager"
  },
  "commitEligible": false,
  "rollbackAvailable": true,
  "nextAction": "rollback",
  "nextCommand": "rhai rollback --context demo-olm-rollback --run mig-demo-03"
}
```

This result comes from a successful status read. The run itself failed, and `nextAction` is `rollback`. See the [exit and output contract](cli-interface.md#output-and-exit-status) for automation.

```bash
rhai rollback --context demo-olm-rollback --run mig-demo-03
rhai status --context demo-olm-rollback --run mig-demo-03
```

```text
Rollback         target writer suspended, adopted objects and metadata restored
Source           pinned Operator active and verified managing the fixture
Preservation     customer resource UIDs and fixture data match baseline
Probe            recovery window · 600 requests · 0 failures · p99 48 ms
Checkpoint       rolled_back
```

Repeat the same rollback command. It should report that the run already rolled back and make no further cluster changes.

Test [Lease loss and takeover](../architecture/installer-architecture.md#lease-loss-and-takeover) in two runs. First, hold a valid Lease and verify that a competing operation reports `OPERATION_IN_PROGRESS` with the scope, holder, run and expiry and makes no workload changes. A runner that detects renewal loss must stop issuing writes and report `LEASE_LOST`.

Then pause a runner **after** its Lease check, delay a Helm write and let the Lease expire. The replacement must wait while the old runner can still write. Let the delayed request complete, stop the old executor and reconcile the actual resource and deployer state. Resume only unfinished steps under the new epochs. Capture the late request, proof of exclusion, journal conflicts and workload observations.

</details>

## Review and apply from CI

Using the `./serving.yaml` from the [quickstart](#preview-or-save-a-plan) on a reset fixture, preview an install without saving a plan. This Bash example pipes the versioned JSON result to `jq`. `pipefail` makes a blocked preview fail the pipeline.

```bash
set -o pipefail
rhai install --context demo-direct --product openshift-ai \
  --config ./serving.yaml --release 3.7.0 --dry-run --format json | jq .
```

A successful preview exits `0`. Missing required non-interactive inputs exit `2`, and a blocked preflight exits `1`. The preview makes no cluster changes and does not save an executable plan.

On reset copies, remove the provisioning entry and expect `DEPENDENCY_PROVISIONING_REQUIRED` when the shared provider is absent and installation is permitted. Then supply a compatible external provider and verify reuse under its existing owner. Neither preview may create resources. Restore the original file and fixture before continuing.

For separate review and application, generate a plan with explicit inputs and stop the job if planning fails:

```bash
set -e
rhai install --context demo-direct --product openshift-ai \
  --config ./serving.yaml --release 3.7.0 --dry-run --output ./install-plan.json
jq . ./install-plan.json
```

After review, the approval system supplies the recorded digest as an independent protected input. The execution job applies the original plan with that digest:

```bash
rhai apply ./install-plan.json --approved-digest "$APPROVED_PLAN_DIGEST" --format json
```

Record the saved plan, independently approved digest, and execution result with the CI artifacts. Check that the prediction and digest results for this run preceded commit. For Argo CD, select `--deployer argocd` and render the plan for review in Git. See the [GitOps rehearsal](#gitops-ownership-test) for commands and the [saved-plan contract](cli-automation-and-recovery.md#saved-plans-and-ci-workflow) for approval rules.

### Check plan portability between contexts

On a reset fixture, save and approve a new install plan with context `demo-direct`. Configure `ci-direct` as another context for the same cluster, `ci-other` for a different cluster, and `ci-no-id` for the target with an identity that cannot read `ClusterVersion`.

First try the plan with `--context ci-other`, then with `--context ci-no-id`. Both attempts must fail before cluster writes, including Lease acquisition. The first reports `CLUSTER_ID_MISMATCH`; the second reports the missing access. Then apply the unchanged plan and approval with the matching context:

```bash
rhai apply ./install-plan.json --context ci-direct \
  --approved-digest "$APPROVED_PLAN_DIGEST"
```

Verify that the CLI reports `ci-direct` and the matching cluster ID, and that the saved plan and its approved digest are unchanged.

### Check the plan artifact when a preview is blocked

On the reset fixture, first save and approve a valid plan at `./install-plan.json`. Introduce an incompatible dependency and repeat the same preview with the same output path. Check that it exits `1`, names the dependency, and that `rhai apply ./install-plan.json --approved-digest "$PREVIOUSLY_APPROVED_PLAN_DIGEST"` cannot execute either a blocked result or the previous plan. Separately, start with an existing plan file and preview a same-release upgrade with settings that already match, using the same output path. Check that the preview exits `0`, replaces the file, changes the digest, invalidates the old approval, and that applying the newly approved plan reports zero changes.

### Migration from a saved plan

Use a reset OLM fixture and keep the independent probe running. This Bash example uses `jq` to capture the actual run ID. Review the saved plan before the apply step.

```bash
set -e
rhai convert --context demo-olm --release 3.7.0 \
  --pause --dry-run --output ./migration-plan.json
cat ./migration-plan.json
```

After review, provide the independently approved digest to the execution job, then apply and inspect this installation-wide run. Keep the plan, approval record, and result with the CI job artifacts.

```bash
set -e
rhai apply ./migration-plan.json --context demo-olm \
  --approved-digest "$APPROVED_PLAN_DIGEST" --format json > migration-result.json
run_id=$(jq -er '.runId' migration-result.json)
rhai status --context demo-olm --run "$run_id" --format json
```

After reviewing aggregate evidence for every selected manager, shared service, preservation check, and workload and deciding to commit, use the run ID from the same artifact. A successful status read alone does not authorize commit. This is one commit for the complete installation; there are no per-component commits.

```bash
set -e
run_id=$(jq -er '.runId' migration-result.json)
rhai commit --context demo-olm --run "$run_id"
```

## Remaining Phase 1 coverage

Use the [GitOps and disconnected checks](../pilot-proposal.md#expanded-qualification) for the disconnected preflight check and conditional end-to-end cases. Run the [diagnosis rehearsal](#diagnose-a-fault-with-rhai-doctor) before rolling back the controlled failure.

<details>
<summary>Example previews and release evidence</summary>

**GitOps preview**

Run `rhai install --context demo-gitops`, choose OpenShift AI if prompted and select model serving, then select **GitOps (Argo CD)**. After sync, check the owner in `rhai status` and compare the charts, values, dependencies, and prediction with the direct install.

```text
Target           OpenShift AI · demo-gitops (api.demo-gitops.invalid) · 3.7.1 · GitOps (Argo CD)
Changes          generate pinned charts, values, and dependency actions for core and model serving
Blockers         none
Plan digest      sha256:b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711
Review           [ Back ]    Generate GitOps configuration

After confirmation
Output           ./gitops/
Next             review Git, initialize the journal, prepare prerequisites, then sync with Argo CD
```

**Disconnected preview**

Run `rhai install --context demo-disconnected`, select **Disconnected**, and provide the prepared mirror or release bundle. Choose OpenShift AI if prompted, then use the same model serving selection.

```text
Target           OpenShift AI · demo-disconnected (api.demo-disconnected.invalid) · 3.7.1 · direct
Changes          install core and model serving from mirror.demo.invalid
Blockers         none · charts, images, dependencies, and jobs verified by digest
Plan digest      sha256:c0dec0dec0dec0dec0dec0dec0dec0dec0dec0dec0dec0dec0dec0dec0dec0de
Review           [ Back ]    Install on demo-disconnected

After confirmation
Platform         ready
Workload         expected prediction returned · running image digests verified
Installation     committed
```

**Modeled z-stream evidence**

Download `zstream-evidence.json` from CI. Use the output to confirm which artifacts carried forward, which components were rebuilt and tested, and which architectures published. Keep the full digests, applicable accelerator results, and the assembled release’s end-to-end run with the demo evidence.

```bash
rhai status --evidence ./zstream-evidence.json
```

Example output with abbreviated digests:

```text
Component   Base image       Target image     Build and test result
Core        sha256:2c0b…     sha256:2c0b…      existing artifact carried forward
KServe      sha256:37ac…     sha256:51de…      rebuilt and component tests passed

Lane        Assembled slice checks      Publication
amd64       integration and E2E pass   3.7.1 published for amd64
arm64       integration pending        pending
```

</details>

<details>
<summary>GitOps and disconnected setup for later Phase 1 checks</summary>

Use separate `demo-gitops` and `demo-disconnected` OpenShift contexts. Make `3.7.1` the default OpenShift AI release for the GitOps rehearsal. Reuse the [serving-only selection](#preview-or-save-a-plan) for the direct and GitOps plans below. Use `./fixtures/release-target.yaml` as the local descriptor that pins the signed payload, product, qualification attachment and scope for the fresh install for mirror preparation and automation. The guided disconnected workflow reads that metadata from the chosen source.

### GitOps ownership test

On the empty GitOps fixture, keep workload sync paused. Choose a plan with `initialize`, `prepare-crds`, `verify` and `commit` steps. Save a direct plan for the ownership check alongside the GitOps plan. Record the direct approval separately as `DIRECT_APPROVED_PLAN_DIGEST`.

```bash
set -e
rhai install --context demo-gitops --release 3.7.1 \
  --config ./serving.yaml --deployer direct --dry-run --output ./pre-sync-direct-plan.json
rhai install --context demo-gitops --release 3.7.1 \
  --config ./serving.yaml --deployer argocd --dry-run --output ./gitops-plan.json
```

Render locally. Confirm that there is no journal or cluster change.

```bash
rhai apply ./gitops-plan.json --render-to ./gitops/
```

**Initialize before sync.** Review the rendered change in Git. From the approved revision use the rendered plan (here `./gitops/plan.json`) and obtain `GITOPS_APPROVED_PLAN_DIGEST` from the review record. The administrator or CI runner supplies its own credentials. Use the management namespace and journal name from the pilot runbook.

```bash
rhai apply ./gitops/plan.json --stage initialize --context demo-gitops \
  --approved-digest "$GITOPS_APPROVED_PLAN_DIGEST"
oc --context demo-gitops -n "$MANAGEMENT_NAMESPACE" get configmap "$RUN_JOURNAL" -o yaml
```

Repeat both commands. Expect the same ConfigMap UID, sequence zero, run ID, plan digest, `external` approval mode and first pending step, with no completed actions. Stop on a mismatch. [Initialization rules](cli-automation-and-recovery.md#gitops-run-initialization)

**Prepare the APIs.** Run the declared CRD work before releasing sync. Repeat the command and verify that the runner reports the completed step without repeating its writes.

```bash
rhai apply ./gitops/plan.json --stage prepare-crds --context demo-gitops \
  --approved-digest "$GITOPS_APPROVED_PLAN_DIGEST"
```

Check that the CRDs are established and the APIs available. Let Argo CD sync the reviewed chart declarations. Check the owning applications, revision, digests and health. Verify that sync preserves the journal and Leases.

```bash
set -e
rhai apply ./gitops/plan.json --stage verify --context demo-gitops \
  --approved-digest "$GITOPS_APPROVED_PLAN_DIGEST"
rhai apply ./gitops/plan.json --stage commit --context demo-gitops \
  --approved-digest "$GITOPS_APPROVED_PLAN_DIGEST"
```

Check that fresh regular-user prediction and running digest results for this run preceded commit. The same [plan approval](cli-interface.md#gitops-lifecycle-steps) covers all four steps.

**Check ownership.** Once Argo CD owns the resources, replay the earlier direct plan against the same cluster. Expect `DEPLOYER_CONFLICT`, the owning Application and no workload or ownership writes.

```bash
rc=0
rhai apply ./pre-sync-direct-plan.json --context demo-gitops \
  --approved-digest "$DIRECT_APPROVED_PLAN_DIGEST" || rc=$?
test "$rc" -eq 1
```

On reset fixtures, try to advance with the wrong application revision and try to sync before CRD preparation completes. Require the runner to block advancement and the customer workflow to hold sync. Interrupt an eligible step and test [recovery](cli-automation-and-recovery.md#gitops-stages-and-recovery), including rollback from an eligible checkpoint. A Git resync alone cannot run administrative steps.

### Disconnected mirror preparation and verification

For a fresh installation, use the local install descriptor and the saved product and bundle selection from planning. Copy the artifacts listed in the resulting inventory to the private registry.

```bash
rhai images --release ./fixtures/release-target.yaml \
  --config ./serving.yaml --registry mirror.demo.invalid \
  --output ./mirror-images.json
```

Run the guided disconnected install with public egress blocked and the pipeline's SBOMs and provenance evidence omitted. Verify the signed payload, compare the inventory with running image digests and check the inference response. On reset copies remove a required artifact, change chart bytes, substitute an unrecognized signature and use a CLI older than `minCliVersion`. Each must stop before mutation and identify the failed check. Record the required artifacts and administrator steps.

For the non-interactive CI variant, use the same prepared source and saved selection. Review the plan before applying it.

```bash
set -e
rhai install --context demo-disconnected \
  --release ./fixtures/release-target.yaml --config ./serving.yaml \
  --registry mirror.demo.invalid --dry-run --output ./mirror-plan.json
cat ./mirror-plan.json
```

After reviewing the inventory and saved plan:

```bash
rhai apply ./mirror-plan.json \
  --approved-digest "$MIRROR_APPROVED_PLAN_DIGEST"
```

</details>

#### Prepare a disconnected runtime update

For the deferred offer experiment, use two reset copies of the [AMD64 serving fixture](#update-a-runtime-at-the-same-product-version). Both request NVIDIA `2.7.1` from snapshot D using the same `./nvidia.yaml`. Keep AMD `2.4.0` and KServe `0.15.0`. Use `serving-amd64` for the default NVIDIA `2.5.0` and `serving-amd64-retired` for retired `2.6.1` installed from C.

On the cluster side, inspect each source before preparing its mirror.

```bash
rhai status --context serving-amd64 --installation rhoai-default --format json
rhai status --context serving-amd64-retired --installation rhoai-default --format json
```

Use the same signed release for both installations. Check the [allowed sources](../architecture/product-composition-and-release-metadata.md#how-to-match-an-installed-source) against each committed product, platform, deployer, features, chart and image digests, registrations and publisher values. Each local descriptor records its own source. Validate site inputs and check the effective configuration against the installation record at preflight. The fixture supplies these two descriptors. The chart labels below stand for the full digests in the inventory.

| Installed NVIDIA | Local descriptor | NVIDIA target chart | NVIDIA rollback-only chart |
| --- | --- | --- | --- |
| `2.5.0` | `./fixtures/from-250.yaml` | `serving-271` | `serving-250` |
| `2.6.1` retired | `./fixtures/from-261.yaml` | `serving-271` | `serving-261` |

Generate both inventories offline. Verify that each includes only its own NVIDIA predecessor for rollback and both unchanged peers for the source and target.

```bash
rhai images --release ./fixtures/from-250.yaml --config ./nvidia.yaml \
  --registry mirror.demo.invalid --output ./images-250.json
rhai images --release ./fixtures/from-261.yaml --config ./nvidia.yaml \
  --registry mirror.demo.invalid --output ./images-261.json
```

Seed a separate mirror for each run. With upstream access blocked, preview the update on the retired source using its matching descriptor.

```bash
rhai upgrade --context serving-amd64-retired --installation rhoai-default \
  --release ./fixtures/from-261.yaml --config ./nvidia.yaml \
  --registry mirror.demo.invalid --pause --output ./update-261.json
```

On the default source, repeat the preview with `serving-amd64`, `./fixtures/from-250.yaml` and a separate output file. For each matching pair, apply the reviewed plan, roll back at the pause before commit and verify the original prediction and running digest.

On reset copies, reject an ambiguous descriptor during inventory generation and an install-only inventory during upgrade preflight. Swap the two descriptors and require preflight to report a source mismatch before writes. Finally, corrupt the rollback-only chart in a disposable mirror after the pause. Recovery must stop before using it. Restore the exact bytes and retry using the same plan and journal.

#### Prepare a disconnected migration and test rollback coverage

For disconnected migration, use the `3.7.0` OLM fixture at `demo-olm-disconnected` and `./fixtures/conversion-target.yaml` pinned to that handoff. Obtain the source inventory for its exact patch. For this serving-only source, save the retained selection as `./conversion.yaml`. Omit the fresh install's provider request. The qualified handoff determines which existing issuers and trust paths must remain available.

```yaml
product: openshift-ai
featureBundles: [model-serving]
```

Generate the combined inventory offline, then stage every artifact in the private mirror.

```bash
rhai images --from-olm ./fixtures/olm-source.yaml --release ./fixtures/conversion-target.yaml \
  --config ./conversion.yaml --registry mirror.demo.invalid --output ./migration-images.json
```

In a disposable mirror, remove the pinned source operator image. With public egress blocked, preview the migration. The example abbreviates the digest for readability.

```bash
rhai convert --dry-run --context demo-olm-disconnected --from-olm ./fixtures/olm-source.yaml --release ./fixtures/conversion-target.yaml --registry mirror.demo.invalid
```

```text
Target           OpenShift AI · demo-olm-disconnected · 3.7.0 · OLM → Helm
Blockers         source operator image unavailable · required for rollback
Expected         mirror.demo.invalid/rhods-operator@sha256:9e41…
Observed         missing
Next             restore the pinned image from migration-images.json and rerun this preview
Writes           0
```

For headless preflight, pass the same inputs with `--dry-run --format json`. The missing rollback artifact is reported in JSON and the command exits `1` without changing the cluster.

Repeat with a mirror entry pointing to a different digest and verify that the blocker prints the observed digest. Restore the pinned artifact and rerun the preview before starting the migration.

## Rehearse with an administrator outside the pod

Give the administrator a tagged release link. Have them download the archive for their OS and architecture, [verify it against `checksums.txt`](../../cmd/rhai/README.md#download-a-build-without-go), extract `rhai` onto `PATH`, and run `rhai version`. Pin the same tag for CI.

On a reset fixture, ask an administrator to install the minimal core and discover an upgrade target without consulting this guide. On the serving fixture, start with `rhai status` and ask the administrator to select OpenShift AI, install model serving, explain the target and dependency choices, and get a prediction as a regular user. Check that cancellation, a stale plan, and unknown installation state never lead to writes. Give DevOps a config with one invalid digest. Using only the CLI output, ask them to find the field, fix it, and reach the preview with the other choices intact. Then rehearse a single-image update and recovery from a failed hardware profile import. In a new terminal, ask the administrator to find an interrupted migration and recover using only the CLI output. Record where they needed help and rerun after fixes.
