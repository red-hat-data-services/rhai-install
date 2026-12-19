---
kind: operator
name: trustyai-module-operator
role: module
module: trustyai
---

# TrustyAI module operator

The following source notes describe the [operator snapshot](trustyai-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/trustyai-service-operator` @ `l1-kube-linter@3ad9c91`. Ships **two binaries**: the module operator (`trustyai-operator-module/`) and the multi-service workload operator it deploys (TAS, LMES, EvalHub, NemoGuardrails, a Kueue JobMgr integration), selected by `--enable-services`.

## Operator identity

- **Module operator:** singleton `TrustyAI` CR (`default-trustyai`), spec = `managementState` + `enabledServices` + lmeval permits + `mcpGuardrailsMode`. Deploys the workload operator with the injected `--enable-services` list. No webhooks of its own.
- **Workload operator:** per-namespace instance CRs — `TrustyAIService` (one per project, conversion webhook v1/v1alpha1), `LMEvalJob`, `EvalHub` (conversion webhook), `NemoGuardrails`.

## Platform data consumed

- `APPLICATIONS_NAMESPACE` — namespace resolution for operator/operand wiring (workload operator), EvalHub hardware-profiles namespace.
- `RELATED_IMAGE_*` (11 keys) via params.env rewrite; resolution order env → operator ConfigMap → fallback.
- **`odh-trusted-ca-bundle`** — TAS probes it (label `config.openshift.io/inject-trusted-cabundle`) in the CR namespace; EvalHub builds a merged MLflow CA bundle (system + service-serving + user CA).
- **⚠️ Env-name mismatch (verified):** the module operator reads `ODH_PLATFORM_TYPE` (`trustyaimodule/manifests.go:75`) to pick the `rhoai` vs `odh` overlay — but the platform injects `ODH_MODULE_OPERATOR_PLATFORM_TYPE` (`modules_controller_actions_inject_env.go:19`), and `ODH_PLATFORM_TYPE` is only the *platform operator's own* env (CSV/CCM-era). Nothing in the module's manifests defines it: silent fallback to the ODH overlay is likely. Contract alignment finding.
- Platform ConfigMap `odh-trustyai-config` (`platformVersion`) — handshake. The module **publishes** `trustyai-dsc-config` (lmeval permit flags) from its spec, consumed by LMES.
- **Prometheus dependency gate:** module blocks (60s requeue) until a live `monitoring.coreos.com/v1 Prometheus` instance exists; KServe presence reported as observation only.
- **KServe integration (TAS):** re-reads the KServe InferenceService CRD schema **every pass** (version-adaptive), lists InferenceServices, patches `spec.predictor.logger` payload-capture URLs and `MM_PAYLOAD_PROCESSORS` into ModelMesh Deployments (deliberately no serving watch — RHAI-22332).
- **Kueue:** JobMgr binds LMEvalJob → Kueue Workloads; EvalHub watches Kueue Workloads for failure-to-event translation.
- **In-tree adoption:** `adoptInTreeResources` SSA-migrates resources previously managed by the in-tree monolith component (annotation-marked) — another platform→module re-homing precedent.

## Installation logic performed

Module: in-tree adoption → Prometheus gate → kustomize render (overlay by platform or mcp-guardrails mode; image/namespace params) → SSA-deploy the workload operator + CRDs/RBAC per enabled Service → default ConfigMaps (18 eval-collection + 20 provider ConfigMaps for EvalHub, 4 guardrail configs for Nemo) → health aggregation across operator + all operand instances. TAS per-instance: PVC or DB path (secret contract `<cr>-db-credentials`, DB-key validation, **PVC→MariaDB auto-migration**), TLS Service, Deployment + kube-rbac-proxy, NetworkPolicy with identity repair (watches Pod metadata), ServiceMonitors (local + central `openshift-user-workload-monitoring`), OpenShift Route (no HTTPRoute here), serving-integration patches (above); finalizer **removes `MM_PAYLOAD_PROCESSORS` from ModelMesh objects** on deletion. LMES: driver pods with `pods/exec` progress streaming. EvalHub: per-CR Deployment + MCP server/ConfigMap/Route + tenant namespaces/RBAC. NemoGuardrails: per-CR Deployment with placement into the **shared AI-gateway infra namespace** (`odh-ai-gateway-infra` — platform-identity coupling via controller namespace).

## Install flow

```mermaid
flowchart TD
    CR["TrustyAI CR default-trustyai"] --> ADOPT["adoptInTreeResources:<br/>SSA over legacy in-tree monolith resources"]
    ADOPT --> PG{"live Prometheus instance present?"}
    PG -->|"no, requeue 60s"| PG
    PG -->|"yes"| RN["render workload-operator manifest,<br/>overlay by platform or mcp-guardrails mode"]
    RN --> SSA["SSA deploy operator + per-service CRDs + RBAC<br/>+ EvalHub and Nemo default ConfigMaps"]
    SSA --> INJ["inject --enable-services list into operator,<br/>publish trustyai-dsc-config lmeval permits"]
    INJ --> HB["60s heartbeat: health aggregation,<br/>operator deployment + all operand instances"]
    TEN["tenant CRs, one per namespace"] --> TAS["TAS: PVC or DB + TLS Service + Deployment<br/>+ kube-rbac-proxy + ServiceMonitors + Route"]
    TAS --> LOOP["every 30s: re-read KServe CRD schema,<br/>list InferenceServices, patch payload capture<br/>+ MM_PAYLOAD_PROCESSORS into ModelMesh deployments"]
    HB --> ST["Ready + Degraded -> platform"]
```

## Dependencies

- **Hard:** a live `monitoring.coreos.com/v1 Prometheus` instance — blocks reconciliation until present (60s requeue).
- **Sibling — the strongest integration mesh of any module:** KServe InferenceServices (listed every pass) + ModelMesh Deployments (patched with `MM_PAYLOAD_PROCESSORS`, unpatched at deletion); Kueue Workloads (LMEvalJob binding + EvalHub failure translation); MLflow (EvalHub tracking env + merged CA bundle; trusting the mlflowoperator deployment); NemoGuardrails placement into the AI-gateway infra namespace.
- **Platform:** `APPLICATIONS_NAMESPACE`; `odh-trustyai-config` handshake; `odh-trusted-ca-bundle` probe/merge; DSC-derived `trustyai-dsc-config` published for LMES. ⚠️ Reads `ODH_PLATFORM_TYPE`, not the injected `ODH_MODULE_OPERATOR_PLATFORM_TYPE`.

## Deployed operands

trustyai-service (python/java), the workload operator itself, eval-hub, lmes driver/job, nemo-guardrails server, garak LLS provider, vllm orchestrator gateway, lighteval/inspect providers, kube-rbac-proxy. 12 more community eval providers fixed in params.env, **not** platform-overridable.

## Duty classification

- **Module reconciler:** finite install/upgrade/update + one explicit continuous duty — unconditional 60s requeue heartbeat driving periodic health aggregation and the Prometheus gate (a supervisor with polling, unlike MLflow's event-only loop).
- **TAS — the strongest continuous integrator of the set:** unconditional 30s requeue, re-derives the serving contract from the CRD each pass, re-patches payload capture onto **sibling** (non-owned) serving/ModelMesh objects, heals NetworkPolicy identity from Pod changes, diagnoses DB accessibility from pod terminations. It keeps external deployments correctly wired at all times — exactly the live-integration duty class the migration proposal says must land somewhere that keeps operating.
- LMES/EvalHub/NemoGuardrails: per-instance continuous reconciliation (per-job streams, Kueue failure translation, drift over owned sets).

## Migration rationale at this snapshot

TAS's 30s cross-component patching of sibling ModelMesh/serving deployments.
