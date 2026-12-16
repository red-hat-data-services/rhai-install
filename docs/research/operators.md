# RHAI operator assessments

> **These are assessments, not decisions.** The findings below are
> research input for the installer initiative. Nothing here has been
> approved, decided, or scheduled. Removing a CRD, replacing a
> controller, or consolidating a database requires separate product
> and engineering sign-off.

Source-based assessments of RHAI/ODH component operators, their CRDs,
and their disposal mechanisms. One report per logical component in
[operators/](operators/). Method: [rhai-operators-assessment](../../.agents/skills/rhai-operators-assessment/SKILL.md).

## The analysis framework

Each subcomponent is evaluated through four lenses, in order:

1. **Does the CRD earn its place?** — Does it express user intent
   (genuine abstraction) or just wrap configuration? Who creates
   instances? Does anything else read it? Does it provide lifecycle
   value beyond what Argo CD gives?

2. **Is the controller a Deployment wrapper?** — Does it only do
   `CR spec → render Deployments/Services/ConfigMaps → apply`? If so,
   Helm + Argo CD produces the same result with zero loss.

3. **What is the disposal?** — Argo CD (chart + Git), upstream stays,
   or genuinely complex stays.

4. **Can the database be consolidated?** — Does the component deploy
   its own PostgreSQL when a shared singleton could serve it?

## The gist: can each component become just a Helm chart?

| Component | Helm likelihood | What stays | Why |
| --- | --- | --- | --- |
| MLflow | **HIGH** (undetermined) | Nothing proposed | Operator earns nothing bespoke; chart + CLI + reloader proposed but unvalidated |
| Dashboard | **HIGH** | Nothing | Already Helm-packaged; backend is an application, not a controller |
| AI Pipelines | **HIGH** | Nothing | DSP operator is a template renderer; DSPAs are admin-created (static) |
| Model Registry | **HIGH** (undetermined) | Activation containment, TLS reaction | Catalog rendering is chart-able; containment and TLS duties have no established replacement |
| OGX | **MEDIUM** | Upstream controller (ogx-ai ★29) | Deployment wrapper from a small community; product decision on fork cost |
| MCP Lifecycle | **MEDIUM** (unconfirmed) | Possibly nothing | May be a template renderer; Argo CD replacement unconfirmed pending deeper analysis |
| Ray | **LOW** (wrapper: HIGH) | **kuberay** ★2.8k | Wrapper is Helm-able; upstream controller reconciles user RayClusters |
| Workbenches | **LOW** (wrapper: HIGH) | **notebook-controller** (Kubeflow) | Wrapper is Helm-able; upstream controller reconciles user Notebooks |
| Trainer | **LOW** (wrapper: HIGH) | **TrainJob controller** ★2.3k | Wrapper is Helm-able; upstream controller does runtime resolution |
| Spark | **LOW** (wrapper: HIGH) | **spark-operator** ★3.2k | Wrapper is Helm-able; upstream controller does submission lifecycle |
| Feast | **LOW** (wrapper: HIGH) | **feast-operator** ★7.4k + dc-controller | Wrapper is Helm-able; domain controllers reconcile user CRs |
| TrustyAI | **LOW** | **TAS** + **EvalHub** | TAS does 30s sibling reconciliation; EvalHub does kueue domain work |
| AI Gateway | **LOW** | **MaaS** + **Grid** + **gateway ctrl** | Three sub-controllers do domain work; only batch-gateway is Helm-able |
| KServe | **VERY LOW** | **Everything** | Upstream controller + odh-model-controller + node agents + wrapper with bespoke hardware presets |
| Database Service | **VERY LOW** | **Entire operator** | Stateful engine lifecycle, credential rotation, tenant firewall |
| Monitoring | **VERY LOW** | **Entire operator** | Accelerator collectors tied to live cluster GPU state |

**~5 components** can become pure Helm charts — 2 confirmed (Dashboard,
AI Pipelines), 3 pending unvalidated proposals (MLflow, Model Registry,
MCP Lifecycle). **~5 more** lose their
wrapper but keep the upstream controller (two Helm charts, no bespoke
wrapper). **~6 components** genuinely need controllers — they are the
platform's differentiation.

## De-operatorization examples

How each HIGH-likelihood component is deployed without its operator.
Both the `rhai` CLI (target UX) and `helm` (underlying mechanism) are
shown for every component.

### MLflow

**Before** (operator):

```yaml
apiVersion: mlflow.opendatahub.io/v1
kind: MLflow
metadata:
  name: mlflow
spec:
  backendStoreUri: postgresql://mlflow:5432/mlflow
  artifactsDestination: s3://mlflow-artifacts
```

**After** (CLI):

