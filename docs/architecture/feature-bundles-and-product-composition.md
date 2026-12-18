---
title: Feature Bundles and Product Composition
status: draft
date: 2026-12-15
role: product composition and packaging design proposal
---

# Feature Bundles and Product Composition

## How to review this document

This is a draft design proposal, not accepted product or packaging policy. Review sections 1–5 for the proposed decision and terminology, sections 6–9 for chart boundaries and product examples, sections 10–13 for dependency resolution and lifecycle behavior, and sections 14–18 for consequences, adoption, and open decisions.

The product and feature bundle groupings in sections 8 and 9 are **illustrative**. Product management, component owners, support, release engineering, and qualification must approve the exact names and membership before they become a supported contract. [ADR 0004](../adr/0004-product-scoped-installation.md) makes the product the release and support boundary while assigning lifecycle scope to managed units inside its composition. This document defines that composition without requiring a shared platform or feature-bundle custom resource.

Use the [shared glossary](../glossary.md) for repository-wide terms. Read the [implementation and background companion](../feature-bundle-implementation-guide.md) for source pointers, schema guidance, reuse opportunities, and a proposed engineering sequence.

## 1. Executive summary

Red Hat AI should be delivered as independent products rather than as one required RHAI platform. A product may contain a mixture of cluster-scoped shared units and namespace-scoped component instances, including units composed by the same feature bundle. Each product release declares that composition, the scope and cardinality of its managed units, and its supported integrations. Products may expose understandable **feature bundles** as required, default, or optional selections; feature-bundle identities may be reused across products without becoming required cluster custom resources.

The recommended model is:

```text
product release and installation record
    -> qualified product composition
    -> customer feature bundles
        -> scoped component and dependency units
            -> qualified releases and provider choices
```

A feature bundle is a selectable customer outcome that one or more products may reuse. It is not a synonym for a chart or a cross-product runtime platform primitive. It can select one component or several independently released components, and those components may contribute lifecycle units with different scopes. The bundle itself has no derived Kubernetes scope. Its contract separately says whether it is a one-time selection or supports multiple named instances. Each product release independently qualifies the bundle's exact component releases, providers, defaults, constraints, instantiation model, and lifecycle behavior. The product installation record identifies every resolved cluster-scoped and namespace-scoped unit.

The product should not use one authoritative umbrella chart. It should normally retain one independently versioned chart per component. A small umbrella or coordination chart is appropriate only when its children are genuinely inseparable: they have the same owner, release cadence, compatibility boundary, health boundary, and recovery boundary. Weakly coupled feature bundles remain separate so the installer can upgrade, diagnose, or disable them without changing unrelated workloads.

