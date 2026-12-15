# Module dependencies, APIs, webhooks and images

Research input for a future Red Hat AI installer: per module, its functional components and the Kubernetes APIs each supplies, external operator prerequisites, directly consumed external APIs, actively routed webhooks (compact interception records), and the `RELATED_IMAGE_*` inputs actually consumed, each qualified by research coverage. Not an installable release catalog.

Legend:

- **modules** are the deployable units. Each module lists its **functional components** with their **provided APIs**, an aggregate **provides** (the union of those APIs plus the module’s own management API), `dependencies` (external operator prerequisites), `consumes` (directly used external APIs), `webhooks`, `images` and a per-field **coverage** status. Provided/consumed APIs and webhook fields use versionless `resource.group` identifiers; conditional components are qualified by their `when` and the aggregate is a capability union, not an unconditional install list.
- **webhooks** are compact interception records: `type` (mutating/validating/conversion), `intercepts` (the routed admission resources, per-rule projected) and `targets` (the delivered/handler-side object resources), plus a one-sentence `description` (null when the handler source is unavailable). Versions, operations, raw matching configuration and behavioral detail are intentionally omitted; distinct behaviors with identical type+intercepts+targets merged into one record.
- **images** are flat lists of `RELATED_IMAGE_*` environment variable names the module consumes. Resolved references and per-variable conditions are research evidence, not published facts; `coverage.images` qualifies consumer-list discovery.
- **coverage** is per-field: `complete` (all applicable discovery paths examined), `partial` (a required source remains unchecked; known records stay), `unknown` (no adequate source coverage). Empty lists under `partial`/`unknown` do not claim absence.

Studied at RHOAI `rhoai-3.7-ea.1` development snapshots and the GitOps charts (`main`, integrated pin, XKS `3.6.0`).

## Platform

- **cert-manager** (inline)
  - refs: `helm`: cert-manager-operator @ 1.1.0 · `olm`: openshift-cert-manager-operator @ stable-v1
  - provides: certificaterequests.cert-manager.io, certificates.cert-manager.io, clusterissuers.cert-manager.io, issuers.cert-manager.io
  - requirement: —

- **cluster-observability-operator** (inline)
  - refs: `olm`: cluster-observability-operator @ stable
  - provides: monitoringstacks.monitoring.rhobs, perses.perses.dev, persesdashboards.perses.dev, persesdatasources.perses.dev, thanosqueriers.monitoring.rhobs
  - requirement: —

- **gateway-api** (inline)
  - refs: `helm`: gateway-api @ 1.4.0
  - provides: gatewayclasses.gateway.networking.k8s.io, gateways.gateway.networking.k8s.io, httproutes.gateway.networking.k8s.io, referencegrants.gateway.networking.k8s.io
  - requirement: —

- **job-set** (inline)
  - refs: `olm`: job-set @ stable-v1.0
  - provides: jobsetoperators.operator.openshift.io, jobsets.jobset.x-k8s.io
  - requirement: —

- **lws** (inline)
  - refs: `olm`: leader-worker-set @ stable-v1.0
  - provides: leaderworkersetoperators.operator.openshift.io, leaderworkersets.leaderworkerset.x-k8s.io
  - requirement: —

- **opentelemetry-product** (inline)
  - refs: `olm`: opentelemetry-product @ stable
  - provides: instrumentations.opentelemetry.io, opentelemetrycollectors.opentelemetry.io
  - requirement: —

- **rhcl** (inline)
  - refs: `olm`: rhcl-operator @ stable
  - provides: authorinos.operator.authorino.kuadrant.io, authpolicies.kuadrant.io, kuadrants.kuadrant.io, telemetrypolicies.extensions.kuadrant.io
  - requirement: —

## Accelerators

- **nfd** (inline)
  - refs: `olm`: nfd @ stable
  - provides: nodefeaturediscoveries.nfd.openshift.io
  - requirement: conditional
  - when: NVIDIA GPU hardware; required by the NVIDIA GPU operator

- **nvidia-gpu-operator** (inline)
  - refs: `olm`: gpu-operator-certified @ v25.10
  - provides: clusterpolicies.nvidia.com
  - requirement: conditional
  - when: any NVIDIA GPU-enabled workload (GPU model serving, training, distributed inference, notebooks, pipelines)

Accelerator needs are cross-cutting and conditional on the stated workload/hardware; they are never universally mandatory.

## Modules

### aigateway

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | MaaS/batch gateway PKI on non-OpenShift Kubernetes (XKS), or the chart-declared dependency path of the RHCL/LWS installs |
| cluster-observability-operator | conditional | observability stack present (ServiceMonitor/Perses dashboards) |
| gateway-api | conditional | Gateway API CRDs on non-OpenShift Kubernetes, installed by the XKS cloud manager |
| lws | conditional | MaaS profile activates the LeaderWorkerSet dependency; LWS backs multi-node MaaS workloads |
| opentelemetry-product | conditional | Cluster Observability Operator installed via the chart dependency path, which declares OpenTelemetry |
| rhcl | conditional | MaaS/batch gateway AuthPolicy enforcement |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| ai-gateway-controller | Expose the model-serving consumer portal and guardrail integration. | aiguardrails.aigateway.opendatahub.io | spec.modelsAsAService.managementState=Managed (same gate as the MaaS controller; no separate knob). | complete |
| ai-grid | Reconcile AI Grid sites, networks and inference providers. | agenttoolproviders.grid.praxis.fast, gridnetworks.grid.praxis.fast, gridsites.grid.praxis.fast, inferenceproviders.grid.praxis.fast, siteinvites.grid.praxis.fast | spec.aiGrid.managementState=Managed (default Removed; Removed uninstalls the operator but keeps the CRDs). | complete |
| batch-gateway | Reconcile batch inference gateway requests. | llmbatchgateways.batch.llm-d.ai | spec.batchGateway.managementState=Managed (default Removed). | complete |
| maas-controller | Reconcile model-as-a-service tenants, subscriptions and their model references. | aitenants.maas.opendatahub.io, configs.maas.opendatahub.io, externalmodels.inference.opendatahub.io, externalmodels.maas.opendatahub.io, externalproviders.inference.opendatahub.io, maasauthpolicies.maas.opendatahub.io, maasmodelrefs.maas.opendatahub.io, maassubscriptions.maas.opendatahub.io, maastenantconfigs.maas.opendatahub.io, tenants.maas.opendatahub.io | spec.modelsAsAService.managementState=Managed, retained through its teardown grace window (definitions stay registered while the controller is Removed). | complete |

