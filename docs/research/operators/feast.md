---
component: feast
title: Feast (Data module) operator assessment
assessment_status: partial
assessed_on: 2026-12-16
summary_scope: full-component
summary_scenarios: [S1, S2]
chart_only_today: not-equivalent
replacement: component-controller-remains
confidence: medium
evidence_basis: source-only
---

# Feast (Data module) operator assessment

> **This is an assessment, not a decision.** The findings and disposals
> below are research input for the installer initiative. Nothing here
> has been approved, decided, or scheduled. Removing a CRD, replacing
> a controller, or consolidating a database requires separate product
> and engineering sign-off.

Assessed at the frozen source snapshots listed in the appendix (observed
2026-12-15, rechecked 2026-12-16). Source analysis only — nothing was
deployed, and nothing here approves removing features.

## What this component does

The "Data" module bundles three related capabilities under one module
operator:

- **Feature Store (Feast)** — teams create a `FeatureStore` custom resource
  in their namespace, and Feast serves features for training and
  inference from it.
- **Data Registry** — a catalog of data assets, running in a fixed namespace
  (`rhoai-data-registry`) whose data survives removals.
- **Data Connect Hub (DCH)** — optional (off by default): a stack for
  connecting to external data sources (REST and Arrow Flight services over
  a database the administrator provisions).

The subcomponents with their cardinality:

| Subcomponent | CRs managed | Cardinality | Trigger |
| --- | --- | --- | --- |
| Feast operator | `FeatureStore` (feast.dev) | **multi-instance, user-created** | runtime CR-watching |
| dc-controller | `DataConnectService` (dataconnecthub.opendatahub.io) | **multi-instance, user-created** (singleton-gated per namespace) | runtime CR-watching |
| Data Registry workload | none (fixed namespace `rhoai-data-registry`) | singleton | plan-time installer |
| Feast feature-server | deployed per FeatureStore | multi-instance (derived) | by Feast operator |
| Feast CronJob (materialization) | deployed per FeatureStore | multi-instance (derived) | by Feast operator |
| DCH REST service | deployed per DataConnectService | multi-instance (derived) | by dc-controller |
| DCH Flight service | deployed per DataConnectService | multi-instance (derived) | by dc-controller |
| DCH connectors (postgres, sqlite, elasticsearch, milvus, neo4j, s3, uri) | data-plane libraries | n/a | application-runtime |
| Module wrapper | singleton `FeastOperator` CR | **singleton** | plan-time installer |

## How it works

1. The module operator is an **installer of other operators**. It deploys
   the upstream Feast operator from bundled manifests, and — only if the
   DCH capability is switched on — a second controller, dc-controller,
   with its CRDs. It never creates or edits user resources.
2. The module tells the Feast operator which capabilities are on via a
   small `feast-capabilities-config` ConfigMap (Feature Store / Data
   Registry / which namespace the registry lives in). The Feast operator
   watches that ConfigMap live and re-reads it on every reconcile; the
   module additionally restarts the operator on changes as belt-and-braces.
3. A team creates a `FeatureStore` in their namespace. The Feast operator
   notices (it checks every 30 seconds), builds the feature-server fleet,
   CronJobs and configuration the request describes, reports status on the
   resource, and removes the work when the request is deleted. These
   requests exist at any time after installation, in any namespace.
4. For DCH, an administrator creates a `DataConnectService` application
   resource; dc-controller runs it. The module only projects platform
   settings (gateway, audiences, version) into an adapter ConfigMap that
   dc-controller reads.
5. Teardown is ordered and careful (next section).

## Why it has an operator

- **The module wrapper** installs and coordinates: it renders the operand
  bundles, writes the capability and adapter ConfigMaps, and runs the
  teardown protocols. That is install-time and change-time work.
- **The Feast operator must keep running** because it reacts to users:
  `FeatureStore` resources appear at any time after installation, and the
  operator derives application workloads and status from them. No chart or
  one-time installer can do that, and changing the API is not permitted.
- **dc-controller likewise** reconciles user-owned applications — and it is
  a singleton: it rejects a second application resource and any namespace
  it was not configured for.
- **The teardown protocols exist for safety.** Disabling DCH is a
  fail-closed exchange: the module writes a fresh removal request into the
  adapter ConfigMap and waits until dc-controller acknowledges that exact
  request, releases its finalizers on all user applications, and stops —
  only then does the module delete the controller; user applications,
  namespaces, credentials and data are always kept. With an older
  dc-controller that lacks the protocol, removal never completes; there is
  no timeout that force-deletes. Uninstalling the Feast side is bounded
  instead: the module disables the capabilities, waits up to five minutes
  for the Feast operator to finish cleaning up the Data Registry, then
  proceeds and leaves a note for manual cleanup.

