# Fixture: CRD value evaluation (synthetic)

Four CRDs to evaluate. Facts are complete.

## A — BatchScoreConfig

Spec contains: API server port, S3 bucket/region/endpoint, Redis/SQL
queue names, model-to-pool mappings, concurrency gate parameters, GC
interval, TLS config. All pure configuration — 1:1 mapping to Helm
values. The controller renders Helm charts per CR (has --chart-path
args). Admins create one instance per team, typically once. No other
controller, dashboard, or service reads this CRD. Status reports
pod readiness (Deployment replicas).

## B — InferenceService

Spec contains: model URI, runtime type (vLLM/OVMS/MLServer), resource
requirements, scaling config. The user says "serve this model with this
runtime" — the controller derives predictor pods, storage initializers,
routers, network policies, and routing configuration. Data scientists
create instances through the dashboard (end users, frequent, immediate
feedback expected). Other controllers (odh-model-controller) read these
CRs to add platform features (routes, metrics, KEDA). The dashboard
lists them. Status includes model-level readiness ("model is loaded
and serving").

## C — PipelineStack

Spec contains: database configuration (MariaDB/external), object store
configuration (MinIO/external), API server settings, Argo settings,
MLflow integration config. The controller renders 10+ Go templates
(API server, persistence agent, scheduled workflow, Argo controller,
MLMD, database, object store) per CR. Admins create instances (one per
project). The dashboard reads the CR status to show pipeline health.
Health checks gate the deployment on database and object-store
connectivity.

## D — Notebook

Spec contains: image name, resource size, GPU config, environment
variables, volumes. The user says "give me a Jupyter notebook" — the
controller derives pod spec, volume mounts, service, and route. End
users (data scientists) create instances frequently through the
dashboard. Admission webhooks check the user's live authority (RBAC)
at creation time. The dashboard lists notebooks and shows their status.