**Provides** (management + component APIs): agenttoolproviders.grid.praxis.fast, aigateways.components.platform.opendatahub.io, aiguardrails.aigateway.opendatahub.io, aitenants.maas.opendatahub.io, configs.maas.opendatahub.io, externalmodels.inference.opendatahub.io, externalmodels.maas.opendatahub.io, externalproviders.inference.opendatahub.io, gridnetworks.grid.praxis.fast, gridsites.grid.praxis.fast, inferenceproviders.grid.praxis.fast, llmbatchgateways.batch.llm-d.ai, maasauthpolicies.maas.opendatahub.io, maasmodelrefs.maas.opendatahub.io, maassubscriptions.maas.opendatahub.io, maastenantconfigs.maas.opendatahub.io, siteinvites.grid.praxis.fast, tenants.maas.opendatahub.io

**Consumes**: gatewayclasses.gateway.networking.k8s.io, gateways.gateway.networking.k8s.io

**Webhooks** (compact interception records):

- *validating* — intercepts `aitenants.maas.opendatahub.io`, `externalmodels.maas.opendatahub.io`, `maasauthpolicies.maas.opendatahub.io`, `maasmodelrefs.maas.opendatahub.io`, `maassubscriptions.maas.opendatahub.io`; targets `aitenants.maas.opendatahub.io`, `externalmodels.maas.opendatahub.io`, `maasauthpolicies.maas.opendatahub.io`, `maasmodelrefs.maas.opendatahub.io`, `maassubscriptions.maas.opendatahub.io` — *unresolved (handler source not in the studied sources)*

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_AI_GATEWAY_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_AI_GATEWAY_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_AI_GATEWAY_PAYLOAD_PROCESSING_IMAGE`, `RELATED_IMAGE_ODH_KUBE_AUTH_PROXY_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_ASYNC_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_BATCH_GATEWAY_APISERVER_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_BATCH_GATEWAY_GC_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_BATCH_GATEWAY_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_BATCH_GATEWAY_PROCESSOR_IMAGE`, `RELATED_IMAGE_ODH_MAAS_API_IMAGE`, `RELATED_IMAGE_ODH_MAAS_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_MAAS_DISCOVERY_IMAGE`, `RELATED_IMAGE_ODH_PRAXIS_AI_GRID_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_PRAXIS_EXTPROC_IMAGE`, `RELATED_IMAGE_ODH_PYTHON_312_IMAGE`, `RELATED_IMAGE_UBI_MINIMAL_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **partial**, images **complete** (webhooks partial — see local caveat).

### aihub

No external operator dependency established.

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| catalog | Serve the model catalog application. | catalogs.aihub.opendatahub.io | — | complete |
| model-registry | Serve the model registry backend. | modelregistries.modelregistry.opendatahub.io | — | complete |

**Provides** (management + component APIs): aihubs.components.platform.opendatahub.io, catalogs.aihub.opendatahub.io, modelregistries.modelregistry.opendatahub.io

**Consumes**: imagestreams.image.openshift.io

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_MODEL_METADATA_COLLECTION_IMAGE`, `RELATED_IMAGE_ODH_MODEL_PERFORMANCE_DATA_IMAGE`, `RELATED_IMAGE_ODH_MODEL_REGISTRY_IMAGE`, `RELATED_IMAGE_ODH_MODEL_REGISTRY_JOB_ASYNC_UPLOAD_IMAGE`, `RELATED_IMAGE_ODH_MODEL_REGISTRY_OPERATOR_IMAGE`, `RELATED_IMAGE_POSTGRESQL_16_IMAGE`, `RELATED_IMAGE_RHAI_AI_HUB_CATALOG_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### aipipelines

No external operator dependency established.

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| argo | Run the Argo workflow engine backing pipeline executions. | applications.app.k8s.io, clusterworkflowtemplates.argoproj.io, cronworkflows.argoproj.io, viewers.kubeflow.org, workflowartifactgctasks.argoproj.io, workfloweventbindings.argoproj.io, workflows.argoproj.io, workflowtaskresults.argoproj.io, workflowtasksets.argoproj.io, workflowtemplates.argoproj.io | — | complete |
| dsp-operator | Reconcile DataSciencePipelinesApplication stacks. | datasciencepipelinesapplications.datasciencepipelinesapplications.opendatahub.io | — | complete |
| ml-metadata | Serve the ML Metadata gRPC backend. | — | — | complete |
| pipelines | Serve the Kubeflow Pipelines v2 API and metadata backend. | pipelines.pipelines.kubeflow.org, pipelineversions.pipelines.kubeflow.org, scheduledworkflows.kubeflow.org | — | complete |

