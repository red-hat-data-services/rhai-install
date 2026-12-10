# Component dependencies and APIs

Research input for a future Red Hat AI installer: dependency **definitions**, accelerator
prerequisites, and per-component flat dependency lists plus directly consumed external APIs.
Not an installable release catalog.

Legend:

- **platform** defines the multiply-used dependencies once; a component references them by
  `name` with its own requirement/condition and may use **any** mechanism (`olm`/`helm`) the
  definition offers — the mechanisms are alternatives, install exactly one. `olm` version is the
  OLM channel; `helm` version is the chart version (never the appVersion). A platform definition
  is **not** mandatory for every component.
- **accelerators** are cross-cutting GPU prerequisites, active under the stated condition for
  applicable workloads on every component; NFD is a flat sibling required by the NVIDIA GPU operator.
- **components** lists flat, transitively complete dependencies (single-consumer operators stay
  inline with their refs and provided APIs) and `consumes`, the exact external CRDs (plural.group)
  used directly by the component or its folded operands — its own APIs, built-ins and APIs used
  only by its dependencies are excluded. Some consumed APIs (e.g. Prometheus-family or ClusterLogForwarder)
  have no dependency definition here because no install path is established; the COO
  Perses CRDs are a documented exception — the COO bundle installs the Perses
  CRDs (`perses`, `persesdashboards`, `persesdatasources.perses.dev`).

Studied at RHOAI `rhoai-3.7-ea.1` development snapshots and the GitOps charts (`main`, integrated pin, XKS `3.6.0`).

## Platform

| Operator | Refs | Provides |
|---|---|---|
| cert-manager | `olm`: openshift-cert-manager-operator @ stable-v1 · `helm`: cert-manager-operator @ 1.1.0 | certificaterequests.cert-manager.io, certificates.cert-manager.io, clusterissuers.cert-manager.io, issuers.cert-manager.io |
| cluster-observability-operator | `olm`: cluster-observability-operator @ stable | monitoringstacks.monitoring.rhobs, perses.perses.dev, persesdashboards.perses.dev, persesdatasources.perses.dev, thanosqueriers.monitoring.rhobs |
| gateway-api | `helm`: gateway-api @ 1.4.0 | gatewayclasses.gateway.networking.k8s.io, gateways.gateway.networking.k8s.io, httproutes.gateway.networking.k8s.io, referencegrants.gateway.networking.k8s.io |
| job-set | `olm`: job-set @ stable-v1.0 | jobsetoperators.operator.openshift.io, jobsets.jobset.x-k8s.io |
| lws | `olm`: leader-worker-set @ stable-v1.0 | leaderworkersetoperators.operator.openshift.io, leaderworkersets.leaderworkerset.x-k8s.io |
| opentelemetry-product | `olm`: opentelemetry-product @ stable | instrumentations.opentelemetry.io, opentelemetrycollectors.opentelemetry.io |
| rhcl | `olm`: rhcl-operator @ stable | authorinos.operator.authorino.kuadrant.io, authpolicies.kuadrant.io, kuadrants.kuadrant.io, telemetrypolicies.extensions.kuadrant.io |

## Accelerators

Cross-cutting accelerator prerequisites for every component under the stated conditions.

| Operator | Refs | Provides | Requirement | Condition |
|---|---|---|---|---|
| nvidia-gpu-operator | `olm`: gpu-operator-certified @ v25.10 | clusterpolicies.nvidia.com | conditional | any NVIDIA GPU-enabled workload (GPU model serving, training, distributed inference, notebooks, pipelines) |
| nfd | `olm`: nfd @ stable | nodefeaturediscoveries.nfd.openshift.io | conditional | NVIDIA GPU hardware; required by the NVIDIA GPU operator |

Only NVIDIA hardware is covered: device plugins for other accelerators (Intel Gaudi, AMD
ROCm, IBM Spyre) have no established installation mechanism in the studied sources.

## Components

### AI Gateway (incl. MaaS, batch gateway, AI Grid)

