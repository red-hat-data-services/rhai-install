---
kind: operator
name: feast-module-operator
role: module
module: data
---

# Feast (Data) module operator

The following source notes describe the [operator snapshot](feast-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline. The later assessment found a five-minute requeue and additional DCH and registry responsibilities.

**Repo:** `opendatahub-io/feast-module-operator` @ `RHAI-136821-kube-linter@1ba9d40`. Wraps the **upstream feast-operator 0.68.0**; per-feature-store CRs (`feast.dev/v1 FeatureStore`) belong to the wrapped operator, not the module.

## Operator identity

Framework reconciler for the singleton `FeastOperator` CR; an installer of another operator — strictly one level of indirection (module deploys `feast-operator-controller-manager`, which reconciles FeatureStores into feature-server fleets). No webhooks. The module and the deployed feast-operator share a **cross-repo finalizer contract** over the `feast-capabilities-config` ConfigMap.

## Platform data consumed

- Viper config with `ODH_MODULE_OPERATOR_` prefix: `APPLICATIONS_NAMESPACE` (cache scope, render target, GC scope), `ODH_MODULE_OPERATOR_PLATFORM_TYPE` (selects `overlays/odh` vs `overlays/rhoai`), `PLATFORM_VERSION` (handshake + upgrade hook).
- `RELATED_IMAGE_ODH_FEAST_OPERATOR_IMAGE`, `..._ODH_FEATURE_SERVER_IMAGE`, `..._ODH_KUBE_RBAC_PROXY_IMAGE` via params.env rewrite.
- `spec.oidc.issuerURL` — projected from GatewayConfig by the platform handler (documented "Set at deploy time by the ODH operator from GatewayConfig") → `OIDC_ISSUER_URL` param; no direct GatewayConfig read.
- Platform ConfigMap `odh-data-config` (`platformVersion`) — upgrade gate + `status.releases`.
- `spec.capabilities` (`{featureStore, dataRegistry}.managementState`) — the DSC projection the handler must write in full.
- **Sibling MLflow RBAC** (`mlflows get;list;watch`) mirrored into the deployed feast-operator's role — operand-serving, for MLflow discovery (see mlflow section).

## Installation logic performed

Pipeline: overlay preselect → upgrade hook (no-op today) → OIDC param write → **data-registry namespace choreography** (creates/labels `rhoai-data-registry`; on Removed removes the label **but keeps the namespace and data**) → **capabilities handshake ConfigMap** (`featureStoreEnabled`/`dataRegistryEnabled`/`dataRegistryNamespace`) with a hash-annotation forced rolling restart of the feast-operator (it reads the ConfigMap only at startup) → release actions → kustomize render → stale-selector Deployment migration → SSA. Deploys: `feast.dev` FeatureStore CRD, feast-operator Deployment, SA/RBAC incl. `system:auth-delegator` + tokenreview/subjectaccessreview (operand's kubernetes-auth), metrics Service (+ServiceMonitor in rhoai overlay). **Uninstall is a cross-repo protocol:** writes disabled capabilities, rolls the operator, deletes the ConfigMap while holding its own finalizer, then **waits up to 5 minutes for the feast operator's `feast.dev/capabilities-config-cleanup` finalizer** (Data Registry teardown complete) before finishing.

## Install flow

```mermaid
flowchart TD
    CR["FeastOperator CR default-feastoperator"] --> OIDC["spec.oidc.issuerURL, projected from GatewayConfig,<br/>written to params"]
    OIDC --> NSR["data-registry namespace choreography:<br/>label rhoai-data-registry, keep data on removal"]
    NSR --> CAP["capabilities ConfigMap feast-capabilities-config,<br/>capabilities-hash annotation forces feast-operator restart"]
    CAP --> RN["kustomize render, overlay odh / rhoai by platform type"]
    RN --> MIG["stale-selector feast-operator Deployment migration"]
    MIG --> SSA["SSA deploy"]
    SSA --> OPS["feast-operator Deployment + feast.dev FeatureStore CRD<br/>+ system:auth-delegator + tokenreview RBAC"]
    OPS --> FS["deployed feast-operator reconciles FeatureStores:<br/>feature-server fleets, Cli CronJobs, MLflow discovery"]
    DEL["uninstall"] -.-> PROT["cross-repo protocol: write disabled capabilities,<br/>roll operator, delete CM under own finalizer,<br/>wait up to 5 min for feast.dev/capabilities-config-cleanup"]
    OPS --> ST["DeploymentsAvailable -> Ready + platform release"]
```

## Dependencies

- **Hard:** none at module level; the deployed feast-operator owns the runtime surface.
- **Sibling:** `MLflow` CRs — RBAC mirrored into the deployed feast-operator's role for tracking-URI discovery (operand-serving).
- **Platform:** full viper `ODH_MODULE_OPERATOR_*` env (namespace, platform type, version); `spec.oidc` from GatewayConfig projection; `spec.capabilities` from the DSC `data` stanza (handler must write the full block); `odh-data-config` handshake watched.
- **Operational:** even its uninstall is a bounded cross-repo protocol with the deployed operator's finalizer.

## Deployed operands

feast-operator + feature-server (feastdev, overridable), kubectl/ose-cli CronJob image (not platform-overridable), kube-rbac-proxy. Feast 0.68.0 pin.

## Duty classification

Module reconciler is **finite/install-orchestration dominated** (no periodic requeue of its own); its one stateful responsibility is the ordered uninstall wait, which runs only during deletion. Continuous duties live one level down in the deployed feast-operator (FeatureStore fleets, materialization CronJobs, MLflow discovery). **Key asymmetry vs MLflow:** the feast module is a pure installer of another operator; even its uninstall is a cross-repo protocol.

## Migration rationale at this snapshot

This review treated the wrapper as an installer of the upstream Feast operator and proposed moving the uninstall protocol to a bounded migration job. The December 16 assessment also covers DCH and registry responsibilities.