**Provides** (management + component APIs): aipipelines.components.platform.opendatahub.io, applications.app.k8s.io, clusterworkflowtemplates.argoproj.io, cronworkflows.argoproj.io, datasciencepipelinesapplications.datasciencepipelinesapplications.opendatahub.io, pipelines.pipelines.kubeflow.org, pipelineversions.pipelines.kubeflow.org, scheduledworkflows.kubeflow.org, viewers.kubeflow.org, workflowartifactgctasks.argoproj.io, workfloweventbindings.argoproj.io, workflows.argoproj.io, workflowtaskresults.argoproj.io, workflowtasksets.argoproj.io, workflowtemplates.argoproj.io

**Consumes**: none directly established

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_DSP_MARIADB_IMAGE`, `RELATED_IMAGE_DSP_PROXYV2_IMAGE`, `RELATED_IMAGE_ODH_AUTOML_IMAGE`, `RELATED_IMAGE_ODH_AUTORAG_IMAGE`, `RELATED_IMAGE_ODH_DATA_SCIENCE_PIPELINES_ARGO_ARGOEXEC_IMAGE`, `RELATED_IMAGE_ODH_DATA_SCIENCE_PIPELINES_ARGO_WORKFLOWCONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_DATA_SCIENCE_PIPELINES_OPERATOR_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_MLMD_GRPC_SERVER_IMAGE`, `RELATED_IMAGE_ODH_ML_PIPELINES_API_SERVER_V2_IMAGE`, `RELATED_IMAGE_ODH_ML_PIPELINES_DRIVER_IMAGE`, `RELATED_IMAGE_ODH_ML_PIPELINES_LAUNCHER_IMAGE`, `RELATED_IMAGE_ODH_ML_PIPELINES_PERSISTENCEAGENT_V2_IMAGE`, `RELATED_IMAGE_ODH_ML_PIPELINES_SCHEDULEDWORKFLOW_V2_IMAGE`, `RELATED_IMAGE_ODH_PIPELINES_COMPONENTS_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### dashboard

| Operator | Requirement | Condition |
|---|---|---|
| cluster-observability-operator | conditional | observability dashboards enabled (the dashboard lists/deletes PersesDashboards and reports ObservabilityAvailable=False without the CRD) |
| opentelemetry-product | conditional | Cluster Observability Operator installed via the chart dependency path, which declares OpenTelemetry |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| dashboard | Serve the web console, its content and configuration APIs. | odhapplications.dashboard.opendatahub.io, odhdashboardconfigs.opendatahub.io, odhdocuments.dashboard.opendatahub.io, odhquickstarts.console.openshift.io | — | complete |

**Provides** (management + component APIs): dashboards.components.platform.opendatahub.io, odhapplications.dashboard.opendatahub.io, odhdashboardconfigs.opendatahub.io, odhdocuments.dashboard.opendatahub.io, odhquickstarts.console.openshift.io

**Consumes**: persesdashboards.perses.dev, routes.route.openshift.io, subscriptions.operators.coreos.com

**Webhooks** (compact interception records):

- *validating* — intercepts `acceleratorprofiles.dashboard.opendatahub.io`, `hardwareprofiles.dashboard.opendatahub.io`; targets `acceleratorprofiles.dashboard.opendatahub.io`, `hardwareprofiles.dashboard.opendatahub.io` — Deny the deprecated dashboard-scoped profile APIs and direct to the infrastructure replacements.

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_AUTOML_IMAGE`, `RELATED_IMAGE_ODH_AUTORAG_IMAGE`, `RELATED_IMAGE_ODH_CORE_BFF_IMAGE`, `RELATED_IMAGE_ODH_DASHBOARD_IMAGE`, `RELATED_IMAGE_ODH_DASHBOARD_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_MODEL_REGISTRY_JOB_ASYNC_UPLOAD_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_AGENT_OPS_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_AUTOML_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_AUTORAG_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_DATA_CONNECT_HUB_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_DATA_REGISTRY_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_EVAL_HUB_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_GEN_AI_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_MAAS_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_MLFLOW_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_MODEL_REGISTRY_IMAGE`, `RELATED_IMAGE_ODH_MOD_ARCH_NOTEBOOKS_IMAGE`, `RELATED_IMAGE_ODH_OGX_CORE_IMAGE`, `RELATED_IMAGE_ODH_RHAII_DASHBOARD_IMAGE`, `RELATED_IMAGE_POSTGRESQL_16_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### data

No external operator dependency established.

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| data-connect-hub | Run the Data Connect Hub controller and services. | dataconnectservices.dataconnecthub.opendatahub.io, initdataconnections.dataconnecthub.opendatahub.io, initdataconnectiontypes.dataconnecthub.opendatahub.io | Explicit spec.capabilities.dataConnectHub.managementState=Managed (omission means Removed). | complete |
| data-registry | Reconcile the Data Registry workload and namespace. | — | spec.capabilities.dataRegistry.managementState (the registry namespace is fixed). | complete |
| feast | Run the Feast feature-store operator and service. | featurestores.feast.dev | spec.capabilities.featureStore.managementState (required while the capabilities block is present). | complete |

**Provides** (management + component APIs): dataconnectservices.dataconnecthub.opendatahub.io, feastoperators.components.platform.opendatahub.io, featurestores.feast.dev, initdataconnections.dataconnecthub.opendatahub.io, initdataconnectiontypes.dataconnecthub.opendatahub.io

**Consumes**: none directly established

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_DATA_CONNECT_HUB_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_DATA_CONNECT_HUB_FLIGHT_IMAGE`, `RELATED_IMAGE_ODH_DATA_CONNECT_HUB_REST_IMAGE`, `RELATED_IMAGE_ODH_FEAST_MODULE_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_FEAST_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_FEATURE_SERVER_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### databaseservice

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | required | internal PostgreSQL provider TLS; the operator creates Issuer/Certificate resources |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| db-operator | Reconcile managed PostgreSQL providers, claims and schema claims. | databaseclaims.infrastructure.opendatahub.io, databaseproviders.infrastructure.opendatahub.io, schemaclaims.infrastructure.opendatahub.io | — | complete |

