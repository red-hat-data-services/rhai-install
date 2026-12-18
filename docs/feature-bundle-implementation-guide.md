---
title: Feature Bundle Implementation Guide and Background
status: draft
date: 2026-12-15
role: implementation companion and source map
---

# Feature Bundle Implementation Guide and Background

## How to use this document

This is the implementation companion to [Feature Bundles and Product Composition](architecture/feature-bundles-and-product-composition.md). It is supporting guidance, not an authoritative interface or release schema. It gives maintainers in another timezone a source map, proposed work breakdown, reuse guidance, and concrete questions to resolve.

Start with sections 1–3 for the handoff summary and source map. Sections 4–9 cover schema, resolver, chart, and dependency implementation. Sections 10–14 cover migration, testing, staged delivery, and suggested issues. Section 15 records background tradeoffs and section 16 links source material.

## 1. Handoff summary

The proposed direction is to keep independently owned component charts, make the product release and support boundary explicit, assign lifecycle scope to managed units inside the product, and add declarative composition above the charts:

```text
product installation record -> product release composition -> feature bundle -> component or dependency -> scoped managed unit
```

The main engineering implication is that `rhai` should not contain product-specific installation sequences. It should load signed release metadata, resolve a qualified graph, produce an explainable plan, and execute generic lifecycle stages.

Decisions requested from maintainers:

1. Is **feature bundle** the right customer-facing term, replacing the glossary's previous user-facing use of **capability**?
2. Which feature bundles are one-time selections or support multiple named instances, and which cluster-scoped or namespace-scoped units do their components and dependencies contribute?
3. Which current component charts, if any, are inseparable enough to justify a small coordination chart?
4. Which dependency provider choices are fixed by the product release, and which may cluster policy narrow?
5. Which exact version combinations and recovery contracts permit one named instance to upgrade while its peers remain unchanged?
6. How do the selected pilot bundles and environments validate these decisions?

## 2. Existing `rhai-install` foundations

The proposal is an extension of the current architecture rather than a replacement.

| Existing artifact | Reuse in this proposal |
| --- | --- |
| [Installer architecture](architecture/installer-architecture.md) | Shared core, independent component charts, immutable releases, component contracts, planning, recovery, direct/GitOps execution |
| [Shared glossary](glossary.md) | Product, component, capability, manager, deployer, qualification, installation record, recovery classes |
| [Component dependency inventory](inventory/dependencies.md) | Evidence-based external operator and API requirements for component-contract seeding and provider resolution |
| [Dependency inventory YAML](inventory/dependencies.yaml) | Machine-readable research input; not used directly as qualified release metadata |
| [Modular operator migration](architecture/modular-operator-component-migration.md) | Ownership classification, component readiness, adoption, retained state, and live customer handoff |
| [Variant promotion (superseded)](architecture/variant-promotion.md) | Historical ADR 0006 artifact contract retained for the comparison |
| [Product composition and release metadata](architecture/product-composition-and-release-metadata.md) | Accepted release model: products, payload snapshots, qualification attachments and runtime offers ([ADR 0009](adr/0009-product-composition-and-release-metadata.md)) |
| [Helm lifecycle research](research/complex-helm-platform-lifecycle-patterns.md) | Evidence that orchestration, migration, verification, and recovery must sit above Helm |
| [Product and feature bundle pilot](pilot-proposal.md) | Selected product, bundle, environment, workload, lifecycle, and qualification lanes |

Two existing statements should remain invariant:

- The product release owns composition and component-release policy, the signed payload snapshot and its qualification attachments own exact executable digests and approved scopes, and an umbrella chart owns none of those decisions ([ADR 0009](adr/0009-product-composition-and-release-metadata.md)).
- The supported unit remains an immutable product release, not an arbitrary set of independently chosen component versions.

## 3. Source repositories and implementation pointers

### 3.1 `odh-gitops`

The current GitOps charts are valuable integration evidence and a migration source. They should not be adopted wholesale as the permanent customer API.

Start with:

