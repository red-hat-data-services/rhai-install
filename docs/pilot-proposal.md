---
title: OpenShift AI Helm Transition Pilot Proposal
status: draft
date: 2026-12-08
role: proposed validation plan
---

# OpenShift AI Helm transition pilot proposal

Phase 1 will test fresh installation, Helm-to-Helm upgrade, and migration from Operator Lifecycle Manager (OLM) on an existing OpenShift cluster. Deliver the shared installer core, CLI and TUI adapters, parent releases, variant manifests, promotion records, and deployable artifacts in this repository — the installer POC monorepo proposed by [ADR 0002](adr/0002-poc-monorepo.md), where built artifacts are published to registries and pinned by digest — keeping in-progress work on isolated branches until it is ready for review. Each demo uses a canonical, digest-bound plan, pinned artifacts, and a workload check with an observable result. Product integration and release qualification follow in Phase 2. [Forge practices for the Helm transition](forge-practices-for-helm-transition.md)

Terminology follows the [shared glossary](glossary.md). Fixture names and example values are illustrative; this document proposes validation scope and acceptance evidence rather than a normative product interface.

## First proof of concept for an end-to-end KServe installation

**Pass condition.** On an existing OpenShift cluster without OpenShift AI, an administrator selects model serving and the installer brings up core, KServe, and a required software dependency. After elevated installer access ends, a regular user deploys a CPU-based ONNX model and receives the expected prediction. Preserve the resulting Helm release for the separate upgrade demo.

### Prepare the fixture

| Input | What to prepare |
| --- | --- |
| Cluster and identities | A resettable, connected cluster with sufficient CPU capacity, an installer identity, and a separate regular-user identity with access to a test namespace. Record the OpenShift version, cluster context, and namespace. |
| Release and dependencies | A pinned CLI build, parent release, promoted CPU variant, and promotion record. The initial parent composition has no named profile and includes `model-serving` and `optimized-inference` in the full catalog. The latter requires model serving, and the plan includes the internal product foundation. Identify one tested dependency that starts absent and one compatible shared service. The walkthrough uses cert-manager and a shared gateway as examples. Record their starting state and owner. |
| Model and expected result | A reachable, versioned ONNX model, a compatible CPU serving runtime, and an `InferenceService` manifest for the namespace. Supply a known request, its expected prediction, and the invocation URL and authentication method for that runtime. Keep credentials out of the demo evidence. |

### Install as the administrator