**Provides** (management + component APIs): databaseclaims.infrastructure.opendatahub.io, databaseproviders.infrastructure.opendatahub.io, databaseservices.services.platform.opendatahub.io, schemaclaims.infrastructure.opendatahub.io

**Consumes**: certificates.cert-manager.io, issuers.cert-manager.io

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_DB_OPERATOR_IMAGE`, `RELATED_IMAGE_POSTGRESQL_16_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### kserve

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | non-OpenShift Kubernetes (XKS) certificate path, or the chart-declared dependency path for LWS/JobSet/RHCL installs |
| cluster-observability-operator | conditional | Perses observability dashboards for KServe |
| gateway-api | conditional | XKS Gateway API CRDs, installed by the cloud manager |
| job-set | conditional | chart profile enables the JobSet dependency (default profile: enabled) |
| lws | conditional | WideEP multi-node LLMInferenceService deployments (leaderWorkerSet dependency) |
| opentelemetry-product | conditional | Cluster Observability Operator installed via the chart dependency path, which declares OpenTelemetry |
| rhcl | conditional | components.kserve.dependencies.rhcl: MaaS/gateway AuthPolicy and OCSF audit enforcement |
| sail-operator (inline) | conditional | XKS inference gateway through Istio; the cloud manager installs the Sail operator |

- **sail-operator** (inline) — `helm`: sail-operator @ 1.0.0 — provides: destinationrules.networking.istio.io, envoyfilters.networking.istio.io, gateways.networking.istio.io, telemetries.telemetry.istio.io, virtualservices.networking.istio.io

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| kserve | Run the KServe serving controllers and registry of runtimes. | clusterservingruntimes.serving.kserve.io, clusterstoragecontainers.serving.kserve.io, inferencegraphs.serving.kserve.io, inferenceservices.serving.kserve.io, llminferenceserviceconfigs.serving.kserve.io, llminferenceservices.serving.kserve.io, servingruntimes.serving.kserve.io, trainedmodels.serving.kserve.io | — | complete |
| local-model-cache | Reconcile local model caches and kernel caches with node agents. | kernelcachecaptures.serving.kserve.io, kernelcachenodegroups.serving.kserve.io, kernelcachenodes.serving.kserve.io, kernelcaches.serving.kserve.io, localmodelcaches.serving.kserve.io, localmodelnamespacecaches.serving.kserve.io, localmodelnodegroups.serving.kserve.io, localmodelnodes.serving.kserve.io | spec.modelCache.managementState=Managed. | complete |
| model-express | Serve Model Express endpoints for catalog models. | modelcacheentries.modelexpress.nvidia.com, modelexpressservers.modelexpress.opendatahub.io, modelmetadatas.modelexpress.nvidia.com | spec.modelExpress.managementState=Managed. | complete |
| odh-model-controller | Serve NIM accounts and integrate models with the platform. | accounts.nim.opendatahub.io | — | complete |

**Provides** (management + component APIs): accounts.nim.opendatahub.io, clusterservingruntimes.serving.kserve.io, clusterstoragecontainers.serving.kserve.io, inferencegraphs.serving.kserve.io, inferenceservices.serving.kserve.io, kernelcachecaptures.serving.kserve.io, kernelcachenodegroups.serving.kserve.io, kernelcachenodes.serving.kserve.io, kernelcaches.serving.kserve.io, kserves.components.platform.opendatahub.io, llminferenceserviceconfigs.serving.kserve.io, llminferenceservices.serving.kserve.io, localmodelcaches.serving.kserve.io, localmodelnamespacecaches.serving.kserve.io, localmodelnodegroups.serving.kserve.io, localmodelnodes.serving.kserve.io, modelcacheentries.modelexpress.nvidia.com, modelexpressservers.modelexpress.opendatahub.io, modelmetadatas.modelexpress.nvidia.com, servingruntimes.serving.kserve.io, trainedmodels.serving.kserve.io

**Consumes**: certificates.cert-manager.io, gateways.gateway.networking.k8s.io, httproutes.gateway.networking.k8s.io, issuers.cert-manager.io, leaderworkersets.leaderworkerset.x-k8s.io, persesdashboards.perses.dev

**Webhooks** (compact interception records):