| Operator | Requirement | Condition |
|---|---|---|
| rhcl | conditional | MaaS/batch gateway AuthPolicy enforcement |
| lws | conditional | MaaS profile activates the LeaderWorkerSet dependency; LWS backs multi-node MaaS workloads |
| cert-manager | conditional | MaaS/batch gateway PKI on non-OpenShift Kubernetes (XKS), or the chart-declared dependency path of the RHCL/LWS installs |
| gateway-api | conditional | Gateway API CRDs on non-OpenShift Kubernetes, installed by the XKS cloud manager |
| cluster-observability-operator | conditional | observability stack present (ServiceMonitor/Perses dashboards) |
| opentelemetry-product | conditional | Cluster Observability Operator installed via the chart dependency path, which declares OpenTelemetry |

**Consumes**: gatewayclasses.gateway.networking.k8s.io, gateways.gateway.networking.k8s.io

### AI Hub / Model Registry + Catalog

No external operator dependency established at the studied commits.

**Consumes**: imagestreams.image.openshift.io

### AI Pipelines (incl. DSPA, Argo, ML Metadata)

No external operator dependency established at the studied commits.

**Consumes**: none directly established

### Dashboard (incl. MaaS Portal)

| Operator | Requirement | Condition |
|---|---|---|
| cluster-observability-operator | conditional | observability dashboards enabled (the dashboard lists/deletes PersesDashboards and reports ObservabilityAvailable=False without the CRD) |
| opentelemetry-product | conditional | Cluster Observability Operator installed via the chart dependency path, which declares OpenTelemetry |

**Consumes**: persesdashboards.perses.dev, routes.route.openshift.io, subscriptions.operators.coreos.com

### Data (Feast/Feature Store, Data Registry, Data Connect Hub)

No external operator dependency established at the studied commits.

**Consumes**: none directly established

### DatabaseService (rhai-db)

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | required | internal PostgreSQL provider TLS; the operator creates Issuer/Certificate resources |

**Consumes**: certificates.cert-manager.io, issuers.cert-manager.io

### KServe (incl. model controller, local model cache, Model Express)

| Operator | Requirement | Condition |
|---|---|---|
| rhcl | conditional | components.kserve.dependencies.rhcl: MaaS/gateway AuthPolicy and OCSF audit enforcement |
| lws | conditional | WideEP multi-node LLMInferenceService deployments (leaderWorkerSet dependency) |
| job-set | conditional | chart profile enables the JobSet dependency (default profile: enabled) |
| cert-manager | conditional | non-OpenShift Kubernetes (XKS) certificate path, or the chart-declared dependency path for LWS/JobSet/RHCL installs |
| sail-operator (inline) | conditional | XKS inference gateway through Istio; the cloud manager installs the Sail operator |
| gateway-api | conditional | XKS Gateway API CRDs, installed by the cloud manager |
| cluster-observability-operator | conditional | Perses observability dashboards for KServe |
| opentelemetry-product | conditional | Cluster Observability Operator installed via the chart dependency path, which declares OpenTelemetry |

Inline definitions (single consumer):

- **sail-operator** — `helm`: sail-operator @ 1.0.0 — provides: destinationrules.networking.istio.io, envoyfilters.networking.istio.io, gateways.networking.istio.io, telemetries.telemetry.istio.io, virtualservices.networking.istio.io

**Consumes**: certificates.cert-manager.io, gateways.gateway.networking.k8s.io, httproutes.gateway.networking.k8s.io, issuers.cert-manager.io, leaderworkersets.leaderworkerset.x-k8s.io, persesdashboards.perses.dev

### Kueue platform integration

| Operator | Requirement | Condition |
|---|---|---|
| kueue-operator (inline) | required | Kueue integration enabled (Managed/Unmanaged) |
| cert-manager | conditional | chart-declared dependency when the chart installs the Kueue operator |

Inline definitions (single consumer):

- **kueue-operator** — `olm`: kueue-operator @ stable-v1.5 — provides: clusterqueues.kueue.x-k8s.io, kueues.kueue.openshift.io, localqueues.kueue.x-k8s.io, resourceflavors.kueue.x-k8s.io

**Consumes**: clusterqueues.kueue.x-k8s.io, kueues.kueue.openshift.io, localqueues.kueue.x-k8s.io, resourceflavors.kueue.x-k8s.io

### MCP Lifecycle (incl. MCP Lifecycle Operator operand)

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | required | MCP operand webhook/serving PKI (the operand ships Certificate/Issuer resources) |
| rhcl | conditional | Kuadrant/Authorino-protected MCPServer exposure |

**Consumes**: certificates.cert-manager.io, httproutes.gateway.networking.k8s.io, issuers.cert-manager.io

