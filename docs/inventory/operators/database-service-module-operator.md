---
kind: operator
name: database-service-module-operator
role: module
module: databaseservice
---

# Database Service module operator

The following source notes describe the [operator snapshot](database-service-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/opendatahub-db-operator` @ `main@32fcc17` (existing clone; shipped variant: `red-hat-data-services/rhai-db-operator`). Helm-chart-packaged module (`config/chart`, generated from kustomize by `cmd/chartgen`).

## Operator identity

Cobra binary (`operator` + build-time `chartgen`). **Four CRs across two API groups**, and an unusual CRD split: the Helm chart ships only the **DatabaseService** singleton CRD (`services.platform.opendatahub.io/v1alpha1`, `default-db-operator`, **empty spec** — a pure enablement toggle); the operator installs the three workload-facing CRDs at runtime from an embedded kustomize bundle and **hot-registers their controllers after CRD establishment**:

- `DatabaseProvider` (`infrastructure.opendatahub.io/v1alpha1`, cluster; Internal or External) — supply
- `DatabaseClaim` / `SchemaClaim` (namespaced) — demand, created by consumers selecting a provider

The module singleton (a) installs operand CRDs/RBAC, (b) creates the well-known default Internal provider `rhai-db` (20Gi, admin-controlled immutable storage class, **no storage class by default**), and (c) aggregates health of all providers and claims into its status. **Runs its own PostgreSQL engine — does NOT wrap Percona/MariaDB or any third-party DB operator.** No webhooks (scaffolding inert).

## Platform data consumed

- Configuration is **viper-based with prefix `ODH_MODULE_OPERATOR_`** (defaults → ConfigMap files → env): the platform ConfigMap mounts at `/etc/controller/config` (`odh-databaseservice-config` carrying `platformType`, `platformVersion`, operator SA), `ODH_MODULE_OPERATOR_PLATFORM_TYPE` is consumed (feeds the framework release handshake). The controller image is overridden via `RELATED_IMAGE_ODH_DB_OPERATOR_IMAGE` (rhoai digest only). ⚠️ **`RELATED_IMAGE_POSTGRESQL_16_IMAGE` is consumed by the operator but never injected by the platform** — the handler's `RelatedImages` is empty and `manifests-config.yaml` has no entry, so platform installs fall back to the compiled `registry.redhat.io/rhel9/postgresql-16`, breaking disconnected installs until wired (see productization gaps below).
- `APPLICATIONS_NAMESPACE`/`MONITORING_NAMESPACE` — **not read**; the operator works from its own namespace.
- **⚠️ No infrastructure projection:** the platform handler produces an **empty module CR spec** ("do not project managementState or invent DSC-only fields") and reads the Platform CR **only in the delete path** — a **fail-closed SCC ownership filter**: the shared `odh-db-internal-postgres` SCC is deleted only when it carries the `db.infrastructure.opendatahub.io/internal-postgres-scc: owned` label **and** an ownerReference carrying the Platform CR's UID (distinguishing a platform-applied SCC from a standalone chart install; a Get error aborts cleanup). No cloud provider/region/storage class flows in — corrections to a common assumption; the **CCM has no database concept at all** (details below).
- OpenShift SCC `odh-db-internal-postgres` (UID 26): rendered by the chart only for OCP-class platforms; the operator verifies (never creates) it and binds the postgres SA via `resourceNames` RBAC.
- Monitoring: ServiceMonitor + ClusterRoleBinding granting the platform collector SA access (`monitoring.opendatahub.io/scrape` label convention). cert-manager required for Internal-provider TLS (probed, condition not crash).
- **Credential contract produced for consumers:** opaque Secret in the claim's namespace (name = claim name / `sc-<name>`), discrete keys — `host`, `port`, `user`, `password`, `dbname`, `sslmode`, `ca.crt`, `schema` — **no composed URI**, plus anti-drift annotation `db.infrastructure.opendatahub.io/credential-stamp` (sha256 of claim UID/role/password). Admin Secret `<provider>-admin`.

## Installation logic performed

Module pipeline: status aggregation (Provider/Claim health rollup, Degraded split provider-vs-claim) → embedded operand render/SSA (3 CRDs + `internal-provider-writer` RBAC) → await CRD establishment → hot-register provider/claim controllers → ensure default `rhai-db` provider. Provider-Internal: renders StatefulSet (pg_isready, TLS `ssl=on` via cert-manager, UID 26), RWO PVC, headless Service, SA + SCC binding, claim-adaptive NetworkPolicy (refreshed on claim events), initdb ConfigMap with extension bootstrap; explicit `OperationalLimitations` condition ("single PostgreSQL instance, no HA or automated backup"). Claims: provider resolution (exact/selector/priority), DB create gated on provider capability, extension allow-list (**`vector` only** day one), unique role + grants, connection Secret with rotation-on-tamper (`Owns(Secret)` + stamp hash). Finalizers revoke roles/`DROP ROLE`; `deletionPolicy=Delete` may drop only a DB the claim created. **Module removal retains data:** deletion blocks while claims bind the default provider, then detaches owner refs from the PVC and admin Secret so data survives.

## Install flow

```mermaid
flowchart TD
    CR["DatabaseService CR default-db-operator, empty spec"] --> AGG["status aggregation: provider + claim health rollup"]
    AGG --> RN["render embedded operand bundle:<br/>3 infrastructure CRDs + internal-provider-writer RBAC"]
    RN --> SSA["SSA deploy"]
    SSA --> AW{"CRDs established?"}
    AW -->|"requeue"| AW
    AW -->|"yes"| REG["hot-register provider + claim controllers on live manager"]
    REG --> DEF["ensure default Internal provider rhai-db, 20Gi, no storage class"]
    DEF --> ENG["Internal provider renders StatefulSet + PVC + headless Service<br/>+ SCC binding + claim-adaptive NetworkPolicy + initdb CM"]
    CLM["DatabaseClaim / SchemaClaim from a consumer"] --> PROV["resolve provider, create DB + role + grants,<br/>write connection Secret with anti-drift stamp"]
    PROV --> ENG
    DEF --> ST["ProviderHealth, ClaimHealth, releases -> platform"]
    DEL["module removal"] -.-> RET["blocks while claims bind default provider,<br/>then detaches PVC + admin Secret owner refs,<br/>operand pruning refused while instances exist"]
```

## Dependencies

- **Hard:** cert-manager (Internal-provider TLS; probed with a condition, not a crash); OpenShift SCC `odh-db-internal-postgres` on OCP-class platforms (chart-rendered, operator-verified).
- **Sibling:** none in code — **no module creates claims yet**; the credential-secret contract is ready for future consumers.
- **Platform:** viper `ODH_MODULE_OPERATOR_*` config via mounted `odh-databaseservice-config` (platformType/version, operator SA); monitoring ServiceMonitor + collector RBAC; Platform CR read only on the delete path (SCC ownership).
- **Operational:** `deletionPolicy=Delete` may drop only a DB the claim created; retained data by design.

## Deployed operands

The operator itself (`quay.io/opendatahub/odh-db-operator`) + the PostgreSQL-16 engine image. Nothing else.

## Duty classification

- **DatabaseService singleton — continuous supervisor** (default 3m requeue, indefinite aggregation).
- **Internal provider — the clearest continuous duty of all modules**: live StatefulSet/PVC/TLS certificate lifecycle (hash-triggered pod restarts), SCC binding, claim-adaptive NetworkPolicy, forever.
- **Claims — finite provisioning + continuous guardianship** (extension re-verification, Secret tamper-guard with rotation, provider outage reconciliation).
- Teardown — finite, deliberately slow, blocking on shared data.

## Consumer contract (deep dive) — what a binding module must satisfy

The claim API is fully specified and internally consistent; the gaps are on the platform side (below).

- **DatabaseClaim spec semantics:** `provider` = name XOR selector (selector winner = highest `db.infrastructure.opendatahub.io/selection-priority` annotation, already-bound claims keep their provider while it still matches); **omitted provider → the DatabaseService default**, resolved via `status.defaultProviderName` plus the `default-provider-of` annotation — providerless claims cannot silently rebind to a renamed or non-Internal provider. `database` omitted → the provider default (**`postgres` — the admin DB — for `rhai-db`**: a claim must name a database or accept the admin one; roles are bounded to the claim's database/schema either way). `extensions` allow-list `vector` only (Internal installs, External verifies against `pg_extension`, never creates). `deletionPolicy` default `Retain`; `Delete` may drop only a claim-**created**, named, non-default database with shared-use guards, and **reserved schemas** (`public`, `pg_*`, `information_schema`) are never dropped. SchemaClaim: `secretName` defaults `sc-<name>`, `schema` defaults to a sanitized namespace_name + hash, and a retained schema keeps the deleted claim's UID so recreating a same-named claim over it is rejected.
- **Binding-before-mutation (crash safety):** provider resolution persists `status.provider` with a 1s requeue **before any Postgres mutation** — a crash between role creation and status write cannot orphan the finalizer. Foreign-credential Secrets are rejected before any role work (ownerRef-UID or stamp match).
- **Credential Secret production:** two reconciles minimum; consumers must gate on `conditions[type=Provisioned]` (never `phase`); Secret is owner-referenced to the claim (so `Owns(Secret)` heals tampering by **rotation**, never reverting to the old credentials); keys are envFrom-safe discrete fields with the anti-drift stamp. **The platform operator ships a cluster-wide Warn-only ValidatingAdmissionPolicy asserting exactly this key set** for postgres-annotated Secrets (`config/connectionAPI/secret_postgres_validation.yaml`) — cross-repo enforcement of the contract, but Warn means hand-authored drift is not rejected.
- **External provider semantics:** admin Secret requires `host`/`user`/`password` (+ optional `port`, `sslmode` from the libpq allow-list, `ca.crt`); **`sslmode` defaults to `require`** on External (vs `disable` default for Internal claim Secrets) and with a CA is upgraded to verify-ca chain verification; create-DB/create-schema are **off unless explicitly listed** in `spec.capabilities` (missing-DB claims fail terminal, `DatabaseCreateNotAllowed`); server version detection **does not gate binding** — tested range 13–17 is reported in conditions, nothing more.
- **Removal semantics for consumers:** deleting a claim **deletes its credentials Secret explicitly** (foreign/colliding Secrets never touched), revokes the role, and pins cleanup to the bound provider via `status.provider` — it never re-resolves by selector, so it can never `DROP DATABASE` on the wrong backend. If the bound provider is already gone, the Secret goes but the role/schema cannot be revoked — **previously issued credentials may retain access until an admin disables the login**. Module removal: deletion is blocked while claims bind the default provider (`BlockingClaims`), the PVC + admin Secret survive with detached owner refs, and the infrastructure CRDs are pruned **after** drain (deleting them earlier would cascade every claim mid-finalizer).

## CCM/infrastructure linkage — resolved

The Cloud Controller Manager has **no database concept at all**: its chart universe is exactly lws/sail/gateway-api/rhcl and its `Dependencies` API has no database field — so there is no CCM-created provider/claim/RDS linkage, and the databaseservice module reaches clusters only through the standard componentCharts path. The `infrastructure.opendatahub.io` group is shared by **three trees without kind collision**: CCM's KubernetesEngine CRs, the platform's in-tree infra kinds (HardwareProfile, ServiceMesh, Serverless, Cert), and the db-operator's Provider/Claim CRDs (installed and pruned by the db-operator itself). The db-operator deliberately namespaces its labels under the `db.infrastructure.opendatahub.io` sub-domain. A future platform-side database kind in this group needs an explicit ownership decision.

## Productization gaps — built vs usable

1. **No claim creator exists** — no module references the claim kinds; the demand side is doc-only (`docs/component-adoption.md` is a manual walkthrough).
2. **`RELATED_IMAGE_POSTGRESQL_16_IMAGE` is not wired on the platform side** — the db-operator *expects* the platform to pass it, but the handler's `RelatedImages` is empty and `manifests-config.yaml` has no entry: platform installs silently fall back to the compiled `registry.redhat.io/rhel9/postgresql-16`, **breaking disconnected installs** until the digest is pinned and declared.
3. No published ODH-flavor operator image (rhoai digest only; the e2e suite skips pending it — RHOAIENG-96276).
4. No engine image upgrade path (no `image` field by design; config-compiled only; no major-upgrade story).
5. Claim-creation RBAC for consumers is undefined — no convenience ClusterRole shipping `databaseclaims/schemaclaims create` to module SAs or tenants.
6. No secret-name discovery surface (claim name or preemptive `secretName`; both immutable post-create).
7. No credential rotation workflow — recovery is rotate-on-loss/tamper; consumers must own pool reloads.
8. Engine monitoring hard-codes the collector SA/namespace defaults (per-install overrides needed) and is gated on service-CA — vanilla K8s installs get no engine metrics.
9. Extension story thin: claim-side allow-list is `vector`, provider-side allows three more; no version pinning.
10. WARN-only admission enforcement (ADR-0017 policy) and a **single-writer group risk** on `infrastructure.opendatahub.io` if the platform ever adds its own database kind.

## Migration rationale at this snapshot

Engine lifecycle, credential rotation-on-tamper, claim-adaptive NetworkPolicy.
