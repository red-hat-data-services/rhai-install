---
component: aipipelines
title: Data Science Pipelines operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1]
chart_only_today: not-equivalent
replacement: chart-with-lifecycle-automation
confidence: medium
evidence_basis: source-only
---

# Data Science Pipelines operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-16). Source analysis only — nothing deployed, nothing approved.

## What this component does

Data Science Pipelines (DSP) lets data scientists build, run, and track
machine-learning pipelines — directed graphs of computation steps with
artifact tracking, using Kubeflow Pipelines v2 and Argo Workflows. A user
creates a `DataSciencePipelinesApplication` (DSPA) in their namespace;
the operator deploys the full pipeline stack for that instance: API
server, persistence agent, scheduled-workflow controller, Argo workflow
controller, MLMD metadata store, and optional MariaDB and MinIO.

## How it works

1. The platform enables the aipipelines module; the operator is deployed.
2. A user creates a DSPA custom resource in any namespace. The operator
   reconciles it: extracts parameters, validates against the cluster's TLS
   profile, checks database and object-store connectivity, and renders the
   full Kubeflow Pipelines v2 stack from Go templates with owner references.
3. Pipelines run as Argo Workflows; the API server tracks runs and
   artifacts; the persistence agent archives them.
4. On upgrade or parameter change, the operator re-renders and re-applies
   the stack. On deletion, owner references cascade cleanup.
5. The operator continuously health-checks the database and object store
   (periodic requeue, default interval configurable) and reacts to CA
   rotation and TLS-profile changes.

## Why it has an operator

- **React to user DSPA CRs** — users create pipeline applications at any
  time post-install in any namespace; the operator derives the entire
  stack from each request. No chart or one-time installer can do this.
- **Health checking** — the operator polls database and object-store
  connectivity and reports readiness on the DSPA status; failures gate
  the deployment.
- **MLflow endpoint discovery** — the operator reads the MLflow CR status
  to wire the MLflow tracking plugin into the pipeline API server.
- **TLS profile management** — fetches the cluster's TLS profile and
  configures pod-to-pod TLS accordingly.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| React to user DSPAs | operator | Argo CD Application per project (DSPA CR removed) | feasible (proposal) |
| Health-check DB/S3 | operator | none identified | gates readiness |
| MLflow discovery | operator | explicit endpoint config | consumer supports it |
| TLS profile fetch | operator | install-time flag | cluster can change post-install |
| Deploy the stack | operator (templates) | chart | no DSPA chart exists |

## Conclusion and open questions

**Verdict: chart + lifecycle automation.** Static configs are Argo CD-managed; no shared companion needed. The controller is doing template rendering + health-check gates, not complex domain derivation — the same pattern as MLflow. In the target model the DSPA CR disappears: each project gets one Argo CD Application created by the CLI or a pipeline, so no per-CR controller is needed — no shared CR-to-Helm companion is proposed. Today DSPAs are user-created at any time; moving installs to the per-project CLI/Argo CD path changes that workflow, which is an open product question. Health checks become CLI validation or Kubernetes probes; discovery becomes explicit config. The operator also carries
continuous health-check and rotation duties, which dissolve into probes
and CLI validation. Confidence medium: registration and watch surface
established from source; deep template and Argo integration internals
not read.

**Upstream relationship**: KFP v2 components: kubeflow/pipelines (deployed per-DSPA).
data-science-pipelines-operator — NOT a fork; RHAI-only template renderer.
The DSP operator is RHAI-only with zero divergence cost. The KFP v2 operand components are upstream but deployed as resources, not as controllers. The DSP operator itself is replaceable.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — latest-development sources (DSP
`red-hat-data-services/data-science-pipelines-operator@970eb27…`, observed
2026-12-16; PLATFORM handler from the local frozen set).
Chart-only today: not-equivalent; Replacement: chart-with-lifecycle-
automation; Confidence: medium.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| DSP | controller registration, watches, requeue patterns | `controllers/dspipeline_controller.go` |
| PLATFORM | module handler wiring | `internal/controller/modules/aipipelines/` |

Boundary: one logical component `aipipelines` — the operator that
reconciles user DSPA CRs. The operand (KFP v2 stack) is deployed per-DSPA.
The platform handler installs the operator.

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |
| `DataSciencePipelinesApplication` CRD | cluster; **namespaced, user-created** | the dynamic product surface |
| operand stack | per-DSPA namespace | owner-referenced to the DSPA |

Watches: `For(DSPA)`, `Owns` on Deployments, Secrets, ConfigMaps,
Services, SAs, PVCs, NetworkPolicies, RBAC, Routes; plus ConfigMap,
Pod, and Secret watch sources for CA/TLS rotation and readiness.
Periodic requeue for health checks (configurable interval).

### Component interactions and lifecycle ordering

| From → to | What is exchanged | Why it matters |
| --- | --- | --- |
| user → DSPA CR → operator | pipeline spec | operator derives the full stack |
| MLflow CR → operator | tracking endpoint | wired into the API server plugin config |
| CA ConfigMap → operator → re-render | trust bundle | pods need fresh CA on rotation |
| operator → health probes | DB/S3 connectivity | gates DSPA readiness |

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| React to user DSPAs | operator | reconciliation | **genuine** — full stack per user CR |
| Health-check DB/S3 | operator | reconciliation | periodic requeue, readiness gating |
| MLflow discovery | operator | rendering-adjacent | auto-wires the plugin |
| TLS profile management | operator | reconciliation | reacts to cluster TLS changes |
| CA rotation reaction | operator | reconciliation | re-renders on trust-bundle change |
| Deploy the stack | operator templates | rendering | Go templates per component |

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| React to user DSPAs | dissolves (DSPA CR removed; installs per project) | Argo CD Application per project + CLI | feasible |
| Health checking | dissolves with probes | init containers / CLI post-install validation | feasible |
| MLflow discovery | dissolves with explicit config | consumer endpoint | feasible candidate |
| TLS profile | genuine (cluster can change) | install-time flag | weaker alternative |

### Lifecycle, security and integration contracts

- Migration/failure/recovery: template-based deploy; health-check failures
  requeue with backoff; no DB schema orchestration at module level.
- Secrets/trust: CA-bundle watch triggers re-render; TLS profile from
  APIServer config.
- Authorization: Argo SA RBAC, pipeline-runner SA; no module-level auth
  machinery.
- Deletion/retention: owner references cascade the full stack.

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |
| Routes | Gateway API HTTPRoute | preserve semantics | OCP Route used for API server |
| APIServer TLS profile | cert-manager profiles | explicit values | profile watcher absent on vanilla |

### Namespace version independence and ownership handoff

DSPA instances are already namespaced and independent — the product model
is multi-instance by design. Shared names: the operator Deployment itself
in the platform namespace. Takeover: same SSA/ownerRef pattern.

### Residual machinery and required changes

Retained: the operator (all duties). Movable: none identified at this
coverage level.

### Evidence gaps and next validation

- Deep read of the template rendering per component (Argo, API server).
- Webhook details (the December 11 review notes a ValidatingAdmissionPolicy
  on DSPA). Argo integration internals.
Performed checks: registration/watch surface read from source.

[December 11 installation evidence](../../inventory/operators/ai-pipelines-module-operator.md)