The component dependency inventory in [PR #6](https://github.com/red-hat-data-services/rhai-install/pull/6) is complementary to this model. It records evidence-based operator prerequisites and consumed APIs. Product release metadata supplies the customer selection, qualification, ownership, and lifecycle information that the inventory intentionally does not define.

## 2. Problem statement

The current OpenShift AI assembly is neither one application nor an arbitrary catalog of charts. The target decomposes it into products such as Inference, Training, and Agentic, each of which may contain:

- Components that must be qualified and sometimes upgraded together.
- Components with separate owners and release cadences.
- Optional product functions that customers should be able to select or omit.
- Infrastructure capabilities consumed through customer-owned integration contracts and, where justified, product-owned services.
- Platform, architecture, and accelerator variants.
- CRDs, persistent state, migrations, ownership transfers, and recovery boundaries that Helm alone cannot model safely.
- Several Red Hat AI products that reuse implementation while retaining separate release and support boundaries and explicit per-unit lifecycle ownership.

Two simple packaging choices both lose important information:

1. One product-wide umbrella chart makes the common install concise but tends to couple unrelated upgrades, values, failures, and rollback expectations.
2. A flat list of independent component charts preserves engineering autonomy but forces customers or `rhai-install` to reconstruct product composition, compatibility, dependencies, and ordering.

The missing abstraction is a supported composition layer above component charts and below the commercial product definition.

## 3. Goals

- Give customers a stable product vocabulary based on outcomes rather than repositories or controllers.
- Declare scope, cardinality, identity, and ownership for every managed lifecycle unit in a product composition.
- Keep `rhai-install` declarative: resolve signed metadata rather than hard-code every product and component combination.
- Preserve independent component ownership, builds, and release cadence where the architecture permits it.
- Express tightly coupled groups explicitly without forcing the entire product into one chart or Helm release.
- Reuse feature bundle definitions and component releases across Red Hat AI product assembly without duplicating charts.
- Resolve each dependency with one lifecycle owner and explicit consumers without assuming RHAI owns the provider.
- Permit incremental upgrades without creating unsupported combinations.
- Keep the supported unit an immutable qualified product release.
- Work with direct and GitOps execution, disconnected environments, and current OLM-to-Helm migration.

## 4. Non-goals

- Finalize commercial packaging, entitlement, support, or SKU names.
- Treat feature bundles as independently installed products or guarantee that every bundle can be upgraded or removed independently.
- Define one cluster-wide RHAI platform status API.
- Turn current DSC fields, `odh-gitops` values, repository names, or dependency-inventory component keys directly into a permanent public API.
- Replace component contracts, product releases, payload snapshots, qualification attachments, installation records, or migration contracts defined by the [installer architecture](installer-architecture.md).
- Make Helm responsible for CRD upgrades, application-data migration, ownership transfer, or product rollback.
- Allow customers to assemble arbitrary unqualified combinations of feature bundles or component versions.

## 5. Proposed terminology and decision

### 5.1 Product composition

The product release directly declares its required capabilities, customer-owned integration contracts, components, and any required, default, or optional feature bundles. It also supplies product-specific defaults, constraints, supported executor families, and the permitted scope and cardinality of each managed lifecycle unit. A separate product-profile object is unnecessary when the release represents one supported product composition.

A named product profile is optional. Introduce one only when the same product release must offer multiple independently supported deployment shapes. Published profiles must be fully expanded rather than inheriting from one another.

### 5.2 Feature bundle

A feature bundle is a reusable customer-selectable outcome such as data science workspaces, AI pipelines, distributed training, model serving, or AI safety and evaluation. Two or more products may reference the same feature-bundle identity when they offer the same outcome.

Feature bundle names should remain stable when implementation changes. A feature bundle can select several components, and one component can contribute to more than one feature bundle. Reuse does not require every product to use identical artifacts: each product release declares whether the bundle is required, default, or optional and qualifies its exact components, versions, provider choices, configuration, support level, and instantiation model. Feature bundles may depend on other feature bundles or on internal dependencies, but customers should not have to select internal implementation services individually. A shared feature-bundle identity does not create cross-product lifecycle coupling, a shared runtime controller, or a `FeatureBundle` custom resource, and it is not the unit of installation identity.

A bundle may be a one-time product selection, such as enabling model-serving capability, while the APIs it installs support many namespaced workloads. Another bundle, such as an experiment-tracking outcome, may support multiple named instances. That distinction is explicit bundle policy; it is not inferred from whether any resolved component or dependency owns cluster-scoped resources.

### 5.3 Component

A component remains an independently owned product building block. Its versioned component release contains the machine-readable metadata previously described as its component contract: immutable build-input identity and output slots, dependencies, configuration, ownership, health, lifecycle, diagnostics, and recovery behavior. The qualification attachment's executable inventory binds those slots to exact chart and image digests for the qualified target ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)). Its primary chart packages workloads and any component-owned runtime controller.

### 5.4 Dependency

A dependency is a named implementation or environmental requirement of a feature bundle or component, such as certificate issuance, Gateway API, workload queueing, observability storage, object storage, or accelerator enablement. Its release definition lists the qualified ways to satisfy it: installer-managed through Helm, adopted under an explicit ownership-transfer contract, or customer-managed under a conformance contract. An existing OLM-backed provider is customer-owned external infrastructure unless a future decision defines and qualifies a first-class OLM provider contract.

The requirement and its provider choices remain distinct fields in the data, but they form one dependency concept. The resolver selects one qualified provider mode and lifecycle owner for each dependency. Customer-owned infrastructure is the default for Gateway API implementations, ingress, identity, storage, certificates, and observability unless a product release explicitly includes and scopes a provider.

### 5.5 Managed-unit scope

Products and feature bundles do not have one lifecycle scope. A single product or bundle may combine cluster-scoped shared units with one or more namespace-scoped instances.

- A **cluster-scoped unit** has cluster-wide identity and a declared singleton or keyed cardinality. It may be consumed by multiple feature bundles or products only under one lifecycle owner and compatible version constraints.
- A **namespace-scoped unit** has an instance name and namespace and may permit multiple coexisting instances.

Component and dependency contracts declare the lifecycle units they contribute. A feature bundle composes those units and declares its selection or named-instance policy; it does not acquire the broadest scope of its graph. A component can contribute units at more than one scope, so scope is not inferred mechanically from a chart or assigned once to the entire component. Multiple namespace-scoped instances or versions are supported only when their shared cluster-scoped APIs, webhooks, storage, fields, and providers can coexist.

### 5.6 Shared providers and qualified combinations

A cluster-scoped dependency does not make a consuming feature bundle cluster-scoped. Several named bundle instances or namespace-scoped unit instances may reference one provider when its contract permits sharing and their exact version, API, webhook, field-ownership, and configuration requirements are compatible. The provider retains one lifecycle owner. Plans calculate all known consumers and choose one qualified action: install, adopt, reuse, or bind to a customer-owned provider. Disablement and removal retain the provider while another qualified or unmanaged consumer needs it.

Cross-product reuse does not make the first consuming product the permanent implicit owner. An installer-managed shared provider has a stable provider record and cluster lifecycle manager independent of product installation identity. Its immutable component release names the engineering owner, publishing authority, signer namespace, and security-advisory owner; each consuming product release and qualification scope separately establishes product support eligibility. Transferring cluster lifecycle management changes neither artifact publication authority nor any consuming product's support qualification. Removing the product that first requested it either preserves an independent provider Helm release or GitOps application, performs a qualified ownership handoff while holding every provider and consumer lock, or blocks. Customer-owned providers retain their external owner and are referenced, never adopted merely because several products consume them.

Every consuming product release pins the same exact provider component release, and each qualification scope pins the same executable manifest digests for its shared provider. A provider upgrade may commit only when every installed consumer already qualifies the target component release and applicable manifest digests; otherwise the installer blocks or uses one explicit aggregate cross-product plan and commit boundary. That aggregate transaction holds the provider and all consumer Leases, records the provider and consumer targets as pending under one transition ID, and commits them through one compare-and-swap decision and epoch before idempotent record finalization; failure before that decision can roll back, while failure after it can only resume finalization. A provider-only security fix is published through a new z-stream of each consuming product, while unchanged product artifacts carry forward and platform or accelerator scopes qualify independently.

The metadata model must express mixed-scope graphs, but a product release supports only the exact bundle selections, bundle-instantiation policies, unit combinations, provider modes, and coexistence constraints it qualifies. Expressiveness is not permission for arbitrary combinations.

### 5.7 Packaging decision

The proposed default is:

- One primary chart artifact per component release. Each independently targetable managed-unit instance receives a stable native Helm release in direct mode or independently reconcilable application identity in GitOps mode; a source inside a multi-source application is not an independent lifecycle boundary ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)).
- No authoritative product-wide umbrella chart.
- Product composition and feature bundles declared by signed release metadata.
- Product installation records contain the identity, scope, cardinality, and owner of every resolved managed-unit instance.
- Small coordination charts only for proven lockstep groups, as the rare exception to independent chart lifecycles.
- One installer plan and product commit point for an operation, even when the plan applies several native Helm releases or independently reconcilable GitOps applications.
- Resolver-derived change closures for incremental upgrades, subject to complete product qualification.