```sh
rhai install mlflow --namespace project-x
```

**After** (Helm):

```sh
helm install mlflow ./charts/mlflow \
  --namespace project-x \
  --set externalDatabase.uri=postgresql://shared-postgres:5432/mlflow_project_x \
  --set artifactsDestination=s3://mlflow-artifacts
```

The CLI resolves the `postgresql` singleton dependency, creates a
per-instance database (`mlflow_project_x`), runs schema migrations,
renders the chart, and registers the Argo CD Application. With plain
Helm, you manage the database and migrations yourself.

Status: proposal only. The MLflow report keeps replacement
**undetermined** pending the secret-rotation POC (Reloader vs the
operator's restart logic) and the singleton/namespace blockers recorded
there. The example above shows the proposed target, not an established
one.

---

### Dashboard

**Before** (operator):

```yaml
apiVersion: components.platform.opendatahub.io/v1alpha1
kind: Dashboard
metadata:
  name: default-dashboard
spec:
  gateway:
    domain: apps.example.com
```

**After** (CLI):

```sh
rhai install dashboard --namespace opendatahub
```

**After** (Helm):

```sh
helm install dashboard ./charts/dashboard \
  --namespace opendatahub \
  --set gateway.domain=apps.example.com \
  --set oidc.issuerUrl=https://idp.example.com
```

The CLI reads the gateway domain and OIDC issuer from the global
configuration (Git-managed ConfigMap). With plain Helm, you pass them
as values.

---

### AI Pipelines

**Before** (operator, 79 templates per DSPA):

```yaml
apiVersion: datasciencepipelinesapplications.opendatahub.io/v1
kind: DataSciencePipelinesApplication
metadata:
  name: sample
  namespace: project-x
spec:
  apiServer:
    applyDefaultRoute: true
  database:
    mariadb:
      deploy: true
```

**After** (CLI):

```sh
rhai install dsp --namespace project-x
```

**After** (Helm):

```sh
helm install dsp-x ./charts/dsp \
  --namespace project-x \
  --set externalDatabase.uri=postgresql://shared-postgres:5432/dspa_x \
  --set objectStorage.minio.enabled=true \
  --set mlflow.endpoint=https://mlflow.apps.example.com
```

The CLI resolves the `postgresql` singleton, creates the database,
configures the MLflow tracking plugin from global config, and renders
the chart. With plain Helm, you pass the database URI, storage
config, and MLflow endpoint as values.

---

### Model Registry

**Before** (Catalog controller):

```yaml
apiVersion: catalog.modelregistry.opendatahub.io/v1alpha1
kind: Catalog
metadata:
  name: my-registry
  namespace: project-x
spec:
  adminGroups:
    - data-scientists
```

**After** (CLI):

```sh
rhai install model-registry --namespace project-x
```

**After** (Helm):

```sh
helm install model-registry-x ./charts/model-registry \
  --namespace project-x \
  --set externalDatabase.uri=postgresql://shared-postgres:5432/model_registry_x \
  --set adminGroups={data-scientists} \
  --set tls.certManager.issuerName=platform-ca
```

The CLI resolves the `postgresql` singleton, creates the database,
provisions TLS via cert-manager, and renders the chart. With plain
Helm, you pass the database URI, admin groups, and TLS issuer as
values.

Status: proposal only. The Model Registry report keeps replacement
**undetermined**: failed-activation containment (the controller gates
the Deployment to zero replicas when image resolution or the init
validator fails) and APIServer TLS-profile reaction have no
established chart-side replacement. The example above shows the
proposed target, not an established one.

---

### What all four have in common

The operator was doing: `CR spec → parameters → render templates →
apply → check readiness`. The CLI does: `resolve dependencies →
provision database → run migrations → render chart → register Argo CD
Application`. Plain Helm does: `values → render → apply`. Argo CD
handles sync, health checking, and self-healing in both cases.

Beyond standard chart rendering, the CLI adds:

1. **Database provisioning** — creates the database in the shared
   PostgreSQL and wires the connection
2. **Schema migrations** — runs them at install time
3. **Credential rotation** — adds a Reloader annotation to the
   Deployment
4. **Global configuration** — reads gateway domain, OIDC issuer, and
   CA bundles from the shared ConfigMap and renders them into values

## Subcomponent findings

### CRDs that earn their place (12)

These express user intent, serve end users, integrate with the
ecosystem, and their controllers do real work:

| CRD | Why it earns its place | Controller does |
| --- | --- | --- |
| `InferenceService` | "Serve this model" hides predictor pods, routing, storage | Runtime selection, predictor construction, routing |
| `Notebook` | "Give me a notebook" hides pod spec, volumes, routes | Pod derivation + webhooks checking live authority |
| `FeatureStore` | "Give me a feature store" hides serving fleets, CronJobs | Feature-server fleet + materialization |
| `TrainJob` | "Run this training job" hides LeaderWorkerSet, runtimes | Runtime resolution, workload derivation |
| `RayCluster` | "Give me a Ray cluster" hides head/worker pods | Ray-specific management (upstream kuberay) |
| `SparkApplication` | "Run this Spark job" hides driver/executors | Spark submission lifecycle (upstream) |
| `DatabaseClaim` | "I need a database" hides engine, rotation, firewall | Stateful engine lifecycle |
| `tenants` (MaaS) | "Create a tenant" hides API keys, quotas, policies | API key provisioning, quota management |
| `EvalHub` | "Set up evaluation" hides kueue, MLflow, CA bundles | Kueue job submission, failure translation |
| `Monitoring` | Interface to GPU-state-reactive collectors | Accelerator collector management |
| `Kserve` wrapper | Interface to hardware-aware presets | Node/DRA watches, preset self-heal |
| `grid.praxis.fast` | "Configure multi-site routing" | Multi-site routing derivation |

### Deployment-wrapper CRDs (9)

Their controllers render standard resources from templates — exactly
what Helm does. Replaceable by `helm install` + Argo CD:

| CRD | What the controller renders | Helm equivalent |
| --- | --- | --- |
| `OGXServer` | Deployment + Service + CMs + CA bundles | Web app chart |
| `Catalog` | 10+ templates: model-registry + PostgreSQL + Route + RBAC | Chart with PostgreSQL subchart |
| `EvalHub` (CR part) | Deployment + ConfigMaps + SA + RB + NP | Web app chart |
| `LLMBatchGateway` | API server + processor + GC Deployments | **Literally renders Helm charts** |
| `DSPA` | 79 templates: 10-component KFP v2 stack | Multi-component chart |
| `DataConnectService` | REST + Flight Deployments + PostgreSQL | Chart with PostgreSQL |
| Module wrapper CRDs (6+) | Operand manifests | Helm values |

### CRDs that should not exist (9)

Pure configuration wrappers — admin-created, nothing reads them, no
abstraction value. Delete the CRD; use Helm values:

FeastOperator, Dashboard, Workbenches, Trainer, Ray, AIGateway,
MCPLifecycleOperator, TrustyAI module, MLflowOperator (module CRs
whose only purpose is carrying installer configuration).

## Database consolidation

Seven components carry database dependencies — some deploy their
own database engine (Model Registry, AI Pipelines), others require
an external database (DCH, MLflow) or have a configurable metadata
store (Feast). All are consolidation candidates for a shared
singleton PostgreSQL chart resolved by the CLI's dependency graph:

| Component | Current database | Consolidation |
| --- | --- | --- |
| Model Registry | Own PostgreSQL templates | Shared singleton chart |
| AI Pipelines | Own MariaDB templates | Shared singleton chart |
| DCH | Admin-provisioned external | Shared singleton or external |
| MLflow | User-provided external | Shared singleton or external |
| Dashboard | Creates DB Secrets + certs | Simplified by shared chart |
| AI Gateway batch | Own PostgreSQL | Shared singleton chart |
| Feast metadata | Configurable store | Shared singleton chart |

**The pattern**: feature bundles declare `requires: postgresql:
singleton` + `database: {name, migrations}`. The CLI's dependency
resolver deploys the shared chart on first need, provisions each
component's database within it, runs migrations, creates connection
Secrets, and renders component charts with `externalDatabase.uri`.
If the user provides an external database, the singleton is not
deployed for that component. **The user never installs PostgreSQL
explicitly — it's a dependency-graph implementation detail.**

## Global cluster configuration

When the platform operator retires, its value-projection duties move
to a split mechanism:

| Value type | Example | Mechanism |
| --- | --- | --- |
| Static | platform type, namespaces, feature flags | ConfigMap in Git → Argo CD |
| Dynamic (owned) | gateway domain, CA bundles | Owning component writes well-known ConfigMap |
| Secrets | OIDC clients, DB credentials | CLI-created or external-secrets |
| CLI-resolved | database URIs, endpoint URLs | Computed at install time → chart values |

## Upstream vs RHAI-only

The platform's core value comes from two sources, with very different
replacement strategies:

### Upstream community projects (the controllers stay)

These have active communities maintaining the domain controllers.
Replacing them means forking a community project — not a platform
decision:

| Component | Upstream repo | Community | RHAI relationship |
| --- | --- | --- | --- |
| KServe controller | kserve/kserve | ★6.3k | Fork with platform patches |
| Notebook controller | kubeflow (notebook-controller) | Kubeflow ecosystem | Fork/overlay |
| TrainJob controller | kubeflow/trainer | ★2.3k, 1.2k forks | Fork/overlay |
| kuberay (Ray) | kuberay (google/kuberay) | Active community | Fork/overlay |
| Spark operator | kubeflow/spark-operator | ★3.2k, 1.6k forks | Fork/overlay |
| Feast operator | feast-dev/feast | ★7.4k | Fork with infra/feast-operator subtree |
| MLflow server | mlflow/mlflow | ★29k | Fork with plugins (mlflow-integration) |
| KFP v2 (DSP operand) | kubeflow/pipelines | Kubeflow ecosystem | Wrapped by DSP operator |

**Implication**: the upstream controllers stay regardless of packaging.
The RHAI value-add is the module wrapper (chart-able), the platform
companion (odh-model-controller — RHAI-only, needs individual analysis),
and the deployment configuration (Helm values).

### RHAI-only components (freely replaceable)

These are built and maintained by the RHAI/ODH team with no meaningful
upstream community. They can be rewritten, replaced, or deleted without
coordinating with an external project:

| Component | Repo | Community | Classification |
| --- | --- | --- | --- |
| odh-model-controller | opendatahub-io | ★13 | **RHAI-only companion** — does real work (routes, metrics, KEDA); stays |
| rhai-db-operator | red-hat-data-services | (private-ish) | **RHAI-only** — stateful engine lifecycle; stays |
| Dashboard (backend+frontend) | opendatahub-io/odh-dashboard | ★63 | **RHAI-only application** — chart-able |
| AI Gateway (all 5 subcomponents) | opendatahub-io/ai-gateway-operator | ★14 | **RHAI-only** — MaaS/Grid/gateway controllers stay; batch is Helm-able |
| MCP Lifecycle | opendatahub-io/mcp-lifecycle | ★0 | **RHAI-only** — possibly a Deployment wrapper; Argo CD replacement unconfirmed pending deeper analysis |
| OGX | opendatahub-io/ogx-k8s-operator | ★9 (fork) | **RHAI-only** — Deployment wrapper; Argo CD-able |
| Monitoring | opendatahub-io/odh-observability | ★11 | **RHAI-only** — GPU-state-reactive; controller stays |
| All 16 module wrappers | various | — | **RHAI-only installers** — chart-able |

**Implication**: RHAI-only components have no community constraint.
If they're Deployment wrappers, replace them with Helm + Argo CD. If
they do genuine domain work (odh-model-controller, Database Service,
MaaS, Monitoring), they stay — but as platform-owned controllers, not
upstream forks.

### The mixed case: platform companions

Some RHAI-only controllers exist specifically to augment upstream
controllers with platform features:

- **odh-model-controller** adds OpenShift Routes, monitoring, KEDA,
  Model Registry sync, and MaaS AuthPolicies on top of upstream
  KServe InferenceServices. It's RHAI-only but tightly coupled to
  the upstream KServe API. It stays, but its lifecycle is tied to
  the KServe fork.
- **The AI Gateway's MaaS/Grid controllers** manage tenants and
  multi-site routing on top of the inference infrastructure. RHAI-only
  domain controllers that stay.
- **TrustyAI's TAS** does sibling-deployment reconciliation. RHAI-only,
  genuinely bespoke.

These are the platform's **differentiation** — they're why customers
choose RHAI over vanilla upstream. They should be maintained as
first-class platform components, not treated as removable wrappers.

## The architectural conclusion

The platform should have **~12 CRDs**, not ~30. The CRDs that earn
their place are the product's user-facing API — they express intent,
serve end users, and their controllers do real work. The rest are
indirection layers over what Helm + Argo CD already do.

**Fewer, better CRDs beat many thin wrappers.** Each CRD carries
ongoing maintenance cost (schema evolution, controller code, RBAC,
docs, tests). The platform's API surface should be curated, not
maximized.

The target architecture:

- **Chart + Argo CD** for everything static or Deployment-wrapper
- **CLI lifecycle stages** for migrations, database provisioning, teardown
- **Upstream controllers** via their own charts (the product)
- **RHAI-only companions** for platform differentiation
- **One shared PostgreSQL** resolved by the dependency graph

**No new infrastructure is built.** No generic CR-to-Helm companion.
If a config is static, it goes in Git (Argo CD). If it's dynamic, the
upstream controller or the RHAI-only companion already handles it.
If neither applies, redesign the config to be static.

The shared infrastructure (PostgreSQL, gateway configuration, CA
bundles) should be **singleton dependencies resolved by the CLI**,
not per-component deployments. One PostgreSQL instance serves all
components; the CLI provisions databases and schemas within it.