1. Run `rhai status --context demo-direct`. Verify that discovery succeeds and confirms OpenShift AI is absent. Use the actual fixture context in place of `demo-direct`.
2. Run `rhai feature-bundle list --release 3.7.0` to inspect the catalog offline. For the guided demo, run `rhai`, select **demo-direct**, check its API server, choose **Start installation**, and select `3.7.0`. The direct entry point is `rhai install --context demo-direct --release 3.7.0`. Keep **Model serving** checked and clear the other defaults. [TUI screens and keyboard controls](cli/cli-tui.md#start-at-home)
3. Check that Home and the direct command, given the same inputs and cluster state, produce the same plan identifier, canonical digest, dependency actions, lock scopes, and blockers. The plan must target the pinned pilot candidate and identify the selected bundle, its exact component releases, the dependency to install, the shared provider to reuse and its owner, and any customer-provided inputs. In the TUI, choose **Install on demo-direct** to confirm that exact displayed digest.
4. Once the platform reports ready, compare the deployed chart and image versions with the release record. Verify that the installer brought the missing dependency to readiness and retained the shared service and its owner. Record platform readiness, then end the installer’s elevated access and continue with the regular-user check below. [CLI preview and example output](cli/cli-walkthrough.md#fresh-direct-install)

### Verify as a regular user

Use a separate kubeconfig or session for the regular user on the same cluster. Record the identity from `oc whoami`. Apply the fixture manifest and wait for that specific service to become ready. The fixture supplies the namespace, manifest path, and service name used below.

```bash
set -e
oc whoami
oc -n "$TEST_NAMESPACE" apply -f "$MODEL_MANIFEST"
oc -n "$TEST_NAMESPACE" wait --for=condition=Ready "inferenceservice/$MODEL_NAME" --timeout=5m
```

Send the known request to the ready model using the regular user’s endpoint access. Compare the returned prediction with the fixture’s expected value. For example, a classifier fixture might expect class `2` for its test input. A ready service, an HTTP success response with an incorrect class, or a prediction obtained using the installer’s credentials is insufficient to pass.

### Record the result and exercise preflight

Save the reviewed selection, release ID and digests, dependency state before and after install, regular-user deployment and request commands, and expected and observed prediction. If the prediction fails, record platform readiness and workload verification separately so another administrator can reproduce the failure.

Use reset fixtures for two additional dependency checks. With a compatible dependency already present, verify reuse and unchanged ownership. With an incompatible version present, verify that preflight identifies the observed and supported versions, gives a corrective action, and stops before cluster writes. Keep the successful installation available as the starting point for demo 2.

## Demo sequence

| Order | Demo and starting point | Passing result |
| --- | --- | --- |
| 1 | **KServe fresh install.** Show the feature bundle picker and dependency review from Home on a cluster without OpenShift AI. [First proof of concept](#first-proof-of-concept-for-an-end-to-end-kserve-installation) | The regular user's prediction matches the expected result. In separate runs, verify reuse of a compatible dependency and rejection of an incompatible one before writes. |
| 2 | **Incremental Helm upgrade.** Begin with the earlier Helm candidate installed and the workload running. Preview and apply an installer-managed Technology Preview release that changes KServe only, then repeat with a security-advisory z-stream. Rehearse rollback on a reset copy before committing the successful run. | The planner identifies direct, transitive, and retained components. The version-pair contract reports `in_place`; rollback and commit pass, unrelated Helm revisions, workload templates, digests, and managed fields remain unchanged, and the installer causes no unrelated restart. [Upgrade walkthrough](cli/cli-walkthrough.md#helm-to-helm-upgrade) |
| 3 | **Reversible OLM handoff.** On a disposable OLM fixture, suspend and restore the source reconcilers through the declared migration mechanism. | The workload, required resources, and applicable webhooks stay available. After restoration, the operator reconciles a controlled change. This check must pass before demos 4–6. |
| 4 | **Migration and commit.** Start from the pinned OLM baseline. Transfer the complete installation to the target release's declared managers and inspect the verified checkpoint. | Every selected manager and shared service reconciles as expected. One automatic installation-level commit finalizes ownership after verification and closes rollback. The workload check passes through commit. [Migration walkthrough](cli/cli-walkthrough.md#migrate-from-olm-and-commit) |
| 5 | **Rollback after a failure.** Reset to the OLM baseline. Inject a failure after ownership starts to change and diagnose it before the global commit point. | Installation-wide rollback restores the source operator. It reconciles a controlled change, the resource inventory matches the baseline, and the workload check passes through recovery. No component remains independently committed. |
| 6 | **Resume and fence concurrent writers.** In separate runs, interrupt migration after adoption and inject Lease renewal loss. From a clean runner, find the checkpoint and resume. | A competing apply receives `OPERATION_IN_PROGRESS` and performs no writes. A stale writer receives `LEASE_LOST`. A replacement reconciles live state with the durable journal and continues unfinished work. A plan requesting a pause stops at verification for one explicit decision. [Recovery walkthrough](cli/cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit) |

## Shared Release Record and Test Workload

Use the same versioned release-record format for all three journeys. Select a representative workload, define a user operation with an observable outcome, and exercise it across installation, upgrade, and migration. Include existing customer resources and settings in the OLM fixture.

The first proof of concept leaves a running KServe workload for the Helm upgrade demo. Update the KServe image, retain the core digest, and verify both before repeating the prediction check. On a clean fixture, preview selecting only optimized inference and verify that the plan explains why model serving is included transitively. On the installed fixture, add optimized inference and verify that unrelated qualified components retain their revisions and pod UIDs. Disable optimized inference and verify that model resources and providers still consumed by model serving are retained. [Feature bundle pilot evidence](feature-bundle-implementation-guide.md#12-recommended-pilot)

The proposed migration starts from OpenShift AI 3.6 and targets the isolated variant intended for the 3.7 transition. The [local mock](../cmd/rhai/README.md) illustrates the handoff with `3.6.0 → 3.7.0` and the KServe patch with `3.7.0 → 3.7.1`. Record the exact source patch, OpenShift version, and workload fixture with each test result.

## Upgrade recovery evidence

For demo 2, the source-to-target release record must declare the recovery class, compatibility window, rollback boundary, retained source artifacts, and recovery procedure. The pilot target is `in_place`: keep the source release and its controllers available, preserve source-compatible APIs and data through `verified`, and make the target last committed only at the upgrade commit point.

Run the same independent workload probe through a successful upgrade and a separate rollback rehearsal. For rollback, record the run checkpoints, source and target digests, absence of backup restoration, source controller readiness, a controlled source reconciliation, and the workload result. For commit, record fresh target verification, the recorded automatic or explicit decision, the updated installation record, and cleanup of retained artifacts. A backup restore does not satisfy this pilot's in-place rollback result.

For both the uniquely versioned installer-managed Technology Preview release and security-advisory z-stream, record the product version, channel, reason or advisory, directly changed components, computed transitive closure, and retained inventory. Before and after the operation, compare Helm revisions, workload templates, pod UIDs and cluster events, artifact digests, and managed fields for every retained component. Product CI must test the changed component, its affected upgrade and rollback paths, and its integration boundaries with retained dependents. An unexplained change or installer-caused restart outside the qualified closure fails the demo.

## Migration evidence

For demos 3–6, use one migration run and one commit point per installation. Record the canonical plan digest, required installation and shared-dependency Lease scopes, fencing epochs, durable journal transitions, baseline, observation window, and workload-specific thresholds before the handoff. Run the independent workload check through the final action in each run. Each observed operation must produce its expected result. For the model-serving example, disable retries and record request rate, latency, and any errors, resets, timeouts, or incorrect predictions.

Inventory in-scope CRDs, custom resources, settings, and fixture data before and after migration. Record the source and target owner of each resource and the artifacts required to restore source management. Component actions may appear as journal steps, but evidence for `verified`, `committed`, and `rolled_back` is evaluated across the complete installation. Exercise one known breaking configuration change and verify its automatic conversion. Record the target bundle selection and provider choices. Verify that an unresolved mapping blocks ownership changes. [DSC and DSCI field mapping](https://github.com/red-hat-data-services/rhai-install/issues/19) · [Migration status and checkpoints](cli/cli-interface.md#migration-checkpoints)

## Prerequisites and Ownership

The installer owns software dependency setup within the agreed scope. The cluster team supplies the existing OpenShift cluster and agreed customer-owned infrastructure.

| Area | What must be ready |
| --- | --- |
| Cluster and access | OpenShift version verified for the source and target, sufficient workload capacity, a configured identity provider, a permitted installer or CI identity, and a regular user identity. |
| Release artifacts | Reproducible `rhai` build; immutable parent releases with unique product versions, channels, reasons or advisories, bundle selection policy, component and dependency mappings, component defaults, exact qualified version-and-digest allowlists, compatibility constraints, security floors, and permitted variant slots; immutable child manifests and promotion records for the tested variants; charts and image digests; CRD lifecycle artifacts; migration and verification Jobs; signatures; source release artifacts retained through upgrade verification; and source artifacts needed to restore the OLM fixture. |
| Workload and dependencies | A representative workload, its runtime and test inputs, an expected outcome, and an independent way to observe it. Record each dependency’s owner, tested version, and expected installer action. Identify customer-provided services and credentials. |
| Test environments | Resettable cluster fixtures for fresh install, Helm upgrade, and OLM migration and recovery, plus a CI runner with cluster access. |

Use the published 3.5 documentation as a baseline and verify exact requirements for the selected source and pilot target. [Installation requirements](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/installing_and_uninstalling_openshift_ai_self-managed/installing-and-deploying-openshift-ai_install) · [Model deployment prerequisites](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/deploying_models/deploying_models)

## Deployment and release acceptance criteria

| Check | Passing result |
| --- | --- |
| Disconnected fresh install | With public egress blocked, the saved feature bundle selection installs from a trusted private mirror and the workload check passes. The inventory accounts for charts, images, dependencies, and jobs. Record the artifacts and administrator steps alongside those required by the current workflow. [Mirror inventory](cli/cli-interface.md#rhai-images) |
| Argo CD fresh install | Argo CD syncs immutable, digest-pinned stages from a GitOps plan with the same release, selection, artifacts, and core lifecycle rules as the direct plan. Each stage Job has scoped RBAC, holds the required Leases, writes a durable result, and exits. Operational Lease and journal state is excluded from prune and overwrite. The workload check passes. A subsequent direct apply identifies the owning Argo CD application and makes zero writes. [GitOps ownership test](cli/cli-walkthrough.md#gitops-ownership-test) |
| CI and incremental releases | CI can repeat the install, upgrade, and migration playbooks using an approval digest supplied independently from the plan artifact. A replaced or edited plan is rejected. For an installer-managed Technology Preview release or security z-stream, the release record shows the direct and transitive changes and the components that retained their versions and digests. Tests prove that retained components were not applied or restarted. Integration and end-to-end results identify the versions, platforms, configurations, architectures, accelerators, and affected boundaries exercised. A passing architecture can publish while another is pending. Developer Preview software is absent from the release record and installer evidence. |
| Qualified component-scoped upgrade | A new immutable product version changes one component and only its required transitive closure. The CLI and TUI explain every changed component. The affected workload, integration, recovery, disconnected, and GitOps checks pass; unrelated Helm revisions, workload templates, digests, and managed fields remain unchanged; and the installer causes no unrelated restart. Raw unqualified component versions are rejected before writes. |
| Component compatibility envelope | A target release retains both its default component version and a different exact qualified version in separate runs. Each run records the resolved digest and support status and passes whole-product verification before commit. A version absent from the exact allowlist is blocked before writes even when it satisfies a broad semantic-version constraint. Expanding the allowlist requires a new product version. |
| Independent variant promotion | Publish the parent and one CPU variant promotion while a second architecture or accelerator variant remains pending. Install the promoted child and reject the missing child without fallback. Later publish the second promotion without changing any earlier digest. Plans and installation records pin the parent, child, and promotion digests. |
| Configuration override policy | A declared, qualified override is accepted and recorded. An unknown key, protected setting, arbitrary Helm value, and unqualified image digest each block before writes. Restoring the release default removes the declared override without changing unrelated configuration. |
| CLI and TUI parity | Equivalent typed requests through both adapters produce the same canonical plan digest, validation reasons, mutation scopes, checkpoints, and final state. Verify unattended `--yes`, automatic commit after passing checks, and a separate paused run; failed verification must not commit. A plan started in one interface can be inspected and recovered in the other. |
| Upgrade recovery | Each supported source-to-target pair declares `in_place`, `restore`, or `forward_only`, with its boundary and procedure. The pilot pair proves `in_place` rollback from every pre-commit checkpoint without restoring application data, verifies source reconciliation and the workload, and proves that automatic and explicit commits close that window. |
| Diagnosis and independent rehearsal | After an injected failure, an administrator can use `rhai doctor` to identify the last completed step, rollback availability, and the next recovery command. The redacted support bundle contains the evidence for that diagnosis. Each deliverable includes a working command and a link to its demo. An administrator outside the pilot team can repeat the documented workflow. [Diagnosis walkthrough](cli/cli-walkthrough.md#diagnose-a-fault-with-rhai-doctor) |
| Phase 1 documentation | AI assistance may draft narrative documentation. Generated command reference comes from Cobra where possible. An accountable reviewer executes the acceptance-path commands and examples against the identified build; inaccurate or unrehearsed documentation does not pass. |

### Migration in disconnected and GitOps environments

- **Disconnected.** Preflight must block cutover when a source restoration artifact is missing or has the wrong digest. Verify that the OLM operator still manages the workload after the rejection. If disconnected customers are expected to migrate to 3.7, also run the migration and rollback cases with public egress blocked and the source and target artifacts available in the mirror. [Disconnected migration rehearsal](cli/cli-walkthrough.md#prepare-a-disconnected-migration-and-test-rollback-coverage)
- **GitOps.** When the pilot covers an OLM installation already managed through GitOps, demonstrate reviewed Git changes that advance and commit the migration after the required journal results pass. In a separate run, demonstrate rollback from an eligible failed or interrupted checkpoint after checking its recovery prerequisites. Verify which reconciler owns every live resource. In the rollback run, verify that Git and the cluster both return to the source configuration and that operational Lease, fencing, and observed journal fields were not pruned or overwritten.
