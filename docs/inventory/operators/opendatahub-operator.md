---
kind: operator
name: opendatahub-operator
role: platform
---

# Open Data Hub platform operator

This analysis follows the [platform operator](opendatahub-operator.yaml)
at `main@1dd94383b` and the December 11 source review. It traces what must
continue working during a management change.
Use the [inventory](../README.md) for individual module and provider records.

The original source checkouts followed `/Users/lburgazz/work/dev/rhai/<repository>`.
This historical path explains the old clone references. Use the development repository basename
and the recorded `analyzedRef` for each checkout, including the two shared libraries and
`odh-gitops`. Several branches were kube-linter working copies. The shipped pins are separate.

## Platform contract

### Installation pipeline

The DSC controller coordinates each module through `internal/controller/modules/`.

1. `provisionModules` calls registered handlers in `builtin/handlers.go`. Each supplies a Helm chart (`ChartDir`) or Kustomize overlays from the repository config tree (`ManifestDir`). See the corresponding [operator record](README.md). `BuildModuleCR` creates a singleton module CR from the DSC component stanza.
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

### What runs inside the platform

The December 11 review found 16 out-of-tree module operators. Five used Helm and eleven
used Kustomize. Moving those five to a different renderer would still leave their controllers
running. The in-tree services and libraries are in the [platform record](opendatahub-operator.yaml).
The [retirement record](retired.yaml) covers the Model Registry
conversion, webhook-enforced retirements and legacy kinds.

DSCI additionally creates the applications namespace, monitoring namespace and its role bindings, and hardware profiles (`internal/controller/dscinitialization/`).

The Auth role projections come from `internal/controller/services/auth/auth_controller_actions.go`.
The monitoring module deploys Grafana/Perses dashboards and Prometheus rules through
odh-observability. Other modules publish dashboards into the same monitoring namespace.

- **What is embedded in the platform operator today:** the platform services (auth, gateway, certconfigmapgenerator, setup), the DSCI machinery (namespaces, hardware profiles, monitoring namespace), the module orchestration pipeline itself (render/SSA/GC/two-phase cleanup/env injection/CR projection/status aggregation), the kueue config-projection component, and DSC v2→v3 conversion shims for the migrated modelregistry. **No product workload reconcilers are embedded.**
- **What is available standalone:** all 16 module operators — none depend on running *inside* the platform operator process; they depend on the contract (env vars, per-module ConfigMap, module CR spec projection, trusted-CA ConfigMap, their own manifests being rendered by *someone*). The xKS path (standalone deployment, CRs created manually, `BuildModuleCR` not called, cert-manager instead of service-CA, CCM charts for dependencies) is the existing proof that the standalone posture works.
- **Extraction work the cutover must include:** none for workload reconcilers (already out-of-tree), but the PlatformContext/handshake/env-injection contract itself — today performed by the platform operator at DSC-reconcile time — has no other provider, which is exactly what the migration proposal requires the platform to supply under every option.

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

## Cluster-wide charts on XKS

**Repo:** `opendatahub-io/odh-gitops` @ `main@b25ec63` (fresh clone; `charts/dependencies/*`), rendered by the platform operator's **Cloud Controller Manager** — on xKS only, driven by provider `KubernetesEngine` CRs (`infrastructure.opendatahub.io`, created by the odh-gitops xKS install chart). Two-phase chart lifecycle states, SSA deploy with infrastructure part-of labels, per-dependency readiness conditions, finalizer-ordered operator-CR deletion (Istio CR first).

The manager runs from `cmd/cloudmanager` and uses `chartManaged`, `chartCleaning`
and `chartExcluded`. See the shipped chart details in [LWS](../dependencies/lws.yaml),
[Sail](../dependencies/sail-operator.yaml), [Gateway API](../dependencies/gateway-api.yaml)
and [RHCL](../dependencies/rhcl.yaml). The reviewed Kuadrant policy APIs were
targets for KServe, TrustyAI and MCP.

**Duty classification:** each chart is finite apply; each deployed operator is a continuous *dependent* (LWS scheduling, Istio mesh, Kuadrant policy enforcement). Gateway-API is finite CRD install with no controller. For the migration: these are already Helm charts consumed by an installer-side renderer — the closest existing analogue to the proposal's dependency-chart mechanism.

## Implications for migration

The December 11 review distinguished the singleton module wrapper from the domain
controllers it installs. Its categories A through D describe evidence for retaining or
moving duties. They are separate from the architecture proposal's options.