- *conversion* — intercepts `llminferenceserviceconfigs.serving.kserve.io`; targets `llminferenceserviceconfigs.serving.kserve.io` — Convert LLMInferenceServiceConfig between its two declared API forms.
- *conversion* — intercepts `llminferenceservices.serving.kserve.io`; targets `llminferenceservices.serving.kserve.io` — Convert LLMInferenceService between its two declared API forms.
- *mutating* — intercepts `inferencegraphs.serving.kserve.io`; targets `inferencegraphs.serving.kserve.io` — *unresolved (handler source not in the studied sources)*
- *mutating* — intercepts `inferenceservices.serving.kserve.io`; targets `inferenceservices.serving.kserve.io` — Default InferenceService fields on create/update, including hardware-profile and connection injection.
- *mutating* — intercepts `llminferenceservices.serving.kserve.io`; targets `llminferenceservices.serving.kserve.io` — Set local-model cache labels and apply hardware-profile/connection settings on LLMInferenceService.
- *mutating* — intercepts `pods`; targets `pods` — Patch InferenceService predictor and kernel-cache workload pods from the serving configuration.
- *validating* — intercepts `accounts.nim.opendatahub.io`, `inferencegraphs.serving.kserve.io`, `inferenceservices.serving.kserve.io`, `llminferenceservices.serving.kserve.io`; targets `accounts.nim.opendatahub.io`, `inferencegraphs.serving.kserve.io`, `inferenceservices.serving.kserve.io`, `llminferenceservices.serving.kserve.io` — *unresolved (handler source not in the studied sources)*
- *validating* — intercepts `clusterservingruntimes.serving.kserve.io`, `servingruntimes.serving.kserve.io`; targets `clusterservingruntimes.serving.kserve.io`, `servingruntimes.serving.kserve.io` — Validate ServingRuntime and ClusterServingRuntime on create/update.
- *validating* — intercepts `inferencegraphs.serving.kserve.io`; targets `inferencegraphs.serving.kserve.io` — Validate InferenceGraph on create/update.
- *validating* — intercepts `inferenceservices.serving.kserve.io`; targets `inferenceservices.serving.kserve.io` — Validate InferenceService on create/update.
- *validating* — intercepts `kernelcachecaptures/status.serving.kserve.io`; targets `kernelcachecaptures.serving.kserve.io` — Require a matching reporter on KernelCacheCapture status, rejecting terminal updates except an annotation-gated retry.
- *validating* — intercepts `llminferenceserviceconfigs.serving.kserve.io`; targets `llminferenceserviceconfigs.serving.kserve.io` — Validate LLMInferenceServiceConfig on create/update/delete.
- *validating* — intercepts `llminferenceservices.serving.kserve.io`; targets `llminferenceservices.serving.kserve.io` — Validate LLMInferenceService on create/update.
- *validating* — intercepts `localmodelcaches.serving.kserve.io`; targets `localmodelcaches.serving.kserve.io` — Validate LocalModelCache on create/update/delete.
- *validating* — intercepts `trainedmodels.serving.kserve.io`; targets `trainedmodels.serving.kserve.io` — Validate TrainedModel on create/update.

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_GUARDRAILS_DETECTOR_HUGGINGFACE_RUNTIME_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_AGENT_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_AUTOGLUON_SERVER_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_LLMISVC_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_LOCALMODELNODE_AGENT_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_LOCALMODEL_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_MODULE_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_ROUTER_IMAGE`, `RELATED_IMAGE_ODH_KSERVE_STORAGE_INITIALIZER_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_KV_PVC_EVICTOR_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_ROUTER_DISAGG_SIDECAR_IMAGE`, `RELATED_IMAGE_ODH_LLM_D_ROUTER_ENDPOINT_PICKER_IMAGE`, `RELATED_IMAGE_ODH_MLSERVER_CUDA_IMAGE`, `RELATED_IMAGE_ODH_MLSERVER_IMAGE`, `RELATED_IMAGE_ODH_MODELEXPRESS_IMAGE`, `RELATED_IMAGE_ODH_MODELEXPRESS_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_MODEL_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_MODEL_SERVING_API_IMAGE`, `RELATED_IMAGE_ODH_OPENVINO_MODEL_SERVER_IMAGE`, `RELATED_IMAGE_ODH_UBI_MICRO_IMAGE`, `RELATED_IMAGE_OSC_STORAGE_HELPER_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CPU_FAST_1_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CPU_FAST_2_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CPU_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CPU_PZ_FAST_1_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CPU_PZ_FAST_2_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CPU_PZ_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CUDA_FAST_1_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CUDA_FAST_2_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CUDA_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_GAUDI_FAST_1_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_GAUDI_FAST_2_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_GAUDI_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_OMNI_CUDA_FAST_1_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_OMNI_CUDA_FAST_2_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_OMNI_CUDA_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_ROCM_FAST_1_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_ROCM_FAST_2_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_ROCM_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_SPYRE_FAST_1_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_SPYRE_FAST_2_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_SPYRE_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **partial**, images **complete** (webhooks partial — see local caveat).

### kueue

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | chart-declared dependency when the chart installs the Kueue operator |
| kueue-operator (inline) | required | Kueue integration enabled (Managed/Unmanaged) |

- **kueue-operator** (inline) — `olm`: kueue-operator @ stable-v1.5 — provides: clusterqueues.kueue.x-k8s.io, kueues.kueue.openshift.io, localqueues.kueue.x-k8s.io, resourceflavors.kueue.x-k8s.io

Functional components: none (see caveat).

**Provides** (management + component APIs): none established (no module-owned Kubernetes APIs; see caveat)

**Consumes**: clusterqueues.kueue.x-k8s.io, kueues.kueue.openshift.io, localqueues.kueue.x-k8s.io, resourceflavors.kueue.x-k8s.io

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
none established in the examined paths.

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### mcplifecycleoperator

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | required | MCP operand webhook/serving PKI (the operand ships Certificate/Issuer resources) |
| rhcl | conditional | Kuadrant/Authorino-protected MCPServer exposure |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| mcp-lifecycle-operator | Reconcile MCP servers and their gateway bindings. | mcpgatewaybindings.mcp.x-k8s.io, mcpservers.mcp.x-k8s.io | — | complete |

**Provides** (management + component APIs): mcpgatewaybindings.mcp.x-k8s.io, mcplifecycleoperators.components.platform.opendatahub.io, mcpservers.mcp.x-k8s.io

**Consumes**: certificates.cert-manager.io, httproutes.gateway.networking.k8s.io, issuers.cert-manager.io

**Webhooks** (compact interception records):

- *conversion* — intercepts `mcpservers.mcp.x-k8s.io`; targets `mcpservers.mcp.x-k8s.io` — Convert MCPServer between its two declared API forms.
- *validating* — intercepts `mcpservers.mcp.x-k8s.io`; targets `mcpservers.mcp.x-k8s.io` — *unresolved (handler source not in the studied sources)*

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_MCP_LIFECYCLE_MODULE_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_MCP_LIFECYCLE_OPERATOR_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **partial**, images **complete** (webhooks partial — see local caveat).

