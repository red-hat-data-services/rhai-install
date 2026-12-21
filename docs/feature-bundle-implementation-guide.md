---
title: Feature Bundle Implementation Guide and Background
status: draft
date: 2026-12-15
role: implementation companion and source map
---

# Feature Bundle Implementation Guide and Background

## How to use this document

This is the implementation companion to [Product composition and release metadata](architecture/product-composition-and-release-metadata.md). It is supporting guidance, not an authoritative interface or release schema. It gives maintainers in another timezone a source map, proposed work breakdown, reuse guidance, and concrete questions to resolve.

Start with sections 1–3 for the handoff summary and source map. Sections 4–9 cover schema, resolver, chart, and dependency implementation. Sections 10–14 cover migration, testing, staged delivery, and suggested issues. Section 15 records background tradeoffs and section 16 links source material.

## 1. Handoff summary

For implementation, use [Product composition and release metadata](architecture/product-composition-and-release-metadata.md#four-metadata-kinds-and-the-runtime-role) for record definitions and [the ADR guide](adr/README.md#which-decision-applies) for ownership, versioning, promotion and execution. Start from the customer capability, resolve product pins and applicable defaults, then verify the complete installation and transition.

```text
Signed Payload
  Product reference → Product file → feature requirements, component pins and runtime defaults
  Qualification reference → scope rules, inventory and recovery
  Runtime offers (deferred) → Component records in the payload
```

The main engineering implication is that `rhai` should not contain product-specific installation sequences. It should load signed release metadata, resolve a qualified graph, produce an explainable plan, and execute generic lifecycle stages.

The release model fixes the record types and selection rules. For each capability, answer the following questions.

1. Which customer outcome does this feature bundle provide?
2. Which features are required, enabled by default or optional? Which components and dependencies implement each one? Does it declare a runtime role?
3. Which current component charts, if any, are inseparable enough to justify a small coordination chart?
4. Which dependency provider choices are fixed by the product release, and which may cluster policy narrow?
5. Which optional runtimes work with the existing pins? What evidence covers coexistence, unchanged deployments and pre-commit recovery?
6. How do the selected pilot bundles and environments validate these decisions?

## 2. Existing `rhai-install` foundations

The proposal is an extension of the current architecture rather than a replacement.

| Existing artifact | Reuse in this proposal |
| --- | --- |
| [Installer architecture](architecture/installer-architecture.md) | Shared core, independent component charts, immutable releases, component contracts, planning, recovery, direct/GitOps execution |
| [Shared glossary](glossary.md) | Product, component, capability, manager, deployer, qualification, installation record, recovery classes |
| [Component dependency inventory](inventory/README.md) | Evidence-based external operator and API requirements for component-contract seeding and provider resolution |
| [Module records](inventory/modules/README.md) | Machine-readable research input; not used directly as qualified release metadata |
| [Modular operator migration](architecture/modular-operator-component-migration.md) | Ownership classification, component readiness, adoption, retained state, and live customer handoff |
| [Platform qualification and runtime offers](architecture/variant-promotion.md) | Exact architecture and accelerator artifacts for resolved components |
| [Helm lifecycle research](research/complex-helm-platform-lifecycle-patterns.md) | Evidence that orchestration, migration, verification, and recovery must sit above Helm |
| [Product and feature bundle pilot](pilot-proposal.md) | Selected product, bundle, environment, workload, lifecycle, and qualification lanes |

Two existing statements should remain invariant:

- The product binds its versioned feature requirements to implementations and defaults. The signed payload supplies scope rules and inventory references. The publisher qualifies every selection and change the rules permit.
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

Treat [hooks](https://helm.sh/docs/topics/charts_hooks/) cautiously. In direct mode, hooks are useful implementation primitives but should not be the only durable record of migration, verification, or recovery. The installer journal and lifecycle contracts remain authoritative. Direct execution sequences each native release's qualified hooks and readiness checks against the resolved dependency order. In GitOps mode, Argo CD applies chart resources. The administrator or CI runner performs declared, idempotent steps using the plan's pinned inputs. Cross-component orchestration stays in explicit installer stages in both modes ([ADR 0003](adr/0003-helm-orchestration-and-journal.md)).

## 4. Release metadata and installer state

Start the [first live POC](pilot-proposal.md#first-live-poc) with one signed payload, one RHAI Inference product, a CPU-only scope and separate qualification decisions for OpenShift 4.22 and Kind. Use the default predictor without additional offers. Keep the [same input contract](architecture/variant-promotion.md) when more products or offers appear.

The first four rows are the release metadata kinds. The remaining rows describe qualification evidence, research inputs and operational state.

| Record | Owner | Contains | Must not contain |
| --- | --- | --- | --- |
| `Product` | Product team | Version, features, exact bindings, runtime defaults, profiles and policy | Mutable cluster state or credentials |
| `FeatureBundle` | Feature team | Versioned requirements, dependencies, capabilities and at most one runtime role | Product-specific implementation pins |
| `Component` | Component owner | Immutable version, common and target chart digests, contract and build references | Product-wide support decisions |
| `Payload` | Productization | Product digests, platforms, qualification references and, in the deferred experiment, offers and their component definitions | Mutable references as identity |
| Qualification attachment | Productization | Scope rules and platform bounds, inventories, publisher values, customer input schema, external provider requirements, transitions, recovery and evidence references | Unverified combinations |
| Dependency inventory | Research maintainers | Source-derived prerequisites, install refs, provides/consumes evidence | Qualified release or support claims |
| Installation record | Shared installer core | Product, optional profile, selected feature bundles, resolved components, dependency choices, and committed state | Desired policy not present in the resolved release |
| Run journal | Shared installer core/executor | Plan stages, checkpoints, postconditions, fencing and recovery state | Unbounded logs or Git-desired state |

Package the bundle and bound component definitions with the product. In the deferred experiment resolve an offer's component in the payload file. A runtime uses the `Component` schema. The qualification attachment provides the release rules and references separate evidence. Reject conflicting definitions for the same kind, name and version. See the [reference lookup table](architecture/product-composition-and-release-metadata.md#how-to-resolve-a-component).

## 5. Schema design guidance

### 5.1 Stable identifiers

Use `metadata.name` for the stable name. Keep display text in annotations.

```yaml
metadata:
  name: distributed-training
  annotations:
    displayName: Distributed training
```

Renaming a user-visible label must not change installation identity. Avoid repository names in public identifiers unless they are already stable product terminology.

### 5.2 Explicit relationships

Represent these relationships separately:

- `feature bundle requires feature bundle`
- `feature bundle conflicts with feature bundle`
- `feature bundle declares component requirements and an optional runtime role`
- `product binds component releases and runtime defaults`
- `payload offers runtime releases for an existing feature and platform` (deferred)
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
- Product version and digest, pinned payload digest and minimum CLI version.
- Qualification attachment digest, scope, platform bounds, observed versions, applicable rules and defaults.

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

- [Verified payload](architecture/installer-architecture.md#119-payload-verification), selected product and qualification attachment by digest. Check `minCliVersion` and apply the [withdrawal rules](architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) to the operation.
- Product release composition, an optional named profile, and requested feature bundle changes.
- Normalized supported configuration.
- Observed cluster APIs and existing dependency providers.
- Current committed installation record.
- Applicable migration and recovery contracts.

Use [ADR 0006](adr/0006-independent-variant-promotion.md#proposed-decision) to separate publishing from installation. The generic resolver checks the payload signature with the CLI's built-in public key, then every digest it follows. Evaluate the requested selection and cluster against those facts. The pipeline retains component signatures, provenance and SBOMs for audit. They are optional mirror content.

### 6.2 Recommended output

A resolved graph containing:

- Product, optional profile, feature bundle, component, dependency, and selected provider-mode identities.
- Reviewed payload, product, and qualification attachment digests, scope and applicable rules, exact artifacts and managers.
- Dependency edges with explanation paths.
- Selected and rejected provider candidates with reason codes.
- Directly changed, transitively changed, and unchanged nodes.
- Ordered lifecycle stages and required Lease scopes.
- Verification, recovery, and commit requirements.

### 6.3 Resolution outline

```text
authenticate snapshot and verify product and qualification references
normalize feature bundle request against product composition or optional profile
expand required feature bundles
reject conflicts and unsupported selections
resolve product pins and applicable runtime defaults by feature and name
retain supported installed selections unless a reviewed change replaces them
match exact chart overrides or common bindings and verify inventory
evaluate typed conditional requirements
resolve each dependency to one qualified provider mode
check the exact accelerator set and the signed distribution and deployer bounds
verify installed source, feature changes, replacements and recovery in that scope
reject managed sharing across installations and any unlisted move
validate local inputs and compare effective configuration with the committed record
block fresh installs, upgrade hops and manager handoffs into a withdrawn release
include the warning in the plan if the installed release is withdrawn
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

### Signals that components belong in one tightly coordinated group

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

### Signals that components or feature bundles should remain separate

Separate them when most of the following are true:

- They have distinct owners or release cadences.
- One remains useful and supportable when the other is absent.
- Their integration is through a versioned API or capability contract.
- They can be installed, upgraded, verified, recovered, and diagnosed independently.
- Their failure domains and privileges differ materially.
- Customers may reasonably select one without the other.
- A security fix should be able to change one without restarting the other.
- Their support levels or platform availability differ.

### 7.1 Component chart

Each primary component chart should:

- Have one accountable owner and semantic purpose.
- Carry a strict `values.schema.json` aligned with the component contract, reject unknown keys before mutation, and exclude protected security, lifecycle, ownership, and recovery settings from customer overrides.
- Render deterministically from an explicit supported values surface.
- Pin every image by digest in the qualified inventory, including runtime pulls.
- Avoid installing unrelated external operators as hidden dependencies.
- Expose health and ownership labels required by the component contract.
- Keep cluster-scoped RBAC and writes explicit.
- Package component runtime resources but not hide application-data migration.
- Avoid creating or upgrading owned CRDs as ordinary templates.
- Be testable independently and as part of each qualified product composition that selects it.

For each deployment, validate customer inputs against the signed schema and combine them with publisher-controlled values. Record the normalized configuration digest in the plan and installation record using secret references only. Bind the chart, post-rendering, deployer identity and namespace. Record field ownership, shared references and the effects and reversal of hooks or finite stages. Render all selected charts together and reject duplicate ownership.

### 7.2 Coordination chart

Before adding a coordination chart, document:

- Why separate Helm releases do not provide an adequate boundary.
- Common owner and release cadence.
- Lockstep compatibility and recovery requirement.
- Narrow values and dependency surface.
- How exact subchart artifacts remain visible in the qualified inventory.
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

At publication, check every selected component's version constraints against exact managed pins. Publish the external API, version and capability checks in the attachment. At planning, verify live state against these checks and the exact managed bindings. A newer release cannot override a pin. Keep managed dependencies within one installation. [Cross-product patches](architecture/variant-promotion.md#shared-provider-patches) remain deferred.

Reference counting is a derived planning concept, not merely an integer in cluster state. Before removing a provider, recalculate consumers from the target resolved graph and verify unmanaged consumers or customer ownership according to policy.

Consumer charts reference shared objects. Render the provider once and block changes if ownership, APIs, webhooks or field boundaries conflict.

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

When profiles are needed, prefer explicit resolved content over deep inheritance such as `factory -> enterprise -> openshift-ai -> default`. Assembly tooling may use templates, but the published product file should make the effective feature bundle set and constraints reviewable without executing template logic.

### 9.3 Cross-product reuse

Reuse feature bundle and component identities where the outcome and contract match. Bind versions in each product and qualify its executable inventory independently. Reuse of definitions does not permit two installations to claim the same managed deployment.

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
- A fresh install commits only after the plan's regular-user probes pass and the running image digests match the approved inventory.
- Updating one derived component closure leaves unrelated Helm revisions, workload templates, field ownership, and pods unchanged.
- Provider removal is blocked while another feature bundle consumes it.
- After [disabling a feature](architecture/installer-architecture.md#153-disablement-and-removal), status and the next upgrade use the same installation ID and the remaining qualified selection. Providers stay under their existing owners.
- Interruption resumes from every durable stage. Retrying a provider membership update after installation commit preserves other consumers and skips completed writes.
- Recovery restores the pinned source state through the advertised boundary.
- Direct and GitOps modes produce the same normalized qualification projection: qualified graph, executable digests, customer behavior, checkpoints, recovery outcomes, and support state. Mode-specific deployer identities and ownership fields satisfy their declared invariants rather than matching byte for byte.

### 11.4 Product-composition tests

- Qualify all advertised features and applicable defaults in each declared CPU and accelerator scope. A CPU listing alone grants no accelerator support. Reject pending or missing scopes.
- Reject a second role or mismatched role. Accept several runtime names within a role when qualified together.
- Check every default, selected feature, permitted move and recovery path against the signed scope. Test in-range platform patches, excluded versions, unlisted moves and targeted fixes with uncovered sources.
- A disconnected run with the payload signature and all required content succeeds without publisher evidence. Reject missing or altered required content, an unknown signing key or a CLI below the stated minimum.
- Test a [withdrawn product](architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) with no fix, a fix for another scope or source and an eligible fix. Check the warning, advisory, `upgradeFrom` rule and recovery class as applicable. An earlier pinned payload cannot see the withdrawal.
- Reject new installs, upgrade hops and manager handoffs into a withdrawn release, including OLM conversion at the same version. Verify that permitted settings edits and optional feature changes succeed with a warning. Reject removal of a required feature and changes outside the scope rules. Rehearse uninstall separately. Recover an interrupted run under its pinned plan.
- Only in the [deferred offer experiment](pilot-proposal.md#independent-runtime-delivery), reject a roleless offer and a retired version for new use. Test retention and recovery separately. Locate a retired chart by full OCI reference from the current attachment on a clean runner.
- Unsupported cross-product or cross-variant combinations fail with stable reason codes.

<a id="12-requirements-for-the-follow-on-pilot"></a>

## 12. Pilot requirements

The [pilot proposal](pilot-proposal.md) selects three outcome-oriented product-and-bundle pairs and environments that collectively prove:

- Resolution from the signed payload, product and qualification attachment without bundle-specific installer branches.
- Real customer workloads rather than controller readiness alone.
- Customer-owned provider discovery, wiring, ownership retention, and zero-write rejection of incompatible or unauthorized states.
- [Installation isolation](pilot-proposal.md#check-installation-isolation) on xKS. Verify that products can use customer-owned infrastructure and cannot claim one another's managed providers.
- Incremental product releases, pre-commit rollback, and whole-product qualification without changing unrelated products or retained component deployments.
- Direct and GitOps equivalence, then disconnected operation after the connected lanes pass.

The pilot defines the bundle names, platform matrix, customer probes and migration fixtures. [Optional extensions](pilot-proposal.md#when-to-extend-the-release-model) have separate evidence requirements.

## 13. Suggested implementation sequence

### Phase A: terminology and schema spike

- Approve or revise the glossary terms.
- Prototype the four metadata kinds and the minimum scope rules and inventory for one CPU installation. Validate exact references, runtime roles and dependencies across files.
- Represent reason-preserving dependency edges and typed conditions.
- Build small hand-written fixtures for OpenShift AI and AI Inference.

Exit: fixtures parse, validate, and resolve deterministically; no cluster writes.

### Phase B: inventory adapter and dependency definitions

- Convert selected PR #6 facts into draft component requirements and dependency definitions.
- Link each inventory fact to its source and typed conditions.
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
- Execute through direct mode with Leases and journal updates. Prove [safe takeover](architecture/installer-architecture.md#lease-loss-and-takeover) after a late Helm write.
- Record the product, optional profile, feature bundles, components, dependencies, and provider choices in the installation record.
- Implement status and doctor projections at feature bundle and component levels.

Exit: clean install, no-op reapply, interruption resume, and recovery pass.

### Phase E: GitOps and incremental change

- Render the same resolved graph for Git review. Use the [shared executor](cli/cli-automation-and-recovery.md#gitops-execution) with administrator or CI credentials to initialize the journal and complete CRD preparation before Argo CD sync. Verify observed sync and the workload before commit.
- Prove provider and component ordering without opaque cross-release hooks.
- Change one runtime default through a product patch.
- Verify its peer and unrelated workloads, Helm revisions, data, and manager fields remain unchanged.

Exit when direct and GitOps results pass the [normalized lifecycle comparison](#113-lifecycle-tests), each retains its own deployer identity and unrelated resources remain unchanged.

### Phase F: second weakly coupled feature bundle

- Add workspaces or pipelines.
- Exercise a shared provider with multiple feature bundle consumers.
- Prove separate upgrade and disablement behavior.

Exit: the design demonstrates both tightly coordinated and weakly coupled components.

## 14. Suggested issue breakdown

The work can be reviewed in small, mostly independent changes:

1. **Terminology decision:** product composition, optional profile, feature bundle, component, and dependency.
2. **Schema proposal:** product, payload, qualification and installation-record additions.
3. **Resolver prototype:** deterministic expansion and explanation paths.
4. **Dependency policy:** installer-managed Helm and customer-owned external provider modes, including discovery-only OLM conformance.
5. **Inventory adapter:** seed component contracts from `dependencies.yaml` without treating it as qualified metadata.
6. **Pilot bundle fixtures.** Implement the three workload probes, within-installation dependency checks and cross-installation isolation tests.
7. **Render integration:** `k8s-manifest-kit` evaluation and Helm release-client decision.
8. **Plan projection.** Show feature, component, runtime and dependency changes with reason codes.
9. **Installation record.** Capture committed selections, exact artifact identities and deployment owners.
10. **Runtime lifecycle test.** Update one runtime default through a product release and roll it back while probing an unchanged peer.
11. **GitOps stage projection:** the same normalized qualified graph, artifact digests, customer behavior, checkpoints, recovery outcomes, and support state, with deployer-specific identity and ownership checked against declared invariants.
12. **Current-config mapping:** DSC, DSCI, and `odh-gitops` compatibility table.
13. **Product review.** Verify exact bindings, support levels and recovery for each product using the bundle.

## 15. Background tradeoffs

### 15.1 Why not one chart per product?

One chart is attractive because it compresses installation into a familiar command. It does not make the application graph atomic. Database migration, CRD conversion, external providers, ownership transfer, and workload verification still require product logic. A product-wide chart also turns every dependency update into a chart update and encourages consumers to assume every values combination is supported.

### 15.2 Why not one chart per feature bundle?

Feature bundle identity should survive implementation changes. A feature bundle may use several independently owned components or share one component with another feature bundle. Forcing one chart per feature bundle either duplicates deployments or creates charts with unclear ownership.

### 15.3 Why retain component charts?

Component charts align well with engineering ownership, independent build pipelines, security scanning, and targeted rendering. They are reusable implementation units. The product release and resolver supply the qualification, derived change closure, and lifecycle coordination that charts alone lack.

### 15.4 Why retain product releases if feature bundles upgrade separately?

Independent delivery increases the number of possible combinations. The product pins the implementations. The publisher must qualify every combination and move admitted by the signed release rules. The installer records the concrete source and target in the customer's plan and changes only the affected deployments.

### 15.5 Why is the dependency inventory not enough?

The inventory answers evidence questions about external operators and APIs. It intentionally excludes product composition, runtime services without established operators, lifecycle ownership, support, compatibility, migration, and recovery. Those exclusions make it a focused research artifact and mean a release resolver needs additional contracts.

## 16. Source material

Repository-local sources:

- [Product composition and release metadata](architecture/product-composition-and-release-metadata.md)
- [Installer Architecture](architecture/installer-architecture.md)
- [Shared Glossary](glossary.md)
- [Component Dependencies and APIs](inventory/README.md)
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
