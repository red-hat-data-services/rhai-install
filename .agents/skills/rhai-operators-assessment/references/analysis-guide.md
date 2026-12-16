# Analysis guide

Method for operator-replaceability research. Facts cite immutable source
paths; derived feasibility, proposals, and runtime-proof gaps stay labeled.

## Source and boundary workflow

1. Establish operation (read-only vs report/index update), component, refs.
   Read-only requests never authorize writes. Consult the
   [platform knowledge](platform-knowledge.md) for known subcomponent
   structures, definitive examples, upstream rosters, and inventory
   findings from the 2026-12 survey — verify at the current baseline
   rather than re-deriving from scratch.
2. Discover constituents from current platform/module registrations and
   active deployment paths. Inventory YAML/Markdown and repo maps are leads,
   not allowlists or timeless composition proof. Include the module operator;
   exclude the umbrella platform operator as a subject but read it for
   composition, pins, and contracts.
3. **Decompose subcomponents.** A module is rarely one controller. For every
   subcomponent the module installs (from manifest dirs, vendored bundles,
   RBAC groups beyond core/apps/rbac), identify: its own controller, the CR
   types that controller manages, and whether those CRs are **singleton**
   (one per cluster, enforced by CEL or convention) or **multi-instance**
   (user-created, per-namespace). A singleton module CR does NOT mean the
   module is simple — the sub-controllers it installs may manage
   multi-instance user CRs that require a runtime trigger. The AI Gateway
   looks like a singleton installer but installs controllers for MaaS
   tenants, batch gateways, and Grid resources across 38+ API groups.
4. **Determine cardinality per subcomponent.** Cardinality decides the
   trigger mechanism:
   - **Singleton CR** → the installer creates it once at plan-time. Chart +
     CLI suffices only when the controller has no surviving reconciliation
     duty (see the genuineness test); otherwise each surviving duty needs
     an established trigger for its own triggering state — a Secret watch
     or polling for rotation, a CR watch only when CR changes must
     trigger reconciliation.
   - **Multi-instance CR** → users create instances at runtime; a
     CR-watching trigger is required. Resolve the owner through the
     disposal table: an upstream controller or existing RHAI companion
     deployed via its own chart, an Argo CD Application per instance
     (with its producer named — see the deployment-wrapper test) when
     the config is static and the duty gate passes, or the controller
     itself when no alternative covers its duties. No generic shared
     CR-to-Helm companion — that architecture is ruled out.
   - **Composite** (singleton wrapper + multi-instance sub-CRs) → the
     wrapper is chart-able but the sub-controllers are not; the verdict
     must account for the strongest retained subcomponent.
5. Freeze/date sources. Acquire missing external repos under
   `.context/repos/<org>/<repo>@<ref>` (dev-context/dev-gh/rhai-checkout).
   Use worktrees for other refs of the current repository. Changed/missing
   sources are reported, never silently refreshed or trusted dirty.
4. Trace behavior: registration, activation gates and defaults, actual client
   calls (RBAC declarations alone prove nothing), cache/watch filters,
   rendering and apply path, ownership/finalizers, runtime readers,
   consumers. Delegated framework behavior is traced at the consuming
   module's actually selected library versions (verify with a cache-only
   `go list -mod=readonly -m -json` when possible); a newer platform checkout
   or a wrapper's name is not dependency evidence. Uninspected required
   transitive behavior is an explicit gap.
5. Attribute each behavior to its owner: component, module wrapper, domain
   controller, application/plugin, platform service, external prerequisite.
   A shared controller remains a live owner; co-deployment proves no API/data
   dependency.

## Inventory soundness (reuse with verification)

Reuse `docs/inventory/dependencies.{yaml,md}` and
`docs/architecture/module-operator-repos.yaml` entries as leads. For every
relied-on fact: verify aliases (normalize from source identity, not
spelling), check selected-entry YAML/Markdown agreement, and compare against
the source baseline you actually assess. Record per-claim outcomes as
`confirmed`, `stale` (valid at its old ref, changed since), `conflicting`
(disagrees at a comparable baseline), or `unverified`. Distinguish stale-ref
from same-ref error. Inventory `coverage: complete` labels and
replaceability verdicts are not new verification; operator-prerequisite
lists exclude runtime services such as databases, so an empty dependency
list never means "no database". Never edit the inventory during assessment.

## Duty classification

For each duty identify: owner and active gate; required behavior; triggering
events; current observed/desired state and outputs; type; install-time-known
vs later-changing inputs and their post-install writers; consequence if no
live owner responds; candidate replacements (chart values, CLI/Job procedure,
GitOps self-heal, application behavior, retained
controller) with availability (implemented / source-supported candidate /
proposal); cost, privileges, behavior lost, consumer changes, POC gap.

