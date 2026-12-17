---
component: mlflow
title: MLflow operator assessment
assessment_status: complete
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: undetermined
confidence: medium
evidence_basis: source-and-static-render
---

# MLflow operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-15, rechecked 2026-12-16). Source analysis and static chart renders
only — nothing was deployed, and nothing here approves removing features.

## What this component does

MLflow is the platform's experiment tracker. While a training job runs,
data scientists use the MLflow client (or the web UI) to log experiments,
runs, metrics, and model versions, and to compare them afterwards. The
platform runs **one shared MLflow server per cluster**. A namespace that is
labeled as an MLflow workspace shows up inside MLflow, and who may do what
in each workspace is decided by ordinary Kubernetes permissions — the
server checks each request against the API server using the caller's own
token. Experiment data lives in a database the administrator provides
(PostgreSQL/MySQL); artifacts such as model files go to object storage or a
volume. The server is built from the platform's MLflow fork plus two
plugins (a Kubernetes workspace provider and a per-request authorization
check) that are installed inside the server image.

## How it works

1. When the platform enables the MLflow module, it deploys a small operator
   and hands it a module resource carrying the gateway address.
2. The operator deploys the MLflow server from a Helm chart embedded in its
   own repository — the tracking server, an optional artifact server, and
   CronJobs that garbage-collect deleted runs, roll up traces, and archive
   them. It connects the server to the platform gateway (users reach it at
   `/mlflow`) with certificates issued by OpenShift, and adds a menu entry
   to the OpenShift console.
3. A data scientist points the MLflow client at `/mlflow` and logs
   experiments. The server writes metadata to the database and artifacts to
   the configured storage. The workspace plugin lists labeled namespaces,
   and the authorization plugin checks each request.
4. On upgrade: the new server version may need a database schema change.
   The operator stops the servers first, waits for the scheduled jobs to
   finish, runs the migration, and only then rolls the new version out. If
   a migration fails terminally, it keeps the servers stopped until an
   administrator explicitly retries.
5. On removal: deleting the MLflow resource cascades cleanup to everything
   the operator created; the module resource refuses deletion while a
   server instance still exists.

## Why it has an operator

Six jobs, each with a reason somebody must do it:

- **Deploy the server and its routes** — the chart already renders these.
- **Run schema migrations safely** — a migration against a live server can
  corrupt data; the stop-drain-migrate-rollout sequence is the operator's.
- **Restart the server when credentials change** — the server reads its
  database password from an environment variable and opens connections once
  at startup, so a rotated password needs a restart to take effect.
- **React to certificate and trust changes** — same restart problem, plus
  mounting/unmounting the platform's shared CA bundle.
- **Keep group access in sync** — the operator reads the platform's Auth
  resource and grants the listed groups view/edit rights in every labeled
  workspace; the dashboard edits those groups live.
- **Publish its address** — the operator writes the server's in-cluster and
  public URLs into the MLflow resource, which Data Science Pipelines and
  Feast read to find the tracker automatically.

The last piece people often misattribute: per-request authorization is not
the operator's work at all — it runs inside the server.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| Deploy server, routes, CronJobs | operator's chart | chart alone | already renders the workload |
| Safe schema migrations | operator | installer/upgrade tooling | the chart's README documents the manual steps; no tool exists yet |
| Restart on credential change | operator | shared restart helper | proposed, not demonstrated on this server |
| Group access sync | operator | plain role bindings in Git | breaks the dashboard's live group editing unless that flow moves too |
| Publish address for DSP/Feast | operator status | explicit URLs in config | consumers already support explicit endpoints |

So the target is **no MLflow-specific controller**: chart + installer
stages + a generic restart helper + Git-managed role bindings + explicit
endpoints. Every one of those replacements exists as a proposal or a
generic pattern, but none has been validated on this workload — which is
why the formal verdict stays **undetermined**.

## Conclusion and open questions

**Does the chart alone suffice today?** No — it renders the workload but
deliberately performs none of the other five jobs (its own README says
migrations are operator-only).