### mlflowoperator

No external operator dependency established.

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| mlflow-tracking | Serve the MLflow tracking server deployment and its namespace artifact overrides. | mlflowconfigs.mlflow.kubeflow.org, mlflows.mlflow.opendatahub.io | — | complete |

**Provides** (management + component APIs): mlflowconfigs.mlflow.kubeflow.org, mlflowoperators.components.platform.opendatahub.io, mlflows.mlflow.opendatahub.io

**Consumes**: httproutes.gateway.networking.k8s.io

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_MLFLOW_IMAGE`, `RELATED_IMAGE_ODH_MLFLOW_OPERATOR_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### monitoring

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | required | webhook serving certificate and TargetAllocator mTLS (chart always creates cert-manager resources) |
| cluster-observability-operator | conditional | metrics storage enabled (MonitoringStack/ThanosQuerier) |
| loki (inline) | conditional | logs or usage-logs storage enabled |
| opentelemetry-product | conditional | metrics or traces configured (collector pipeline); also required by COO and Tempo paths |
| tempo (inline) | conditional | traces storage enabled |

- **loki** (inline) — `olm`: loki-operator @ stable-6.5 — provides: lokistacks.loki.grafana.com
- **tempo** (inline) — `olm`: tempo-product @ stable — provides: tempomonolithics.tempo.grafana.com, tempostacks.tempo.grafana.com

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| observability-operator | Reconcile the monitoring module and instrument user workloads. | — | — | complete |

**Provides** (management + component APIs): monitorings.services.platform.opendatahub.io

**Consumes**: certificates.cert-manager.io, clusterlogforwarders.observability.openshift.io, instrumentations.opentelemetry.io, issuers.cert-manager.io, lokistacks.loki.grafana.com, monitoringstacks.monitoring.rhobs, opentelemetrycollectors.opentelemetry.io, perses.perses.dev, persesdashboards.perses.dev, persesdatasources.perses.dev, prometheusrules.monitoring.coreos.com, routes.route.openshift.io, servicemonitors.monitoring.coreos.com, tempomonolithics.tempo.grafana.com, tempostacks.tempo.grafana.com, thanosqueriers.monitoring.rhobs

**Webhooks** (compact interception records):

- *mutating* — intercepts `podmonitors.monitoring.coreos.com`, `podmonitors.monitoring.rhobs`; targets `podmonitors.monitoring.coreos.com`, `podmonitors.monitoring.rhobs` — Inject the monitoring opt-in label on PodMonitors in opted-in namespaces.
- *mutating* — intercepts `servicemonitors.monitoring.coreos.com`, `servicemonitors.monitoring.rhobs`; targets `servicemonitors.monitoring.coreos.com`, `servicemonitors.monitoring.rhobs` — Inject the monitoring opt-in label on ServiceMonitors in opted-in namespaces.

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_KORREL8R_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_OBSERVABILITY_IMAGE`, `RELATED_IMAGE_OSE_PROM_LABEL_PROXY_IMAGE`, `RELATED_IMAGE_PERSES_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### ogx

No external operator dependency established.

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| root-operator | Run OGX server sites and their workloads per OGXServer. | ogxservers.ogx.io | — | complete |

**Provides** (management + component APIs): ogxs.components.platform.opendatahub.io, ogxservers.ogx.io

**Consumes**: none directly established

**Webhooks** (compact interception records):

- *validating* — intercepts `ogxservers.ogx.io`; targets `ogxservers.ogx.io` — Validate OGXServer on create/update, including its distribution name.

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_OGX_CORE_IMAGE`, `RELATED_IMAGE_ODH_OGX_K8S_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_OGX_MODULE_OPERATOR_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### ray

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | module renders cert-manager Issuer/Certificate resources (the RHOAI OpenShift overlay does by default) |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| kuberay-operator | Reconcile Ray clusters, jobs, cron jobs and services. | rayclusters.ray.io, raycronjobs.ray.io, rayjobs.ray.io, rayservices.ray.io | — | complete |

**Provides** (management + component APIs): rayclusters.ray.io, raycronjobs.ray.io, rayjobs.ray.io, rays.components.platform.opendatahub.io, rayservices.ray.io

**Consumes**: certificates.cert-manager.io, issuers.cert-manager.io

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_KUBERAY_OPERATOR_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_RAY_MODULE_OPERATOR_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### sparkoperator

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | optional | opt-in --enable-cert-manager webhook PKI |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| spark-operator | Reconcile Spark applications, schedules and SparkConnect servers. | scheduledsparkapplications.sparkoperator.k8s.io, sparkapplications.sparkoperator.k8s.io, sparkconnects.sparkoperator.k8s.io | — | complete |

**Provides** (management + component APIs): scheduledsparkapplications.sparkoperator.k8s.io, sparkapplications.sparkoperator.k8s.io, sparkconnects.sparkoperator.k8s.io, sparkoperators.components.platform.opendatahub.io

**Consumes**: none directly established

**Webhooks** (compact interception records):