## 6. Logical model

```text
                product installation record
                              |
                              v
                         resolved product release
                                      |
                                      v
        +---------------------- product composition ---------------------+
        |         required + default + optional feature bundles         |
        +-----------------------------+----------------------------------+
                                      |
                                      v
                    +-----------------+-----------------+
                    |                                   |
        feature bundle: model-serving        feature bundle: ai-pipelines
                    |                                   |
                    v                                   v
          components: KServe + AI Gateway       component: AI Pipelines
          |          |          |                      |
          v          v          v                      v
        charts    lifecycle metadata             pipelines chart
          |          |                                  |
          +----------+----------------+-----------------+
                                      |
                              dependencies
                                      |
               +----------------------+---------------------+
               |                      |                     |
         Gateway API               JobSet             certificates
               |                      |                     |
       platform or managed     OLM or Helm choice     external or managed
```

Release identity uses the product release, payload snapshot and qualification artifacts adopted by [ADR 0009](../adr/0009-product-composition-and-release-metadata.md). This proposal uses the shorter phrase **resolved product release** when their internal distinction is not important. The feature bundle layer does not create a second release universe or a shared cluster control plane.

## 7. Choosing chart and component boundaries

### 7.1 Signals that components belong in one tightly coordinated group

Group components when most of the following are true:

- The same team owns their release and support lifecycle.
- They are versioned and qualified in lockstep.
- Neither is useful or healthy without the other.
- Their public APIs, data migrations, or stored schemas must change together.
- They share one recovery boundary and cannot be rolled back independently.
- Their installation order is part of one invariant rather than an ordinary dependency.
- They require a single security or certification boundary.
- Separating them would expose internal configuration that customers should never manage.

Even then, one feature bundle does not require one chart. Separate charts may be retained for ownership or deployment reasons. Component constraints tell the resolver when they must participate in one change closure.

### 7.2 Signals that components or feature bundles should remain separate

Separate them when most of the following are true:

- They have distinct owners or release cadences.
- One remains useful and supportable when the other is absent.
- Their integration is through a versioned API or capability contract.
- They can be installed, upgraded, verified, recovered, and diagnosed independently.
- Their failure domains and privileges differ materially.
- Customers may reasonably select one without the other.
- A security fix should be able to change one without restarting the other.
- Their support levels or platform availability differ.

### 7.3 When to use a coordination chart

A coordination chart is acceptable when Helm dependency rendering genuinely simplifies a tightly coupled group and does not become the authority for product compatibility. Its dependencies must be pinned, its values surface narrow, and its exact executable artifacts must remain visible in the qualification attachment's executable inventory. It is the exception to the independently targetable deployment rule that [ADR 0003](../adr/0003-helm-orchestration-and-journal.md) proposes, justified group by group with shared targeting and recovery boundaries — never a product- or bundle-level composition mechanism.

