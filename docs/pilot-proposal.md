# OpenShift AI Deployment and Migration Pilot Proposal

## Objective

Phase 1 will deliver a working Helm and CLI variant of OpenShift AI in isolated repositories or branches. The pilot will test fresh installation, a Helm-to-Helm upgrade, and direct migration from Operator Lifecycle Manager (OLM) on an existing OpenShift cluster. The migration must keep inference available and support rollback before commit. Phase 2 covers product integration and release qualification.

## Shared Release Record and Test Workload

Use the same versioned release-record format and user-facing workload check for all three journeys. The proposed fixture uses a minimal OpenShift AI core, KServe, and a lightweight CPU-based ONNX model. The OLM fixture starts with a live inference endpoint, an existing InferenceService, and representative customer resources and settings.

The proposed migration starts from OpenShift AI 3.6 and targets the isolated variant intended for the 3.7 transition. The pilot pod will confirm the fixture, exact source patch, and OpenShift version with Quality Engineering (QE) and Support.

## Fresh Installation

The CLI asks which product to install first. For OpenShift AI, it offers a minimal default and lets administrators add capabilities such as model serving. It resolves the full dependency chain and installs required software at tested versions. Administrators can save the selection for CI, repeat installs, and GitOps. [CLI interface](cli/cli-interface.md)

Before applying changes, the CLI previews the target cluster, selected components, dependencies it will install, compatible services it will reuse, required permissions, and customer inputs. An incompatible dependency stops the run before any changes and produces instructions for resolving the issue.

- Enable model serving and let the installer bring in at least one named dependency that starts absent. Complete the install without manually adding any required software dependencies.
- In separate runs, verify reuse of a compatible shared dependency and an actionable preflight result for an incompatible version.
- Have a regular user deploy the model and receive a correct prediction. Verify the workload after the installation identity’s elevated access ends.

## Helm Upgrade

Install an earlier Helm candidate and upgrade it to the target using pinned release records. Verify the deployed artifact versions and run the shared workload check before, during, and after the upgrade.

## Migration from OLM

Start with a disposable fixture. Prove that the source operator can be stopped and restored while inference, applicable admission and conversion webhooks, and required resources remain available. Proceed to full cutover only after this experiment passes. Record who owns each resource, which resources must survive, and what the source operator needs to resume management.

### Migration Acceptance Criteria

- **Workload continuity.** Run an independent client with retries disabled from before handoff through verified commit or completed rollback. Require zero errors, timeouts, connection resets, or incorrect predictions. Use a measured baseline to set the request rate, timeout, observation window, and p99 latency threshold before testing.
- **Resource preservation.** Compare pre- and post-migration inventories for in-scope CRDs, custom resources, settings, and fixture data. Automatically migrate one known breaking configuration change and verify the result.
- **Commit.** Verify that the new manager can apply a change, then commit the migration explicitly.
- **Rollback and recovery.** In separate runs, inject a failure after ownership begins to change and demonstrate rollback to source management while inference continues. Interrupt a run and demonstrate resumption from a recorded checkpoint.

## Prerequisites and Ownership

The installer owns software dependency setup within the agreed scope. The cluster team supplies the existing OpenShift cluster and agreed customer-owned infrastructure.

| Area | What must be ready |
| --- | --- |
| Cluster and access | OpenShift version verified for the source and target, sufficient workload capacity, a configured identity provider, a permitted installer or CI identity, and a regular user identity. |
| Release artifacts | Reproducible CLI build, pinned Helm charts and image digests, a versioned release record, and the source artifacts needed to restore the OLM fixture. |
| Workload and dependencies | Selected serving mode and runtime, test model, reachable model source, and independent probe client. Record each dependency’s owner, tested version, and expected installer action. Identify customer-provided services and credentials. |
| Test environments | Resettable cluster fixtures for fresh install, Helm upgrade, and OLM migration and recovery, plus a CI runner with cluster access. |

Use the published 3.5 documentation as a baseline and verify exact requirements for the selected source and pilot target. [Installation requirements](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/installing_and_uninstalling_openshift_ai_self-managed/installing-and-deploying-openshift-ai_install) · [Model deployment prerequisites](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/deploying_models/deploying_models)

## Additional Phase 1 Acceptance

- **Disconnected installation.** Use a trusted private registry and an isolated network. Generate a mirror inventory from the saved component selection, including dependency and job artifacts. Block public egress, install, verify the workload, and compare administrator steps and required artifacts with the current workflow. Require end-to-end disconnected migration if disconnected customers are expected to migrate to 3.7.
- **GitOps.** Install with Argo CD using the same resolved charts and values as direct installation. Verify that direct apply stops when Argo CD owns the resources. If migration from GitOps-managed OLM is a Phase 1 requirement, demonstrate the repository change, ownership handoff, and rollback in Git and on the cluster.
- **CI and incremental releases.** Run repeatable playbooks and define the test matrix for versions, platforms, configurations, architectures, and accelerators. Demonstrate a z-stream release that rebuilds and component-tests only changed components, carries forward unchanged digests, and publishes independently by architecture. Run applicable integration and end-to-end checks on the assembled release.
- **Diagnostics and reproducibility.** Use `rhai doctor` on a controlled failure to show the last completed migration step, whether rollback is available, and the next recovery command. Confirm the diagnosis with a redacted support bundle. Publish a link, working command, and demo per deliverable. Have someone outside the pod rehearse the workflow. [Diagnosis walkthrough](cli/cli-walkthrough.md#diagnose-a-fault-with-rhai-doctor)

## Demo Sequence

1. **First demo.** Show the live OLM fixture, the independent inference baseline, and the reversible operator handoff. Preview the fresh install with selected components and resolved dependencies.
2. **Fresh install and upgrade.** Show automatic installation of the named dependency, a correct prediction from a model deployed by a regular user, and a Helm upgrade using the same workload.
3. **Migration and rollback.** Show a live migration through explicit commit. In separate runs, show rollback after a controlled failure and recovery from an interrupted step. Present inference measurements and inventory checks.
4. **Phase 1 acceptance.** Show the agreed GitOps and disconnected cases, CI and incremental z-stream results, and the outside-pod rehearsal.

## Decisions for the Initial Pod Sync

- Confirm the source and target builds, OpenShift version, workload, minimal core, and the named installer-managed dependency.
- Agree on the continuity thresholds, breaking configuration change, migration commit point, and which GitOps and disconnected migration cases are required.
- Assign owners for the architecture draft, fresh-install experience, OLM handoff experiment, playbooks and CI, and demo evidence.
- Confirm the CLI repository, Go toolchain, pilot distribution channel, and installation steps.
