---
title: Red Hat AI Product Bundle Pilot Proposal
status: draft
date: 2026-12-15
role: proposed validation plan
---

# Red Hat AI product bundle pilot proposal

The pilot validates the product-composition installer direction through three customer-outcome bundles:

1. **Model Serving** — a complete model-serving bundle, not a KServe-only installation.
2. **Inference Serving on xKS** — a portable inference-serving bundle for Kubernetes generally, not only OpenShift.
3. **Agent Sandboxing on xKS** — a portable agent-sandboxing bundle for Kubernetes generally, not only OpenShift.

In this proposal, **xKS** is the generic Kubernetes target. It is not a synonym for one non-OpenShift distribution or one pinned Kubernetes version. The pilot must avoid OpenShift-only assumptions and exercise representative non-OpenShift clusters. Published releases still list the exact Kubernetes versions and distributions they qualify.

The pilot implements the security and ownership direction in [ADR 0004](adr/0004-product-scoped-installation.md): no RHAI Operator, module operator, or replacement meta-operator remains after installation; privileged access exists only during a reviewed operation; and cluster infrastructure is customer-owned unless a bundle explicitly includes a narrowly scoped provider.

## Current implementation baseline

The merged `main` branch at commit `41382c3` contains a mock Model Serving plus Agent Ops two-bundle flow. It is useful executable evidence for selection, planning, CLI/TUI behavior, provider decisions, and recovery. It is not the target pilot definition.

The pilot evolves that baseline in three ways:

- Model Serving becomes an outcome-oriented bundle whose plan includes every required component and integration contract; KServe alone is not presented as the product outcome.
- A separate Inference Serving bundle proves the portable xKS path.
- Agent Ops becomes an explicit Agent Sandboxing bundle and proves its xKS path.

The exact component memberships and final customer-facing names remain illustrative until product and component review. Each live run pins the tested definitions and artifacts.

## Common requirements

Every bundle must:

- Resolve from signed release metadata to exact chart, image, CRD, migration, and verification digests.
- Produce the same canonical plan through the CLI and TUI.
- Disclose all cluster-scoped resources, exceptional privileges, provider owners, and product-side bindings before mutation.
- Use the invoking administrator, CI identity, or approved GitOps stage for elevated work and leave no installer-wide credential behind.
- Install without the RHAI Operator, module operators, or a new assembly controller.
- Treat Gateway API implementations, ingress, DNS, certificates, identity, storage, and observability as customer-owned integrations unless the tested release explicitly says otherwise.
- Record one lifecycle owner for every resource and field.
- Declare the scope, cardinality, sharing policy, owner, and instance identity rules of every managed unit; do not assign one scope to the whole product or feature bundle.
- Declare whether each feature bundle is selected once or supports multiple named instances. A cluster-scoped dependency must not silently change that policy.
- Provide bundle-specific health, diagnostics, support evidence, and a real workload probe.
- Support interruption and resume from durable checkpoints, with the recovery boundary stated before apply.

## Bundle 1: Model Serving

### Purpose

Prove that the installer can deliver a complete model-serving outcome rather than treating successful KServe installation as completion.

### Required composition evidence

The release definition identifies:

- KServe and the qualified serving runtime or runtimes.
- Model access and storage prerequisites.
- Certificate, identity, Gateway API, route, and DNS integration contracts required by the tested endpoint path.
- Every additional component needed for the selected model-serving experience.
- Which capabilities are product-owned and which are customer-owned.

The exact list is part of the pinned pilot release, not hard-coded in the installer.

### Passing workload

Using a regular application user after the administrator finishes:

1. Apply a pinned `InferenceService` fixture in the test namespace.
2. Wait for the resource and serving workload to become ready.
3. Send a known request through the supported endpoint path.
4. Verify the expected prediction.
5. Record bundle health and workload success separately.

The run fails if KServe reports ready but the customer cannot deploy the model or obtain the expected prediction.

## Bundle 2: Inference Serving on xKS

### Purpose

Prove that an inference-serving bundle can run through the same installer model on Kubernetes without depending on OpenShift APIs, OLM, Routes, SCCs, or RHAI platform services.

### Required portability evidence

- The release declares only stable Kubernetes APIs or explicit, discovered provider contracts.
- The plan identifies any distribution-specific adapter and explains why it is needed.
- Gateway or ingress wiring uses a customer-owned provider. `rhai` discovers the provider and renders or applies only the approved product-side binding.
- The bundle installs on at least one representative non-OpenShift Kubernetes environment.
- The release definition explains how this bundle differs from Model Serving; two names must not conceal identical compositions and acceptance criteria.

### Passing workload

Deploy the bundle's pinned inference fixture, wait for readiness, send a known request through the supported xKS endpoint path, and verify the expected response. Capture Kubernetes version, distribution, provider identities, artifact digests, plan digest, and endpoint evidence.

## Bundle 3: Agent Sandboxing on xKS

### Purpose

Prove portable installation of an agent-sandboxing outcome and verify the policy boundary, not only controller readiness.

### Required composition evidence

The release pins the sandbox API and controller provider, OpenShell or the selected client workload, policy configuration, endpoint integration, and every dependency. Provider discovery, consent, ownership, and rollback remain separate from the client chart.

Start with direct installation. After the installer exits, native provider and sandbox conditions must remain sufficient for operation. If a continuous duty appears to require a new controller, record the missing duty and test the smallest product-scoped design; do not introduce a generic companion by default.