Do not use a coordination chart merely to obtain one command. `rhai` already provides the product-level command and can coordinate several releases with better ordering, recovery, and status than a large umbrella chart.

## 8. Proposed feature bundle catalog

The following is an illustrative catalog for planning and ownership discussions. Names and membership require product review.

| Feature bundle | Customer outcome | Likely implementation contributors | Packaging observation |
| --- | --- | --- | --- |
| Data science workspaces | Interactive notebook and development environments | Workbenches, dashboard extensions, images | Separate from serving and pipelines; independently useful |
| AI pipelines | Reproducible workflow orchestration and metadata | AI Pipelines, Argo/metadata operands | Independent feature bundle with storage and database dependencies |
| Distributed compute | Scalable Python compute | Ray | Can support workspaces, pipelines, and training without becoming part of each chart |
| Distributed training | Scheduled multi-node training | Trainer, Kueue integration, JobSet; optionally Ray | Several components whose constraints determine the safe change closure |
| Data processing | Distributed data workloads | Spark Operator | Weakly coupled to workspaces and pipelines through contracts |
| Model serving | Deploy and operate predictive and generative models | KServe, serving runtimes, gateway integration | Core serving components; platform adapters remain separate artifacts |
| Inference serving | Run a portable inference-serving stack on xKS | Qualified inference runtimes and portable endpoint integration | Must avoid OpenShift-only APIs and document how it differs from Model serving |
| Optimized inference | High-performance and distributed inference | KServe paths, LWS, JobSet, optimized runtimes, Model Express | Tighter qualification boundary than generic serving |
| Managed model access | Governed shared model endpoints and consumption | AI Gateway, MaaS portal, batch gateway | Depends on serving and gateway/auth dependencies but may have separate lifecycle |
| Model registry and catalog | Discover, govern, and promote model assets | AI Hub / Model Registry and catalog | May split later if ownership or lifecycle diverges |
| Data and feature management | Feature store, data registry, and data connections | Data component, Feast, Data Registry, Data Connect Hub | Several sub-capabilities may need separate component boundaries as contracts mature |
| Experiment tracking | Record runs, metrics, and artifacts | MLflow tracking service and qualified integrations | Candidate for named instances; current and desired controller, CRD, RBAC, storage, and migration boundaries require a separate component deep dive |
| AI safety and evaluation | Guardrails, evaluation, explainability, and risk evidence | TrustyAI, EvalHub and related workloads | Integrates with serving but should not force serving upgrades unnecessarily |
| Agentic AI | Develop and operate agent, MCP, and retrieval workflows | MCP Lifecycle, Open GenAI Stack and related services | Emerging feature bundle; component boundaries should follow API and support maturity |
| Agent sandboxing | Run policy-controlled agent workloads on xKS | Sandbox API/controller provider, OpenShell or selected client, policy integration | Bundle acceptance includes both an allowed workload and a controlled denial |
| AI observability | Metrics, traces, logs, usage, and AI workload views | Monitoring component, COO, OpenTelemetry, Tempo/Loki integrations | Customer-visible feature bundle over internal shared services and providers |
| Fleet and grid operations | Coordinate AI services across sites or clusters | AI Grid, enrollment, ingress/provider gateways, hub/spoke observability | Cross-cluster lifecycle likely requires coordinated components |
| Model optimization | Quantize, compress, tune, or otherwise prepare models | Optimization toolchains and images | Shared logically across host and OpenShift products; executor-specific implementation |

Internal components and lifecycle artifacts should not normally appear as selectable feature bundles. Examples include the product foundation, dashboard shell, installation records, CRD lifecycle artifacts, platform adapters, internal database providers, and compatibility or migration machinery.

## 9. Illustrative Red Hat AI product compositions

These compositions show how one feature bundle catalog could support the portfolio without copying charts. They are architectural examples, not statements of current entitlement or support. Each would normally be expanded into its own product release; a named profile is needed only if one release supports multiple qualified shapes.

| Product | Required or characteristic feature bundles | Common optional feature bundles | Executor and platform notes |
| --- | --- | --- | --- |
| Red Hat AI Inference | Inference serving, optimized inference, health and operational integration | Managed model access, safety/evaluation, observability, model optimization, grid operations | Mixed-scope composition: shared cluster units plus namespaced workloads or configuration; Gateway and ingress providers remain customer-owned |
| Red Hat AI Training | Distributed training and related scheduling integration | Distributed compute, data processing, tracking | Separate product boundary; cluster capabilities are consumed through explicit contracts |
| Red Hat AI Agentic | Agent sandboxing | Safety/evaluation and observability | Separate product boundary; exact membership remains illustrative |
| Red Hat Enterprise Linux AI | Model optimization, local inference, model and runtime management | Hardware-specific acceleration and selected development workflows | Host executor rather than Helm; reuses feature bundle vocabulary and qualification concepts |
| Red Hat AI Enterprise | Qualified enterprise composition spanning OpenShift and host AI outcomes | Product-approved combinations of OpenShift AI, inference, and RHEL AI feature bundles | Composition and entitlement policy must not duplicate component releases |
| Red Hat AI Factory with NVIDIA | Enterprise AI composition plus NVIDIA-qualified acceleration, optimized inference, training, observability, and infrastructure integration | Product-approved workspaces, pipelines, agentic AI, safety/evaluation, and fleet operations | Accelerator variant and dependency choices; NVIDIA prerequisites attach conditionally to selected GPU workloads |

