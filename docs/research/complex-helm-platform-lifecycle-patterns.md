---
title: Lifecycle Patterns in Complex Helm-Installed Kubernetes Products
status: draft
date: 2026-12-09
role: supporting research and architecture gap analysis
---

# Lifecycle Patterns in Complex Helm-Installed Kubernetes Products

## How to review this document

This report is supporting research, not a normative architecture decision. Sections 1 through 3 summarize the question and findings. Sections 4 through 7 examine GitLab, DataHub, Istio, and JFrog Platform. Sections 8 and 9 identify common lifecycle and GitOps patterns. Sections 10 and 11 compare those patterns with the proposed `rhai` design. Section 12 lists recommendations for later design work. The [installer architecture](../architecture/installer-architecture.md) and accepted future decision records remain authoritative when they differ from this report.

## 1. Research question

OpenShift AI has a complex product graph: independently developed components, optional capabilities, shared services, CRDs, controllers, persistent data, architecture and accelerator variants, and cross-component compatibility requirements. This report asks:

1. Do similarly complex Kubernetes products use Helm as their primary installation mechanism?
2. Do any provide an excellent installation, upgrade, and migration experience?
3. Which lifecycle techniques should the proposed `rhai` architecture adopt?
4. Which of those techniques are already present in the draft design, and which remain incomplete?

The comparison separates three concerns that are often conflated:

- **Installation:** creating a new product instance after prerequisites are available.
- **Upgrade:** moving an existing instance to a newer supported version using the same management model.
- **Migration:** changing ownership, packaging, infrastructure, APIs, or data topology while preserving the product instance.

Helm can make the first concern concise without making the other two safe or automatic.

## 2. Executive summary

Complex products do install through Helm. GitLab is the closest overall analogue found in this review. DataHub provides a strong example of application-aware migration Jobs and staged upgrades. Istio provides the strongest example of revision-based canary upgrades and a delayed destructive cutover. JFrog Platform demonstrates a configurable umbrella chart spanning several independently useful products.

None has eliminated operational complexity. The better systems encode their supported common path in software and leave documentation for prerequisites, policy decisions, unusual topology changes, and failure recovery. The weaker experiences make documentation itself the workflow.

Helm is not the source of the best lifecycle behavior. The differentiating mechanisms are:

- Machine-readable release and compatibility metadata.
- Preflight discovery and validation.
- Application-specific migration code.
- Explicit ordering and durable checkpoints.
- Health and workload verification gates.
- Side-by-side revisions where the runtime permits them.
- A declared commit point and recovery contract.
- Backup and restore for transitions that cannot be reversed in place.
- A product-level CLI or controller that hides routine Helm and Kubernetes commands.

The proposed `rhai` architecture already contains most of this safety model. Its principal remaining design gaps are:

1. A concrete multi-hop release-transition graph, including required stops.
2. Formal semantics for blocking, background, and post-commit migration work.
3. An optional revisioned or canary deployment contract for components that can safely run versions side by side.
4. Standard health, workload-verification, and migration-result schemas.
5. A portable GitOps execution contract, or an explicit decision to support only named GitOps systems.

## 3. Comparative summary

| Product | Relevant complexity | Primary Helm model | Lifecycle assessment |
| --- | --- | --- | --- |
| GitLab | Web services, background processing, repository storage, registry, gateways, databases, cache, object storage, schema migrations, and optional capabilities | A top-level umbrella chart plus external production dependencies | Closest overall comparison. Installation is consolidated, but upgrades have required stops and migrations. Changes in topology or packaging remain highly procedural. |
| DataHub | Application services, relational data, Kafka, search indices, schema evolution, reindexing, and ingestion | Helm chart with application-specific system-update Jobs | Strong staged upgrade automation. Blocking and non-blocking work is encoded, but backup and operator judgment remain necessary and automatic rollback is not promised after data changes. |
| Istio | Cluster-wide APIs, control planes, gateways, admission webhooks, workload proxies, and shared resources | Coordinated Helm releases for base, control plane, gateways, and optional components | Strongest canary and pre-commit rollback pattern. Revisioned control planes can coexist, but workload migration and shared-resource handling still require orchestration. |
| JFrog Platform | Artifactory, Xray, Distribution, shared routing, databases, queues, storage, security keys, and optional products | Configurable umbrella chart with independently enabled products | A concise common install and upgrade path, but production prerequisites and exceptional migrations still depend heavily on documentation and operator actions. |

