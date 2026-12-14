---
title: Module Operator Inventory
status: draft
date: 2026-12-11
role: evidence inventory for the operator migration options (embedded vs standalone, source inventory)
---

# Module Operator Inventory

This inventory answers, from source, the question the [operator migration options](operator-migration-options.md) proposal poses as its source-inventory evidence base: what is embedded in the platform operator today versus available standalone. For every module operator RHAI ships it records: what data the module consumes from the platform, what installation logic it performs, what operands it deploys, and which of its duties are **continuous** (acting outside install, upgrade, and migration windows) versus **finite** (install-window orchestration only) — the continuous-versus-finite categorization this inventory uses and the [migration proposal](operator-migration-options.md) builds its loss assessment on.

The machine-readable companion to this report is [module-operator-repos.yaml](module-operator-repos.yaml), which tracks each module/component to its implementing repositories, manifest sources, and pins.

## Method and sources

- **Platform operator:** `opendatahub-io/opendatahub-operator` at `main@1dd94383b` — the shipped module set is authoritative there: `internal/controller/modules/builtin/handlers.go` (16 registered modules), `api/datasciencecluster/v2/datasciencecluster_types.go` (DSC component stanzas), `manifests-config.yaml` (per-module repo and ref pins), and `pkg/cluster/gvk/gvk.go` (module CR GVKs).
- **Module operators:** analyzed in their own repositories (checkout states noted per module; most local clones sit on recent kube-linter working branches). Mapping from module to repository comes from `manifests-config.yaml` — the operator vendors their manifests from each module repo's `config` tree. Only the **shipped RHAI variant** is tracked: the odh/rhoai per-platform pin duality in `manifests-config.yaml` is an artifact of the current two-product build that Boring Builds collapses, so [module-operator-repos.yaml](module-operator-repos.yaml) records a single `shippedManifests` pin per module and ignores the second platform's pins.
- Classification of *continuous* versus *finite* duty follows the definition in the [migration options proposal](operator-migration-options.md): a duty is continuous when it must act outside install, upgrade, and migration windows — runtime-event reaction, drift correction of resources that mutate on their own, credential/trust rotation. Work that only orchestrates installation, one-time upgrade migrations, or removal is finite.

Every module analysis below cites files in its module's repository (paths repo-relative, repo stated per section).

## Platform contract, platform side

This section is what the platform operator does *to and for* every module operator, extracted from the platform operator source. It is the baseline against which each module's consumption is measured.

### Installation pipeline (platform → module)

The DSC controller's module pipeline (`internal/controller/modules/`, documented in its README):

1. `provisionModules` — each registered module handler (`builtin/handlers.go`) contributes its **operator manifests**, either a Helm chart (`ChartDir`: dashboard, workbenches, feast/data, databaseservice, monitoring) or a kustomize bundle rendered from the module repo's `config` tree (`ManifestDir`: kserve, aipipelines, aihub, ogx, trainer, ray, sparkoperator, trustyai, mlflowoperator, aigateway, mcplifecycleoperator), and one singleton **module CR** built by `BuildModuleCR` from the DSC component stanza.
2. Renders (helm/kustomize actions), then `deploy.NewAction` SSA-applies everything: module operator Deployment, RBAC, CRDs, service accounts, plus the module CR. The platform sets `platform.opendatahub.io/part-of` labels and its annotations on **all** applied resources and injects a controller owner reference (dynamic ownership) — deleting the DSC cascades GC over every module resource. CRDs are the exception: applied via a dedicated path, never owner-referenced, never GC'd by the platform.
3. `updateModuleStatus` reads each module CR's `status.conditions` and `status.observedGeneration` into the DSC `ModulesReady` condition, propagating `Degraded` and staleness (generation lag).
4. `gc.NewAction` deletes platform-owned resources that disappeared from the rendered set (module disabled → its operator resources go).
5. Disabled modules get **two-phase cleanup**: phase 1 deletes the module CR but keeps the operator running so it can run finalizers over its operands; phase 2 renders the chart/bundle again and deletes the operator resources.

Either packaging form ends up as flattened resources in the same SSA apply — the "envelope" is the platform operator's render pipeline, not Helm itself except for the chart-based five.

### Data the platform puts into every module operator

| Channel | Content | Source |
|---|---|---|
| Module CR spec | The DSC component stanza (`CommonSpec`: replicas, overrides, specific spec fields) projected verbatim by each handler's `BuildModuleCR` | `internal/controller/modules/*/handler.go` |
| Module CR spec, platform-resolved fields | `applicationsNamespace` (ray, trainer), `gateway.domain` from the `GatewayConfig` status domain (aihub, dashboard, mlflowoperator, workbenches — `ModuleCRConfig`), `modelRegistry.managementState` sibling state (kserve), release-derived display/platform type (dashboard, mlflowoperator, workbenches) | handler `BuildModuleCR` + `ModuleCRConfig` (`modules/types.go:233`) |
| Env injection into the module operator Deployment | `APPLICATIONS_NAMESPACE` (always), `MONITORING_NAMESPACE` (when monitoring configured), `ODH_MODULE_OPERATOR_PLATFORM_TYPE` (platform identity), `RELATED_IMAGE_*` scoped per module via `GetRelatedImages()`, plus the controller container image itself overridden from the platform's pin. Names are a contract: unprefixed, exact. | `modules_controller_actions_inject_env.go` (the README documents the contract) |
| Platform ConfigMap | One ConfigMap per module in the applications namespace: `odh-<module>-config` with `platformVersion` and (XKS) `CERT_MANAGER_*` keys | `modules_controller_actions_platform_config.go` |
| Trusted CA | `odh-trusted-ca-bundle` ConfigMap in target namespaces: DSCI `spec.trustedCABundle.customCABundle` plus the OpenShift cluster CA (via the `config.openshift.io/inject-trusted-cabundle` label so CNO maintains `ca-bundle.crt`). Module operators typically mount this. | `internal/controller/services/certconfigmapgenerator` |
| Labels/annotations | `platform.opendatahub.io/part-of: <module>` on everything rendered; `platform.opendatahub.io/version`; the platform finalizer on module CRs | deploy action + handlers |

### Platform services whose data modules consume

| Service | CR | What it produces that modules/operands consume |
|---|---|---|
| `auth` | `services.platform.opendatahub.io/v1alpha1 Auth` (singleton `auth`) | RoleBindings/ClusterRoleBindings granting DSCI-specified admin and allowed groups, default group management, conditional MaAS/Kuadrant admin roles (`internal/controller/services/auth/auth_controller_actions.go`) |
| `gateway` | `GatewayConfig` (singleton `default-gateway`) | The shared HTTPS entrypoint: GatewayClass + Gateway (OcpRoute or LoadBalancer ingress), TLS (service CA/cert-manager), per-target kube-auth-proxy (OAuth or OIDC), HTTPRoutes, OCP routes. Its `status.domain` is injected into module CRs for aihub, dashboard, mlflowoperator, workbenches |
| `certconfigmapgenerator` | none (DSCI-driven) | `odh-trusted-ca-bundle` distribution (see above) |
| `setupcontroller` | none (DSCI-driven) | cluster precondition checks at DSCI reconcile |
| `monitoring` module | `services.platform.opendatahub.io/v1alpha1 Monitoring` | The odh-observability chart (Grafana/Perses dashboards, Prometheus rules) in `MONITORING_NAMESPACE`; other modules render dashboards into the same namespace |

DSCI additionally creates the applications namespace, monitoring namespace and its role bindings, and hardware profiles (`internal/controller/dscinitialization/`).

### In-tree components and deprecated stanzas

Only **one** component still reconciles inside the platform operator today:

- **Kueue** (`internal/controller/components/kueue`) — and it is **not an embedded operand**: the platform operator never deploys Kueue images. It is a *gate + config projection* in front of an **externally installed** Red Hat `kueue-operator` (OLM/ClusterExtension, `openshift-kueue-operator`). Only `Unmanaged` is supported (`Managed` is rejected by a precondition); the component translates the `kueue-manager-config` ConfigMap into the external operator's `Kueue` CR (`cluster`, integrations mapped with version gates), optionally creates default ResourceFlavors/ClusterQueue/LocalQueues (DSC `spec.components.kueue.autoCreateQueues`, default false; shipped sample default `Removed`), and binds the `Auth` service adminGroups to a `kueue-admin-rolebinding`. See the kueue section below.

The **in-tree ModelRegistry component was deleted** (commit `0c0c99132`, "migrate to out-of-tree AIHub module") — the shipped component is the `aihub` module (model-registry-operator), and what remains in-tree are the DSC v2 API types plus a v2→v3 conversion shim mapping `registriesNamespace` → `instancesNamespace` (`api/datasciencecluster/v2/datasciencecluster_conversion.go`). Note that `internal/controller/components/registry` is the *generic component-handler registry* (DAG/runlevel machinery), not a ModelRegistry controller.

DSC v2 keeps deprecated fields `trainingoperator` and `llamastackoperator`, with retirement enforced by the DSC v2 validating webhook (replaced by `trainer` and `ogx` modules). Legacy `modelmeshserving`, `codeflare`, `modelsasservice` kinds remain for conversion only; MaaS survives as an AIGateway submodule.

A second manager, the **Cloud Controller Manager (CCM)** (`cmd/cloudmanager`), renders the four cluster-wide dependency charts (lws, sail/istio, gateway-api, rhcl/kuadrant) from odh-gitops — but only on **xKS** installs, driven by provider `KubernetesEngine` CRs created by the xKS install chart (see dependency charts section).

---

## Service deep dive: gatewayconfig — the shared entrypoint machinery

What follows is the first-hand read of `internal/controller/services/gateway/` (plus `api/services/v1alpha1/gateway_types.go` and the templates in `resources/`). It is the answer to "how does the platform's HTTPS entrypoint actually work".

### Who owns it

The `default-gateway` `GatewayConfig` CR is **created by the DSCInitialization controller** — `dscinitialization_controller.go:247` ("CreateGatewayConfig, always have one in the cluster but up to user to config") — and the DSCI controller *watches* for its absence and reconciles to recreate it (`watchGatewayConfigResource`). The created CR carries a **controller ownerRef to the DSCI instance**, so deleting DSCI cascades GatewayConfig deletion; a user deleting only the CR gets it recreated with defaults (spec edits lost). Its **spec** stays user-editable (ingressMode, domain, subdomain, additional ingresses, OIDC, certificate, proxy sizing) — and `ingressMode`, when left empty, is **auto-detected from Istio's generated Service type and written back into the CR**. The service's `GetManagementState` is hard-coded **Managed** — the shared entrypoint cannot be disabled per-platform.

### The data plane: Envoy, wired through Istio API objects