- [`charts/rhai-on-openshift-chart/Chart.yaml`](https://github.com/opendatahub-io/odh-gitops/blob/main/charts/rhai-on-openshift-chart/Chart.yaml) for current optional subchart wiring.
- [`charts/rhai-on-openshift-chart/values.yaml`](https://github.com/opendatahub-io/odh-gitops/blob/main/charts/rhai-on-openshift-chart/values.yaml) for profiles, component management state, dependency toggles, provider paths, and integration defaults.
- [`charts/rhai-on-openshift-chart/values.schema.json`](https://github.com/opendatahub-io/odh-gitops/blob/main/charts/rhai-on-openshift-chart/values.schema.json) for current validation coverage.
- [`charts/rhai-on-openshift-chart/templates/definitions/_helpers.tpl`](https://github.com/opendatahub-io/odh-gitops/blob/main/charts/rhai-on-openshift-chart/templates/definitions/_helpers.tpl) for dependency activation and defaulting logic that should become typed resolver behavior.
- [`charts/rhai-on-xks-chart`](https://github.com/opendatahub-io/odh-gitops/tree/main/charts/rhai-on-xks-chart) for the distinct non-OpenShift installation path.
- [`charts/dependencies`](https://github.com/opendatahub-io/odh-gitops/tree/main/charts/dependencies) for Helm-installable providers such as cert-manager, Gateway API, LWS, RHCL, and Sail.
- [`components/operators`](https://github.com/opendatahub-io/odh-gitops/tree/main/components/operators) and [`configurations`](https://github.com/opendatahub-io/odh-gitops/tree/main/configurations) for the current operator and configuration assembly inputs.

Reuse candidates:

- Proven operator identifiers, chart references, and platform-specific manifests.
- Dependency conditions and profile scenarios as resolver fixtures.
- Argo CD rendering accommodations as compatibility tests.
- Existing snapshot and render tests.

Do not carry forward unchanged:

- One values file as both public product configuration and internal dependency graph.
- Nullable booleans whose meaning depends on a selected profile.
- Template-time cluster discovery as a substitute for installer preflight.
- Current component names as guaranteed public feature bundle names.
- OLM-versus-Helm choice hidden inside chart rendering.

### 3.2 `rhods-operator`

The modular operator remains the best source for current component inventory, ownership, defaults, and compatibility behavior.

Start with:

- [`manifests-config.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/main/manifests-config.yaml) and [`build/manifests-config.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/main/build/manifests-config.yaml) for integrated source pins and artifact identity.
- [`api/components/v1alpha1`](https://github.com/red-hat-data-services/rhods-operator/tree/main/api/components/v1alpha1) for the current component model.
- [`api/dscinitialization`](https://github.com/red-hat-data-services/rhods-operator/tree/main/api/dscinitialization) for platform configuration and conversion behavior.
- [`internal/controller/components`](https://github.com/red-hat-data-services/rhods-operator/tree/main/internal/controller/components) for actual reconciliation and ownership responsibilities.
- [`docs/COMPONENT_INTEGRATION.md`](https://github.com/red-hat-data-services/rhods-operator/blob/main/docs/COMPONENT_INTEGRATION.md) for current onboarding expectations.
- [`docs/CLOUDMANAGER_CHART_DEPENDENCY_ONBOARDING.md`](https://github.com/red-hat-data-services/rhods-operator/blob/main/docs/CLOUDMANAGER_CHART_DEPENDENCY_ONBOARDING.md) for dependency onboarding patterns.

Use this source to answer:

- What currently owns each field and resource?
- Which defaults and validations are customer-visible contracts?
- Which actions are install-time versus continuous reconciliation?
- Which DSC or DSCI fields map to feature bundles, supported configuration, internal providers, or compatibility-only surfaces?
- Which groups can be migrated independently without producing two writers?

### 3.3 `k8s-manifest-kit`

The manifest kit can provide rendering infrastructure without making rendering the lifecycle architecture:

- [`engine`](https://github.com/k8s-manifest-kit/engine) coordinates deterministic render pipelines and filters, transformers, and post-renderers.
- [`renderer-helm`](https://github.com/k8s-manifest-kit/renderer-helm) renders Helm charts from local, remote, OCI, or in-memory sources and supports multiple sources.
- [`renderer-kustomize`](https://github.com/k8s-manifest-kit/renderer-kustomize), [`renderer-yaml`](https://github.com/k8s-manifest-kit/renderer-yaml), and [`renderer-gotemplate`](https://github.com/k8s-manifest-kit/renderer-gotemplate) can normalize non-Helm inputs behind the same engine boundary.
- [`renderer-olm-bundle`](https://github.com/k8s-manifest-kit/renderer-olm-bundle) is relevant to transition analysis and migration inventory.
- [`postrenderer-cert`](https://github.com/k8s-manifest-kit/postrenderer-cert) may help with certificate integration where its ownership contract fits.
- [`pkg`](https://github.com/k8s-manifest-kit/pkg) supplies shared Kubernetes, caching, merge, JQ, metrics, and HTTP utilities.

Good uses in `rhai`:

- Offline rendering for plan construction and diffing.
- Normalizing several packaging formats into unstructured Kubernetes objects.
- Recording source annotations and content hashes.
- Applying product-owned filters or post-renderers before the plan is approved.
- Strict rendering and deterministic test fixtures.

Boundaries to preserve:

- Rendering does not install, adopt, migrate, verify, or recover a component.
- A rendered object list does not establish manager or field ownership.
- Rendering is executor-neutral: direct execution uses the Helm action client and native Helm release storage, while GitOps publishes pinned chart declarations and records the owning application rather than fabricating a Helm release.
- CRD lifecycle and finite migration Jobs remain explicit plan stages.
- Release metadata, not renderer source order, defines qualification and lifecycle intent.

### 3.4 Upstream Helm

Use upstream Helm mechanisms for packaging concerns they model well:

- [Chart dependencies](https://helm.sh/docs/topics/charts/) for genuinely coupled subcharts.
- [Library charts](https://helm.sh/docs/topics/library_charts/) for shared template code without creating an installed release.
- [OCI registries](https://helm.sh/docs/topics/registries/) for immutable chart distribution.
- [Chart tests](https://helm.sh/docs/topics/chart_tests/) for bounded chart-level validation.

Treat [hooks](https://helm.sh/docs/topics/charts_hooks/) cautiously. In direct mode, hooks are useful implementation primitives but should not be the only durable record of migration, verification, or recovery. The installer journal and lifecycle contracts remain authoritative. Direct execution sequences each native release's qualified hooks and readiness checks against the resolved dependency order. GitOps uses the owning reconciler's declared ordering and health semantics, with imperative work represented as explicit, signed, idempotent stages rather than opaque Helm hooks. Cross-component orchestration stays in explicit installer stages in both modes ([ADR 0003](adr/0003-helm-orchestration-and-journal.md)).

## 4. Suggested metadata split

Avoid one large schema that mixes product policy, component implementation, and observed cluster state.

| Artifact | Owner | Contains | Must not contain |
| --- | --- | --- | --- |
| Product release | Product release assembly | Product composition, optional fully expanded profiles, feature bundle definitions, dependency definitions, compatibility, support, and transition policy | Mutable cluster state or credentials |
| Payload snapshot | Release engineering | Digest-pinned product references, qualified platforms, qualification-attachment references, and the exact active runtime offers | Executable artifacts or mutable channel state |
| Qualification attachment | Product release pipeline | Approved scopes: platform and accelerator requirements, exact executable inventories, controlled values, supported sources and targets, retention, recovery and transitions | Executable artifacts or mutable channel state |
| Component release | Component owner | Immutable build-input identity, platform output slots, and contract metadata for dependencies, owned APIs/resources, configuration, health, lifecycle, and recovery | Exact platform output digests or product-wide feature bundle policy |
| Dependency inventory | Research maintainers | Source-derived prerequisites, install refs, provides/consumes evidence | Qualified release or support claims |
| Installation record | Shared installer core | Product, optional profile, selected feature bundles, resolved components, dependency choices, and committed state | Desired policy not present in the resolved release |
| Run journal | Shared installer core/executor | Plan stages, checkpoints, postconditions, fencing and recovery state | Unbounded logs or Git-desired state |

Feature bundle and dependency definitions are sections of the product release, not separately published artifacts. A named profile is another fully expanded selection map in that release and is needed only when one release supports multiple named compositions. Component contract metadata travels with each independently built component release instead of creating another artifact type. Provenance binds each executable output manifest to that component-release digest and its build inputs; rebuilding or repacking creates a new candidate and cannot reuse qualification evidence.

## 5. Schema design guidance

### 5.1 Stable identifiers

Use machine identifiers independently from display names:

```yaml
id: distributed-training
displayName: Distributed training
```

Renaming a user-visible label must not change installation identity. Avoid repository names in public identifiers unless they are already stable product terminology.

### 5.2 Explicit relationships

Represent these relationships separately:

- `feature bundle requires feature bundle`
- `feature bundle conflicts with feature bundle`
- `feature bundle includes component release`
- `feature bundle requires dependency`
- `component requires dependency`
- `dependency offers qualified provider choices`

Do not flatten the published release metadata so early that the planner loses its explanation path. A derived flat closure is useful for execution; the authoritative graph should retain edges and reasons.

### 5.3 Conditions

Conditions should be typed and machine-evaluable rather than prose-only. Candidate inputs include:

- Selected feature bundle or configurable sub-capability.
- Platform API availability.
- Architecture or accelerator variant.
- Installation mode or provider policy.
- Supported configuration enum.

The evidence inventory's prose `when` text is valuable research input. Qualification should translate it into typed predicates while preserving the original evidence reference.

### 5.4 Versions and exact identity

Keep these distinct:

- OLM channel.
- Helm chart version.
- Application version.
- Component release version and digest.
- Product version and digest.
- Payload snapshot, qualification attachment, and applicable decision digests.

Constraints can guide resolution, but supported execution must resolve to exact qualified digests.

### 5.5 Dependency ownership and provider choices

Every resolved provider should have one mode:

```yaml
management:
  mode: installer-managed-helm | adopt-existing | external
  owner: <stable-manager-id>
  deletionPolicy: retain | remove-when-unused
```

The product release constrains allowed modes for each dependency. Cluster policy can choose only among those qualified modes. A chart must not silently install a dependency provider because a CRD is absent.

An OLM-installed dependency is `external` in the target model. Discovery records its package, channel, source, Subscription, OperatorGroup, install mode, target namespaces, CSV, CRDs, and lifecycle owner for compatibility and removal safety, but `rhai` does not create or upgrade those objects. Adding installer-managed OLM later would require a first-class provider contract and dedicated direct, GitOps, disconnected, reuse, manual-approval, upgrade, and removal qualification.

## 6. Resolver implementation

### 6.1 Recommended inputs

- Verified product release, payload snapshot and qualification attachment.
- Product release composition, an optional named profile, and requested feature bundle changes.
- Normalized supported configuration.
- Observed cluster APIs and existing dependency providers.
- Current committed installation record.
- Applicable migration and recovery contracts.

### 6.2 Recommended output

A resolved graph containing:

- Product, optional profile, feature bundle, component, dependency, and selected provider-mode identities.
- Exact artifacts and managers.
- Dependency edges with explanation paths.
- Selected and rejected provider candidates with reason codes.
- Directly changed, transitively changed, and unchanged nodes.
- Ordered lifecycle stages and required Lease scopes.
- Verification, recovery, and commit requirements.

### 6.3 Resolution outline

```text
verify product release, payload snapshot and qualification
normalize feature bundle request against product composition or optional profile
expand required feature bundles
reject conflicts and unsupported selections
expand exact component releases
evaluate typed conditional requirements
resolve each dependency to one qualified provider mode
check complete graph constraints and support levels
compare with observed and committed state
calculate minimal qualified change closure
emit ordered, explainable plan
```

Use a graph library only if it improves diagnostics and deterministic ordering. The important properties are stable traversal, cycle detection, source-attributed reasons, and reproducible output.

### 6.4 Error model

Prefer stable reason codes with structured context, for example:

- `FEATURE_BUNDLE_NOT_ALLOWED_BY_COMPOSITION`
- `FEATURE_BUNDLE_CONFLICT`
- `COMPONENT_NOT_AVAILABLE_FOR_VARIANT`
- `NO_QUALIFIED_DEPENDENCY_PROVIDER`
- `PROVIDER_OWNERSHIP_CONFLICT`
- `COMPONENT_GRAPH_NOT_QUALIFIED`
- `UNSUPPORTED_FEATURE_BUNDLE_TRANSITION`

Human output should name the feature bundle and remediation. Machine output should identify the exact failed node, constraint, and evidence source.

## 7. Chart authoring guidance

### 7.1 Component chart

Each primary component chart should:

- Have one accountable owner and semantic purpose.
- Carry a strict `values.schema.json` aligned with the component contract, reject unknown keys before mutation, and exclude protected security, lifecycle, ownership, and recovery settings from customer overrides.
- Render deterministically from an explicit supported values surface.
- Pin images by digest in the qualification attachment's executable inventory.
- Avoid installing unrelated external operators as hidden dependencies.
- Expose health and ownership labels required by the component contract.
- Keep cluster-scoped RBAC and writes explicit.
- Package component runtime resources but not hide application-data migration.
- Avoid creating or upgrading owned CRDs as ordinary templates.
- Be testable independently and as part of each qualified product composition that selects it.

For every independently targetable managed unit, the component contract must bind the chart to a deployment profile that fixes installer-controlled values or post-rendering, deployer name and namespace rules, rendered resource and field ownership, shared-resource exclusions, and hook or finite-stage effects and reversal. Qualification must render at least two instances where multiplicity is supported and prove that their owned resources and fields are disjoint except for declared shared-provider references.

### 7.2 Coordination chart

Before adding a coordination chart, document:

- Why separate Helm releases do not provide an adequate boundary.
- Common owner and release cadence.
- Lockstep compatibility and recovery requirement.
- Narrow values and dependency surface.
- How exact subchart artifacts remain visible in the qualification attachment's executable inventory.
- How the installer observes health and migration results for each child.

The chart should not become a product-level values funnel. A coordination chart is the exception to the independently targetable deployment rule, not an alternative composition mechanism ([ADR 0003](adr/0003-helm-orchestration-and-journal.md)).

### 7.3 Library chart

Use a library chart for reusable template helpers, labels, policy fragments, or common workload patterns. Version it as code reuse, not as an installed shared service. Avoid helper behavior that makes ownership or security-sensitive resources implicit.

### 7.4 CRDs and migrations

- Store CRD schemas and storage-version transitions in lifecycle artifacts.
- Apply CRD stages before dependent charts.
- Use explicit, digest-pinned finite Jobs or component commands for data and ownership migration.
- Persist postconditions in the run journal.
- Do not rely on `helm rollback` to reverse schema, data, or manager changes.

## 8. Dependency resolution and shared dependencies

PR #6 identifies seven multiply used platform dependencies and NVIDIA/NFD accelerator prerequisites at its studied baseline. That is the starting evidence for release dependency definitions.

For each provider, implementation needs additional qualified metadata:

- Dependency identifiers and API conformance versions.
- Supported installation modes and exact artifacts.
- Cluster scope, namespace, RBAC, and lifecycle owner.
- Health and readiness checks.
- Upgrade and compatibility constraints.
- Adoption checks for a pre-existing instance.
- Remaining-consumer calculation before disablement or removal.
- Direct and GitOps behavior.
- Disconnected mirror inventory.

When several consumers request different versions of one dependency, the resolver selects the newest candidate that satisfies every consumer and whose complete combination of selected components is qualified — a rule that takes precedence over the release default and the retention policy — and blocks before mutation when no candidate forms a qualified complete graph ([ADR 0003](adr/0003-helm-orchestration-and-journal.md)).

Reference counting is a derived planning concept, not merely an integer in cluster state. Before removing a provider, recalculate consumers from the target resolved graph and verify unmanaged consumers or customer ownership according to policy.

Do not assign a feature bundle the broadest scope found in that graph. Bundle selection or named-instance policy is separate from managed-unit scope. A repeatable namespaced outcome may reuse one compatible cluster-scoped provider; the resolver must block the new instance when provider ownership is unknown or its exact version, APIs, webhooks, fields, or configuration cannot satisfy every consumer.

Example:

```text
selected feature bundles:
  optimized-inference -> KServe -> leader-worker-set
  distributed-training -> Trainer -> job-set -> cert-manager (Helm path)
  ai-observability -> Monitoring -> COO -> OpenTelemetry (Helm path)

resolved providers:
  leader-worker-set: existing OLM provider
  job-set: existing external OLM provider
  cert-manager: existing external provider, conformance passed
  COO: existing external OLM provider
  OpenTelemetry: existing external OLM provider
```

The plan should show both the feature bundle reason and the provider ownership choice.

## 9. Product composition and optional profiles

### 9.1 The product composition is release policy

The default product composition belongs in immutable release metadata. Add a named profile only when one release needs several supported shapes. A profile in a chart values file is a useful fixture or transitional input, but a mutable profile cannot define supported composition.

### 9.2 Avoid inheritance chains

When profiles are needed, prefer explicit resolved content over deep inheritance such as `factory -> enterprise -> openshift-ai -> default`. Assembly tooling may use templates, but the published product release should make the effective feature bundle set and constraints reviewable without executing template logic.

### 9.3 Cross-product reuse

Reuse feature bundle and component identities where the customer outcome and contract genuinely match. The product release and qualification scopes select platform-specific component artifacts and lifecycle metadata where implementations differ.

For example:

```text
featureBundle: model-optimization
  OpenShift components: model-registry, model-optimizer-controller
  RHEL components:      model-optimizer-service
```

Do not force a Helm abstraction onto RHEL AI to obtain vocabulary reuse.

### 9.4 Entitlement boundary

The resolver should receive an already verified entitlement or release-source policy and then resolve only permitted product compositions and artifacts. Feature bundle metadata should not contain registry credentials or duplicate subscription-service logic.

## 10. Migration from current configuration

Treat migration as a mapping exercise, not a rename.

For every DSC, DSCI, and `odh-gitops` value:

1. Identify the current user intent.
2. Identify the current writer and affected resources.
3. Classify it as product or optional-profile selection, feature bundle selection, supported feature bundle configuration, dependency provider policy, internal default, or deprecated compatibility input.
4. Define the target field and validation.
5. Define conflicts and precedence during coexistence.
6. Define retained state and rollback behavior.
7. Add round-trip and live migration tests.

Example classifications:

| Current concept | Likely target |
| --- | --- |
| `components.kserve.managementState` | Model-serving feature bundle selection plus migration compatibility mapping |
| KServe LWS dependency toggle | Typed optimized-inference subpath or configuration, not a raw provider toggle |
| OLM versus Helm dependency tag | Dependency-provider policy constrained by the product release |
| Dashboard standard management state | Internal foundation behavior or product composition requirement |
| Trusted CA bundle | Shared platform configuration consumed by several components |
| Monitoring metrics/traces/logs configuration | AI-observability feature bundle configuration and provider requirements |

## 11. Verification strategy

Add fixtures that prove both graph behavior and lifecycle isolation.

### 11.1 Resolver tests

- Product defaults and any optional named profile resolve deterministically.
- Optional feature bundle selection adds only its required closure.
- Feature bundle conflicts fail before artifact download or mutation.
- Conditional requirements activate only for the selected path.
- Alternative providers resolve according to qualified policy and observed state.
- Shared providers deduplicate across consumers.
- Cycles report the complete reason path.
- Unqualified component combinations are rejected even if version constraints appear compatible.

### 11.2 Rendering tests

- Exact chart and image digests are used.
- Repeated rendering has stable object order and content hashes.
- Unknown or protected values fail.
- Platform adapters do not fork portable component behavior unnecessarily.
- Argo CD and direct rendering produce equivalent intended objects before executor-specific staging.

### 11.3 Lifecycle tests

- Installing one feature bundle does not install unrelated component images or permissions.
- Updating one derived component closure leaves unrelated Helm revisions, workload templates, field ownership, and pods unchanged.
- Provider removal is blocked while another feature bundle consumes it.
- Disablement follows retention policy.
- Interruption resumes from every durable stage.
- Recovery restores the pinned source state through the advertised boundary.
- Direct and GitOps modes produce the same normalized qualification projection: qualified graph, executable digests, customer behavior, checkpoints, recovery outcomes, and support state. Mode-specific deployer identities and ownership fields satisfy their declared invariants rather than matching byte for byte.

### 11.4 Product-composition tests

- Every published composition and optional profile resolves on every advertised platform/accelerator slot.
- The exact default graph and permitted alternatives link to qualification evidence.
- Disconnected inventory includes only the selected composition and feature bundle closure plus recovery artifacts.
- Unsupported cross-product or cross-variant combinations fail with stable reason codes.

<a id="12-requirements-for-the-follow-on-pilot"></a>

## 12. Pilot requirements

The [pilot proposal](pilot-proposal.md) selects three outcome-oriented product-and-bundle pairs and environments that collectively prove:

- Resolution from signed product metadata without bundle-specific installer branches.
- Real customer workloads rather than controller readiness alone.
- Customer-owned provider discovery, wiring, ownership retention, and zero-write rejection of incompatible or unauthorized states.
- Two xKS products with [namespace-scoped units sharing one cluster-scoped provider](pilot-proposal.md#prove-shared-provider-reuse-on-one-cluster). Removing the first product preserves the provider and the surviving workload.
- Incremental product releases, pre-commit rollback, and whole-product qualification without changing unrelated products or retained component deployments.
- Direct and GitOps equivalence, then disconnected operation after the connected lanes pass.

The pilot defines the bundle names, platform matrix, customer probes and migration fixtures. Establish [shared-provider feasibility](pilot-proposal.md#establish-shared-provider-feasibility) before the coexistence run. Track [named Experiment tracking instances](pilot-proposal.md#separate-phase-1-qualification) separately until the live upgrade and rollback tests pass.

## 13. Suggested implementation sequence

### Phase A: terminology and schema spike

- Approve or revise the glossary terms.
- Create JSON Schema or Go types for product composition, optional profiles, feature bundles, components, dependencies, and provider choices.
- Represent reason-preserving dependency edges and typed conditions.
- Build small hand-written fixtures for OpenShift AI and AI Inference.

Exit: fixtures parse, validate, and resolve deterministically; no cluster writes.

### Phase B: inventory adapter and dependency definitions

- Convert selected PR #6 facts into draft component requirements and dependency definitions.
- Add provenance links and typed conditions.
- Define installer-managed Helm and customer-owned external-provider conformance policy for the providers selected by the pilot. Treat an existing OLM provider as customer-owned unless a separate decision qualifies a first-class OLM lifecycle contract.
- Detect conflicts between inventory evidence and qualified contracts.

Exit: KServe requirements resolve without embedding provider names in installer control flow.

### Phase C: render and plan

- Load exact charts through the selected Helm renderer.
- Normalize objects, annotate sources, and calculate content hashes.
- Compare target objects with observed state and manager ownership.
- Emit a saved plan with feature bundle, component, and provider explanation paths.

Exit: the same input produces the same plan digest; no mutation is necessary to inspect it.

### Phase D: execute and record

- Add provider, CRD, component, migration, and verification stages.
- Execute through direct mode with Leases, fencing, and journal updates.
- Record the product, optional profile, feature bundles, components, dependencies, and provider choices in the installation record.
- Implement status and doctor projections at feature bundle and component levels.

Exit: clean install, no-op reapply, interruption resume, and recovery pass.

### Phase E: GitOps and incremental change

- Render the same resolved graph into immutable GitOps stages.
- Prove provider and component ordering without opaque cross-release hooks.
- Change one named bundle instance and demonstrate the derived minimal closure.
- Verify its peer and unrelated workloads, Helm revisions, data, and manager fields remain unchanged.

Exit: direct and GitOps committed records match; unrelated resources remain unchanged.

### Phase F: second weakly coupled feature bundle

- Add workspaces or pipelines.
- Exercise a shared provider with multiple feature bundle consumers.
- Prove separate upgrade and disablement behavior.

Exit: the design demonstrates both tightly coordinated and weakly coupled components.

## 14. Suggested issue breakdown

The work can be reviewed in small, mostly independent changes:

1. **Terminology decision:** product composition, optional profile, feature bundle, component, and dependency.
2. **Schema proposal:** product-release and installation-record additions.
3. **Resolver prototype:** deterministic expansion and explanation paths.
4. **Dependency policy:** installer-managed Helm and customer-owned external provider modes, including discovery-only OLM conformance.
5. **Inventory adapter:** seed component contracts from `dependencies.yaml` without treating it as qualified metadata.
6. **Pilot bundle fixtures:** implement the three selected workload probes and the shared-provider checks.
7. **Render integration:** `k8s-manifest-kit` evaluation and Helm release-client decision.
8. **Plan projection:** feature bundle, named-instance, component, and dependency changes and reason codes.
9. **Installation-record projection:** committed selections, exact per-instance releases, and resolved graph.
10. **Named-instance lifecycle test:** update and rollback isolation, peer non-mutation, and provider retention.
11. **GitOps stage projection:** the same normalized qualified graph, artifact digests, customer behavior, checkpoints, recovery outcomes, and support state, with deployer-specific identity and ownership checked against declared invariants.
12. **Current-config mapping:** DSC, DSCI, and `odh-gitops` compatibility table.
13. **Portfolio-composition review:** independent Red Hat AI products, bundle selection or named-instance policy, and the scope, cardinality, sharing policy, and recovery boundary of each managed unit.

## 15. Background tradeoffs

### 15.1 Why not one chart per product?

One chart is attractive because it compresses installation into a familiar command. It does not make the application graph atomic. Database migration, CRD conversion, external providers, ownership transfer, and workload verification still require product logic. A product-wide chart also turns every dependency update into a chart update and encourages consumers to assume every values combination is supported.

### 15.2 Why not one chart per feature bundle?

Feature bundle identity should survive implementation changes. A feature bundle may use several independently owned components or share one component with another feature bundle. Forcing one chart per feature bundle either duplicates deployments or creates charts with unclear ownership.

### 15.3 Why retain component charts?

Component charts align well with engineering ownership, independent build pipelines, security scanning, and targeted rendering. They are reusable implementation units. The product release and resolver supply the qualification, derived change closure, and lifecycle coordination that charts alone lack.

### 15.4 Why retain product releases if feature bundles upgrade separately?

Independent delivery increases the number of possible combinations. The immutable product release constrains that space to exact qualified graphs and transition edges. Feature-bundle-scoped upgrades reduce mutation and rebuild scope; they do not transfer integration responsibility to the customer.

### 15.5 Why is the dependency inventory not enough?

The inventory answers evidence questions about external operators and APIs. It intentionally excludes product composition, runtime services without established operators, lifecycle ownership, support, compatibility, migration, and recovery. Those exclusions make it a focused research artifact and mean a release resolver needs additional contracts.

## 16. Source material

Repository-local sources:

- [Feature Bundles and Product Composition](architecture/feature-bundles-and-product-composition.md)
- [Installer Architecture](architecture/installer-architecture.md)
- [Shared Glossary](glossary.md)
- [Component Dependencies and APIs](inventory/dependencies.md)
- [Modular Operator Component Migration](architecture/modular-operator-component-migration.md)
- [Lifecycle Patterns in Complex Helm-Installed Kubernetes Products](research/complex-helm-platform-lifecycle-patterns.md)
- [Product and feature bundle pilot](pilot-proposal.md)

External project sources:

- [`odh-gitops`](https://github.com/opendatahub-io/odh-gitops)
- [`rhods-operator`](https://github.com/red-hat-data-services/rhods-operator)
- [`k8s-manifest-kit`](https://github.com/orgs/k8s-manifest-kit/repositories)
- [Helm chart documentation](https://helm.sh/docs/topics/charts/)
- [Helm library charts](https://helm.sh/docs/topics/library_charts/)
- [Helm OCI registries](https://helm.sh/docs/topics/registries/)
- [Helm hooks](https://helm.sh/docs/topics/charts_hooks/)
