---
title: Metadata schema specification for the RHAI Inference POC
status: draft
date: 2026-12-18
role: field-level contract specification for #57 and #46 (design record; no JSON Schema or validator is implemented here)
---

# Metadata schema specification

This document specifies the record kinds, fields, types, constraints and error semantics that #57 must implement and #46 must consume. It is a **design specification**: no production JSON Schema, no validator code, and no released Product/Payload exists here. Fields inherited from the repository's proposed release contract are marked **inherited**; fields introduced or narrowed by this design are marked **new** — both need the same downstream implementation, but the *new* ones must be ratified with the #46 contact during acceptance.

## Release metadata

Use the fixed defaults in the proposed *Product composition and release metadata* model for #57. The [worked product file](#worked-example-illustrative) applies the model to this POC. The four release kinds are `Payload`, `Product`, `FeatureBundle` and `Component`. Each document has `apiVersion`, `kind`, `metadata` and `spec`. The tables below use paths relative to `spec` unless they name the envelope explicitly.

### `Payload` and reference resolution

Verify the pinned snapshot’s signature, then enforce `Payload.spec.minCliVersion`. Select the exact `rhai-inference@0.1.0-poc` entry in `Payload.spec.products[]`. Reject withdrawn entries and require `linux/amd64` in `platforms`. Verify the product file and qualification attachment against the OCI manifest digests in `ref` and `qualification.ref`. Resolve each selected feature once per installation.

| Reference | Resolves to | File |
| --- | --- | --- |
| `Product.spec.features[]` | `FeatureBundle` by name and version | Product |
| `Product.spec.features[].components[]` | Required and bound optional `Component` releases | Product |
| `Product.spec.features[].runtime.defaults[]` | Default `Component` releases for the declared role | Product |

### Qualification scope

The publisher signs the rules and inventory for each supported scope. It must qualify every combination those rules allow. The installer checks the complete selection against one scope. It cannot combine scopes or infer eligibility from product pins alone.

1. Require `linux/amd64`, `accelerators: []`, `availability: general` and `freshInstall: true`. Match the observed distribution and deployer versions. Reject missing, ambiguous, pending or targeted-only scopes. The [OpenShift and Kind profiles](composition.yaml) supply qualification inputs. The attachment determines which profiles are available. Both targets must resolve to the same product digest.
2. Resolve the default runtime chart, enabled features and dependencies. Verify the selected Gateway, certificate and trust provider modes, prerequisites and recovery rules. Reject runtime offers and upgrade requests in this POC.
3. Apply publisher-controlled values and validate customer input against the signed schema and bounds. Reject unknown inputs and protected overrides. Record only Secret references. Hash the normalized effective configuration of each deployment.
4. Pin the payload, product and attachment digests, matched scope, observed versions, owners, configuration digests and selected executable inventory in the plan. Include charts, CRDs, install and model-start images and verification inputs. Every installation and verification input must be reachable by digest from the signed snapshot, including the harness and model content. Keep the fixture definition in the [validation contract](../contracts/validation.yaml).
5. Recheck the reviewed plan, pinned bytes and live preconditions before writes. Require a new review if they change. Commit the installation record with the effective configuration digests only after workload verification succeeds.

### `Product` (inherited shape; new fields marked)

| Field | Type | Constraint | Notes |
| --- | --- | --- | --- |
| `metadata.name` | string | `^[a-z0-9-]+$` | `rhai-inference` |
| `spec.version` | semver string | immutable per release | `0.1.0-poc` |
| `metadata.annotations` | string map | Display names for each target | **new** POC annotation keys |
| `features[]` | array of feature bindings | At least one entry, unique by feature name | |
| `features[].name`, `features[].version` | strings | Exact bundle identity | |
| `features[].selection` | enum | `required` or `optional` | Optional features start unselected in this POC. |
| `features[].components[]` | `{name, version}` | each required bundle component bound exactly once | |
| `features[].components[].name` for a conditional dependency | exact component binding | Pin the optional chart in the product. Include its deployment only when selected by the dependency rule. | |
| `features[].runtime` | `{role, defaults[]}` | Bind the bundle’s declared role to exact `{name, version}` Component references. | `inference-serving` binds `predictor` to `serving-runtimes` even with no optional offers. |
| `support` | `{level, scope}` | POC values only | `poc`, fresh-install CPU scope |