### Passing workload

Using a regular application user:

1. Create a sandbox through the supported API.
2. Run the pinned allowed workload and verify its expected result.
3. Attempt a controlled disallowed action or endpoint.
4. Capture the expected policy denial without recording credentials.
5. Repeat after an installer restart to prove the installer is not a runtime dependency.

## Environment matrix

| Lane | Minimum pilot environment | Required bundles |
| --- | --- | --- |
| OpenShift | One resettable connected cluster on a pinned supported release | Model Serving |
| xKS A | One resettable connected non-OpenShift Kubernetes cluster | Inference Serving and Agent Sandboxing |
| xKS B | A second Kubernetes version or distribution before portability is claimed beyond the first fixture | Inference Serving and Agent Sandboxing |

The first xKS success proves one portable path, not universal Kubernetes compatibility. Adding a supported version requires release metadata and passing evidence for that version.

## Execution sequence

1. Define the three bundle releases, their exact components, and their customer-owned integration contracts.
2. Update the mock catalog and examples so CLI and TUI resolve the same three selections and canonical plan digests.
3. Publish digest-pinned pilot artifacts and a versioned runbook for each environment lane.
4. Run read-only discovery and planning with required providers absent, compatible providers present, and incompatible providers present. Missing or incompatible prerequisites must block before writes unless the approved plan includes a qualified provider.
5. Apply each bundle separately and execute its workload probe.
6. Install Inference Serving and Agent Sandboxing together on the same xKS cluster. Verify dependency reuse, ownership, remaining-consumer calculation, and that disabling one bundle does not remove a provider or resource still consumed by the other.
7. Exercise one incremental bundle update. Confirm unrelated Helm revisions, workloads, and managed fields remain unchanged.
8. Interrupt after each durable checkpoint and verify resume. Exercise the declared pre-commit rollback on reset fixtures.
9. Repeat through the GitOps executor after direct execution passes.
10. Produce redacted support bundles containing release identity, plan digest, provider ownership, health, workload results, and recovery state.

## Evidence to retain

For every run, retain:

- Kubernetes version, distribution, cluster identity, and kube context.
- Installer build and digest; parent, variant, promotion, chart, image, CRD, and workflow digests.
- Bundle selection, resolved components, provider choices, and lifecycle owners.
- Canonical plan digest and approval record.
- Cluster-scoped mutations and effective RBAC.
- Checkpoint, recovery, rollback, and commit results.
- Bundle health and independent workload-probe results.
- Endpoint, latency, error, timeout, prediction, and policy-denial evidence as applicable.
- Confirmation that no RHAI assembly controller or installer-wide credential remains.

## Migration and 3.7 checkpoint

Migration remains required, but it is evaluated as movement from the current OLM-managed installation into the new bundle and product model. The pilot first proves fresh installation, security boundaries, portability, workload behavior, and recovery.

During the 3.7 timeframe, the team should demonstrate as much of the three-bundle pilot as working evidence permits. In late January 2027, review that evidence and decide whether 3.7 needs a time-bounded Option A bridge that removes the RHAI Operator and RHAI's OLM installation path while temporarily retaining module operators. Option A is not the target and requires explicit exit criteria if selected.

The first migration exercise must select one bundle and one pinned source installation and satisfy the authoritative [`in_place` recovery contract](architecture/installer-architecture.md#16-rollback-and-recovery) and [migration rollback criteria](architecture/modular-operator-component-migration.md#17-rollback-and-commit-point). It passes only when all of the following are demonstrated:

- Record the pinned source manager and recovery artifacts, then reversibly fence source reconciliation before target writes begin. Prove that no source and target manager write the same resource or field concurrently.
- Preserve the migration contract's declared customer resources, data, configuration, stable endpoints, owner references, finalizers, and field ownership through handoff.
- Use separate reset runs for target handoff and commit, and for pre-commit rollback. Run the bundle's independent workload probe before handoff, during target verification, after rollback, and after commit where the state permits it.
- In the rollback run, stop target writes, restore source-compatible APIs and data state without restoring application data, return ownership to the pinned source manager, re-enable its reconciler, and prove it reconciles a controlled change before recording `rolled_back`.
- Define the observation window, request rate, latency, error, timeout, and correctness thresholds from the source baseline before mutation. Run independent probes with automatic retries disabled so transient failures are not hidden.
- Keep irreversible migration work after commit. Repeating rollback before commit must be idempotent and make no further changes.

The pilot must not claim migration coverage for bundles or source releases that were not exercised. A path that cannot meet these gates is not a passing direct reversible migration; it must be classified and qualified separately as `restore` or `forward_only`.

## Expanded qualification

After all three connected lanes pass:

- Repeat from a trusted disconnected mirror.
- Exercise FIPS, proxy, architecture, and accelerator variants declared by the bundle releases.
- Test direct and GitOps convergence, plan-digest approval, stale-writer fencing, and support-bundle redaction.
- Test incompatible shared CRDs, webhooks, provider versions, and cluster-scoped ownership; each conflict must block before mutation.
- Add one mixed-scope feature bundle with multiple namespace-scoped unit instances reusing one compatible cluster-scoped provider as a separate architecture-validation lane; prove that the bundle receives no derived scope and that an incompatible provider requirement blocks before mutation. This is no longer part of the initial three-bundle milestone.
