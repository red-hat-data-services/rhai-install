---
title: OpenShift AI Helm Transition Pilot Proposal
status: draft
date: 2026-12-15
role: proposed validation plan
---

# OpenShift AI Helm transition pilot proposal

Phase 1 covers fresh installation, Helm-to-Helm upgrade, and migration from Operator Lifecycle Manager (OLM) on an existing OpenShift cluster. Each demonstration uses a digest-bound plan, pinned artifacts, and a workload check with an observable result. Product integration and release qualification follow in Phase 2.

**The first milestone is a connected installation with two feature bundles.** Model serving (`model-serving`) delivers a CPU KServe endpoint. Agent Ops (`agent-ops`) delivers a policy-controlled OpenShell sandbox. Exercise each bundle on its own and both together with the internal product foundation. Use the successful combined run as the baseline for an incremental Helm upgrade.

Develop the shared installer core, CLI and TUI, project-maintained charts, feature bundle definitions, parent releases, variant manifests, and promotion records in [this POC monorepo](adr/0002-poc-monorepo.md). Follow the [forge practices](forge-practices-for-helm-transition.md) and keep work on isolated branches until review. Publish deployable artifacts to registries and pin them by digest. Terminology follows the [shared glossary](glossary.md).

## Rehearse the workflow with the mock

