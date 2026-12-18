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

## First live POC

Start with [#42](https://github.com/red-hat-data-services/rhai-install/issues/42) on one clean, connected Linux AMD64 OpenShift cluster. Install only the OpenShift AI Model serving bundle and its required dependencies using direct Helm.

1. [Publish a reference deployment](https://github.com/red-hat-data-services/rhai-install/issues/44) with a signed payload pointing to one OpenShift AI product and one CPU qualification decision, the verification policy, and exact component, chart and image digests. Use the [KServe assessment](research/operators/kserve.md) to list which duties Helm completes, which controllers must keep running and which hardware-specific duties the CPU configuration excludes.
2. [Compare the CLI plan](https://github.com/red-hat-data-services/rhai-install/issues/46) with the reference deployment, including prerequisites, lifecycle owners and images pulled when the model starts. Use the default CPU runtime. Explicit [runtime offers](architecture/installer-architecture.md#21-incremental-releases) are outside this first install.
3. On a reset cluster, install through the live CLI. After it exits, have a regular user deploy the same model and send the same request. Record readiness separately from the actual prediction and compare the response with the expected result.

This proves one fresh install. The full pilot below also covers other products, upgrades, migration and GitOps. Track [additional Phase 1 qualification](#separate-phase-1-qualification) separately.

## Scope and terminology

In this document, **xKS** means the portable Kubernetes target: a bundle contract built from upstream Kubernetes APIs and qualified integrations rather than OpenShift-only APIs. It is not the name of one distribution and it does not mean that every Kubernetes version is automatically supported. Each product release still names the exact Kubernetes distributions and versions it qualifies. The pilot must include at least one non-OpenShift Kubernetes lane so xKS cannot pass by exercising OpenShift alone.

Model serving and Inference serving are intentionally distinct:

- **Model serving** is an OpenShift AI feature bundle. It may use OpenShift integrations and has a migration path from the current OLM-managed OpenShift AI installation.
- **Inference serving** is an RHAI Inference feature bundle. It proves a portable serving outcome on qualified Kubernetes distributions. It may reuse component releases also used by Model serving, but it has its own product qualification, defaults, integration contract, and support boundary.

The full pilot covers the three pairs below and one cross-product coexistence test. Multiple model endpoints and sandboxes are workloads. Track [independent upgrades of named instances](#separate-phase-1-qualification) separately.

## Selected pilot bundles

| Product | Feature bundle | Customer outcome | Initial implementation contributors | Required proof |
| --- | --- | --- | --- | --- |
| Red Hat OpenShift AI | Model serving | Deploy and invoke a predictive model on OpenShift | KServe, a CPU runtime, product-side gateway and certificate integration | Fresh install, current-installation migration, prediction continuity, OpenShift integration, and an incremental product z-stream |
| RHAI Inference | Inference serving | Deploy and invoke a portable inference workload on xKS | Qualified inference controller and runtimes, portable Service or Gateway API integration | Fresh install and upgrade on a non-OpenShift Kubernetes lane, no OpenShift-only resources, and the same customer result through direct and GitOps execution |
| RHAI Agentic | Agent sandboxing | Run an allowed agent workload while blocking a disallowed action | Agent Sandbox API and domain controller, OpenShell or another qualified client, policy integration | Fresh install and upgrade on xKS, allowed-workload success, controlled denial, and narrowly scoped runtime RBAC |

The contributor column is a starting hypothesis. Resolve the executable graph from the product bindings, selected runtime choices and [one qualification decision](architecture/variant-promotion.md). Changing a product pin requires a new version. An additional optional runtime may ship in a new signed snapshot.

<a id="run-the-connected-pilot"></a>

## Pilot milestones

<a id="rehearse-the-workflow-with-the-mock"></a>

### 1. Publish reproducible inputs

Develop the shared installer core, CLI and TUI, project-maintained charts, feature-bundle definitions, product definitions, payload assembly inputs and qualification records in [this POC monorepo](adr/0002-poc-monorepo.md). Follow the [forge practices](forge-practices-for-helm-transition.md) and publish every executable artifact by OCI manifest digest.

For each lane, publish a versioned runbook containing:

- the installer build and digest;
- product, snapshot, qualification attachment, selected decision and trust-policy identities;
- exact component release and executable artifact digests;
- Kubernetes distribution and version, architecture, deployer, cluster identity, and prerequisite owners;
- the plan, approval, apply, status, recovery, and support-bundle commands;
- workload fixtures, observation windows, expected results, and redaction rules.

#### Establish shared-provider feasibility

Compare the signed dependency declarations for RHAI Inference and RHAI Agentic on the same qualified non-OpenShift distribution and version. Publish these inputs for the [coexistence test](#prove-shared-provider-reuse-on-one-cluster) before running it.

| Input | Required evidence |
| --- | --- |
| Shared provider | Stable ID, independent lifecycle owner and the same installer-managed cluster-scoped component release and executable digests qualified by both product variants |
| Two consumers | Each product's dependency declaration, namespace-scoped unit and the specific customer probe operation that uses the provider |
| Incompatible case | A conflicting requirement and the expected rejection before writes |

If the products have no real provider in common, mark coexistence blocked. Continue the individual lanes. Select another qualified pair through a reviewed update to the matrix before claiming shared-provider coverage. Do not add an artificial dependency to make the test pass.

#### Prepare the CLI fixtures

The [two-bundle mock](../cmd/rhai/README.md#install-and-upgrade) rehearses one OpenShift AI installation and simulates OLM Subscription creation. Before using mock output in the runbook, update the fixtures for the three selected pairs and the provider ownership checks below. Only live runs count toward acceptance.

<a id="test-direct-helm-installation-first"></a>

### 2. Pass connected direct installation

Start each lane from a resettable connected cluster. Plan and install one product and its selected bundle without a privileged RHAI assembly controller. Verify the resolved component graph, dependency choices, lifecycle owners, mutation scopes, canonical plan digest, deployer identities, and installation record before running the customer probe.

Verify discovery, conformance, product-side wiring and ownership retention for customer-owned providers. Reject incompatible, unauthorized or ambiguous state before writes. For OLM, reuse a compatible provider under its current owner. If absent, show the required package, channel, namespace, APIs and administrator action. Preserve the selection and retry discovery after installation. Even with `allow-install`, neither case may plan a Subscription write. Offer installation only for a qualified installer-managed Helm provider with explicit consent.

#### Check dependency selection within one product

Use a planner fixture with a qualified default and a newer qualified alternative. Compare the resolved dependency and selection reason with [ADR 0003](adr/0003-helm-orchestration-and-journal.md#proposed-decision).

| Case | Expected result |
| --- | --- |
| Fresh install with no competing requests | Use the default when it satisfies every consumer. |
| Upgrade with no required dependency change | Retain the installed version if it remains qualified. |
| Competing requests | Select the newest candidate satisfying every constraint and the complete product graph. |
| No qualified combination | Block before dependency or workload writes. |

### 3. Prove the customer outcomes

Run probes with a separate regular-user identity after the installer process exits:

- **Model serving:** apply the versioned namespaced model fixture, wait for its supported serving condition, send the pinned request through the qualified OpenShift endpoint path, and compare the prediction with the expected result.
- **Inference serving:** apply the portable model fixture through the product's public API, invoke it through the qualified xKS endpoint integration, and compare the response with the expected result. Reject a rendered Route, SCC, OLM, or other OpenShift-only resource in the non-OpenShift lane.
- **Agent sandboxing:** create a sandbox, run the pinned allowed workload, verify its expected result, then attempt the controlled disallowed endpoint or action and capture the policy denial without recording credentials.

Readiness and workload verification are separate results. A Ready controller or Deployment does not substitute for a passing customer probe.

#### Prove shared-provider reuse on one cluster

Use the [provider and consumer evidence from milestone 1](#establish-shared-provider-feasibility). On a reset cluster, start both products concurrently with the same installation ID in different management namespaces. Only one may reserve the [cluster-wide ID](architecture/installer-architecture.md#116-installation-record-and-migration-journal). Verify the rejected operation makes no changes to the winning installation.

Reset the cluster and use distinct IDs for the coexistence run.

1. Install the first product and provision the provider under an independent lifecycle identity. Record the provider ID, owner, deployer identity, revision and digests. Start the first customer probe.
2. Preview the second product with an incompatible provider requirement. Verify rejection before any writes. Then install the compatible release. Trace each product's namespace-scoped units to the same cluster-scoped provider in the resolved graph. Verify a single deployment, one owner and two recorded consumers. Run both customer probes.
3. Check that unfiltered status lists both products. For each ID compare the product, installation and namespace selected by status, diagnosis, upgrade preview, support collection and removal preview. Verify the support archive excludes unrelated workloads.
4. Use this shared baseline for the xKS upgrades in milestone 4. Upgrade one product at a time on reset copies. Verify that the other installation stays unchanged and its probe keeps passing.
5. On a separate copy, preview removal of the product that originally provisioned the provider. Check that the plan accounts for recorded and discovered consumers and retains the provider. Apply the reviewed plan. Verify that the provider keeps its identity, owner, revision and digests, the surviving consumer remains recorded, and its probe passes throughout removal. A separate attempt to remove the still-used provider must fail before writes.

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

Follow [ADR 0005](adr/0005-same-minor-olm-helm-conversion.md). Reach the transition product version through OLM first. Record a baseline after that upgrade and before conversion. Qualify the exact observed source and customizations against a same-minor product and a signed payload decision covering the exact handoff. Negative tests must reject a different minor, an unqualified patch and any unmatched workload digest before writes.

Use reset copies for pre-commit rollback, successful conversion, a separately approved return and a later Helm upgrade. The [mock](../cmd/rhai/README.md#rehearse-olm-handoff-and-recovery) demonstrates the choices. The following evidence requires a live cluster.

- Compare installed component identities, executable digests, pod UIDs, restart counters and rollout history before and after both handoffs. Require no conversion-induced rollout, recreation or restart of running application workloads. Control-plane certificate and trust changes are permitted only as declared under [ADR 0009](adr/0009-standardize-certificate-management.md) and must match the qualified conversion plan.

- Preserve model resources, data, configuration, endpoint behavior and product-owned integration bindings.
- Preserve customer custom resources, CRDs, stored versions, conversion and admission behavior, and required webhooks until their qualified lifecycle stages allow a change.
- Reversibly suspend source reconciliation before ownership transfer.
- Start an independent prediction probe with retries disabled before the first cluster mutation or source Git change. Keep it running through rollback or through commit, cleanup and any return.
- Restore the pinned OLM source as manager and prove it reconciles a controlled change before reporting `rolled_back`.
- Keep rollback available until the installation-level commit decision. Retain pinned source artifacts, compatible APIs and configuration through the full return window, including any disconnected mirror.
- Show both return limits before approval. Verify that reads, no-ops and accepted workload writes preserve eligibility. Exercise expiry and a state-changing Helm operation separately. Require a warning before that operation and reject a previously saved return plan after either limit.
- Exercise return as a new run. Fence Helm before enabling OLM, verify single-writer reconciliation and read back writes made since conversion. Repeat the interruption tests in both directions, including GitOps resync and runner replacement.
- Meet the original maximum pause interval and exclude stale or simultaneous writers in every [interrupted handoff test](#recover-an-interrupted-handoff).
- Record source and target owners, restoration artifacts, plan digest, Leases, fencing epochs, journal checkpoints and the eligible next action.

#### Recover an interrupted handoff

Use the [per-writer recovery procedure](architecture/modular-operator-component-migration.md#17-rollback-and-commit-point) on reset copies. Test rollback from `prepared` and from a handoff with writers in different states.

| Interrupt the runner | Evidence required |
| --- | --- |
| Immediately before and after the source fence takes effect, including before the writer record shows `quiesced` | The replacement runner reconciles the pending fence and observed activity without restarting the pause timer. |
| During transfer of fields, owner references or finalizers | Both writers stay stopped until ownership and source-compatible data and APIs are restored. |
| During restoration, including after recording source activation but before re-enabling reconciliation | The target remains fenced. Recovery finishes once and repeated rollback makes no further changes. |

Correlate writer transitions, Lease epochs and timestamps with the independent probe. Show that ownership was restored before source writes resumed and that the maximum pause was respected without dual writers.

If the late-January 2027 checkpoint does not select a 3.7 migration bridge, this lane validates the eventual supported migration path rather than implying that 3.7 ships it.

<a id="expanded-qualification"></a>

### 6. Qualify GitOps, disconnected, and portability behavior

After connected direct installation passes, repeat the relevant lanes through the Phase 1 Argo CD contract and from a trusted private mirror:

- Give each independently targetable deployment its own Application or ApplicationSet child, tracking scope, and prune boundary.
- For a GitOps-managed OLM source, show the reviewed change that suspends or removes its Subscription, OperatorGroup, and operator custom-resource declarations at the eligible handoff stage. Prove pruning cannot race the transfer and that pre-commit rollback restores both the declarations and source reconciliation; do not recover with direct writes against GitOps-owned resources.
- Verify [journal initialization](cli/cli-automation-and-recovery.md#gitops-run-initialization) under concurrent submissions of the same approved run. Require one matching sequence-zero record before the first workload sync. A missing journal on resume must block progress. Verify sync and pruning preserve operational Leases, epochs and journal state.
- Save a direct plan before Argo CD takes ownership. Replay it afterward and show that it stops before workload or ownership writes.
- Inject drift and a failed stage. Prove recovery leaves unrelated applications untouched. For privileged stages, exercise [independent cleanup](cli/cli-automation-and-recovery.md#grant-creation-and-cleanup) after interruption. Record the terminal outcome, verify no grants or Jobs remain and confirm a late or repeated submission cannot recreate them.
- Mirror the signed payload, selected product, qualification attachment, trust policy, charts, images, lifecycle artifacts, verification artifacts, collectors, and migration recovery content by digest.
- Block planning or cutover when a required target or source-restoration artifact is missing, substituted or no longer trusted.
- Exercise [trusted remediation](architecture/installer-architecture.md#trusted-remediation) in connected and mirrored runs. After installation, change the trust policy so an installed artifact loses trust. Verify ordinary changes stop and recovery rejects untrusted inputs. Apply a separately approved transition using only trusted replacements and recovery artifacts. Retain both the original and current verdicts in status and support evidence.
- Run Inference serving and Agent sandboxing on at least one qualified non-OpenShift distribution. Add an OpenShift lane where useful, but do not use it as the only xKS evidence.
- Exercise the actual runtime service accounts under the declared Pod Security posture and, on OpenShift, the default restricted SCC. Any exception must be separately owned, least-privileged, and absent from lanes that do not require it.

### 7. Validate CLI, TUI and automation workflows

Use the same pinned inputs and unchanged cluster state for each preview. Compare the results against the [automation and recovery contract](cli/cli-automation-and-recovery.md). Use reset copies for the execution tests.

| Scenario | Passing result |
| --- | --- |
| CLI, TUI and CI preview | The same selection, defaults and provider choices produce the same executable plan digest. CLI JSON and guided review agree on blockers and next actions. |
| Independent CI approval | Apply accepts the reviewed digest. A mismatched digest fails before cluster writes or GitOps output. |
| Direct upgrade | The default run commits after verification. With `--pause`, the verified run waits for an explicit commit or rollback. Exercise both decisions on separate copies. |
| Plan export | Edit a selection, save the revised plan in the TUI, compare the CLI digest and verify that saving did not apply changes or render files. |
| Rollback across commit | Use `rhai rollback` before and after conversion commit on separate copies. A stale request must never authorize a reverse handoff. Require a new digest and verify both eligibility limits. |
| Recovery across interfaces | Interrupt a CLI run and resume it in the TUI. Repeat in reverse. Both interfaces report the same eligible actions and final result without repeating completed work. |
| Diagnosis | An administrator uses a redacted support bundle to identify the failed checkpoint and verify the recommended next action against live status. |

#### Check whether an administrator can choose the next action

Use the [independent administrator rehearsal](cli/cli-walkthrough.md#rehearse-with-an-administrator-outside-the-pod) to test the [proposed workflow](cli/cli-interface.md#execution-modes). Give the participant a cluster and a goal without naming a command, chart or controller. Ask them to preview a change, explain its effect and cancel it. Repeat with a missing customer-owned prerequisite and an interrupted run.

Record the first point where the participant needed help or predicted the wrong effect. Check whether they could identify the target and owner, distinguish writing files from changing the cluster, locate the rollback boundary and recover without re-entering valid choices. Compare the selected outcome with a regular user's workload result after an approved run.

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
| Interfaces | CLI, TUI and unattended execution with independent approval, interruption and recovery |
| Lifecycle | Fresh install and z-stream upgrade for all three, plus OLM migration for OpenShift AI Model serving |
| Coexistence | Inference serving and Agent sandboxing on the same non-OpenShift cluster, including shared-provider reuse, isolated upgrades and removal of the first product in direct and GitOps modes |

## Evidence and acceptance

Every run retains the reviewed plan and digest, approval binding, release and artifact identities, provider ownership, deployer state, journal checkpoints, workload observations, trust verdicts, and redacted support bundle. Use independent probes with thresholds fixed before the run. Record latency, errors, timeouts, incorrect results, and policy denials rather than reporting only a final pass label.

The pilot is complete when all seven milestones have passing evidence and the following criteria hold. A blocked coexistence test keeps the pilot open even if the individual product lanes pass.

1. All three customer probes pass after the installer exits.
2. The xKS bundles pass on a qualified non-OpenShift Kubernetes lane without rendering OpenShift-only APIs.
3. No RHAI meta-operator or retained installer-wide credential is required.
4. Direct and GitOps modes reach the same normalized qualified graph, executable digests, customer behavior, recovery outcome, and product support state while retaining their declared deployer-specific identities.
5. Each incremental product release changes only its qualified closure. The [shared-provider checks](#prove-shared-provider-reuse-on-one-cluster) pass in both modes, including uninterrupted service for the surviving product during removal and zero writes on incompatible reuse or attempted removal of an in-use provider.
6. The Model serving migration passes both commit and pre-commit rollback runs with continuous independent workload evidence. The rollback run proves restored source reconciliation.
7. An administrator outside the pilot team can repeat the published commands against the referenced build and obtain the same result.

## Separate Phase 1 qualification

### Independent variant promotion

For the [z-stream rehearsal](initiative-brief.md#delivery-and-evidence), publish a snapshot with one CPU platform while a second is pending. Install the first and verify the second is unavailable. Once the second qualifies using existing pins, publish an expanded attachment and snapshot. Install the second. Verify the product digest, first decision and its executable digests stayed fixed.

### Independent runtime delivery

Use the [worked update and retirement cases](research/runtime-release-metadata-proposal.md#what-the-customer-sees) after the CPU POC. Add a runtime offer without changing the product or its defaults. Show that publication causes no writes. Update only the selected registration, probe it and its unchanged peer, then rehearse pre-commit recovery. Retire an offer and block a pending new selection while preserving qualified installed support. Verify a later product patch provides a path for installed retired versions.

### Provider recovery after installer exit

In direct and GitOps runs, exercise a [customer-owned integration](adr/0004-product-scoped-installation.md#required-proof) used by Model serving. With `rhai` stopped, have the provider owner restart the provider or rotate its certificate according to the integration contract. Repeat the regular-user prediction through the same endpoint. Record the owner, trust and endpoint recovery, elapsed time against the declared limit and prediction result. Verify that provider ownership stayed unchanged.

### Independent named instances

Keep the [Phase 1 named-instance requirement](architecture/installer-architecture.md#phase-1-isolated-working-variant) open after this pilot until the [MLflow qualification plan proposed in #34](https://github.com/red-hat-data-services/rhai-install/blob/47f45f311e7b183d85cd48b7f6092a9689ff0d66/docs/architecture/mlflow-namespaced-installation.md#qualification-plan) has live evidence. In direct and GitOps modes, install two Experiment tracking instances in separate namespaces with independent deployer identities and data stores. Upgrade and roll back one while probing both. Verify that the peer's revision or sync identity, pods, endpoint, data and managed fields remain unchanged. Removing one instance must retain the peer and any provider it still uses.

## Explicitly deferred

- Standalone OpenShell Helm adoption. The [mock walkthrough](cli/cli-walkthrough.md#preview-standalone-openshell-adoption) remains available for rehearsal. A future live test must preserve existing sandbox data and provider ownership, verify existing and new workloads after adoption, and restore standalone Helm management on rollback.
- Production product names, entitlements, pipelines, advisory flow, and support publication.
- Accelerator-specific serving and sandboxing lanes beyond the first promoted pilot variant.
- Any product or bundle combination not listed in the signed pilot product release metadata.