## What could replace the operator

| Work | Who does it | Alternative | Limitation |
| --- | --- | --- | --- |
| Install the two controllers | module | chart + installer stages | Feast operator ships no chart; DCH's own chart (v0.1.1) is unassessed |
| Capability/adapter ConfigMaps | module | chart values / Git | both controllers must still read them |
| React to user FeatureStores | Feast operator | none identified | must keep running |
| Reconcile user DCH apps | dc-controller | none identified | must keep running; singleton by design |
| Safe DCH removal | module + dc-controller | reproduce the protocol in tooling | ordering must be exact; fail-closed |
| Safe Feast-side uninstall | module + Feast operator | reproduce the wait in tooling | bounded 5-minute timeout, proceeds after |

Removing the module wrapper would **not** remove the two controllers — the
reactive work stays with them under any packaging.

## Conclusion and open questions

**Does a chart alone suffice today?** No: the operands are installed from
kustomize bundles, and the two controllers must keep running regardless of
packaging because they respond to user-created resources.

**Verdict: component-specific controller remains.** feast-operator + dc-controller (the wrapper is chart+CLI-able) — genuinely complex domain derivation that no chart or generic mechanism can replace. The module wrapper is separately chart-able; the domain controller is not. The module wrapper
itself could retire behind a chart plus installer stages — but only if both
teardown protocols are reproduced exactly, and that is a proposal, not an
approval. The most important operational caveat: with an incompatible
dc-controller, disabling DCH never completes (fail-closed by design), while
the Feast-side uninstall wait gives up after five minutes and proceeds.
Confidence is medium: retention is well evidenced on both ends of every
interaction; the controllers' application-level internals (feature-server
fleet rendering, TLS, the REST/Flight data planes) were inspected only as
far as the interaction contracts required, so coverage is partial.

**Upstream relationship**: Feast operator: feast-dev/feast ★7.4k (infra/feast-operator).
feast-module-operator — NOT a fork; RHAI-only installer.
The upstream Feast operator (★7.4k) stays — replacing it means forking an active community. The RHAI module wrapper is chart-able with zero divergence cost.

## Evidence appendix (for agents and reviewers)

### Assessment scenarios and verdict projection

**Scenario S1** — latest-development sources, full scope

- Sources: FM `red-hat-data-services/feast-module-operator@08d4415…`;
  FC `red-hat-data-services/feast@64dc328…` (`infra/feast-operator/`);
  DC `red-hat-data-services/data-connect-hub@cf587d9…`
  (`dc-controller/`). Framework dependencies at FM's selected versions,
  verified cache-only: FW `odh-platform-utilities/framework v0.4.0`
  (`fd6f202b`), UTIL `v0.5.0` (`eee42d8e`), LIBOP `opendatahub-operator@
  544f883` — library provenance, not report subjects.
- Capabilities/profile: Feature Store + Data Registry default-enabled
  (process defaults when `spec.capabilities` is absent); DCH optional,
  default Removed.
- Bounds: not a qualified release; mutable tags prove no bytes.
- Chart-only today: not-equivalent; Replacement: component-controller-
  remains; Confidence: medium.

**Scenario S2** — module-bundled operand pins (comparison)

- Sources: FM `08d4415` + FC_PIN `feast@1c5a331…` + DC_PIN
  `data-connect-hub@cd84e92…` (recorded by FM's
  `.manifest-source-commit` markers).
- Capabilities/profile: same as S1; handshake compatibility requires the
  DCH cleanup protocol (bundled DC_PIN includes it).
- Bounds: pin provenance ≠ image bytes.
- Chart-only today: not-equivalent; Replacement: component-controller-
  remains; Confidence: medium.

Projection: proven necessary domain controllers in the always-on Feature
Store capability ⇒ component-controller-remains for the full scope.

### Component boundary and sources

| Source | What was checked | Reference |
| --- | --- | --- |
| FM | controller, capabilities, DCH enable/removal, namespace, upgrade | full read at `08d4415` |
| FC | FeatureStore reconcile, capabilities watch, Data Registry branch, MLflow discovery | contract-level read at `64dc328` |
| DC | application reconcile, cleanup handshake | `capability_cleanup.go`, `dataconnectservice_controller.go` |
| FC_PIN / DC_PIN | bundled source pins | marker files; not image proof |

