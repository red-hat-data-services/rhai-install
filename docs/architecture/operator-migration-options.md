---
title: Operator Migration Options
status: draft
date: 2026-12-10
role: migration options proposal
---

# Operator Migration Options

Today Red Hat AI reaches OpenShift clusters through OLM: Subscriptions and ClusterServiceVersions install and upgrade the RHAI Operator, which assembles the product on the cluster, supervises module operators, and reconciles some platform duties itself, while customers express intent through `DataScienceCluster` (DSC) and `DSCInitialization` (DSCI). The [installer architecture](installer-architecture.md) proposes moving product assembly into a shared installer core with Helm as the packaging layer, and the [component migration design](modular-operator-component-migration.md) defines how one component moves. This draft addresses the question those documents leave open: how the operator layer itself is retired. It compares two ways to do it, recommends Option A, and states the conditions under which Option B could be preferable. It does not modify the existing [RHOAI 3.7 hybrid management decision](rhoai-3.7-hybrid-management-decision.md); it proposes superseding that draft as the Red Hat AI 3.7 transition, which the working group must ratify (see [Relationship to existing drafts](#relationship-to-existing-drafts)).

Terminology follows the [shared glossary](../glossary.md). Three entries carry most of the discussion: **platform operator** — the RHAI Operator that installs and supervises module operators and other product components today; **module operator** — a component-owned operator that reconciles one module; and **envelope** — the packaging and installation vehicle rather than the reconciling implementation inside it.

## Architecture sketches

Three sketches show the platform before the transition, immediately after the first cutover, and once per-component evaluation is underway. They illustrate the sections that follow; the prose is authoritative. Each figure is drawn by [images/render_figures.py](images/render_figures.py) — a single Python script with inline dependencies; regenerate the PNGs with `uv run docs/architecture/images/render_figures.py`.

### Today: OLM installs and supervises

![The platform today: OLM installs the RHAI Operator, which installs and supervises module operators and wires shared services, driven by DSC and DSCI.](images/migration-today.png)

The RHAI Operator is installed and upgraded through OLM, installs and supervises the module operators, injects their platform configuration, and wires the shared services into them. Customers express intent through DSC and DSCI.

### Red Hat AI 3.7: the first cutover

![Red Hat AI 3.7: the rhai CLI installs every shipped module operator and the platform services through Helm; module operators own their integration; the cutover removes the OLM install path, the RHAI Operator, DSC, and DSCI.](images/migration-3.7-cutover.png)

The first cutover under Option A: OLM is no longer the install path for Red Hat AI and the RHAI Operator is gone. The `rhai` CLI installs every shipped module operator through Helm, and each module operator owns its platform integration. Platform services — the glossary's shared services, such as trust and certificate distribution — are installed by the CLI through the same envelope and supply what the platform operator and OLM performed today; which implementation provides them is the selection [gate 9](#migration-and-qualification-gates) blocks the cutover on. DSC and DSCI intent is translated into values. Cluster OLM remains installed for unrelated operators.

### Later 3.x releases: per-component evolution

![Later 3.x releases: module operator A remains where its wrapper earns a durable place, while module operator B is retired and the rhai CLI installs its operands directly through Helm, per the platform payload's manager map.](images/migration-3.x-steady.png)

After second-step evaluation, the platform payload assigns each component a manager. Here module operator A keeps its wrapper, which earns a durable place, while module operator B's wrapper is retired and the CLI installs its operands directly. Components move between these shapes per release, on evidence, always installed through Helm by the `rhai` CLI: the manager map decides a component's shape, never how it is installed.

## Scope common to both options

Both options:

- Remove OLM as the installation and upgrade path for Red Hat AI itself. Subscriptions, InstallPlans, and ClusterServiceVersions stop being part of the product lifecycle.
- Remove the platform operator as the product assembler, including its embedded reconcilers.
- Remove DSC and DSCI as live product APIs and controllers. Neither is retained as a read-only compatibility surface. Customer intent expressed through them is translated or exported before cutover; preserving exported intent is distinct from preserving the APIs.
- Leave cluster OLM, operators from other products, and shared catalogs untouched. Product-specific cleanup names the exact resources it removes and never describes itself as removing OLM itself.
- Move installation, upgrade, and migration into the shared installer core behind the CLI and TUI, as defined by the [installer architecture](installer-architecture.md): deterministic plans and canonical digests, durable journals, Lease fencing, per-transition recovery contracts, and direct or GitOps execution.

Removal of DSC and DSCI removes authority, not responsibility. Every duty those APIs and the platform operator perform today needs a named target owner before cutover; [Responsibilities that must survive](#responsibilities-that-must-survive) accounts for them.

Both options are also bound by the same qualification reality. Charts, RBAC, ordering, upgrades, rollback, disconnected mirroring, and workload continuity must be proved for whatever packaging each option produces. Neither option is a shortcut around that evidence.

## Build and release pipeline impact

The OLM installation path carries product information that the pipeline already knows how to produce: operator bundles and catalogs, channel and upgrade-graph metadata, dependency detection, and disconnected catalog tooling. Removing OLM does not remove that information — it moves every piece of it onto the build and release pipeline and the release record.

The Helm envelope requires pipeline work that is either new for this product or replaces machinery OLM provided:

- **Chart packaging.** Module manifests that are embedded in operator builds today become standalone versioned charts per component, with values schemas, ownership conventions, and RBAC separation. This is per-component work under either option.
- **Chart provenance and distribution.** Boring Builds is standing up attested, self-describing images and digest-pinned consumer updates; the chart envelope needs the same treatment — chart signing, provenance, software bills of materials, and OCI registry distribution rather than operator catalogs.
- **Image-to-chart digest binding.** The build-to-consumer flow that binds a verified image digest into the consuming manifest must extend to chart values, so a chart cannot drift from the images it deploys.
- **Disconnected delivery.** Today's catalog-and-bundle mirroring is replaced by chart-and-image mirror inventories per release, variant, and transition, including the source-recovery artifacts a migration must retain.
- **The downstream install lane.** The current end-to-end candidate lane installs through the RHAI operator. It must be rebuilt to install and verify through the new envelope, and the missing deployed-digest verification against the release record lands on exactly that path.

This is significant productization work, it is first-of-its-kind for this product at this scale, and it is common to both options. It is part of this plan, not background to it.

The shared pipeline infrastructure — packaging conventions, provenance, distribution, mirror tooling, and the install lane — must be built under either option; the options differ in what rides on it and when. Option A's initial charts are install envelopes around existing module operators, and deeper content (migration Jobs, gates, full configuration) grows as each component moves through the retirement program. Option B needs that deeper content in every component chart at cutover — and producing and evidencing that content is itself pipeline work: test automation, CI integration, and evidence collection per component. Option B's pipeline load at cutover is therefore larger, not merely deeper. That is a statement about the cutover moment only: this proposal makes no claim about which option's total pipeline cost is larger once Option A's deferred chart-content work is counted.

## Proposed recommendation

Adopt **Option A: change the envelope first, retain module operators initially**.

Option A separates the well-understood change — packaging and installation move from OLM to Helm and the CLI — from the open design work of replacing what module implementations do. It preserves working runtime implementations while configuration, migration, and ownership contracts mature, and it can reuse the ongoing Boring Builds module and component build, artifact-alignment, and testing work — a head start, not free productization — since the software being packaged keeps its identity.

It is also the proposed shape for the Red Hat AI 3.7 transition itself: the first cutover — OLM removed as the install path, the platform operator and DSC and DSCI removed, every shipped module operator wrapped — is the 3.7 change, managed thereafter through the `rhai` CLI and Helm. No hybrid middle state is proposed, and none is the fallback: if some components' extraction from the platform operator cannot complete within the window, the consequence is scope or schedule for those components — descoping them or prioritizing their extraction — never retaining the platform operator or its OLM installation. The recommendation is conditional on the inventory of embedded versus standalone logic ([open question 3](#open-questions)), which determines the size of that extraction work; when that inventory lands, the working group re-affirms or amends the first cutover's scope in a scheduled review before execution — the conditionality is a named checkpoint, not an implicit invitation. Within that window, replacing every module wrapper and re-homing its duties in the same event as the install-system migration is not achievable, and Option A creates the room to plan and qualify each component's migration properly instead of forcing every replacement into one event.

Option B is the right shape for a component whose responsibilities are already fully understood and whose replacement is ready to qualify. After the first cutover, a component with that evidence can move directly to its replacement — nothing in Option A requires a detour through a retained wrapper. What Option A holds back is mixing content replacement into the first cutover itself: every deep replacement arriving together with the migration of the install system compounds the qualification surface of an unproven vehicle, and a failure there could not be attributed to the envelope change or to the content change. The first cutover is therefore uniform — packaging, installer, configuration, and the extraction or re-homing of embedded logic — with no component content replacement; the only departure is functionality the product no longer ships. Every replacement after that rides a proven installer on its own evidence.

Neither option is a commitment to a single terminal control-plane shape. Necessary controllers remain legitimate in both; see [Long-term control plane evolution](#long-term-control-plane-evolution).

## Option A: change the envelope first

"Envelope" names the dominant change, not the only one: the first cutover also replaces the DSC and DSCI configuration APIs and extracts embedded platform logic, as described below.

### What changes at the initial cutover

The installer installs module operators through Helm instead of OLM and the platform operator. The first pass is deliberately narrow: remove OLM and the platform operator as the install path, extract what needs to be extracted, and re-home integration logic into the module operators. Every module operator shipped with the product is retained and wrapped, including thin wrappers, because evaluating whether a module operator is needed is second-step work, not first-pass work. The only departure is functionality the product no longer ships at all, which is dropped rather than wrapped — with the same migration evidence on existing installations: resource inventory, no orphaned CRDs, retained customer data.

Existing reconciliation implementations are not rewritten; their installation vehicle changes. Integration logic the platform operator performed on each module's behalf — enforcing its platform configuration keys, wiring gateway, authentication, and trust bindings — is re-homed into the module operator itself as cutover work, so each module leaves the cutover owning its own integration.

Packaging changes immediately regardless — the envelope is new in both options. Charts, RBAC manifests, and bootstrap artifacts must be produced and qualified for each module operator before OLM is dropped. What A additionally preserves is the reconciling implementation and the customer-facing module API those packages carry.

DSC and DSCI are still removed at cutover, so A is not a zero-change promise: the customer's configuration path changes, continuous platform integration must be re-owned (see [Responsibilities](#responsibilities-that-must-survive)), and a migration contract for existing installations is still required.

### Prerequisite: embedded versus standalone

Not every platform responsibility already lives in a standalone module operator. Where reconciliation or platform wiring is still embedded in the platform operator's process, packaging "the module" through Helm is insufficient by itself: the implementation must be extracted, or its duty explicitly re-homed, by the cutover — the platform operator is removed there. But the extraction does not need to be completed and shipped in the OLM world first. It ships with the new model: the extracted module operator's first production deployment is through the new envelope, directly adopting the live operands the platform operator used to reconcile, with gate-7 evidence that prior behavior is preserved. Routing it through OLM first would only qualify it twice.

For wiring that belongs to one module, the preferred destination is that module's operator: the module owns its own integration — reading its platform configuration contract and wiring gateway, authentication, and trust bindings into its operands — instead of receiving it from a supervising operator, implemented through the shared utilities library. Code reuse alone is not drift prevention: the library standardizes how the integrations are called, not what each module does with rotation cadence, failure handling, or a stale trust bundle during its own upgrade. The library therefore ships with a conformance suite each module operator must pass, re-verified each release. For wiring that is genuinely shared — the platform services for trust, certificates, and shared platform state that many components consume — the destination remains the open [continuous-integration mechanism](#responsibilities-that-must-survive). Whatever the selection, it ships in the same envelope: the CLI installs the platform service through Helm like any other component, chosen and qualified by [gate 9](#migration-and-qualification-gates). A begins with an inventory of what is embedded versus standalone: it does not assume the wrapper alone is enough, and it does not assume every duty is module-local.

### What happens after cutover

Module operators that add no useful runtime responsibility are retired after the cutover, one component at a time, when a replacement preserves their behavior: deployed workloads, APIs, data identity, and supported configuration. This evaluation is the second step of the plan: with every module operator now owning its own integration, each release can assess whether a module operator is needed at all and revise how its component integrates with OpenShift and other platform services. Necessary controllers — those that reconcile live workload resources or perform continuous duties — remain controllers indefinitely. Throughout this document, a duty counts as continuous when it must act outside install, upgrade, and migration windows: reacting to runtime events, reconciling state that drifts on its own, or rotating credentials and trust. Frequency does not determine the category: a duty that acts once a year outside those windows is still continuous. Work that only orchestrates installation or release-specific migrations is finite and does not need an operator.

A module operator also earns a durable place as the integration shell around a component whose wiring is distribution-owned — an upstream project cannot absorb it — and dynamic, so static chart values cannot express it. Such a shell is not transitional scaffolding; its retirement test is whether the component's upstream artifact now owns what the shell does, or whether the wiring has standardized — for example through Gateway API or certificate APIs — enough to become chart values.

Each retirement is an evidence-gated product decision, not a mandate and not a schedule. Removal proceeds component by component, and the reason is part of the decision: a module operator is dropped because its wrapper adds no runtime responsibility or its replacement is evidenced — never as a blanket preference for charts — and a module operator with continuous duties or a live integration shell is kept for exactly as long as those duties hold.

MLflow is an illustrative candidate for that second-step evaluation: the tracking server is an upstream web service whose gateway, database, and object-storage wiring is static configuration, plain-Kubernetes deployment paths already exist for it, and the wrapper performs no continuous duty — the chart-only workload class of the [component migration design](modular-operator-component-migration.md). Naming a component here is illustrative, not the decision; each is decided on its own evidence, in its own release.

The retirement program is planned follow-on work, not an open-ended holding state. The first cutover is the step that makes each component's migration plannable against its inventory and contract, and subsequent releases sequence specific components through it; the intent is forward motion, not parked implementations.

The intended direction is that each module's chart eventually describes that module's full lifecycle: controller or workload deployment, supported configuration, CRD ownership and version migration, prerequisites, migration Jobs, gates, verification, retained resources, and recovery. A chart can package a module operator or deploy a REST-managed service; charts and REST control planes are not mutually exclusive. The exact lifecycle-contract schema is open work, not something the first cutover silently fixes.

### Option A: pros

- Separates the risky but well-understood packaging change from open implementation redesign, producing narrower qualification steps whose failures are easier to isolate.
- Reuses working runtime implementations and the integration logic module owners already maintain, instead of re-implementing it under schedule pressure.
- Reuses the ongoing Boring Builds work on module and component builds, image and manifest alignment, and L1–L4 testing: the software keeps its identity, so artifact-provenance conventions, digest pinning, and existing component test investments carry over while the envelope changes. That work is ongoing, not finished — early-gate and L2 rollouts are recent — and none of it pre-qualifies the new packaging.
- Keeps the downstream end-to-end lane a reuse target rather than a rewrite: that lane currently installs through the RHAI operator, so both options must adapt its assembly step for the new envelope while retaining its evidence requirements. This continuity is a head start, not free productization; see [Build and release pipeline impact](#build-and-release-pipeline-impact).
- Lets onboarding, configuration, and lifecycle contracts be standardized against live examples before any module implementation is retired.

### Option A: cons

- Transitional module controllers remain for some time, each carrying its own RBAC, APIs, upgrade cadence, diagnostics, and ownership boundaries; the interim platform runs more controllers than a minimal design would.
- The cutover still requires substantial new work: chart packaging for every retained module operator, the build and release pipeline work in [Build and release pipeline impact](#build-and-release-pipeline-impact), extraction of embedded reconcilers into module operators, re-homing of embedded platform wiring into the consuming module operators, landing of the platform services, and DSC and DSCI intent translation. Every module operator the product ships is wrapped, thinned or not. A narrows the first cutover; it does not shrink it to zero.
- The migration work is deferred, not avoided: each retained module operator still needs its own planned, evidence-gated migration, the transition spans multiple releases instead of one, and the follow-on program must be sequenced and resourced component by component.
- Each retained module operator is qualified twice over the program's life: once as a packaged wrapper at the cutover, and again when its replacement is evidenced for retirement.
- The customer trades one large migration event for an unspecified number of smaller ones: every per-component retirement is its own migration event, with its own recovery contract and possible configuration change, spread across releases.
- Because each retirement is evidence-gated rather than scheduled, nothing in this proposal itself forces a retained module operator out of the transitional state. The program therefore requires a release-level governance cadence with actual scheduling authority over retirement cohorts, named before the first cutover — a forcing function, not an intent statement ([open question 5](#open-questions)).
- Retaining module code does not by itself replace the continuous duties the platform operator performed, and it guarantees nothing about workload continuity — both still require the migration evidence in [Migration and qualification gates](#migration-and-qualification-gates).

## Option B: replace the module-operator layer directly

### What changes at the first cutover

The platform operator and its OLM installation are removed as in A, and module wrappers are replaced at cutover by Helm-packaged components with explicit lifecycle workflows: finite install, upgrade, migration, verification, and recovery stages driven by the installer, rather than a module operator reconciling a module custom resource. A **module wrapper** here is the module operator's management package: its module custom resource and API, its reconciler deployment, and the operational surface around them — RBAC, upgrade cadence, diagnostics, status reporting. The wrapper is not the same thing as the domain controller it deploys; some modules wrap a controller that is itself worth keeping.

B removes the wrapper layer; it does not indiscriminately remove domain and workload controllers. Controllers that reconcile live workload resources — inference services, training jobs, notebooks — remain controllers under B wherever their duties are continuous by the test in [what happens after cutover](#what-happens-after-cutover). What B insists on is proof, before cutover, that every continuous duty of a removed wrapper has a replacement owner: a scoped controller, a native service, or an external provider with a versioned contract. No duty may be assigned to "Helm" when it actually requires continuous reconciliation.

### What must be re-homed upfront

Under B, before cutover, each removed module wrapper's responsibilities are re-homed and qualified: integration logic (gateway, authentication, and trust wiring), API and configuration migration, owner-reference reclassification so that removing a wrapper's custom resource cannot cascade garbage collection through the resources beneath it, finalizer and deletion behavior, runtime dependency handling, and upgrade behavior. Static chart values can express intended configuration; they cannot perform continuous coordination such as certificate rotation or dependency-driven activation.

In practice the destinations are narrower than the list suggests. Retrofitting the wiring into the component itself is mostly unavailable: many components are upstream projects that accept generic code but not distribution-owned wiring, and a downstream fork recreates the divergence the product is consolidating away. A continuous duty is left with an existing controller or a native service — extending that controller's code, RBAC, and test surface — or a newly scoped controller, which rebuilds part of the wrapper layer under a different name. A finite duty can become configuration supplied at install or configuration time, and the recurring work then lands on the administrator: settings a wrapper previously derived or reconciled itself (gateway endpoints, trust bundles, identity audiences, dependency activation) become values each installation supplies, keeps in sync across components and upgrades, and diagnoses when they drift. A middle path exists for some finite duties: the installer can recompute derived values at each plan or upgrade run, which reduces — though it does not eliminate — the administrator's recurring burden, at the cost of correctness depending on installer runs. Explicit, versioned configuration is partly a feature — it is visible and GitOps-friendly — but its recurring synchronization and drift diagnosis are real work the wrapper previously performed. At the cutover this compounds: the one event that already changes the install mechanism, the configuration APIs, and the trust model would also hand the customer every integration setting at once. Every duty from a removed wrapper therefore lands somewhere with a maintenance cost: wider or newly rebuilt platform controllers, a shared platform-integration mechanism, or a larger hand-maintained configuration surface for the user. This is why the open [continuous-integration mechanism](#responsibilities-that-must-survive) is load-bearing at the cutover for both options, and doubly so for B: it must also absorb the duties of every wrapper it removes.

### Option B: pros

- Removes redundant wrappers and their operational, security, and release boundaries earlier, instead of carrying a transitional layer through multiple releases.
- Eliminates the transitional RBAC, API, and security surface of retained wrappers entirely, rather than carrying it for an undetermined number of releases.
- Qualifies each component once rather than twice: no separate wrapper-stage packaging evidence followed later by replacement evidence.
- Establishes direct component packaging and explicit lifecycle contracts earlier; components that are already well understood reach their target shape without an interim stop.
- Avoids building module-operator packaging for components whose replacement is already known to be imminent.

### Option B: cons

- Couples every wrapper replacement to the first cutover, widening the simultaneous redesign and qualification surface and making failures harder to attribute.
- Useful runtime integration must be replaced or re-homed before cutover, with no working fallback if a replacement proves incomplete; a static chart cannot inherit continuous duties.
- Duties displaced from removed wrappers do not disappear into the envelope: they concentrate in platform controllers or a shared integration mechanism, or become administrator-supplied configuration — adding either platform-side maintenance or recurring customer-side configuration and synchronization work.
- Customer configuration and GitOps translation becomes more extensive in one step, since module APIs are replaced rather than re-packaged.
- Less continuity with module-specific implementation and test work. Shared Boring Builds infrastructure — Konflux builds, provenance conventions, test harnesses, and the L1–L3 model — is reusable by both options; the difference is that B must adapt or replace the module-specific behavior and tests at the same time as the packaging change.

## Comparison

| Aspect | Option A | Option B |
| --- | --- | --- |
| First-cutover change | Packaging, installer, DSC and DSCI translation, extraction or explicit re-homing of embedded logic | The same, plus replacement of every module wrapper and re-homing of its duties |
| Module implementations | Initially retained as-is; retired later, one at a time, evidence-gated | Replaced upfront wherever a wrapper adds no necessary continuous duty |
| Packaging envelope | New Helm charts for every retained module operator at cutover | New Helm charts for every component at cutover |
| Runtime ownership after cutover | Existing module operators keep their domains | Domain controllers and native services where duties are continuous |
| Customer configuration impact | Module configuration APIs persist; DSC and DSCI still require translation, and each later retirement is its own customer migration event | Module configuration APIs also change; broader one-step translation, plus a larger configuration surface the administrator supplies and keeps in sync |
| Qualification shape | Narrower first cutover; additional qualification per later retirement | Larger single qualification covering packaging, replacement, and cutover together |
| Boring Builds continuity | Direct: same implementations, aligned artifacts, existing component tests carry into the new envelope | Shared infrastructure only; module-specific behavior and tests adapted or replaced with the packaging change |
| Build and release pipeline | The same envelope work — packaging conventions, provenance, distribution, mirroring, and a rebuilt install lane; per-module charts start as install envelopes | The same pipeline work, plus deeper chart content (migration Jobs, gates) in every component chart, along with the per-component pipeline work to automate and evidence it |
| Long-term platform complexity | Transitional controllers persist until each retirement completes; the follow-on retirement program spans multiple releases | Wrappers gone earlier; residual complexity is whichever controllers and services are genuinely necessary |

The table is qualitative and compares the first cutover and its immediate aftermath. It makes no claim about the cumulative cost of Option A's multi-release retirement program against Option B's one-step replacement; that comparison depends on per-component outcomes the program is designed to discover. This proposal contains no effort estimates or release commitments.

## Responsibilities that must survive

For each category, the table separates finite from continuous duties. "Open" marks a design question this proposal deliberately does not settle.

| Category | Representative duties | Accountable mechanism |
| --- | --- | --- |
| Product assembly and installation (finite) | Release resolution, qualified component graphs, dependency ordering, namespaces, RBAC, pinned artifacts, bootstrap | Installer core, release records, and Helm — both options |
| Build and release pipeline (finite) | Chart packaging, chart signing and provenance, OCI distribution, image-to-chart digest binding, promotion evidence, disconnected chart and image mirroring, a downstream install lane for the new envelope | Component and release pipelines extended for the Helm envelope, driven by release records — significant, shared by both options |
| Customer configuration (finite) | Translation of DSC and DSCI intent; supported configuration surface for install, upgrade, and GitOps | New versioned configuration schema with explicit translation gates — **open**, both options. The open scope differs: A translates the DSC and DSCI surface; B also replaces module configuration APIs |
| Continuous platform integration | Trust and CA distribution and rotation — including the webhook CA-bundle provisioning and rotation OLM performs today for CSV-declared webhooks — gateway and authentication bindings, platform configuration changes while the installer is offline | **Open** for the platform services, both options. Candidates: a scoped shared service with versioned consumer contracts, provider contracts consumed by components, or component-native mechanisms. Under A, consumption is module-owned: per-module wiring is re-homed into the consuming module operator at the cutover, so the open selection covers only the platform services themselves — trust, certificate, and shared platform state many components consume — which both options must land at the cutover because the platform operator is removed under either. Selection is a cutover-blocking gate ([gates](#migration-and-qualification-gates)): the one duty with no component-level fallback. B must additionally land every removed wrapper's continuous duties somewhere at the cutover, using the [displacement destinations](#option-b-replace-the-module-operator-layer-directly), since no module operator remains to receive them |
| Runtime reconciliation | Domain resources and operands, finalizers, cleanup, workload identity | Component-owned controllers. A: retained module operators initially. B: retained domain controllers or native services |
| Visibility and support | One product status view, component health, workload verification, diagnostics, support bundles | Installation record, shared health model, and support tooling — both options |
| Migration and recovery | Fencing old writers, ownership transfer, preserved state, explicit recovery class and commit boundary | Installer core with per-transition recovery contracts — both options |
| GitOps and disconnected delivery | Rendered plans, stage results, mirror inventory for target and recovery artifacts | Render output and preflight, as in the [installer architecture](installer-architecture.md) — both options |

The continuous-platform-integration row is the load-bearing open question for both options. Neither retaining module operators (A) nor removing them (B) makes it disappear, because today those duties partly belong to the platform operator being removed.

## Migration and qualification gates

Evidence required before either option ships, drawn from the [component migration design](modular-operator-component-migration.md):

1. **Source inventory.** Every component's embedded versus standalone logic, inventoried owner references, finalizers, webhooks, stored CRD versions, and user modifications, across pristine, drifted, and partially failed installations.
2. **DSC and DSCI intent translation.** A field-level mapping with a blocking error for lossy translation, and a declared export or conversion path for existing installations. For B additionally: the same mapping and blocking-error policy for every replaced module configuration API.
3. **Single-writer handoff.** Verified fencing of the platform operator and any active writer through the installation Leases defined in the [installer architecture](installer-architecture.md), plus establishment of the target manager's stable Server-Side Apply field-manager identity, with no overlapping managers, before it writes — all with durable journals and an explicit recovery class and commit boundary for the installation-wide handoff.
4. **Qualified graphs and artifacts.** Signed release records, exact component and chart digests, and disconnected preflight covering target and source-recovery artifacts.
5. **Workload verification.** Independent probes of customer-visible behavior running before, during, and after cutover, with continuity asserted rather than inferred from healthy endpoints.
6. **GitOps ownership.** For GitOps-managed installations, rendered effects, pruning behavior, and stage results obey the customer's repository authority; operational state is never pruned from Git.
7. **Packaging qualification.**
   - For A additionally: live adoption of each retained module operator's existing OLM-created resources — deployment, service accounts, RBAC, services, webhook configuration — into Helm ownership without deletion or recreation; chart install, upgrade, rollback, RBAC scope, and health contract for every retained module operator; and, where embedded logic was extracted or re-homed, evidence that the extraction preserves prior behavior. Each retained module operator also passes the shared integration-library conformance suite.
   - For B additionally: a replacement contract, with an owner and tests, for every removed wrapper's continuous duty, and garbage-collection-safety proof — owner references reclassified and verified — before any wrapper custom resource or CRD is removed.
8. **CRD lifecycle.** For every chart that carries CRDs, under both options: explicit CRD ownership, backward-compatible version staging, stored-object migration, and conversion-webhook availability as plan stages. Helm's `crds/` behavior installs CRDs once and never upgrades or rolls them back, so no plan may rely on it for CRD transitions.
9. **Shared integration mechanism.** A chosen design — not a candidate — for shared continuous platform integration: trust and CA distribution and rotation, including the webhook certificate provisioning and rotation OLM performs today, qualified with failure evidence: rotation under failure, and correct behavior while the installer is offline. Selection is a cutover-blocking gate, because this is the one duty with no component-level fallback; a broken trust fabric at the cutover is a whole-product event, not an isolated component failure the plan's attribution machinery can absorb.

These are required evidence items, not claims that any of them are already proved.

## Long-term control plane evolution

Some components are moving toward their own non-Kubernetes control planes, such as plain REST management APIs. In the long run that changes what the platform is: its public configuration, authorization, integration, and lifecycle contracts become the boundary, and Kubernetes-native modules become one shape of component rather than the only one.

This direction is deliberately separate from the packaging migration above:

- Neither option requires adopting a non-Kubernetes platform control plane before cutover.
- Deploying a service through Helm does not require wrapping its native API in a new custom resource, and does not conflict with configuring that service through its own API.
- The installer's job for such a component is deployment, binding, discovery, and probing — not translation into Kubernetes APIs.

Treating this as a required end state would be as much a mistake as forbidding it. Components whose genuine duties are Kubernetes-native events and reconciliation keep controllers; components with strong service APIs adopt them at their own qualified pace.

## Open questions

1. The replacement customer-configuration schema and the DSC and DSCI export and translation format.
2. The mechanism that owns continuous platform integration — shared service, provider contracts, or component-native — and its scope boundary.
3. The exact component inventory: what is embedded in the platform operator today versus available standalone.
4. Component onboarding principles for new components — proposed: charts as the packaging default, controllers only with a documented continuous-duty justification, native APIs preferred where a service already has one — with final policy to be reviewed with component teams.
5. Which existing installations receive direct migration paths; in what cohorts components move; and the release-level governance cadence that assigns and reviews those cohorts — which must be named, with scheduling authority, before the first cutover.
6. Ratification of this proposal as the Red Hat AI 3.7 transition in place of the existing [hybrid management](rhoai-3.7-hybrid-management-decision.md) draft — a working-group decision to supersede the other draft, whose assets fold into this proposal rather than being discarded.
7. How the build and release pipeline work is phased alongside the cutover and the retirement program, and which chart and provenance standards are shared pipeline concerns versus per-component choices.
8. What the customer experiences upgrade by upgrade under each option — the per-release sequence of migration events for a representative installation — which the pilot's walkthroughs should demonstrate before the group decides.

## Relationship to existing drafts

The [RHOAI 3.7 hybrid management decision](rhoai-3.7-hybrid-management-decision.md) proposes retaining the platform operator and its OLM installation for components that have not migrated, converging fresh and upgraded installations on a hybrid graph. This document proposes the opposite shape for the same transition: the platform operator, its OLM installation path, and DSC and DSCI are removed at the first cutover, which is the Red Hat AI 3.7 change itself — no hybrid middle state, everything managed through the `rhai` CLI and Helm. This proposal therefore supersedes the hybrid draft as the proposed 3.7 transition, subject to the working group's ratification; this document does not rewrite the other draft, and its fate is the group's decision ([open question 6](#open-questions)). Much of it survives here regardless: the release-record manager map, the module contract and its disabled-state requirements, the migration machinery the pilot exercises on KServe, and its readiness gates fold into this proposal's gates and second-step machinery.

The [component migration design](modular-operator-component-migration.md) remains the shared reference for both options: its component classification (chart-only workload, component-owned controller, standalone module operator, shared service, external capability) applies unchanged, and Option A initially files most components under the standalone-operator class. Option B needs one qualification: the design's principle to preserve supported APIs before redesigning them does not by itself license B's module-API replacement at cutover. Where B replaces a module API, that change is a separately reviewed, versioned migration with its own recovery contract and customer transition, not a consequence of changing the packaging envelope.

No existing document is modified by this proposal, and no release date or product version is assigned here.

## Related documents and source material

- [Installer architecture](installer-architecture.md)
- [Modular operator component migration](modular-operator-component-migration.md)
- [RHOAI 3.7 hybrid management decision](rhoai-3.7-hybrid-management-decision.md)
- [Helm transition pilot](../pilot-proposal.md)
- [Shared glossary](../glossary.md)
- *OpenShift AI Installation, Upgrade & Migration Reboot* — motivating problem statement and pod context
- [Boring Builds strategy](https://docs.google.com/document/d/1UO-T_T5UNC_AveU-nyfAKvQeM7sKg_O4y1Bt_2Ru8Iw/edit) — module and component build, artifact-alignment, and L1–L4 testing work referenced by Option A
- *Onboarding Guide for ODH Operator Modules* — the module operator contract Option A initially preserves
- *Extending RHAI to Non-OpenShift Kubernetes (xKS)* — non-OLM installation precedent and platform-configuration direction