These assessments concern architecture and published workflows. They are not a quantitative customer-satisfaction study.

## 4. GitLab

### 4.1 Why it is comparable

GitLab's top-level chart is an umbrella chart containing multiple GitLab services and supporting infrastructure. Its documented component graph includes Webservice, Sidekiq, Gitaly, Registry, GitLab Shell, migrations, gateways, certificate management, and other services. Production installations also depend on external PostgreSQL, Redis or Valkey, and object storage.

The chart is therefore more than a collection of static Deployments. It assembles a product from stateful services, stateless services, background workers, persistent repositories, shared endpoints, schema migrations, and independently operated infrastructure.

### 4.2 Installation experience

Once prerequisites and external services exist, Helm gives customers one product-level installation surface. The simplicity is real, but some complexity has been moved outside the chart: production database, cache, object storage, secrets, sizing, and Kubernetes infrastructure must already be planned and configured.

This is an important distinction for OpenShift AI. A short `helm install` command does not necessarily imply that the complete supported installation is simple or self-contained.

### 4.3 Upgrade experience

GitLab encodes database migrations in a dedicated migrations subchart and documents supported upgrade paths. Some releases are required upgrade stops. An administrator may need to:

- Calculate the permitted path to the target version.
- Upgrade through intermediate releases.
- Wait for background migrations at each stop.
- Back up the installation.
- Preserve selected configuration while accepting new chart defaults.
- Run pre-deployment and post-deployment migrations.
- Pause and resume workloads in the documented sequence.
- Run post-upgrade health checks.

This is reliable engineering, but it is not a single opaque Helm transaction.

### 4.4 Migration experience

Migration between GitLab installation or infrastructure models is more manual than an ordinary upgrade. Moving data from another GitLab packaging model into the Helm deployment uses a same-version backup and restore, object-storage preparation, secret conversion, and workload restarts.

GitLab's removal of bundled PostgreSQL, Redis, and MinIO provides an especially relevant example. Customers must provision replacements, back up data, reconfigure GitLab, restore or transfer data, validate the new services, and clean up the old resources. Helm coordinates product configuration, but it does not make the topology change intrinsically reversible.

### 4.5 Relevant lessons

- Represent supported source-to-target transitions explicitly.
- Give application migrations their own executable artifact.
- Treat version stops and background migration completion as machine-readable constraints.
- Do not equate one umbrella chart with one atomic or reversible upgrade.
- Expect a change of packaging or stateful infrastructure to require a migration contract, not merely Helm adoption.

### 4.6 Sources

