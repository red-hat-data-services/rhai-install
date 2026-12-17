# Fixture: disposal mechanism test (synthetic)

Three subcomponents to classify. Facts are complete for each case.

## Case A — batch-scoring operator ("scorer")

A controller that reconciles `BatchScoreConfigs.scoring.example.com` CRs.
The CRD spec contains: API server port, S3 bucket/region, queue names
(Redis/SQL), model-to-pool mappings, concurrency gating parameters, GC
interval, TLS config. All pure configuration — no domain derivation.
The controller's manager has `--chart-path=/charts/batch-stack` and
`--async-chart-path=/charts/async-processor` args; it renders Helm
charts per CR and applies the resulting Deployments/Services.
Admins create one instance per team, typically once; they rarely
create new instances at runtime.

## Case B — upstream Ray operator ("kuberay")

An upstream project controller (from kuberay/kuberay) that reconciles
user-created `RayCluster` and `RayJob` CRs. Users create clusters
frequently through a notebook UI. The controller derives head/worker
pods, services, and ingress config from cluster specs. It ships its
own Helm chart upstream.

## Case C — platform companion ("companion")

A platform-owned controller that watches user-created
`InferenceService` CRs (from an upstream serving controller) and:
creates OpenShift Routes with TLS from ISVC specs; configures KEDA
autoscaling based on ISVC annotations; syncs registered models to a
Model Registry; watches Secrets and CA-bundle ConfigMaps and
re-reconciles affected services on rotation. This is domain
derivation — the companion derives resources that go beyond
parameter extraction and template rendering.