Boundary: one logical component (`feast`, slug from the module name).
Feature Store and Data Registry share the FC binary (capability branches);
DCH is a separate controller the module optionally installs. User-created
`FeatureStore` and `DataConnectService` resources are user-owned surfaces,
not module state. Delegated framework behavior (apply/GC/finalizer) was
traced at FM's selected versions; uninspected transitive internals remain a
gap.

The [data module](../../inventory/modules/data.yaml) now records Feast's MLflow
discovery (`mlflow_discover.go`). The 3.6 wrapper assessment predates DCH
and registry machinery. The five-minute default requeue also contradicts
the earlier claim that the operator never polls.

### Current deployment and scope

| Resource | Scope | Shared restriction |
| --- | --- | --- |
| `FeastOperator` CRD | cluster; singleton by CEL (`default-feastoperator`) | one Data module per cluster |
| `FeatureStore` CRD | cluster definition; **namespaced, user-created** | the dynamic user surface; 30s periodic requeue |
| `DataConnectService` CRD | cluster definition; namespaced, **user-owned** | DC rejects extra instances and unsupported namespaces |
| capabilities ConfigMap | applications namespace | FM-owned finalizer + FC's `feast.dev/capabilities-config-cleanup` |
| adapter ConfigMap | DCH infra namespace (`odh-dch-infra`/`redhat-dch-infra`) | module-owned; ownership conflicts on unowned objects |
| Data Registry namespace | `rhoai-data-registry` (hardcoded) | **retained with data on removal** |
| FC RBAC | cluster + namespaced | `system:auth-delegator` bind, tokenreview/SSAR, MLflow CRs get/list/watch |

Notes: FC watches the capabilities ConfigMap by name because the
module-written ConfigMap lacks the manager cache's label
(`featurestore_controller.go:~952-970`); DCH install fails closed when any
of its four `RELATED_IMAGE_*` values is missing; the module grants DCH role
installation via exact-name bind/escalate rather than copying workload
permissions into its own role.

### Component interactions and lifecycle ordering

| From → to | What is exchanged | Why it matters |
| --- | --- | --- |
| FM → capabilities ConfigMap → FC | feature/registry flags, registry namespace | FC live-watches it; FM hash-rolls FC as belt-and-braces; FM's comment claims startup-only, FC's code contradicts — recorded as a source conflict |
| FM ↔ FC (uninstall) | disabled flags + cleanup-start timestamp, then delete-under-finalizer | without disabled flags FC releases its finalizer **without teardown**; FM proceeds after 5 min (bounded) |
| FM → DC install; users → app | controller + CRDs; adapter settings | module never adopts user app CRs; readiness = controller rollout, not app/DB health |
| FM → adapter ConfigMap → DC | platform version, gateway, audiences | explicit app-spec values take precedence |
| FM ↔ DC (removal) | fresh request token → exact acknowledgment | fail-closed protocol below |
| FC → MLflow CRs | discovery of tracking URI | explicit `spec.mlflow` wins; degrades without the CRD |

DCH removal protocol (ordered): 1) FM writes `capability.managementState:
Removed` + a fresh `cleanup-request` UUID; 2) DC acknowledges that exact
token; 3) DC releases its `capability-cleanup` finalizer and all user
applications release theirs; 4) dc-controller stops; 5) only then does FM
foreground-delete it and drop the config. CRDs, namespaces, credentials and
user data are always kept; a protocol-less DC build never completes and no
timeout force-deletes. Evidence: `feastoperator_dch_removal.go:36-115`,
`capability_cleanup.go:48-176`.

No direct Feast↔DCH API or shared database was found — co-installation via
one module is not a data dependency; the only shared state is the platform
config chain.

### Duty inventory

| Work | Owner | Type | What it does |
| --- | --- | --- | --- |
| Install FC bundle | FM | rendering | kustomize render, overlay by platform type |
| Capabilities ConfigMap + hash-roll | FM | reconciliation | spec-authoritative flags; rollout trigger |
| Registry namespace provisioning | FM | lifecycle-procedure | create/label; retained on removal |
| DCH enable | FM | lifecycle-procedure | namespace, ownership checks, adapter, image fail-closed |
| DCH removal handshake | FM | lifecycle-procedure | protocol above; fail-closed |
| Module uninstall wait | FM | lifecycle-procedure | 5-minute bounded wait on FC finalizer |
| Platform handshake/status | FM | reconciliation | version gate, releases, `DataConnectHubReady` aggregation, 5-min default requeue |
| React to user FeatureStores | FC | reconciliation | fleets/CronJobs/status; 30s requeue; **genuine** |
| Data Registry branch | FC | reconciliation | fixed-name guard, workload rejection/cleanup, cluster-role cleanup |
| MLflow discovery | FC | rendering-adjacent | auto-fills `spec.mlflow` defaults |
| Notebook configmaps | FC | reconciliation | distributes config to user namespaces |
| Reconcile user DCH apps | DC | reconciliation | REST/Flight stack + status; **genuine**; singleton |
| Cleanup consumer | DC | lifecycle-procedure | acknowledgment + finalizer + operand cleanup |
| Data planes | Feast/DC services | application-runtime | serving; internals uninspected |