### 9.1 Red Hat AI Inference

The [pilot](../pilot-proposal.md#selected-pilot-bundles) distinguishes **Inference serving** on portable Kubernetes from **Model serving** in OpenShift AI. An inference product release qualifies its own serving runtimes, integrations and optional capabilities even if it reuses a component with OpenShift AI. The product exposes supported Gateway API and route attachment points. The customer owns the provider and `rhai` assists with discovery and wiring.

### 9.2 Red Hat Enterprise Linux AI

RHEL AI demonstrates why a feature bundle cannot mean a Helm chart. Model optimization and inference are shared customer concepts, but their host implementation uses RPM, image, system service, container, or host-lifecycle artifacts. A common release catalog can describe the feature bundle and qualification relationship while executor-specific components implement it.

### 9.3 Red Hat AI Enterprise

AI Enterprise is best modeled as a qualified product composition over reusable feature bundle and component definitions, not a forked set of charts. Its release metadata records which cross-product combinations and transitions are supported. Product identity and entitlement remain outside Helm dependencies.

### 9.4 Red Hat AI Factory with NVIDIA

The NVIDIA offering should add qualified accelerator and infrastructure dependency choices to selected feature bundles. The NVIDIA GPU Operator and Node Feature Discovery should be installed or adopted once even when workspaces, training, pipelines, and serving all request GPU support.

## 10. Relationship to the dependency inventory

The dependency inventory and this proposal describe different layers:

| Concern | Dependency inventory | Feature bundle and product-composition design |
| --- | --- | --- |
| Question answered | What external operators and APIs does this component require or consume? | What does the customer select, and what is the qualified component and dependency graph? |
| Primary key | Implementation component | Product release, feature bundle, component, and dependency |
| Dependency shape | Flat, transitively complete operator list with conditions | Qualified graph with composition, lifecycle, and compatibility constraints |
| Install mechanism | Evidence for OLM or Helm alternatives | Dependency definition distinguishes installer-managed Helm from customer-owned external choices, including discovery-only OLM providers |
| Version meaning | Research pins, OLM channels, chart versions | Exact qualified release artifacts and supported transitions |
| Upgrade boundary | Not represented | Resolver-derived change closure and product commit behavior |
| Status | Research; explicitly not installable release metadata | Accepted release model ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)) |

The inventory should feed the component-contract and resolver work, not be copied directly into the customer API. In particular:

- `platform` means a normalized multiply used dependency, not a customer feature bundle or lifecycle owner.
- `accelerators` identify cross-cutting prerequisites, not a universal always-installed stack.
- `components` follow implementation ownership boundaries that may be finer or coarser than customer feature bundles.
- A shared dependency proves reuse, not that its consumers must share one chart or change closure.
- A flat dependency closure helps preflight and provider resolution but does not establish compatibility, ordering, or recovery policy.

### 10.1 Example: model serving

The current inventory shows that KServe supplies both cluster-oriented APIs such as `ClusterServingRuntime` and namespaced APIs such as `InferenceService` and `ServingRuntime`. It can also require LWS, JobSet, RHCL, Gateway API, cert-manager, Cluster Observability, OpenTelemetry, or Sail on qualified paths. Model Serving therefore cannot be classified accurately with one scope. A release can select the bundle once, install or reuse its shared controller, APIs, and providers, and still support many namespaced serving workloads or configuration instances.

### 10.2 Example: distributed training

The illustrative catalog maps Distributed Training to Trainer and JobSet. The inventory records JobSet as a required Trainer dependency and shows both `ClusterTrainingRuntime` and namespaced `TrainingRuntime` and `TrainJob` APIs. One qualified Trainer and JobSet control plane can therefore serve multiple namespaced training instances. A second namespace's training units reuse the compatible providers; they do not reinstall them or turn the entire bundle into a cluster-scoped object.

### 10.3 Example: shared acceleration and observability

The inventory records NFD and the NVIDIA GPU Operator as conditional prerequisites for GPU-enabled serving, training, distributed inference, notebooks, and pipelines. Likewise, monitoring can require cert-manager and conditionally consume Cluster Observability, OpenTelemetry, Loki, and Tempo providers. These are shared dependency relationships, not evidence that every consuming bundle has cluster scope. The resolver installs, adopts, or reuses one qualified provider and retains it while any consumer remains.