- **A. Platform services** need one lifecycle owner for each shared capability.
  The source map called these DSCI-bound responsibilities “gate-9” because they have no
  component-level fallback. The review proposed a single provider per capability, with
  charts packaging the controllers instead of exposing separate customer selections.
  Gateway, Auth, CA distribution, setup and monitoring fall here. Database Service
  also acts as a shared provider. Losing EnvoyFilter repair can bypass authentication.
  CA rotation must continue between installer runs. Group edits drive five sets of
  bindings across three other controllers. The observability chart shows how a chart
  can package a live controller.
- **B. Retain the controller** where the runtime responsibility cannot move into chart
  rendering. The review identified five cases, recorded as `controller-stays` alongside
  the monitoring service.
- **C. Transfer responsibilities first** for seven wrappers. The repository map counted
  Kueue as `chart-direct` while the analysis conditioned removal on an owner or workflow
  for new namespaces. See [Kueue](kueue-component-controller.md).
- **D. Direct chart installation** covered Spark, Feast, OGX and AI Gateway at that
  snapshot. Their domain controllers still own runtime work. The later
  [Feast review](feast-module-operator.md) found additional duties.

The migration proposal requires evidence
and a reason for each change. These observations alone cannot authorize release changes.

### Cross-cutting findings from the December 11 review

Two historical conclusions need qualification. The [MLflow assessment](mlflow-module-operator.md)
shows that EvalHub uses the deployment endpoint, CA and token conventions rather than reading
the CR. It also documents event watches. The [Feast assessment](feast-module-operator.md) found
a periodic requeue. The findings below retain the original interpretations for comparison.

1. **The env contract is real but inconsistently implemented.** The platform injects `APPLICATIONS_NAMESPACE`, `MONITORING_NAMESPACE`, `ODH_MODULE_OPERATOR_PLATFORM_TYPE` and `RELATED_IMAGE_*` as a documented contract — but only spark-operator (documented in its `docs/odh-integration-contract.md`), aigateway, ogx, databaseservice and feast consume the platform-type env; dashboard, workbenches, trustyai, mlflow, kserve, dsp, trainer probe the cluster or receive identity via the module CR spec instead; ray bakes it at image build time; trustyai reads the *wrong name* (`ODH_PLATFORM_TYPE`, the platform operator's own env); mcp reads nothing and hardcodes `OpenDataHub`. A platform-side inventory of injected-vs-consumed vars lands on exactly the integration-cleanup work the migration proposal calls re-homing.
2. **The platform-version handshake is universal.** All 16 modules read `odh-<module>-config`'s `platformVersion` and echo it into `status.releases[name=platform]`, usually gating the echo on full readiness. This is a de facto per-module upgrade gate — a distributed, evidence-producing readiness contract that any envelope migration must preserve or re-implement.
3. **Gateway coupling is projection- or convention-based, never CR-based** (with two exceptions). The platform injects `GatewayConfig.status.domain` into module CR specs (aihub, dashboard, mlflow, workbenches); kserve and aigateway bake gateway identity into shipped overlay values; ogx couples to "Praxis" by pod-label conventions; only MCP *discovers* Gateways (via MCPGatewayExtensions) and only the dashboard operand reads `GatewayConfig` (read-only RBAC). No module operator reconciles against the gateway service's CR — the gateway service could change its internals without touching module code, but **renaming the gateway or its namespace breaks baked values silently** (kserve: `openshift-ingress/openshift-ai-inference`; aigateway: `maas-default-gateway`; feast: OIDC issuer param).
4. **Trusted-CA distribution is the most-shared platform data.** `odh-trusted-ca-bundle` (certconfigmapgenerator) is consumed (mount/probe/aggregate/watch) by kserve+odh-model-controller (runtime aggregation into `odh-kserve-custom-ca-bundle`), aihub, mlflow (CA sidecar), DSP (watch→rebuild→roll), trustyai (probe + merged EvalHub bundle), dashboard operand (mount), workbenches operand (conventions), ogx root operator (auto-detect + per-instance managed bundle). On XKS the same role is filled by cert-manager issuers — the module code carries both paths. This is precisely the kind of duty the migration proposal describes: shared integration with no single owner, which must land in a named destination or be explicitly accepted as lost.
5. **Sibling-CR dependencies exist and form a hidden mesh.** DSP, the deployed feast-operator, and TrustyAI-EvalHub all consume the **MLflow CR status contract**; the dashboard operand consumes DSC v2 status, DSCI, AIHub, DSPA, ModelRegistry, Auth and ~20 more kinds at runtime; the platform mirrors `workbenchNamespace` into DSC status specifically for the dashboard; kserve receives AIHub's state inside its own CR spec. Retiring any "thin" module (MLflow is the proposal's example) breaks named consumers of its CR/status contract — the operator may be thin, its **status surface is not**.
6. **Component→module migration is not hypothetical — it has been executed, repeatedly, with a shared pattern.** modelregistry→aihub (in-tree controller deleted; conversion shim remains), kserve's `WithLegacyOwners(ModelController)`, trustyai's `adoptInTreeResources`, DSP's delete-legacy-CR-on-Ready handoff, aigateway's modelsasservice→aigateway selector migration, plus per-module legacy-selector/teardown code in trainer/spark/dashboard. The codebase contains a repeatable adoption idiom (SSA + legacy-owner adoption + label-guarded cleanup + release-stamp rollback protection) — direct precedent for the ownership-handoff and live-adoption work the migration proposal describes as the ownership and data boundary.
7. **DatabaseService is built but unwired — now with named gaps.** No module creates `DatabaseClaim`s (the demand side is doc-only); modelregistry self-manages or takes external Postgres, DSP self-manages MariaDB/MinIO, mlflow takes spec-provided backends. The deep-dive surfaced concrete wiring omissions on the platform side: `RELATED_IMAGE_POSTGRESQL_16_IMAGE` is never injected or pinned (disconnected installs fall back to a compiled registry image), the claim-secret ValidatingAdmissionPolicy enforcing the credential contract is **Warn-only**, there is no claim-creation RBAC bundle for module SAs, and the CCM has no database dependency concept — so even on xKS the External-provider path is entirely manual. The credential-secret contract itself (discrete keys, anti-drift stamp, crash-safe binding-before-mutation, tamper→rotation semantics) is complete and consistent — planned binding work, not a live dependency.
8. **Five of sixteen modules are already Helm-chart packaged** (dashboard, workbenches, feast, databaseservice, monitoring) — for them, Option A's envelope change is a renderer swap; the kustomize eleven carry the packaging work.
9. **Duty asymmetry is wide.** At one extreme, mlflow's operator does no polling and no runtime-event handling (its continuous duties are rotation rollouts + a namespace-RBAC controller); at the other, the db operator runs a full database-engine lifecycle and trustyai's TAS reconciles *sibling* deployments every 30s. The proposal's re-homing question — does this wrapper's duty have a home that keeps operating — has real signal to work with: the "wrapper adds no runtime responsibility" case does exist (mlflow, feast), and the "live integration shell" case does too (trustyai TAS, odh-model-controller, db operator).
10. **Two supervisor idioms coexist**: supervisor modules with periodic heartbeats (trustyai 60s, mlflow gate 10s, dashboard requeues, dsp 20s health probes) and supervisor modules that settle to event-only no-ops (mlflow steady state, mcp after handshake-settling). Any "who watches the operator while the installer is offline" answer must cover the heartbeat class — they are continuous by design.

