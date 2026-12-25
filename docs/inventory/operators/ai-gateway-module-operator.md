---
kind: operator
name: ai-gateway-module-operator
role: module
module: aigateway
---

# AI Gateway module operator

The following source notes describe the [operator snapshot](ai-gateway-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/ai-gateway-operator` @ `main@6ade648` (fresh clone). A second-level orchestrator: vendors and deploys domain operators for three sub-modules (`batchGateway`, `modelsAsAService`, `aiGrid`), each a `Managed|Removed` toggle on the `AIGateway` CR (`default-aigateway`). Absorbed the retired `modelsasservice` module.

## Operator identity

Single framework reconciler, no webhooks. Sub-module → domain operator mapping: `batchGateway` → llm-d-batch-gateway-operator (`LLMBatchGateway`, `batch.llm-d.ai`); `modelsAsAService` → maas-controller (multi-tenant runtime: Tenants/AITenants/Configs/…) **plus** ai-gateway-controller (data-plane guardrails: `AIGuardrails` → injects `praxis-extproc` Envoy sidecar); `aiGrid` → grid-operator into a derived namespace. The **runtime Envoy data plane** is explicitly *not* deployed by this module — the platform operator creates `maas-default-gateway` in `openshift-ingress`.

## Platform data consumed

- Full viper `ODH_MODULE_OPERATOR_*`: `ODH_MODULE_OPERATOR_APPLICATIONS_NAMESPACE` (render target, **infra-namespace derivation** `redhat-ods-applications→redhat-ai-gateway-infra`, GC scope), `platform-type` (**`XKS` switches the maascontroller render to the `overlays/xks`** cert-manager variant) and version (release handshake).
- `MONITORING_NAMESPACE` — read once per process, written into the vendored maascontroller `params.env` → `maas-parameters` ConfigMap → maas-controller `--monitoring-namespace` flag (one of the few genuine consumers of this injected var).
- `RELATED_IMAGE_*` per sub-module (~16 keys: batch-gateway operator/apiserver/processor/gc/async, maas controller/api/discovery, payload-processing, ai-gateway-controller, praxis-extproc, kube-auth-proxy, grid-operator, ubi-minimal for API-key cleanup jobs, python-312 for the tenancy proxy).
- Platform ConfigMap `odh-aigateway-config` (`platformVersion`) — watched; handshake to `status.releases[platform]`, preserved through failed reconciles.
- Sibling CRs: MaaS `Config/default` (dynamic watch, mirrors `Ready`/`TenantsHealthy`), AI Grid CRDs for `Established`. **No GatewayConfig/Dashboard/KServe reads** — auth-audience/OAuth details live in the domain controllers' own CRs.

## Installation logic performed

Pipeline: per-sub-module manifest selection and params rewrite → infra-secret-migration RBAC (maas-controller copies `maas-db-config` across the namespace boundary) → migrations (`migrateMaasControllerSelector` for the modelsasservice→aigateway label ownership move, legacy PodMonitor delete) → SSA deploy → status. **MaaS teardown choreography:** when `modelsAsAService: Removed`, the rendered maas-controller Deployment gets `maas.opendatahub.io/teardown-requested=true`; the module keeps both maas and ai-gateway-controller rendered until the Deployment carries `teardown-completed=true`, and only then lets GC collect them — an annotation-based handshake with a domain operator, with grid CRDs never GC'd. Infra namespace + DB secret deliberately preserved on removal.

## Install flow

```mermaid
flowchart TD
    CR["AIGateway CR default-aigateway"] --> SEL{"sub-module toggles"}
    SEL -->|"batchGateway Managed"| BG["render vendored llm-d-batch-gateway-operator bundle"]
    SEL -->|"modelsAsAService Managed"| MAAS["render vendored maas-controller bundle<br/>+ ai-gateway-controller, xks variant on XKS"]
    SEL -->|"aiGrid Managed"| GRID["render grid CRDs then grid-operator<br/>into derived grid namespace"]
    MAAS --> RBK["derive infra ns + secret-migration RBAC<br/>for maas-db-config copy"]
    BG --> MIG["selector migration from modelsasservice,<br/>legacy PodMonitor delete"]
    MAAS --> MIG
    MIG --> SSA["SSA deploy + GC scoped to apps namespace"]
    SSA --> MIR["mirror MaaS Config/default + TenantsHealthy,<br/>per-submodule Ready conditions"]
    REM["modelsAsAService Removed"] -.-> TEAR["annotate teardown-requested on maas Deployment,<br/>keep rendered until teardown-completed=true,<br/>then GC; infra ns + DB secret preserved"]
```

## Dependencies

- **Hard (environmental, not rendered by the module):** the runtime Envoy data plane — the platform operator creates `maas-default-gateway` in `openshift-ingress`; Kuadrant policies applied separately (`gateway-default-deny` excluded from its render); the maas-controller assumes both.
- **Sibling:** MaaS `Config/default` (watched, mirrored status), AI Grid CRDs. **No GatewayConfig/Dashboard/KServe reads.**
- **Platform:** full viper `ODH_MODULE_OPERATOR_*`; `MONITORING_NAMESPACE` forwarded into maas-controller params; XKS platform-type switches the cert-manager overlay; `odh-aigateway-config` handshake.

## Duty classification

Module controller: **finite install orchestration + continuous status mirroring** (sub-module readiness, MaaS Config mirror, bounded teardown wait). The deployed domain controllers are the continuous runtime: maas-controller (per-tenant namespaces/subscriptions/api-keys/gateway policies), ai-gateway-controller (per-request-path data-plane config), batch-gateway operator (batch workload lifecycle), grid-operator.

## Migration rationale at this snapshot

The wrapper orchestrates vendored domain controllers. Its MaaS teardown handshake would need a bounded migration job.