### 10.4 Example: workspaces and pipelines

Workspaces and pipelines can integrate closely in the user journey without sharing one upgrade boundary. Component constraints allow an urgent pipeline or workbench update to leave the other Helm release and workload unchanged. Their qualified component-release metadata defines the supported integration.

## 11. Release metadata model

The exact schema remains an implementation decision. The [product composition and release metadata](product-composition-and-release-metadata.md) design shows the accepted four-kind metadata examples; the following excerpt is a composition sketch for this proposal, not a competing wire schema. It is illustrative and omits signatures, full digests, recovery details, and the executable inventory:

```yaml
product:
  id: red-hat-ai-inference
  version: 3.8.0

featureBundles:
  inference-serving:
    selection: required
    instantiation: SingleSelection
    components:
      - kserve
      - aigateway
    dependencies:
      - gateway-api
      - certificates

  optimized-inference:
    selection: default
    instantiation: SingleSelection
    requiresFeatureBundles:
      - inference-serving
    components:
      - model-express
    dependencies:
      - name: leader-worker-set
        when: distributed-serving
      - name: job-set
        when: distributed-serving

  ai-observability:
    selection: default
    instantiation: SingleSelection
    components:
      - monitoring

  ai-safety-evaluation:
    selection: optional
    instantiation: SingleSelection
    components:
      - trustyai

components:
  kserve:
    release: sha256:<component-release>
    lifecycleUnits:
      - id: controller
        scope: Cluster
        cardinality: OnePerCluster
      - id: serving-configuration
        scope: Namespace
        cardinality: Multiple
  aigateway:
    release: sha256:<component-release>
  model-express:
    release: sha256:<component-release>
  monitoring:
    release: sha256:<component-release>
  trustyai:
    release: sha256:<component-release>

dependencies:
  gateway-api:
    sharing: Shared
    cardinality: OnePerCluster
    providers:
      - mode: external
        ownership: customer
        integration: sha256:<gateway-integration-contract>
  certificates:
    sharing: Shared
    cardinality: OnePerCluster
    providers:
      - mode: external
```

OLM-backed dependencies are customer-owned external providers in this target model. The installer may discover and validate their APIs, versions, and ownership, but creating or upgrading `Subscription`, `OperatorGroup`, catalog, InstallPlan, CSV, generated RBAC, or shared CRDs is not an implied dependency-provider mode. A future product that needs to own that lifecycle requires a first-class OLM provider contract and qualification decision.

The qualification attachment's executable inventory replaces logical component artifacts with exact platform- and accelerator-specific chart, image, CRD, workflow, and collector digests for each qualified scope. An optional named profile can supply another fully expanded `selection` map, but it cannot broaden what the product release and qualification scopes cover.

## 12. Resolution and planning

For an install or upgrade, the shared core should:

1. Resolve the requested product version, payload snapshot and applicable qualification scope.
2. Validate requested feature-bundle selections or named instances, component instances, namespaces, cluster-scoped units, sharing rules, and coexistence policies against observed installations.
3. Load the product's feature bundle selection policy and, when applicable, one named profile.
4. Normalize requested feature bundle enablement and configuration.
5. Add required feature bundles and reject conflicts or unsupported selections.
6. Expand selected bundles into component releases and lifecycle metadata.
7. Evaluate conditional dependencies against the selected paths and observed cluster.
8. Union dependency requirements and select one qualified provider mode and lifecycle owner for each, preferring compatible customer-owned infrastructure unless the product release says otherwise. When competing requests admit different versions of one shared dependency, select the newest candidate that satisfies every consumer and whose complete resolved graph satisfies the release's exact qualification; block before planning advances if no candidate forms a qualified complete graph ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)).
9. Calculate the smallest qualified change closure from component constraints.
10. Order CRD, dependency, integration, component, migration, and verification stages.
11. Present the resulting plan, including cluster-scoped mutations, customer-owned wiring, and unchanged components, before mutation.

The resolver must explain why every transitive item appears. A plan should be able to report, for example, that `leader-worker-set` is included because optimized inference selected a distributed-serving path, rather than exposing only a flattened operator list.

## 13. Installation, upgrade, disablement, and removal

### 13.1 Installation

Each installation record stores cluster identity, product identity, installation identity, optional profile name, selected feature bundle identifiers or named bundle instances, resolved component releases, customer-owned integration bindings, dependency choices, and exact artifacts. For every managed unit it also stores scope, cardinality, lifecycle owner, sharing policy, instance identity, and namespace when applicable. In direct mode, the shared core installs independently targetable chart deployments as separate Helm releases in dependency order; prerequisite checks complete before dependents start ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)). Helm release metadata remains implementation state rather than product identity.

### 13.2 Upgrade

An upgrade can target one feature bundle or named bundle instance while retaining qualified versions of unrelated components and instances. The resolver derives the required closure, including shared dependencies and consumers, and the complete graph must still belong to one immutable product release's compatibility envelope. Independent builds do not authorize unsupported independent upgrades.