Reject duplicate feature names, duplicate component bindings within a feature, unknown selection values and role fields on a `Component`.

### `FeatureBundle` (inherited)

| Field | Type | Constraint |
| --- | --- | --- |
| `metadata.name`, `spec.version` | strings | Immutable bundle identity |
| `capability` | string | outcome statement |
| `components[]` | `{name, required}` | ≥1 required component |
| `dependencies[]` | `{capability, when, consumer, providers}` | Resolve the applicable provider and check it before the consumer. Each managed provider names a component bound by the product. |
| `runtimeRoles[]` | `{name, dependsOn[], external[]?}` | Zero or one role per bundle. `predictor` depends on `kserve`. |

Invalid: an empty `components` list; role fields on a Component record.

### `Component` (inherited; new fields marked)

| Field | Type | Constraint | Notes |
| --- | --- | --- | --- |
| `metadata.name`, `spec.version` | strings | Immutable component identity | |
| `source_pin` | `{repo, commit}` | full SHA for imported source or the packaging commit for a locally authored chart | A local chart may use a named source slot until packaging. |
| `chart.ref` | OCI reference | Pin the common chart by manifest digest | A source-only `chart.slot` stands in until packaging. |
| `chart.targets[]` | optional target overrides | Use a single exact hardware match when present. Reject an unavailable selected chart. | The CPU POC uses the common chart. |
| `images[]` | `{name, reference, phase}` | `phase ∈ {install, model-start}`; all references digest-pinned | **new** build input for reconciling late pulls with the qualified inventory |
| `component_tls` | object | Declare issuance, issuer binding, API injection and any application bundles | Each bundle names its authorized public sources, target namespaces and reload owner. |
| `mode` | object | for kserve: `deployment_mode: Standard` explicitly; inheriting a chart default is invalid | **new** |
| `excluded_subparts[]` | array | named exclusions with reasons (e.g. llmisvc, localmodel) | **new** |
| `maturity` | enum | `real` (default) or `mock` | **new**: mock components render only inert objects (ConfigMap-class), are excluded from every support claim, and released-mode validation rejects any mock that ships pods, RBAC, CRDs or gateway objects |

Invalid: a tag (non-digest) image reference; an image with unknown phase; `deployment_mode` absent for kserve; an exclusion without a reason.

## Supporting contracts

Provider and ownership records describe the evidence used for qualification. Keep them separate from the product and payload files.

### `ProviderContract` (new; derived from `../contracts/prerequisites.yaml`)

| Field | Type | Constraint |
| --- | --- | --- |
| `capability_id` | string | e.g. `cert-manager` |
| `activation` | condition | Required for conditional dependencies. Skip the dependency if false. |
| `status` | enum | `required, required-candidate, conditional, excluded, not-required` |
| `api_contract` | `{group, versions_required[], kinds[]}` | exact group/version list |
| `detection` | `{read_operations[], permission_needed, observed}` | read-only operations only; no secret reads |
| `readiness` | `{probe, deadline, unknown_semantics, phase?}` | unknown ≠ healthy; deadline required |
| `issuer_gate`, `after_consumer_deployment` | provider-specific checks | Resolve the issuer before requesting a Certificate. Verify consumer resources only after deployment. |
| `outcomes` | `{missing, incompatible, forbidden, unknown_owner}` | each with administrator remediation text |
| `provider_mode` | external default and any explicitly qualified managed alternative | For `gateway-api` the choice applies only to the Gateway instance. The implementation and GatewayClass stay external. |

Invalid: an outcome without remediation text; a detection operation that mutates; a readiness probe without a deadline.

### `OwnershipRecord` (new; derived from `../contracts/ownership.yaml`)