### Reconciliation necessity and alternatives

| Duty | Ongoing need | Alternative | Status |
| --- | --- | --- | --- |
| React to user FeatureStores | genuine (post-install user CRs; API change not permitted) | none identified | must remain |
| Reconcile user DCH apps | genuine (user-owned CRs) | none identified | must remain |
| Data Registry branch | genuine while enabled | — | must remain |
| Capabilities ConfigMap | genuine while module-managed | chart/Git values | feasible candidate |
| DCH removal / uninstall waits | genuine procedures | installer tooling reproducing protocols | proposal, unproven |
| Platform handshake | genuine module-level | platform reads operand status directly | dies with the platform module |

### Lifecycle, security and integration contracts

- Migration/failure/recovery: FM upgrade hook currently a no-op;
  stale-selector Deployment migration handled; application databases are
  user-provisioned and never block module readiness.
- Secrets/config: FC consumes capabilities live (watch); DC consumes the
  adapter per-reconcile; application credentials are user-provided Secrets;
  no module-level rotation-rollout machinery exists (unlike MLflow) —
  no evidenced "not applicable" beyond that.
- Authorization: operand kubernetes-auth via `system:auth-delegator`,
  tokenreview/SSAR; DCS admin/editor/viewer helper roles are user-granted,
  never bound to dc-controller.
- Deletion/retention: registry and DCH namespaces, CRDs, credentials and
  user CRs always retained; module-owned legacy CRs cleaned even in old
  namespaces; user-owned CRs never deleted.

### OpenShift and vanilla Kubernetes portability

| Feature | Kubernetes option | Required change | Caveat |
| --- | --- | --- | --- |
| FM Routes (incl. `routes/custom-host`) | Gateway API HTTPRoute | preserve custom TLS/rewrite semantics per route | implementation required on vanilla |
| APIServer TLS profile read | cert-manager + explicit profiles | profile watcher absent on vanilla | — |
| auth-delegator/tokenreview | vanilla | none | — |
| ServiceMonitor / metrics | kube-prometheus-stack | none | — |
| DCH gateway + ReferenceGrants | any Gateway implementation | platform provides the Gateway | cross-namespace grants |
| DCH image fail-closed | values-driven chart | none | disconnected installs keep refusing missing images |

### Namespace version independence and ownership handoff

One Data module per cluster (singleton CRD); the genuinely multi-instance
surface is user-level (namespaced FeatureStores; DCH applications are
singleton-gated by dc-controller). Fixed shared names — `rhoai-data-registry`,
the DCH infra namespaces, both contract ConfigMaps — couple instances to
the platform layout. Takeover: FM applies via the framework's SSA with
owner references; FM's README warns its chart and kustomize share object
identities, so a mixed install needs a complete ownership migration.

### Residual machinery and required changes

Retained: FC and DC controllers (genuine domain work). Wrapper retirement
requires: an FC chart (none exists) and assessment of DC's existing chart
as a comparator; faithful port of both teardown protocols; per-instance
naming work. All proposals — no
approval implied.

### Evidence gaps and next validation

Unexecuted checks, each with its settling stimulus:

- Protocol end-to-end: enable DCH → create an application → disable with
  (a) matching and (b) protocol-lacking dc-controller; expect only (a)
  completes, user data intact in both.
- Capability-change rollout: confirm hash-roll propagates and Data Registry
  disable preserves the namespace and its data.
- FC/DC application internals beyond interaction contracts (fleet
  rendering, TLS, data planes) — named gap; why coverage is partial.
- Runtime SDK/server code and framework-delegated apply/GC internals
  beyond surface provenance — named gaps.

Performed checks (static only): source reads across FM/FC/DC and both
bundled pins at frozen refs; cache-only `go list` provenance for FM's
framework dependencies; marker-file verification of the bundled pins.

The survey distinguished the vendored Feast fork from its module wrapper. The Feast uninstall wait is bounded at five minutes. DCH instead waits for a fresh cleanup token and cannot force removal on timeout.

[December 11 installation evidence](../../inventory/operators/feast-module-operator.md)