- [GitLab chart architecture](https://docs.gitlab.com/charts/architecture/architecture/)
- [GitLab migrations chart](https://docs.gitlab.com/charts/charts/gitlab/migrations/)
- [Plan a GitLab upgrade path](https://docs.gitlab.com/update/upgrade_paths/)
- [Upgrade GitLab Helm chart instances](https://docs.gitlab.com/charts/installation/upgrade/)
- [Restore a GitLab Helm installation](https://docs.gitlab.com/charts/backup-restore/restore/)
- [Migrate from bundled Redis, PostgreSQL, and MinIO](https://docs.gitlab.com/charts/installation/migration/bundled_chart_migration/)

## 5. DataHub

### 5.1 Why it is comparable

DataHub is a data and metadata platform with several application services and consumers, relational state, event transport, search indices, ingestion processes, and schema and index evolution. Its lifecycle has both Kubernetes-resource changes and application-data changes.

### 5.2 Upgrade experience

DataHub's Helm workflow runs a system-update Job for schema changes and reindexing. Its zero-downtime design separates an upgrade into:

1. A blocking system-update Job.
2. Rollout of the application components.
3. A non-blocking system-update Job.

Helm hooks order those phases. The application-specific image, rather than Helm templates, understands the database and search migrations.

This is one of the stronger examples of encoding the common upgrade path in software. The same documentation also illustrates its boundary: customers must back up primary data and search state, examine breaking changes for every intervening version, account for migration time, and verify search and ingestion afterward. DataHub does not claim that Helm rollback reverses completed data migration or reindexing.

### 5.3 Relevant lessons

- Separate application migration code from chart rendering.
- Define which work blocks rollout and which may continue in the background.
- Prevent a later upgrade while required background work remains incomplete.
- Preserve a durable migration result that health and support tools can inspect.
- Treat backup restoration or forward repair as the recovery path after an irreversible data transition.

### 5.4 Sources

- [Upgrading DataHub](https://docs.datahub.com/docs/how/upgrading-datahub)
- [DataHub upgrades with rendered manifests](https://docs.datahub.com/docs/deploy/rendered-manifest-upgrade)
- [DataHub breaking changes by version](https://docs.datahub.com/docs/how/breaking-changes)

## 6. Istio

### 6.1 Why it is useful but not fully comparable

Istio has a complex Kubernetes footprint: CRDs, cluster-scoped resources, admission webhooks, control planes, gateways, workload proxies, and compatibility across control-plane and data-plane versions. It does not have the same persistent application-data problem as GitLab or DataHub, so its rollback model cannot be copied indiscriminately.

### 6.2 Upgrade experience

Istio recommends a canary upgrade. A new control-plane revision is installed beside the old revision. Selected workloads are pointed to the new revision and restarted, the operator verifies them, and a stable revision tag can later be moved to the new control plane. The old control plane is removed only after migration succeeds.

This design provides a meaningful pre-commit rollback window because the previous control plane still exists. It also reveals the remaining complexity:

- Cluster-wide resources are shared between revisions.
- Workloads must be associated with and restarted against the new revision.
- Gateways require their own canary handling.
- Some rollback paths require restoring the previous gateway manually.
- CRD ownership changes can require a one-time migration.

### 6.3 Relevant lessons

- Use stable logical aliases separately from immutable revision identities.
- Retain the previous revision until target verification completes.
- Migrate a controlled cohort before broad promotion where the component permits it.
- Model shared cluster resources separately from revisioned workloads.
- Make revisioned rollout an optional component capability rather than assuming every component can run active versions concurrently.

### 6.4 Sources

- [Upgrade Istio with Helm](https://istio.io/latest/docs/setup/upgrade/helm/)
- [Istio canary upgrades](https://istio.io/latest/docs/setup/upgrade/canary/)

## 7. JFrog Platform

### 7.1 Why it is comparable

The JFrog Platform umbrella chart can install and enable Artifactory, Xray, Distribution, and shared infrastructure. Product combinations introduce database, queue, storage, key, sizing, and licensing dependencies.

### 7.2 Lifecycle experience

The common path is concise: customers update a values file and run `helm upgrade --install`. Products can be enabled independently. Artifactory may run database converters during startup.

Production still requires substantial preparation. Customers must manage master and join keys, external production databases, storage, sizing, and product-specific configuration. Some installation-time choices cannot be switched casually after deployment. Major-version and stateful-service transitions still require version-specific procedures and backups.

### 7.3 Relevant lessons

- An umbrella chart can expose optional products without treating every combination as supported.
- Product release metadata must qualify combinations above what Helm values technically permit.
- External stateful services reduce chart ownership but do not remove compatibility or upgrade responsibility.
- Secrets and durable identity require lifecycle contracts independent of chart defaults.

### 7.4 Sources

- [Install JFrog Platform using Helm](https://docs.jfrog.com/installation/docs/install-the-jfrog-platform-using-helm-chart)
- [JFrog Platform Helm quick start](https://docs.jfrog.com/installation/docs/install-jfrog-platform-via-helm-quick-start)
- [Upgrade Artifactory Helm deployments](https://docs.jfrog.com/installation/docs/upgrade-helm-charts)

## 8. Common characteristics of better experiences

The better lifecycle experiences do not eliminate documentation. They change its role.

For the normal supported path, software performs the sequence:

1. Discover current state.
2. Select a supported target and path.
3. Check prerequisites and recovery requirements.
4. Execute application-specific migrations in the required order.
5. Roll out changed components.
6. Verify platform health and customer-visible behavior.
7. Preserve or close the rollback window explicitly.
8. Record enough evidence to resume or diagnose the operation.

Documentation explains prerequisites, policy, exceptional paths, and recovery. It should not require customers to reconstruct the product's dependency graph or manually translate a long runbook into Helm and `kubectl` commands for every ordinary upgrade.

The recurring implementation pattern is:

```text
release and compatibility metadata
               |
               v
discovery -> preflight -> reviewed plan
               |
               v
explicit migration stages -> rollout -> verification
               |                         |
               +---- durable state ------+
                                         |
                              commit or recover
```

## 9. GitOps support across the compared products

For this report, GitOps includes more than storing a values file in Git. A complete product lifecycle can involve five layers:

1. Versioned desired state, including chart versions, values, custom resources, and secret references.
2. A reconciler that detects and corrects drift.
3. Ordered lifecycle work for CRDs, migrations, rollout, verification, and cleanup.
4. Durable operational state for work that cannot be derived safely from Git.
5. Coordination with databases, object storage, identity systems, and other external services.

Every compared product supports the first layer. Their treatment of the other four differs substantially.

| Product | Desired state in Git | Applying authority | Lifecycle behavior | Principal boundary |
| --- | --- | --- | --- | --- |
| GitLab | Pinned chart and values, or a GitLab custom resource | Argo CD, Flux, another Helm controller, or the GitLab Operator | The raw chart supports basic reconciliation; the Operator adds upgrade sequencing | GitLab does not provide or test its raw-chart zero-downtime upgrade through a GitOps controller |
| DataHub | Pinned chart version, application version, and values | Helm, Argo CD, or a staged manifest pipeline | Blocking migration, rollout, and non-blocking migration have explicit phases | Applying the complete render in one sync breaks the intended ordering |
| Istio | Separate component releases, immutable revisions, revision tags, and workload labels | Argo CD, Flux, another Helm controller, or a staged pipeline | Multiple revisions make canary state declarative | Preflight, workload restarts, verification, promotion, and old-revision removal still need staged orchestration |
| JFrog Platform | Pinned platform chart and `customvalues.yaml` with external secret references | A generic Helm GitOps controller | Most ordering comes from Helm hooks and application startup | JFrog does not publish an end-to-end GitOps lifecycle contract for the platform chart |

### 9.1 GitLab

GitLab offers two materially different GitOps paths.

The raw Helm path can keep the chart version, values, external-service configuration, and secret references in Git. Argo CD or Flux can render and reconcile those resources. This path covers installation and ordinary configuration changes, but it does not reproduce the complete supported zero-downtime upgrade sequence. GitLab states that its zero-downtime procedure requires ordered operations, while GitOps controllers normally apply chart changes in one sync. GitLab does not provide or test a way to run that procedure through Argo CD or Flux. [GitLab Helm upgrade procedure](https://docs.gitlab.com/charts/installation/upgrade/)

The GitLab Operator provides a stronger declarative boundary. A Git repository can contain a `GitLab` custom resource, and the Operator reconciles the requested chart version and values. This moves chart execution and some upgrade sequencing behind a Kubernetes API. [GitLab Operator installation](https://docs.gitlab.com/operator/installation/)

The Operator has limits that affect the GitOps claim:

- Each Operator version supports a defined subset of GitLab chart versions.
- Zero-downtime upgrades normally advance one minor release at a time.
- The stable Operator cannot adopt an existing raw Helm chart installation.
- The newer `v2alpha1` resources can be written by a GitOps tool and can sequence multi-minor upgrades, but they remain experimental and are not recommended for production. [GitLab Operator overview](https://docs.gitlab.com/operator/) and [experimental custom-resource reference](https://docs.gitlab.com/operator/operator-ui/crd-reference/)

GitLab therefore supports basic chart GitOps and a more capable Operator-mediated model. Neither makes every supported installation or migration path declarative.

### 9.2 DataHub

DataHub provides the clearest first-party guidance for a GitOps-aware upgrade among the products in this review. It treats the pinned chart version and values as source, then regenerates the render for every deployment. It advises against maintaining hand-edited rendered YAML as the source of truth.

Its zero-downtime upgrade has three phases:

1. A blocking system-update Job.
2. Application rollout.
3. A non-blocking system-update Job.

Helm hooks order these phases during `helm upgrade`. Argo CD can translate them into `PreSync`, normal sync, and `PostSync` behavior. A rendered-manifest or Kustomize pipeline must split the output and apply each phase separately. Creating every rendered object at once can start new workloads before the blocking migration finishes. [DataHub rendered-manifest upgrade](https://docs.datahub.com/docs/deploy/rendered-manifest-upgrade)

Git records the requested versions and configuration. Migration progress, Job results, and application data remain cluster or service state. If an irreversible migration or reindexing fails, DataHub requires redeployment and, when necessary, restoration from backup rather than automatic Git or Helm rollback. [DataHub upgrade recovery](https://docs.datahub.com/docs/how/upgrading-datahub)

DataHub demonstrates that lifecycle-safe GitOps needs explicit execution phases. A single declarative render is not enough.

### 9.3 Istio

Istio's packaging works naturally with a repository that declares several Helm releases: base resources, control planes, gateways, CNI components, and other optional parts. Chart versions, values, revision names, revision tags, and workload labels can all be reviewed in Git.

Istio explicitly acknowledges Argo CD and Flux installations that use Helm rendering and Server-Side Apply. It requires a particular webhook failure-policy value to avoid a field-manager conflict. Its documentation also warns that a plain `helm template` installation is not tested as part of releases, does not preserve Helm dependency ordering or environment discovery, and does not prune removed resources automatically. [Istio Helm installation](https://istio.io/latest/docs/setup/install/helm/)

Revisioned upgrades provide strong GitOps building blocks:

- The old and new control-plane revisions can both be declared.
- Stable and canary tags can point to immutable revisions.
- Namespace labels can assign workload cohorts to a tag.
- Promotion can change the stable tag, followed by removal of the old revision.

The full operation still contains finite steps. Operators must run preflight analysis, restart or migrate workloads, inspect proxy and traffic health, promote the stable tag, and remove the old control plane only after verification. Some revision-tag resources are generated with `helm template` and applied separately rather than owned by a Helm release. [Istio Helm canary upgrade](https://istio.io/latest/docs/setup/upgrade/helm/)

Istio supplies strong declarative primitives, but the product does not supply one GitOps state machine for the complete canary workflow.

### 9.4 JFrog Platform

JFrog supports the basic Helm form of GitOps. A repository can pin the platform chart, keep `customvalues.yaml`, select products and sizing, and refer to externally managed Secrets. A Helm-aware controller can reconcile that declaration.

The platform chart also contains lifecycle behavior that requires care. For example, it defines pre-upgrade and post-upgrade Jobs for RabbitMQ migration. [JFrog Platform migration hook](https://github.com/jfrog/charts/blob/master/stable/jfrog-platform/templates/migration-hook.yaml)

Argo CD maps many Helm hook annotations to its own sync phases, but Argo CD describes this as compatibility rather than identical Helm lifecycle behavior. [Argo CD Helm hooks](https://github.com/argoproj/argo-cd/blob/master/docs/user-guide/helm.md)

Other parts of the installation also sit outside a Git-only declaration:

- Master keys, join keys, TLS material, database credentials, and licenses need external handling.
- Production databases and storage must be provisioned and upgraded separately.
- Some chart behavior examines existing cluster resources with Helm `lookup` and retains generated Secrets.
- Some database conversion occurs during application startup.
- Product licensing and onboarding can require API or UI actions.

These features can participate in a broader GitOps system, but JFrog does not publish a first-party staged GitOps lifecycle contract comparable to DataHub's. Its public guidance centers on direct Helm installation and upgrade. [JFrog Platform Helm installation](https://docs.jfrog.com/installation/docs/install-jfrog-platform-via-helm-quick-start)

### 9.5 Implications for `rhai`

The comparison supports several boundaries already present in the proposed architecture:

- Git should contain reviewed intent: exact artifacts, plan digest, run identity, and the currently approved stage.
- The cluster should retain operational truth that Git cannot recreate safely, including Leases, fencing epochs, journals, observed postconditions, and migration results.
- Finite, idempotent Jobs should perform migration and verification instead of relying on chart rendering or opaque hooks.
- Advancing to another stage should require successful postconditions and a reviewed promotion.
- GitOps reconciliation must not prune or overwrite operational coordination state.
- Secrets should remain references to an external secret-management process.

The open question is portability. The current design uses Argo CD as its concrete example. A broader contract would define stage inputs, outputs, gates, retry behavior, and operational-state exclusions independently, then supply adapters for Argo CD, Flux, and CI-driven pipelines. If the project does not intend to support that breadth, the product must name its supported GitOps systems and reject unsupported render-and-apply workflows clearly.

## 10. Coverage in the proposed `rhai` architecture

The following ratings describe design coverage, not completed implementation.

### 10.1 Strongly represented

| Observed practice | Current `rhai` design |
| --- | --- |
| Product orchestration above Helm | The shared core resolves releases, inventories the cluster, plans changes, invokes Helm and Kubernetes, runs migrations, verifies health, and records state. CLI and TUI are adapters over that core. |
| Machine-readable dependencies and compatibility | Parent releases and component contracts declare supported artifacts, dependencies, conflicts, capabilities, ownership, recovery behavior, and health. The resolver computes a qualified graph and transitive change closure. |
| Preflight validation | Discovery and planning validate cluster capabilities, ownership, permissions, artifacts, configuration, recovery prerequisites, and stale state before mutation. |
| Explicit migration code | Imperative work is represented as signed, idempotent Jobs or component commands with durable results. The architecture explicitly avoids hiding it in opaque Helm hooks. |
| Durable checkpoints and resume | Plans, run journals, Kubernetes Leases, fencing epochs, postconditions, and idempotent resume behavior are defined. |
| Health-gated cutover | Component health, dependency health, data integrity, stable endpoints, workload evidence, ownership, and support state gate the `verified` checkpoint and explicit commit. |
| Delayed irreversible work | The source remains the last committed state through verification. Irreversible work is deferred to the commit boundary or declared as restore-based or forward-only before execution. |
| Recovery classification | Every supported transition declares `in_place`, `restore`, or `forward_only` behavior rather than treating Helm history as sufficient rollback. |
| Avoiding customer-authored runbooks | `rhai install`, `upgrade`, `apply`, status, doctor, recovery commands, and GitOps stage bundles are intended to execute the supported workflow, including OLM handoffs. |

Relevant design sections include:

- [Compatibility and ownership as data](../architecture/installer-architecture.md#65-treat-compatibility-and-ownership-as-data)
- [Core subsystems](../architecture/installer-architecture.md#10-core-subsystems)
- [Authoritative artifacts](../architecture/installer-architecture.md#11-authoritative-artifacts)
- [Direct and GitOps modes](../architecture/installer-architecture.md#14-direct-and-gitops-modes)
- [Fresh installation and upgrade](../architecture/installer-architecture.md#15-fresh-installation-and-upgrade)
- [Rollback and recovery](../architecture/installer-architecture.md#16-rollback-and-recovery)
- [Live customer migration sequence](../architecture/modular-operator-component-migration.md#12-live-customer-migration-sequence)

### 10.2 Partially represented

#### Release-transition graph

The parent release identifies supported source releases and migration identifiers. The lifecycle engine runs version-pair-specific operations, and the planner resolves a supported source-to-target path.

The design does not yet specify:

- A graph schema for direct edges and required intermediate stops.
- Whether `rhai` automatically chooses a multi-hop route.
- Whether one reviewed plan may span multiple product releases.
- Whether every hop has a separate commit point and recovery contract.
- How unfinished background work blocks the next hop.
- How support policy limits skipped versions or direct jumps.

#### Blocking and background migrations

The design distinguishes preflight, bounded migration, verification, commit, and retryable post-commit cleanup. It does not formally classify migration stages as blocking or background, nor define when a background operation affects readiness, support status, or eligibility for another upgrade.

#### Standard health and verification model

Every component must provide health checks, diagnostics, endpoints, and workload evidence. The exact common condition vocabulary, evidence freshness rules, and standard support-collector schema remain open.

#### Concrete recovery procedures

The recovery classes and qualification requirements are explicit. Each component still needs real backup, restore, forward-repair, and pre-commit reversal procedures, along with evidence that they meet their stated recovery objectives.

## 11. Capability not yet designed generally: revisioned canary rollout

The current ownership-migration workflow retains the source artifacts, fences the old writer, installs the target manager in a suspended or observe-only state, transfers ownership, and then enables target reconciliation. This is appropriate when two controllers must not write the same resources.

It is not a general Istio-style revision model. The current documents do not define:

- Immutable runtime revision identities.
- Stable aliases that can be redirected between revisions.
- Workload cohorts assigned to different revisions.
- Traffic splitting or progressive cohort promotion.
- Parallel active controllers with disjoint ownership.
- Shared-resource behavior while revisions coexist.
- Component-declared limits on supported revision skew.

This should not become a universal requirement. Stateful services, singleton controllers, CRD owners, and shared APIs may not permit active parallel versions. The architecture could instead define an optional component capability with qualified strategies such as `replace`, `suspended_handoff`, and `revisioned`.

## 12. Recommendations for subsequent design work

### 12.1 Define a release-transition graph

Add a machine-readable transition model containing, at minimum:

- Exact or constrained source states.
- Exact target release.
- Required intermediate releases.
- Direct-jump and skip policy.
- Recovery contract and commit point for each edge.
- Required completed migrations before entering or leaving the edge.
- Maximum supported version skew.
- Qualification evidence for the edge.
- Whether one plan may compose the edge with later transitions.

The planner should explain the selected path and reject an unsupported jump before downloading or mutating product resources.

### 12.2 Define migration-stage semantics

Standardize stage classes such as:

- `preflight`: read-only validation.
- `prepare`: reversible setup and recovery preparation.
- `blocking_migration`: must complete before target rollout.
- `rollout`: changes active component versions or managers.
- `verification`: establishes target evidence.
- `commit`: closes the advertised pre-commit rollback window.
- `background_migration`: may run with the target serving but has explicit health and next-upgrade gates.
- `cleanup`: removes obsolete source artifacts after commit.

Each stage should declare idempotency, timeout behavior, concurrency, health effect, rollback or recovery action, and whether another operation may begin while it is incomplete.

### 12.3 Add an optional revisioned-deployment contract

For components able to run versions side by side, define:

- Revision identity and immutable artifact set.
- Stable service or routing alias.
- Shared and revision-specific resources.
- Cohort or traffic-selection mechanism.
- Compatibility with shared CRDs, data, and external services.
- Promotion and rollback gates.
- Maximum coexistence interval and cleanup rules.

The planner must fall back to replacement or suspended handoff when a component does not declare and qualify revisioned behavior.

### 12.4 Standardize verification evidence

Define common schemas for:

- Component readiness.
- Dependency readiness.
- Migration completion.
- Data-integrity checks.
- Endpoint and certificate checks.
- Independent workload probes.
- Evidence age and invalidation.
- Support-status changes.

An explicit policy should state which evidence gates rollout, verification, commit, background completion, and eligibility for the next upgrade.

### 12.5 Define a portable GitOps execution profile

Separate the stage protocol from any one GitOps product. The protocol should define:

- The immutable inputs for each stage.
- The Job or reconciler responsible for execution.
- Required health and migration results.
- Promotion, retry, rollback, and cleanup actions.
- Operational resources that a GitOps controller must not prune or overwrite.
- Secret references and external-service prerequisites.
- How a controller reports unsupported hooks, rendering behavior, or ownership conflicts before mutation.

Argo CD, Flux, and CI-driven integrations can then translate the same protocol into their native ordering and health mechanisms. Product qualification should identify which adapters and versions are supported.

### 12.6 Establish customer-experience acceptance criteria

For every supported common path:

- One `rhai` operation should discover, plan, explain, and execute the workflow.
- The normal path should require no manually constructed Helm or `kubectl` command sequence.
- Interruption should resume from a recorded run identifier.
- A blocked operation should return a stable reason code and safe next action.
- The plan should state the commit point, recovery class, and expected background work before approval.
- Documentation should explain prerequisites and exceptions rather than serving as the executable upgrade engine.

These criteria should be exercised in the [Product and feature bundle pilot](../pilot-proposal.md) and included in release qualification.

## 13. Conclusion

Helm is a credible deployment mechanism for a product as complex as OpenShift AI, but it does not replace product lifecycle engineering. GitLab, DataHub, Istio, and JFrog demonstrate that a good experience depends on software above and beside Helm: release metadata, application-aware migrations, preflight checks, durable orchestration, verification, and explicit recovery.

The proposed `rhai` design has already adopted most of those foundations. It is stronger than the surveyed products in some areas, particularly explicit ownership transfer, plan integrity, durable checkpoints, and the distinction between rollback, restore, and forward recovery. Its remaining gaps are concrete enough to address without changing the overall architectural direction: complete the release-transition model, formalize background migration semantics, support optional revisioned rollouts, standardize verification evidence, and define a portable GitOps execution profile or a narrower explicit support boundary.
