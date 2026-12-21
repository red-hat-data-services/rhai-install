---
kind: operator
name: ogx-module-operator
role: module
module: ogx
---

# OGX module operator

The following source notes describe the [operator snapshot](ogx-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/ogx-k8s-operator` @ `odh@8c4ee3b` (fresh clone — the `odh` branch is the module packaging source, matching the platform pin). Replaces the deprecated `llamastackoperator`; retains the `LlamaStackDistribution` CRD read-only for adoption. Two operators: the **root/domain** operator (`OGXServer`, `ogx.io/v1beta1` — the "GenAI experience core" server workloads, validating webhook) and the **ogx-module** operator (`ogx-module/`, separate Go module) reconciling the singleton `OGX` CR (`default-ogx`, spec currently managementState only) and deploying the root operator.

## Platform data consumed

- Module: full `ODH_MODULE_OPERATOR_*` viper contract plus an explicit `APPLICATIONS_NAMESPACE`/`RHAI_APPLICATIONS_NAMESPACE` fallback chain; `platform-name` selects `overlays/rhoai` vs `overlays/odh`; `RELATED_IMAGE_ODH_OGX_K8S_OPERATOR_IMAGE` + `..._ODH_OGX_CORE_IMAGE` rewritten into the staged params at render; platform ConfigMap `odh-ogx-config` (`platformVersion`) watched, echoed to `status.distribution.version` + `status.releases[platform]`.
- Root operator (domain): **auto-detects the platform `odh-trusted-ca-bundle` ConfigMap** in each OGXServer namespace and merges it with per-CR CAs into a managed `<name>-ca-bundle` (hashed into the pod template for rollout; CA changes re-reconcile instances) — direct consumption of the certconfigmapgenerator product. `RELATED_IMAGE_ODH_OGX_CORE_IMAGE` overrides the embedded distribution images (`rh`/`rh-dev` keys).
- **Praxis, not GatewayConfig:** in the RHOAI topology OGX is fronted by "Praxis"; `spec.praxisMode` targets pods labeled `praxis-gateway` in `praxis-standalone`. Integration is network-level only (NetworkPolicy ingress peer admits only Praxis pods; external exposure enforced off in Praxis mode — any operator-owned Ingress is deleted; legacy mode requires user-provided hostname+TLS). No auth-audience or OAuth client knowledge in this repo — flagged uncertainty about the frontend-side discovery.

## Installation logic performed

Module: finalizer + platform-version refresh → kustomize render of the staged root-operator overlays (skips the Namespace object; drops ServiceMonitor/PrometheusRule when the monitoring API isn't served) → SSA → readiness (root deployments, webhook resources incl. serving Secret refs, **cluster-wide `OGXServer` health aggregation**) → status. Root operator: **legacy LlamaStack adoption** (PVC/Service/Ingress via `ogx.io/adopt-*` annotations, safe scale-down) → config generation (`config.yaml` from declarative providers/resources/storage merged with base config resolved from **OCI image labels** of the distribution) → managed CA bundle → kustomize apply with hash-driven rollouts → **one-shot Praxis cutover migration Job** (`ogx migrate praxis`, attempt-bounded) → live health probes of the core's `/v1/providers` and `/v1/version` → startup cleanup of legacy ClusterRoleBindings. The OGX Core PVC is deliberately outside ownerRef to avoid data loss.

## Install flow

```mermaid
flowchart TD
    CR["OGX CR default-ogx"] --> REF["refresh odh-ogx-config platformVersion, watched"]
    REF --> RN["render staged root-operator overlays rhoai / odh,<br/>skip Namespace object, drop monitoring when CRD absent"]
    RN --> SSA["SSA deploy root ogx operator + validating webhook + OGXServer CRD"]
    SSA --> RDY{"root deployments + webhook serving secrets<br/>+ cluster-wide OGXServer health, requeue 10s"}
    RDY -->|"ready"| ST["Ready + releases -> platform"]
    SVC["OGXServer CR in any namespace"] --> ROOT["root operator: LlamaStack adoption via adopt annotations,<br/>config.yaml from CR + OCI image labels"]
    ROOT --> CORE["OGX Core Deployment + PVC outside ownerRef,<br/>config-hash + CA-hash rollouts,<br/>Praxis-only NetworkPolicy peer, Ingress deleted in praxis mode"]
    CORE --> PRB["5-min requeue: live probes /v1/providers + /v1/version"]
    CUT["spec.praxisMode.migrationJob set"] -.-> JOB["one-shot praxis cutover Job,<br/>attempt-bounded via migration-attempt annotation"]
```

## Dependencies

- **Hard (convention):** the "Praxis" frontend — `spec.praxisMode` targets `praxis-gateway` pods in `praxis-standalone`; integration is network-level only (NetworkPolicy peer, no Ingress in Praxis mode). No auth-audience knowledge in-repo.
- **Sibling:** none; replaced llamastackoperator (the legacy `LlamaStackDistribution` CRD is retained read-only as the adoption source).
- **Platform:** full `ODH_MODULE_OPERATOR_*` viper contract + `APPLICATIONS_NAMESPACE`/`RHAI_APPLICATIONS_NAMESPACE` fallback chain; platform-name selects the overlay; `odh-ogx-config` handshake; the root operator auto-detects `odh-trusted-ca-bundle` per OGXServer namespace.

## Deployed operands

root ogx operator (`odh-ogx-k8s-operator`, v0.18.0), OGX Core distribution images (embedded `distributions.json`: starter/remote-vllm/meta-reference-gpu/postgres-demo, overridden by the RHAI core image), the module operator image itself.

## Duty classification

Module: finite install + continuous supervision (10s requeues only while root operator/webhook not ready; OGXServer health aggregation each reconcile). Root operator: **continuous lifecycle manager** — fixed 5-minute requeue, config-hash rollouts, live HTTP probing, CA refresh. Finite sub-duties: legacy adoption, unsafe-Ingress cleanup, the attempt-bounded Praxis cutover Job, startup upgrade cleanup.

## Migration rationale at this snapshot

The wrapper deploys the root operator. The root operator would keep reconciling individual OGXServer instances and handling CA changes.