**Could the operator go?** Plausibly, after: a restart helper is proven
equivalent, migration orchestration lands in installer tooling, routes/TLS
become chart values, group access moves to Git (a product decision, because
the dashboard currently edits groups live), and DSP/Feast switch to
explicit endpoints. Until then: **undetermined**, with chart + shared
runtime as the proposed target. An incomplete replacement risks stale
credentials, corrupted schemas during upgrades, or users losing group-based
access. One further blocker is architectural: running independent MLflow
instances in different namespaces is impossible today — the custom resource
is a singleton by validation, and two installs would fight over the
same-named cluster role. Confidence is medium: behavior is well established
from source; the unproven items are listed in the appendix.

**Upstream relationship**: MLflow server: mlflow/mlflow ★29k; plugins: kubeflow/mlflow-integration.
mlflow-operator (module wrapper) — NOT a fork; RHAI-only thin wrapper.
The upstream server (★29k) is the product, deployed via its own chart. The RHAI module wrapper is a thin, re-homable indirection layer with zero divergence cost.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — latest-development sources, default RHOAI profile

- Sources: OP `red-hat-data-services/mlflow-operator@664ca544…` (chart
  `charts/mlflow` v0.1.0); UP `d782d648…` content-identical under
  `api/`, `internal/`, `charts/` (`config/samples/trace_analytics_
  prepopulation_job.yaml` differs); RUNTIME `red-hat-data-services/mlflow@
  e35bd6a…`; PLUGIN `kubeflow/mlflow-integration@v2.1.1` (`9694e137`,
  pinned by RUNTIME's `requirements/konflux-pypi.in`); consumers at
  platform pins: DSP `695325e…`, TRUSTYAI `4f25a6e…`, FEAST `64dc328…`
  (observed 2026-12-15).
- Capabilities/profile: module controller and namespace RBAC enabled in
  shipped overlays; artifact server and maintenance jobs configurable.
- Bounds: not a qualified release; mutable image tags prove no bytes;
  consumers pinned at different snapshots than the operator.
- Chart-only today: not-equivalent; Replacement: undetermined; Confidence:
  medium.

Projection: rotation's only candidate owner (a generic restart helper) is
an unverified proposal ⇒ undetermined per the aggregation rule. Alternative
charts exist (PLUGIN's Istio-based chart; RUNTIME's `charts/`) but were not
assessed as comparators.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| OP | controllers, chart, CRDs, RBAC | `664ca544` full read |
| UP | code-identity vs OP | recursive diff of `api/ internal/ charts/` |
| PLATFORM | module handler, gates, image injection | `handler.go:47-69,86-123` |
| RUNTIME | plugin pinning, packaging | `Dockerfile.konflux`, requirements |
| PLUGIN | workspace + auth plugins | `workspace_plugin/`, `auth/` |
| DSP | MLflow discovery | `dspipeline_controller.go:131-199` |
| FEAST | MLflow discovery | `mlflow_discover.go:44-100` |
| TRUSTYAI | endpoint/CA/token integration | `evalhub/{configmap,deployment}.go` |

Boundary: one logical component — module wrapper, domain controllers
(`MLflow`, namespace-RBAC), runtime (RUNTIME+PLUGIN). The umbrella platform
operator is context only. Its own integration pin (`rhoai-3.7-ea.1@
920c856…`) is older and not the baseline.

Inventory soundness: `dependencies.yaml` `modules.mlflowoperator` and its
Markdown projection confirmed against source (composition, APIs, images;
`webhooks: []` consistent with the Warn-only admission policy); repo-map
`chart-with-rehoming` verdict marked stale at its rhoai-3.6 ref; the old
module-inventory "no runtime-event handling" claim conflicts with
`SetupWithManager` and is overruled by code.

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |
| `MLflow` CRD | cluster; instances singleton by CEL (`metadata.name == 'mlflow'`) | one per cluster by construction |
| `MLflowOperator` CRD | cluster; singleton `default-mlflowoperator` | wrapper; dies with the platform |
| `MLflowConfig` CRD | cluster definition; **namespaced** instances (name forced `mlflow`) | runtime-read by the server; 404-tolerant |
| operand workloads | target namespace | suffixed by `resourceSuffix` — including the PVC and ServiceMonitor |
| server ClusterRole/Binding `mlflow` | cluster-wide | **static name, deliberately unsuffixed** |
| GC ClusterRole/Binding `mlflow-gc{{suffix}}` | cluster-wide | suffixed |
| group RoleBindings | labeled namespaces | bind aggregate ClusterRoles; owned by the MLflow CR |
| HTTPRoutes + ConsoleLink | target namespace / cluster | gateway parentRef hardcoded `openshift-ingress` |

Notes: dual static renders (`--namespace mlflow-a/-b`, `resourceSuffix=-b`)
showed exactly two cross-release name collisions — the server
ClusterRole/Binding. The operator's cache is namespace-scoped
(`cmd/main.go:370-376`); ConsoleLink presence doubles as the OpenShift
detection signal (`mlflow_controller.go:408`).

### Component interactions and lifecycle ordering

| From → to | What is exchanged | Why it matters |
| --- | --- | --- |
| platform handler → module CR → operator config | gateway domain, images, section title | server reconcile gated on module Ready; module deletion blocked while instances exist |
| operator → MLflow status → DSP/Feast | in-cluster and public URLs, conditions, version | DSP reads the CR named `mlflow` (cache-bypassed, TTL); Feast takes first Ready CR |
| Auth CR → operator → RoleBindings | allowed/admin groups | live edits by the dashboard flow through here |
| referenced Secrets/ConfigMaps → operator → rollout | resource-version stamps into pod annotations | env re-resolves only on restart |
| operator → migration job → servers/CronJobs | stop → drain → migrate → roll out | terminal failures sticky until `force-migrate` |
| platform CA bundle → operator → volume topology | mount/unmount + merge sidecar | existence watch conditions the render |
| EvalHub → server deployment | merged CA bundle, projected token, workspace env | no CR read; convention-based |

Protocol note (migration): trigger = version delta, `Always` mode, or the
force annotation; scale both metadata-connected Deployments to zero (the
split artifact server included), suspend and drain the trace-rollup
CronJob, run the job with typed exit codes (10 version mismatch terminal …
15 retryable), success recorded only after the rollout is Ready; read
replica neutralized. Evidence: `migration.go:821-1150`,
`assets/mlflow_db_migrate.py`.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Render/apply workloads | operator | rendering | chart render + SSA with owner refs |
| Validate split-artifact Secrets | operator | rendering gate | resolves Secret contents before any mutation |
| Drift repair | operator | reconciliation | `Owns` watches restore managed objects |
| Rotation rollouts | operator | reconciliation | Secret/ConfigMap/CA watches → annotation rollout |
| Migrations | operator | lifecycle-procedure | protocol above |
| Routes/console | operator | rendering | HTTPRoute rules + ConsoleLink, availability-gated |
| Group access | operator | reconciliation | RoleBindings per labeled namespace |
| Module handshake | module controller | lifecycle-procedure | status aggregation, protection finalizer |
| Status contract | operator | rendering + observation | URLs/conditions consumed by DSP/Feast |
| Request authorization | server plugins | application-runtime | per-request SSAR; never the operator's |
| Live config reads | server plugins | application-runtime | artifact-connection Secret, MLflowConfig overrides |

Per-duty notes (trigger/gates/evidence): drift and rotation watches are
registered in `SetupWithManager:649-736`; rotation stamps come from
`helm.go:225-243`; group bindings from `namespace_rbac_controller.go:135-276`
(roleRef mismatch ⇒ delete+recreate; owner refs to the MLflow CR);
status URLs from `status_urls.go`.

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| Drift repair | genuine (unowned mutations) | GitOps self-heal | implemented generic, needs GitOps |
| Rotation | genuine (env read-once; TLS loaded-once) | shared restart helper | proposal, unvalidated |
| Group access | contingent on live Auth-CR edits | Git-rendered bindings | proposal + product decision |
| Status contract | dissolves with explicit endpoints | config + health-gated ordering | consumers support it today |
| Migrations | genuine procedure | installer CLI stage | proposal; chart README documents the runbook |

### Lifecycle, security and integration contracts

- Migration/failure/recovery: protocol above; sticky terminal failure;
  Helm rollback never reverses schema changes; the PLUGIN chart's
  pre-upgrade hook migrates **without** quiescing — a regression, not an
  equivalent.
- Secrets/trust: four channels — env (start-only), volumes (kubelet
  refreshes; TLS still needs restart because uvicorn loads certs at process
  start), runtime API reads (restart-free), CronJob env (self-healing).
  Under one profile (remote SQL, workload identity, no read replica) the
  env-injected secret set reduces to the backend URI credential —
  profile-specific, not universal. Bounded GitHub search found env
  ratified upstream (mlflow/mlflow#3122) and a rotation-restart bug
  elsewhere (#27979); not exhaustive, not proof of permanence.
- Authorization: SSAR against `mlflow.kubeflow.org` pseudo-resources lives
  in the runtime; aggregate roles extend standard cluster roles and are
  bound per-namespace — a visibility selector is not an authorization
  boundary; CRD removal does not remove the permission contract.
- Deletion/retention: CR deletion GCs everything via owner refs; PVC specs
  immutable-skipped on re-apply.

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |
| Gateway route (`/mlflow`) | any Gateway implementation | parameterize gateway name/namespace (hardcoded `openshift-ingress`) | artifacts route's 11 URL-rewrite rules are Gateway-API-specific; plain Ingress cannot express them portably |
| ConsoleLink | drop; dashboard owns the link | platform detection becomes an install-time flag | none |
| Serving certs | cert-manager | chart needs a TLS-strategy toggle | in-pod TLS serves kubernetes-auth end to end |
| Trusted CA names | trust-manager or same names | platform must publish `odh-trusted-ca-bundle` / `openshift-service-ca.crt` | consumers hardcode the names (EvalHub included) |
| TLS file mode / ciphers | fsGroup or 0644; leave ciphers unset | per-platform defaults | already chart values |
| ServiceMonitor | kube-prometheus-stack | none (already gated, `insecureSkipVerify` fallback) | name-contract caveat |

### Namespace version independence and ownership handoff

Blockers: singleton CEL + cluster-scoped CRD; the static
`ClusterRole/Binding mlflow`; cluster-wide aggregate user RBAC; consumer
discovery (DSP by name, Feast first-Ready); one canonical `/mlflow` path;
per-instance migration ownership. Data is **not** a blocker: backend and
registry URIs are per-instance; Alembic is per-database. Takeover is not
greenfield: operands carry SSA field ownership (`mlflow-operator` field
manager) and controller owner refs; a mixed install needs a designed
ownership migration. A fresh `helm install` proves nothing about it.

### Residual machinery and required changes

Retained today: the operator (all six jobs). Proposed target: chart +
shared restart helper + GitOps self-heal + installer migration stages +
Git-rendered bindings + explicit endpoints — all unverified. Required
changes: route/TLS/platform-flag chart work; fix `appVersion: 3.7.0` vs
`component_metadata.yaml: v3.17.0`; faithful port of the 11 rewrite rules
with a compatibility matrix over persisted `mlflow-artifacts:/` locations;
per-instance RBAC naming; consumer endpoint selection.

### Evidence gaps and next validation

Unexecuted checks, each with its settling stimulus:

- Restart-helper equivalence: rotate the backend URI Secret; expect rollout
  and re-resolution without stale connections.
- `optional: true` late-mount: does kubelet mount a previously-absent CA
  ConfigMap volume on appearance (would delete the existence watch)?
- Takeover rehearsal on a scratch cluster (owner refs, field managers).
- Concurrent plugin versions against one API (auth-rule tables are
  versioned per MLflow minor).
- Per-instance aggregate roles vs dashboard admin detection.
- Three-chart comparison: RUNTIME `charts/` (upstream official) vs embedded
  vs PLUGIN chart — separate task.

Performed checks (static only): dual `helm template` renders; UP/OP
recursive path diff; source reads across all eight repositories.
