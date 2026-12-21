---
title: Feature bundle candidates and portfolio examples
status: draft
date: 2026-12-19
role: exploratory catalog
---

# Feature bundle candidates and portfolio examples

These examples preserve the catalog from the earlier composition study. See [Product composition and release metadata](../architecture/product-composition-and-release-metadata.md) for the proposed model, the [pilot](../pilot-proposal.md#selected-pilot-bundles) for selected outcomes and the [dependency inventory](../inventory/modules/README.md) for component requirements.

## Proposed feature bundle catalog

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
| Experiment tracking | Record runs, metrics, and artifacts | MLflow tracking service and qualified integrations | Current and desired controller, CRD, RBAC, storage, and migration boundaries require a separate component deep dive |
| AI safety and evaluation | Guardrails, evaluation, explainability, and risk evidence | TrustyAI, EvalHub and related workloads | Integrates with serving but should not force serving upgrades unnecessarily |
| Agentic AI | Develop and operate agent, MCP, and retrieval workflows | MCP Lifecycle, Open GenAI Stack and related services | Emerging feature bundle; component boundaries should follow API and support maturity |
| Agent sandboxing | Run policy-controlled agent workloads on xKS | Sandbox API/controller provider, OpenShell or selected client, policy integration | Bundle acceptance includes both an allowed workload and a controlled denial |
| AI observability | Metrics, traces, logs, usage, and AI workload views | Monitoring component, COO, OpenTelemetry, Tempo/Loki integrations | Customer-visible feature bundle over internal shared services and providers |
| Fleet and grid operations | Coordinate AI services across sites or clusters | AI Grid, enrollment, ingress/provider gateways, hub/spoke observability | Cross-cluster lifecycle likely requires coordinated components |
| Model optimization | Quantize, compress, tune, or otherwise prepare models | Optimization toolchains and images | Shared logically across host and OpenShift products; executor-specific implementation |

Internal components and lifecycle artifacts should not normally appear as selectable feature bundles. Examples include the product foundation, dashboard shell, installation records, CRD lifecycle artifacts, platform adapters, internal database providers, and compatibility or migration machinery.

## Illustrative Red Hat AI product compositions

These compositions show how one feature bundle catalog could support the portfolio without copying charts. They are architectural examples, not statements of current entitlement or support. Each would normally be expanded into its own product release; a named profile is needed only if one release supports multiple qualified shapes.

| Product | Required or characteristic feature bundles | Common optional feature bundles | Executor and platform notes |
| --- | --- | --- | --- |
| Red Hat AI Inference | Inference serving, optimized inference, health and operational integration | Managed model access, safety/evaluation, observability, model optimization, grid operations | Shared controllers serve namespaced workloads. Gateway and ingress providers remain customer-owned |
| Red Hat AI Training | Distributed training and related scheduling integration | Distributed compute, data processing, tracking | Separate product boundary; cluster capabilities are consumed through explicit contracts |
| Red Hat AI Agentic | Agent sandboxing | Safety/evaluation and observability | Separate product boundary; exact membership remains illustrative |
| Red Hat Enterprise Linux AI | Model optimization, local inference, model and runtime management | Hardware-specific acceleration and selected development workflows | Host executor rather than Helm; reuses feature bundle vocabulary and qualification concepts |
| Red Hat AI Enterprise | Qualified enterprise composition spanning OpenShift and host AI outcomes | Product-approved combinations of OpenShift AI, inference, and RHEL AI feature bundles | Composition and entitlement policy must not duplicate component releases |
| Red Hat AI Factory with NVIDIA | Enterprise AI composition plus NVIDIA-qualified acceleration, optimized inference, training, observability, and infrastructure integration | Product-approved workspaces, pipelines, agentic AI, safety/evaluation, and fleet operations | Accelerator variant and dependency choices; NVIDIA prerequisites attach conditionally to selected GPU workloads |

### Red Hat AI Inference

The [pilot](../pilot-proposal.md#selected-pilot-bundles) distinguishes **Inference serving** on portable Kubernetes from **Model serving** in OpenShift AI. An inference product release qualifies its own serving runtimes, integrations and optional capabilities even if it reuses a component with OpenShift AI. The product exposes supported Gateway API and route attachment points. The customer owns the provider and `rhai` assists with discovery and wiring.

### Red Hat Enterprise Linux AI

RHEL AI demonstrates why a feature bundle cannot mean a Helm chart. Model optimization and inference are shared customer concepts, but their host implementation uses RPM, image, system service, container, or host-lifecycle artifacts. A common release catalog can describe the feature bundle and qualification relationship while executor-specific components implement it.

### Red Hat AI Enterprise

AI Enterprise could reuse feature bundle and component definitions. Its product would pin implementations and its release rules would define supported choices and upgrades within that installation. Product identity and entitlement remain outside Helm dependencies.

### Red Hat AI Factory with NVIDIA

The NVIDIA offering should add qualified accelerator and infrastructure dependency choices to selected feature bundles. The NVIDIA GPU Operator and Node Feature Discovery should be installed or adopted once even when workspaces, training, pipelines, and serving all request GPU support.

## Relationship to the dependency inventory

The dependency inventory and this proposal describe different layers:

| Concern | Dependency inventory | Feature bundle and product-composition design |
| --- | --- | --- |
| Question answered | What external operators and APIs does this component require or consume? | What does the customer select, and what is the qualified component and dependency graph? |
| Primary key | Implementation component | Product release, feature bundle, component, and dependency |
| Dependency shape | Flat, transitively complete operator list with conditions | Qualified graph with composition, lifecycle, and compatibility constraints |
| Install mechanism | Evidence for OLM or Helm alternatives | Dependency definition distinguishes installer-managed Helm from customer-owned external choices, including discovery-only OLM providers |
| Version meaning | Research pins, OLM channels, chart versions | Exact qualified release artifacts and supported transitions |
| Upgrade boundary | Not represented | Resolver-derived change closure and product commit behavior |
| Status | Research; explicitly not installable release metadata | Proposed supported release model |

The inventory should feed the component-contract and resolver work, not be copied directly into the customer API. In particular:

- `platform` means a normalized multiply used dependency, not a customer feature bundle or lifecycle owner.
- `accelerators` identify cross-cutting prerequisites, not a universal always-installed stack.
- `components` follow implementation ownership boundaries that may be finer or coarser than customer feature bundles.
- A shared dependency proves reuse, not that its consumers must share one chart or change closure.
- A flat dependency closure helps preflight and provider resolution but does not establish compatibility, ordering, or recovery policy.

### Example: model serving

The current inventory shows that KServe supplies both cluster-oriented APIs such as `ClusterServingRuntime` and namespaced APIs such as `InferenceService` and `ServingRuntime`. It can also require LWS, JobSet, RHCL, Gateway API, cert-manager, Cluster Observability, OpenTelemetry, or Sail on qualified paths. Model Serving therefore cannot be classified accurately with one scope. A release can select the bundle once, install or reuse its shared controller, APIs, and providers, and still support many namespaced serving workloads or configuration instances.

### Example: distributed training

The illustrative catalog maps Distributed Training to Trainer and JobSet. The inventory records JobSet as a required Trainer dependency and shows both `ClusterTrainingRuntime` and namespaced `TrainingRuntime` and `TrainJob` APIs. One qualified Trainer and JobSet control plane can therefore serve training jobs in multiple namespaces. Jobs reuse the same compatible providers.

### Example: shared acceleration and observability

The inventory records NFD and the NVIDIA GPU Operator as conditional prerequisites for GPU-enabled serving, training, distributed inference, notebooks, and pipelines. Likewise, monitoring can require cert-manager and conditionally consume Cluster Observability, OpenTelemetry, Loki, and Tempo providers. These are shared dependency relationships, not evidence that every consuming bundle has cluster scope. The resolver installs, adopts, or reuses one qualified provider and retains it while any consumer remains.

### Example: workspaces and pipelines

Workspaces and pipelines can integrate closely in the user journey without sharing one upgrade boundary. Component constraints allow an urgent pipeline or workbench update to leave the other Helm release and workload unchanged. Their qualified component-release metadata defines the supported integration.
