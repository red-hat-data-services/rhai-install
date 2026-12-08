# OpenShift AI Transition to Helm

## Objective

Phase 1 will deliver a working Helm and CLI variant of OpenShift AI in isolated repositories or branches. The pilot will test fresh installation, a Helm-to-Helm upgrade, and direct migration from Operator Lifecycle Manager (OLM) on an existing OpenShift cluster. Existing workloads must continue operating through the handoff. Administrators can roll back until they commit the migration. Phase 2 covers product integration and release qualification.

## What we can reuse from Forge

Start with the release inventory. A reviewed record that maps each pinned artifact to its consumers gives chart authors, release engineering, and administrators a common basis for rendering charts, publishing builds, preparing mirrors, and checking what reached the cluster.

| Practice | Forge evidence | Application to OpenShift AI |
| --- | --- | --- |
| Chart ownership | Forge separates shared platform services from workspace resources and pins subchart dependencies. [Platform chart](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/charts/forge-platform/Chart.yaml) · [Workspace chart](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/charts/openshell-saw/Chart.yaml) | For each chart, identify the resources it creates, adopts, or reuses, who reconciles them, and which must survive rollback. Include shared CRDs and webhooks. |
| Incremental releases | Each inventory maps image digests to consumers. A single-package update carries the other digests forward. [Release inventories](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/releases/tag-inventories/README.md) | Compare two candidates that differ by one component. Verify chart and image digests against the rendered manifests and running installation. |
| Disconnected recovery | Forge detects missing images and mirror tags that resolve to an unexpected digest. [Mirror tests](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/tests/test_release_mirror_guard.py) | Include hook and job dependencies in the target inventory. For migration, include pinned source restoration artifacts and check both inventories before cutover. |
| Applied state and concurrency | Forge records the deployed release on the cluster and uses compare-and-swap to detect stale configuration writes. [Operating model](https://special-carnival-gw9n3rg.pages.github.io/DESIGN.html#operating) · [Deployed-record tests](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/tests/test_forge_release_record.py) | Track the last committed release separately from the active migration checkpoint so administrators can see whether commit or rollback is available. |
| Qualification | Forge runs end-to-end checks against an existing installation. [Qualification workflow](https://github.com/rh-forge/forge-saw/blob/6d60ccbce38fd6c88f5ee69c19055d01d0a652e0/.github/workflows/e2e-existing-deployment.yml) | Run an independent, component-appropriate workload check across each lifecycle operation. Keep it running while management changes. |

## Shared Release Record and Test Workload

Use the same versioned release-record format for all three journeys. Select a representative workload, define a user operation with an observable outcome, and exercise it across installation, upgrade, and migration. Include existing customer resources and settings in the OLM fixture.

For example, a model-serving fixture could use OpenShift AI core, KServe, and an existing `InferenceService` serving a lightweight CPU-based ONNX model. Its workload check compares the response with a known prediction. An incremental release could update the KServe image, retain the core digest, and verify both deployed digests before repeating the check.

The proposed migration starts from OpenShift AI 3.6 and targets the isolated variant intended for the 3.7 transition. Record the exact source patch, OpenShift version, and workload fixture with each test result.

## Fresh Installation

The CLI asks which product to install first. For OpenShift AI, it offers a minimal default and lets administrators add capabilities such as model serving. It resolves the full dependency chain and installs required software at tested versions. Administrators can save the selection for CI, repeat installs, and GitOps. [Release-specific component selection](cli/cli-interface.md#install-a-product)

Before applying changes, the CLI previews the target cluster, selected components, dependencies it will install, compatible services it will reuse, required permissions, and customer inputs. An incompatible dependency stops the run before any changes and produces instructions for resolving the issue.

- Select a capability and let the installer bring in at least one named dependency that starts absent. Complete the install without manually adding any required software dependencies.
- In separate runs, verify reuse of a compatible shared dependency and an actionable preflight result for an incompatible version.
- Have a regular user run the selected workload and verify the expected result after the installation identity’s elevated access ends.

## Helm Upgrade

Install an earlier Helm candidate and upgrade it to the target using pinned release records. Verify the deployed artifact versions and run the shared workload check before, during, and after the upgrade.

## Migration from OLM

Start with a disposable fixture. Prove that the source operator can be stopped and restored while the workload continues operating and its required resources and applicable admission and conversion webhooks remain available. After restoring the source operator, request a controlled change and observe it reconcile the resource. Proceed to full cutover only after this experiment passes. Record who owns each resource, which resources must survive, and what the source operator needs to resume management.

### Migration Acceptance Criteria

- **Workload continuity.** Start an independent workload check before handoff and keep it running through commit or completed rollback. Every observed operation must produce its expected result. Record the baseline, observation window, and workload-specific thresholds before testing. For the model-serving example, disable retries, set the request rate, timeout, and p99 latency limit, and count errors, resets, timeouts, and incorrect predictions as failures.
- **Resource preservation.** Compare pre- and post-migration inventories for in-scope CRDs, custom resources, settings, and fixture data. Automatically migrate one known breaking configuration change and verify the result.
- **Commit.** Verify that the new manager can apply a change, then commit the migration explicitly.
- **Rollback and recovery.** In separate runs, inject a failure after ownership begins to change and demonstrate rollback to source management while the workload continues operating. After rollback, verify that the source operator reconciles a controlled change. In the interruption run, resume from the recorded checkpoint on a clean runner and verify that a competing apply cannot advance the checkpoint or overwrite the reviewed configuration. [Migration status](cli/cli-interface.md#rhai-status)

## Prerequisites and Ownership

The installer owns software dependency setup within the agreed scope. The cluster team supplies the existing OpenShift cluster and agreed customer-owned infrastructure.

| Area | What must be ready |
| --- | --- |
| Cluster and access | OpenShift version verified for the source and target, sufficient workload capacity, a configured identity provider, a permitted installer or CI identity, and a regular user identity. |
| Release artifacts | Reproducible CLI build, pinned Helm charts and image digests, a versioned release record, and the source artifacts needed to restore the OLM fixture. |
| Workload and dependencies | A representative workload, its runtime and test inputs, an expected outcome, and an independent way to observe it. Record each dependency’s owner, tested version, and expected installer action. Identify customer-provided services and credentials. |
| Test environments | Resettable cluster fixtures for fresh install, Helm upgrade, and OLM migration and recovery, plus a CI runner with cluster access. |

Use the published 3.5 documentation as a baseline and verify exact requirements for the selected source and pilot target. [Installation requirements](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/installing_and_uninstalling_openshift_ai_self-managed/installing-and-deploying-openshift-ai_install) · [Model deployment prerequisites](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/deploying_models/deploying_models)

## Deployment and release acceptance criteria

| Check | Passing result |
| --- | --- |
| Disconnected fresh install | With public egress blocked, the saved component selection installs from a trusted private mirror and the workload check passes. The inventory accounts for charts, images, dependencies, and jobs. Record the artifacts and administrator steps alongside those required by the current workflow. [Mirror inventory](cli/cli-interface.md#rhai-images) |
| Argo CD fresh install | Argo CD syncs the same pinned charts and values used for a direct install with the same selection. The workload check passes. A subsequent direct apply identifies the owning Argo CD application and makes zero writes. [GitOps ownership test](cli/cli-walkthrough.md#gitops-ownership-test) |
| CI and incremental releases | CI can repeat the install, upgrade, and migration playbooks. For a z-stream candidate, the release record shows which components were rebuilt and tested and which retained their digests. Integration and end-to-end results identify the versions, platforms, configurations, architectures, and accelerators exercised. A passing architecture can publish while another is pending. |
| Diagnosis and independent rehearsal | After an injected failure, an administrator can use `rhai doctor` to identify the last completed step, rollback availability, and the next recovery command. The redacted support bundle contains the evidence for that diagnosis. Each deliverable includes a working command and a link to its demo. An administrator outside the pilot team can repeat the documented workflow. [Diagnosis walkthrough](cli/cli-walkthrough.md#diagnose-a-fault-with-rhai-doctor) |

### Migration in disconnected and GitOps environments

- **Disconnected.** Preflight must block cutover when a source restoration artifact is missing or has the wrong digest. Verify that the OLM operator still manages the workload after the rejection. If disconnected customers are expected to migrate to 3.7, also run the migration and rollback cases with public egress blocked and the source and target artifacts available in the mirror. [Disconnected migration rehearsal](cli/cli-walkthrough.md#prepare-a-disconnected-migration-and-test-rollback-coverage)
- **GitOps.** When the pilot covers an OLM installation already managed through GitOps, demonstrate the Git change that transfers management and verify which reconciler owns the live resources. In the rollback run, verify that Git and the cluster both return to the source configuration.

## Demo sequence

1. **Fresh install.** Start on an OpenShift cluster without OpenShift AI. Select a capability, review the plan, and show the installer adding a missing dependency. The demo ends when a regular user completes the workload check after elevated installer access ends.
2. **Helm-to-Helm upgrade.** Start with the earlier Helm candidate already installed and the workload running. Record the workload baseline, preview the changes, and upgrade to the pinned target candidate. Verify that the deployed digests match the target release record and that the workload check passes before, during, and after the upgrade.
3. **Reversible OLM handoff.** Switch to a disposable OLM installation. Establish the workload baseline, pause and restore the operator, then make a change and observe it reconcile. Keep the workload check running. Proceed to migration once this check passes.
4. **Migration and commit.** Migrate the OLM installation to Helm. At the verified checkpoint, show who manages the resources and which actions are available. Commit, then show the workload trace, resource inventory, and final owner.
5. **Rollback and resume.** In one run, diagnose an injected failure and roll back before commit. In a separate run, resume an interrupted migration from its recorded checkpoint. Show the workload trace, resource inventory, and ownership after each recovery.

For the acceptance review, use the recorded mirror and Argo CD runs, CI results by architecture, and independent rehearsal results. Include end-to-end migration results for the environments covered by the pilot.