Use the [mock CLI and TUI guide](../cmd/rhai/README.md#install-and-upgrade) and the [two-bundle selection](../cmd/rhai/examples/two-bundle-pilot.yaml). Select the `demo-direct` fixture and the `3.7.0` fixture release. In separate runs starting from equivalent clean mock state, use the CLI and TUI to review the same bundle selection and confirm that the resolved plan and digest agree. Rehearse the KServe patch with `3.7.1` and the [standalone OpenShell adoption flow](../cmd/rhai/README.md#preview-openshell-adoption) with `demo-openshell`.

The mock simulates discovery, apply, readiness, and verification in local state. Its context names and product versions identify fixtures. Approval updates that local state. Record rehearsal evidence from the mock and use the live procedure below for cluster and workload results.

## Run the connected pilot

**Entry point pending.** The live run requires a cluster-capable `rhai` build and a published pilot release. Before the run, add a link here to a versioned runbook containing the exact tested plan, approval, and apply commands for that build and the real OpenShift kube context. Record the supported OpenShift version and the owner of each prerequisite in that runbook. The [OpenShell on OpenShift guide](https://github.com/opendatahub-io/agent-ops/blob/main/guides/getting-started-openshell-openshift.md) provides a standalone component baseline.

| Input | What to pin and record |
| --- | --- |
| Cluster and access | Resettable connected OpenShift cluster, OpenShift version, kube context, namespace, sufficient compute and storage for both workloads, installer identity, and separate regular-user access. |
| Release | Live installer build and digest, signed parent release, promoted variant manifest and promotion record, exact chart and image digests, and the qualified component and dependency versions. Use the same release record format for fresh install, upgrade, and migration. |
| Model serving fixture | Versioned ONNX model, compatible CPU serving runtime, namespaced `InferenceService` manifest, authenticated endpoint, request, and expected prediction. Pin the tested certificate and gateway dependencies selected by the release. |
| Agent Ops fixture | OpenShell chart and image, a qualified Agent Sandbox API/controller provider, sandbox workload and policy, and a version-compatible authenticated endpoint with a known result. Supply provider credentials by secret reference and a controlled test endpoint that the policy denies. |

### Test direct Helm installation first

Start with [Option B](architecture/operator-migration-options.md#option-b-install-the-individual-components-directly) for Agent Ops. The installer manages the OpenShell Helm release directly. Agent Sandbox supplies the shared API and controller under its own lifecycle owner. Keep provider discovery, consent, readiness, and rollback separate from the OpenShell chart. Record the support level once the component and provider versions are qualified.

After the installer exits, check the native OpenShell and Agent Sandbox conditions and repeat the workload probe. Record any integration or health reporting that stops working without continuous reconciliation. If a specific gap requires a [runtime companion](architecture/operator-migration-options.md#option-c-direct-components-with-runtime-companions), declare its responsibilities, permissions, and pinned artifacts in a separate release and repeat the same checks. Compare both runs against the same workload criteria.

The user selects `agent-ops` in either experiment. The release defines the components. Show them in the plan and require a new review when they change.

### Install and verify

1. On reset fixtures, plan Model serving alone, Agent Ops alone, and both together. Verify the exact component releases, dependency decisions and owners, customer prerequisites, mutation scopes, and canonical plan digest. Apply each approved plan and confirm that the cluster inventory matches the release.
2. Exercise dependency preflight with Agent Sandbox absent and with a compatible provider already installed. If the release qualifies an installer-managed Helm provider, verify explicit provisioning consent and readiness. For an OLM-backed provider, verify that `rhai` reports the required package, channel, namespace, APIs, and administrator action without creating or upgrading a Subscription. With an existing compatible provider, verify reuse under its current owner. With an incompatible provider or incomplete external-provider evidence, verify a zero-write blocker and the reported corrective action.
3. After the administrator finishes, use a separate regular-user session on the same cluster. For **Model serving**, record `oc whoami`, apply the fixture manifest in the test namespace, and wait for its `InferenceService` to report Ready. Send the known request using the user's endpoint access and check the expected prediction.
4. For **Agent Ops**, authenticate as the regular user, create a sandbox, and run the pinned workload. Check the expected result from the approved endpoint and capture the OpenShell policy denial for the controlled disallowed endpoint. Record readiness, workload results, and denial evidence without credentials.
5. On a reset copy of the combined run, disable Agent Ops and confirm that model predictions still pass and that an externally owned or still-consumed provider is retained. Keep the original combined installation for the upgrade run.

The Model serving fixture supplies `TEST_NAMESPACE`, `MODEL_MANIFEST`, `MODEL_NAME`, and `READY_TIMEOUT`. Run the workload setup with the regular user's kubeconfig.

```bash
oc whoami
oc -n "$TEST_NAMESPACE" apply -f "$MODEL_MANIFEST"
oc -n "$TEST_NAMESPACE" wait --for=condition=Ready "inferenceservice/$MODEL_NAME" --timeout="$READY_TIMEOUT"
```

Record the selected bundles, reviewed digest, deployed chart and image identities, provider ownership before and after the operation, and the expected and observed result of each probe. Record platform readiness and workload verification independently.

## Follow-on lifecycle checks

Start these checks after the connected install passes both workload probes. Pin the live source and target versions independently of the mock fixtures.

| Check | Passing result |
| --- | --- |
| Incremental Helm upgrade | Change the qualified KServe component release. Verify the planner's direct and transitive changes, the retained OpenShell and foundation artifacts, and both workload probes. Compare retained Helm revisions and pod UIDs. On a reset copy, exercise the declared `in_place` rollback before commit and verify the source release reconciles and both probes pass. |
| KServe OLM handoff | Start with the pinned OLM-managed KServe baseline and the running model. Before handoff, define and verify the DSC and DSCI field mappings tracked in [issue #19](https://github.com/red-hat-data-services/rhai-install/issues/19). Verify reversible suspension of source reconciliation before cutover, preserve the model resources and settings, and run the prediction probe through handoff, rollback, and commit in separate runs. Block unresolved mappings before ownership changes. |
| Standalone OpenShell Helm adoption | Start with a separately pinned standalone OpenShell release and an existing sandbox. Verify compatibility and authorization before writes, retain provider ownership and declared workload data, run the existing workload and create a new sandbox after adoption, then test rollback on a reset copy. Verify that rollback restores standalone Helm management and preserves any reused provider. See the [adoption walkthrough](cli/cli-walkthrough.md#preview-standalone-openshell-adoption). |

For migration and adoption, record the source and target owners, restoration artifacts, plan digest, Lease and journal checkpoints, and installation-level commit boundary. Rehearse interruption, stale-writer fencing, and recovery on reset fixtures before claiming those capabilities. Use independent probes with retries disabled. Set the observation window, request rate, and workload thresholds from the baseline and record latency, errors, timeouts, and incorrect results.

## Expanded qualification

After the connected milestone, use the [CLI automation and recovery design](cli/cli-automation-and-recovery.md) and [CLI walkthroughs](cli/cli-walkthrough.md) to extend coverage:

- **Disconnected and GitOps.** Install from a trusted private mirror and repeat both probes. On GitOps, verify that Argo CD owns the digest-pinned execution, that direct apply blocks before writes, and that sync preserves operational Lease and journal state. For disconnected migration, block cutover if a required source restoration artifact is missing or has the wrong digest.
- **Incremental releases and variants.** Exercise a qualified component-scoped Technology Preview release and a security-advisory z-stream. Verify that entries outside the change closure retain their artifacts and workloads. Test exact component allowlists and supported configuration overrides, and verify that an unpromoted variant blocks without fallback.
- **Automation and diagnosis.** Check independent plan-digest approval, CLI/TUI parity across recovery, automatic and paused commit, and diagnosis with a redacted support bundle. Have an administrator outside the pilot team repeat the documented commands against the identified build.