| Field | Type | Constraint |
| --- | --- | --- |
| `unit_id` | string | managed unit |
| `candidate` | `yes/conditional` | conditional requires a selection reason |
| `scope`, `release_boundary` | strings | explicit; cluster- vs namespace-scoped |
| `ownership` | the five post-exit areas | `crd_installation`, `crd_retention`, `certificate_rotation`, `credential_rotation`, `readiness`, `cleanup`, `recovery` — each non-empty |
| `contact` | `{technical, accountable, confirmation}` | `confirmation` non-empty before release | **accountable-unconfirmed fails released-mode validation** |

## Selection rules

### Serving runtime binding

When a bundle declares no role, as in the optional `maas` mock, the product must omit `runtime` for that feature. Otherwise the product must bind the declared role. A role can have several defaults with distinct component names. Reject a second role, a missing or mismatched binding, duplicate names, unresolved versions or a runtime default also listed under `components[]`.

For `inference-serving`, bind `predictor` to exactly `serving-runtimes@0.1.0-poc` and require KServe. Use the same `Component` lookup and deployment rules as for any other chart. The [chart](../design.md#serving-runtime-packaging) owns the Kubernetes resources and their labels and annotations. The product carries no list of individual runtime objects.

### Certificate provider selection

The following composition inputs apply to both direct Helm and GitOps. With the defaults, the customer supplies cert-manager and an issuer. KServe still requests its webhook certificate.

```yaml
certManager:
  enabled: false
trustManager:
  enabled: false
componentTLS:
  issuerRef:
    group: cert-manager.io
    kind: ClusterIssuer
    name: corporate-issuer
```

With a managed provider the release must also identify how to obtain a ready issuer. This example assumes a qualified stage that creates the named Issuer in the component namespace after cert-manager becomes ready.

```yaml
certManager:
  enabled: true
componentTLS:
  issuerRef:
    group: cert-manager.io
    kind: Issuer
    name: serving-issuer
```

Both provider flags are booleans defaulting to `false`. Each controls only its own chart. For each required capability, resolve the provider against the selected scope rules. Reject a provider managed by a different installation in either mode. When enabled, render the bound component once per cluster, compare it with the recorded deployment and apply changes through its own deployer. When disabled, verify the existing provider and omit its chart, CRDs, images and permissions from the deployment. Never adopt an existing customer deployment.

Require an explicit `componentTLS.issuerRef` or a profile default with the same fields. Reject plans with neither an existing issuer nor a declared stage that supplies it. Pass the resolved reference to KServe in both modes. Bind the issuer owner and any `stages/serving-issuer` digest in the plan. Keep CA keys and Secret values out of the plan.

The [provider contracts](../contracts/prerequisites.yaml) define the issuer and consumer checks. Apply those checks with the provider records below. A released product must resolve every advertised provider slot, including its image inventory. Omit unadvertised managed alternatives and their component bindings before publication.

Select trust-manager only when a consumer declares a nonempty `component_tls.application_bundles` list. Reject `trustManager.enabled: true` without such a consumer. The current webhook uses cainjector and needs no application bundle. Skip inactive trust-manager discovery and exclude unused provider artifacts from the selected inventory.

### Gateway selection

These examples show the **composition inputs** for direct Helm and GitOps. The resolver passes chart-specific values to each deployment. An administrator using Helm directly can supply the resolved endpoint values to KServe without installing the optional chart.

Use a customer Gateway, including one maintained by a separate GitOps repository, chart or overlay.

```yaml
gateway:
  enabled: false
endpoint:
  mode: httproute
  gatewayRef:
    namespace: networking
    name: corporate-gateway
```

To provision a dedicated Gateway, select the dependency and supply the class and listeners. This example assumes a customer TLS Secret in the Gateway namespace and a serving namespace labelled `inference-access: "true"`.

```yaml
gateway:
  enabled: true
  gatewayClassName: example-class
  listeners:
    - name: https
      protocol: HTTPS
      port: 443
      hostname: "*.inference.example.com"
      tls:
        mode: Terminate
        certificateRefs:
          - name: inference-tls
      allowedRoutes:
        namespaces:
          from: Selector
          selector:
            matchLabels:
              inference-access: "true"
endpoint:
  mode: httproute
```

| Mode | Selection rule | Resolved output |
| --- | --- | --- |
| `httproute`, disabled or omitted | Require a nonempty `endpoint.gatewayRef.namespace` and `.name`. Reject managed class or listener inputs. | Pass the reference to KServe. Omit the Gateway deployment. |
| `httproute`, enabled | Require a class and at least one valid listener. Reject a supplied reference and any conflicting existing owner. | Render one Gateway in the product namespace. Pass its exact namespace and name to KServe. |
| `none` or `ingress` | Reject enabled provisioning, class, listener or reference inputs. Check the selected mode is qualified for the target. | Omit both the Gateway deployment and the parent reference. |

`gateway.enabled` is a boolean and defaults to `false`. It selects a deployment in the composition. KServe receives only the resolved `endpoint` values and maps the parent to `kserveIngressGateway` as `namespace/name`. The two charts can render independently without a cluster lookup. Each selected deployment has its own stable Helm release or GitOps application identity.

Bind the endpoint mode, provisioning choice, resolved parent, owner, controlled values and selected artifacts into the plan. Check the complete selection against the signed scope rules. An unavailable external Gateway blocks planning. Never infer consent to provision one. For a change to an existing installation follow the [replacement order](../design.md#gateway-ownership-and-replacement) before allowing deletion or pruning.

## Cross-record rules

1. Resolve each `{name, version}` in the indicated file by `kind`, `metadata.name` and `spec.version`. Reject missing or duplicate records in that file and conflicting definitions of the same key across files.
2. Match exactly one target profile under the [qualification scope](#qualification-scope). Absent APIs for excluded or inactive capabilities never block on their own.
3. Reconcile all selected `install` and `model-start` digests against the qualification attachment, including images pulled by KServe when the model starts. #59 checks the rendered workloads and actual pulls against that inventory.
4. **Slot discipline**: released-mode validation fails on any unresolved `chart`/artifact slot; design-time (source-mode) validation permits slots with producers.
5. #57 validates both target renders, dependency cycles, ownership conflicts, executable inventory, signed references and effective permissions. Agree on media types and canonical hashes for the matched rules and effective values with #45–#48. Reject any missing signed reference even if the bytes are cached locally.
6. **Approval binding**: acceptance records bind the review-set digest (method in `approval-records.yaml`); any post-acceptance change to a reviewed file invalidates the affected acceptance.

## Error semantics (for #46 planning)

Every rejection names the record kind, field, and remediation — inherited reason-code style, e.g. `MISSING_REQUIRED_PROVIDER` (selected capability absent), `INCOMPATIBLE_PROVIDER` (version/scope mismatch), `UNKNOWN_PROVIDER_OWNER`, `AMBIGUOUS_TARGET_MATCH`, `UNRESOLVED_ARTIFACT_SLOT`, `UNCONFIRMED_ACCOUNTABLE_OWNER`. Blocking outcomes stop before any write; applicable-optional absence never blocks.

## Naming conventions

| Kind | Convention | Examples |
| --- | --- | --- |
| `metadata.name` (product/bundle/component) | lowercase kebab-case, stable, no version suffix, descriptive of what the record is or ships | `rhai-inference`, `inference-serving`, `kserve`, `serving-runtimes`, `maas-mock` |
| Runtime roles | Bundle declaration and product binding | `predictor` |
| Chart slots | named for the artifact kind, not the component; a generic chart may serve several components via values | `charts/kserve`, `charts/serving-runtimes`, `charts/maas-mock` |
| Capability ids (prerequisites) | the API/concept name | `cert-manager`, `trust-manager`, `gateway-api`, `serving-compute`, `model-storage`, `olm-providers` |
| Managed unit ids (ownership) | the Kubernetes objects owned | `serving-crds`, `serving-controllers`, `serving-runtimes`, `gateway-wiring` |
| Deployment profile ids | `<distribution>-<version>` | `openshift-4-22`, `kubernetes-kind` |
| `endpoint.mode` values | lowercase, stable enum | `httproute`, `ingress`, `none` |
| Validation workload | separate contract file; NEVER a field on a product record | `contracts/validation.yaml` |

## Worked example (illustrative)

The YAML stream below is the source fixture for the product file. It uses [the selected composition](composition.yaml) and [verified source identities](../evidence/sources.yaml). The API version is illustrative. #57 must reject unresolved slots in released mode. The signed payload and qualification references require actual published digests.

```yaml
apiVersion: ai.redhat.com/v1alpha1
kind: Product
metadata:
  name: rhai-inference
  annotations:
    ai.redhat.com/display-name-openshift: RHAI Inference for OpenShift
    ai.redhat.com/display-name-kubernetes: RHAI Inference for Kubernetes
spec:
  version: 0.1.0-poc
  support:
    level: poc
    scope: fresh-install CPU; no additional runtime offers, upgrades or other distributions
  features:
    - name: inference-serving
      version: 1.0.0
      selection: required
      components:
        - {name: kserve, version: 0.1.0-poc}
        - {name: inference-gateway, version: 0.1.0-poc}
        - {name: cert-manager, version: 0.1.0-poc}
        - {name: trust-manager, version: 0.1.0-poc}
      runtime:
        role: predictor
        defaults:
          - {name: serving-runtimes, version: 0.1.0-poc}
    - name: maas
      version: 0.1.0-poc
      selection: optional
      components:
        - {name: maas-mock, version: 0.1.0-poc}
---
apiVersion: ai.redhat.com/v1alpha1
kind: FeatureBundle
metadata:
  name: inference-serving
spec:
  version: 1.0.0
  capability: deploy and invoke a CPU predictive model through the qualified endpoint
  components:
    - {name: kserve, required: true}
    - {name: inference-gateway, required: false}
    - {name: cert-manager, required: false}
    - {name: trust-manager, required: false}
  runtimeRoles:
    - name: predictor
      dependsOn: [kserve]
  dependencies:
    - capability: cert-manager
      when: always
      consumer: kserve
      providers:
        external: {default: true, when: certManager.enabled == false}
        managed: {when: certManager.enabled == true, component: cert-manager}
    - capability: trust-manager
      when: component declares application CA bundles
      consumer: kserve
      providers:
        external: {default: true, when: trustManager.enabled == false}
        managed: {when: trustManager.enabled == true, component: trust-manager}
    - capability: gateway-api
      when: endpoint.mode == httproute
      consumer: kserve
      providers:
        external: {default: true, when: gateway.enabled == false, reference: endpoint.gatewayRef}
        managed: {when: gateway.enabled == true, component: inference-gateway}
---
apiVersion: ai.redhat.com/v1alpha1
kind: FeatureBundle
metadata:
  name: maas
spec:
  version: 0.1.0-poc
  capability: demonstrate optional-capability selection with an inert mock
  components:
    - {name: maas-mock, required: true}
  note: >-
    Occupies the MaaS slot to exercise the optional path; NOT MaaS-functional
    (no RHCL, gateway auth, tenant APIs or aigateway module). Replacing the
    mock with a real capability is a future bundle proposal.
---
# The serving control plane: controllers, webhooks and config. Explicit
# Standard mode; the chart's Knative default is never inherited.
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: kserve
spec:
  version: 0.1.0-poc
  source_pin: {repo: red-hat-data-services/kserve, commit: f4d172447ecc578535743eab64bb582ff0fae6de}
  chart:
    slot: charts/kserve
    status: unresolved-slot
    note: maintained chart or documented vendored import; produced by the #56 packaging child
  images:
    - name: kserve-controller
      reference: registry.redhat.io/rhoai/odh-kserve-controller-rhel9@sha256:29523ead7eeaee56542fedca01a28804883d41259ece5aff875bc36e4c6fa109
      phase: install
    - name: kube-rbac-proxy
      reference: registry.redhat.io/rhoai/odh-kube-rbac-proxy-rhel9@sha256:13d34c022abff12e0026f2714fde190edbea762081b4e3e9d8a8be1a4304d900
      phase: install
    - name: storage-initializer
      reference: registry.redhat.io/rhoai/odh-kserve-storage-initializer-rhel9@sha256:6439e5472112449c16c75f655df5b053ea8fe5752421623352f12a9eed5cd0ef
      phase: model-start
    - name: kserve-agent
      reference: registry.redhat.io/rhoai/odh-kserve-agent-rhel9@sha256:56ccea8548d384f788657d4e97b6ea2ebfab427eace3e96bcca49b97c4ca7b32
      phase: model-start
  component_tls:
    issuance: cert-manager
    issuer: componentTLS.issuerRef
    api_ca_injection: cainjector
    application_bundles: []
  mode:
    api: serving.kserve.io/v1beta1 InferenceService
    deployment_mode: Standard
    endpoint_mode: httproute
    endpoint_mode_enum: [httproute, ingress, none]
    service_cluster_ip_none: false
    note: >-
      endpoint_mode maps onto enableGatewayApi/disableIngressCreation; values
      are explicit, never inherited. Mode none reproduces the shipped
      bring-your-own-routing behavior.
  excluded_subparts:
    - {name: llmisvc, reason: LLMInferenceService preset machinery unused by the fixture}
    - {name: localmodel, reason: model caching out of POC scope}
    - {name: kernelcache, reason: accelerator kernel caching out of CPU scope}
    - {name: odh-model-controller, reason: endpoint provided by endpoint_mode wiring, not per-ISVC Routes}
---
# The component versions identify POC packaging, not upstream provider versions.
# Packaging resolves each advertised slot and inventories all install images.
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: cert-manager
spec:
  version: 0.1.0-poc
  source_pin: {slot: providers/cert-manager source commit}
  chart: {slot: providers/cert-manager, status: unresolved-slot}
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: trust-manager
spec:
  version: 0.1.0-poc
  source_pin: {slot: providers/trust-manager source commit}
  chart: {slot: providers/trust-manager, status: unresolved-slot}
---
# This component is deployed only when Gateway provisioning is enabled.
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: inference-gateway
spec:
  version: 0.1.0-poc
  source_pin: {slot: charts/inference-gateway packaging commit}
  chart: {slot: charts/inference-gateway, status: unresolved-slot}
  images: []
---
# One component packages the full set. This example shows the amd64 CPU inventory.
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: serving-runtimes
spec:
  version: 0.1.0-poc
  source_pin: {repo: red-hat-data-services/kserve, commit: f4d172447ecc578535743eab64bb582ff0fae6de}
  chart:
    slot: charts/serving-runtimes
    status: unresolved-slot
  images:
    - name: vllm-cpu
      reference: registry.redhat.io/rhaii/vllm-cpu-rhel9@sha256:599229f81c2b56aa23c6cff4f5e1e0fbf865f5343fa608ab6ba4ea672041e979
      phase: model-start
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: maas-mock
spec:
  version: 0.1.0-poc
  maturity: mock
  source_pin: {slot: charts/maas-mock packaging commit}
  chart:
    slot: charts/maas-mock
    status: unresolved-slot
    note: renders ONE inert ConfigMap (capability metadata); no pods, RBAC, CRDs or gateway objects
  images: []
```

### Supporting contract examples

Use this separate stream to exercise the provider and ownership checks.

```yaml
apiVersion: ai.redhat.com/v1alpha1
kind: ProviderContract
metadata:
  name: cert-manager
spec:
  capability_id: cert-manager
  status: required
  activation: always
  api_contract:
    group: cert-manager.io
    versions_required: [v1]
    kinds: [Certificate, Issuer, ClusterIssuer]
  provider_mode:
    default: external
    external: reuse the existing qualified provider under its current owner
    managed: select the shared cert-manager chart only with certManager.enabled
  detection:
    read_operations:
      - discover APIs and read CRD versions, provider ownership and conflicting releases
      - inspect controller, webhook and cainjector availability
      - get the referenced issuer and its Ready condition when supplied externally
    permission_needed: discovery and read access to these resources, no Secret contents
    observed: >-
      Check the provider version, owner, API compatibility and issuer binding.
      Missing resources are expected only for explicitly planned creation.
  readiness:
    phase: external before writes, managed after provider deployment
    probe: API served, controller and cainjector available, webhook endpoints ready
    deadline: 180s
    unknown_semantics: block on stale, missing or negative readiness signals
  outcomes:
    missing: supply the external provider or explicitly select qualified provisioning, and resolve any missing issuer binding
    incompatible: choose a qualified version and issuer or ask the owner to repair the deployment
    forbidden: report the denied operation and request the missing access
    unknown_owner: identify the owner and resolve collisions before planning
---
apiVersion: ai.redhat.com/v1alpha1
kind: ProviderContract
metadata:
  name: trust-manager
spec:
  capability_id: trust-manager
  status: conditional
  activation: component declares application CA bundles
  api_contract:
    group: trust.cert-manager.io
    versions_required: [v1alpha1]
    kinds: [Bundle]
  provider_mode:
    default: external
    external: reuse a qualified trust-manager under its current owner
    managed: select the shared trust-manager chart only with trustManager.enabled
  detection:
    read_operations:
      - discover Bundle API and inspect CRD, deployment and owner
      - inspect declared public CA source ConfigMaps and target namespace selectors
    permission_needed: read access to the named resources and provider metadata
    observed: verify the qualified API, source authorization, target scope and owner
  readiness:
    phase: external before writes, managed after provider deployment
    probe: Bundle API served and trust-manager available
    deadline: 180s
    unknown_semantics: block until provider availability and trust inputs are known
  outcomes:
    missing: supply the required provider and sources or select qualified provisioning for the provider
    incompatible: correct the API version, authorized source or namespace selector
    forbidden: report the denied read and request the missing access
    unknown_owner: resolve provider or trust source ownership before proceeding
---
apiVersion: ai.redhat.com/v1alpha1
kind: ProviderContract
metadata:
  name: gateway-api
spec:
  capability_id: gateway-api
  status: conditional
  activation: endpoint.mode == httproute
  api_contract:
    group: gateway.networking.k8s.io
    versions_required: [v1]
    kinds: [GatewayClass, Gateway, HTTPRoute]
  provider_mode:
    default: external
    implementation: customer-owned in both modes
    external: resolve endpoint.gatewayRef
    managed: deploy inference-gateway on the supplied class
  detection:
    read_operations: [discover APIs, get Gateway, get GatewayClass, get relevant namespace labels]
    permission_needed: discovery and get on named resources
    observed: class acceptance, listener compatibility and ownership or free managed identity
  readiness:
    probe: current Accepted and Programmed conditions, address and compatible listener with resolved references
    phase: external before writes, managed after deployment
    deadline: 240s
    unknown_semantics: block on missing or stale conditions
  outcomes:
    missing: supply the class and external Gateway or inspect the selected managed deployment
    incompatible: correct listener, TLS or allowedRoutes
    forbidden: obtain the missing read permission
    unknown_owner: identify the owner or choose a separate identity
---
apiVersion: ai.redhat.com/v1alpha1
kind: OwnershipRecord
metadata:
  name: serving-crds
spec:
  unit_id: serving-crds
  candidate: true
  scope: cluster-scoped, singleton set
  release_boundary: explicit CRD lifecycle artifact installed as a named finite stage (never ordinary chart templates)
  ownership:
    crd_installation: installer-stage with recorded SSA field manager
    crd_retention: retained on uninstall by default; explicit removal is a documented command gated on no remaining user CRs
    certificate_rotation: n/a for CRDs themselves
    credential_rotation: none
    readiness: CRD Established before KServe, webhook TLS verified after KServe and before deploying the runtime chart
    cleanup: ordered uninstall stages; two-phase semantics (operand CR before controller; workloads before service-account/RBAC)
    recovery: no installer-mediated recovery; a deleted CRD is an administrator event
  contact:
    technical: Luca Burgazzoli (design)
    accountable: pending task-005 ratification
    confirmation: pending
```
