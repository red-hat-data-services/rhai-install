# Platform-specific knowledge

Concrete findings from the 2026-12-15/16 survey of all 16 registered
modules. A future assessment should not re-derive these; verify them at
the current baseline and update if changed.

## The composite map

These are the subcomponent structures discovered during the survey.
Each module's actual complexity is often invisible from its module CR:

| Module | Subcomponents | Surprise |
| --- | --- | --- |
| AI Gateway | MaaS controller (tenants), batch-gateway operator, AI Grid operator, AI Gateway controller (Envoy/Kuadrant/Istio), metering | Looks like a singleton installer; actually manages user CRs across 38+ API groups |
| KServe | KServe controller (upstream), LLMISVC controller, odh-model-controller, node agents (localmodel, kernelcache) | The module wrapper itself earns a reconcile loop (Node/DRA watches for hardware-aware presets, preset self-heal) |
| Feast | Feast operator (upstream), dc-controller (DCH), Data Registry workload | Two distinct teardown protocols: DCH is fail-closed (fresh-token handshake); Feast-side is bounded (5-minute timeout) |
| TrustyAI | TAS (30s sibling reconciliation), LMES, EvalHub controller, NemoGuardrails | TAS does genuinely bespoke continuous work |
| Workbenches | notebook-controller (upstream kubeflow), admission webhooks | Webhooks check live user authority per-Notebook |
| MLflow | Tracking server, artifact server, namespace-RBAC controller, module wrapper | The operator earns nothing bespoke — all duties re-homable |

## The definitive examples

These are the clearest specimens for each pattern. Use them when
explaining the analysis to someone new:

- **Deployment-wrapper CRD**: `LLMBatchGateway` — spec mirrors Helm
  values; controller has `--batch-gateway-chart-path` args; admins
  create instances once; nothing else reads the CRD. Replace with
  Helm + Argo CD; delete the CRD.

- **CRD that earns its place**: `InferenceService` — "serve this model"
  hides predictor pods, routing, storage; data scientists create via
  dashboard (frequent, immediate); odh-model-controller and KEDA read
  it; status includes model-level readiness. The controller does
  runtime selection (vLLM/OVMS/MLServer) and complex derivation.

- **Thin wrapper that earns nothing**: MLflow's operator — renders from
  an embedded chart (which already exists standalone), runs migrations
  (chart README documents the manual runbook), rotates credentials
  (generic reloader pattern), wires routes (chart values), syncs RBAC
  (Git), publishes status (explicit config). Every duty has a generic
  home.

- **Wrapper that earns its loop**: KServe's module wrapper — watches
  Nodes and DRA ResourceSlices for hardware-aware preset rendering,
  self-heals deleted presets (deliberately outside ownerRef chain),
  manages 7 component bundles with per-component image maps and
  cert-manager parameters. Genuinely bespoke continuous work.

- **Cross-controller teardown protocol**: Feast's DCH removal — module
  writes a fresh `cleanup-request` UUID token; dc-controller must
  acknowledge that exact token, release finalizers on all user
  applications, and stop; only then does the module foreground-delete
  the controller. User CRDs, namespaces, credentials, and data are
  always kept. An incompatible dc-controller never completes removal
  (fail-closed; no timeout force-deletes).

## The upstream/RHAI-only roster