Two constants tell the whole story (`gateway_support.go:44-51`): the GatewayClass `data-science-gateway-class` is anchored to controllerName `openshift.io/gateway-controller/v1` on OpenShift and `istio.io/gateway-controller` on XKS — on both platforms the Gateway API `Gateway` object is implemented by an **Istio/Service-Mesh-managed Envoy fleet** (on OCP the cluster-shipped OpenShift Service Mesh gateway implementation; on XKS the CCM's sail-operator chart installs standard Istio). The service leans on Istio specifics throughout: it reads Istio's **auto-generated Service** `<gateway>-<gatewayclass>`, sets the `istio.io/rev` revision label, forces it to `ClusterIP` in OcpRoute mode via a gateway-namespace **ConfigMap** (`data-science-gateway-config`), and injects the actual behavior through **Istio CRDs**: an `EnvoyFilter` (`data-science-authn-filter`) and a `DestinationRule` (`data-science-tls-rule`), owned dynamically with CRD-gated watches. Definitive fact for the migration: the "gateway service" is a thin controller over a *mesh* implementation — **Istio is a hard dependency of the platform entrypoint on both OCP and XKS**; whatever replaces the platform operator must either keep that contract or replace it with native Gateway API policy — e.g. BackendTLSPolicy plus an ext-auth provider interface.

### Topology and naming

- Gateway namespace: `openshift-ingress` on OCP (**it shares the ingress routers' namespace**), `rh-ai-gateway` on XKS.
- Gateway `data-science-gateway` / XKS `rh-ai-gateway`, listener `https` :443 TLS-terminate, plus a `https-legacy` listener in LoadBalancer mode.
- Hostname: `spec.subdomain` (default **`rh-ai`; legacy `data-science-gateway`**) over `spec.domain` or the cluster ingress domain (`config.openshift.io/Ingress`) — `GetFQDN` / `resolveGatewayHostname`; `GetGatewayDomain` reads the *live Gateway listener* hostname first, so `status.domain` projected into module CRs reflects the reconciled truth, not the spec.
- OCP exposure: a **reencrypt Route** (`gateway-ocp-route.tmpl.yaml`) named after the gateway in `openshift-ingress`, `router.openshift.io/service-ca-certificate: "true"`, optional `haproxy.router.openshift.io/timeout` — which auto-floors to 60s against the default IngressController's server timeout (OCP's 30s default is raised; `docs/gateway-route-timeouts.md`). LoadBalancer mode instead uses a cloud LB service.

### The binding model — how modules attach

`createGateway` (`gateway_support.go:401+`) sets listener `AllowedRoutes` to a namespace selector matching **exactly two namespaces: the gateway namespace and the applications namespace**. That single line defines the platform's exposure model:

- Every module HTTPRoute (dashboard, mlflow `/mlflow` + artifacts, model-registry instances, workbench notebook routes, EvalHub/MCP routes…) lives in (or is allowed from) the applications namespace and `parentRef`s the gateway.
- The OAuth callback HTTPRoute (`oauth2/callback` → kube-auth-proxy) lives in the gateway namespace.
- Nothing else in the cluster can attach — and **no `ReferenceGrant` exists anywhere in the platform**; cross-namespace `parentRef` attachment is served purely by that listener allow-list under the Istio Gateway API implementation. Binding therefore requires only the gateway *name* (convention), which is why *baked* names (kserve's `openshift-ingress/openshift-ai-inference`, aigateway's separate `maas-default-gateway` — a second, independent gateway following the same pattern) work without any `GatewayConfig` read.
- Additional ingresses publish a **`gatewayRef` contract** on `status.additionalIngresses[]` explicitly "for component HTTPRoute parentRefs" — workbenches is the reference consumer, projecting them into `spec.ingresses` for the notebook controller's route placement.

### The authentication machinery, per target ("target" = default gateway + one per additional ingress)

From `gateway_controller_actions.go:186+` and `gateway_auth_targets.go` — `prepareAuthProxy` builds, per target: a creds Secret (`kube-auth-proxy[-<ingress>]-creds`: clientID/secret/cookie — the client secret re-randomized on change, the cookie secret deliberately **reused across rotates to preserve sessions**), an **`OauthClient` named `data-science`** (integrated OAuth mode; legacy `odh` from 3.3; `grantMethod auto` default / `prompt` for additional ingresses) redirecting to `https://<hostname>/oauth2/callback`, or an OIDC configuration from `spec.oidc` (client secret read from the admin-owned Secret **every reconcile** — rotation-safe); a `kube-auth-proxy` Deployment (**`--upstream=static://200` — a pure ext_authz service, never in the request data path**; HPA min 2 / max `spec.authProxyMaxReplicas` default 10) + Service :8443 + NetworkPolicy + SA with a **`system:auth-delegator` ClusterRoleBinding** (service-account bearer tokens validated via TokenReview — `spec.enableK8sTokenValidation`, QPS/burst/cache-TTL tunables); a cert-manager Certificate on XKS (service-CA on OCP); the callback HTTPRoute; the **EnvoyFilter**; the DestinationRule; a credentials/CA **rollout hash** annotation that restarts proxy pods on secret rotation. Additional-ingress targets are fully parallel stacks with **distinct cookie names** (`_oauth2_proxy_<name>`, dashes→underscores) so concurrent logins across ingresses don't collide.

Auth mode selection is **cluster-state-driven**, not spec-driven: `GetClusterAuthenticationMode` reads `config.openshift.io/Authentication` — `IntegratedOAuth` → oauth proxy + OauthClient; `OIDC` → oidc template requiring `spec.oidc` (else Ready=False with "OIDC mode without config"); **`None`/custom → no proxy at all is deployed and Ready=True** ("cluster uses external authentication" — e.g. custom front-door auth still works because the EnvoyFilter is preserved).

### The EnvoyFilter — the actual product of this service

`resources/envoyfilter-authn.tmpl.yaml` is where entrypoint behavior lives, two patches inserted before `envoy.filters.http.router` in the GATEWAY context:

1. **`ext_authz`** → `https://kube-auth-proxy.<gateway-ns>.svc:8443/oauth2/auth` with `spec.authProxyTimeout`, passing `cookie`, `authorization`, `user-agent` in, and taking `x-auth-request-user/email/access-token` + `authorization` back.
2. **Lua filter** — post-auth header surgery: `x-auth-request-access-token` → sets `x-forwarded-access-token` and replaces `Authorization: Bearer <token>`; strips every `_oauth2_proxy*` cookie before the request reaches the backend; in OIDC mode forwards the ID token instead.

`x-forwarded-access-token` is the header the **dashboard backend** authenticates with — the service defines the platform's session/token contract end to end, from OAuth dance to backend `SubjectAccessReview`.

### Reconcile pipeline (actual order, `gateway_controller.go:258+`)

`reportDeprecatedNetworkPolicyConfig` → `syncAdditionalIngressStatus` → `createGatewayInfrastructure` (GatewayClass, Gateways per ingress, mode-change swap, cert secret: service-CA / cert-manager / self-signed-or-provided per `spec.certificate`) → `createKubeAuthProxyInfrastructure` (auth mode detection, per-target proxies) → `cleanupKubeAuthProxyResources` → `createOCPRoutes` (one reencrypt Route per gateway; additional ingresses select a specific IngressController via validated `routeLabels` shards) → `createDashboardRedirects` (legacy-hostname → new-hostname nginx service, created because the controller **watches the Dashboard CR** — later adopted by the dashboard module via `WithLegacyOwners`) → template render (cache disabled — template data depends on watched cluster state like the default IngressController) → SSA deploy → per-ingress readiness sync → status → GC with **failed-auth-target preservation** (an ingress whose auth prep failed this pass keeps its existing stack — never tear down auth that is serving).

Watches that make it continuous: gateway cert + referenced secrets (+XKS cert-manager secrets), **every HTTPRoute referencing the default gateway**, the Dashboard CR (create/delete), APIServer TLS-profile changes, **cluster Authentication changes** (auth mode flips redeploy the proxy), plus the Gateway API CRD itself.

### How it interacts with the system — the full request path

```mermaid
flowchart TD
    U["browser request rh-ai.domain"] --> R["OpenShift router, Route data-science-gateway,<br/>reencrypt + CA + timeout floor"]
    R --> S["Gateway service, port 443 - Envoy fleet,<br/>GatewayClass data-science-gateway-class"]
    S --> EF["EnvoyFilter data-science-authn-filter<br/>ext_authz before router"]
    EF -->|"cookie or bearer"| KAP["kube-auth-proxy, HPA 2-10,<br/>oauth2/auth on :8443"]
    KAP -->|"302 no session"| OA["OauthClient data-science -> <br/>cluster OAuth -> callback HTTPRoute oauth2/callback"]
    OA --> KAP
    KAP -->|"202 + x-auth-request-*"| L["Lua filter: set x-forwarded-access-token,<br/>Authorization Bearer, strip _oauth2_proxy cookies"]
    L --> RT["HTTPRoute matching: dashboard, mlflow, model registry,<br/>notebooks, EvalHub, MCP routes in apps ns"]
    RT --> B["module backends receive the users token,<br/>dashboard core-bff authorizes via SubjectAccessReview"]
```

### Attachment topology — three tiers, two lanes

Not every module relates to the gateway the same way, and one entire traffic lane is *invisible* to the GatewayConfig service:

**Lane 1 — `data-science-gateway` (this service).** User/UI traffic, browser-session authenticated by the shared ext_authz chain. **Direct attachers** — module operators/operands that create HTTPRoutes ParentRef-ing it: dashboard, mlflow (`/mlflow` + the artifacts rewrite route), model-registry instances (with cross-namespace ReferenceGrants), every workbenches Notebook (via the projected `spec.ingresses`), trustyai EvalHub and NemoGuardrails routes.

**Lane 2 — the inference ingress (`openshift-ai-inference` / `maas-default-gateway`).** Model-serving traffic rides a *different* Gateway in the same namespace, **not created by the GatewayConfig service**: kserve bakes `"kserveIngressGateway": "openshift-ingress/openshift-ai-inference"` into `inferenceservice-config` (`config/overlays/odh/patches/inferenceservice-config-patch.yaml:35`), MaaS assumptions point at `maas-default-gateway`, and this lane is guarded by Kuadrant policies and API-key/token auth rather than kube-auth-proxy sessions. odh-model-controller applies its runtime EnvoyFilters *here* — deliberately skipping Gateways owned by GatewayConfig. **Nothing in the platform operator reconciles this lane's identity:** it is convention all the way down, and renaming it silently breaks model serving while every gateway condition stays green — the sharpest instance of the baked-value finding: workload verification would not catch it, and the integration duty has no component-level fallback.

**Tier classification of consumers (replaceability exposure):**

| Tier | Modules | Breaks when… |
|---|---|---|
| **Direct attachers** (HTTPRoute on Lane 1) | dashboard, mlflow, modelregistry, workbenches, trustyai | gateway name/namespace, AllowedRoutes allow-list, or the auth filter changes |
| **Indirect consumers** (identity only) | trainer, kueue, DSP-as-CR, ray/spark workloads — **no Route/HTTPRoute at all** in their manifests; their UX is the dashboard frontend talking to the Kubernetes API with the user's token | the **token contract** (`x-forwarded-access-token` / `Authorization: Bearer`) changes |
| **Second-lane users** (baked inference identity) | kserve ISVCs, MaaS gateway traffic | the *inference* gateway's baked name drifts — undetected by this service |

Trainer is the clean example of the middle tier: verified — trainer-operator renders no Route and no HTTPRoute anywhere; it is attached to the gateway *at most indirectly*, through the dashboard's route and the EnvoyFilter's forwarded token.

### Dependencies

- **Hard (OCP):** OpenShift router + `config.openshift.io` (Ingress domain, Authentication, IngressController for the timeout floor), OAuth apiserver (OauthClient), TokenReview, service-CA — and, resolved, the **OpenShift Service Mesh (Istio) Gateway API implementation** claimed by `openshift.io/gateway-controller/v1`, making the mesh a hard dependency of the platform entrypoint on OCP too (EnvoyFilter + DestinationRule are owned dynamically, CRD-gated).
- **Hard (XKS):** cert-manager; gateway-api CRDs + Istio from the CCM sail/gateway-api dependency charts.
- **Consumers:** module HTTPRoutes (above), `status.domain` → module CR specs (aihub/dashboard/mlflow/workbenches), dashboard redirect adoption, dashboard operand GatewayConfig read-RBAC, workbenches' `spec.ingresses` projection of additional ingresses.

### Duty classification

- **Finite:** GatewayClass/Gateway/Route/proxy bootstrap, auth-mode switch redeploy, mode-change swap (OcpRoute↔LB), redirect handover, per-ingress stack build/teardown.
- **Continuous:** drift repair of the whole bundle — above all the **EnvoyFilter**: a deleted or mutated auth filter means either an outage or an **auth bypass on the whole platform**, repaired only by this reconciler. Cert and OAuth rotation are delegated (service-CA/cert-manager/oauth-apiserver), but the filter/proxy/topology are guardian duties. For the migration doc's integration-loss category: this service is the concrete instance of continuous platform integration with no component-level fallback" — SDLC continuity here is a security property, not an availability one.

---

## Service deep dive: auth — the RBAC projection service

**Platform operator code:** `internal/controller/services/auth` (+ `api/services/v1alpha1/auth_types.go`, `internal/controller/dscinitialization/auth.go`). Cluster-scoped singleton `Auth` (`auth`), CEL-enforced name; enforcement is CRD-level CEL — **no Go webhook**.

### Who owns it — and the source-of-truth subtlety

The DSCI controller creates the Auth CR **create-if-missing only** (`CreateAuth`, every DSCI reconcile): defaults `adminGroups = [rhods-admins|dedicated-admins|odh-admins by platform]`, `allowedGroups = [system:authenticated]` — the **operator release determines the platform**, no DSCI spec field carries groups at all. After creation, **DSCI never writes the spec again**: dashboard admin PATCHes to `spec.adminGroups`/`spec.allowedGroups` (the Group Settings page) are durable, and the Auth CR becomes the *runtime* source of truth, deliberately divergent from bootstrap intent. Deleting the CR owner-ref-GC-removes every binding **and then resets the groups to platform defaults** (the DSCI watch recreates the CR empty). The service's `GetManagementState` is hard-coded **Managed** — the only suppression is the operator-level `RHAI_DISABLE_AUTH_SERVICE` flag; a security invariant, not a choice.

### Reconcile flow and the RBAC surface produced

Pipeline (`auth_controller.go`): `initialize` (template selection — always the three base templates; conditional MaAS and kuadrant-namespace admin templates iff those namespaces exist, **watched**) → `createDefaultGroup` (if the cluster uses IntegratedOAuth: an **empty OpenShift Group** `rhods-admins`/`odh-admins` — create-if-missing with `ManagedByODHOperator: "false"`, never patched, never deleted; membership is deliberately out-of-band) → `managePermissions` (five bindings, all `Kind: Group` subjects) → SSA deploy (field owner `auth`, controller ownerRefs) → GC → framework Ready.

A fresh install gets: `data-science-admingroup-role`(+binding) in the applications namespace (the dashboard admin surface: patch `auths` — literally the SSAR probe for "is user admin" —, hardwareprofiles/odhdashboardconfigs/nim accounts/llminferenceserviceconfigs CRUD, imagestreams, builds, cronjobs, templates, servingruntimes create…); `data-science-admingroupcluster-role`(+binding) (cluster: patch `auths`, watch DSCs, full `modelregistries` + `featurestores` CRUD, storageclasses update, users/groups read, MaaSModelRefs read, loki app-logs) ; `data-science-allowedgroupcluster-role`(+binding) (get/list/watch `auths` only — the "can log in" surface); conditional `data-science-admingroup-maas-role` and `-kuadrant-role` bindings. Defense-in-depth: `system:authenticated`/empty groups are skipped in the binders even if CEL were bypassed (mirrored in kueue's copy).

**The binding surface is not the whole story — three other controllers project the same spec on their own watches:** kueue's `kueue-admin-rolebinding` (watches Auth), mlflow's per-workspace-namespace `odh-group-mlflow-view/edit` bindings (view = union(allowed, admin)), and model-registry's catalog `{{catalog}}-admin-binding` (reads adminGroups, tolerates a missing CRD). Group edits ripple through five reconcilers, only one of which is this service.

### Consumption, dependencies, duties

- **Consumers:** dashboard backend (`isUserAdmin` = SSAR `patch auths`; `isUserAllowed` = get `auths` / short-circuit on `system:authenticated`), dashboard frontend (PATCH groups; needs the admin ClusterRole's `users/groups` read to even render the page), kueue component, mlflow NamespaceRBACReconciler, model-registry catalog controller.
- **Dependencies:** applications namespace, `config.openshift.io/Authentication` (group bootstrap gate), `user.openshift.io` Groups, conditional `models-as-a-service`/`kuadrant-system` namespaces, the CEL-armed `auths` CRD (admission-time safety, envtest-verified).
- **Duties:** finite — `CreateAuth` bootstrap (DSCI), group creation (create-if-missing, then hands off); continuous — the whole RBAC projection (any group edit, any deleted owned binding, any namespace appearance), owing to the frequency of admin edits this is a genuinely high-churn continuous duty.

---

## Module: kserve

**Repo:** `opendatahub-io/kserve` (`kserve-module/` subtree), checkout `RHAI-136813-kube-linter@797ba3a99`; sibling operand operator repo `opendatahub-io/odh-model-controller` at `RHAI-136818-kube-linter@d1db193`. Manifest source pins in [module-operator-repos.yaml](module-operator-repos.yaml).

### Operator identity

- Reconciles the singleton `Kserve` CR (`components.platform.opendatahub.io/v1alpha1`, name `default-kserve`, CEL-enforced singleton) with **one controller** (`kserve-module`, MaxConcurrentReconciles=1). Entry: `kserve-module/cmd/kserve-module/main.go`; logic over `pkg/kservemodule/` (reconciler, components table, status, upgrades, per-topic files).
- Deploys webhook infrastructure for its operands (kserve/llmisvc/localmodel/model-controller webhook configs + services + certs) but registers no webhook of its own.
- **odh-model-controller is an operand, not a separate module operator.** The module renders odh-model-controller's own packaged overlays (`config/overlays/odh|xks`) from manifests vendored into the module image (`hack/get_kserve_manifests.sh`); readiness surfaces as `ModelControllerReady`. The deployer adopts resources previously owned by the platform operator's in-tree `ModelController` CR (`WithLegacyOwners`) — live re-homing precedent. odh-model-controller resolves runtimes for InferenceServices by `spec.predictor.model.runtime` (not label-driven).

### Platform data consumed

| Input | Where / how used |
|---|---|
| `APPLICATIONS_NAMESPACE` | `pkg/kservemodule/reconciler.go:564` — component namespace, platform ConfigMap location, upgrade-runnable namespace, watch setup, gateway-ref read; watched for changes |
| `MONITORING_NAMESPACE` | `reconciler.go:551` — Perses dashboards re-namespace, OTLP tracing endpoint (`data-science-collector-collector.<ns>.svc:4317`), `inferenceservice-config` llmisvc key |
| `ODH_MODULE_OPERATOR_PLATFORM_TYPE` | **Not read.** The module detects OCP vs vanilla Kubernetes itself via `config.openshift.io/ClusterVersion` (`reconciler.go:536`) |
| `RELATED_IMAGE_*` (~68 scoped vars) | Overridden into each component overlay's `params.env` before kustomize render (`params.go:84`, `images.go`); must stay in sync with the platform handler's list |
| `odh-kserve-config` platform ConfigMap | `platformVersion` prefix versions LLMInferenceServiceConfig presets and ClusterServingRuntimes each release; XKS `CERT_MANAGER_*` keys feed the XKS cert-manager params. **Watches** the ConfigMap (`setup.go:207`) |
| `odh-trusted-ca-bundle` | Mounted into the module pod (`/etc/pki/tls/custom`); aggregated at runtime into `odh-kserve-custom-ca-bundle` (see duties below) |
| `Monitoring default-monitoring` CR | Dynamic watch; `spec.traces.sampleRatio` patches the tracing preset (`tracing_platform_config.go`) |
| `spec.modelRegistry.managementState` (sibling state from the DSC's AIHub stanza, put there by the platform handler) | Forwarded into odh-model-controller's `params.env` as `modelregistry-state` |
| Gateway | **Not via `GatewayConfig`.** The gateway identity `ingress.kserveIngressGateway` is baked into the shipped `inferenceservice-config` overlay (`openshift-ingress/openshift-ai-inference` on OCP, `$(NAMESPACE)/inference-gateway` on XKS). odh-model-controller skips Gateways owned by `GatewayConfig` when creating EnvoyFilters (owner-ref check) |
| Dependencies probed read-only | OLM Subscriptions / OLMv1 ClusterExtensions (RHCL, cert-manager, LWS, custom-metrics-autoscaler), `LeaderWorkerSetOperator` health, istio/cert-manager/LWS/Authorino/Perses CRDs, `RuntimeClass` (kata/ccruntime), `TelemetryPolicy` schema, `ModelExpressServer` list |

### Installation logic performed

- **CRD bootstrap:** renders `kserve/config/overlays/odh-crds` and SSA-applies all KServe-family CRDs, owned by the Kserve CR; CRDs are never deleted on removal. Manifests are copied to a writable dir from the image's read-only `/opt/manifests-template`.
- **Component model:** a static table of 7 components with per-component overlays (OCP vs XKS), image params, post-render hooks, enable predicates, and removal-blocker detection: `kserve`, `modelcontroller`, `modelexpress` (opt-in), `modelcache` (opt-in; namespace `model-serving-cache`, PV/PVC, node labeling, namespace cutover from the old apps-ns install), `observability` (dashboards, CRD-gated), `console-dashboards` (ConfigMaps into `openshift-config-managed`), and `wva` (product-removed in 3.6; kept only for teardown).
- **CR → ConfigMap → controller:** the `Kserve` spec is realized by mutating the `inferenceservice-config` ConfigMap that the kserve controllers consume (ingress, TLS, OAuth-proxy resources, local model config, audit logging profile, llmisvc feature gates), with a `config-hash` annotation stamped on the controller Deployment so config changes roll pods. LLMInferenceServiceConfig presets and `csr-kserve-*` ClusterServingRuntimes are rendered from templates plus the platform version prefix, hardware-fit-filtered (Nodes/DRA ResourceSlices), and applied deliberately **unowned** so they self-heal.
- **Trust wiring:** XKS carries cert-manager Certificates/issuers (defaults `opendatahub-ca-issuer`, `opendatahub-ca`); OCP uses service-CA; the s3 CA-bundle ConfigMap is `odh-kserve-custom-ca-bundle` — see odh-model-controller's rotation duty.
- **Finalizer/deletion:** `kserve-module.opendatahub.io/finalizer`; deletion computes per-component removal blockers (reports `RemovalBlocked`), deletes well-known presets only when unreferenced (temporarily lifting the config webhook's DELETE rule for the window), tears down per-component extras and label-matched (`part-of=kserve`) re-rendered resources.
- **One-time upgrade work** (`upgrade.go`, leader-elected): teardown of in-tree-operator leftovers (legacy deployments/daemonsets by selector, legacy webhook services), stale-condition pruning, HardwareProfile annotation migration over all InferenceServices (reads `OdhDashboardConfig`, ServingRuntime accelerator annotations — legacy-API consumption at upgrade time).
- **Conditions back to platform:** `Ready`, `ProvisioningSucceeded`, `Degraded`, per-component readiness, `DependenciesAvailable`, plus mirrored group conditions `KserveLLMInferenceServiceDependencies`, `KserveLLMInferenceServiceWideEPDependencies`, `KserveConfidentialContainerDependencies` — the platform handler copies these onto the DSC.

### Install flow

```mermaid
flowchart TD
    P["platform renders kserve-module bundle,<br/>injects RELATED_IMAGE + namespaces,<br/>creates Kserve CR"] --> CR["Kserve CR default-kserve"]
    CR --> PE["resolve APPLICATIONS_NAMESPACE + odh-kserve-config platformVersion"]
    PE --> CT{"component enable predicates"}
    CT -->|"always"| K["kserve overlay, OCP vs XKS"]
    CT -->|"always"| MC["odh-model-controller overlay + model-serving-api"]
    CT -->|"modelExpress Managed"| MX["model express operator"]
    CT -->|"modelCache Managed"| MCH["modelcache into ns model-serving-cache:<br/>PV + PVC, node labels, cutover from old ns"]
    CT -->|"Perses CRD present"| OB["llmisvc dashboards into MONITORING_NAMESPACE"]
    K --> PR["post-render: preset versioning by platform version,<br/>hardware filter from Nodes + DRA slices,<br/>inferenceservice-config from Kserve spec"]
    MC --> S2["nim / kserve / modelregistry states into params.env"]
    PR --> SSA["SSA deploy, field owner kserve-module-controller,<br/>presets + ClusterServingRuntimes applied unowned for self-heal"]
    S2 --> SSA
    MCH --> SSA
    MX --> SSA
    OB --> SSA
    SSA --> OPS["kserve-controller, llmisvc-controller, localmodel ctr + node agent,<br/>odh-model-controller, model-serving-api, model express"]
    OPS --> ST["Ready + per-component + mirrored group conditions to DSC"]
```

### Dependencies

- **Hard:** none at module level. On XKS: cert-manager (webhook/conversion certs). OCP uses service-CA.
- **Probed read-only (condition-generating):** OLM Subscriptions / ClusterExtensions — RHCL, cert-manager, LWS, custom-metrics-autoscaler; `LeaderWorkerSetOperator` health; istio/cert-manager/LWS/Authorino/Perses CRDs; `RuntimeClass` kata/ccruntime (confidential-container gates); `TelemetryPolicy` + Authorino schema (OCSF audit); `ModelExpressServer` list (removal blocker); `Monitoring default-monitoring` (tracing sampling).
- **Sibling:** AIHub managementState — arrives projected in this CR's spec, forwarded to odh-model-controller; odh-model-controller skips Gateways owned by `GatewayConfig` (owner-ref check) and reads the gateway identity from the baked `inferenceservice-config` value — **no GatewayConfig read**.
- **Platform:** `odh-trusted-ca-bundle` mount + runtime aggregation into `odh-kserve-custom-ca-bundle`; `odh-kserve-config` version stamp watched all upgrades.

### Operand inventory (image pillars)

kserve-controller-manager, llmisvc-controller-manager (XKS deploys llmisvc only), localmodel controller + node-agent DaemonSet (modelcache), odh-model-controller, model-serving-api, model-express operator; runtime templates/ClusterServingRuntimes: vLLM family (CUDA/ROCm/Gaudi/Spyre/CPU + fast variants), openvino-model-server, mlserver(+cuda), autogluon, guardrails detector, kserve agent/router/storage-initializer/osc-storage-helper; llm-d sidecars (endpoint picker, disagg sidecar, kv-pvc evictor); kube-rbac-proxy.

### Duty classification

**Finite:** CRD bootstrap and per-version rollout; manifests copy; all `upgradeRunnable` one-time migrations (legacy teardown, annotation migration); modelcache namespace cutover choreography; the whole deletion path (blockers, webhook-window cleanup, label-matched teardown).

**Continuous:**

- Preset self-heal — unowned presets/ClusterServingRuntimes watched and recreated on deletion or drift, with a `PresetsMissing` readiness gate.
- Node/DRA lifecycle — Node and ResourceSlice events re-render hardware-aware presets and re-label nodes for modelcache (stale-label correction).
- Platform-version tracking — watch on `odh-kserve-config` re-stamps versioned presets on upgrade.
- Tracing/monitoring reaction — watch on `Monitoring` re-patches the OTLP sampling.
- OCSF audit drift — owned TelemetryPolicies diff-updated and orphans deleted, status tracked continuously.
- Dependency capability conditions re-evaluated on dependency-operator events and new RuntimeClasses.

Continuous duties inside odh-model-controller (an operand, itself reconciling runtime state): InferenceService routes/monitoring/KEDA auth context (rotation-sensitive), ServingRuntime Ray TLS CA generation/sync (rotation), LLMISVC AuthPolicies, EnvoyFilters (skipping platform-owned Gateways), the **CA-trust aggregation** of `odh-trusted-ca-bundle` + `openshift-service-ca.crt` into `odh-kserve-custom-ca-bundle` (continuous trust rotation), NIM account sync, ModelRegistry metadata sync.

**Migration-relevant reading:** the module already performs live adoption of in-tree-operator resources (`WithLegacyOwners` for the old `ModelController` CR) — direct precedent for the platform→envelope handoff. Its gateway coupling is *not* through `GatewayConfig` but through baked overlay values plus owner-ref checks — a platform-service rename would be a manifest patch, not an API change.

---

## Module: trainer

**Repo:** `opendatahub-io/trainer-operator` @ `main@4de61ee` (fresh clone). ⚠️ The README declares the repo **archived** — the module operator code has moved to `opendatahub-io/trainer` (`rhoai/operator`); the platform operator's rhoai-3.6 pin still resolves trainer-operator. Wraps **Kubeflow Trainer v2 (2.3.0)**.

### Operator identity

One framework reconciler (odh-platform-utilities) for the singleton `Trainer` CR (`default-trainer`); deploys the wrapped `kubeflow-trainer-controller-manager` with mutating+validating webhooks, CRDs `trainjobs`/`trainingruntimes`/`clustertrainingruntimes`/`optimizationjobs`. No webhooks of its own.

### Platform data consumed

- `APPLICATIONS_NAMESPACE` — scopes the controller-runtime cache only (`cmd/main.go:107`); deploy namespace comes from `Trainer.Spec.AppNamespace` (fallback `opendatahub`), and the module **creates the namespace itself** if absent (`trainer_controller.go:318`).
- `RELATED_IMAGE_ODH_TRAINER_IMAGE` + `..._ODH_TH_TORCH_{CUDA,ROCm,CPU}_PY312_IMAGE` + `..._RHAII_{MODEL_OPT,VLLM}_CUDA_IMAGE` → `params.env` overrides before render (`internal/controller/params.go:39`).
- `MONITORING_NAMESPACE` / `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read** (verified).
- Platform ConfigMap `odh-trainer-config` — watched (special-cased into the cache since it lacks the module label) and read for the `platformVersion` handshake (`trainer_controller.go:246,685`).
- Cluster reads: OpenShift `JobSetOperator` CR (`operator.openshift.io/v1`, `cluster`) — hard dependency gate on OpenShift; `apiservers`/`clusterversions` for the TLS profile.
- **Kueue: none.** No code, manifest, or default queue creation in this repo — the Trainer↔Kueue pairing is platform-side (odh-gitops charts + DSC wiring), invisible to the module code.

### Installation logic performed

Pipeline: dependency gate (`Degraded` if JobSet operator missing/degraded — but bundled JobSet/LWS manifests exist only for non-default overlays), namespace ensure, release bookkeeping from `component_metadata.yaml`, three-set kustomize render (`rhoai` overlay, runtimes = ~10 TrainingRuntime/ClusterTrainingRuntimes, OpenShift ImageStreams), cluster TLS profile injected into the operand's controller config (config-hash annotation rolls pods), SSA with immutable-field recovery (delete-and-recreate Deployments), `DeploymentsAvailable` condition, legacy upstream finalizer (`trainer.kubeflow.org/resource-in-use`) stripped from TrainingRuntimes (one-time migration for pre-2.3), and explicit runtime deletion in the finalizer since runtimes are cluster-scoped. Finalizer `components.platform.opendatahub.io/trainer-cleanup`.

### Install flow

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

### Dependencies

- **Hard on OpenShift:** JobSet operator (`operator.openshift.io/v1 JobSetOperator`, OLM) — a precondition gate; bundled JobSet/LWS manifests exist only for non-default overlays.
- **Sibling:** none. **Kueue pairing is platform-side and invisible to this repo** (no code, no manifest, no queue creation).
- **Platform:** `odh-trainer-config` platformVersion handshake (watched, special-cased cache entry); `APIServer` TLS profile (self-restart on change).
- **Dead spec fields:** `FeatureGates`/`Controllers` declared, never consumed in this snapshot.

### Operand inventory

Trainer controller-manager (`quay.io/opendatahub/trainer`), torch cpu/cuda/rocm py312 training runtimes (+OpenMPI reuse), speculator (model-opt), vLLM extract, workbench ImageStreams.

### Duty classification

- **Finite:** render/apply, namespace creation, finalizer strip (one-time migration), release bookkeeping per version, deletion path.
- **Continuous:** standing drift correction over owned operands (watches on Deployments/Services/webhook configs/platform ConfigMap), JobSetOperator dependency monitor, and a TLS-profile watcher that restarts the pod on APIServer change. `TrainJob` reconciliation itself is the wrapped operand controller's continuous duty, not the module's.
- ⚠️ `TrainerSpec.FeatureGates`/`.Controllers` are dead spec fields in this snapshot.

---

## Module: ray

**Repo:** `opendatahub-io/ray-module-operator` @ `main@35ad65b` (fresh clone). Wraps **KubeRay 1.7.1** (fork `opendatahub-io/kuberay`).

### Operator identity

Framework reconciler for the singleton `Ray` CR (`default-ray`); registers a webhook server in the manager only for TLS scaffolding — no module-CR webhook implementation. Deploys the wrapped `kuberay-operator` (`rayclusters`/`rayjobs`/`rayservices`/`raycronjobs`/`rayhistoryservers` CRDs, webhooks, cert-manager cert `kuberay-webhook-server-cert`).

### Platform data consumed

- `APPLICATIONS_NAMESPACE` — **not read at runtime** by the Go binary; the deployed namespace comes from `Ray.Spec.ApplicationsNamespace` (projected by the platform handler; immutable once set). The chart injects `APPLICATION_NAMESPACE` (singular — contract-name mismatch flag) which appears unused.
- `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — not read at runtime; platform flavor is baked at **image build time** (Dockerfile `ODH_PLATFORM_TYPE` arg chooses `opt/manifests/odh` vs `rhoai` manifests).
- `RELATED_IMAGE_ODH_KUBERAY_OPERATOR_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE` → params rewrite before render; the KubeRay release version in `status.releases` is derived from the image tag (`releases.go:73`).
- Platform ConfigMap `odh-ray-config` — watched and read for `distribution.name/version` + `platformVersion` (drives `status.distribution`; upgrade hook currently a no-op placeholder).
- Cluster reads: OpenShift `APIServer` TLS profile (pod restart on change), SCC presence probe, cert-manager CRD probe. `spec.podMonitor` is projected from DSC `spec.components.ray.podMonitor`.
- **Namespace behavior is the opposite of trainer:** ray **waits** for the platform to project the namespace; with it empty it skips apply (`ApplicationsNamespaceNotProjected`) rather than creating it.

### Installation logic performed

Pipeline: management state → manifests init (KubeRay `openshift` overlay) → params rewrite incl. rewriting the kustomize namespace transformer to the applications namespace → render with forced namespace + `part-of: ray` stamping → set the `RayClusterPodMonitor` feature gate from spec → cert-manager requirement gate → drop OpenShift SCCs on non-OpenShift → create the well-known `ray` ClusterRole binding Ray permissions for Notebook SAs (RHOAIENG-46748) → SSA deploy → `Ready`=AND(ProvisioningSucceeded, DeploymentsAvailable). Deletion: finalizer `platform.opendatahub.io/finalizer`; direct label/ownerRef deletion of operand sets; **CRDs intentionally survive removal**.

### Install flow

```mermaid
flowchart TD
    CR["Ray CR default-ray"] --> NSP{"spec.applicationsNamespace projected?"}
    NSP -->|"empty"| WAIT["skip apply, ApplicationsNamespaceNotProjected"]
    NSP -->|"set"| INIT["manifests init, KubeRay openshift overlay"]
    INIT --> PR["params rewrite: images,<br/>kustomize namespace transformer rewritten"]
    PR --> RN["render, force namespace, part-of ray labels,<br/>RayClusterPodMonitor gate from spec.podMonitor"]
    RN --> CMG{"rendered set needs cert-manager?"}
    CMG -->|"CRDs absent"| FAIL["degraded with cert-manager requirement"]
    CMG -->|"present"| FIL["drop OpenShift SCCs on non-OpenShift"]
    FIL --> NRB["create ray ClusterRole binding Notebook SAs"]
    NRB --> SSA["SSA deploy"]
    SSA --> OPS["kuberay-operator + webhooks + Ray CRDs,<br/>kube-rbac-proxy sidecar, feature gates"]
    OPS --> ST["Ready = ProvisioningSucceeded AND DeploymentsAvailable"]
```

### Dependencies

- **Hard:** cert-manager (webhook cert `kuberay-webhook-server-cert`; probed, requirement-gated render).
- **Sibling:** none; Kueue appears only in vendored KubeRay CRD CEL rules as an optional dispatcher.
- **Platform:** namespaces arrive **only** via CR spec projection (waits instead of creating); `odh-ray-config` distribution + platformVersion handshake (watched); `APIServer` TLS profile restart-on-change. Platform flavor baked at **image build time**.
- **Consumers:** Notebook SAs rely on its `ray` ClusterRole; Gateway API HTTPRoutes placed via injected `APPLICATION_NAMESPACE`.

### Operand inventory

kuberay-operator (`quay.io/opendatahub/kuberay-operator:v1.7.1`) with injected `APPLICATION_NAMESPACE` (Gateway API HTTPRoute placement) + kube-rbac-proxy sidecar for its auth controller; feature gates `RayClusterStatusConditions`, `RayClusterNetworkPolicy`, `RayClusterMTLS` (+PodMonitor dynamic).

### Duty classification

- **Finite:** render/apply, params/namespace rewrite, SCC filter, ClusterRole apply, GC.
- **Continuous:** standing drift correction loop (ConfigMap watch, deployment watches, TLS watcher); the wrapped KubeRay operator performs continuous RayCluster/RayJob/RayService reconciliation. An explicit `upgrade()` placeholder (`status.go:64`) marks where finite version-transition work will go.

---

## Module: sparkoperator

**Repo:** `opendatahub-io/spark-operator` @ `main@1ca80c0` (fresh clone) — the repo is both the wrapped workload operator (Kubeflow spark-operator v2, `sparkoperator.k8s.io/v1beta2`) **and** the module operator (`spark-operator-module/` subtree, hand-rolled controller, not the framework).

### Operator identity

`SparkOperatorModuleReconciler` for the singleton `SparkOperator` CR (`default-sparkoperator`); deploys two operands — `spark-operator-controller` and `spark-operator-webhook` (`SparkApplication`, `ScheduledSparkApplication`, `SparkConnect` CRDs). No webhooks of its own.

### Platform data consumed — the only module of the three that honors the full env contract

- `APPLICATIONS_NAMESPACE` — read (`pkg/sparkoperatormodule/platform.go:13`) as the namespace for **all** operand resources, default `opendatahub`; explicitly documented ("does not probe OLM; the platform operator already knows").
- `ODH_MODULE_OPERATOR_PLATFORM_TYPE` (legacy alias `ODH_PLATFORM_TYPE`) — parsed into a platform enum selecting the `config/overlays/odh` vs `config/overlays/rhoai` overlay. Documented in `docs/odh-integration-contract.md` — the clearest statement of the env contract in any module repo.
- `RELATED_IMAGE_ODH_SPARK_OPERATOR_IMAGE` — single var overrides both controller and webhook image params.
- `MONITORING_NAMESPACE` — not read; monitoring is PodMonitors in the applications namespace with an OpenShift **service-CA** bundle ConfigMap (`spark-operator-metrics-ca-bundle`, CNO-injected) — a local OpenShift-native mechanism, not the platform trusted-CA ConfigMap.
- Platform ConfigMap `odh-sparkoperator-config` (`platformVersion`) — watched; gates advancing `status.releases.platform` until full readiness (the upgrade checkpoint).
- No sibling CRs, no Kueue/LWS.

### Installation logic performed

Workdir copy → params overrides → overlay render with namespace override → post-render fixes (PodMonitor `tlsConfig.serverName` to the rendered namespace; **webhook `namespaceSelector` set to `spec.spark.jobNamespaces`** on all Spark webhooks, default `["default"]`; controller resource/configuration CLI args → controller Deployment), `part-of: spark-operator` stamping, SSA with field owner `spark-operator-module-controller`, readiness polling (requeue 15s) on the two Deployments. **No finalizer** — removal is via `Removed` management state, re-render + delete everything **except CRDs**. Legacy 3.4/3.5→3.6 Deployment selector labels preserved for in-place upgrade; cert-manager is a required dependency.

### Install flow

```mermaid
flowchart TD
    ENV["read env contract: APPLICATIONS_NAMESPACE <br/>+ ODH_MODULE_OPERATOR_PLATFORM_TYPE"] --> SEL["select overlay odh / rhoai by platform type"]
    SEL --> CR["SparkOperator CR default-sparkoperator"]
    CR --> WD["copy /opt/manifests-template to writable workdir"]
    WD --> PR["params: one RELATED_IMAGE var <br/>to controller + webhook image"]
    PR --> RN["kustomize render with namespace override"]
    RN --> FIX["post-render: PodMonitor serverName fix, <br/>webhook namespaceSelector = spec.spark.jobNamespaces, <br/>controller resources + config args"]
    FIX --> SSA["SSA deploy, field owner spark-operator-module-controller"]
    SSA --> OPS["spark-operator-controller + spark-operator-webhook <br/>+ Spark CRDs + cert-manager certs + secure metrics"]
    OPS --> RDY["readiness poll, requeue 15s until settled"]
    RDY --> REL["advance status.releases.platform only after all-ready"]
```

### Dependencies

- **Hard:** cert-manager (webhook + metrics serving certs; RBAC-declared and render-required).
- **Sibling:** none (no Kueue/LWS; scheduler integrations live in the wrapped operator).
- **Platform:** the **fullest env-contract implementer** — `APPLICATIONS_NAMESPACE` as deploy namespace, platform-type env as overlay selector, both documented in `docs/odh-integration-contract.md`; `odh-sparkoperator-config` platformVersion watched. Metrics TLS via OpenShift service-CA bundle ConfigMap, not the platform trusted-CA.
- **Operational:** no finalizer — removal is `Removed` management state; CRDs survive.

### Operand inventory

spark-operator-controller + spark-operator-webhook (`quay.io/opendatahub/spark-operator:v2.5.1`); Spark driver/executor base `docker.io/apache/spark:4.2.1` (repo builds a customized variant). ⚠️ `component_metadata.yaml` still records v2.4.0/Spark 4.0.1 — the `status.releases` report is stale relative to the deployed v2.5.1.

### Duty classification

- **Finite:** workdir copy, params, render, webhook-namespace/resource/configuration rewrites, apply, cleanup on `Removed`.
- **Continuous:** standing drift correction (own + owned watches + platform ConfigMap, 15s requeue while unsettled), readiness tracking. SparkApplication lifecycle is the wrapped controller's continuous duty; a migration hook comment marks where future upgrade work goes — none executed today.

---

## Module: modelregistry (aihub)

**Repo:** `opendatahub-io/model-registry-operator` @ `main@094a58c` (fresh clone). Kubeflow model-registry lineage; **the completed precedent for component→module migration**: the platform operator's in-tree ModelRegistry component controller was deleted outright (commit `0c0c99132`, "migrate to out-of-tree AIHub module"); what remains platform-side is only a v2→v3 conversion shim (`registriesNamespace` → `instancesNamespace`). The shipped DSC v3 field is `spec.components.aiHub`.

### Operator identity

One binary, three controllers selected by cobra subcommand (`modelregistry` default, `catalog`, `aihub`):

- **`AIHubReconciler`** (module CR, singleton `default-aihub`) renders the bundled child-operator bundle and SSA-applies it — with **legacy owner adoption** (`deploy.WithLegacyOwners` for the pre-migration `components.platform.opendatahub.io/ModelRegistry` owner refs) and delete-and-recreate for child Deployments with incompatible immutable selectors (upgrade from the legacy single-operator install). It then waits for both child Deployments and creates the singleton `Catalog` CR.
- **`ModelRegistryReconciler`** (per-instance, `modelregistry.opendatahub.io/v1alpha1`+`v1beta1` hub) — the child operator deployed by AIHub; reconciles user `ModelRegistry` CRs.
- **`CatalogReconciler`** (`aihub.opendatahub.io/v1alpha1` singleton `catalog`) — deploys the model-catalog service with its own catalog Postgres.
- Webhooks on ModelRegistry (defaulting/validating, conversion v1beta1↔v1alpha1) and Catalog — deployed in the child processes, not the module CR path.

### Platform data consumed

- `RELATED_IMAGE_*` — heavy consumer; the module CR handler's list matches the operator's defaults exactly (`RELATED_IMAGE_ODH_MODEL_REGISTRY_{,OPERATOR,JOB_ASYNC_UPLOAD}_IMAGE`, `..._ODH_MODEL_METADATA_COLLECTION_IMAGE`, `..._ODH_MODEL_PERFORMANCE_DATA_IMAGE`, `..._POSTGRESQL_16_IMAGE`, `..._ODH_KUBE_RBAC_PROXY_IMAGE`, `..._RHAI_AI_HUB_CATALOG_IMAGE`); AIHub stamps them down into the child operator Deployments.
- `APPLICATIONS_NAMESPACE` / `MONITORING_NAMESPACE` / `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read as env**; namespaces arrive via the AIHub CR **spec** (`applicationNamespace`, `instancesNamespace` — projected by the platform handler from the DSCI applications namespace; `spec.gateway.domain` from GatewayConfig status — see the platform contract above), then stamped into children as `REGISTRIES_NAMESPACE`/`HTTPROUTE_NAMESPACE`/`GATEWAY_DOMAIN`.
- Platform ConfigMap `odh-modelregistry-config` (`platformVersion`) — dedicated field-selected watch; appends the platform release to `status.releases`. Release versions otherwise from `component_metadata.yaml`.
- **`Auth` service CR (`services.platform.opendatahub.io/v1alpha1 Auth`)** — the catalog controller reads `spec.adminGroups` and watches it: a direct platform-service consumption.
- `config.openshift.io` Ingress domain + Proxy (catalog import egress) + cluster TLS profile (metrics/webhook TLS with restart-on-change).
- `odh-trusted-ca-bundle` is mounted into aihub and catalog managers (`/etc/pki/tls/custom`) but never referenced in Go code — presumed implicit UBI CA-bundle consumption (flagged for confirmation).
- Gateway: per-instance HTTPRoutes + shared ReferenceGrant from `spec.gateway.domain` templates, or legacy OpenShift Routes when no gateway.
- **⚠️ DatabaseService: not consumed.** ModelRegistry CRs carry their own DB config (`spec.postgres` or `spec.mysql`, one mandatory): either an operator-generated in-cluster PostgreSQL (`spec.postgres.generateDeployment: true` — Deployment/PVC/Service/NetworkPolicy + `<name>-postgres-credentials` Secret) or an external DB via `passwordSecret` + TLS refs. **No `DatabaseClaim`/`SchemaClaim` creation exists in either repo or the platform operator** — binding a registry to the shared `rhai-db` provider is manual today (create a claim, transcribe the claim Secret into the CR). The legacy MariaDB `mlmdb` is gone entirely.

### Installation logic performed

AIHub: instances-namespace ensure (deliberately **not** owner-referenced — orphan preferred over cascading user data), bundle render/apply (CRD-first order), incompatible-selector child-Deployment upgrade, runtime-created ServiceMonitor when `monitoring.coreos.com` exists, async-upload Template `JOB_IMAGE` stamping. Finalizer `aihub.opendatahub.io/finalizer` with **ordered teardown**: delete the owned Catalog CR, wait, and if the catalog operator is gone AIHub **takes over Catalog finalization itself** (HTTPRoute, auth-delegator binding, proxy config, stuck finalizer). ModelRegistry: in-place spec migrations at reconcile time (OAuthProxy→kube-rbac-proxy), full per-instance object set (~10 objects), pod-level DB error extraction into status; a one-shot storage-version migration manager (v1alpha1→v1beta1 via StorageVersionMigration CRs) in the modelregistry command. Conditions back to platform: `Ready`, `ProvisioningSucceeded`, `ModelRegistryReady`, `CatalogReady`, `CatalogDataReady`, `Degraded`.

### Install flow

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

### Dependencies

- **Hard:** none at module level (self-contained bundle; DB per instance — generated Postgres or external).
- **Sibling:** kserve receives this module's managementState in the Kserve CR spec; odh-model-controller locates the registry namespace via DSC status at startup.
- **Platform:** namespaces + `spec.gateway.domain` arrive via CR spec projection; `odh-modelregistry-config` version handshake; `odh-trusted-ca-bundle` mounted (implicit UBI consumption); `Auth` CR read by the catalog; OpenShift Ingress domain + Proxy for catalog egress.
- **Notable absence:** `DatabaseService`/`DatabaseClaim` — no code path; registry DB binding is manual today.

### Operand inventory

model-registry server (`model-registry proxy` REST + **embedded mlmd gRPC** against Postgres), its operator image, per-instance + catalog PostgreSQL-16 (sclorg), kube-rbac-proxy sidecars, catalog data images (metadata collection / performance data / combined RHAI catalog image), job-async-upload, legacy oauth-proxy (migration path only).

### Duty classification

- **AIHub — continuous module supervisor**: watch-driven + 15s requeues while children converge, never "finishes"; child-deploy work is finite and idempotent.
- **ModelRegistry — predominantly finite provisioning** with a continuous availability/drift tail (requeue only while the instance Deployment is unavailable).
- **Catalog — continuous** (activation/rollout monitoring, cooldown loops, Auth-CR reaction).
- Storage migration manager — finite (one-shot).

---

## Module: databaseservice

**Repo:** `opendatahub-io/opendatahub-db-operator` @ `main@32fcc17` (existing clone; shipped variant: `red-hat-data-services/rhai-db-operator`). Helm-chart-packaged module (`config/chart`, generated from kustomize by `cmd/chartgen`).

### Operator identity

Cobra binary (`operator` + build-time `chartgen`). **Four CRs across two API groups**, and an unusual CRD split: the Helm chart ships only the **DatabaseService** singleton CRD (`services.platform.opendatahub.io/v1alpha1`, `default-db-operator`, **empty spec** — a pure enablement toggle); the operator installs the three workload-facing CRDs at runtime from an embedded kustomize bundle and **hot-registers their controllers after CRD establishment**:

- `DatabaseProvider` (`infrastructure.opendatahub.io/v1alpha1`, cluster; Internal or External) — supply
- `DatabaseClaim` / `SchemaClaim` (namespaced) — demand, created by consumers selecting a provider

The module singleton (a) installs operand CRDs/RBAC, (b) creates the well-known default Internal provider `rhai-db` (20Gi, admin-controlled immutable storage class, **no storage class by default**), and (c) aggregates health of all providers and claims into its status. **Runs its own PostgreSQL engine — does NOT wrap Percona/MariaDB or any third-party DB operator.** No webhooks (scaffolding inert).

### Platform data consumed

- Configuration is **viper-based with prefix `ODH_MODULE_OPERATOR_`** (defaults → ConfigMap files → env): the platform ConfigMap mounts at `/etc/controller/config` (`odh-databaseservice-config` carrying `platformType`, `platformVersion`, operator SA), `ODH_MODULE_OPERATOR_PLATFORM_TYPE` is consumed (feeds the framework release handshake). The controller image is overridden via `RELATED_IMAGE_ODH_DB_OPERATOR_IMAGE` (rhoai digest only). ⚠️ **`RELATED_IMAGE_POSTGRESQL_16_IMAGE` is consumed by the operator but never injected by the platform** — the handler's `RelatedImages` is empty and `manifests-config.yaml` has no entry, so platform installs fall back to the compiled `registry.redhat.io/rhel9/postgresql-16`, breaking disconnected installs until wired (see productization gaps below).
- `APPLICATIONS_NAMESPACE`/`MONITORING_NAMESPACE` — **not read**; the operator works from its own namespace.
- **⚠️ No infrastructure projection:** the platform handler produces an **empty module CR spec** ("do not project managementState or invent DSC-only fields") and reads the Platform CR **only in the delete path** — a **fail-closed SCC ownership filter**: the shared `odh-db-internal-postgres` SCC is deleted only when it carries the `db.infrastructure.opendatahub.io/internal-postgres-scc: owned` label **and** an ownerReference carrying the Platform CR's UID (distinguishing a platform-applied SCC from a standalone chart install; a Get error aborts cleanup). No cloud provider/region/storage class flows in — corrections to a common assumption; the **CCM has no database concept at all** (details below).
- OpenShift SCC `odh-db-internal-postgres` (UID 26): rendered by the chart only for OCP-class platforms; the operator verifies (never creates) it and binds the postgres SA via `resourceNames` RBAC.
- Monitoring: ServiceMonitor + ClusterRoleBinding granting the platform collector SA access (`monitoring.opendatahub.io/scrape` label convention). cert-manager required for Internal-provider TLS (probed, condition not crash).
- **Credential contract produced for consumers:** opaque Secret in the claim's namespace (name = claim name / `sc-<name>`), discrete keys — `host`, `port`, `user`, `password`, `dbname`, `sslmode`, `ca.crt`, `schema` — **no composed URI**, plus anti-drift annotation `db.infrastructure.opendatahub.io/credential-stamp` (sha256 of claim UID/role/password). Admin Secret `<provider>-admin`.

### Installation logic performed

Module pipeline: status aggregation (Provider/Claim health rollup, Degraded split provider-vs-claim) → embedded operand render/SSA (3 CRDs + `internal-provider-writer` RBAC) → await CRD establishment → hot-register provider/claim controllers → ensure default `rhai-db` provider. Provider-Internal: renders StatefulSet (pg_isready, TLS `ssl=on` via cert-manager, UID 26), RWO PVC, headless Service, SA + SCC binding, claim-adaptive NetworkPolicy (refreshed on claim events), initdb ConfigMap with extension bootstrap; explicit `OperationalLimitations` condition ("single PostgreSQL instance, no HA or automated backup"). Claims: provider resolution (exact/selector/priority), DB create gated on provider capability, extension allow-list (**`vector` only** day one), unique role + grants, connection Secret with rotation-on-tamper (`Owns(Secret)` + stamp hash). Finalizers revoke roles/`DROP ROLE`; `deletionPolicy=Delete` may drop only a DB the claim created. **Module removal retains data:** deletion blocks while claims bind the default provider, then detaches owner refs from the PVC and admin Secret so data survives.

### Install flow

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

### Dependencies

- **Hard:** cert-manager (Internal-provider TLS; probed with a condition, not a crash); OpenShift SCC `odh-db-internal-postgres` on OCP-class platforms (chart-rendered, operator-verified).
- **Sibling:** none in code — **no module creates claims yet**; the credential-secret contract is ready for future consumers.
- **Platform:** viper `ODH_MODULE_OPERATOR_*` config via mounted `odh-databaseservice-config` (platformType/version, operator SA); monitoring ServiceMonitor + collector RBAC; Platform CR read only on the delete path (SCC ownership).
- **Operational:** `deletionPolicy=Delete` may drop only a DB the claim created; retained data by design.

### Operand inventory

The operator itself (`quay.io/opendatahub/odh-db-operator`) + the PostgreSQL-16 engine image. Nothing else.

### Duty classification

- **DatabaseService singleton — continuous supervisor** (default 3m requeue, indefinite aggregation).
- **Internal provider — the clearest continuous duty of all modules**: live StatefulSet/PVC/TLS certificate lifecycle (hash-triggered pod restarts), SCC binding, claim-adaptive NetworkPolicy, forever.
- **Claims — finite provisioning + continuous guardianship** (extension re-verification, Secret tamper-guard with rotation, provider outage reconciliation).
- Teardown — finite, deliberately slow, blocking on shared data.

### Consumer contract (deep dive) — what a binding module must satisfy

The claim API is fully specified and internally consistent; the gaps are on the platform side (below).

- **DatabaseClaim spec semantics:** `provider` = name XOR selector (selector winner = highest `db.infrastructure.opendatahub.io/selection-priority` annotation, already-bound claims keep their provider while it still matches); **omitted provider → the DatabaseService default**, resolved via `status.defaultProviderName` plus the `default-provider-of` annotation — providerless claims cannot silently rebind to a renamed or non-Internal provider. `database` omitted → the provider default (**`postgres` — the admin DB — for `rhai-db`**: a claim must name a database or accept the admin one; roles are bounded to the claim's database/schema either way). `extensions` allow-list `vector` only (Internal installs, External verifies against `pg_extension`, never creates). `deletionPolicy` default `Retain`; `Delete` may drop only a claim-**created**, named, non-default database with shared-use guards, and **reserved schemas** (`public`, `pg_*`, `information_schema`) are never dropped. SchemaClaim: `secretName` defaults `sc-<name>`, `schema` defaults to a sanitized namespace_name + hash, and a retained schema keeps the deleted claim's UID so recreating a same-named claim over it is rejected.
- **Binding-before-mutation (crash safety):** provider resolution persists `status.provider` with a 1s requeue **before any Postgres mutation** — a crash between role creation and status write cannot orphan the finalizer. Foreign-credential Secrets are rejected before any role work (ownerRef-UID or stamp match).
- **Credential Secret production:** two reconciles minimum; consumers must gate on `conditions[type=Provisioned]` (never `phase`); Secret is owner-referenced to the claim (so `Owns(Secret)` heals tampering by **rotation**, never reverting to the old credentials); keys are envFrom-safe discrete fields with the anti-drift stamp. **The platform operator ships a cluster-wide Warn-only ValidatingAdmissionPolicy asserting exactly this key set** for postgres-annotated Secrets (`config/connectionAPI/secret_postgres_validation.yaml`) — cross-repo enforcement of the contract, but Warn means hand-authored drift is not rejected.
- **External provider semantics:** admin Secret requires `host`/`user`/`password` (+ optional `port`, `sslmode` from the libpq allow-list, `ca.crt`); **`sslmode` defaults to `require`** on External (vs `disable` default for Internal claim Secrets) and with a CA is upgraded to verify-ca chain verification; create-DB/create-schema are **off unless explicitly listed** in `spec.capabilities` (missing-DB claims fail terminal, `DatabaseCreateNotAllowed`); server version detection **does not gate binding** — tested range 13–17 is reported in conditions, nothing more.
- **Removal semantics for consumers:** deleting a claim **deletes its credentials Secret explicitly** (foreign/colliding Secrets never touched), revokes the role, and pins cleanup to the bound provider via `status.provider` — it never re-resolves by selector, so it can never `DROP DATABASE` on the wrong backend. If the bound provider is already gone, the Secret goes but the role/schema cannot be revoked — **previously issued credentials may retain access until an admin disables the login**. Module removal: deletion is blocked while claims bind the default provider (`BlockingClaims`), the PVC + admin Secret survive with detached owner refs, and the infrastructure CRDs are pruned **after** drain (deleting them earlier would cascade every claim mid-finalizer).

### CCM/infrastructure linkage — resolved

The Cloud Controller Manager has **no database concept at all**: its chart universe is exactly lws/sail/gateway-api/rhcl and its `Dependencies` API has no database field — so there is no CCM-created provider/claim/RDS linkage, and the databaseservice module reaches clusters only through the standard componentCharts path. The `infrastructure.opendatahub.io` group is shared by **three trees without kind collision**: CCM's KubernetesEngine CRs, the platform's in-tree infra kinds (HardwareProfile, ServiceMesh, Serverless, Cert), and the db-operator's Provider/Claim CRDs (installed and pruned by the db-operator itself). The db-operator deliberately namespaces its labels under the `db.infrastructure.opendatahub.io` sub-domain. A future platform-side database kind in this group needs an explicit ownership decision.

### Productization gaps — built vs usable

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

---

## Module: mlflowoperator

**Repo:** `opendatahub-io/mlflow-operator` @ `RHAI-136829-kube-linter@60a4aae`. Directly relevant to the migration proposal, which names MLflow as an illustrative retirement candidate.

### Operator identity

Three controllers, no webhooks: `MLflowOperatorReconciler` (module CR singleton `default-mlflowoperator`, feature-gated), `MLflowReconciler` (per-instance `mlflow.opendatahub.io/v1 MLflow`, cluster-scoped singleton named `mlflow` — the supported deployment model is one shared instance; **no per-run CRs** — runs/experiments live in the backend DB), and `NamespaceRBACReconciler` (watches Namespaces labeled `opendatahub.io/global-mlflow-workspace`). The module CR is a **dependency/gate**: the MLflow reconciler refuses to run until the module CR exists and is Ready; the module CR carries a protection finalizer that blocks its deletion while MLflow instances exist.

### Platform data consumed

- `APPLICATIONS_NAMESPACE` — the deployment target namespace for all operands.
- `RELATED_IMAGE_ODH_MLFLOW_IMAGE` — one image family used by **every** workload (tracking server, artifacts server, CA init/sidecar, GC/rollups/archival CronJobs, migration Job).
- `MONITORING_NAMESPACE` / `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read**; OpenShift is detected via ConsoleLink CRD presence.
- Gateway — module CR projection only: `spec.gateway.domain` → `MLflow_URL`; `GATEWAY_NAME` default `data-science-gateway`; **no GatewayConfig/Dashboard/DatabaseService CR reads**. `sectionTitle` from the release identity (platform handler).
- Platform ConfigMap `odh-mlflowoperator-config` (`platformVersion`) — release handshake.
- **`odh-trusted-ca-bundle`** — existence-watch toggles a mounted CA volume + init-container/watcher sidecar merging system + platform + user CA bundles.
- **`Auth` service CR** — `NamespaceRBACReconciler` reads `spec.allowedGroups`/`adminGroups` and maintains per-workspace-namespace `odh-group-mlflow-view/edit` RoleBindings.
- User-referenced Secrets/ConfigMaps — rotation rollout via resourceVersion pod annotations (see duties).

### Installation logic performed — far beyond "deploy a tracking server"

1. Helm render (embedded `charts/mlflow`) + SSA with ownerRefs.
2. Operands: tracking server (TLS via service-CA; kubernetes-auth workspaces mode — `--workspace-store-uri=kubernetes://`, `self_subject_access_review` authorization; job execution deliberately disabled), optional **dedicated metadata-aware artifacts server**, PVC, shared ClusterRole/Binding (workspace provider RBAC), NetworkPolicies, ServiceMonitor.
3. Gateway wiring: tracking HTTPRoute `/mlflow`; **artifacts HTTPRoute with ~12 URL-rewrite rule families** redirecting MLflow artifact API families to the artifacts service; ConsoleLink.
4. **DB migration orchestration** (`internal/controller/migration.go`, 1143 lines): bootstrap/version/force triggers, scales servers to 0, suspends+drains the trace-rollups CronJob first, builds a migration Job from the server container with typed exit-code classification, records success only after post-migration rollout is Ready.
5. **Scheduled maintenance CronJobs** rendered from the chart: `mlflow gc` (weekly), SQL trace-rollups (daily), trace-archival (6-hourly) — declarative CronJob outputs the operator creates/suspends/quiesces.
6. Status contract: `status.address` (in-cluster URL), `status.url`, `status.artifactsUrl`, migration/rollups conditions.

### Install flow

```mermaid
flowchart TD
    MOD["MLflowOperator CR default-mlflowoperator"] --> GATE{"module Ready?"}
    GATE -->|"no, requeue 10s"| GATE
    GATE -->|"yes"| CR["MLflow CR mlflow, singleton"]
    CR --> CFG["module spec -> operator config:<br/>spec.gateway.domain -> MLflow_URL, gatewayName, sectionTitle"]
    CFG --> HR["Helm render embedded charts/mlflow from MLflow CR spec"]
    HR --> SSA["SSA with owner refs"]
    SSA --> OPS["tracking server + kube-rbac-proxy + CA init/sidecar,<br/>optional artifacts server, optional PVC,<br/>NetworkPolicies, ServiceMonitor"]
    SSA --> GW["HTTPRoute /mlflow on data-science-gateway,<br/>artifacts HTTPRoute with ~12 rewrite families,<br/>ConsoleLink"]
    SSA --> CRON["CronJobs: mlflow gc weekly, trace-rollups daily,<br/>trace-archival 6-hourly"]
    MIG["version change or force annotation"] -.-> WIN["migration window: scale servers to 0,<br/>drain trace-rollups CronJob first, run migration Job,<br/>success only after post-migration rollout Ready"]
    OPS --> ST["status.address + status.url + conditions -> platform:<br/>the contract DSP and feast-operator consume<br/>(EvalHub reads the deployment, not the CR)"]
    LNS["Namespace labeled global-mlflow-workspace"] -.-> NRB["namespace-RBAC loop + Auth CR groups -><br/>odh-group-mlflow-view/edit RoleBindings"]
```

### Dependencies

- **Hard:** none beyond the platform gateway route (`data-science-gateway`) and the module gate.
- **External (user-supplied via spec):** backend DB (postgres/mysql URI + secret refs) and artifact object storage.
- **Sibling — consumed by (reverse dependencies):** DSP reads `status.address.url` each reconcile; deployed feast-operator lists MLflow CRs for tracking-URI discovery; TrustyAI-EvalHub consumes the deployment — MLflow tracking env, a merged CA bundle, and SA-token auth against `mlflow.kubeflow.org` pseudo-resources — and reads no MLflow CR; workbenches mirrors its management state.
- **Platform:** `spec.gateway.domain` projection; `odh-mlflowoperator-config` handshake; `odh-trusted-ca-bundle` existence watch + CA sidecar; `Auth` CR groups for the namespace-RBAC reconciler.

### Duty classification — the re-homing evidence

The operator's own loop does **no polling and no runtime-event handling** of MLflow workloads: on a converged cluster it returns with no RequeueAfter; Requeues exist only for unsettled Deployments, the module gate, or in-flight migrations. Continuous duties that *do* exist: Secret/ConfigMap/CA rotation rollouts (watch + re-render with resourceVersion annotations), the `odh-trusted-ca-bundle` existence watch, and **NamespaceRBACReconciler** (true continuous RBAC enforcement driven by Namespace labels + the Auth CR). The data-lifecycle jobs run continuously in the cluster but as CronJob outputs, identical in kind to the Deployment.

**Downstream couplings to the MLflow CR contract (found in sibling repos, not here):** the deployed feast-operator lists `MLflow` CRs and takes `status.address.url`/`status.url` (feast fork `infra/feast-operator/internal/controller/services/mlflow_discover.go`); EvalHub carries a full MLflow tracking integration but reads no MLflow CR — its operator wires the endpoint by deployment convention (in-cluster Service hostname or public Route), a merged CA bundle, and SA-token auth through `mlflow.kubeflow.org/experiments` pseudo-resources (authorization checks for MLflow's Kubernetes auth plugin, not CRDs). Retiring this operator removes the `status.address/url` discovery contract, the gateway rewrite rules, migration orchestration with quiescing, and the namespace-RBAC/Auth integration — the tracking-server *Deployment* is the easy part.

**Verdict for the proposal:** MLflow qualifies as the chart-only workload class *only after* these named consumables move elsewhere — the operator's contribution is a platform integration surface, not schedulable nothing.

---

## Module: feastoperator (data)

**Repo:** `opendatahub-io/feast-module-operator` @ `RHAI-136821-kube-linter@1ba9d40`. Wraps the **upstream feast-operator 0.68.0**; per-feature-store CRs (`feast.dev/v1 FeatureStore`) belong to the wrapped operator, not the module.

### Operator identity

Framework reconciler for the singleton `FeastOperator` CR; an installer of another operator — strictly one level of indirection (module deploys `feast-operator-controller-manager`, which reconciles FeatureStores into feature-server fleets). No webhooks. The module and the deployed feast-operator share a **cross-repo finalizer contract** over the `feast-capabilities-config` ConfigMap.

### Platform data consumed

- Viper config with `ODH_MODULE_OPERATOR_` prefix: `APPLICATIONS_NAMESPACE` (cache scope, render target, GC scope), `ODH_MODULE_OPERATOR_PLATFORM_TYPE` (selects `overlays/odh` vs `overlays/rhoai`), `PLATFORM_VERSION` (handshake + upgrade hook).
- `RELATED_IMAGE_ODH_FEAST_OPERATOR_IMAGE`, `..._ODH_FEATURE_SERVER_IMAGE`, `..._ODH_KUBE_RBAC_PROXY_IMAGE` via params.env rewrite.
- `spec.oidc.issuerURL` — projected from GatewayConfig by the platform handler (documented "Set at deploy time by the ODH operator from GatewayConfig") → `OIDC_ISSUER_URL` param; no direct GatewayConfig read.
- Platform ConfigMap `odh-data-config` (`platformVersion`) — upgrade gate + `status.releases`.
- `spec.capabilities` (`{featureStore, dataRegistry}.managementState`) — the DSC projection the handler must write in full.
- **Sibling MLflow RBAC** (`mlflows get;list;watch`) mirrored into the deployed feast-operator's role — operand-serving, for MLflow discovery (see mlflow section).

### Installation logic performed

Pipeline: overlay preselect → upgrade hook (no-op today) → OIDC param write → **data-registry namespace choreography** (creates/labels `rhoai-data-registry`; on Removed removes the label **but keeps the namespace and data**) → **capabilities handshake ConfigMap** (`featureStoreEnabled`/`dataRegistryEnabled`/`dataRegistryNamespace`) with a hash-annotation forced rolling restart of the feast-operator (it reads the ConfigMap only at startup) → release actions → kustomize render → stale-selector Deployment migration → SSA. Deploys: `feast.dev` FeatureStore CRD, feast-operator Deployment, SA/RBAC incl. `system:auth-delegator` + tokenreview/subjectaccessreview (operand's kubernetes-auth), metrics Service (+ServiceMonitor in rhoai overlay). **Uninstall is a cross-repo protocol:** writes disabled capabilities, rolls the operator, deletes the ConfigMap while holding its own finalizer, then **waits up to 5 minutes for the feast operator's `feast.dev/capabilities-config-cleanup` finalizer** (Data Registry teardown complete) before finishing.

### Install flow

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

### Dependencies

- **Hard:** none at module level; the deployed feast-operator owns the runtime surface.
- **Sibling:** `MLflow` CRs — RBAC mirrored into the deployed feast-operator's role for tracking-URI discovery (operand-serving).
- **Platform:** full viper `ODH_MODULE_OPERATOR_*` env (namespace, platform type, version); `spec.oidc` from GatewayConfig projection; `spec.capabilities` from the DSC `data` stanza (handler must write the full block); `odh-data-config` handshake watched.
- **Operational:** even its uninstall is a bounded cross-repo protocol with the deployed operator's finalizer.

### Operand inventory

feast-operator + feature-server (feastdev, overridable), kubectl/ose-cli CronJob image (not platform-overridable), kube-rbac-proxy. Feast 0.68.0 pin.

### Duty classification

Module reconciler is **finite/install-orchestration dominated** (no periodic requeue of its own); its one stateful responsibility is the ordered uninstall wait, which runs only during deletion. Continuous duties live one level down in the deployed feast-operator (FeatureStore fleets, materialization CronJobs, MLflow discovery). **Key asymmetry vs MLflow:** the feast module is a pure installer of another operator; even its uninstall is a cross-repo protocol.

---

## Module: trustyai

**Repo:** `opendatahub-io/trustyai-service-operator` @ `l1-kube-linter@3ad9c91`. Ships **two binaries**: the module operator (`trustyai-operator-module/`) and the multi-service workload operator it deploys (TAS, LMES, EvalHub, NemoGuardrails, a Kueue JobMgr integration), selected by `--enable-services`.

### Operator identity

- **Module operator:** singleton `TrustyAI` CR (`default-trustyai`), spec = `managementState` + `enabledServices` + lmeval permits + `mcpGuardrailsMode`. Deploys the workload operator with the injected `--enable-services` list. No webhooks of its own.
- **Workload operator:** per-namespace instance CRs — `TrustyAIService` (one per project, conversion webhook v1/v1alpha1), `LMEvalJob`, `EvalHub` (conversion webhook), `NemoGuardrails`.

### Platform data consumed

- `APPLICATIONS_NAMESPACE` — namespace resolution for operator/operand wiring (workload operator), EvalHub hardware-profiles namespace.
- `RELATED_IMAGE_*` (11 keys) via params.env rewrite; resolution order env → operator ConfigMap → fallback.
- **`odh-trusted-ca-bundle`** — TAS probes it (label `config.openshift.io/inject-trusted-cabundle`) in the CR namespace; EvalHub builds a merged MLflow CA bundle (system + service-serving + user CA).
- **⚠️ Env-name mismatch (verified):** the module operator reads `ODH_PLATFORM_TYPE` (`trustyaimodule/manifests.go:75`) to pick the `rhoai` vs `odh` overlay — but the platform injects `ODH_MODULE_OPERATOR_PLATFORM_TYPE` (`modules_controller_actions_inject_env.go:19`), and `ODH_PLATFORM_TYPE` is only the *platform operator's own* env (CSV/CCM-era). Nothing in the module's manifests defines it: silent fallback to the ODH overlay is likely. Contract alignment finding.
- Platform ConfigMap `odh-trustyai-config` (`platformVersion`) — handshake. The module **publishes** `trustyai-dsc-config` (lmeval permit flags) from its spec, consumed by LMES.
- **Prometheus dependency gate:** module blocks (60s requeue) until a live `monitoring.coreos.com/v1 Prometheus` instance exists; KServe presence reported as observation only.
- **KServe integration (TAS):** re-reads the KServe InferenceService CRD schema **every pass** (version-adaptive), lists InferenceServices, patches `spec.predictor.logger` payload-capture URLs and `MM_PAYLOAD_PROCESSORS` into ModelMesh Deployments (deliberately no serving watch — RHAI-22332).
- **Kueue:** JobMgr binds LMEvalJob → Kueue Workloads; EvalHub watches Kueue Workloads for failure-to-event translation.
- **In-tree adoption:** `adoptInTreeResources` SSA-migrates resources previously managed by the in-tree monolith component (annotation-marked) — another platform→module re-homing precedent.

### Installation logic performed

Module: in-tree adoption → Prometheus gate → kustomize render (overlay by platform or mcp-guardrails mode; image/namespace params) → SSA-deploy the workload operator + CRDs/RBAC per enabled Service → default ConfigMaps (18 eval-collection + 20 provider ConfigMaps for EvalHub, 4 guardrail configs for Nemo) → health aggregation across operator + all operand instances. TAS per-instance: PVC or DB path (secret contract `<cr>-db-credentials`, DB-key validation, **PVC→MariaDB auto-migration**), TLS Service, Deployment + kube-rbac-proxy, NetworkPolicy with identity repair (watches Pod metadata), ServiceMonitors (local + central `openshift-user-workload-monitoring`), OpenShift Route (no HTTPRoute here), serving-integration patches (above); finalizer **removes `MM_PAYLOAD_PROCESSORS` from ModelMesh objects** on deletion. LMES: driver pods with `pods/exec` progress streaming. EvalHub: per-CR Deployment + MCP server/ConfigMap/Route + tenant namespaces/RBAC. NemoGuardrails: per-CR Deployment with placement into the **shared AI-gateway infra namespace** (`odh-ai-gateway-infra` — platform-identity coupling via controller namespace).

### Install flow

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

### Dependencies

- **Hard:** a live `monitoring.coreos.com/v1 Prometheus` instance — blocks reconciliation until present (60s requeue).
- **Sibling — the strongest integration mesh of any module:** KServe InferenceServices (listed every pass) + ModelMesh Deployments (patched with `MM_PAYLOAD_PROCESSORS`, unpatched at deletion); Kueue Workloads (LMEvalJob binding + EvalHub failure translation); MLflow (EvalHub tracking env + merged CA bundle; trusting the mlflowoperator deployment); NemoGuardrails placement into the AI-gateway infra namespace.
- **Platform:** `APPLICATIONS_NAMESPACE`; `odh-trustyai-config` handshake; `odh-trusted-ca-bundle` probe/merge; DSC-derived `trustyai-dsc-config` published for LMES. ⚠️ Reads `ODH_PLATFORM_TYPE`, not the injected `ODH_MODULE_OPERATOR_PLATFORM_TYPE`.

### Operand inventory

trustyai-service (python/java), the workload operator itself, eval-hub, lmes driver/job, nemo-guardrails server, garak LLS provider, vllm orchestrator gateway, lighteval/inspect providers, kube-rbac-proxy. 12 more community eval providers fixed in params.env, **not** platform-overridable.

### Duty classification

- **Module reconciler:** finite install/upgrade/update + one explicit continuous duty — unconditional 60s requeue heartbeat driving periodic health aggregation and the Prometheus gate (a supervisor with polling, unlike MLflow's event-only loop).
- **TAS — the strongest continuous integrator of the set:** unconditional 30s requeue, re-derives the serving contract from the CRD each pass, re-patches payload capture onto **sibling** (non-owned) serving/ModelMesh objects, heals NetworkPolicy identity from Pod changes, diagnoses DB accessibility from pod terminations. It keeps external deployments correctly wired at all times — exactly the live-integration duty class the migration proposal says must land somewhere that keeps operating.
- LMES/EvalHub/NemoGuardrails: per-instance continuous reconciliation (per-job streams, Kueue failure translation, drift over owned sets).

---

## Module: dashboard

**Repo:** `opendatahub-io/odh-dashboard` @ `RHAI-60105-kube-linter@508c95392` — operand (backend/frontend/core-bff) **and** `dashboard-operator/` in one repo. Helm-chart packaged (`dashboard-operator/charts/dashboard`).

### Operator identity

Single `DashboardReconciler` for the singleton `Dashboard` CR (`default-dashboard`), with label-scoped cache (`part-of in {dashboard, maas-portal}`) and a validating webhook (singleton enforcement, orchestrator-only writes to cross-namespace RBAC fields, RBAC-state ConfigMap protection). Deploys the dashboard + core-bff + a per-module federation architecture (11 module pods).

### Platform data consumed — the widest surface of any module

- Module CR projection is the main channel: `managementState`, `spec.components` (**a snapshot of DSC component availability** that gates the mlflow/modelregistry/evalhub/automl/autorag/dataRegistry module demand), `gateway.domain`, `legacyRedirects`, `observability` (Perses target), `maasPortal`, `notebooksNamespace`/`modelRegistryNamespace`, module overrides.
- `APPLICATIONS_NAMESPACE` — operand namespace; `RELATED_IMAGE_*` — ~20 keys (incl. the `MOD_ARCH_*` module images).
- **`MONITORING_NAMESPACE` and `ODH_MODULE_OPERATOR_PLATFORM_TYPE` are not read**: monitoring namespace is **hardcoded** (`redhat-ods-monitoring` for RHOAI) and platform identity comes from cluster probing (CatalogSource/OperatorCondition/ClusterExtension detection). Alignment finding — same class as trustyai's.
- Platform ConfigMaps: `odh-dashboard-config` (distribution + platformVersion handshake, platform annotations take precedence); the operand mounts **`odh-trusted-ca-bundle`** (+service-ca bundles) into both containers.
- **Operand runtime consumption (the deepest platform coupling in the product):** backend watchers poll DSC v2 status, DSCI, the `Auth` singleton (frontend patches `spec.adminGroups/allowedGroups`), `AIHub` (`spec.instancesNamespace` = model registry ns), `OdhDashboardConfig`, operator subscription status, ConsoleLinks; frontend user-token watches over Projects/Notebooks/InferenceServices/LLMInferenceService(Config)s/ModelRegistries/DSPAs/FeatureStores/kueue/Ray/HardwareProfiles/Routes/Gateways/GatewayConfig; backend service pass-throughs to DS Pipeline, Prometheus/Thanos, MLflow, trustyai, mlmd, model registry (including **creating model-registry DB password Secrets, certificates, role bindings**); route/URL discovery of sibling components' services (writes the `ENABLED_APPS` ConfigMap). The dashboard backend also **reads sibling `ModelRegistry` instance CRs directly** and the frontend lists DSC v1 — the platform handler mirrors `status.components.workbenches.workbenchNamespace` into DSC status specifically for this operand.

### Installation logic performed

Kustomize payloads baked into the image with platform roots (`/odh`, `/rhoai`, XKS short-circuits URL). Core set: 3-container Deployment, Service, HTTPRoute on `data-science-gateway`, CRDs (`OdhDashboardConfig`, `OdhApplication`, `OdhDocument`, `QuickStart`), user RBAC grants. **Module federation:** deploys 11 standalone module UI pods per demand derived from the projected `spec.components`, maintains the `federation-config` ConfigMap the operand mounts as `MODULE_FEDERATION_CONFIG` (hash-annotation rollouts). Observability: renders PersesDashboards + NetworkPolicies into the monitoring namespace (5-min retry while the Perses CRD is absent). MaaS Portal: separate core-bff Deployment + `/maas-portal/` HTTPRoute with a rename migration from the legacy name. `spec.legacyRedirects`: adopts **GatewayConfig-owned** redirect objects via `WithLegacyOwners` (handover from the gateway service). Namespaced RBAC into notebooks/model-registry namespaces gated on per-namespace opt-in labels with a durable grant inventory + monotonic consent. Finalizer `cleanup` with ordered teardown (namespaced RBAC → redirects → MaaS → label sweep), skipping chart-owned operator resources.

### Install flow

```mermaid
flowchart TD
    P["platform renders dashboard-operator helm chart,<br/>injects env + images, creates Dashboard CR"] --> CR["Dashboard CR default-dashboard"]
    CR --> CORE["core set from image-baked platform root:<br/>3-container Deployment + Service<br/>+ HTTPRoute on data-science-gateway + CRDs + user RBAC"]
    CR --> FED["module federation: 11 module UI pods on demand<br/>from projected spec.components,<br/>federation-config CM, hash rollouts"]
    CR --> OBS["observability: PersesDashboards + NetworkPolicies<br/>into monitoring ns, 5-min retry while Perses CRD absent"]
    CR --> MAAS["MaaS portal: core-bff Deployment + /maas-portal/ HTTPRoute,<br/>rename migration from legacy name"]
    CR --> LR["legacyRedirects Managed:<br/>adopt GatewayConfig-owned objects, WithLegacyOwners"]
    CR --> NRB["namespaced RBAC into notebooks + model-registry ns,<br/>opt-in labels, consent + durable grant inventory"]
    CORE --> ST["per cycle: module demand, federation recompute,<br/>RBAC GC, drift repair -> conditions to platform"]
    FED --> ST
    OBS --> ST
    MAAS --> ST
    DEL["finalizer cleanup"] -.-> TEAR["ordered teardown: namespaced RBAC -><br/>redirects -> MaaS -> label sweep"]
```

### Dependencies

- **Hard:** the shared gateway (`data-science-gateway`) for its HTTPRoutes; platform ConfigMap for the distribution handshake.
- **Operand runtime (the deepest coupling in the product):** DSC v2 status + DSCI status + AIHub (registry namespace) + Auth singleton (frontend **writes** admin/allowed groups) + OdhDashboardConfig + OdhApplication/Document/QuickStart + ConsoleLinks + subscription status; pass-throughs to DSP (DSPA service proxy), MLflow, trustyai, mlmd, model registry (backend **creates** registry DB secrets/certificates/role bindings); user-token watches over Projects/Notebooks/InferenceServices/ModelRegistries/DSPAs/FeatureStores/kueue/Ray/HardwareProfiles/Routes/Gateways/GatewayConfig.
- **Conditional:** module demand gated on the projected `spec.components` snapshot (mlflow/modelregistry/trustyai/aipipelines/dataRegistry); Perses CRD for observability; `workbenchNamespace` mirrored into DSC status specifically for this operand.

### Operand inventory

odh-dashboard, core-bff, kube-rbac-proxy, 11 module UIs (`mod-arch-*` family), maas-portal (reuses core-bff), model-registry async-upload Job image (run by the BFF), nginx legacy redirect.

### Duty classification

- **Continuous:** `Owns()`-watch drift over ~14 kinds; watch-driven ConfigMaps/namespaces; periodic requeues (MaaS 1m, route admission 10s, observability detect 5m, configurable heartbeat); per-cycle module-demand evaluation, federation ConfigMap recompute, namespaced-RBAC reconcile+GC, drift repair (Service port, stale containers).
- **Finite:** legacy cleanups, RBAC inventory migration, legacy-redirect/MaaS-portal handovers, consent bootstrap.
- **The operand is a continuous platform integrator by construction** (polling watchers + user-token pass-throughs + sibling-CR reads) — the migration doc's `DSCLegacyStatusFieldsWriter` TODO exists precisely because this operand still reads DSC status fields instead of module CRs.

---

## Module: workbenches

**Repo:** `opendatahub-io/workbenches-operator` @ `main@2a03966` (fresh clone). Helm-chart packaged. **Is** the notebooks platform — does not merely wrap it.

### Operator identity

Single `WorkbenchesReconciler` for the singleton `Workbenches` CR (`default-workbenches`); **two operational mutating webhooks on `kubeflow.org/v1 Notebooks`** (connection-Secret injection from the `opendatahub.io/connections` annotation with SSAR permission checks; HardwareProfile injection — tolerations/resources/GPU, kueue queue-name label, DRA ResourceClaim `hwp-dra`). Deploys **three** notebook-controller stacks: upstream `kf-notebook-controller`, the ODH notebook-controller (culling, proxy, pipeline RBAC, kube-rbac-proxy sidecar injection on Notebook pods), and the v2 `workspaces-controller` (Kubeflow Workspaces gateway-mode + jupyterlab/codeserver WorkspaceKinds, gated by `spec.workbenchesV2`).

### Platform data consumed

- `APPLICATIONS_NAMESPACE` — deploy namespace, ConfigMap watch scope, CRD-watcher scoping (falls back to `spec.platform` defaults); recorded to `status.applicationsNamespace`.
- `RELATED_IMAGE_*` — ~30 keys: the three controllers + ~14 notebook ImageStreams (jupyter/codeserver variants) + 6 pipeline-runtime images.
- **`MONITORING_NAMESPACE` and `ODH_MODULE_OPERATOR_PLATFORM_TYPE` are not read** — metrics NetworkPolicy enumerates monitoring namespaces **statically** in chart values; platform identity comes from the projected **`spec.platform`** field (written by the platform handler from the release identity). Same alignment finding class as dashboard/trustyai.
- Platform ConfigMap `odh-workbenches-config` — `distribution.name/version` + `platformVersion` handshake that **gates Ready** (missing ConfigMap ⇒ "Standalone", no handshake requirement).
- Gateway data arrives **projected**: `spec.gatewayDomain` → `gateway-url` param (odh-notebook-controller `GATEWAY_URL` env), `spec.ingresses` (Gateway assignments) serialized into the `odh-notebook-controller-config` ConfigMap the notebook controller consumes dynamically; `spec.mlflowEnabled` mirrors the DSC MLflow state as a param.
- Cluster data: OpenShift `APIServer` TLS profile (cipher posture + restart-on-change), managed-label `ImageStream` watch (drift + informational condition).
- No DSC/Auth/GatewayConfig CR reads.

### Installation logic performed

Render (baked `opt/manifests/workbenches` tree, per-platform groups, image/param injection) → SSA `ForceOwnership` (field owner `workbenches-operator`), **merging** live Deployment resources/replicas unless `opendatahub.io/managed=true`, stripping `.rules` from aggregated ClusterRoles to avoid fighting the aggregation controller. CRDs applied but **never deleted**. Namespace ensure with label-only ownership so **user Notebooks survive CR deletion**. Continuous per-reconcile GC of labeled resources absent from the render; finalizer `workbenches-cleanup` + `Removed` label sweeps. Status machine gates `Ready` on distribution alignment + platform-version handshake. No Jobs/migrations.

### Install flow

```mermaid
flowchart TD
    CR["Workbenches CR default-workbenches"] --> RN["render baked opt/manifests/workbenches per platform group,<br/>images + section-title + gateway-url + mlflow-enabled params"]
    RN --> NCFG["odh-notebook-controller-config:<br/>spec.ingresses JSON, GATEWAY_URL from spec.gatewayDomain"]
    NCFG --> SSA["SSA ForceOwnership, merge live Deployment fields,<br/>strip rules from aggregated ClusterRoles"]
    SSA --> S1["kf-notebook-controller"]
    SSA --> S2["odh-notebook-controller,<br/>kube-rbac-proxy sidecar injection on Notebook pods"]
    SSA --> S3["workspaces-controller + jupyterlab/codeserver WorkspaceKinds,<br/>gated by spec.workbenchesV2"]
    SSA --> IMS["~14 notebook ImageStreams + 6 pipeline-runtime ImageStreams"]
    S1 --> HS["distribution + platformVersion handshake gates Ready,<br/>30s requeues until settled"]
    S2 --> HS
    S3 --> HS
    NB["Notebook create/update, cluster-wide"] -.-> WHK["two mutating webhooks:<br/>connection Secret injection via opendatahub.io/connections,<br/>HardwareProfile + tolerations + DRA claim + kueue queue label"]
```

### Dependencies

- **Hard:** kubeflow `Notebooks` CRD (packaged); Gateway API CRDs (vendored externals) for Notebook HTTPRoutes; the shared gateway via projected `spec.gatewayDomain`/`spec.ingresses`.
- **Sibling:** `spec.mlflowEnabled` mirrors the mlflowoperator module state; the dashboard consumes `status.applicationsNamespace` (workbenchNamespace) via DSC status; hardware-profile injection reads `infrastructure.opendatahub.io HardwareProfile`.
- **Platform:** `odh-workbenches-config` handshake **gates Ready** (missing ConfigMap ⇒ Standalone, no gate); `APIServer` TLS profile with restart-on-change; ImageStream watch.
- **Notably not consumed:** `MONITORING_NAMESPACE` (static chart list), platform-type env (uses projected `spec.platform`).

### Duty classification

- **Continuous:** generation-driven reconcile + `Owns()` over 13 kinds; deployment-availability watch; platform-config watch + 30s requeues until handshake; ImageStream drift; per-reconcile GC; and the **two runtime admission webhooks on Notebooks are themselves continuous duties** (every Notebook create/update in the cluster passes through this operator).
- **Finite:** namespace bootstrap, initial apply, webhook TLS bootstrap, release metadata handshake per version, sweeps.

---

## Module: aigateway

**Repo:** `opendatahub-io/ai-gateway-operator` @ `main@6ade648` (fresh clone). A second-level orchestrator: vendors and deploys domain operators for three sub-modules (`batchGateway`, `modelsAsAService`, `aiGrid`), each a `Managed|Removed` toggle on the `AIGateway` CR (`default-aigateway`). Absorbed the retired `modelsasservice` module.

### Operator identity

Single framework reconciler, no webhooks. Sub-module → domain operator mapping: `batchGateway` → llm-d-batch-gateway-operator (`LLMBatchGateway`, `batch.llm-d.ai`); `modelsAsAService` → maas-controller (multi-tenant runtime: Tenants/AITenants/Configs/…) **plus** ai-gateway-controller (data-plane guardrails: `AIGuardrails` → injects `praxis-extproc` Envoy sidecar); `aiGrid` → grid-operator into a derived namespace. The **runtime Envoy data plane** is explicitly *not* deployed by this module — the platform operator creates `maas-default-gateway` in `openshift-ingress`.

### Platform data consumed

- Full viper `ODH_MODULE_OPERATOR_*`: `ODH_MODULE_OPERATOR_APPLICATIONS_NAMESPACE` (render target, **infra-namespace derivation** `redhat-ods-applications→redhat-ai-gateway-infra`, GC scope), `platform-type` (**`XKS` switches the maascontroller render to the `overlays/xks`** cert-manager variant) and version (release handshake).
- `MONITORING_NAMESPACE` — read once per process, written into the vendored maascontroller `params.env` → `maas-parameters` ConfigMap → maas-controller `--monitoring-namespace` flag (one of the few genuine consumers of this injected var).
- `RELATED_IMAGE_*` per sub-module (~16 keys: batch-gateway operator/apiserver/processor/gc/async, maas controller/api/discovery, payload-processing, ai-gateway-controller, praxis-extproc, kube-auth-proxy, grid-operator, ubi-minimal for API-key cleanup jobs, python-312 for the tenancy proxy).
- Platform ConfigMap `odh-aigateway-config` (`platformVersion`) — watched; handshake to `status.releases[platform]`, preserved through failed reconciles.
- Sibling CRs: MaaS `Config/default` (dynamic watch, mirrors `Ready`/`TenantsHealthy`), AI Grid CRDs for `Established`. **No GatewayConfig/Dashboard/KServe reads** — auth-audience/OAuth details live in the domain controllers' own CRs.

### Installation logic performed

Pipeline: per-sub-module manifest selection and params rewrite → infra-secret-migration RBAC (maas-controller copies `maas-db-config` across the namespace boundary) → migrations (`migrateMaasControllerSelector` for the modelsasservice→aigateway label ownership move, legacy PodMonitor delete) → SSA deploy → status. **MaaS teardown choreography:** when `modelsAsAService: Removed`, the rendered maas-controller Deployment gets `maas.opendatahub.io/teardown-requested=true`; the module keeps both maas and ai-gateway-controller rendered until the Deployment carries `teardown-completed=true`, and only then lets GC collect them — an annotation-based handshake with a domain operator, with grid CRDs never GC'd. Infra namespace + DB secret deliberately preserved on removal.

### Install flow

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

### Dependencies

- **Hard (environmental, not rendered by the module):** the runtime Envoy data plane — the platform operator creates `maas-default-gateway` in `openshift-ingress`; Kuadrant policies applied separately (`gateway-default-deny` excluded from its render); the maas-controller assumes both.
- **Sibling:** MaaS `Config/default` (watched, mirrored status), AI Grid CRDs. **No GatewayConfig/Dashboard/KServe reads.**
- **Platform:** full viper `ODH_MODULE_OPERATOR_*`; `MONITORING_NAMESPACE` forwarded into maas-controller params; XKS platform-type switches the cert-manager overlay; `odh-aigateway-config` handshake.

### Duty classification

Module controller: **finite install orchestration + continuous status mirroring** (sub-module readiness, MaaS Config mirror, bounded teardown wait). The deployed domain controllers are the continuous runtime: maas-controller (per-tenant namespaces/subscriptions/api-keys/gateway policies), ai-gateway-controller (per-request-path data-plane config), batch-gateway operator (batch workload lifecycle), grid-operator.

---

## Module: mcplifecycleoperator

**Repo:** `opendatahub-io/mcp-lifecycle-module-operator` @ `main@b83dee0` (fresh clone). Structurally the simplest module: the CR is `MCPLifecycleOperator` with **managementState as its entire spec** — a pure enablement toggle. Replaces nothing; upstream is `kubernetes-sigs/mcp-lifecycle-operator` v0.1.0, vendored as a SHA-pinned embedded YAML and deployed as the domain operand (reconciles `MCPServer`/`MCPGatewayBinding`, `mcp.x-k8s.io`).

### Platform data consumed — ⚠️ implements none of the env contract

- `APPLICATIONS_NAMESPACE` — **not read**; the operand runs in the **module operator's own namespace** (`SYSTEM_NAMESPACE`), not the applications namespace. Architectural outlier vs every other module.
- `MONITORING_NAMESPACE` / platform-type env — **not read**; platform type hard-coded `"OpenDataHub"` in deploy/GC params.
- `RELATED_IMAGE_ODH_MCP_LIFECYCLE_OPERATOR_IMAGE` — the only image var; falls back to the SHA-pinned embedded image.
- Platform ConfigMap `odh-mcplifecycleoperator-config` — watched; `distribution`+`platformVersion` handshake, committed to status only after a fully successful reconcile.
- Cluster TLS profile (`config.openshift.io APIServer`) — projected into operand `TLS_*` envs; restart-on-change.
- **cert-manager dependency gate** — operand webhook/metrics certs are cert-manager-minted; reconcile requeues with `CertManagerNotInstalled` while the CRD is absent.
- **Gateway: discovery only.** Finds `MCPGatewayExtension` (`mcp.kuadrant.io`) objects and resolves their target Gateways' usable listeners, publishing them as `status.availableMCPGateways` — the platform gateway surfaces to MCP consumers through these. No GatewayConfig read; no routes created by the module.

### Installation logic performed

Render with transforms (platform part-of label, namespace, cert-manager DNS rewrites to guard conversion-webhook TLS, image replace, **`--network-policy-default-posture=restricted`** — upstream default flipped to least-privilege) → SSA → label-scoped GC → readiness → **conversion-health gate**: paged LIST of all MCPServers at v1 and v1beta1 to prove the conversion webhook serves both versions, *deferring the platform-version handshake* until verified. **Storage-version migration:** creates/observes a cluster-scoped `StorageVersionMigration` (OpenShift storage-version-migrator) with a bounded retry budget — the only module explicitly doing CRD stored-version migration through the API machinery. `Removed` → label GC sweep + deletion of owned StorageVersionMigrations.

### Install flow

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

### Dependencies

- **Hard:** cert-manager (webhook + conversion + metrics certs; hard gate with requeue), `migration.k8s.io StorageVersionMigration` (OpenShift storage-version-migrator).
- **Sibling:** `MCPGatewayExtension` + Gateway API Gateways — discovered for `status.availableMCPGateways` (the platform gateway surfaces to MCP consumers this way); owned operand creates HTTPRoutes on the discovered Gateways.
- **Platform:** **none of the env contract is implemented** — `APPLICATIONS_NAMESPACE` unread (operand lands in the module operator's own namespace), platform type hard-coded `OpenDataHub`; only `odh-mcplifecycleoperator-config` (handshake) and the `APIServer` TLS profile are consumed.

### Duty classification

Module reconciler: finite install orchestration; its two quasi-continuous loops (conversion LISTs, migration requeues) are bounded to the upgrade window and skip once settled. Continuous runtime duty is the domain operand's: per-`MCPServer` Deployment/Service/NetworkPolicy with verification handshake, `MCPGatewayBinding` → HTTPRoute registration, kuadrant registration, declaratively enforced restricted network posture.

---

## Module: ogx

**Repo:** `opendatahub-io/ogx-k8s-operator` @ `odh@8c4ee3b` (fresh clone — the `odh` branch is the module packaging source, matching the platform pin). Replaces the deprecated `llamastackoperator`; retains the `LlamaStackDistribution` CRD read-only for adoption. Two operators: the **root/domain** operator (`OGXServer`, `ogx.io/v1beta1` — the "GenAI experience core" server workloads, validating webhook) and the **ogx-module** operator (`ogx-module/`, separate Go module) reconciling the singleton `OGX` CR (`default-ogx`, spec currently managementState only) and deploying the root operator.

### Platform data consumed

- Module: full `ODH_MODULE_OPERATOR_*` viper contract plus an explicit `APPLICATIONS_NAMESPACE`/`RHAI_APPLICATIONS_NAMESPACE` fallback chain; `platform-name` selects `overlays/rhoai` vs `overlays/odh`; `RELATED_IMAGE_ODH_OGX_K8S_OPERATOR_IMAGE` + `..._ODH_OGX_CORE_IMAGE` rewritten into the staged params at render; platform ConfigMap `odh-ogx-config` (`platformVersion`) watched, echoed to `status.distribution.version` + `status.releases[platform]`.
- Root operator (domain): **auto-detects the platform `odh-trusted-ca-bundle` ConfigMap** in each OGXServer namespace and merges it with per-CR CAs into a managed `<name>-ca-bundle` (hashed into the pod template for rollout; CA changes re-reconcile instances) — direct consumption of the certconfigmapgenerator product. `RELATED_IMAGE_ODH_OGX_CORE_IMAGE` overrides the embedded distribution images (`rh`/`rh-dev` keys).
- **Praxis, not GatewayConfig:** in the RHOAI topology OGX is fronted by "Praxis"; `spec.praxisMode` targets pods labeled `praxis-gateway` in `praxis-standalone`. Integration is network-level only (NetworkPolicy ingress peer admits only Praxis pods; external exposure enforced off in Praxis mode — any operator-owned Ingress is deleted; legacy mode requires user-provided hostname+TLS). No auth-audience or OAuth client knowledge in this repo — flagged uncertainty about the frontend-side discovery.

### Installation logic performed

Module: finalizer + platform-version refresh → kustomize render of the staged root-operator overlays (skips the Namespace object; drops ServiceMonitor/PrometheusRule when the monitoring API isn't served) → SSA → readiness (root deployments, webhook resources incl. serving Secret refs, **cluster-wide `OGXServer` health aggregation**) → status. Root operator: **legacy LlamaStack adoption** (PVC/Service/Ingress via `ogx.io/adopt-*` annotations, safe scale-down) → config generation (`config.yaml` from declarative providers/resources/storage merged with base config resolved from **OCI image labels** of the distribution) → managed CA bundle → kustomize apply with hash-driven rollouts → **one-shot Praxis cutover migration Job** (`ogx migrate praxis`, attempt-bounded) → live health probes of the core's `/v1/providers` and `/v1/version` → startup cleanup of legacy ClusterRoleBindings. The OGX Core PVC is deliberately outside ownerRef to avoid data loss.

### Install flow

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

### Dependencies

- **Hard (convention):** the "Praxis" frontend — `spec.praxisMode` targets `praxis-gateway` pods in `praxis-standalone`; integration is network-level only (NetworkPolicy peer, no Ingress in Praxis mode). No auth-audience knowledge in-repo.
- **Sibling:** none; replaced llamastackoperator (the legacy `LlamaStackDistribution` CRD is retained read-only as the adoption source).
- **Platform:** full `ODH_MODULE_OPERATOR_*` viper contract + `APPLICATIONS_NAMESPACE`/`RHAI_APPLICATIONS_NAMESPACE` fallback chain; platform-name selects the overlay; `odh-ogx-config` handshake; the root operator auto-detects `odh-trusted-ca-bundle` per OGXServer namespace.

### Operand inventory

root ogx operator (`odh-ogx-k8s-operator`, v0.18.0), OGX Core distribution images (embedded `distributions.json`: starter/remote-vllm/meta-reference-gpu/postgres-demo, overridden by the RHAI core image), the module operator image itself.

### Duty classification

Module: finite install + continuous supervision (10s requeues only while root operator/webhook not ready; OGXServer health aggregation each reconcile). Root operator: **continuous lifecycle manager** — fixed 5-minute requeue, config-hash rollouts, live HTTP probing, CA refresh. Finite sub-duties: legacy adoption, unsafe-Ingress cleanup, the attempt-bounded Praxis cutover Job, startup upgrade cleanup.

---

## In-tree component: kueue — a config projection, not an operand

**Platform operator code:** `internal/controller/components/kueue` (runlevel 31 with the serving stack).

### Identity and correction to a common assumption

The `Kueue` component CR (`components.platform.opendatahub.io/v1alpha1`, singleton `default-kueue`) is the only in-tree component left — and the platform operator **never deploys Kueue controller images**. It renders no manifests at all (`rr.Manifests` stays empty; Kueue is absent from `manifests-config.yaml`); it is a *gate + config projection* in front of the **externally installed** Red Hat `kueue-operator` (detected via OLM v0 OperatorCondition or OLMv1 ClusterExtension). **`Managed` is not supported** — a precondition rejects it; only `Unmanaged` works, and the shipped sample defaults to `Removed`.

### Platform data consumed/produced

- Consumes DSC `spec.components.kueue` (`autoCreateQueues`, default queue names), the applications namespace, the **`kueue-manager-config` ConfigMap** (key `controller_manager_config.yaml` — created by other components, e.g. DSP, never by this repo), the **`Auth` service CR** (`spec.adminGroups` → `kueue-admin-rolebinding` ClusterRoleBinding), node allocatable CPU/memory/GPU, namespaces labeled `kueue.openshift.io/managed`, and the installed Kueue CRD version (v1beta1/v1beta2 discriminated).
- Produces: the external operator's **`Kueue CR (cluster, kueue.openshift.io)`** translated from the ConfigMap (integrations incl. Pod/Deployment/RayJob/JobSet/TrainJob/LeaderWorkerSet/SparkApplication with version gates, gang scheduling, fair-sharing preemption), all annotated `ManagedByODHOperator: false` so the platform never claims the external operator's resources; optional default ResourceFlavors/ClusterQueue/LocalQueues; DSC status.

### Install flow

```mermaid
flowchart TD
    DSC["DSC spec.components.kueue, Unmanaged only"] --> CK{"external kueue-operator installed?<br/>OLM OperatorCondition or ClusterExtension"}
    CK -->|"no"| STOP["stop, KueueOperatorNotInstalled"]
    CK -->|"yes"| TR["translate kueue-manager-config ConfigMap<br/>into external Kueue CR cluster,<br/>integrations with version gates,<br/>ManagedByODHOperator false"]
    TR --> AQ{"spec.autoCreateQueues?"}
    AQ -->|"true"| QES["default ResourceFlavors + ClusterQueue sized<br/>to node allocatable + LocalQueue per kueue-managed ns"]
    AQ -->|"false"| RBK
    TR --> RBK["kueue-admin-rolebinding from Auth adminGroups<br/>+ batch-user ClusterRole label"]
    RBK --> MONI["watch external Kueue CR + operator condition<br/>for Degraded, report DependenciesAvailable"]
```

### Dependencies

- **Hard:** the **external** Red Hat kueue-operator (OLM/ClusterExtension, `openshift-kueue-operator`) — `Managed` unsupported, `Unmanaged` requires it installed; its `Kueue` CR (`cluster, kueue.openshift.io`) is both output and health-watch target.
- **Sibling:** the `kueue-manager-config` ConfigMap — created by **DSP**, not by this component; the `Auth` service CR (adminGroups); namespaces labeled `kueue.openshift.io/managed`.
- **Consumers (reverse):** trainer/ray/spark workloads dispatch through Kueue per the platform-side pairing; TrustyAI JobMgr and EvalHub bind to Kueue Workloads; odh-observability attributes GPU hours per Kueue queue.
- **Platform:** node allocatable for queue sizing; Kueue CRD version discrimination (v1beta1/v1beta2).

### Duty classification

Continuous but lightweight: reacts to namespace labels, the Auth CR, queue-CR and operator-condition changes. The heavy continuous scheduling duty belongs to the external operator. **No operand duty, no CRD ownership, no images** — for the migration this is the cleanest shape in the product: pure configuration against a foreign controller.

*(Vestigial finding: the embedded kueue PrometheusRules (`kueue/monitoring/kueue-prometheusrules.tmpl.yaml`) are dead content on `main` — nothing consumes `ComponentRulesFS` since the monitoring service moved out-of-tree.)*

---

## Cluster-wide dependency charts (CCM, xKS only)

**Repo:** `opendatahub-io/odh-gitops` @ `main@b25ec63` (fresh clone; `charts/dependencies/*`), rendered by the platform operator's **Cloud Controller Manager** — on xKS only, driven by provider `KubernetesEngine` CRs (`infrastructure.opendatahub.io`, created by the odh-gitops xKS install chart). Two-phase chart lifecycle states, SSA deploy with infrastructure part-of labels, per-dependency readiness conditions, finalizer-ordered operator-CR deletion (Istio CR first).

| Chart | What it actually is | Operator CR | Deployed images |
|---|---|---|---|
| `lws-operator` | Red Hat LeaderWorkerSet operator (bundle 1.1.0, **kubernetes-sigs/lws**) | `LeaderWorkerSetOperator/cluster` (operator.openshift.io) | lws-rhel9-operator + operand env var |
| `sail-operator` | **Istio Sail Operator (OSSM 3.x service mesh), *not* Kubeflow** — deploys `servicemesh-operator3` with ~20 per-Istio-version image pins | `Istio/default` (sailoperator.io, v1.30-latest) | istio-rhel9 istiod/cni/proxyv2/ztunnel |
| `gateway-api` | Pure CRDs (v1.4.0: Gateway, GatewayClass, HTTPRoute, GRPCRoute, BackendTLSPolicy, ReferenceGrant) — no controller, health = management policy only | none | none |
| `rhcl-operator` | **Red Hat Connectivity Link (Kuadrant)** — kuadrant/authorino/limitador/dns operators (bundle 1.3.0); ~30 CRDs incl. Kuadrant policy APIs that KServe/TrustyAI/MCP target | `Kuadrant/kuadrant` (kuadrant.io/v1beta1); CCM dependency defaults **Unmanaged** (opt-in) | four rhcl-1 operator images |

**Duty classification:** each chart is finite apply; each deployed operator is a continuous *dependent* (LWS scheduling, Istio mesh, Kuadrant policy enforcement). Gateway-API is finite CRD install with no controller. For the migration: these are already Helm charts consumed by an installer-side renderer — the closest existing analogue to the proposal's dependency-chart mechanism.

---

## Module: monitoring

**Repo:** `opendatahub-io/odh-observability` @ `main@0979eb5`. Correction to a common assumption: the chart is **not** "dashboards with no controller" — `charts/odh-observability` is the *module-operator distribution chart* that deploys the odh-observability **operator**, and the operator deploys the monitoring subsystems.

### Operator identity

The operator manages the singleton `Monitoring` CR (`services.platform.opendatahub.io/v1alpha1`, `default-monitoring` — the module CR, `ConfigFromDSCI`) and dynamically detects which prerequisite operators are installed, then provisions: MonitoringStack + ThanosQuerier (Cluster Observability Operator), TempoMonolithic/TempoStack (traces), OTel Collector, the usage-logs stack (ClusterLogForwarder + Loki), **Perses** dashboards/datasources, korrel8r, accelerator recording rules (including Kueue queue attribution), plus a **mutating webhook that injects labels on ServiceMonitors/PodMonitors**. Grafana is *not* deployed — dashboarding is Perses-based.

### Platform data consumed

The platform handler passes Helm values `operatorNamespace` (= applications namespace) and `monitoringNamespace` (= DSCI monitoring namespace, `redhat-ods-monitoring` on RHOAI) — one of the few direct consumers of the monitoring-namespace plumbing — and always `otelOperatorNamespace` for cert-manager RBAC scoping. `BuildModuleCR` translates the full DSCI `spec.monitoring` stanza (metrics/traces/logs/usageLogs, stripped when storage+exporters absent, TLS nulled when disabled, default 2 collector replicas / 1 on single-node). Related images: the operator itself, kube-rbac-proxy, prom-label-proxy, perses, korrel8r.

### Install flow

```mermaid
flowchart TD
    DSCI["DSCI spec.monitoring"] --> BF["platform handler BuildModuleCR:<br/>Monitoring CR with metrics/traces/logs/usageLogs,<br/>chart values operatorNamespace + monitoringNamespace,<br/>always otelOperatorNamespace"]
    BF --> CH["Helm render odh-observability chart -><br/>SSA deploy the odh-observability operator"]
    CH --> CR["Monitoring CR default-monitoring, ConfigFromDSCI"]
    CR --> OP["odh-observability operator:<br/>dynamically detect prerequisite operators"]
    OP --> SYS["provision subsystems: MonitoringStack + ThanosQuerier via COO,<br/>Tempo monolithic or TempoStack, OTel Collector,<br/>Loki + ClusterLogForwarder for usage logs,<br/>Perses dashboards + datasources, korrel8r,<br/>accelerator recording rules incl Kueue attribution"]
    OP --> WHK["mutating webhook injects labels<br/>on ServiceMonitors / PodMonitors"]
    SYS --> ST["conditions -> module status -> platform"]
```

### Reconcile machinery (deep dive)

**Chart → operator split.** The chart ships the **Monitoring CRD**, the operator Deployment, the manager ClusterRole (incl. the Tempo write-ACL resource **named by the monitoring namespace** — rendered into RBAC at chart time — and a per-namespace **OTel-operator cert-manager ClusterRole** rendered only when `otelOperatorNamespace` is set: that is why the platform must pass it, for TargetAllocator mTLS provisioning), the cert-manager-bootstrapped mutating webhook, the metrics Service + reader RBAC bound to the MonitoringStack Prometheus SA, a hardened NetworkPolicy (webhook port restricted to apiserver CIDRs — `webhookIngressCIDRs` is a required value), and a canary probe namespace. `env` chart values are the `RELATED_IMAGE_*` injection point.

**Stanza → subsystem mapping** (CEL-gated: metrics needs storage and/or exporters; `spec.namespace` immutable): `metrics.storage` → MonitoringStack + ThanosQuerier (COO v1.5.x line validated by CSV probing) plus the secure-metrics chain below; `metrics` always → the OTel collector `data-science-collector` (**confirmed as kserve's tracing endpoint**: the OTel operator derives `data-science-collector-collector.<ns>.svc:4317` from the instance name); `traces.storage` → TempoMonolithic (pv) or TempoStack (s3/gcs) + the Perses traces datasource; `logs` → LokiStack + ClusterLogForwarder in `openshift-logging`; `usageLogs` → a **second** collector + separate LokiStack with optional remote fan-out (bearer-token secret, stamped attributes, ACM hub/spoke support); any of them → korrel8r. High-value OCP series (`kube_pod_labels`/`kube_pod_owner` — the Kueue-attribution join inputs) are **federated from the platform Prometheus** into the DS stack. A **storage-isolation gate** refuses to render both Loki pipelines when their (endpoint, bucket) overlap and shields them from GC (`StorageConflict`).

**The webhook and the secure-metrics chain.** The mutating webhook injects exactly one label — `monitoring.opendatahub.io/scrape: "true"` — on ServiceMonitors/PodMonitors in both API groups, only in already-enrolled namespaces, only while `default-monitoring` exists: it makes scrape enrollment for the central DS stack automatic (modules' monitors work without knowing the selector convention), while ValidatingAdmissionPolicies keep enrollment admin-only. `failurePolicy: Fail`, self-probed every 5 minutes with canary PodMonitors feeding a critical alert. Read lanes are **caller-token chains, no shared SAs**: namespace lane = kube-rbac-proxy (TokenReview + per-namespace SAR) → **method-gate sidecar** (the operator's own image; GET/HEAD only — a POST body can never merge into prom-label-proxy's form parsing) → prom-label-proxy → Prometheus; a Thanos proxy adds a multi-namespace lane and an RBAC'd cluster-wide admin lane; four Perses datasources pin these lanes by exact CR name (`data-science-prometheus-datasource` is the mandatory-`namespace=` default — a documented breaking change from the old cluster default).

**Shipped rules/dashboards.** Operator-self alerts (incl. webhook-down), accelerator recording rules and the **Kueue attribution tier**: `accelerator_gpu_hours_allocated_kueue` joins DCGM attribution against federated `kube_pod_labels` with the `cluster:` identity label, plus billing shapes per namespace/cluster/model/device/queue — with anti-forgery relabel drops that reject workload-supplied `accelerator_*` names and `odh_*` provenance markers at scrape time. PersesDashboards: GPU-health admin (best-effort-rendered) and traces; the six Observe UI dashboards belong to other modules and coexist as separate CRs in the same namespace — this operator never lists or deletes objects it does not own.

```mermaid
flowchart TD
    P["platform handler renders chart: operator, RBAC, Monitoring CRD,<br/>webhook + probe ns, networkpolicies"] --> CR["Monitoring CR default-monitoring from DSCI spec"]
    CR --> NG{"spec.namespace equals MONITORING_NAMESPACE?"}
    NG -->|"no, no retry"| STOP["MonitoringNamespaceMismatch"]
    NG -->|"yes"| DEP{"OLM detection gate: COO, OTel, cert-manager,<br/>tempo, loki, cluster-logging per stanza"}
    DEP -->|"missing, event-driven wait"| WAIT["MonitoringDependenciesReady False, named operators"]
    DEP -->|"present"| TD["template data: SNO replicas, cluster identity,<br/>TLS profile, images, validated exporters"]
    TD --> ACT["14 ordered stanza and CRD-gated render actions:<br/>MonitoringStack, collector, traces, logs, usageLogs, korrel8r, perses"]
    ACT --> ISO{"Loki storage isolation gate"}
    ISO -->|"bucket overlap"| WITH["withhold both pipelines, StorageConflict, GC-shielded"]
    ISO -->|"disjoint"| CA{"Prometheus web TLS CA ready?"}
    CA -->|"not ready, requeue 15s"| ACT
    CA -->|"ready"| SSA["SSA desired set, deterministic apply order"]
    SSA --> GC["GC stale owned resources, component shielding"]
    GC --> ST["status: url, Loki endpoints, 18 feature conditions,<br/>release handshake gated on clean apply"]
    ST --> LOOP["continuous: watches plus bounded requeues,<br/>webhook 5-min canary probe"]
    LOOP --> ACT
```

### Dependencies

- **Per-stanza hard, all OLM-detected at runtime:** Cluster Observability Operator (`metrics.storage`; v1.5.x compatibility line; **also provides Perses — no separate operator**), OTel operator (metrics/traces/usageLogs), cert-manager (metrics — TargetAllocator mTLS), tempo-operator (`traces.storage`), loki-operator (`logs`/`usageLogs.storage`), Cluster Logging (`logs`). Optional, never required: NVIDIA GPU operator (DCGM verdict is Warning-severity, never degrades).
- **Sibling:** every module that ships dashboards/rules into the monitoring namespace (kserve llmisvc PersesDashboards, DSP PrometheusRule/ServiceMonitor + metrics-reader RBAC, dashboard PersesDashboards + Perses access policy) — they own their objects; this operator enforces only the scrape-label and anti-forgery conventions.
- **Platform:** DSCI `spec.monitoring` stanza is the whole configuration channel; `spec.namespace` must equal the chart's `MONITORING_NAMESPACE` (a hard gate); `otelOperatorNamespace` (OTel cert scoping) and `gatewayNamespace` (proxy NetworkPolicy source) chart values; unresolvable APIServer TLS profile **aborts reconcile before applying any workload**.

### Duty classification

Platform handler side is finite per DSCI (render chart → SSA → create CR → conditions). The odh-observability operator is **continuous**: watches the Monitoring CR and all subsystem CRs, runs the admission webhook, maintains alert rules. Subsystem operators (COO, Tempo, OTel, Loki, Perses) are continuous *dependents*.

---

## Module: aipipelines (Data Science Pipelines)

**Repo:** `opendatahub-io/data-science-pipelines-operator` @ `main@028ea04` (fresh clone). One binary, **two modes**: standalone (per-namespace `DataSciencePipelinesApplication`/DSPA reconciliation only, the historical mode) and **modular** (platform module controller active), gated by `DSPO_ENABLEAIPIPELINESMODULECONTROLLER` — which the platform sets via the overlay it renders (`modules/aipipelines/handler.go`).

### Operator identity

- **`DSPAReconciler`** — reconciles user/dashboard-created per-namespace `DataSciencePipelinesApplication` CRs (`datasciencepipelinesapplications.opendatahub.io`) into a full KFP v2 stack.
- **`AIPipelinesReconciler`** — the module-CR controller (singleton `default-aipipelines`); sole writer of module status.
- **`AIPipelinesArgoReconciler`** — manages cluster-shared Argo assets (ClusterRoles, `ds-pipeline-argo-binding`, shared configmap, `argo` SA/Role) owner-referenced to the module CR, with per-asset field-level drift repair; holds the module finalizer.
- No admission webhooks of its own, but it deploys a shared `ds-pipelines-webhook` operand (pipeline-version immutability) **ref-counted across all DSPAs** when any uses `pipelineStore: kubernetes`.

### Platform data consumed

- `APPLICATIONS_NAMESPACE` — handshake ConfigMap location, RHOAI ServiceMonitor selection, MLflow CR lookup namespace, egress-scoped NetworkPolicies.
- **`MONITORING_NAMESPACE` — a meaningful consumer:** when set, the module reconciles the RHOAI/COO monitoring stack — a `PrometheusRule`, a RHOAI `ServiceMonitor`, and a metrics-reader RoleBinding in the monitoring namespace (packaged defaults hardcode `redhat-ods-monitoring`).
- `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — **not read**; platform identity/version comes from the `odh-aipipelines-config` handshake ConfigMap (`platformVersion`), read on every DSPA reconcile and re-enqueueing all DSPAs on change; the version flows into managed-pipeline upload tags (`rhoai-version=<ver>`) and the module status.
- `RELATED_IMAGE_*` — resolved for ~12 operand images, **plus all operator-process env vars are forwarded verbatim** into the managed-pipelines init container (config-hash rolls pods on change).
- **`odh-trusted-ca-bundle` — watched**: any change rebuilds the concatenated `dsp-trusted-ca-<dspa>` bundle (platform CA + user CA + service CA + system) mounted by API server and workflow pods. Service-ca-owned Secrets are watched too (cert rotation re-reconciles).
- **Sibling `MLflow` CR** (`mlflow.opendatahub.io/v1`, name `mlflow`) — GET each reconcile (cache-bypassed, 45s TTL): `status.address.url` feeds the MLflow plugin config, RBAC, egress NetworkPolicies and NO_PROXY.
- **Legacy handoff:** deletes the DSC-owned in-tree `DataSciencePipelines` component CR (only if its owner is a DataScienceCluster) once the module is Ready, and on module deletion — the completed DSPA component→module handoff.
- OpenShift `APIServer` TLS profile — operand TLS args re-resolved; operator self-restarts on change.
- **No DatabaseService, no Auth/GatewayConfig consumption** (zero matches). UI direction is inverted: the operator creates the API server Route and an MLMD envoy URL "used by the dashboard"; the RHOAI pipelines UI is the dashboard's, not a deployed operand (no ds-pipeline-ui Deployment in v2).

### Installation logic performed

Per-DSPA manifestival render in strict order (Database → ObjectStorage → health checks → Common → conditional Webhook → managed-pipeline validation → APIServer → PersistenceAgent → ScheduledWorkflow → WorkflowController → MLMD), owner-injected and `dsp-version=v2` labeled. **Self-managed storage per DSPA:** default in-namespace MariaDB Deployment+PVC+generated secret, or external DB; default MinIO (no image default — must be spec-supplied, steering to external storage), or external S3 with IRSA/Workload Identity support. **The operator performs connectivity health checks itself** (raw SQL `SELECT 1`, S3 listing) gating operand deployment. Managed pipelines: an init container imports pipeline YAMLs from the OCI `odh-pipelines-components` image, with names validated by the operator against the live image manifest (registry allowlist, digest cache). Module-level: shared Argo assets, monitoring objects, legacy cleanup. **No schema-migration Jobs** — the KFP API server operand manages its own schema; DSPO rolls pods via config hashes. Argo CRDs are expected pre-installed; the reconciler maintains their `spec` fields only, never create/delete. Finalizers: DSPA cleanup (metrics scrape resources, shared webhook refcount) and module `argo-cleanup` (requeue until gone, CRDs retained).

### Install flow

```mermaid
flowchart TD
    DSPA["DSPA CR per namespace"] --> PRM["ExtractParams: images, trusted-CA concat,<br/>KFPBaseURL from own Route, MLflow plugin config"]
    PRM --> SEQ["manifestival render in strict order:<br/>Database -> ObjectStorage -> health checks -> Common<br/>-> Webhook conditional -> managed-pipeline validation<br/>-> APIServer -> PersistenceAgent -> ScheduledWorkflow<br/>-> WorkflowController -> MLMD"]
    SEQ --> HC{"DB + S3 reachable?<br/>raw SQL SELECT 1 + S3 list"}
    HC -->|"no, requeue 20s"| HC
    HC -->|"yes"| SSA["SSA apply, dsp-version=v2 labels"]
    SEQ --> DB["MariaDB Deployment + PVC + generated secret,<br/>or external DB"]
    SEQ --> S3["MinIO image must be spec-supplied,<br/>or external S3 with IRSA support"]
    SSA --> OPS["KFP v2 API server + 2 kube-rbac-proxy,<br/>persistence agent, scheduled workflow,<br/>per-DSPA Argo controller + argoexec, MLMD + envoy,<br/>shared webhook refcounted"]
    AIP["AIPipelines CR default-aipipelines"] --> ARG["shared Argo assets owner-refed to module CR,<br/>per-asset field drift repair,<br/>Argo CRDs pre-installed, spec fields only"]
    AIP --> MON["RHOAI PrometheusRule + ServiceMonitor<br/>+ metrics-reader RBAC into MONITORING_NAMESPACE"]
    AIP --> LEG["delete legacy DSC-owned DataSciencePipelines CR<br/>once module Ready"]
    OPS --> ST["per-DSPA conditions -> AIPipelines status -> platform"]
```

### Dependencies

- **Hard:** Argo `workflows.argoproj.io` CRDs (packaged with the operator, expected installed, spec-maintained only); a database (self-managed MariaDB or external) and object storage (spec-supplied MinIO or external S3) — both health-probed by the operator itself every reconcile.
- **Sibling:** the **`MLflow` CR** — GET each reconcile for `status.address.url` (plugin config, RBAC, egress NP, NO_PROXY); the legacy `DataSciencePipelines` component CR (deleted once on handoff).
- **Reverse:** creates the `kueue-manager-config` ConfigMap that the **kueue in-tree component** translates into the external operator's Kueue CR; the dashboard discovers DSPA CRs and proxies the API server Route.
- **Platform:** `odh-trusted-ca-bundle` watched (rebuild + roll); `odh-aipipelines-config` handshake; `MONITORING_NAMESPACE` for the RHOAI monitoring objects; `APIServer` TLS profile. Not consumed: platform-type env, Auth, GatewayConfig, DatabaseService.

### Operand inventory

KFP v2 API server (+2 kube-rbac-proxy sidecars), persistence agent, scheduled workflow, per-DSPA Argo workflow-controller (+argoexec), MLMD gRPC + envoy (OSSM proxyv2), MariaDB, MinIO (spec-supplied), shared webhook, managed-pipelines init, sample pipeline. Cubeflow Pipelines 2.16.0 release metadata.

### Duty classification

- **Continuous:** level-triggered drift repair over ~10 owned kinds; **periodic DB/S3 health probes** (default 20s requeue) gating readiness; platform-CA and service-CA rotation reaction; handshake-version reaction; MLflow-endpoint reaction; module-CR drift repair with fixed requeue on Ready; per-asset Argo field comparison; webhook ref-counting; managed-pipeline validation against live OCI images.
- **Finite:** per-CR install orchestration; credentials generation; CA synthesis; legacy component-CR deletion (once); ServiceMonitor UID adoption; module-state flips.
- **Delegated to operands (the pipeline runtime):** Argo workflow execution, metadata persistence, recurring scheduling, the pipeline API + schema lifecycle, artifact storage.

**Net:** the archetype of the proposal's "standalone module operator" class — a continuously reconciling workload operator layered on install-time orchestration, with a thin module-CR supervisor on top.

---

## Summary matrix

### Shipping inventory (embedded vs standalone answered)

16 out-of-tree module operators registered by the platform (`builtin/handlers.go`), 1 in-tree config-projection component (kueue, no operand), 1 completed component→module migration (modelregistry→aihub: the in-tree controller was deleted), 2 webhook-enforced retirements (trainingoperator, llamastackoperator) plus legacy kinds kept for conversion (modelmeshserving, codeflare, modelsasservice→aigateway submodule). **Nothing heavy is embedded in the platform operator anymore** — the only remaining embedded reconcilers are the platform services (auth, gateway, certconfigmapgenerator, setup) and the DSCI machinery.

| Module | Repo | Packaging | Singleton module CR | Instance/tenant CRs |
|---|---|---|---|---|
| kserve | kserve (`kserve-module/`) | kustomize | `Kserve` | InferenceService etc. (upstream) |
| aipipelines | data-science-pipelines-operator | kustomize | `AIPipelines` | `DataSciencePipelinesApplication` |
| dashboard | odh-dashboard (`dashboard-operator/`) | **helm chart** | `Dashboard` | — |
| workbenches | workbenches-operator | **helm chart** | `Workbenches` | `Notebooks` (kubeflow), Workspaces |
| modelregistry | model-registry-operator | kustomize | `AIHub` | `ModelRegistry`, `Catalog` |
| trainer | trainer-operator ⚠️ archived → `opendatahub-io/trainer` | kustomize | `Trainer` | `TrainJob` etc. (wrapped) |
| ray | ray-module-operator | kustomize | `Ray` | Ray CRs (wrapped kuberay) |
| sparkoperator | spark-operator (`spark-operator-module/`) | kustomize | `SparkOperator` | `SparkApplication` (wrapped) |
| trustyai | trustyai-service-operator (`trustyai-operator-module/`) | kustomize | `TrustyAI` | `TrustyAIService`, `LMEvalJob`, `EvalHub`, `NemoGuardrails` |
| mlflowoperator | mlflow-operator | kustomize | `MLflowOperator` | `MLflow` (singleton model) |
| feastoperator | feast-module-operator | **helm chart** | `FeastOperator` | `FeatureStore` (wrapped feast-operator) |
| databaseservice | opendatahub-db-operator | **helm chart** | `DatabaseService` | `DatabaseProvider`, `DatabaseClaim`, `SchemaClaim` |
| aigateway | ai-gateway-operator | kustomize | `AIGateway` | `LLMBatchGateway`, MaaS + `AIGuardrails`, grid CRs (deployed operators) |
| mcplifecycleoperator | mcp-lifecycle-module-operator | kustomize | `MCPLifecycleOperator` | `MCPServer`, `MCPGatewayBinding` (deployed operator) |
| ogx | ogx-k8s-operator (`ogx-module/`) | kustomize | `OGX` | `OGXServer` (deployed root operator) |
| monitoring | odh-observability | **helm chart** | `Monitoring` | subsystem CRs (COO/Tempo/OTel/Loki/Perses) |
| kueue (in-tree) | opendatahub-operator | config projection only | `Kueue` | external operator's `Kueue` CR |

### Platform data consumed per module

✓ consumed; — not read; `→spec` = arrives projected into the module CR spec rather than read as env/CR.

| Module | `APP_NS` env | `MON_NS` env | `PLATFORM_TYPE` env | GatewayConfig domain | Trusted CA | Auth CR | Sibling CRs read |
|---|---|---|---|---|---|---|---|
| kserve | ✓ (watched) | ✓ (tracing) | — (probes cluster) | — (baked in overlay) | ✓ mount + aggregation | — | Monitoring CR, OLM deps; AIHub via own CR spec; DSC read by odh-model-controller |
| aipipelines | ✓ | ✓ (RHOA monitoring) | — | — | ✓ watch + rebuild | — | **MLflow CR**, legacy component CR |
| dashboard | ✓ | — (**hardcoded**) | — (probes) | `→spec` | ✓ mount (operand) | ✓ **operand patches it** | DSC/DSCI/AIHub/DSPA/ModelRegistry + ~20 kinds **at runtime by the operand** |
| workbenches | ✓ | — (static NP list) | — (`→spec.platform`) | `→spec.gatewayDomain/ingresses` | (operand conventions) | — | — |
| modelregistry (aihub) | — (`→spec`) | — | — | `→spec` | ✓ mount | ✓ (catalog reads adminGroups) | — |
| databaseservice | — (viper, own ns) | — | ✓ (viper) | — | — | — | — |
| trainer | ✓ (cache scope only) | — | — | — | — | — | JobSetOperator CR; DSC read by odh-model-controller analog: none |
| ray | — (spec-projected) | — | — (build-time) | — | (operand via cert-manager) | — | — |
| sparkoperator | ✓ | — | ✓ (documented contract) | — | — (service-CA convention) | — | — |
| trustyai | ✓ | — | ⚠️ reads wrong name (`ODH_PLATFORM_TYPE`) | — | ✓ TAS probe, EvalHub merged bundle | — | **InferenceServices + ModelMesh patches**, Monitoring CR gate, DSC-derived config CM, Kueue workloads |
| mlflowoperator | ✓ | — | — | `→spec.gateway.domain` | ✓ existence watch + CA sidecar | ✓ (RBAC reconciler) | — (read BY feast-operator, DSP; EvalHub consumes the deployment, not the CR) |
| feastoperator | ✓ | — | ✓ (viper) | `→spec.oidc` | — | — | MLflow CR (by deployed feast-operator) |
| aigateway | ✓ (viper) | ✓ (→ maas flag) | ✓ (viper; XKS overlay switch) | — (baked `maas-default-gateway`) | — (operand-side TLS) | — | MaaS `Config/default`, grid CRDs |
| mcplifecycleoperator | **— (own namespace!)** | — | — (hardcoded OpenDataHub) | — (MCPGatewayExtension discovery) | — | — | — |
| ogx | ✓ (+RHAI_ alias) | — | ✓ (name-based overlay) | — (Praxis convention) | ✓ root operator auto-detects | — | — |
| monitoring | ✓ (operatorNS value) | ✓ (→ chart value) | — | — | — | — | — |
| kueue (in-tree) | ✓ (config search) | — | — | — | — | ✓ (adminGroups→binding) | external Kueue CR + operator condition |

### Duty classification summary

| Module | Genuinely continuous module-level duties | Finite (install/upgrade window) |
|---|---|---|
| kserve | preset self-heal (unowned CRs recreated), Node/DRA reaction, platform-version re-stamp, tracing reaction, OCSF drift, dependency conditions — plus a large continuous operand (odh-model-controller: CA aggregation, rotations, runtime integration) | CRD bootstrap, one-time legacy teardown, modelcache cutover, deletion path |
| aipipelines | 20s DB/S3 health probes, drift repair, CA/rotation/version/MLflow reaction, Argo asset drift, webhook refcount | per-DSPA stack install, legacy CR handoff, credential generation |
| dashboard | ecosystem gatekeeping (module demand, federation, namespaced RBAC), periodic requeues, operand polling watchers + user-token pass-throughs | legacy cleanups, redirect/portal migrations |
| workbenches | drift over 13 kinds, handshake requeues, **notebook admission webhooks** (connection + hardware injection) | namespace bootstrap, TLS bootstrap |
| modelregistry (aihub) | child supervision, catalog rollout, Auth reaction (15s requeues) | bundle apply, incompatible-selector upgrades, storage-version migration |
| databaseservice | **Internal-DB engine lifecycle** (StatefulSet/PVC/TLS, claim-adaptive NP, tamper-guarded secrets) — the clearest continuous duty | CRD install + controller hot-registration, teardown |
| trainer | drift, JobSet monitor, TLS watcher | finalizer strip migration, render/apply |
| ray | drift, TLS watcher | render/apply |
| sparkoperator | drift, 15s readiness polling | render/apply, Removed sweep |
| trustyai | **60s supervisor heartbeat; TAS 30s serving-integration patches onto sibling deployments** | in-tree adoption, default ConfigMaps |
| mlflowoperator | credential/CA rotation rollouts; workspace-RBAC reconciler (Auth-driven); **no polling, no runtime-event handling** | full stack install, DB migration orchestration (window-bound), teardown |
| feastoperator | none of its own (installer) | install + **cross-repo uninstall protocol** (bounded wait) |
| aigateway | submodule status mirror, **teardown handshake** (bounded), XKS overlay switch | vendored bundle installs, selector/PodMonitor migrations |
| mcplifecycleoperator | gateway discovery status; conversion-health + storage-migration loops are **window-bounded** | bundle install, posture flip |
| ogx | root supervision, 10s requeues until ready; root operator 5-min requeue + live HTTP probes | LlamaStack adoption, Praxis cutover job |
| monitoring | operator watches CR + subsystems, admission webhook, rules | chart render, CR create |
| kueue (in-tree) | config projection + queue reactions | none (nothing rendered) |

## Cross-cutting findings

1. **The env contract is real but inconsistently implemented.** The platform injects `APPLICATIONS_NAMESPACE`, `MONITORING_NAMESPACE`, `ODH_MODULE_OPERATOR_PLATFORM_TYPE` and `RELATED_IMAGE_*` as a documented contract — but only spark-operator (documented in its `docs/odh-integration-contract.md`), aigateway, ogx, databaseservice and feast consume the platform-type env; dashboard, workbenches, trustyai, mlflow, kserve, dsp, trainer probe the cluster or receive identity via the module CR spec instead; ray bakes it at image build time; trustyai reads the *wrong name* (`ODH_PLATFORM_TYPE`, the platform operator's own env); mcp reads nothing and hardcodes `OpenDataHub`. A platform-side inventory of injected-vs-consumed vars lands on exactly the integration-cleanup work the migration proposal calls re-homing.
2. **The platform-version handshake is universal.** All 16 modules read `odh-<module>-config`'s `platformVersion` and echo it into `status.releases[name=platform]`, usually gating the echo on full readiness. This is a de facto per-module upgrade gate — a distributed, evidence-producing readiness contract that any envelope migration must preserve or re-implement.
3. **Gateway coupling is projection- or convention-based, never CR-based** (with two exceptions). The platform injects `GatewayConfig.status.domain` into module CR specs (aihub, dashboard, mlflow, workbenches); kserve and aigateway bake gateway identity into shipped overlay values; ogx couples to "Praxis" by pod-label conventions; only MCP *discovers* Gateways (via MCPGatewayExtensions) and only the dashboard operand reads `GatewayConfig` (read-only RBAC). No module operator reconciles against the gateway service's CR — the gateway service could change its internals without touching module code, but **renaming the gateway or its namespace breaks baked values silently** (kserve: `openshift-ingress/openshift-ai-inference`; aigateway: `maas-default-gateway`; feast: OIDC issuer param).
4. **Trusted-CA distribution is the most-shared platform data.** `odh-trusted-ca-bundle` (certconfigmapgenerator) is consumed (mount/probe/aggregate/watch) by kserve+odh-model-controller (runtime aggregation into `odh-kserve-custom-ca-bundle`), aihub, mlflow (CA sidecar), DSP (watch→rebuild→roll), trustyai (probe + merged EvalHub bundle), dashboard operand (mount), workbenches operand (conventions), ogx root operator (auto-detect + per-instance managed bundle). On XKS the same role is filled by cert-manager issuers — the module code carries both paths. This is precisely the kind of duty the [migration proposal](operator-migration-options.md) describes: shared integration with no single owner, which must land in a named destination or be explicitly accepted as lost.
5. **Sibling-CR dependencies exist and form a hidden mesh.** DSP, the deployed feast-operator, and TrustyAI-EvalHub all consume the **MLflow CR status contract**; the dashboard operand consumes DSC v2 status, DSCI, AIHub, DSPA, ModelRegistry, Auth and ~20 more kinds at runtime; the platform mirrors `workbenchNamespace` into DSC status specifically for the dashboard; kserve receives AIHub's state inside its own CR spec. Retiring any "thin" module (MLflow is the proposal's example) breaks named consumers of its CR/status contract — the operator may be thin, its **status surface is not**.
6. **Component→module migration is not hypothetical — it has been executed, repeatedly, with a shared pattern.** modelregistry→aihub (in-tree controller deleted; conversion shim remains), kserve's `WithLegacyOwners(ModelController)`, trustyai's `adoptInTreeResources`, DSP's delete-legacy-CR-on-Ready handoff, aigateway's modelsasservice→aigateway selector migration, plus per-module legacy-selector/teardown code in trainer/spark/dashboard. The codebase contains a repeatable adoption idiom (SSA + legacy-owner adoption + label-guarded cleanup + release-stamp rollback protection) — direct precedent for the ownership-handoff and live-adoption work the migration proposal describes as the ownership and data boundary.
7. **DatabaseService is built but unwired — now with named gaps.** No module creates `DatabaseClaim`s (the demand side is doc-only); modelregistry self-manages or takes external Postgres, DSP self-manages MariaDB/MinIO, mlflow takes spec-provided backends. The deep-dive surfaced concrete wiring omissions on the platform side: `RELATED_IMAGE_POSTGRESQL_16_IMAGE` is never injected or pinned (disconnected installs fall back to a compiled registry image), the claim-secret ValidatingAdmissionPolicy enforcing the credential contract is **Warn-only**, there is no claim-creation RBAC bundle for module SAs, and the CCM has no database dependency concept — so even on xKS the External-provider path is entirely manual. The credential-secret contract itself (discrete keys, anti-drift stamp, crash-safe binding-before-mutation, tamper→rotation semantics) is complete and consistent — planned binding work, not a live dependency.
8. **Five of sixteen modules are already Helm-chart packaged** (dashboard, workbenches, feast, databaseservice, monitoring) — for them, Option A's envelope change is a renderer swap; the kustomize eleven carry the packaging work.
9. **Duty asymmetry is wide.** At one extreme, mlflow's operator does no polling and no runtime-event handling (its continuous duties are rotation rollouts + a namespace-RBAC controller); at the other, the db operator runs a full database-engine lifecycle and trustyai's TAS reconciles *sibling* deployments every 30s. The proposal's re-homing question — does this wrapper's duty have a home that keeps operating — has real signal to work with: the "wrapper adds no runtime responsibility" case does exist (mlflow, feast), and the "live integration shell" case does too (trustyai TAS, odh-model-controller, db operator).
10. **Two supervisor idioms coexist**: supervisor modules with periodic heartbeats (trustyai 60s, mlflow gate 10s, dashboard requeues, dsp 20s health probes) and supervisor modules that settle to event-only no-ops (mlflow steady state, mcp after handshake-settling). Any "who watches the operator while the installer is offline" answer must cover the heartbeat class — they are continuous by design.

## Replaceability verdict — what a Helm chart can and cannot absorb

A "module operator" is up to two operators: a **wrapper** (singleton-CR reconciler doing render→SSA→status for the platform) and the **domain controllers** it deploys (KubeRay, KFP Argo, feast-operator, notebook controllers, TAS, maas, the db engine reconciler…). A Helm chart can describe any module's *install artifact* — but the runtime duties split cleanly into four verdicts:

### A. Platform services — controller stays by nature (integration-with-no-fallback class)

`gateway`, `auth`, `certconfigmapgenerator` (trusted CA), `odh-observability` (monitoring), `setup` — plus the **databaseservice**, which behaves as one (a capability provider with a live engine). These are exactly the layer bound to **DSCInitialization** — they are what DSCI actually *does* at runtime: namespace plumbing, trusted-CA distribution, the gateway's auth filter, the RBAC projection on admin-group edits, the monitoring stanza, the shared database. Each carries the migration doc's loss category of shared integration with no single component to fall back on: a deleted EnvoyFilter is a platform-wide **auth bypass** repaired only by its reconciler; trusted-CA rotation must roll while the installer is offline; Auth group edits re-render five binding sets across three other controllers. The envelope move is the **odh-observability precedent**: the chart wraps the controller. In PR #9's vocabulary these are the **capabilities that must resolve to one provider with one lifecycle owner** — never customer-facing charts.

### B. Controller must stay — irreducible module-level duties

- **kserve** — preset self-heal of deliberately-unowned CRs, and the **live GPU topology reaction**: the Node watch with the `nodeAllocatableChangedPredicate` (`setup.go:381`, "a GPU device plugin registering nvidia.com/gpu"), DRA ResourceSlice re-render (`hardware_filter.go`), modelcache node labeling with stale-label correction (`modelcache.go:262`); plus odh-model-controller's runtime integration surface (rotations, EnvoyFilters, CA aggregation).
- **databaseservice** — engine lifecycle, credential rotation-on-tamper, claim-adaptive NetworkPolicy.
- **workbenches** — per-Notebook **admission webhooks with live user authority** (SSAR at request time).
- **trustyai** — TAS's 30s cross-component patching of sibling ModelMesh/serving deployments.
- **aipipelines** — user-CR-driven (DSPA) instance rendering unknown at install time, with operator-run DB/S3 health probes gating readiness.

### C. Wrapper droppable with named re-homing work

- **mlflow** — chart-deployable once its **status contract consumers** (DSP reads `status.address.url` each reconcile; feast-operator lists `MLflow` CRs — EvalHub reads no CR and consumes the deployment's endpoint, CA, and token-auth conventions), Auth-driven workspace RBAC, migration-orchestration windows, **rotation-triggered rollouts** (referenced Secret/ConfigMap/CA changes roll into workloads via resourceVersion pod annotations), and the **`odh-trusted-ca-bundle` existence watch** (mounted CA volume + merging init/sidecar) move to plan-time outputs, installer stages, or a named runtime owner — otherwise workloads keep stale credentials and trust configuration after a later change. The operator binary ships three reconcilers: the module wrapper, the `MLflow` domain controller (embedded-Helm deploy of the tracking server, writes the status contract), and the namespace-RBAC loop. Under the initiative goal the domain controller is legitimate — retaining it chart-installed, with the installer creating the `MLflow` CR plan-time, preserves the status contract untouched; the consumers move to plan-time outputs only if the domain controller is dropped too.
- **kueue** — settled as chart packaging: the component projects configuration onto the externally installed Kueue operator and deploys no images itself, so the projected config and default queues render from the installer's plan-time aggregation of the pipelines-computed input, and the Auth-derived admin binding moves to the auth service's projections. One continuous reaction stays unplaced: with `autoCreateQueues`, the component watches namespaces labeled `kueue.openshift.io/managed` and creates their LocalQueues, so a plan-time render cannot serve namespaces enrolled after installation. A continuous owner takes that reaction, or the enrollment workflow explicitly reruns the installer, or the changed queue-creation workflow is accepted and recorded; the auth-service binding does not cover it. The wrapper is transition-phase, not a permanent fixture: it is slated for removal once that condition is met, and the proposal deliberately invests no further in kueue-specific machinery beyond that handoff.
- **modelregistry** — wrapper is thin; per-instance ModelRegistry CRs stay with the child controller regardless.
- **dashboard** — installable, but module-federation demand, namespaced-RBAC consent enforcement, and its operand-as-runtime-identity-surface need real re-homing, not deletion.
- **trainer** — chart-deployable once the wrapper-owned **TLS-profile reaction** has a named home. The module injects the cluster TLS profile into the operand's controller config (a config-hash annotation rolls pods) and its watcher restarts the module on APIServer change; the wrapped Trainer controller is not shown applying later profile changes, so a direct chart install would leave the operand's TLS configuration frozen at install time. The reaction moves to the wrapped controller, a shared service, or a purpose-built controller — or the regression is explicitly accepted — before the wrapper goes.
- **ray** — chart-deployable under the same condition: the module reads the APIServer TLS profile and restarts on change, and the wrapped KubeRay controller is likewise not shown applying the profile. The reaction needs the same class of named destination before the wrapper goes.
- **mcp** — chart-deployable once the wrapper-owned **TLS-profile reaction** has a named home, like trainer and ray: the module projects the cluster TLS profile into the operand's `TLS_*` envs and restarts on change, and the vendored upstream controller is not shown applying later profile changes. Its remaining work — conversion-health gate and storage-version migration — is window-bounded and becomes installer stages or a bounded migration job.

### D. Wrapper droppable now — chart installs the domain controller directly

**sparkoperator, feast, ogx, aigateway** (chunk: spark renders a wrapped operator whose own controller provides the continuous duty; feast is a pure installer; ogx's wrapper is provisioning-plus-window-bounded loops, with CA detection owned by the wrapped root operator; aigateway's MaaS teardown handshake becomes a bounded migration job).

### What replaces the wrapper layer platform-side, whichever bucket a module lands in

- Render→SSA→GC → **installer plan/helm action** (already the platform's own pipeline, one level up).
- The 16 distributed `odh-<module>-config` version-handshake gates → **plan-level per-feature change closures**: execution-time coordination moves into plan-time evidence, while standing upgrade refusal between installer runs is lost unless explicitly reintroduced, as the [migration proposal](operator-migration-options.md) states.
- Env injection + `BuildModuleCR` spec projection → **values from release metadata**; sibling-state bridges (MLflow endpoint, AIHub state) become **plan-time resolutions** — or stay live where the owning domain controller is retained, as the MLflow entry in bucket C allows.
- Status bridges between modules that are *live-state-derived* (gateway `status.domain` from the Gateway listener; DSC status mirroring for the dashboard) keep needing the controller that owns the source — which is bucket A by definition.

This verdict attaches names to the evidence the [migration proposal](operator-migration-options.md) uses for per-component model selection: retained **while continuous or distribution-specific duties justify** (buckets A+B — the gateway, trust, auth, monitoring, db services and the five module controllers), removed or charted **only with the evidence above and a stated reason** (buckets C+D — four wrappers droppable now, seven with named work). These bucket letters are inventory evidence classes, not the proposal's Options A, B, and C. The names come from the analyzed platform source, not from a signed target release record; a candidate release decides per component, on this evidence, whether and how each bundle's realization ever changes.

## Answers to the embedded-versus-standalone question

- **What is embedded in the platform operator today:** the platform services (auth, gateway, certconfigmapgenerator, setup), the DSCI machinery (namespaces, hardware profiles, monitoring namespace), the module orchestration pipeline itself (render/SSA/GC/two-phase cleanup/env injection/CR projection/status aggregation), the kueue config-projection component, and DSC v2→v3 conversion shims for the migrated modelregistry. **No product workload reconcilers are embedded.**
- **What is available standalone:** all 16 module operators — none depend on running *inside* the platform operator process; they depend on the contract (env vars, per-module ConfigMap, module CR spec projection, trusted-CA ConfigMap, their own manifests being rendered by *someone*). The xKS path (standalone deployment, CRs created manually, `BuildModuleCR` not called, cert-manager instead of service-CA, CCM charts for dependencies) is the existing proof that the standalone posture works.
- **Extraction work the cutover must include:** none for workload reconcilers (already out-of-tree), but the PlatformContext/handshake/env-injection contract itself — today performed by the platform operator at DSC-reconcile time — has no other provider, which is exactly what the [migration proposal](operator-migration-options.md) requires the platform to supply under every option.