For a named instance, the product release declares every exact permitted source and target version, coexistence constraints, and recovery contract. The plan locks and changes only that instance's declared lifecycle and data boundaries. It must prove that an untouched peer receives no chart revision, workload restart, data migration, or managed-field change. A component version published after the product release requires a new product release that qualifies the resulting complete graph, except for a compatible optional runtime within an approved feature's scope, which [ADR 0009](../adr/0009-product-composition-and-release-metadata.md) qualifies through a signed payload refresh.

### 13.3 Disablement

Disabling a feature bundle is a planned lifecycle operation. Component-release metadata declares whether workloads stop, custom resources remain, data is retained, dependencies remain because of other consumers, and re-enablement is supported.

### 13.4 Removal

Removal must not be inferred from a Helm dependency or Git declaration disappearing. The plan uses component retention policies, checks managed and discovered consumers of shared dependencies, and classifies every resource as delete, retain, orphan, or transfer before mutation. Customer data, custom resources, PVCs, and CRDs are retained by default. Direct mode invokes Helm uninstall only after that policy is resolved; GitOps mode removes desired declarations only through a reviewed stage that prevents unsafe pruning. The operation records a bounded tombstone and uses its declared recovery class and commit boundary.

### 13.5 Recovery

One product operation retains the installation-level checkpoint and recovery model. Component-level steps contribute evidence to that operation and may have their own idempotent reversal actions. A derived change closure does not create an independent product commit point.

## 14. User experience

The public selection model should begin with a product and product release. A profile or feature-bundle choice appears only when that product offers it. Instance names and namespaces are requested only when the feature-bundle contract exposes named instances; the resolver maps that intent to the appropriate managed units. Component and dependency details remain visible in plans, status, and diagnostics for administrators, but they are not the normal configuration surface.