Types (conceptual, not implementation judgments):

- `rendering` — deterministic desired-state computation; chart + values.
- `lifecycle-procedure` — window-scoped observe→decide→act orchestration;
  CLI/hook is a legitimate owner; a controller running it is not invalid.
- `reconciliation` — continuous event-driven convergence; the only bucket
  that can justify a controller, so stress-test it.
- `application-runtime` — per-request behavior in the operand; unaffected by
  installer choice.

Tie-breaker: a window-scoped duty that waits on external state is a
`lifecycle-procedure` if it runs only during install/upgrade/removal; it is
`reconciliation` only if it must also act unattended in steady state.

One-logical-component test: a controller and its operand form one component
when the operand has no independent product identity or user surface outside
the controller's API (same module/CR boundary). The report slug is the
module/DSC component name (e.g. `feast`, `mlflow`, `kserve`), kebab-case —
never a repository name.

## Genuineness test (reconciliation-shaped duties)

1. **What converges, on what event?** State the component does not own
   (Secrets, another operator's CR, cluster objects) ⇒ something must watch;
   the question is generic vs bespoke.
2. **Application property?** (env read-once, cert loaded-once) ⇒ permanent,
   generic restart trigger (Reloader-class).
3. **Platform contract?** (Auth CR mutation, CR discovery) ⇒ contingent; a
   design/product decision may delete the need rather than re-home it.

A duty surviving all three questions is the only kind justifying bespoke
controller code — collect those as shared-companion candidates. Never infer
necessity from an existing reconcile loop alone, nor removal from "it moves
to a sidecar/GitOps" — the live owner still exists. Conversely, when source
evidence shows an equivalent mechanism (e.g. native app reload), a redundant
controller duty can be removed with that evidence named.

## Disposal mechanism (per subcomponent)

Before classifying the disposal, evaluate whether the CR/CRD itself
**genuinely adds value**. If it doesn't, the disposal is trivially
"replace with Helm values + Argo CD" — but only when every remaining
controller duty (migrations, rotation, gating, cluster-state reaction)
has an established alternative in the report's
`Reconciliation necessity and alternatives` table; otherwise the duty
gate in the disposal table below keeps the controller.

### CRD value test (apply before the disposal mechanism)

A CRD is not automatically a good thing. Each one carries real ongoing
cost: schema evolution, controller maintenance, RBAC rules, version
upgrades, documentation, debugging through an extra indirection layer.
The question is whether the CRD **earns its place** in the platform's
API surface, not just whether it's technically replaceable.

#### The intent-vs-configuration test

**A good CRD expresses user intent and hides infrastructure.**
`InferenceService` says "serve this model with this runtime" — the user
doesn't need to know about predictor pods, routers, storage initializers,
network policies, or autoscaling configs. The controller does complex
derivation from a simple declaration. This is a **genuine abstraction**.

**A bad CRD wraps configuration in a Kubernetes API wrapper.**
`LLMBatchGateway` says "here are the API server ports, S3 bucket, queue
names, model gateway mappings, concurrency gates" — the user still needs
to understand every implementation detail. The spec mirrors Helm values.
The controller just renders templates. This is an **unnecessary
indirection** — the CRD adds cost without adding understanding.

Ask: **does the user of this CRD need to know less about the system
than they would if it were raw Kubernetes resources?** If yes, the CRD
is an abstraction. If no, it's just configuration with extra steps.

#### The four practical questions

1. **Audience**: who creates instances?
   - End users (data scientists) through a dashboard or SDK → the CRD
     provides a self-service API that Git cannot replace. **Value.**
   - Admins who already have Git access → the self-service value is
     redundant with GitOps. **No incremental value.**

2. **Frequency and immediacy**: how often, and what response time?
   - Frequently with immediate feedback expected (notebook button-click)
     → CRD + controller is practically necessary; Git+sync is too slow
     for the UX. **Value.**
   - Rarely with async acceptable (once per project setup) → Argo CD
     is practical. **No UX value.**

3. **Ecosystem integration**: does anything else read this CRD?
   - Other controllers, dashboards, SDKs, or kubectl workflows consume
     it → the CRD is part of the platform's API surface. **Value.**
   - Nothing besides its own controller reads it → deleting the CRD
     would break nothing. **No integration value.**

4. **Lifecycle contract**: does the CRD provide Kubernetes-native
   lifecycle that Helm/Argo CD cannot?
   - Finalizers for ordered cleanup, per-CR-type RBAC, admission
   webhooks, owner references, business-level status → **Value.**
   - Status is just pod readiness; deletion is just `helm uninstall` →
     Argo CD health checks are equivalent. **No lifecycle value.**

#### Decision framework

| CRD passes... | Disposition |
| --- | --- |
| Intent test + at least one practical question | **CRD earns its place.** Keep it; determine who reconciles it (controller stays or upstream). |
| Fails intent test but passes audience/frequency (self-service for end users) | **CRD is debatable.** The API exists for UX, not abstraction. Consider whether a better UI over Helm would serve equally. |
| Fails intent test, fails all practical questions | **CRD should not exist.** Replace with Helm values + Argo CD; delete the CRD. The controller was an indirection layer over what Argo CD already does — subject to the duty gate in the Argo CD row below: any remaining controller duty without an established alternative keeps the controller. |

#### The ongoing-cost dimension

Every CRD in the platform multiplies the maintenance surface: CRD YAML,
controller code, RBAC rules, schema-version upgrades (breaking changes
are painful), admission webhooks, documentation, e2e tests. If the
platform has 16 CRDs but only 5 genuinely earn their place, the other
11 are negative value — they cost more than they provide.

A platform with fewer, better CRDs is simpler to maintain, upgrade,
debug, and document than one with many thin wrappers. The goal is not
to eliminate all CRDs — it's to ensure each one genuinely earns its
place in the API surface.

### Disposal classification

**The upstream check is a weight, not a gate.** An upstream controller
with an active community can still be replaced by Helm + Argo CD — but
doing so means diverging from the community, which adds fork-maintenance
cost (you miss upstream fixes, you own the divergence). Record this cost
explicitly rather than treating "upstream" as an automatic "stays."

| Disposition | When | Mechanism |
| --- | --- | --- |
| **Upstream — stays** | Upstream controller with an active community AND replacing it would create meaningful divergence cost | Deployed via its own chart; the divergence cost outweighs the benefit of replacement |
| **Upstream — replaceable** | Upstream controller but the community is small/inactive, OR the divergence cost is acceptable, OR the CRD fails the value test so aggressively that replacement is justified despite the fork — and, as with the Argo CD row, every remaining controller duty has an established alternative in the report's reconciliation-necessity table | Helm + Argo CD; note the fork cost and the upstream relationship |
| **Argo CD** | RHAI-only controller AND (CRD fails the value test OR config is static and the controller is an indirection layer) AND every remaining controller duty (migrations, rotation, gating, cluster-state reaction) has an established alternative in the report's reconciliation-necessity table | Helm chart + values in Git; zero divergence cost |
| **Genuinely complex — stays** | RHAI-only controller AND it does domain derivation or bespoke cluster-state reaction | Bespoke controller earns its reconcile loop |
| **Unresolved duty — stays** | Any controller, upstream or RHAI-only, with at least one remaining duty that has no established alternative, and which no other staying row covers | Controller stays; the report records the duty as a blocker with the candidate alternative, if one exists |

When a controller matches both the **Argo CD** row and the
**Genuinely complex — stays** row, **Genuinely complex — stays**
governs: any duty without an established alternative keeps the
controller. The same duty gate binds the **Upstream — replaceable**
row. When both upstream rows match, **Upstream — stays** governs;
recording the replaceable disposition instead means the product has
explicitly accepted the divergence cost — a decision, not an
assessment step. **Unresolved duty — stays** is the fallback staying
row: a gated controller always maps to exactly one row.

**Evaluate upstream controllers normally** through the CRD value test and
Deployment-wrapper test — the results are valid regardless of ownership.
But the disposal decision weighs the upstream relationship: replacing an
active upstream project's controller (kserve ★6.3k, feast ★7.4k) creates
significant divergence cost; replacing a small upstream project's
controller (ogx-ai ★29) creates modest cost; replacing an RHAI-only
controller creates zero cost.

**The divergence cost includes**: missing upstream bug fixes and security
patches, maintaining the fork's compatibility, potentially contributing
changes back upstream, and losing the community's testing and validation
of the controller.

**Example**: OGX's `OGXServer` controller is from `ogx-ai/ogx-k8s-operator`
(★29, 62 forks). The Deployment-wrapper test applies — it renders
manifests per CR. But the disposal weighs: is the divergence cost of
replacing a ★29-star project acceptable? That's a product decision, not
a technical one. The assessment records both the technical finding
("it's a Deployment wrapper") and the upstream relationship ("★29,
62 forks") so the decision-maker has the full picture.

## Required checks

- **Shared service consolidation**: when a component deploys or requires
  its own database, evaluate whether it could use a **shared database
  chart** or the **Database Service** instead. The preferred pattern:

  1. **External database** (simplest): point at an existing PostgreSQL
     instance — a cluster-level database, a managed cloud service, or
     an org-wide shared instance. The component's chart just takes
     `externalDatabase.uri` — no database engine deployed, no subchart,
     no lifecycle to manage.

  2. **Shared singleton PostgreSQL chart**: a well-tested PostgreSQL
     chart declared as a **singleton dependency** in the feature-bundle
     metadata. Components that need a database declare
     `requires: postgresql` — the CLI's dependency resolver deploys
     the shared chart on first need and reuses it for every subsequent
     component:

     ```text
     rhai install mlflow
       → postgresql (singleton) not present → deploying shared chart
       → creating database "mlflow", running migrations
       → creating connection Secret
       → rendering MLflow chart pointing at the shared instance

     rhai install model-registry
       → postgresql (singleton) already present → skipping deployment
       → creating database "model_registry", running migrations
       → creating connection Secret
       → rendering Model Registry chart pointing at the shared instance
     ```

     The user never installs PostgreSQL explicitly — it's an
     implementation detail of the dependency graph. One instance
     serves all components; the CLI provisions databases and schemas
     within it.

     **Conditional**: if the user provides an external database for a
     component (`externalDatabase.uri`), the shared PostgreSQL is not
     deployed for that component. The singleton is only deployed when
     at least one component needs a database without an external
     override. Feature bundles declare:

     ```yaml
     requires:
       postgresql: singleton   # only if no externalDatabase.uri
     database:
       name: mlflow
       migrations: true
     ```

  3. **Database Service** (advanced): for components that need
     engine lifecycle management, credential rotation with consumer
     notification, multi-tenant firewall, or claim-based provisioning,
     the shared `DatabaseClaim` API is the right abstraction.

  Record the consolidation opportunity with the specific database
  engine it replaces and which pattern (subchart or DatabaseClaim)
  fits best.
- **Global cluster configuration**: the platform operator today projects
  shared values (gateway domain, OIDC issuer URL, platform version,
  trusted CA bundle, applications namespace) into every module CR and
  operator Deployment. When the platform operator retires, evaluate
  where these values live:

  - **Static values** (platform type, namespace names, feature flags):
    a ConfigMap in Git, synced by Argo CD. The CLI writes initial
    values at install time; changes go through Git.
  - **Dynamic values** (gateway domain from GatewayConfig status, CA
    bundles from cert-manager): written by the owning component into
    a well-known ConfigMap that other components read. The gateway
    operator writes the domain; cert-manager/trust-manager writes
    the CA bundle.
  - **Secrets** (OIDC client secrets, database credentials): Secrets
    created by the CLI or external-secret operators, referenced by
    component charts.

  Record which global values each component consumes and whether they
  are static (Git-managed) or dynamic (component-written). A component
  that reads a dynamic value written by another component has a
  **shared-config contract** — it must be identified in the
  interactions section.
- **Deployment-wrapper test**: for each CRD, ask whether the controller's
  output is essentially `CR spec → parameters → render Deployment +
  Service + ConfigMap from templates → apply → check readiness`. If
  yes, the controller is producing **exactly what a Helm chart
  produces** — the CRD is a thin wrapper whose spec maps to Helm
  values and whose Go templates map to Helm templates. Such a
  controller is replaceable by `helm install` + Argo CD with zero
  functional loss — provided every remaining duty passes the duty gate
  and runtime user CR creation has an established trigger: a named
  component that creates, updates, and deletes one Argo CD Application
  per CR (an ApplicationSet generator, a UI or pipeline step), or a
  supported change to the user workflow. Without either, record the
  trigger gap and keep the controller. If
  the controller does runtime selection,
  stateful lifecycle, live-authority checking, or cluster-state
  reaction, it is **not** a Deployment wrapper and earns its place.
- **Upstream vs RHAI-only**: for each subcomponent, determine whether
  the controller is maintained by an upstream community (kserve ★6.3k,
  kubeflow trainer ★2.3k, kubeflow spark-operator ★3.2k, feast-dev ★7.4k,
  mlflow ★29k, kuberay, kubeflow notebook-controller) or is RHAI-only
  (odh-model-controller ★13, rhai-db-operator, odh-dashboard ★63,
  ai-gateway-operator ★14, mcp-lifecycle ★0, all module wrappers).
  This feeds the disposal table, which governs regardless of ownership:
  - **Upstream controller**: deployed via its own chart when it stays;
    replacement is weighed against community activity and divergence
    cost, and still passes the duty gate. The RHAI wrapper around it
    is chart-able.
  - **RHAI-only controller**: replaceable by Helm + Argo CD when the
    value test, duty gate, and trigger requirements allow — no
    community to coordinate with, but an unresolved duty still keeps
    the controller.
  Record the upstream repository, its community size (stars as a
  proxy), and whether the RHAI version is a fork or a from-scratch
  implementation.
- **Subcomponent cardinality**: for each installed subcomponent, name the
  CRs it manages and whether they are singleton or multi-instance. Never
  score a composite module from its wrapper's cardinality alone — the
  sub-controllers' CRs determine the trigger requirement. Record the
  cardinality per subcomponent in the report's scope section.
- **Template-per-CR vs domain derivation**: for each domain controller,
  test whether it does parameter extraction + template rendering (the
  MLflow/DSP/Catalog pattern — re-homable to chart + Argo CD for static
  configs, or CLI validation for dynamic configs) or genuinely complex derivation (runtime selection, pod
  construction, stateful lifecycle — must stay). A controller that only
  renders templates from CR params is NOT bespoke, even if it watches
  user CRs.
- **Static vs dynamic config**: for each template-per-CR controller, ask
  "who creates this config and how often?" Admin-created, set once →
  static → Argo CD. User-created through a UI, frequent → dynamic →
  CLI validation (the option named in the template-per-CR bullet).
  Redesign the config to be static only after a replacement UI and
  update path exist, or a product decision accepts the lost workflow.
  Default to Argo CD for static configs only.
- **Indirection-layer test**: a controller that only does
  `watch → extract → render → apply` is what Argo CD does natively.
  Check for `--chart-path` args, kustomize render actions, or Helm
  chart references in the controller as evidence. Replace the CR with
  a values file in Git.
- **Composite trap**: a module with a singleton CR that installs
  sub-controllers managing multi-instance user CRs is a
  component-controller-remains, not a chart + lifecycle case. Check the
  sub-controllers' RBAC groups for non-core API groups (e.g.
  `batch.llm-d.ai`, `maas.opendatahub.io`, `grid.praxis.fast`,
  `mcp.x-k8s.io`) as evidence of user-facing surfaces.
- **Migration**: quiescence actually required by the app's schema contract;
  all writers and maintenance jobs; hook lifecycle/RBAC; retries, version
  gates, failure hold, resume, data-rollback limits. A hook Job can call the
  API when authorized — do not assert hooks inherently cannot scale the old
  release, nor that failed upgrades auto-roll back.
- **Secrets/config/trust**: env, volumes, API reads, workload identity;
  process reload/reconnect/TLS behavior; all server variants and CronJobs;
  generic-reloader scope/permissions/failure behavior. Do not infer an
  interface is mandatory or permanent from its existence or an issue thread.
- **Security**: roles vs bindings, namespace vs cluster grants, SSAR
  pseudo-resources, visibility selectors vs authorization, identity, trust,
  TLS termination/re-encryption. Aggregation labels do not prove universal
  subject permissions.
- **Dynamic APIs and consumers**: runtime user CR/job work, discovery vs
  explicit endpoints, health/status, future updates. A configured URL does
  not resurrect a deleted readiness protocol.
- **Cross-controller contracts**: producers, readers, writers, effective
  update semantics (startup-only/watch/poll); readiness aggregation vs
  application readiness; enable/upgrade/disable/uninstall ordering including
  request/ack tokens, finalizers, timeouts, absent/incompatible consumers,
  retained user data. Test whether replacing manifests alone preserves each
  protocol.
- **Portability**: Route vs Ingress vs HTTPRoute by capability (paths,
  rewrites, TLS modes, trust, auth, backend protocol, required
  implementation); certificate/trust distribution; SCC/security context;
  crypto policy. Generic API availability is not installed support.
- **Independence**: CRD definition vs instance scope; stable shared CRDs may
  coexist with operand version differences; names/leases/ownership;
  per-instance DB/registry/artifact schemas; endpoints; blast radius.
- **Target assumptions**: if platform/Auth disappear or group management
  moves to Git, show writer/UI/API changes, not just a deleted CRD.
  Unsupported feature loss or weakened security is never silently approved.
- **Charts**: identify exact repo/path/ref; chart version vs appVersion vs
  image vs source revision are different facts. Helm-packaging a retained
  operator is not complete replacement.

## Publication safeguards

Scratch (raw reads, renders, rehearsals, lint output) lives under
verified-ignored `.context/tmp/`. Never stage/commit/push automatically.
Material claims cite immutable source paths/symbols; machine-specific
absolute paths stay out of reports. Bound negative findings to searched
scope. Proposed runtime tests are labeled unexecuted.
