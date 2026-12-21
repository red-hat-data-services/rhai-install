# RHAI operator assessments

> **These are assessments, not decisions.** The findings below are
> research input for the installer initiative. Nothing here has been
> approved, decided, or scheduled. Removing a CRD, replacing a
> controller, or consolidating a database requires separate product
> and engineering sign-off.

Source-based assessments of RHAI/ODH component operators, their CRDs,
and their disposal mechanisms. One report per logical component in
[operators/](operators/). For factual lookups start with the [inventory](../inventory/README.md). Method: [rhai-operators-assessment](../../.agents/skills/rhai-operators-assessment/SKILL.md).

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
| Dashboard | **HIGH** with lifecycle automation | Module visibility and namespace RBAC | The chart packages the operator. Static values lose live module gating. |
| AI Pipelines | **HIGH** with lifecycle automation | Per-project installs, health checks and certificate rotation | Users can create DSPAs after installation, including through the dashboard. |
| Model Registry | **HIGH** (undetermined) | Activation containment, TLS reaction | Catalog rendering is chart-able; containment and TLS duties have no established replacement |
| OGX | **MEDIUM** | Upstream controller (ogx-ai ★29) | Deployment wrapper from a small community; product decision on fork cost |
| MCP Lifecycle | **MEDIUM** (unconfirmed) | Possibly nothing | May be a template renderer; Argo CD replacement unconfirmed pending deeper analysis |
| Ray | **LOW** (wrapper: HIGH) | **kuberay** ★2.8k | Wrapper is Helm-able; upstream controller reconciles user RayClusters |
| Workbenches | **LOW** (wrapper: HIGH) | **notebook-controller** (Kubeflow) | Wrapper is Helm-able; upstream controller reconciles user Notebooks |
| Trainer | **LOW** (wrapper: HIGH) | **TrainJob controller** ★2.3k | Wrapper is Helm-able; upstream controller does runtime resolution |
| Spark | **LOW** (wrapper: HIGH) | **spark-operator** ★3.2k | Wrapper is Helm-able; upstream controller does submission lifecycle |
| Feast | **LOW** (wrapper: HIGH) | **feast-operator** ★7.4k + dc-controller | Wrapper is Helm-able; domain controllers reconcile user CRs |
| TrustyAI | **LOW** | **TAS** + **EvalHub** | The December 11 review reports TAS patching sibling deployments every 30s. EvalHub integrates with Kueue. |
| AI Gateway | **LOW** | **MaaS** + **Grid** + **gateway ctrl** | Three sub-controllers do domain work; only batch-gateway is Helm-able |
| KServe | **VERY LOW** | **Everything** | Upstream controller + odh-model-controller + node agents + wrapper with bespoke hardware presets |
| Database Service | **VERY LOW** | **Entire operator** | Stateful engine lifecycle, credential rotation, tenant firewall |
| Monitoring | **VERY LOW** | **Entire operator** | Accelerator collectors tied to live cluster GPU state |

The December 16 assessment confirmed **no chart-only replacements**.
Of the 16 components, **11 retain a component controller**, **2 need a chart plus
lifecycle automation** (Dashboard and AI Pipelines) and **3 remain undetermined**
(MLflow rotation, Model Registry activation containment and TLS reaction, and MCP
Lifecycle reconciliation internals).

The 11 include Ray, Workbenches, Trainer, Spark and Feast. A chart could replace
each module wrapper while the domain controllers continue to reconcile user requests.

## De-operatorization examples

These proposals show the target `rhai` CLI and underlying Helm commands.
The commands illustrate installation only.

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
as values. The [Dashboard assessment](operators/dashboard.md) leaves
two tasks open. Automation must account for module demand in `ENABLED_APPS`
and obtain consent for namespace RBAC. The backend still reads cluster APIs.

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

The [AI Pipelines proposal](operators/aipipelines.md) would replace
user-created DSPAs with one Argo CD Application per project. This change
to the user workflow remains open. Automation must still
handle database and object-store health checks and certificate rotation.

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

Helm and Argo CD could take over the rendering and deployment of these
resources. The component assessments cover the remaining lifecycle duties.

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

Check each [component record](../inventory/components/README.md) for its database use.
The original proposal would share PostgreSQL across Model Registry, AI Pipelines,
AI Gateway batch and Feast metadata. It allowed external databases for Data Connect Hub
and MLflow and aimed to simplify dashboard Secret and certificate management.
Where supported, preserve the option of an external service. Before sharing a PostgreSQL
instance, validate engine compatibility, tenant isolation, migrations and rollback.
In particular, moving a MariaDB workload requires a tested migration path.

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

Consult the [component records](../inventory/components/README.md) for upstream projects
and the linked assessments for divergence costs. Replacing a community controller creates
an ongoing maintenance burden. A platform-owned wrapper is a candidate for Helm when it
only renders resources. Domain reconciliation still needs a runtime owner.

The earlier proposal considered all 16 platform wrappers candidates for charts.
The individual assessments test that assumption against runtime responsibilities.
The community controller, platform wrapper and platform-specific operand can come
from different repositories, even when they share a release.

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
- **TrustyAI's TAS** patches sibling deployments. The
  [TrustyAI survey](operators/trustyai.md) tentatively classifies this as bespoke.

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
