---
title: Product and Feature Bundle Pilot Proposal
status: draft
date: 2026-12-15
role: proposed validation plan
---

# Product and feature bundle pilot proposal

This pilot validates the product-scoped architecture through three customer outcomes rather than treating individual controllers or charts as the unit of demonstration:

1. **Model serving** in Red Hat OpenShift AI on OpenShift.
2. **Inference serving** in RHAI Inference on xKS.
3. **Agent sandboxing** in RHAI Agentic on xKS.

The bundle names identify selectable outcomes. They do not make KServe, OpenShell, or another implementation component the customer-facing installation boundary. Each product release independently qualifies the exact component releases, executable digests, providers, configuration, and coexistence graph behind its bundle.

This is a Phase 1 validation plan, not a commitment that every lane ships in one product release. Product integration and production qualification remain Phase 2 work. Terminology follows [ADR 0004](adr/0004-product-scoped-installation.md) and the [shared glossary](glossary.md).

## Scope and terminology

In this document, **xKS** means the portable Kubernetes target: a bundle contract built from upstream Kubernetes APIs and qualified integrations rather than OpenShift-only APIs. It is not the name of one distribution and it does not mean that every Kubernetes version is automatically supported. Each product release still names the exact Kubernetes distributions and versions it qualifies. The pilot must include at least one non-OpenShift Kubernetes lane so xKS cannot pass by exercising OpenShift alone.

Model serving and Inference serving are intentionally distinct:

- **Model serving** is an OpenShift AI feature bundle. It may use OpenShift integrations and has a migration path from the current OLM-managed OpenShift AI installation.
- **Inference serving** is an RHAI Inference feature bundle. It proves a portable serving outcome on qualified Kubernetes distributions. It may reuse component releases also used by Model serving, but it has its own product qualification, defaults, integration contract, and support boundary.