- *conversion* — intercepts `scheduledsparkapplications.sparkoperator.k8s.io`; targets `scheduledsparkapplications.sparkoperator.k8s.io` — Webhook conversion strategy configured while a single version is declared; no cross-version transformation applies.
- *conversion* — intercepts `sparkapplications.sparkoperator.k8s.io`; targets `sparkapplications.sparkoperator.k8s.io` — Webhook conversion strategy configured while a single version is declared; no cross-version transformation applies.
- *conversion* — intercepts `sparkconnects.sparkoperator.k8s.io`; targets `sparkconnects.sparkoperator.k8s.io` — Webhook conversion strategy configured while a single version is declared; no cross-version transformation applies.
- *mutating* — intercepts `pods`; targets `pods` — Default Spark-launched pods.
- *mutating* — intercepts `scheduledsparkapplications.sparkoperator.k8s.io`; targets `scheduledsparkapplications.sparkoperator.k8s.io` — Set default values for a ScheduledSparkApplication.
- *mutating* — intercepts `sparkapplications.sparkoperator.k8s.io`; targets `sparkapplications.sparkoperator.k8s.io` — Set default values for a SparkApplication.
- *mutating* — intercepts `sparkconnects.sparkoperator.k8s.io`; targets `sparkconnects.sparkoperator.k8s.io` — Set default values for a SparkConnect.
- *validating* — intercepts `scheduledsparkapplications.sparkoperator.k8s.io`; targets `scheduledsparkapplications.sparkoperator.k8s.io` — Validate ScheduledSparkApplication on create/update.
- *validating* — intercepts `sparkapplications.sparkoperator.k8s.io`; targets `sparkapplications.sparkoperator.k8s.io` — Validate SparkApplication on create/update.
- *validating* — intercepts `sparkconnects.sparkoperator.k8s.io`; targets `sparkconnects.sparkoperator.k8s.io` — Validate SparkConnect on create/update.

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_SPARK_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_SPARK_OPERATOR_MODULE_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### trainer

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | chart-declared dependency path of the JobSet installation (trainer source relies on service CA/OLM certificate wiring) |
| job-set | required | TrainJob scheduling uses the JobSet API |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| trainer-operator | Reconcile TrainJobs and their runtime templates. | clustertrainingruntimes.trainer.kubeflow.org, optimizationjobs.trainer.kubeflow.org, trainingruntimes.trainer.kubeflow.org, trainjobs.trainer.kubeflow.org | — | complete |

**Provides** (management + component APIs): clustertrainingruntimes.trainer.kubeflow.org, optimizationjobs.trainer.kubeflow.org, trainers.components.platform.opendatahub.io, trainingruntimes.trainer.kubeflow.org, trainjobs.trainer.kubeflow.org

**Consumes**: jobsets.jobset.x-k8s.io

**Webhooks** (compact interception records):

- *mutating* — intercepts `trainjobs.trainer.kubeflow.org`; targets `trainjobs.trainer.kubeflow.org` — Default runtime-patch timestamps on TrainJobs.
- *validating* — intercepts `clustertrainingruntimes.trainer.kubeflow.org`; targets `clustertrainingruntimes.trainer.kubeflow.org` — Validate ClusterTrainingRuntime on create/update.
- *validating* — intercepts `optimizationjobs.trainer.kubeflow.org`; targets `optimizationjobs.trainer.kubeflow.org` — Validate OptimizationJob on create.
- *validating* — intercepts `trainingruntimes.trainer.kubeflow.org`; targets `trainingruntimes.trainer.kubeflow.org` — Validate TrainingRuntime on create/update, including replicated-job containers.
- *validating* — intercepts `trainjobs.trainer.kubeflow.org`; targets `trainjobs.trainer.kubeflow.org` — Validate TrainJob, rejecting DRA introduction without the feature gate, immutable trainer/initializer fields and runtime mismatches.

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_TH_TORCH_CPU_PY312_IMAGE`, `RELATED_IMAGE_ODH_TH_TORCH_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_TH_TORCH_ROCM_PY312_IMAGE`, `RELATED_IMAGE_ODH_TRAINER_IMAGE`, `RELATED_IMAGE_ODH_TRAINER_OPERATOR_IMAGE`, `RELATED_IMAGE_RHAII_MODEL_OPT_CUDA_IMAGE`, `RELATED_IMAGE_RHAII_VLLM_CUDA_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### trustyai

| Operator | Requirement | Condition |
|---|---|---|
| mariadb-operator (inline) | optional | TrustyAI Service database storage mode |

- **mariadb-operator** (inline) — `olm`: mariadb-operator @ alpha — provides: mariadbs.k8s.mariadb.com

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| eval-hub | Run the EvalHub model-evaluation service. | evalhubs.trustyai.opendatahub.io | — | complete |
| lmes | Run LMEval evaluation jobs. | lmevaljobs.trustyai.opendatahub.io | — | complete |
| nemo-guardrails | Serve guardrails for protected model serving. | nemoguardrails.trustyai.opendatahub.io | — | complete |
| trustyai-service | Serve the TrustyAI service and its explainability APIs. | trustyaiservices.trustyai.opendatahub.io | — | complete |

**Provides** (management + component APIs): evalhubs.trustyai.opendatahub.io, lmevaljobs.trustyai.opendatahub.io, nemoguardrails.trustyai.opendatahub.io, trustyais.components.platform.opendatahub.io, trustyaiservices.trustyai.opendatahub.io

**Consumes**: destinationrules.networking.istio.io, inferenceservices.serving.kserve.io, virtualservices.networking.istio.io

**Webhooks** (compact interception records):

- none established (all applicable install paths examined).

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_EVAL_HUB_IMAGE`, `RELATED_IMAGE_ODH_EVAL_HUB_INSPECTAI_IMAGE`, `RELATED_IMAGE_ODH_EVAL_HUB_LIGHTEVAL_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_PYTHON_312_IMAGE`, `RELATED_IMAGE_ODH_TA_LMES_DRIVER_IMAGE`, `RELATED_IMAGE_ODH_TA_LMES_JOB_IMAGE`, `RELATED_IMAGE_ODH_TRUSTYAI_GARAK_LLS_PROVIDER_DSP_IMAGE`, `RELATED_IMAGE_ODH_TRUSTYAI_MODULE_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_TRUSTYAI_NEMO_GUARDRAILS_SERVER_IMAGE`, `RELATED_IMAGE_ODH_TRUSTYAI_SERVICE_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_TRUSTYAI_SERVICE_PY_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **complete**, images **complete**.

