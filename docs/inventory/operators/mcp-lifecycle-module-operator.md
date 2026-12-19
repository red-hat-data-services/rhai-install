---
kind: operator
name: mcp-lifecycle-module-operator
role: module
module: mcplifecycleoperator
---

# MCP Lifecycle module operator

The following source notes describe the [operator snapshot](mcp-lifecycle-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/mcp-lifecycle-module-operator` @ `main@b83dee0` (fresh clone). Structurally the simplest module: the CR is `MCPLifecycleOperator` with **managementState as its entire spec** — a pure enablement toggle. Replaces nothing; upstream is `kubernetes-sigs/mcp-lifecycle-operator` v0.1.0, vendored as a SHA-pinned embedded YAML and deployed as the domain operand (reconciles `MCPServer`/`MCPGatewayBinding`, `mcp.x-k8s.io`).

## Platform data consumed — ⚠️ implements none of the env contract

- `APPLICATIONS_NAMESPACE` — **not read**; the operand runs in the **module operator's own namespace** (`SYSTEM_NAMESPACE`), not the applications namespace. Architectural outlier vs every other module.
- `MONITORING_NAMESPACE` / platform-type env — **not read**; platform type hard-coded `"OpenDataHub"` in deploy/GC params.
- `RELATED_IMAGE_ODH_MCP_LIFECYCLE_OPERATOR_IMAGE` — the only image var; falls back to the SHA-pinned embedded image.
- Platform ConfigMap `odh-mcplifecycleoperator-config` — watched; `distribution`+`platformVersion` handshake, committed to status only after a fully successful reconcile.
- Cluster TLS profile (`config.openshift.io APIServer`) — projected into operand `TLS_*` envs; restart-on-change.
- **cert-manager dependency gate** — operand webhook/metrics certs are cert-manager-minted; reconcile requeues with `CertManagerNotInstalled` while the CRD is absent.
- **Gateway: discovery only.** Finds `MCPGatewayExtension` (`mcp.kuadrant.io`) objects and resolves their target Gateways' usable listeners, publishing them as `status.availableMCPGateways` — the platform gateway surfaces to MCP consumers through these. No GatewayConfig read; no routes created by the module.

## Installation logic performed

Render with transforms (platform part-of label, namespace, cert-manager DNS rewrites to guard conversion-webhook TLS, image replace, **`--network-policy-default-posture=restricted`** — upstream default flipped to least-privilege) → SSA → label-scoped GC → readiness → **conversion-health gate**: paged LIST of all MCPServers at v1 and v1beta1 to prove the conversion webhook serves both versions, *deferring the platform-version handshake* until verified. **Storage-version migration:** creates/observes a cluster-scoped `StorageVersionMigration` (OpenShift storage-version-migrator) with a bounded retry budget — the only module explicitly doing CRD stored-version migration through the API machinery. `Removed` → label GC sweep + deletion of owned StorageVersionMigrations.

## Install flow

```mermaid
flowchart TD
    CR["MCPLifecycleOperator CR default, spec = managementState"] --> CMG{"cert-manager CRD present?"}
    CMG -->|"absent, requeue"| CMG
    CMG -->|"present"| GW["discover MCPGatewayExtension objects<br/>and usable Gateway listeners"]
    GW --> RN["render embedded SHA-pinned operator with transforms:<br/>restricted network posture, TLS env, image replace,<br/>cert-manager DNS rewrites"]
    RN --> SSA["SSA deploy mcp-lifecycle-operator,<br/>validating + conversion webhooks"]
    SSA --> GC["label-scoped GC of stale resources"]
    GC --> CH{"conversion webhook serves v1 + v1beta1?<br/>paged LIST of all MCPServers"}
    CH -->|"pending, 410-safe"| DFR["defer platform-version handshake"]
    CH -->|"verified"| SVM["StorageVersionMigration mcpservers-v1,<br/>supported by OpenShift storage-version-migrator,<br/>bounded retry budget of 5"]
    SVM --> ST["status.availableMCPGateways + releases -> platform"]
```

## Dependencies

- **Hard:** cert-manager (webhook + conversion + metrics certs; hard gate with requeue), `migration.k8s.io StorageVersionMigration` (OpenShift storage-version-migrator).
- **Sibling:** `MCPGatewayExtension` + Gateway API Gateways — discovered for `status.availableMCPGateways` (the platform gateway surfaces to MCP consumers this way); owned operand creates HTTPRoutes on the discovered Gateways.
- **Platform:** **none of the env contract is implemented** — `APPLICATIONS_NAMESPACE` unread (operand lands in the module operator's own namespace), platform type hard-coded `OpenDataHub`; only `odh-mcplifecycleoperator-config` (handshake) and the `APIServer` TLS profile are consumed.

## Duty classification

Module reconciler: finite install orchestration; its two quasi-continuous loops (conversion LISTs, migration requeues) are bounded to the upgrade window and skip once settled. Continuous runtime duty is the domain operand's: per-`MCPServer` Deployment/Service/NetworkPolicy with verification handshake, `MCPGatewayBinding` → HTTPRoute registration, kuadrant registration, declaratively enforced restricted network posture.

## Migration rationale at this snapshot

Chart-deployable once the wrapper-owned **TLS-profile reaction** has a named home, like trainer and ray: the module projects the cluster TLS profile into the operand's `TLS_*` envs and restarts on change, and the vendored upstream controller is not shown applying later profile changes. Its remaining work — conversion-health gate and storage-version migration — is window-bounded and becomes installer stages or a bounded migration job.
