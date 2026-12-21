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

2. **What can Helm render?** Identify static objects and the owner of any
   later changes, including user-created resources and certificate rotation.

3. **Who takes over each duty?** Distinguish finite installation steps
   from ongoing reconciliation. Verify that each trigger still has an owner.

4. **Can consumers share a database?** Check engine compatibility, isolation,
   ownership and recovery for the specific consumers.

## The gist: can each component become just a Helm chart?

Each row summarizes the linked report's replacement finding and confidence
for the whole component. Rendering a wrapper with Helm can still leave a
controller responsible for user workloads.

| Component | Replacement | Confidence | Remaining duty or open question |
| --- | --- | --- | --- |
| [MLflow](operators/mlflow.md) | Undetermined | Medium | Verify Secret rotation and instance scope before replacing the operator. |
| [Dashboard](operators/dashboard.md) | Chart + lifecycle automation | Medium | Account for module visibility and namespace RBAC consent. |
| [AI Pipelines](operators/aipipelines.md) | Chart + lifecycle automation | Medium | Handle per-project creation, health checks and certificate rotation. |
| [Model Registry](operators/model-registry.md) | Undetermined | Medium | Resolve failed activation and TLS profile changes. |
| [OGX](operators/ogx.md) | Component-specific controller remains | Medium | Account for the upstream controller and the maintenance cost of replacing it. |
| [MCP Lifecycle](operators/mcp-lifecycle.md) | Undetermined | Medium | Verify what the controller reconciles before assigning a replacement. |
| [Ray](operators/ray.md) | Component-specific controller remains | Medium | KubeRay reconciles user RayClusters. |
| [Workbenches](operators/workbenches.md) | Component-specific controller remains | Medium | The notebook controller reconciles user Notebooks. |
| [Trainer](operators/trainer.md) | Component-specific controller remains | Medium | The TrainJob controller resolves training runtimes. |
| [Spark](operators/spark-operator.md) | Component-specific controller remains | Medium | The Spark operator manages submission and execution. |
| [Feast](operators/feast.md) | Component-specific controller remains | Medium | Feast and Data Connect controllers manage user resources. |
| [TrustyAI](operators/trustyai.md) | Component-specific controller remains | Medium | The December 11 review reports TAS patching sibling deployments. EvalHub integrates with Kueue. |
| [AI Gateway](operators/aigateway.md) | Component-specific controller remains | Medium | MaaS, Grid and gateway controllers manage tenants and routing. |
| [KServe](operators/kserve.md) | Component-specific controller remains | Medium | Serving controllers manage user workloads and hardware-specific presets. |
| [Database Service](operators/databaseservice.md) | Component-specific controller remains | Medium | The operator manages engines, credential rotation and tenant isolation. |
| [Monitoring](operators/monitoring.md) | Component-specific controller remains | Medium | Collector configuration follows live GPU state. |

The December 16 assessment confirmed **no chart-only replacements**.
Of the 16 components, **11 retain a component controller**, **2 need a chart plus
lifecycle automation** (Dashboard and AI Pipelines) and **3 remain undetermined**
(MLflow rotation, Model Registry activation containment and TLS reaction, and MCP
Lifecycle reconciliation internals).

The 11 include Ray, Workbenches, Trainer, Spark and Feast. A chart could replace
each module wrapper while the domain controllers continue to reconcile user requests.

## De-operatorization examples