| Component | Upstream repo | Community | RHAI relationship | Divergence cost |
| --- | --- | --- | --- | --- |
| KServe controller | kserve/kserve | ★6.3k | opendatahub-io/kserve IS a fork (wrapper + controllers in one repo) | **High** — active community |
| Feast operator | feast-dev/feast | ★7.4k | feast-module-operator wraps it (NOT a fork of feast) | **High** — active community |
| MLflow server | mlflow/mlflow | ★29k | mlflow-operator wraps it (NOT a fork of mlflow) | **High** — very active community |
| Notebook controller | kubeflow ecosystem | Kubeflow | workbenches-operator wraps it (NOT a fork) | **High** — Kubeflow ecosystem |
| TrainJob controller | kubeflow/trainer | ★2.3k, 1.2k forks | opendatahub-io/trainer IS a fork | **High** — active community |
| kuberay (Ray) | kuberay-project/kuberay | ★2.8k | ray-module-operator wraps it (NOT a fork) | **High** — active community |
| Spark operator | kubeflow/spark-operator | ★3.2k, 1.6k forks | opendatahub-io/spark-operator IS a fork | **High** — active community |
| OGX | ogx-ai/ogx-k8s-operator | ★29, 62 forks | opendatahub-io/ogx-k8s-operator IS a fork | **Modest** — small community |
| TrustyAI | trustyai-explainability/... | ★16 | opendatahub-io IS a fork; TAS/EvalHub are RHAI additions | **Low** — tiny community |
| Database Service | opendatahub-io/opendatahub-db-operator | ★1 | rhai-db-operator IS a fork (of a ★1 repo) | **Negligible** — effectively RHAI-only |
| odh-model-controller | — | ★13 | **RHAI-only companion** to KServe | **Zero** — no upstream |
| Dashboard | — | ★63 | **RHAI-only application** | **Zero** — no upstream |
| AI Gateway (5 sub) | — | ★14 | **RHAI-only** | **Zero** — no upstream |
| MCP Lifecycle | — | ★0 | **RHAI-only** | **Zero** — no upstream |
| Monitoring | — | ★11 | **RHAI-only** | **Zero** — no upstream |

## The database inventory

Seven components carry their own database templates. All can
consolidate onto a shared singleton PostgreSQL chart:

| Component | Engine | Current templates |
| --- | --- | --- |
| Model Registry Catalog | PostgreSQL | 10+ YAML templates |
| AI Pipelines (DSPA) | MariaDB | Per-DSPA templates |
| Data Connect Hub | PostgreSQL | Admin-provisioned external |
| MLflow | User-provided | External (chart requires it) |
| Dashboard | PostgreSQL | Creates DB Secrets + certificates |
| AI Gateway batch | PostgreSQL | Batch state |
| Feast metadata | Configurable | Redis/PostgreSQL |

## The platform operator's value-projection surface

These are the specific values the platform operator projects into
module CRs and operator Deployments today. When it retires, each
needs a named home:

| Value | Consumers | Target home |
| --- | --- | --- |
| Gateway domain (from GatewayConfig.status) | aihub, dashboard, mlflow, workbenches | Owning component writes well-known ConfigMap |
| OIDC issuer URL | feast, workbenches | Static ConfigMap in Git |
| Platform version | all modules (handshake) | CLI-resolved at install time |
| `odh-trusted-ca-bundle` | kserve, aihub, mlflow, DSP, trustyai, dashboard, workbenches | cert-manager trust-manager |
| Applications namespace | all modules | Static ConfigMap in Git |
| `RELATED_IMAGE_*` | all modules | CLI-resolved into chart values |
| `spec.components` demand snapshot | dashboard (ENABLED_APPS) | Dies with DSC; static config |

## The inventory soundness findings

These specific conflicts were found between the dependency catalog and
current source during the survey. They remain unresolved:

- Feast's `consumes: []` in the dependency catalog **conflicts** with
  the deployed feast-operator listing MLflow CRs (`mlflow_discover.go`).
- The repo-map `feastoperator (data)` verdict `chart-direct` is **stale**
  at its rhoai-3.6 ref (current module adds DCH capability machinery).
- The module-operator-inventory claim "no periodic requeue" for the
  Feast module **conflicts** with the current 5-minute default requeue.
- The old claim that MLflow does "no runtime-event handling"
  **conflicts** with `SetupWithManager` registering extensive watches.

## The verdict distribution (as of 2026-12-16)

| Verdict | Count | Components |
| --- | --- | --- |
| Component-specific controller remains | 11 | KServe, Feast, Workbenches, Trainer, Ray, Spark, TrustyAI, Database Service, AI Gateway, OGX, Monitoring |
| Chart + lifecycle automation | 2 | Dashboard, AI Pipelines |
| Undetermined | 3 | MLflow (rotation-companion POC), Model Registry (activation containment + TLS reaction), MCP Lifecycle (reconcile internals) |