### MLflow (incl. tracking server)

No external operator dependency established at the studied commits.

**Consumes**: httproutes.gateway.networking.k8s.io

### Monitoring (DSCI)

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | required | webhook serving certificate and TargetAllocator mTLS (chart always creates cert-manager resources) |
| cluster-observability-operator | conditional | metrics storage enabled (MonitoringStack/ThanosQuerier) |
| opentelemetry-product | conditional | metrics or traces configured (collector pipeline); also required by COO and Tempo paths |
| tempo (inline) | conditional | traces storage enabled |
| loki (inline) | conditional | logs or usage-logs storage enabled |

Inline definitions (single consumer):

- **tempo** — `olm`: tempo-product @ stable — provides: tempomonolithics.tempo.grafana.com, tempostacks.tempo.grafana.com
- **loki** — `olm`: loki-operator @ stable-6.5 — provides: lokistacks.loki.grafana.com

**Consumes**: certificates.cert-manager.io, clusterlogforwarders.observability.openshift.io, instrumentations.opentelemetry.io, issuers.cert-manager.io, lokistacks.loki.grafana.com, monitoringstacks.monitoring.rhobs, opentelemetrycollectors.opentelemetry.io, perses.perses.dev, persesdashboards.perses.dev, persesdatasources.perses.dev, prometheusrules.monitoring.coreos.com, routes.route.openshift.io, servicemonitors.monitoring.coreos.com, tempomonolithics.tempo.grafana.com, tempostacks.tempo.grafana.com, thanosqueriers.monitoring.rhobs

### Open GenAI Stack (OGX)

No external operator dependency established at the studied commits.

**Consumes**: none directly established

### Ray

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | module renders cert-manager Issuer/Certificate resources (the RHOAI OpenShift overlay does by default) |

**Consumes**: certificates.cert-manager.io, issuers.cert-manager.io

### Spark Operator

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | optional | opt-in --enable-cert-manager webhook PKI |

**Consumes**: none directly established

### Trainer (Kubeflow Trainer v2, incl. JobSet scheduling)

| Operator | Requirement | Condition |
|---|---|---|
| job-set | required | TrainJob scheduling uses the JobSet API |
| cert-manager | conditional | chart-declared dependency path of the JobSet installation (trainer source relies on service CA/OLM certificate wiring) |

**Consumes**: jobsets.jobset.x-k8s.io

### TrustyAI (incl. service operator, TAS, EvalHub, guardrails/evaluation workloads)

| Operator | Requirement | Condition |
|---|---|---|
| mariadb-operator (inline) | optional | TrustyAI Service database storage mode |

Inline definitions (single consumer):

- **mariadb-operator** — `olm`: mariadb-operator @ alpha — provides: mariadbs.k8s.mariadb.com

**Consumes**: destinationrules.networking.istio.io, inferenceservices.serving.kserve.io, virtualservices.networking.istio.io

### Workbenches (incl. notebook/Workspace operands and admission webhooks)

| Operator | Requirement | Condition |
|---|---|---|
| cert-manager | conditional | webhook serving certificates where the OpenShift service CA is unavailable (TLS auto-detect falls back to cert-manager) |

**Consumes**: apiservers.config.openshift.io, hardwareprofiles.infrastructure.opendatahub.io, imagestreams.image.openshift.io

## Local caveats

Short, component-local notes about prerequisites that are real but not representable
as a YAML operator entry — no provenance, no deep research, just what a reader needs.

- **monitoring**: application-log forwarding consumes `clusterlogforwarders.observability.openshift.io` (Cluster
  Logging Operator) when present, but no install mechanism for that operator is established in the studied
  sources. Perses APIs are attributed to the Cluster Observability Operator per Red Hat documentation: its
  bundle installs the perses-operator and the Perses CRDs.
- **trustyai**: serverless KServe mode also needs Istio (VirtualService/DestinationRule redirects) when Istio CRDs
  are present, but no supported OpenShift installation path for Istio is established in the studied sources.
- **kserve**: the old Workload Variant Autoscaler/KEDA path is removed in the studied snapshots and is not listed.
- **trainer**: the chart declares `cert-manager` for the JobSet path while the trainer source relies on service-CA
  certificate wiring; kept as one conditional entry with the disagreement noted here.