These illustrative commands use the [draft CLI contract](../cli/cli-interface.md#rhai-bundles). The example product in section 11 already requires `inference-serving`, so the administrator does not need to enable it. The product and bundle IDs are examples outside the local mock catalog.

```text
rhai product list
rhai install --product red-hat-ai-inference --release 3.8.0 --dry-run
rhai upgrade --installation <id> --enable experiment-tracking --config tracking-research.yaml --dry-run
```

In this illustration, `tracking-research.yaml` uses the canonical `bundleInstances` list to identify the bundle ID, instance name, and requested namespace where the contract requires one. Guided installation produces the same fields. The stable public selector is installation ID plus bundle ID and instance name; namespaces and managed units are resolved details. The CLI contract defines plan digest, approval, direct/GitOps parity, and immutable product resolution.

Status should show both views:

```text
Product: red-hat-ai-inference 3.8.0
Feature bundles:
  inference-serving      Ready       components kserve, aigateway
  optimized-inference    Ready       component model-express
  ai-observability       Degraded    dependency coo is unavailable

Managed units:
  cluster/kserve-controller          Ready
  namespace/team-a/serving           Ready
  cluster/leader-worker-set          Ready

Implementation:
  kserve                 0.16.2      Helm release rhoai-kserve
  aigateway              1.3.0       Helm release rhoai-aigateway
  leader-worker-set      stable-v1   externally managed OLM provider
```

## 15. Advantages and disadvantages

### 15.1 Product-wide umbrella chart

Advantages:

- Familiar one-command Helm installation.
- Centralized defaults and dependency wiring.
- Straightforward chart discovery for small products.

Disadvantages:

- Couples unrelated chart revisions and values changes.
- Makes chart success look like product transactionality when migrations and data are not atomic.
- Increases merge, ownership, testing, and release bottlenecks.
- Encourages customers to treat arbitrary values combinations as supported.
- Makes partial upgrades, diagnosis, and provider ownership harder.
- Creates a second composition authority beside signed release metadata.

### 15.2 Flat independent charts coordinated directly by the installer

Advantages:

- Strong component autonomy and incremental delivery.
- Smaller blast radius and clearer chart ownership.
- Better reuse across products and platforms.

Disadvantages:

- Pushes too much component knowledge into the installer.
- Exposes implementation details unless another abstraction is added.
- Can produce unsupported skew without qualified composition metadata.
- Makes common user outcomes difficult to discover and configure.

### 15.3 Independent charts plus feature bundles and product composition

Advantages:

- Preserves component autonomy while giving customers a product-level experience.
- Makes coupling and upgrade boundaries explicit rather than deriving them from repository layout.
- Reuses component releases and stable feature-bundle identities across products without copying charts.
- Lets release qualification constrain combinations independently of what Helm can render.
- Gives the installer declarative inputs for resolution, explanation, mirroring, and planning.

Disadvantages:

- Introduces schemas and governance above Helm.
- Requires feature bundle and component owners to maintain compatibility and lifecycle contracts.
- Requires careful UX when a feature bundle spans multiple components or a component contributes to several feature bundles.
- Adds qualification work for product compositions and feature-bundle-scoped upgrade paths.

## 16. Alternatives rejected

### 16.1 Make every feature bundle exactly one Helm chart

Rejected because user outcomes and engineering ownership do not always align. It would force unrelated code into one chart or create artificial user-facing feature bundles for internal services.

### 16.2 Expose dependency-inventory components as the feature bundle list

Rejected because the inventory follows implementation and evidence boundaries. Entries such as Dashboard, DatabaseService, and Monitoring do not consistently represent customer-selectable outcomes, while one customer feature bundle may span several entries.

### 16.3 Let Helm dependencies define product qualification

Rejected because chart dependency constraints cannot express the complete product compatibility envelope, platform variants, support levels, migration edges, or recovery contracts.

### 16.4 Generate one umbrella chart and treat it as authoritative

Rejected because it duplicates release metadata and weakens incremental lifecycle control: a single release-scoped hook timeline destroys the per-component sequence of lifecycle facts, shared dependencies clash with their standalone owners, and a generated artifact invites direct installation outside the reviewed plan. [ADR 0003](../adr/0003-helm-orchestration-and-journal.md) records the orchestrated-release machinery this proposal uses instead.

## 17. Adoption sequence

1. Approve product installation, managed-unit scope, feature bundle, component, dependency, and customer-owned integration terminology.
2. Add feature-bundle selection or named-instance policy, managed-unit scope, cardinality, sharing policy, instance identity, component references, integration contracts, and dependency choices to the product-release and installation-record schema prototypes.
3. Use the dependency inventory to seed component requirements, retaining evidence and conditional paths.
4. Select the pilot bundles and environments in the follow-on validation plan rather than making them part of this architecture decision.
5. Resolve and plan the selected bundles through direct and GitOps executors without adding bundle-specific branches to the shared core.
6. Prove each bundle's independent workload acceptance criteria.
7. Prove one named instance update leaves its peer and unrelated product installations, Helm revisions, workload templates, data, and managed fields unchanged.
8. Add shared-dependency consumer calculation, provider ownership policy, and disablement behavior.
9. Validate a mixed-scope feature bundle with multiple namespace-scoped unit instances reusing one compatible cluster-scoped provider.
10. Require qualification evidence before any illustrative composition becomes supported metadata.

## 18. Acceptance criteria and open decisions

The design is successful when:

- A maintainer can add a feature bundle or change product composition through release metadata without editing installer control flow.
- A maintainer can add cluster-scoped and namespace-scoped managed units to one product through release metadata without editing installer control flow.
- One feature bundle can compose cluster-scoped and namespace-scoped units without receiving a derived scope.
- The resolver explains the complete selected and transitive graph.
- Customer-owned providers retain their owner while product-side bindings are planned explicitly.
- Shared dependencies are not removed while another product installation consumes them.
- One feature bundle or named instance's derived change closure can be upgraded without changing its peers or unrelated Helm revisions when one product release qualifies the complete resulting graph.
- Multiple named bundle instances or namespace-scoped unit instances retain independent identity, status, upgrade, and removal boundaries while reusing qualified cluster-scoped providers in the same product.
- Tightly coupled components can coordinate several charts and one recovery boundary without requiring a product-wide umbrella chart.
- Direct and GitOps modes produce the same normalized qualification projection: qualified product graph, executable artifact digests, customer-visible behavior, lifecycle checkpoints, recovery outcomes, and product support state. Deployer identities, field managers, native Helm revisions versus GitOps sync identities, and equivalent hook-versus-Job mechanics remain mode-specific and are compared only against their declared ownership, isolation, and cleanup invariants.
- The public interface uses product and installation language while plans and diagnostics retain feature-bundle and component-level detail.

Open decisions:

1. Whether feature bundles can have independently configured sub-capabilities or whether those become separate feature bundles.
2. Which component changes and derived change closures are allowed within a product z-stream.
3. How cross-product assembly references component release identities without creating circular release ownership.
4. Whether dependency provider choice is fixed by the product release or may be narrowed by cluster policy.
5. How entitlement and disconnected mirroring constrain product composition without leaking registry mechanics into feature bundle schemas.
6. Which current DSC and DSCI fields map to feature bundles, configuration, internal services, or deprecated compatibility surfaces.
7. Which OpenShift AI groups are sufficiently coupled to justify a coordination chart.
8. How RHEL AI and OpenShift executors share feature bundle identity while retaining different artifacts and lifecycle contracts.
9. Which products, if any, need optional named profiles within one immutable release.
10. The exact feature-bundle schema for one-time selection versus multiple named instances.
11. The exact per-unit schema for scope, cardinality, sharing policy, ownership, instance identity, and compatible mixed-version instances.
12. Which customer-owned integrations `rhai` may apply with approval and which it may only render or validate.