### workbenches

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | webhook serving certificates where the OpenShift service CA is unavailable (TLS auto-detect falls back to cert-manager) |

Components (functional):

| Component | Purpose | Provides | Condition | Provides coverage |
|---|---|---|---|---|
| notebook-controller | Reconcile Notebook workbenches and their images. | notebooks.kubeflow.org | — | complete |
| workspaces-controller | Reconcile Workspace and WorkspaceKind resources. | workspacekinds.kubeflow.org, workspaces.kubeflow.org | workbenchesV2 submodule Managed (default Removed; CRDs stay installed while disabled). | complete |

**Provides** (management + component APIs): notebooks.kubeflow.org, workbenches.components.platform.opendatahub.io, workspacekinds.kubeflow.org, workspaces.kubeflow.org

**Consumes**: apiservers.config.openshift.io, hardwareprofiles.infrastructure.opendatahub.io, imagestreams.image.openshift.io

**Webhooks** (compact interception records):

- *mutating* — intercepts `notebooks.kubeflow.org`; targets `notebooks.kubeflow.org` — Apply annotation-selected hardware profiles and inject connection envFrom into Notebooks.
- *validating* — intercepts `workspacekinds.kubeflow.org`; targets `workspacekinds.kubeflow.org` — *unresolved (handler source not in the studied sources)*
- *validating* — intercepts `workspaces.kubeflow.org`; targets `workspaces.kubeflow.org` — *unresolved (handler source not in the studied sources)*

**Images** (`RELATED_IMAGE_*` inputs actually consumed):
`RELATED_IMAGE_ODH_KF_NOTEBOOK_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE`, `RELATED_IMAGE_ODH_NOTEBOOK_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_PIPELINE_RUNTIME_DATASCIENCE_CPU_PY312_IMAGE`, `RELATED_IMAGE_ODH_PIPELINE_RUNTIME_MINIMAL_CPU_PY312_IMAGE`, `RELATED_IMAGE_ODH_PIPELINE_RUNTIME_PYTORCH_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_PIPELINE_RUNTIME_PYTORCH_LLMCOMPRESSOR_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_PIPELINE_RUNTIME_TENSORFLOW_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCHES_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCHES_OPERATOR_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_CODESERVER_DATASCIENCE_CPU_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_CODESERVER_MINIMAL_CPU_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_DATASCIENCE_CPU_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_MINIMAL_CPU_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_MINIMAL_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_MINIMAL_ROCM_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_PYTORCH_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_PYTORCH_LLMCOMPRESSOR_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_TENSORFLOW_CUDA_PY312_IMAGE`, `RELATED_IMAGE_ODH_WORKBENCH_JUPYTER_UNIVERSAL_CPU_PY312_IMAGE`

**Coverage**: components **complete**, provides **complete**, webhooks **partial**, images **complete** (webhooks partial — see local caveat).

## Local caveats

Short, module-local notes about prerequisites or capabilities that are real but not representable
as a YAML operator entry — no provenance, no deep research, just what a reader needs.

- **aigateway**: the maas-controller handler source is external (vendored operand manifests, unpinned fetch); its validating record keeps a null description at partial coverage.
- **dashboard**: The deprecated acceleratorprofiles/hardwareprofiles dashboard APIs have no established supplier in the studied sources, so they appear only as webhook targets; hardwareprofiles.infrastructure.opendatahub.io is platform-owned.
- **data**: DataRegistry is a workload capability without its own Kubernetes API in this repo.
- **kserve**: the removed WVA/KEDA path is not listed; the model-controller handler source is external at the studied pins (pinned repo not locally available; fetch uses an unpinned branch), so three routed effects stay unresolved — a mutating InferenceGraph hook, a multi-target validating set (NIM accounts, InferenceGraph, InferenceService, LLMInferenceService), and the model-controller pods hook merged under the known predictor/kernel-cache description. The odh-model-controller child itself deploys unconditionally; spec.nim.managementState gates its NIM functionality, not its deployment.
- **kueue**: The in-tree integration dispatches no webhooks and owns no provided API: the Kueue APIs belong to the external kueue-operator dependency; the DSC spec supplies the toggle. No wrapper child is invented.
- **mcplifecycleoperator**: The MCP operand handler source is external; its validating record keeps a null description at partial coverage.
- **mlflowoperator**: No served admission webhook: the module path ships an API-server ValidatingAdmissionPolicy (Warn) on mlflows.opendatahub.io warning when SQL-backed trace rollups lack an explicit schedule/timezone. The vendored upstream mlflowconfigs.mlflow.kubeflow.org CRD is installed by the selected overlay and operated as the tracking server’s namespace artifact-override interface (watched by the deployed pod), so it is provided.
- **monitoring**: application-log forwarding consumes ClusterLogForwarder when present, but no install mechanism for the Cluster Logging Operator is established in the studied sources. Perses APIs are attributed to COO per its bundle.
- **ogx**: The legacy llamastackdistributions.llamastack.io CRD exists only for legacy-resource adoption and is not installed on the selected render.
- **ray**: The folded KubeRay operand renders without webhook components at this baseline; a default-with-webhooks variant exists but is not rendered.
- **trainer**: the chart declares cert-manager for the JobSet path while trainer source relies on service-CA wiring; kept as one conditional entry with the disagreement noted.
- **trustyai**: serverless KServe mode also needs Istio when Istio CRDs are present, but no supported OpenShift installation path for Istio is established.
- **workbenches**: Workspaces-controller records keep null descriptions: the pinned operand repo is not locally available; rules come from the same controller’s in-tree copy.