The [installer](../cli/cli-interface.md#rhai-install) selects a product and
feature bundles. From the repository root, preview adding AI Pipelines to the default
selection on a fresh [mock fixture](../../cmd/rhai/reference.md#rhai-install).

```sh
RHAI_MOCK_STATE="$(mktemp -d)/state.json" go -C cmd/rhai run . --demo install --context demo-direct --release 3.7.0 --enable ai-pipelines --dry-run
```

That preview selects a capability. Creating a pipeline application in a
user project is a separate action. The four comparisons below show how
a chart might express selected settings. The Helm paths and values are
illustrative and require charts outside this repository.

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

**Proposed chart inputs**

```sh
helm install mlflow ./charts/mlflow \
  --namespace project-x \
  --set externalDatabase.uri=postgresql://shared-postgres:5432/mlflow_project_x \
  --set artifactsDestination=s3://mlflow-artifacts
```

This example assumes an existing database. The deployment plan would
need to identify who creates each database and runs schema migrations.
The [observed chart](../inventory/components/mlflowoperator/mlflow-tracking.yaml)
requires an external database.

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

**Proposed chart inputs**

```sh
helm install dashboard ./charts/dashboard \
  --namespace opendatahub \
  --set gateway.domain=apps.example.com \
  --set oidc.issuerUrl=https://idp.example.com
```

The integration contract would need to supply the gateway domain and
OIDC issuer and identify who refreshes them when they change.
The [Dashboard assessment](operators/dashboard.md) leaves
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

**Proposed chart inputs**

```sh
helm install dsp-x ./charts/dsp \
  --namespace project-x \
  --set externalDatabase.uri=postgresql://shared-postgres:5432/dspa_x \
  --set objectStorage.minio.enabled=true \
  --set mlflow.endpoint=https://mlflow.apps.example.com
```

Moving the example DSPA from MariaDB to PostgreSQL would require a
qualified data migration and recovery plan. The chart also needs storage
settings and a verified MLflow endpoint.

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

**Proposed chart inputs**

```sh
helm install model-registry-x ./charts/model-registry \
  --namespace project-x \
  --set externalDatabase.uri=postgresql://shared-postgres:5432/model_registry_x \
  --set adminGroups={data-scientists} \
  --set tls.certManager.issuerName=platform-ca
```

The chart would need a database connection, admin groups and a qualified
issuer. The [certificate contract](../adr/0010-standardize-certificate-management.md)
also calls for explicit trust sources and a consumer reload owner.

Status: proposal only. The Model Registry report keeps replacement
**undetermined**: failed-activation containment (the controller gates
the Deployment to zero replicas when image resolution or the init
validator fails) and APIServer TLS-profile reaction have no
established chart-side replacement. The example above shows the
proposed target, not an established one.

---

### What all four have in common

[ADR 0003](../adr/0003-helm-orchestration-and-journal.md) proposes one
plan for the selected features. Direct execution manages native Helm
releases. GitOps uses independently reconcilable applications and a
reviewed runner for finite steps. In either mode, name the owner of
migrations, tenant creation, health checks and credential refresh.
A chart rendering successfully proves only that it produced manifests.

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

### Deployment-wrapper candidates

Helm could render these resources for direct or GitOps deployment. The component assessments cover the remaining lifecycle duties.

| CRD | What the controller renders | Helm equivalent |
| --- | --- | --- |
| `OGXServer` | Deployment + Service + CMs + CA bundles | Web app chart |
| `Catalog` | 10+ templates: model-registry + PostgreSQL + Route + RBAC | Chart with PostgreSQL subchart |
| `EvalHub` (CR part) | Deployment + ConfigMaps + SA + RB + NP | Web app chart |
| `LLMBatchGateway` | API server + processor + GC Deployments | **Literally renders Helm charts** |
| `DSPA` | 79 templates: 10-component KFP v2 stack | Multi-component chart |
| `DataConnectService` | REST + Flight Deployments + PostgreSQL | Chart with PostgreSQL |
| Module wrapper CRDs (6+) | Operand manifests | Helm values |

### Module APIs to review

The earlier proposal identified FeastOperator, Dashboard, Workbenches,
Trainer, Ray, AIGateway, MCPLifecycleOperator, TrustyAI and MLflowOperator
as candidates for installer configuration. Before retiring a CRD, identify
every reader, map its settings, preserve existing resources and qualify
the handoff and return path.

## Database consolidation

Check each [component record](../inventory/components/README.md) for its database use.
The original proposal would share PostgreSQL across Model Registry, AI Pipelines,
AI Gateway batch and Feast metadata. It allowed external databases for Data Connect Hub
and MLflow and aimed to simplify dashboard Secret and certificate management.
Where supported, preserve the option of an external service. Before sharing a PostgreSQL
instance, validate engine compatibility, tenant isolation, migrations and rollback.
In particular, moving a MariaDB workload requires a tested migration path.

For two features in one installation, compare an existing external
database, an installer-managed provider and [Database Service](operators/databaseservice.md).
Name the owner of each schema, credentials, rotation and recovery. Test
disabling one feature while the other keeps serving. A customer-owned
database stays under its existing owner. Installer-managed sharing
[across products](../pilot-proposal.md#installer-managed-sharing-across-products)
is a separate, deferred experiment.

## Global cluster configuration

Possible owners for values currently projected by the platform operator follow.
Verify each source and refresh path against the component contract.

| Value type | Example | Mechanism |
| --- | --- | --- |
| Static | platform type, namespaces, feature flags | Approved release inputs applied directly or through GitOps |
| Dynamic | gateway domain | Gateway owner publishes the value and consumers refresh it |
| Application trust | CA bundles | trust-manager distributes bundles and each consumer reloads them under ADR 0010 |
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

Move static rendering into charts where the evidence supports it. Keep
ongoing work with a named controller or service and test how it responds
after the installer exits. A wrapper can retire only when the replacement
preserves its consumers, lifecycle duties and recovery path.

Use the [pilot](../pilot-proposal.md#check-dependency-selection-within-one-product)
to test dependency ownership before proposing database consolidation.
The assessment leaves the engine, provider and sharing boundary open.
