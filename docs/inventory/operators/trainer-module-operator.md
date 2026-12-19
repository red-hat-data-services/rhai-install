---
kind: operator
name: trainer-module-operator
role: module
module: trainer
---

# Trainer module operator

The following source notes describe the [operator snapshot](trainer-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/trainer-operator` @ `main@4de61ee` (fresh clone). ⚠️ The README declares the repo **archived** — the module operator code has moved to `opendatahub-io/trainer` (`rhoai/operator`); the platform operator's rhoai-3.6 pin still resolves trainer-operator. Wraps **Kubeflow Trainer v2 (2.3.0)**.

## Operator identity

One framework reconciler (odh-platform-utilities) for the singleton `Trainer` CR (`default-trainer`); deploys the wrapped `kubeflow-trainer-controller-manager` with mutating+validating webhooks, CRDs `trainjobs`/`trainingruntimes`/`clustertrainingruntimes`/`optimizationjobs`. No webhooks of its own.

## Platform data consumed

- `APPLICATIONS_NAMESPACE` — scopes the controller-runtime cache only (`cmd/main.go:107`); deploy namespace comes from `Trainer.Spec.AppNamespace` (fallback `opendatahub`), and the module **creates the namespace itself** if absent (`trainer_controller.go:318`).
- `RELATED_IMAGE_ODH_TRAINER_IMAGE` + `..._ODH_TH_TORCH_{CUDA,ROCm,CPU}_PY312_IMAGE` + `..._RHAII_{MODEL_OPT,VLLM}_CUDA_IMAGE` → `params.env` overrides before render (`internal/controller/params.go:39`).
- `MONITORING_NAMESPACE` / `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read** (verified).
- Platform ConfigMap `odh-trainer-config` — watched (special-cased into the cache since it lacks the module label) and read for the `platformVersion` handshake (`trainer_controller.go:246,685`).
- Cluster reads: OpenShift `JobSetOperator` CR (`operator.openshift.io/v1`, `cluster`) — hard dependency gate on OpenShift; `apiservers`/`clusterversions` for the TLS profile.
- **Kueue: none.** No code, manifest, or default queue creation in this repo — the Trainer↔Kueue pairing is platform-side (odh-gitops charts + DSC wiring), invisible to the module code.

## Installation logic performed

Pipeline: dependency gate (`Degraded` if JobSet operator missing/degraded — but bundled JobSet/LWS manifests exist only for non-default overlays), namespace ensure, release bookkeeping from `component_metadata.yaml`, three-set kustomize render (`rhoai` overlay, runtimes = ~10 TrainingRuntime/ClusterTrainingRuntimes, OpenShift ImageStreams), cluster TLS profile injected into the operand's controller config (config-hash annotation rolls pods), SSA with immutable-field recovery (delete-and-recreate Deployments), `DeploymentsAvailable` condition, legacy upstream finalizer (`trainer.kubeflow.org/resource-in-use`) stripped from TrainingRuntimes (one-time migration for pre-2.3), and explicit runtime deletion in the finalizer since runtimes are cluster-scoped. Finalizer `components.platform.opendatahub.io/trainer-cleanup`.

## Install flow

```mermaid
flowchart TD
    CR["Trainer CR default-trainer"] --> GATE{"JobSet operator present? OCP"}
    GATE -->|"no"| DEG["Degraded, JobSetOperatorNotInstalled"]
    GATE -->|"yes"| NS["ensure applications namespace, create if absent"]
    NS --> REL["release bookkeeping from component_metadata.yaml"]
    REL --> RN["render three sets from baked manifests:<br/>rhoai overlay + ~10 TrainingRuntimes + OpenShift ImageStreams"]
    RN --> TLS["inject cluster TLS profile into operand controller config,<br/>config-hash annotation rolls pods"]
    TLS --> SSA["SSA with immutable-field recovery,<br/>strip legacy trainer finalizer from runtimes"]
    SSA --> OPS["kubeflow-trainer-controller-manager,<br/>webhooks, CRDs trainjobs etc."]
    OPS --> ST["DeploymentsAvailable + releases handshake -> platform"]
```

## Dependencies

- **Hard on OpenShift:** JobSet operator (`operator.openshift.io/v1 JobSetOperator`, OLM) — a precondition gate; bundled JobSet/LWS manifests exist only for non-default overlays.
- **Sibling:** none. **Kueue pairing is platform-side and invisible to this repo** (no code, no manifest, no queue creation).
- **Platform:** `odh-trainer-config` platformVersion handshake (watched, special-cased cache entry); `APIServer` TLS profile (self-restart on change).
- **Dead spec fields:** `FeatureGates`/`Controllers` declared, never consumed in this snapshot.

## Deployed operands

Trainer controller-manager (`quay.io/opendatahub/trainer`), torch cpu/cuda/rocm py312 training runtimes (+OpenMPI reuse), speculator (model-opt), vLLM extract, workbench ImageStreams.

## Duty classification

- **Finite:** render/apply, namespace creation, finalizer strip (one-time migration), release bookkeeping per version, deletion path.
- **Continuous:** standing drift correction over owned operands (watches on Deployments/Services/webhook configs/platform ConfigMap), JobSetOperator dependency monitor, and a TLS-profile watcher that restarts the pod on APIServer change. `TrainJob` reconciliation itself is the wrapped operand controller's continuous duty, not the module's.
- ⚠️ `TrainerSpec.FeatureGates`/`.Controllers` are dead spec fields in this snapshot.

## Migration rationale at this snapshot

Chart-deployable once the wrapper-owned **TLS-profile reaction** has a named home. The module injects the cluster TLS profile into the operand's controller config (a config-hash annotation rolls pods) and its watcher restarts the module on APIServer change; the wrapped Trainer controller is not shown applying later profile changes, so a direct chart install would leave the operand's TLS configuration frozen at install time. The reaction moves to the wrapped controller, a shared service, or a purpose-built controller — or the regression is explicitly accepted — before the wrapper goes.
