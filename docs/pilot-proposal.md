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

This is a Phase 1 validation plan, not a commitment that every lane ships in one product release. Product integration and production qualification remain Phase 2 work. See the [ADR guide](adr/README.md#which-decision-applies) for installation, composition and promotion rules and the [glossary](glossary.md) for terminology.

## First live POC

Start with [#42](https://github.com/red-hat-data-services/rhai-install/issues/42) on one clean, connected Linux AMD64 OpenShift cluster. Install only the OpenShift AI Model serving bundle and its required dependencies using direct Helm.

1. [Publish a reference deployment](https://github.com/red-hat-data-services/rhai-install/issues/44) with a signed payload pointing to one OpenShift AI product and one CPU-only scope (empty accelerator set), the minimum CLI version, workload checks and exact component, chart and image digests. Use the [KServe assessment](research/operators/kserve.md) to list which duties Helm completes, which controllers must keep running and which hardware-specific duties the CPU configuration excludes.
2. [Compare the CLI plan](https://github.com/red-hat-data-services/rhai-install/issues/46) with the reference deployment, including prerequisites, lifecycle owners and images pulled when the model starts. Use the default CPU runtime. Explicit [runtime offers](architecture/installer-architecture.md#21-incremental-releases) and installer-managed sharing across installations are deferred.
3. On a reset cluster, install through the live CLI. Before commit, use a separate regular-user identity to deploy the same model and send the same request. Check the prediction and running image digests against the reference. After the CLI exits and elevated access ends, repeat the prediction as a regular user. Record readiness and both probe results separately.

Record the certificate path in the reference deployment and compare it with the CLI plan. For a fresh configuration following [ADR 0010](adr/0010-standardize-certificate-management.md#proposed-decision), identify who operates cert-manager, which issuers renew certificates, where cainjector populates API trust and which applications consume trust-manager bundles. For each provider, record whether the installer provisions it or reuses it under its existing owner. Name the owner of consumer reload and verify renewal and trust refresh after the CLI exits.

The [KServe snapshot](inventory/operators/kserve-module-operator.md) documents OpenShift service-CA wiring. If the POC uses that path, report the limitation and leave ADR 0010 qualification open. Record [production support](adr/0010-standardize-certificate-management.md#require-qualified-production-support) separately from the POC result.

This proves one fresh install. The full pilot below also covers other products, upgrades, migration and GitOps. Track [additional Phase 1 qualification](#separate-phase-1-qualification) separately.

## Scope and terminology

In this document, **xKS** means the portable Kubernetes target: a bundle contract built from upstream Kubernetes APIs and qualified integrations rather than OpenShift-only APIs. It is not the name of one distribution and it does not mean that every Kubernetes version is automatically supported. Each product release still names each supported distribution and its qualified versions or bounded ranges. The pilot must include at least one non-OpenShift Kubernetes lane so xKS cannot pass by exercising OpenShift alone.

Model serving and Inference serving are intentionally distinct:

- **Model serving** is an OpenShift AI feature bundle. It may use OpenShift integrations and has a migration path from the current OLM-managed OpenShift AI installation.
- **Inference serving** is an RHAI Inference feature bundle. It proves a portable serving outcome on qualified Kubernetes distributions. It may reuse component releases also used by Model serving, but it has its own product qualification, defaults, integration contract, and support boundary.

The full pilot covers the three pairs below and their customer outcomes. Multiple endpoints and sandboxes are workloads served by a selected feature. The [optional experiments](#when-to-extend-the-release-model) have separate entry and acceptance criteria.

## Selected pilot bundles

| Product | Feature bundle | Customer outcome | Initial implementation contributors | Required proof |
| --- | --- | --- | --- | --- |
| Red Hat OpenShift AI | Model serving | Deploy and invoke a predictive model on OpenShift | KServe, a CPU runtime, product-side gateway and certificate integration | Fresh install, current-installation migration, prediction continuity, OpenShift integration, and an incremental product z-stream |
| RHAI Inference | Inference serving | Deploy and invoke a portable inference workload on xKS | Qualified inference controller and runtimes, portable Service or Gateway API integration | Fresh install and upgrade on a non-OpenShift Kubernetes lane, no OpenShift-only resources, and the same customer result through direct and GitOps execution |
| RHAI Agentic | Agent sandboxing | Run an allowed agent workload while blocking a disallowed action | Agent Sandbox API and domain controller, OpenShell or another qualified client, policy integration | Fresh install and upgrade on xKS, allowed-workload success, controlled denial, and narrowly scoped runtime RBAC |

The contributor column is a starting hypothesis. Resolve the executable graph from product pins, applicable defaults and the [signed scope rules](architecture/variant-promotion.md). Changing a pin requires a new product release.

<a id="run-the-connected-pilot"></a>

## Pilot milestones

<a id="rehearse-the-workflow-with-the-mock"></a>

### 1. Publish reproducible inputs

Develop the shared installer core, CLI and TUI, project-maintained charts, feature-bundle definitions, product definitions, payload assembly inputs and qualification records in [this POC monorepo](adr/0002-poc-monorepo.md). Follow the [forge practices](forge-practices-for-helm-transition.md) and publish every executable artifact by OCI manifest digest. Use provisional schemas for the first install. Stabilize the fields after the upgrade, recovery and platform rehearsals establish which facts the installer needs.

Publish a versioned runbook for each lane. Include the following details.

- Installer build and digest
- Product, payload and qualification attachment digests, minimum CLI version and selected scope
- Exact component releases and executable artifact digests
- Kubernetes distribution and version, architecture, deployer, cluster identity and prerequisite owners
- Plan, approval, apply, status, recovery and support-bundle commands
- Workload fixtures, observation windows, expected results and redaction rules

#### Prepare the CLI fixtures

The [two-bundle mock](../cmd/rhai/README.md#install-and-upgrade) rehearses one OpenShift AI installation and simulates OLM Subscription creation. Before using mock output in the runbook, update the fixtures for the three selected pairs and the provider ownership checks below. Only live runs count toward acceptance.

<a id="test-direct-helm-installation-first"></a>

### 2. Pass connected direct installation

Start each lane from a resettable connected cluster. Plan and install one product and its selected bundle without a privileged RHAI assembly controller. Verify the resolved component graph, dependency choices, lifecycle owners, mutation scopes, canonical plan digest and deployer identities. Run the [customer probe](#3-prove-the-customer-outcomes) and verify the running image digests before commit. Inspect the committed installation record and its evidence.

Verify discovery, conformance, product-side wiring and ownership retention for customer-owned providers. Reject incompatible, unauthorized or ambiguous state before writes. For OLM, reuse a compatible provider under its current owner. If absent, show the required package, channel, namespace, APIs and administrator action. Preserve the selection and retry discovery after installation. Even with `allow-install`, neither case may plan a Subscription write. Offer installation only for a qualified installer-managed Helm provider with explicit consent.

#### Check dependency selection within one product

Use two features that share a dependency. Publish a newer component release without changing the product binding. Check publication and planning against [ADR 0003](adr/0003-helm-orchestration-and-journal.md#proposed-decision).

| Case | Expected result |
| --- | --- |
| Fresh install | Use the exact product binding once for both features. |
| Unchanged dependency during upgrade | Preserve the deployment and its revision when the target pin and settings still match. |
| Disable one of two consumers | In direct and GitOps runs, confirm the same installation ID, updated selection and unchanged provider in status. Upgrade the product and verify the remaining feature works and the disabled one stays off. |
| One feature requires the newer release | Reject the conflicting pin during product qualification. Publishing a component cannot change the product pin. |
| Live provider differs from the qualified binding | Block planning before writes. Identify the conflicting consumers and the expected and observed versions. |
| Customer-owned dependency | Validate the existing provider for both consumers. Block an incompatible provider without changing it. |

### 3. Prove the customer outcomes

Before commit, run each probe as a regular user with no installer privileges. Repeat the probe after installer access ends to check that the customer can still use the feature. For GitOps, repeat it after the customer ends the runner’s elevated access and Argo CD continues reconciling.

- **Model serving:** apply the versioned namespaced model fixture, wait for its supported serving condition, send the pinned request through the qualified OpenShift endpoint path, and compare the prediction with the expected result.
- **Inference serving:** apply the portable model fixture through the product's public API, invoke it through the qualified xKS endpoint integration, and compare the response with the expected result. Reject a rendered Route, SCC, OLM, or other OpenShift-only resource in the non-OpenShift lane.
- **Agent sandboxing:** create a sandbox, run the pinned allowed workload, verify its expected result, then attempt the controlled disallowed endpoint or action and capture the policy denial without recording credentials.

Keep readiness and workload verification separate. In one negative run, leave the controller ready but deny admission to the predictor pod. In another, inject a running digest mismatch. Both must leave the installation uncommitted and report a recovery action. Correct the fault and require fresh evidence before commit.

#### Check installation isolation

Start two products with the same installation ID in different management namespaces. Only one may reserve the [cluster-wide ID](architecture/installer-architecture.md#116-installation-record-and-migration-journal). With distinct IDs, verify each product can use compatible customer-owned infrastructure. Reject adoption of another installation's managed provider, even at the same digest. Confirm the rejected plan makes no writes. After removing one product, verify the external owner, the surviving installation and its workload are unchanged.

<a id="follow-on-lifecycle-checks"></a>

### 4. Exercise incremental product releases

Publish one new product z-stream per pilot product in which one component release changes and unchanged component releases and executable digests carry forward. For each lane:

1. Preview the exact direct and transitive change closure.
2. Apply the upgrade and repeat the customer probe through the observation window.
3. Verify unchanged deployer revisions, pod identities, data, endpoints, and managed fields remain unchanged where the contract requires it.
4. On a reset copy, perform the declared pre-commit rollback and prove the source release reconciles and the customer probe passes.
5. Report the complete product installation as supported only when the resulting graph is qualified by the target product release.

Component publication alone grants no installation rights. A changed product pin requires a product release.

Rehearse a security fix with two supported sources. Qualify one first. Show the [targeted fix](architecture/product-composition-and-release-metadata.md#what-must-a-maintenance-release-preserve) only for the covered source. Reject the other before writes and report the missing path, owner and next action. Reject general availability until the second source has a qualified path. Check the signed payload, artifact digests, allowed sources and recovery for both.

On separate fixtures, [withdraw an unsafe product version](cli/cli-walkthrough.md#check-a-withdrawn-release) before a fix exists. Block fresh installs and upgrades into it, including intermediate hops. Reject OLM conversion into it. Warn installed customers and name the advisory. Leave workloads running. Check that the plan shows the warning for a permitted settings change, disabling an optional feature and re-enabling it. Reject removal of a required feature. Verify uninstall.

Publish a fix for one scope and verify that uncovered customers see the blocker and next action. For an eligible source, interrupt the fix after a `forward_only` boundary. Prove that the runner continues the repair without reinstalling the source. An older pinned plan and an older mirror cannot see the newer withdrawal.

### 5. Exercise the OpenShift AI migration lane

Use the Model serving lane for the required current-installation migration. Start with a pinned, realistic OLM-managed OpenShift AI source and a running model. Before cutover, define and verify the DSC and DSCI field mappings tracked in [issue #19](https://github.com/red-hat-data-services/rhai-install/issues/19).

Follow [ADR 0005](adr/0005-same-minor-olm-helm-conversion.md). Reach the transition product version through OLM first. Record a baseline after that upgrade and before conversion. Qualify the exact observed source and customizations against a same-minor product and a release rule explicitly permitting that handoff. Negative tests must reject a different minor, an unqualified patch and any unmatched workload digest before writes.

Use reset copies for pre-commit rollback, successful conversion, a separately approved return and a later Helm upgrade. The [mock](../cmd/rhai/README.md#rehearse-olm-handoff-and-recovery) demonstrates the choices. The following evidence requires a live cluster.

- Compare installed component identities, executable digests, pod UIDs, restart counters and rollout history before and after both handoffs. Require no conversion-induced rollout, recreation or restart of running application workloads. Control-plane certificate and trust changes are permitted only as declared under [ADR 0010](adr/0010-standardize-certificate-management.md) and must match the qualified conversion plan.

- Preserve model resources, data, configuration, endpoint behavior and product-owned integration bindings.
- Preserve customer custom resources, CRDs, stored versions, conversion and admission behavior, and required webhooks until their qualified lifecycle stages allow a change.
- Reversibly suspend source reconciliation before ownership transfer.
- Start an independent prediction probe with retries disabled before the first cluster mutation or source Git change. Keep it running through rollback or through commit, cleanup and any return.
- Restore the pinned OLM source as manager and prove it reconciles a controlled change before reporting `rolled_back`.
- Keep rollback available until the installation-level commit decision. Retain pinned source artifacts, compatible APIs and configuration through the full return window, including any disconnected mirror.
- Show both return limits before approval. Verify that reads, no-ops and accepted workload writes preserve eligibility. Exercise expiry and a state-changing Helm operation separately. Require a warning before that operation and reject a previously saved return plan after either limit.
- Exercise return as a new run. Fence Helm before enabling OLM, verify single-writer reconciliation and read back writes made since conversion. Repeat the interruption tests in both directions, including GitOps resync and runner replacement.
- For a [qualified control-plane certificate change](adr/0010-standardize-certificate-management.md#adopt-gradually), repeat the return after ordinary certificate renewal while the window is open. Verify working source issuance and trust without replaying expired material. Check that application trust inputs and accepted writes survive. Reject a mixed-role controller restart or a change to a shared bundle that would alter a running application's trust before mutation.
- Meet the original maximum pause interval and exclude stale or simultaneous writers in every [interrupted handoff test](#recover-an-interrupted-handoff).
- Record source and target owners, restoration artifacts, plan digest, Leases, fencing epochs, journal checkpoints and the eligible next action.

#### Recover an interrupted handoff

Use the [per-writer recovery procedure](architecture/modular-operator-component-migration.md#17-rollback-and-commit-point) on reset copies. Follow the [takeover rules](architecture/installer-architecture.md#lease-loss-and-takeover) before a replacement runner writes. Pause a runner after its Lease check and let a request complete late. Show that expiry alone cannot admit a replacement and that recovery reconciles the late result. Test rollback from `prepared` and from a handoff with writers in different states.

| Interrupt the runner | Evidence required |
| --- | --- |
| Immediately before and after the source fence takes effect, including before the writer record shows `quiesced` | The replacement runner reconciles the pending fence and observed activity without restarting the pause timer. |
| During transfer of fields, owner references or finalizers | Both writers stay stopped until ownership and source-compatible data and APIs are restored. |
| During restoration, including after recording source activation but before re-enabling reconciliation | The target remains fenced. Recovery finishes once and repeated rollback makes no further changes. |

Correlate writer transitions, Lease epochs and timestamps with the independent probe. Show that ownership was restored before source writes resumed and that the maximum pause was respected without dual writers.

If the late-January 2027 checkpoint does not select a 3.7 migration bridge, this lane validates the eventual supported migration path rather than implying that 3.7 ships it.

<a id="expanded-qualification"></a>

### 6. Qualify GitOps, disconnected, and portability behavior

After connected direct installation passes, repeat the relevant lanes through the Phase 1 Argo CD contract and from a private mirror.

- Give each independently targetable deployment its own Application or ApplicationSet child, tracking scope, and prune boundary.
- For a GitOps-managed OLM source, show the reviewed change that suspends or removes its Subscription, OperatorGroup, and operator custom-resource declarations at the eligible handoff stage. Prove pruning cannot race the transfer and that pre-commit rollback restores both the declarations and source reconciliation; do not recover with direct writes against GitOps-owned resources.
- Follow the [GitOps rehearsal](cli/cli-walkthrough.md#gitops-ownership-test). Review the rendered plan and declarations together. Race two administrator or CI invocations of the same approved run. Require one matching sequence-zero journal. Initialize and prepare the CRDs before sync. Verify actual sync and that pruning preserves Leases, epochs and the journal. Missing history on retry must block progress.
- Save a direct plan before Argo CD takes ownership. Replay it afterward and show that it stops before workload or ownership writes.
- Inject drift, a wrong application revision and an interrupted step. Verify safe retry, rejection of stale plans and no changes to unrelated applications. Argo CD sync cannot execute administrative steps. Record the runner's required permissions and how the customer manages them.
- Mirror the payload and signature, selected product, qualification attachment, charts, images and required lifecycle, verification, support and recovery artifacts by digest. Install with upstream access blocked and no mirrored SBOMs or provenance statements.
- Test [payload verification](architecture/installer-architecture.md#119-payload-verification) with an unknown signing key, a modified chart, a missing recovery artifact and a CLI below the stated minimum. Each must block writes. Rehearse key replacement with a new CLI and an unchanged, verified payload signed under the new key.
- Run Inference serving and Agent sandboxing on at least one qualified non-OpenShift distribution. Add an OpenShift lane where useful, but do not use it as the only xKS evidence.
- Exercise the actual runtime service accounts under the declared Pod Security posture and, on OpenShift, the default restricted SCC. Any exception must be separately owned, least-privileged, and absent from lanes that do not require it.

### 7. Validate CLI, TUI and automation workflows

Use the same pinned inputs and unchanged cluster state for each preview. Compare the results against the [automation and recovery contract](cli/cli-automation-and-recovery.md). Use reset copies for the execution tests.

| Scenario | Passing result |
| --- | --- |
| CLI, TUI and CI preview | The same selection, defaults and provider choices produce the same executable plan digest. CLI JSON and guided review agree on blockers and next actions. |
| Independent approval | Unattended execution of a saved plan requires the reviewed digest from CI or Git. A mismatch blocks execution. Rendering for Git review needs no cluster access or prior approval. |
| Direct upgrade | The default run commits after verification. With `--pause`, the verified run waits for an explicit commit or rollback. Exercise both decisions on separate copies. |
| Plan export | Edit a selection, save the revised plan in the TUI, compare the CLI digest and verify that saving did not apply changes or render files. |
| Rollback across commit | Use `rhai rollback` before and after conversion commit on separate copies. A stale request must never authorize a reverse handoff. Require a new digest and verify both eligibility limits. |
| Recovery across interfaces | Interrupt a CLI run and resume it in the TUI. Repeat in reverse. Both interfaces report the same eligible actions and final result without repeating completed work. |
| Diagnosis | An administrator uses a redacted support bundle to identify the failed checkpoint and verify the recommended next action against live status. |

#### Check whether an administrator can choose the next action

Use the [independent administrator rehearsal](cli/cli-walkthrough.md#rehearse-with-an-administrator-outside-the-pod) to test the [proposed workflow](cli/cli-interface.md#execution-modes). Give the participant a cluster and a goal without naming a command, chart or controller. Ask them to preview a change, explain its effect and cancel it. Repeat with a missing customer-owned prerequisite and an interrupted run.

Record the first point where the participant needed help or predicted the wrong effect. Check whether they could identify the target and owner, distinguish writing files from changing the cluster, locate the rollback boundary and recover without re-entering valid choices. Compare the selected outcome with a regular user's workload result after an approved run.

## Qualification matrix

Record both the advertised bounds and the exact environments tested.

| Dimension | Required pilot coverage |
| --- | --- |
| Product and bundle | The three selected pairs in this proposal |
| Distribution | Supported OpenShift lane for Model serving; at least one qualified non-OpenShift Kubernetes lane for each xKS bundle |
| Kubernetes and deployer versions | Test a supported patch, both boundaries of each interval and an explicit exclusion. Verify a routine patch inside the interval works without republication. |
| Execution mode | Direct first, then the qualified Argo CD path |
| Connectivity | Connected first, then disconnected for every lane claimed to support it |
| Architecture and accelerator | Initial CPU architecture and accelerator profile, plus negative rejection of an unpromoted variant |
| Product profile | No named profiles in the initial pilot unless a later product release declares and tests them explicitly |
| Interfaces | CLI, TUI and unattended execution with independent approval, interruption and recovery |
| Lifecycle | Fresh install and z-stream upgrade for all three, plus OLM migration for OpenShift AI Model serving |
| Ownership | Shared dependencies within one installation, reuse of customer infrastructure, and rejection of managed sharing across installations |

## Evidence and acceptance

Every run retains the reviewed plan and digest, approval binding, release and artifact identities, provider ownership, deployer state, journal checkpoints, workload observations and a redacted support bundle. Use independent probes with thresholds fixed before the run. Record latency, errors, timeouts, incorrect results, and policy denials rather than reporting only a final pass label.

The pilot requires evidence for all seven milestones. Keep deferred experiments out of these results.

1. All three customer probes and running image checks pass before commit. The probes pass again after installer access ends.
2. The xKS bundles pass on a qualified non-OpenShift Kubernetes lane without rendering OpenShift-only APIs.
3. No RHAI meta-operator or retained installer-wide credential is required.
4. Direct and GitOps modes reach the same normalized qualified graph, executable digests, customer behavior, recovery outcome, and product support state while retaining their declared deployer-specific identities.
5. Each incremental release changes only the required deployments. The [dependency](#check-dependency-selection-within-one-product) and [isolation](#check-installation-isolation) checks pass in both modes. Unknown ownership and incompatible reuse cause zero workload writes.
6. The [Model serving migration](#5-exercise-the-openshift-ai-migration-lane) demonstrates commit, pre-commit rollback and a separately approved post-commit return with continuous independent workload evidence. Prove source reconciliation after both reverse handoffs and include the renewal case for qualified certificate changes.
7. An administrator outside the pilot team can repeat the published commands against the referenced build and obtain the same result.

## Separate Phase 1 qualification

### Independent variant promotion

For the [z-stream rehearsal](initiative-brief.md#delivery-and-evidence), publish a snapshot with one CPU platform while a second is pending. Install the first and verify the second is unavailable. Once the second qualifies using existing pins, publish an expanded attachment and snapshot. Install the second. Verify the product digest, first scope's rules and executable digests stayed fixed.

### Provider recovery after installer exit

In direct and GitOps runs, exercise a [customer-owned integration](adr/0004-product-scoped-installation.md#use-customer-owned-cli-assisted-integrations) used by Model serving. With `rhai` stopped, have the provider owner restart the provider or rotate its certificate according to the integration contract. Repeat the regular-user prediction through the same endpoint. Record the owner, trust and endpoint recovery, elapsed time against the declared limit and prediction result. Verify that provider ownership stayed unchanged.

## When to extend the release model

Keep both extensions outside the first POC and Phase 1 acceptance. Before starting either experiment, record the affected customer case, baseline, owner and required time to deliver a fix. Use the same workload, support window and recovery requirements for the comparison.

| Extension | Start an experiment only when | Propose adoption only when |
| --- | --- | --- |
| [Runtime offers](#independent-runtime-delivery) | A fixed-pin release misses the stated deadline for an otherwise compatible runtime. | Across two supported patch lines the offer beats the fixed-pin release to availability and meets the deadline on both. Total qualification and recovery effort in engineer-hours must not increase. Every supported source retains a tested path. |
| [Shared providers across products](#installer-managed-sharing-across-products) | Two real products need the same singleton and neither isolated deployments nor a customer-owned provider can satisfy them. | The provider patch meets the stated deadline for all consumers. Both deployment modes pass coexistence, recovery and interrupted commit tests with no one-sided change or lost workload. |

These are proposed thresholds. Record elapsed time, effort and failures even when an experiment stops. If evidence is missing or a threshold fails, keep fixed pins and block cross-installation ownership of a managed provider. Update the relevant ADR before enabling an extension.

### Independent runtime delivery

Only run this experiment if fixed pins miss a delivery target. Use the [worked update and retirement cases](architecture/product-composition-and-release-metadata.md#what-the-customer-sees). Add a runtime offer without changing the product or its defaults. Publication must cause no writes. Reject two single-accelerator scopes for a mixed installation. Update only the selected registration in a qualified mixed scope. Probe it and its peer through pre-commit rollback. Verify that the peer and controller retain digests, pod identities and Helm revisions or GitOps sync identities. Retire an offer and block a new selection using the updated payload. Check that the earlier pinned plan keeps its original rules and installed support is preserved. Verify a later product patch provides a path for installed retired versions.

Reach the same source by fresh install and by update. Both must be eligible for the same next patch. Test two allowed namespaces with different local configuration digests. Reject an out-of-bounds override, drift after approval, an unlisted upgrade and a scope that omits an enabled workbench. In the [staged patch](architecture/product-composition-and-release-metadata.md#can-one-accelerator-qualify-first), show the NVIDIA-only scope as selectable and the AMD and mixed scopes as pending.

Repeat the [runtime request from YAML](cli/cli-walkthrough.md#update-a-runtime-at-the-same-product-version) without a terminal. Compare its plan with the guided selection. Exercise [offline recovery](cli/cli-walkthrough.md#prepare-a-disconnected-runtime-update) from two different installed versions to the same target. Reject an ambiguous source during export and a mismatched source at preflight.

### Installer-managed sharing across products

#### Establish shared-provider feasibility

Compare the dependency declarations for two actual products on the same supported distribution. Record the shared cluster-scoped provider, its independent owner, each product's required digest, compatibility checks and workload probe. If the requirements differ, the provider has no safe patch path or no real pair exists, keep sharing disabled. Never introduce an artificial dependency to justify the experiment.

#### Prove shared-provider reuse on one cluster

In an isolated fixture, run both direct Helm and Argo CD cases with distinct installation IDs.

1. Install the first product and provision the provider under an independent lifecycle identity. Record the provider ID, owner, deployer identity, revision and digests. Start the first customer probe.
2. Preview the second product with an incompatible provider requirement. Verify rejection before any writes. Then install the compatible release. Trace each product's namespaced deployments to the same cluster-scoped provider in the resolved graph. Verify a single deployment, one owner and two recorded consumers. Run both customer probes.
3. Check that unfiltered status lists both products. For each ID compare the product, installation and namespace selected by status, diagnosis, upgrade preview, support collection and removal preview. Verify the support archive excludes unrelated workloads.
4. Upgrade one product on a reset copy. Leave the provider pinned. Confirm both workloads keep working. Interrupt after commit. On a clean runner, verify provider status reflects each committed product, scope and release without changing the consumer list.
5. On a separate copy, preview removal of the product that originally provisioned the provider. Check that the plan accounts for recorded and discovered consumers and retains the provider. Apply the reviewed plan. Verify that the provider keeps its identity, owner, revision and digests, the surviving consumer remains recorded, and its probe passes throughout removal. A separate attempt to remove the still-used provider must fail before writes.
6. Repeat removal with a failure after writing the installation tombstone but before removing its ID from the provider record. Status must expose the mismatch without writing. Verify that provider deletion stays blocked. Resume the run through the owning deployer and repeat the recovery action. Verify that only the surviving ID remains, its recorded release is unchanged and the second recovery performs no writes.

#### Check a shared-provider security fix

Use this fixture and a provider-only advisory. Keep the provider's owner and deployer unchanged. Repeat the rehearsal with direct Helm and Argo CD.

1. Withhold one consumer's z-stream, then try two individually qualified releases without a [jointly tested patch](architecture/variant-promotion.md#shared-provider-patches). Block both attempts, any one-sided upgrade, an unknown consumer and an ownership change before writes. Independently qualified scopes may still advance.
2. Publish both z-streams and their common provider change in one signed release. Mirror all source, target and recovery inputs. Review one plan listing both installations. Apply the provider once, verify both probes and confirm unrelated deployment revisions stay fixed.
3. On a reset copy, pause at `verified` and start rollback. Interrupt it after restoring the old provider. Check that [status](cli/cli-interface.md#rhai-status) shows `rolling_back`, both source releases as last committed and the remaining probes. Verify that commit is blocked. Resume recovery through the recorded deployer. Report `rolled_back` only after verifying both source states and their workloads.
4. On reset copies, interrupt just after the single commit and midway through record finalization. Status must show both target releases at the same commit epoch. Rollback stays closed. Resume on a clean runner and verify the same commit epoch in every record.

## Explicitly deferred

- Standalone OpenShell Helm adoption. The [mock walkthrough](cli/cli-walkthrough.md#preview-standalone-openshell-adoption) remains available for rehearsal. A future live test must preserve existing sandbox data and provider ownership, verify existing and new workloads after adoption, and restore standalone Helm management on rollback.
- Production product names, entitlements, pipelines, advisory flow, and support publication.
- Additional accelerator-specific serving and sandboxing lanes beyond the [separate Phase 1 rehearsals](#separate-phase-1-qualification).
- Any product or bundle combination not listed in the signed pilot product release metadata.