The first pilot covers the three pairs below and one cross-product coexistence test. Multiple model endpoints and sandboxes are product workloads. They do not satisfy the separate [Phase 1 named-instance update requirement](architecture/installer-architecture.md#phase-1-isolated-working-variant). The MLflow deep dive will define the Experiment tracking lifecycle units for that later test.

## Selected pilot bundles

| Product | Feature bundle | Customer outcome | Initial implementation contributors | Required proof |
| --- | --- | --- | --- | --- |
| Red Hat OpenShift AI | Model serving | Deploy and invoke a predictive model on OpenShift | KServe, a CPU runtime, product-side gateway and certificate integration | Fresh install, current-installation migration, prediction continuity, OpenShift integration, and an incremental product z-stream |
| RHAI Inference | Inference serving | Deploy and invoke a portable inference workload on xKS | Qualified inference controller and runtimes, portable Service or Gateway API integration | Fresh install and upgrade on a non-OpenShift Kubernetes lane, no OpenShift-only resources, and the same customer result through direct and GitOps execution |
| RHAI Agentic | Agent sandboxing | Run an allowed agent workload while blocking a disallowed action | Agent Sandbox API and domain controller, OpenShell or another qualified client, policy integration | Fresh install and upgrade on xKS, allowed-workload success, controlled denial, and narrowly scoped runtime RBAC |

The contributor column is a starting hypothesis, not bundle authority. The signed parent product release, promoted variant, and component contracts determine the executable graph used by a run. Changing that graph requires a new reviewed product release and evidence.

<a id="run-the-connected-pilot"></a>

## Pilot milestones

<a id="rehearse-the-workflow-with-the-mock"></a>

### 1. Publish reproducible inputs

Develop the shared installer core, CLI and TUI, project-maintained charts, feature-bundle definitions, parent releases, variant manifests, and promotion records in [this POC monorepo](adr/0002-poc-monorepo.md). Follow the [forge practices](forge-practices-for-helm-transition.md) and publish every executable artifact by OCI manifest digest.

For each lane, publish a versioned runbook containing:

- the installer build and digest;
- product, product release, variant, promotion record, and trust-policy identities;
- exact component release and executable artifact digests;
- Kubernetes distribution and version, architecture, deployer, cluster identity, and prerequisite owners;
- the plan, approval, apply, status, recovery, and support-bundle commands;
- workload fixtures, observation windows, expected results, and redaction rules.

The [two-bundle mock](../cmd/rhai/README.md#install-and-upgrade) rehearses Model serving and Agent Ops in one OpenShift AI installation. It cannot demonstrate cross-product reuse. Update the fixtures to the three selected product-and-bundle pairs before using screenshots or command output in the runbook. Only live runs count toward acceptance.

<a id="test-direct-helm-installation-first"></a>

### 2. Pass connected direct installation

Start each lane from a resettable connected cluster. Plan and install one product and its selected bundle without a privileged RHAI assembly controller. Verify the resolved component graph, dependency choices, lifecycle owners, mutation scopes, canonical plan digest, deployer identities, and installation record before running the customer probe.

For a customer-owned provider, verify discovery, conformance, product-side wiring, ownership retention, and a zero-write rejection for incompatible, unauthorized, or ambiguous state. An existing OLM-backed provider is customer-owned unless a separate qualified contract says otherwise; `rhai` may report the required package, channel, APIs, and administrator action but does not create or upgrade its Subscription.

### 3. Prove the customer outcomes

Run probes with a separate regular-user identity after the installer process exits:

- **Model serving:** apply the versioned namespaced model fixture, wait for its supported serving condition, send the pinned request through the qualified OpenShift endpoint path, and compare the prediction with the expected result.
- **Inference serving:** apply the portable model fixture through the product's public API, invoke it through the qualified xKS endpoint integration, and compare the response with the expected result. Reject a rendered Route, SCC, OLM, or other OpenShift-only resource in the non-OpenShift lane.
- **Agent sandboxing:** create a sandbox, run the pinned allowed workload, verify its expected result, then attempt the controlled disallowed endpoint or action and capture the policy denial without recording credentials.

Readiness and workload verification are separate results. A Ready controller or Deployment does not substitute for a passing customer probe.

#### Prove shared-provider reuse on one cluster

Run RHAI Inference and RHAI Agentic together on one qualified non-OpenShift cluster. Before starting, name an installer-managed cluster-scoped provider both workloads use. Both signed product releases must qualify the same provider release and executable digests for the selected variants. If they have no such provider in common, report this milestone as blocked.

1. Install the first product and provision the provider under an independent lifecycle identity. Record the provider ID, owner, deployer identity, revision and digests. Start the first customer probe.
2. Preview the second product with an incompatible provider requirement. Verify rejection before any writes. Then install the compatible release. Trace each product's namespace-scoped units to the same cluster-scoped provider in the resolved graph. Verify a single deployment, one owner and two recorded consumers. Run both customer probes.
3. Use this shared baseline for the xKS upgrades in milestone 4. Upgrade one product at a time on reset copies. Verify that the other installation stays unchanged and its probe keeps passing.
4. On a separate copy, preview removal of the product that originally provisioned the provider. Check that the plan accounts for recorded and discovered consumers and retains the provider. Apply the reviewed plan. Verify that the provider keeps its identity, owner, revision and digests, the surviving consumer remains recorded, and its probe passes throughout removal. A separate attempt to remove the still-used provider must fail before writes.

Retain the before-and-after graphs, provider records, reviewed plans, rejection evidence and probe results. Repeat the same checks through Argo CD in milestone 6, including proof that pruning the first product leaves the provider and surviving application intact.

<a id="follow-on-lifecycle-checks"></a>

### 4. Exercise incremental product releases

Publish one new product z-stream per pilot product in which one component release changes and unchanged component releases and executable digests carry forward. For each lane:

1. Preview the exact direct and transitive change closure.
2. Apply the upgrade and repeat the customer probe through the observation window.
3. Verify unchanged deployer revisions, pod identities, data, endpoints, and managed fields remain unchanged where the contract requires it.
4. On a reset copy, perform the declared pre-commit rollback and prove the source release reconciles and the customer probe passes.
5. Report the complete product installation as supported only when the resulting graph is qualified by the target product release.

An independently published component release is not itself an eligible customer upgrade until a product release qualifies it.

### 5. Exercise the OpenShift AI migration lane

Use the Model serving lane for the required current-installation migration. Start with a pinned, realistic OLM-managed OpenShift AI source and a running model. Before cutover, define and verify the DSC and DSCI field mappings tracked in [issue #19](https://github.com/red-hat-data-services/rhai-install/issues/19).

The migration passes only when it:

- preserves the declared model resources, data, configuration, endpoint behavior, and product-owned integration bindings;
- preserves customer custom resources, CRDs, stored versions, conversion and admission behavior, and required webhooks until their qualified lifecycle stages allow a change;
- reversibly suspends source reconciliation before ownership transfer;
- runs an independent prediction probe with retries disabled through handoff, rollback, and commit in separate reset runs;
- restores the pinned OLM source as manager and proves it reconciles a controlled change before reporting `rolled_back`;
- keeps rollback available until the installation-level commit decision and treats irreversible cleanup as post-commit work;
- fences stale writers and enforces the declared maximum quiescence interval after runner loss;
- records source and target owners, restoration artifacts, plan digest, Leases, fencing epochs, journal checkpoints, and the eligible next action.

If the late-January 2027 checkpoint does not select a 3.7 migration bridge, this lane validates the eventual supported migration path rather than implying that 3.7 ships it.

<a id="expanded-qualification"></a>

### 6. Qualify GitOps, disconnected, and portability behavior

After connected direct installation passes, repeat the relevant lanes through the Phase 1 Argo CD contract and from a trusted private mirror:

- Give each independently targetable deployment its own Application or ApplicationSet child, tracking scope, and prune boundary.
- For a GitOps-managed OLM source, show the reviewed change that suspends or removes its Subscription, OperatorGroup, and operator custom-resource declarations at the eligible handoff stage. Prove pruning cannot race the transfer and that pre-commit rollback restores both the declarations and source reconciliation; do not recover with direct writes against GitOps-owned resources.
- Keep effective stage privilege outside Git and use the qualified one-use authorizer and durable cleanup backend for privileged stages.
- Inject drift and a finite-stage failure, then prove recovery without syncing, pruning, or changing an unrelated deployment.
- Mirror the parent release, variant, promotion, trust policy, charts, images, lifecycle artifacts, verification artifacts, collectors, and migration recovery content by digest.
- Block planning or cutover when a required target or source-restoration artifact is missing, substituted, or no longer trusted.
- Run Inference serving and Agent sandboxing on at least one qualified non-OpenShift distribution. Add an OpenShift lane where useful, but do not use it as the only xKS evidence.
- Exercise the actual runtime service accounts under the declared Pod Security posture and, on OpenShift, the default restricted SCC. Any exception must be separately owned, least-privileged, and absent from lanes that do not require it.

## Qualification matrix

The runbook expands every supported combination instead of using an unbounded statement such as “all Kubernetes.” At minimum it records:

| Dimension | Required pilot coverage |
| --- | --- |
| Product and bundle | The three selected pairs in this proposal |
| Distribution | Supported OpenShift lane for Model serving; at least one qualified non-OpenShift Kubernetes lane for each xKS bundle |
| Kubernetes version | Every exact version claimed by the pilot release metadata |
| Execution mode | Direct first, then the qualified Argo CD path |
| Connectivity | Connected first, then disconnected for every lane claimed to support it |
| Architecture and accelerator | Initial CPU architecture and accelerator profile, plus negative rejection of an unpromoted variant |
| Product profile | No named profiles in the initial pilot unless a later product release declares and tests them explicitly |
| Lifecycle | Fresh install and z-stream upgrade for all three, plus OLM migration for OpenShift AI Model serving |
| Coexistence | Inference serving and Agent sandboxing on the same non-OpenShift cluster, including shared-provider reuse, isolated upgrades and removal of the first product in direct and GitOps modes |

## Evidence and acceptance

Every run retains the reviewed plan and digest, approval binding, release and artifact identities, provider ownership, deployer state, journal checkpoints, workload observations, trust verdicts, and redacted support bundle. Use independent probes with thresholds fixed before the run. Record latency, errors, timeouts, incorrect results, and policy denials rather than reporting only a final pass label.

The pilot is complete when:

1. All three customer probes pass after the installer exits.
2. The xKS bundles pass on a qualified non-OpenShift Kubernetes lane without rendering OpenShift-only APIs.
3. No RHAI meta-operator or retained installer-wide credential is required.
4. Direct and GitOps modes reach the same normalized qualified graph, executable digests, customer behavior, recovery outcome, and product support state while retaining their declared deployer-specific identities.
5. Each incremental product release changes only its qualified closure. The [shared-provider checks](#prove-shared-provider-reuse-on-one-cluster) pass in both modes, including uninterrupted service for the surviving product during removal and zero writes on incompatible reuse or attempted removal of an in-use provider.
6. The Model serving migration passes both commit and pre-commit rollback runs with continuous independent workload evidence and restored source reconciliation.
7. An administrator outside the pilot team can repeat the published commands against the referenced build and obtain the same result.

## Explicitly deferred

- Standalone OpenShell Helm adoption. The [mock walkthrough](cli/cli-walkthrough.md#preview-standalone-openshell-adoption) remains available for rehearsal. A future live test must preserve existing sandbox data and provider ownership, verify existing and new workloads after adoption, and restore standalone Helm management on rollback.
- Production product names, entitlements, pipelines, advisory flow, and support publication.
- A named-instance Experiment tracking lane, pending the MLflow current-state and desired-state deep dive.
- Accelerator-specific serving and sandboxing lanes beyond the first promoted pilot variant.
- Any product or bundle combination not listed in the signed pilot product release metadata.
