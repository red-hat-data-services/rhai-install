---
kind: operator
name: aihub-module-operator
role: module
module: aihub
---

# AIHub (Model Registry) module operator

The following source notes describe the [operator snapshot](aihub-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/model-registry-operator` @ `main@094a58c` (fresh clone). Kubeflow model-registry lineage; **the completed precedent for component→module migration**: the platform operator's in-tree ModelRegistry component controller was deleted outright (commit `0c0c99132`, "migrate to out-of-tree AIHub module"); what remains platform-side is only a v2→v3 conversion shim (`registriesNamespace` → `instancesNamespace`). The shipped DSC v3 field is `spec.components.aiHub`.

## Operator identity

One binary, three controllers selected by cobra subcommand (`modelregistry` default, `catalog`, `aihub`):

- **`AIHubReconciler`** (module CR, singleton `default-aihub`) renders the bundled child-operator bundle and SSA-applies it — with **legacy owner adoption** (`deploy.WithLegacyOwners` for the pre-migration `components.platform.opendatahub.io/ModelRegistry` owner refs) and delete-and-recreate for child Deployments with incompatible immutable selectors (upgrade from the legacy single-operator install). It then waits for both child Deployments and creates the singleton `Catalog` CR.
- **`ModelRegistryReconciler`** (per-instance, `modelregistry.opendatahub.io/v1alpha1`+`v1beta1` hub) — the child operator deployed by AIHub; reconciles user `ModelRegistry` CRs.
- **`CatalogReconciler`** (`aihub.opendatahub.io/v1alpha1` singleton `catalog`) — deploys the model-catalog service with its own catalog Postgres.
- Webhooks on ModelRegistry (defaulting/validating, conversion v1beta1↔v1alpha1) and Catalog — deployed in the child processes, not the module CR path.

## Platform data consumed

- `RELATED_IMAGE_*` — heavy consumer; the module CR handler's list matches the operator's defaults exactly (`RELATED_IMAGE_ODH_MODEL_REGISTRY_{,OPERATOR,JOB_ASYNC_UPLOAD}_IMAGE`, `..._ODH_MODEL_METADATA_COLLECTION_IMAGE`, `..._ODH_MODEL_PERFORMANCE_DATA_IMAGE`, `..._POSTGRESQL_16_IMAGE`, `..._ODH_KUBE_RBAC_PROXY_IMAGE`, `..._RHAI_AI_HUB_CATALOG_IMAGE`); AIHub stamps them down into the child operator Deployments.
- `APPLICATIONS_NAMESPACE` / `MONITORING_NAMESPACE` / `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read as env**; namespaces arrive via the AIHub CR **spec** (`applicationNamespace`, `instancesNamespace` — projected by the platform handler from the DSCI applications namespace; `spec.gateway.domain` from GatewayConfig status — see the platform contract above), then stamped into children as `REGISTRIES_NAMESPACE`/`HTTPROUTE_NAMESPACE`/`GATEWAY_DOMAIN`.
- Platform ConfigMap `odh-modelregistry-config` (`platformVersion`) — dedicated field-selected watch; appends the platform release to `status.releases`. Release versions otherwise from `component_metadata.yaml`.
- **`Auth` service CR (`services.platform.opendatahub.io/v1alpha1 Auth`)** — the catalog controller reads `spec.adminGroups` and watches it: a direct platform-service consumption.
- `config.openshift.io` Ingress domain + Proxy (catalog import egress) + cluster TLS profile (metrics/webhook TLS with restart-on-change).
- `odh-trusted-ca-bundle` is mounted into aihub and catalog managers (`/etc/pki/tls/custom`) but never referenced in Go code — presumed implicit UBI CA-bundle consumption (flagged for confirmation).
- Gateway: per-instance HTTPRoutes + shared ReferenceGrant from `spec.gateway.domain` templates, or legacy OpenShift Routes when no gateway.
- **⚠️ DatabaseService: not consumed.** ModelRegistry CRs carry their own DB config (`spec.postgres` or `spec.mysql`, one mandatory): either an operator-generated in-cluster PostgreSQL (`spec.postgres.generateDeployment: true` — Deployment/PVC/Service/NetworkPolicy + `<name>-postgres-credentials` Secret) or an external DB via `passwordSecret` + TLS refs. **No `DatabaseClaim`/`SchemaClaim` creation exists in either repo or the platform operator** — binding a registry to the shared `rhai-db` provider is manual today (create a claim, transcribe the claim Secret into the CR). The legacy MariaDB `mlmdb` is gone entirely.

## Installation logic performed

AIHub: instances-namespace ensure (deliberately **not** owner-referenced — orphan preferred over cascading user data), bundle render/apply (CRD-first order), incompatible-selector child-Deployment upgrade, runtime-created ServiceMonitor when `monitoring.coreos.com` exists, async-upload Template `JOB_IMAGE` stamping. Finalizer `aihub.opendatahub.io/finalizer` with **ordered teardown**: delete the owned Catalog CR, wait, and if the catalog operator is gone AIHub **takes over Catalog finalization itself** (HTTPRoute, auth-delegator binding, proxy config, stuck finalizer). ModelRegistry: in-place spec migrations at reconcile time (OAuthProxy→kube-rbac-proxy), full per-instance object set (~10 objects), pod-level DB error extraction into status; a one-shot storage-version migration manager (v1alpha1→v1beta1 via StorageVersionMigration CRs) in the modelregistry command. Conditions back to platform: `Ready`, `ProvisioningSucceeded`, `ModelRegistryReady`, `CatalogReady`, `CatalogDataReady`, `Degraded`.

## Install flow

```mermaid
flowchart TD
    CR["AIHub CR default-aihub"] --> NS["ensure instances namespace, deliberately no owner ref"]
    NS --> RN["render child-operator bundle: modelregistry + catalog managers"]
    RN --> STAMP["stamp child Deployments: images, REGISTRIES_NAMESPACE,<br/>HTTPROUTE_NAMESPACE, GATEWAY_DOMAIN"]
    STAMP --> SSA["SSA deploy CRD-first,<br/>WithLegacyOwners adopts old in-tree ModelRegistry refs"]
    SSA --> RDY{"both child deployments Available?"}
    RDY -->|"requeue 15s"| SSA
    RDY -->|"yes"| CAT["create singleton Catalog CR"]
    CAT --> MRC["ModelRegistry child operator per instance:<br/>rest proxy + kube-rbac-proxy + HTTPRoute + ReferenceGrant,<br/>optional generated Postgres + credentials Secret"]
    CAT --> CTC["catalog controller: model-catalog + own Postgres,<br/>reads Auth CR adminGroups"]
    MRC --> ST["Ready, ModelRegistryReady, CatalogReady -> platform"]
    DEL["deletion"] -.-> ORD["ordered teardown: delete Catalog first, wait,<br/>take over catalog finalization if child gone"]
```

## Dependencies

- **Hard:** none at module level (self-contained bundle; DB per instance — generated Postgres or external).
- **Sibling:** kserve receives this module's managementState in the Kserve CR spec; odh-model-controller locates the registry namespace via DSC status at startup.
- **Platform:** namespaces + `spec.gateway.domain` arrive via CR spec projection; `odh-modelregistry-config` version handshake; `odh-trusted-ca-bundle` mounted (implicit UBI consumption); `Auth` CR read by the catalog; OpenShift Ingress domain + Proxy for catalog egress.
- **Notable absence:** `DatabaseService`/`DatabaseClaim` — no code path; registry DB binding is manual today.

## Deployed operands

model-registry server (`model-registry proxy` REST + **embedded mlmd gRPC** against Postgres), its operator image, per-instance + catalog PostgreSQL-16 (sclorg), kube-rbac-proxy sidecars, catalog data images (metadata collection / performance data / combined RHAI catalog image), job-async-upload, legacy oauth-proxy (migration path only).

## Duty classification

- **AIHub — continuous module supervisor**: watch-driven + 15s requeues while children converge, never "finishes"; child-deploy work is finite and idempotent.
- **ModelRegistry — predominantly finite provisioning** with a continuous availability/drift tail (requeue only while the instance Deployment is unavailable).
- **Catalog — continuous** (activation/rollout monitoring, cooldown loops, Auth-CR reaction).
- Storage migration manager — finite (one-shot).

## Migration rationale at this snapshot

Wrapper is thin; per-instance ModelRegistry CRs stay with the child controller regardless.