### Suggested owners after handoff

- Render→SSA→GC → **installer plan/helm action** (already the platform's own pipeline, one level up).
- The 16 distributed `odh-<module>-config` version-handshake gates → **plan-level per-feature change closures**: execution-time coordination moves into plan-time evidence, while standing upgrade refusal between installer runs is lost unless explicitly reintroduced, as the migration proposal states.
- Env injection + `BuildModuleCR` spec projection → **values from release metadata**; sibling-state bridges (MLflow endpoint, AIHub state) become **plan-time resolutions** — or stay live where the owning domain controller is retained, as the MLflow entry in bucket C allows.
- Status bridges between modules that are *live-state-derived* (gateway `status.domain` from the Gateway listener; DSC status mirroring for the dashboard) keep needing the controller that owns the source — which is bucket A by definition.

The December 15–16 assessment also proposed the following destinations for projected values.
These are proposals pending validation against the affected operators.

| Value | Consumers | Target home |
| --- | --- | --- |
| Gateway domain (from GatewayConfig.status) | aihub, dashboard, mlflow, workbenches | Owning component writes well-known ConfigMap |
| OIDC issuer URL | feast, workbenches | Static ConfigMap in Git |
| Platform version | all modules (handshake) | CLI-resolved at install time |
| `odh-trusted-ca-bundle` | kserve, aihub, mlflow, DSP, trustyai, dashboard, workbenches | cert-manager trust-manager |
| Applications namespace | all modules | Static ConfigMap in Git |
| `RELATED_IMAGE_*` | all modules | CLI-resolved into chart values |
| `spec.components` demand snapshot | dashboard (ENABLED_APPS) | Dies with DSC; static config |
