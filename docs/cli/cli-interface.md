---
title: OpenShift AI CLI Interface
status: draft
date: 2026-12-09
role: proposed user-visible interface contract
---

# OpenShift AI CLI interface

This draft defines `rhai` command syntax, inputs, and output guarantees. The CLI and TUI use the same [installer core](../architecture/installer-architecture.md). Release policy and the resolver model follow the accepted [product composition and release metadata](../architecture/product-composition-and-release-metadata.md) design ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)); the feature bundle and selection layer is defined by the [feature bundle and product composition design](../architecture/feature-bundles-and-product-composition.md).

<a id="how-to-review-this-document"></a>

## How to use this document

This is the proposed interface. To run the prototype, use the [mock walkthrough](../../cmd/rhai/README.md) and [generated command reference](../../cmd/rhai/reference.md). The [pilot walkthrough](cli-walkthrough.md#quickstart) illustrates future workflows.

Product discovery, unambiguous targets and authorization for privileged GitOps stages are required capabilities. The pilot should test whether users need separate `rhai product list` and `rhai stage authorize` commands or can meet those needs through existing discovery and customer approval workflows.

## Execution modes

Start with `rhai` for [guided discovery](cli-tui.md#start-at-home) or `rhai status --context NAME` to inspect a known cluster. Both should show what is installed, who manages it and what the user can do next.

| Discovered state | Suggested next action | What needs a decision |
| --- | --- | --- |
| Discovery incomplete | [Diagnose](#rhai-doctor) and retry discovery | Resolve missing access or ambiguous ownership before offering changes. |
| No matching installation after successful discovery | [Install](#rhai-install) | Choose the product if needed, then a qualified release and the desired features. |
| Existing installation | [Configure or upgrade](#rhai-upgrade) | Keep existing selections. Offer a newer version only when a qualified path exists. |
| Existing OLM installation | [Preview the handoff](#rhai-convert) | Review the eligible target, ownership transfer, preserved data and rollback boundary. |
| Interrupted or paused run | [Review recovery](#rhai-resume-rhai-commit-and-rhai-rollback) | Inspect the recorded run and fresh evidence. Offer only eligible actions before starting new work. |

When several products, installations or named instances match, select the target before recommending a change. Show its identity throughout the workflow. Scripts keep their requested operation and receive a blocker if it cannot run. A guided user can explicitly switch tasks.

For the first review, use `--dry-run`. Use `--output FILE` to preview and save a plan for either deployer. Saving a plan grants no approval. The review should distinguish **applying a direct change** from **writing GitOps stages to a local directory**. Show the destination and the point at which rollback closes before confirmation.

See the [execution and approval rules](cli-automation-and-recovery.md#choose-how-to-run-an-operation) for unattended execution, separate approval, GitOps rendering, and pausing before commit.

## Command overview

Use the [command reference](#command-reference) for syntax, [shared rules](#shared-rules) for inputs and output, and the [glossary](../glossary.md) for terminology.

**Lifecycle and recovery**

| Example command | Task | What happens |
| --- | --- | --- |
| `rhai status` | [Inspect the cluster](#rhai-status) | Shows installations, who manages them, workload verification, and the next available action. Read-only. |
| `rhai doctor` | [Diagnose a fault](#rhai-doctor) | Runs read-only checks and identifies the affected resource and next recovery step when known. |
| `rhai product list --format json` | [List products and qualified releases](#rhai-product-list) | Enumerates stable product IDs and available qualified product releases without contacting a cluster. |
| `rhai bundles --release 3.7.0` | [List feature bundles](#rhai-bundles) | Lists the product release's feature bundles, with the selected profile's policy when applicable, without contacting a cluster. |
| `rhai` | [Open the terminal UI](cli-tui.md) | Opens the cluster picker when stdin and stdout are terminals. If either is redirected, prints root help to stdout and exits zero. |
| `rhai install --installation rhoai-default` | [Install a product](#rhai-install) | Select a product, stable installation identity, cluster, and feature bundles. Review dependencies and confirm before installation. |
| `rhai upgrade --release 3.7.1` | [Upgrade an installation](#rhai-upgrade) | Reviews a managed patch upgrade and commits after verification. |
| `rhai convert --context demo-olm --release 3.7.0` | [Convert management](#rhai-convert) | Reviews the qualified OLM source and retained workloads. |
| `rhai rollback --context demo-olm --run mig-demo-01 --output restore.json` | [Roll back to OLM](#rhai-resume-rhai-commit-and-rhai-rollback) | Saves a new plan for approval while the committed conversion is eligible. |
| `rhai remove --installation rhoai-default` | [Remove managed state](#rhai-remove) | Plans complete-product, named-instance, or unused-provider removal with retained data and shared resources disclosed before confirmation. |
| `rhai resume --context demo-olm --run mig-demo-01` | [Resume](#rhai-resume-rhai-commit-and-rhai-rollback) | Continues from the recorded checkpoint or refreshes verification evidence. |
| `rhai commit --context demo-direct --run upg-demo-01` | [Commit](#rhai-resume-rhai-commit-and-rhai-rollback) | Rechecks the verified target and commits the run. |
| `rhai rollback --context demo-olm --run mig-demo-01` | [Roll back](#rhai-resume-rhai-commit-and-rhai-rollback) | Restores and verifies the source while the rollback window is open. |

Copy the context and run ID printed by `rhai status`. The recovery commands work for upgrades and migrations.

**Plans, offline work, and diagnostics**

| Example command | Task | What happens |
| --- | --- | --- |
| `rhai install --output install.json` | [Save a plan for review](cli-automation-and-recovery.md#choose-how-to-run-an-operation) | Collects the installation choices and saves the resolved plan after preflight passes. |
| `cat install.json` | [Inspect raw JSON](#rhai-apply) | Displays the recorded plan and changes locally. |
| `rhai apply install.json --approved-digest sha256:...` | [Apply it](#rhai-apply) | Verifies approval of the exact plan digest, rechecks the cluster, and executes the direct plan. |
| `rhai apply gitops-plan.json --approved-digest sha256:... --render-to ./gitops/` | [Generate for Argo CD](#rhai-apply) | Verifies approval and writes staged, pinned GitOps configuration. |
| `rhai stage authorize ./gitops/stages/prepare.yaml --context demo-gitops --approved-digest sha256:...` | [Authorize a GitOps stage](#rhai-stage-authorize) | Verifies one inert request against live state, creates one-use ephemeral RBAC and its Job, then cleans them up. |
| `rhai images --help` | [Find mirror inventory options](#rhai-images) | Shows the inputs for generating a pinned mirror inventory. Add `--from-olm source.yaml` to include rollback artifacts for migration. |
| `rhai support collect --installation rhoai-default --output run.tar.gz` | [Collect diagnostics](#rhai-support) | Writes a product-scoped redacted archive. Use `--dry-run` to inspect its proposed contents first. |
| `rhai support analyze run.tar.gz` | [Analyze a bundle](#rhai-support) | Reads the saved diagnostic evidence locally. |
| `rhai version` | [Check the CLI build](#rhai-version) | Reports the CLI build and supported artifact versions. |
| `rhai completion zsh` | [Enable shell completion](#rhai-completion) | Prints a completion script for the selected shell. |
| `rhai status --context demo-olm --format json` | [Read status in CI](#output-and-exit-status) | Writes one versioned JSON result. Exit zero means discovery succeeded, even when the reported run failed. |

Commands appear in Bash blocks; the following text blocks show example output.

## Command reference

### rhai product list

List products and qualified product releases available from a connected or local release source. This read-only command requires no kubeconfig or cluster connection and is the machine-readable discovery step before planning. This command is proposed interface: the current [mock](../../cmd/rhai/README.md#prototype-scope) does not register it.

**Usage** `rhai product list [--product ID] [--channel CHANNEL] [--source REF] [--format text|json]`

Without `--product`, return stable product IDs, display names, channels, and the newest discoverable qualified product release for each product. With `--product`, list every discoverable product version and its qualified platform and accelerator scopes; an unqualified candidate is reported as unavailable, never as installable. `--channel` filters mutable discovery labels but every result includes immutable product, payload, and qualification digests. `--source` accepts the configured catalog or a pinned local snapshot for disconnected use.

JSON includes `products` entries with `id`, `displayName`, and `releases`; each release contains `productVersion`, `channel`, its qualified platform and accelerator scopes with availability, and the immutable product, payload, and qualification digests. Unknown product IDs report `TARGET_NOT_FOUND`. Missing or unverifiable catalog data fails rather than returning a partial installable result. The exact field names of this projection remain an open schema decision ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)); earlier drafts of this interface prescribed `parentDigest`, `variantDigest`, and `promotionDigest` fields from the superseded [ADR 0006](../adr/0006-independent-variant-promotion.md) model, and they are not implemented by the prototype.

### rhai bundles

List the feature bundles declared by a product release. When the release offers named profiles, use the selected profile's selection policy. This read-only command requires no kubeconfig or cluster connection.

**Usage** `rhai bundles [--filter TEXT] [--product ID] [--profile ID] [--release REF] [--format text|json]`

```bash
rhai bundles --product openshift-ai --release 3.7.0
```

The [local mock](../../cmd/rhai/README.md) defaults to `3.7.1`. Both `3.7.0` and `3.7.1` include 18 feature bundles. This excerpt shows four of them.

```text
Product          OpenShift AI · 3.7.0
Bundle                Selection   Instantiation
model-serving         default     single
optimized-inference   optional    single
agent-ops             optional    single
agent-sandboxing      optional    single
```

Use the verified product release from the connected default source or the version or local release bundle selected by `--release`. List installer-managed feature bundles at Technology Preview or later with their effective `required`, `default`, or `optional` policy. Use the product composition when it declares no named profiles. Select a designated default profile when available. For ambiguous products or profiles, report the choices and require `--product` or `--profile` without prompting. A local bundle with verified release metadata works without network access. Report unavailable or incomplete metadata, including unknown support levels, as an error.

Planning checks platform and accelerator scope, dependency provider, entitlement, and cluster compatibility. Use `rhai status` to inspect the committed installation. JSON includes `product`, `productVersion`, `productProfile` when selected, and `featureBundles` entries with stable `id`, `selection`, `instantiation`, and `supportLevel` fields. `instantiation` is `single` or `named`; a named bundle may be selected more than once only when the product release qualifies that policy.

### rhai status

`status` is read-only and never prompts. Use it to discover installations, inspect a run, or read downloaded release evidence.

**Usage**

```text
rhai status [--context NAME] [--product ID] [--installation ID] [--bundle-instance BUNDLE/INSTANCE] [--provider ID] [--run ID] [--format text|json]
rhai status --evidence FILE [--format text|json]
```

| What to inspect | Example | Result |
| --- | --- | --- |
| Current cluster | `rhai status` | Installations, owners, readiness, workload verification, and available actions. |
| One installation | `rhai status --context demo-direct --installation rhoai-default` | Status and available actions for that installation. |
| One named bundle instance | `rhai status --context demo-direct --installation rhoai-default --bundle-instance experiment-tracking/research` | Instance identity, resolved namespace and units, release, health, peers, and available actions. |
| One shared provider | `rhai status --context demo-direct --provider provider-id` | Provider authority, deployer, exact artifacts, consumers, support, lock, health, and available actions. |
| One upgrade or migration | `rhai status --context demo-direct --run upg-demo-01` | Source, target, committed release, recovery class and boundary, checkpoint, and eligible recovery commands. |
| Downloaded CI evidence | `rhai status --evidence zstream-evidence.json` | Component and architecture results from the file. Works offline. |

**For automation.** Exit `0` means the read succeeded, including when a run failed, several installations matched, or nothing is installed. Inspect the reported state and next action before proceeding. An incomplete discovery, unknown run, or unmatched installation selector exits `1`. Combining `--evidence` with cluster selectors exits `2`.

**Next actions.** Status is a snapshot. Live monitoring is deferred until there is a runner whose progress can be followed. Inspect `nextCommands` for commands scoped to the selected cluster and run. Treat action IDs as intent. Only execute a recovery command after reviewing the checkpoint and effect.

```bash
rhai status --context demo-direct
```

```text
Context          demo-direct

Last committed installation
  Red Hat OpenShift AI 3.7.0
  Management       Helm (rhai)

Helm releases    rhoai-kserve · redhat-ods-applications · revision 1
Channel          stable
Components       KServe 1.4.2 · platform core 0.1.0
Feature bundles  Model serving · ready
Support          supported · all observed component digests qualified for 3.7.0
Platform         ready
Workload         unverified
Next             rhai upgrade --context demo-direct
```

This excerpt shows the recovery fields after a partial chart apply. Copy the command for the run you inspected. [Recovery walkthrough](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit)

```bash
rhai status --context demo-olm-rollback --run mig-demo-03
```

```text
Run              mig-demo-03 · failed
Checkpoint       adopted
Fault            TARGET_APPLY_FAILED · target chart apply failed
Resource         Deployment/kserve-controller-manager · redhat-ods-applications
Next             rhai rollback --context demo-olm-rollback --run mig-demo-03
```

This illustrative run has committed its first hop, but background work must finish before the next one:

```bash
rhai status --context demo-direct --run upg-demo-01
```

```text
Run              upg-demo-01 · committed
Path             3.6.0 → 3.7.0 → 3.8.0 · hop 1 committed
Background       data migration running
Next upgrade     STAGE_BLOCKED · data migration must complete
Next             rhai status --context demo-direct --run upg-demo-01
```

**Cluster and installation fields**

- Cluster discovery defaults to the current kubeconfig context. Filter by product with `--product` or select an installation with `--installation`. If the installation is unknown or the product and installation do not match, report the lookup failure instead of suggesting a fresh install. A run outside either filter fails lookup.
- Show the committed product release, platform and accelerator scope, product-release digest, payload-snapshot digest, qualification-attachment digest, applicable decision digest, channel, support verdict, install-time trust-policy identity and verdict, and separately derived current trust-policy identity and verdict when known. For each managed unit, show its deployer identity separately from the product release: native Helm release name, namespace, and revision in direct mode, or independently reconcilable application identity, tracking/prune scope, source revision, and observed sync identity in GitOps mode. Live deployer and workload state is read from the cluster; run history and checkpoints come from the journal, which does not cache current status ([ADR 0003](../adr/0003-helm-orchestration-and-journal.md)).
- Show the named profile when used and the effective feature bundles with readiness and selection reasons when known. Details show resolved components and dependency providers, their ownership, and health. Mark unavailable evidence as unverified and report workload verification separately.
- For one installation, show the product name, version, and management method in the summary. Include the installation ID in `--verbose` output, TUI details, and JSON.
- For multiple installations, list each ID with its product, namespace, version, and owner. Suggested installation commands include the context and installation ID.

**Run and fault fields**

- Include the last recorded activity, checkpoint, plan digest, and approval mode. Select an active or completed run with `--run`. Select one matching active run automatically; when several match, list their IDs and installations.
- For an upgrade or migration run, show the source, target, last committed release, resolved platform and accelerator scopes, component versions and digests, qualification status, recovery class and boundary, plan digest, checkpoint, and eligible actions. While a run is active, show its required lock scopes and the holder and expiry of any acquired Lease.
- For a transition path, show the requested final target, current hop, remaining hops, and whether the next upgrade is eligible. Show each migration stage's type and state, any known Job reference, blocking reason, and next action. When a revisioned rollout is used, show the component revisions and their routing or workload assignment when known.
- The source stays the last committed release through verification and rollback. At commit, report the target as committed even if source cleanup is pending.
- For a failed or blocked run, show the recorded reason, a plain-language description, the affected resource's kind, namespace, and name when known, the last checkpoint, and the eligible next action. Print the exact recovery command with context and run ID when eligibility is known.
- When more diagnosis is needed or recovery eligibility is unverified, say so and suggest `rhai doctor` with the context and run ID. For a GitOps-owned run, identify every affected independently reconcilable application and the Git action needed. Status reports available evidence without running additional diagnostic checks. A recovery command rechecks eligibility before making changes.

**JSON fields**

For each installation, include `selectedFeatureBundles`, `featureBundleInstances`, `managedUnits`, `resolvedComponents`, and `resolvedDependencies`. Named-instance entries include the stable installation ID, bundle ID, and instance name plus resolved namespace and unit identities; output includes the copyable selector. Bundle entries identify the effective bundle, selection reasons, and readiness. Component entries identify the exact component release and artifact digests. Dependency entries identify the requirement, selected provider, `managementMode`, and lifecycle owner.

Every selected-provider result is discriminated by `managementMode`. An `installer-managed` result includes its stable ID; immutable component-release identity from which engineering, publishing, signing, and advisory authority are verified; cluster lifecycle manager; native Helm or independently reconcilable GitOps deployer identity; exact executable digests; recorded and discovered consumers; each consumer's product, payload, and qualification identity; active lock and run; deletion policy; derived per-consumer support eligibility; and eligible action. A `customer-owned` result includes its stable discovered reference, external owner, provider kind and observed version, contract version, discovery and conformance evidence, consumers, health, and eligible administrator action. For an OLM-backed provider this evidence includes its Subscription, CSV, package, channel, catalog, namespace, install mode, target namespaces, and provided APIs. Installer component release, deployer, Lease, run, deletion policy, and RHAI support-authority fields are omitted as inapplicable; `rhai` does not adopt or upgrade it.

Installation and installer-managed provider results include `trustPolicyDigest`, `trustPolicyVersion`, and `installTimeTrustVerdict`, plus a separately derived `currentTrustPolicyDigest`, `currentTrustPolicyVersion`, and `currentTrustVerdict`. Include `productProfile` when a named profile is committed. Omit it for a release with no named profiles. For a legacy OLM source with unknown composition, report the source selection as unverified and present any proposed target selection only in the handoff preview.

For a selected run, include `planDigest` and `approvalMode`. For an upgrade or migration run, also include:

- **Release identities:** `sourceRelease`, `targetRelease`, `committedRelease`, and the source, target, and committed product, payload, and qualification identities. Use `null` for unavailable or inapplicable identities, such as payload or qualification identities for a legacy OLM source. The exact JSON keys of this projection remain an open schema decision ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)); the `parentDigest`, `variantDigest`, and `promotionDigest` field names in earlier drafts of this interface belong to the superseded [ADR 0006](../adr/0006-independent-variant-promotion.md) model and are not implemented by the prototype, whose conversion evidence uses `targetParent`, `variantManifest`, and `promotionRecord` fixture fields.
- **Components:** `resolvedComponents`, including each component's qualification status and manager.
- **Recovery and plan:** `recoveryClass`, `rollbackBoundary`, `planDigest`, and the full `targetInventoryDigest` from the reviewed plan. CI can use the digests to match the run to the reviewed proposal and target inventory.
- **Transition progress:** When applicable, include `requestedTargetRelease`, the one-based `currentHop`, and a `transitionPath` array with `sourceRelease`, `targetRelease`, `recoveryClass`, and `rollbackBoundary` for each hop. Include `stages` with each stage's `type` (`blocking`, `cutover`, `background`, or `cleanup`), `state` (`pending`, `running`, `succeeded`, `failed`, or `unknown`), and `jobRef` (`namespace` and `name`) when available. Set `nextUpgradeEligible` to `true`, `false`, or `null` when eligibility is unknown, and include the reason code in `nextUpgradeBlocker` when known.

For a fault, use `reason` and `message`. Include `affectedResource` with `kind`, `name`, and `namespace` when known. Omit `namespace` for cluster-scoped resources and `affectedResource` when the resource is unknown. Use `nextAction` and `nextCommand` for the available action. When eligibility cannot be determined, set `nextAction` to `diagnose` and point `nextCommand` to `rhai doctor`.

| Discovered state | Next action |
| --- | --- |
| Product absent | Suggest `rhai install` after discovery confirms absence. |
| Discovery incomplete | Report what prevented discovery and how to retry. |
| Target managed | Suggest qualified upgrades in the installed channel, identify applicable security-advisory z-streams, optionally offer installer-managed Technology Preview releases, or identify the owning GitOps application. |
| Hybrid bridge, only if separately qualified | Report each component manager, keep the RHOAI operator for its assigned components, state that cluster OLM and unrelated operators are retained, and suggest the next qualified product transition. |
| Install incomplete | Identify unfinished work and give the retry or replan command. |
| Upgrade prepared, applied, interrupted, or verified | Show its recovery class and the eligible resume, commit, rollback, restore, or forward-recovery action. |
| OLM managed | Report the prerequisite OLM upgrade, offer a qualified conversion or explain the blocker. |
| Migration in progress, interrupted, or verified | Show the checkpoint and the actions available in the [migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints). |

**Local evidence.** `rhai status --evidence FILE` reports component digests, rebuild and test results, and publication by architecture. A valid file exits `0` even if it records a failed or pending check. An unreadable or invalid file exits `1`. Cluster selectors are `--context`, `--product`, `--installation`, and `--run`.

```bash
rhai status --evidence zstream-evidence.json
```

```text
Publication      amd64 published · arm64 pending
```

### rhai doctor

**Usage** `rhai doctor [--context NAME] [--installation ID] [--bundle-instance BUNDLE/INSTANCE] [--provider ID] [--run ID]`. Run read-only diagnostic checks on a cluster, installation, named bundle instance, shared provider, or run. A bundle-instance selector requires its installation. If an instance name is omitted or ambiguous, list exact selectors, report `TARGET_AMBIGUOUS`, and exit `1` without checks that imply a target. A provider selector remains valid after the originating product is removed and cannot be combined with installation or run selectors. If both installation and run selectors are supplied, the run must belong to that installation. An unknown selector reports `TARGET_NOT_FOUND`; selectors from different scopes report `TARGET_MISMATCH`. Both exit `1`.

```bash
rhai doctor --context demo-olm-rollback --run mig-demo-03
```

```text
Target           demo-olm-rollback · mig-demo-03
Fault            TARGET_APPLY_FAILED · target chart apply failed
Checkpoint       adopted
Recovery         source management can be restored
Next             rhai rollback --context demo-olm-rollback --run mig-demo-03
```

`doctor` reports the evidence it found, marks permission-limited checks as unverified, and prints the next recovery command when it can determine one. A blocker names the affected resource, issue, and next action. Where known, identify the affected feature bundles and shared provider. See the [diagnosis example](cli-walkthrough.md#diagnose-a-fault-with-rhai-doctor).

A detected fault exits `1`. See [exit codes](#output-and-exit-status) and [support bundle collection](#rhai-support).

<a id="install-a-product"></a>

### rhai install

Install a product on a selected cluster. In a terminal, cluster changes begin after you confirm the reviewed direct install. A dry run exits before installation.

**Usage**

```text
rhai install [--context NAME] [--product ID] [--installation ID] [--profile ID] [--release REF]
  [--enable BUNDLE]... [--config FILE] [--save-config FILE]
  [--deployer direct|argocd] [--registry HOST]
  [--yes | --dry-run [--output FILE] | --output FILE]
```

See the [fresh install walkthrough](cli-walkthrough.md#fresh-direct-install) and [shared options](#options-and-input-resolution). Use the [serving-only selection file](cli-walkthrough.md#preview-or-save-a-plan) for the examples below. An explicit selection replaces the defaults. The `--enable` flag adds to them.

```bash
rhai install --product openshift-ai --context demo-direct --release 3.7.0 --config ./serving.yaml --dry-run
```

For a release that qualifies multiple named instances, guided installation writes the same canonical `bundleInstances` input used by automation:

```yaml
product: openshift-ai
installationId: rhoai-default
featureBundles:
  - model-serving
bundleInstances:
  - bundle: experiment-tracking
    name: research
    namespace: research-mlflow
```

The tuple `experiment-tracking/research` becomes the stable public selector after installation. The namespace and resolved managed units are recorded details. `--enable` selects only single-instantiation bundles; named instances are created through `bundleInstances` so every instance has an explicit name and, when required, namespace.

```text
Target           OpenShift AI · demo-direct (api.demo-direct.invalid) · 3.7.0 · amd64/cpu
Installation     rhoai-default
Cluster ID       11111111-2222-4333-8444-555555555555
Feature bundles  model-serving
Changes          install core, KServe, and pinned cert-manager · reuse shared gateway
Blockers         none
Plan digest      sha256:2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b2f0b
Next             rhai install --product openshift-ai --context demo-direct --release 3.7.0 --config ./serving.yaml
```

**Guided install**

- Choose the kubeconfig context, stable installation identity, and feature bundles. Use the configured release catalog or the supplied release source; in disconnected mode, select the prepared source before choosing a product. If no product is supplied, select the only product automatically or choose among several. If the source is unavailable or identifies none, report the issue and stop. Suggest `<product>-default` as the installation ID when it is unused and allow the administrator to edit it; a collision requires another ID rather than silent renaming. If the release offers named profiles, select its designated default or ask for a choice. With no named profiles, use the product composition directly. For a named-instantiation bundle, collect an instance name and each contract-required namespace or configuration field, reject duplicates, and allow another instance only when the product release qualifies it. The illustrative 3.7 catalog preselects model serving and offers optimized inference as an option. The plan includes the foundation internally.
- Show each context's name and API server. Enter accepts the current context when available; otherwise require an explicit choice. If none are configured, explain how to configure kubeconfig and stop.
- Apply the chosen context to the invocation and saved plan. Show the context, API server, and canonical plan digest in the preview. Record confirmation of the digest before execution. Cancellation leaves the cluster untouched.

**Feature bundle validation**

- Use the product release's catalog and selection policy, any selected named profile, and the qualified payload entry to validate picker choices, `--enable`, and saved configurations. Expand each selected bundle directly into qualified component releases and dependencies. Compute the smallest qualified change closure and explain transitive inclusions. Report a bundle's component and dependency details in the plan.
- Validate `bundleInstances` against the bundle's instantiation policy. Each entry requires a stable bundle ID and instance name; require a namespace only when its managed-unit contract needs one. Reject named entries for single-instantiation bundles, duplicate instance selectors, ambiguous namespaces, and instance combinations absent from the immutable product release.
- The catalog contains installer-managed feature bundles at Technology Preview or later. Developer Preview feature bundles are excluded, even when similarly named.
- Revalidate the selection against the target. If a feature bundle is unavailable, identify it and the target release, profile when applicable, and qualified scope, block writes, and offer a revised selection or compatible release.

| Install option | Behavior |
| --- | --- |
| `--product ID` | Select a product explicitly. The proposed OpenShift AI identifier is `openshift-ai`. |
| `--installation ID` | Set a stable installation ID, unique across all products on the canonical cluster. Guided mode suggests `<product>-default` when available. |
| `--profile ID` | Select a named product composition when the release offers profiles. Reject the option for a release with no named profiles. Hardware profiles are a separate configuration input. |
| `--enable BUNDLE` | Add a single-instantiation bundle to the effective default selection. Repeat the flag for multiple feature bundles. A named-instantiation bundle requires `bundleInstances` in the configuration file. An explicit selection skips the feature bundle picker. |
| `--config FILE` | Read the product, `installationId`, `productProfile`, `featureBundles`, `bundleInstances`, `dependencyProvisioning`, named image overrides, and hardware profile inputs from YAML. Conflicting flags and file selections, unknown IDs, duplicate instance selectors, or override names block execution. |
| `--save-config FILE` | Export the product, stable `installationId`, any selected named profile, the chosen feature bundles and named bundle instances, and any explicit `dependencyProvisioning` choices for reuse. Include secret references and omit secret values. |
| `--deployer direct\|argocd` | Use direct installation by default or choose Argo CD to generate GitOps configuration. |

**Automation and results**

- Non-interactive planning, including JSON output, requires `--context NAME`, an unambiguous product, a stable installation ID, and a pinned release. Infer a single product and, for a release with profiles, its designated default. Require a selector or config for any remaining ambiguity. Report a missing or unreadable release source before planning.
- For a fresh install, use `--installation ID` or `installationId` when supplied. Otherwise use the deterministic default only if it is available across the cluster. On collision require a different ID. Never rename the installation silently or reuse an existing one. Show the resolved ID in the preview and record it in the plan.
- Omitted selections use the effective required and default bundles. An empty `featureBundles` list starts with required bundles and their dependencies. List every named instance explicitly in `bundleInstances` with its name and any required namespace.
- To run a direct install without prompting, supply the required inputs and `--yes`:

  ```bash
  rhai install --context demo-direct \
    --installation rhoai-default --release 3.7.0 --config ./serving.yaml --yes
  ```

- This example assumes the release source identifies only OpenShift AI. The preview still shows the selected product.
- A completed install reports installed and reused dependencies, platform readiness, and workload verification. If the workload is unverified, give the actual regular-user verification command when it is known and usable, or link to the feature bundle's verification instructions. Do not present a readiness check as proof that the workload works.

For a blocked preview, see [correct and retry](cli-automation-and-recovery.md#when-a-preview-is-blocked). For scripts, see [release and preview options](#options-and-input-resolution).

### rhai upgrade

Upgrade an existing installation or update its configuration. The CLI discovers the manager. For an OLM source, review the separate management conversion first. Guided execution requires confirmation. The preview below only writes the local plan. [Helm-to-Helm walkthrough](cli-walkthrough.md#helm-to-helm-upgrade) · [OLM handoff](#olm-handoff)

**Usage**

```text
rhai upgrade [--context NAME] [--installation ID] [--bundle-instance BUNDLE/INSTANCE] [--profile ID] [--release REF]
  [--enable BUNDLE]... [--disable BUNDLE]... [--channel CHANNEL] [--advisory ID]
  [--registry HOST] [--config FILE] [--deployer direct|argocd]
  [--pause] [--yes | --dry-run [--output FILE] | --output FILE]
```

[Release selection and shared options](#options-and-input-resolution)

```bash
rhai upgrade --context demo-direct --release 3.7.1 --output upgrade.json
```

```text
Target           demo-direct · 3.7.0 → 3.7.1
Product          OpenShift AI · api.demo-direct.invalid · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Feature bundles  model-serving · retained
Changes          update KServe · retain other selected components
Recovery         in_place · automatic commit after verification closes rollback window
Blockers         none · Technology Preview component refresh
Plan digest      sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Saved            upgrade.json
Next             rhai apply upgrade.json --context demo-direct
```

Add `--verbose` to the preview command to include the component and resource details. The suggested apply command confirms the reviewed digest interactively; CI supplies its independently approved digest instead.

| Invocation | Target selection and result |
| --- | --- |
| `rhai upgrade` | In a terminal, choose a supported target release for the installation. If none is available, show the installed version and explain why. |
| `rhai upgrade --config FILE` | Change settings or supply transition inputs, including dependency provisioning choices. A new `bundleInstances` entry creates a named instance only when the target product release qualifies it; an existing entry must match its recorded stable selector. Add a target release to upgrade and change settings together. |
| `rhai upgrade --enable BUNDLE` | Add an allowed feature bundle to the installed selection on the current release, or on the selected target release if one is supplied. |
| `rhai upgrade --disable BUNDLE` | Remove an installed bundle that the target policy permits disabling. Repeat the flag to remove multiple feature bundles; combine it with `--release` to remove them during an upgrade. |
| `rhai upgrade --release REF` | Preview the selected product release and confirm to execute. Keep installed feature bundles unless the administrator changes them. |
| `rhai upgrade --channel early-access` | Choose a qualified, installer-managed product release from that channel. This channel may contain Technology Preview components but never Developer Preview software. The target remains an immutable product release, not an arbitrary component build. |
| `rhai upgrade --advisory ID` | Resolve the newest qualified z-stream release for the current installation that remediates the named security advisory. Show the advisory and affected components before confirmation. |

**Selection and preview**

- By default, an `in_place` upgrade commits after verification passes. Use `--pause` to review the verified run and choose commit or rollback separately.
- Retain a recorded named profile when the target still offers it. A supplied profile must match the recorded choice unless the release declares a supported transition. When the target has no named profiles, validate against its product composition and require a supported transition if the recorded profile is being retired. For an OLM source, follow the [handoff](#olm-handoff). Resolve explicit removals against the installed selection, including bundles the target no longer offers. Validate the complete resulting graph against the target release and its qualification before writes.
- Show additions and removals, affected workloads, data, providers, and remaining consumers before confirmation. Block removal of a required feature bundle, a feature bundle required by another selected feature bundle, or any other unsafe or unsupported removal. Never remove customer data or a customer-managed provider merely because a feature bundle is disabled.
- Show `current → target` for product upgrades. Show one version and **Apply configuration** when only bundle selection changes. Discover whether the transition changes managers and show the source and target owners, affected resources, and recovery boundary before confirmation. A same-version ownership handoff is a change, not a no-op, and is allowed only when release metadata declares a qualified transition. Block unknown ownership, unsupported paths, and unresolved mappings before writes. `rhai apply` executes direct plans and generates stages for Argo CD plans.
- When several installations match, interactive use offers a choice; use `--installation ID` from status to select one. Non-interactive planning requires an explicit context and an unambiguous installation.
- When targeting an existing named bundle instance, use its stable `BUNDLE/INSTANCE` selector with `--installation`. Namespace and managed units are resolved from the installation record. An omitted or ambiguous instance blocks before planning writes with `TARGET_AMBIGUOUS`; an unknown exact selector reports `TARGET_NOT_FOUND`; selectors outside the installation report `TARGET_MISMATCH`. Preview names the retained peers and their non-mutation checks. To create another instance, add a new explicit `bundleInstances` entry through `--config`; `--bundle-instance` never creates one implicitly.
- Resolve a pinned target release for a version change or handoff. In non-interactive use, supply the target or an applicable release-discovery filter.

For a GitOps-managed installation, save an upgrade plan:

```bash
rhai upgrade --context demo-argocd --release 3.7.1 \
  --output gitops-upgrade.json
```

After independent review and approval, render it:

```bash
rhai apply gitops-upgrade.json --approved-digest "$APPROVED_PLAN_DIGEST" --render-to ./gitops/
```

**Multi-hop targets**

When the requested target requires intermediate releases, show the full supported path, required stops, and each hop's recovery class and boundary. The preview and saved plan describe execution of the first hop only; approval authorizes that hop. After it commits and its next-upgrade prerequisites pass, resolve and review a new plan for the next hop. If no supported path is available, explain the blocker before writes. See [transition paths](cli-automation-and-recovery.md#supported-transition-paths).

For example, the versions and migration below are illustrative; they do not assert a supported OpenShift AI upgrade path.

```bash
rhai upgrade --context demo-direct --release 3.8.0 --dry-run
```

```text
Target            OpenShift AI · demo-direct (api.demo-direct.invalid) · amd64/cpu
Cluster ID        11111111-2222-4333-8444-555555555555
Feature bundles  model-serving · retained
Requested target  3.8.0
Path              3.6.0 → 3.7.0 → 3.8.0
This plan         3.6.0 → 3.7.0 · in_place
Changes           update selected components for 3.7.0
Commit            automatic after verification · rollback window then closes
Next hop          3.7.0 → 3.8.0 · restore · backup required, potential data loss
Prerequisite      finish the 3.7.0 background migration before the next hop
Blockers          none for this hop
Plan digest       sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Next              rhai upgrade --context demo-direct --installation rhoai-default --release 3.8.0
```

**Incremental changes and results**

- For an incremental release, show its product version, qualified platform and accelerator scope, channel, reason or advisory, and a summary of directly changed, transitively changed, and retained components. The detailed view lists each set.
- Compute the smallest qualified closure from the signed product release and its qualified payload entry. A retained component receives no apply, restart, migration, or Helm revision unless a required action is classified and explained as transitive. Arbitrary component versions outside a qualified product release are unavailable.
- After execution, report the run ID, checkpoint, committed release, recovery class, readiness, workload check, and next recovery command.

For same-release configuration updates, see [image override rules](#image-overrides-and-hardware-profiles) and the [worked configuration example](cli-walkthrough.md#devops-example-with-custom-component-images). For drift after review, see the [stale plan example](cli-automation-and-recovery.md#stale-plan-example).

The [component compatibility envelope](cli-automation-and-recovery.md#component-compatibility-envelope) and [upgrade recovery contract](cli-automation-and-recovery.md#upgrade-recovery-contract) define supported versions and recovery.

#### Adopt a standalone Helm release

Use `rhai upgrade` when the target release declares a qualified path for adopting a standalone Helm release into a managed feature bundle. Discover the source chart, version, namespace, and owner. Ask the operator to select the source if several qualify. Require the source to be unambiguous in automation. The plan shows the values and resources to preserve, the ownership transfer, any required verification, and the recovery boundary. Block adoption before writes if the source or its ownership cannot be verified, or if the target lacks a qualified path.

Resolve shared dependencies independently of the Helm adoption. For example, a plan can adopt an existing OpenShell release and reuse an existing Agent Sandbox provider under its current owner. See the [worked example](cli-walkthrough.md#preview-standalone-openshell-adoption).

<a id="olm-handoff"></a>

### rhai convert

The mock uses `convert` to rehearse [ADR 0005](../adr/0005-same-minor-olm-helm-conversion.md). The command spelling and return records are provisional. An earlier OLM release must first upgrade through the supported OLM path. A later product upgrade uses a new `rhai upgrade` plan after conversion commits.

**Usage**

```text
rhai convert [--context NAME] [--installation ID] [--release REF] [--from-olm FILE]
  [--deployer direct|argocd] [--config FILE] [--registry HOST]
  [--pause] [--yes | --dry-run [--output FILE] | --output FILE]
```

Review the single qualified conversion target or choose among eligible pairs. Supply `--release` for automation. A supplied configuration must match the installed workload selection. Use [rollback](#rhai-resume-rhai-commit-and-rhai-rollback) to restore the pinned source on a direct fixture.

```bash
rhai convert --context demo-olm --release 3.7.0 --dry-run
rhai rollback --context demo-olm --run mig-demo-01 --dry-run
```

The second command requires a committed conversion with an open return window. It plans a reverse handoff to the pinned source. Before approval show the unchanged workloads, source and target managers, recovery class and return conditions. Return closes at the earlier of the source support deadline and the next Helm operation that changes managed state. Warn in that operation’s plan. Reads, previews and no-ops preserve eligibility.

**Target selection**

- Require an explicitly qualified pair in one product major and minor. Bind the exact OLM source and observed configuration to a target product release and its qualified payload entry that retain all installed component identities and executable digests. Reject changes to workload selection, effective configuration, topology, APIs, storage or endpoints.
- When several installations match, choose one in the picker or supply its ID.
- Map source settings and resources to the target release's bundles, supported configuration, and dependency provider choices. Resolve a named profile only when the target offers profiles. Honor an explicit compatible selection or infer a unique compatible profile or compatible designated default. Prompt interactively or require `--profile` in automation when the choice remains ambiguous. Show preserved state and block unresolved or conflicting mappings before ownership changes. [DSC and DSCI field mapping](https://github.com/red-hat-data-services/rhai-install/issues/19)
- Infer Argo CD when every targetable deployment has a verified independently reconcilable owning application. For an unambiguously direct source, use direct deployment by default. If ownership is unknown or conflicting, stop and report how to resolve it.
- Use `--deployer direct|argocd` to select the target when a supported handoff needs a different deployment method. Preview the source and target owners and block any unsupported ownership transfer. In a guided session, offer the choice when it is needed; non-interactive use must supply it explicitly in that case. Other upgrades follow the current owner and reject a conflicting deployer.
- For a disconnected OLM handoff, `--from-olm FILE` is required to supply the exact source and rollback inventory. Match it to the discovered OLM build before writes; reject it when no OLM handoff applies.

For example, request a GitOps target for a direct OLM source with `rhai convert --context demo-olm --release 3.7.0 --deployer argocd` in a terminal. Choose a new local directory and confirm the plan to generate stages, then review them in Git and [initialize the journal](cli-automation-and-recovery.md#gitops-run-initialization) before sync. To approve a saved plan separately, use `--dry-run --output migration-gitops.json` and then `rhai apply migration-gitops.json --render-to ./gitops/`.

**Terminal.** Confirm one plan to start the installation-wide handoff. A direct run commits after verification passes; `--pause` leaves the verified run available for a separate decision. A GitOps plan is rendered for review and execution through Argo CD. Component progress is journaled inside the run. A temporary hybrid bridge would need a [separate release decision](../adr/0004-product-scoped-installation.md#deferred-decisions).

Show the handoff and its source and target managers in the plan even when the product version is unchanged. With `--yes`, print that summary before writes; the flag authorizes the entire resolved plan, including the handoff.

```bash
rhai convert --context demo-olm --release 3.7.0
```

```text
Target           OpenShift AI · demo-olm (api.demo-olm.invalid) · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555
Release          3.7.0 · OLM → Helm
Retain           foundation and KServe at installed identities and digests
Return to OLM    until 2027-06-01 or the next managed Helm change
Feature bundles  model-serving · mapped from source
Changes          hand off the selected installation to approved target managers
Commit           automatic after verification · rollback to OLM then requires a new plan
Blockers         none
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Review           [ Back ]    Start handoff on demo-olm

After confirmation
Run              mig-demo-01 · committed
Approval         interactive
Workload         independent verification passed
Rollback to OLM  new plan required · until 2027-06-01 or the next managed Helm change
```

**CI.** Use `--dry-run --output FILE` with an explicit context, an unambiguous installation, and a resolved target. Apply a direct plan to start the handoff. For GitOps, apply with `--render-to DIR`, then review the stages and initialize the journal before sync. [Saved migration plan example](cli-walkthrough.md#migration-from-a-saved-plan)

For a direct unattended migration without a separate saved-plan review:

```bash
rhai convert --context demo-olm --release 3.7.0 --yes
```

```text
Source           pinned OLM-managed installation
Target           3.7.0 · declared target managers
Changes          hand off approved resources to target managers
Return to OLM    until 2027-06-01 or the next managed Helm change
Plan digest      sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1
Approval         cli-yes
Run              mig-demo-02 · committed
```

It commits after successful verification. Add `--pause` when a separate decision is needed.

Combine both flags to run unattended through verification, then pause:

```bash
rhai convert --context demo-olm --release 3.7.0 --yes --pause
```

Once all required checks pass, inspect the reported run and use `rhai commit` or `rhai rollback` as appropriate.

If the target requires further hops after the OLM handoff, show the complete supported path and review only the handoff in this plan. Once it commits and its prerequisites pass, use `rhai upgrade` to plan the next hop.

For checkpoints and recovery conditions, see the [migration contract](cli-automation-and-recovery.md#migration-checkpoints).

#### Migration result for CI

For an unattended `--yes --format json` run, this successful result excerpt shows the self-approval mode:

```json
{
  "schemaVersion": 1,
  "runId": "mig-demo-02",
  "planDigest": "sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1",
  "approvalMode": "cli-yes",
  "checkpoint": "committed"
}
```

For a plan saved with `--pause`, `rhai apply migration.json --context demo-olm --approved-digest "$APPROVED_PLAN_DIGEST" --format json` can return:

```json
{
  "schemaVersion": 1,
  "context": "demo-olm",
  "product": "openshift-ai",
  "installationId": "rhoai-default",
  "runId": "mig-demo-01",
  "planDigest": "sha256:a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1",
  "approvalMode": "external",
  "checkpoint": "verified",
  "commitEligible": true,
  "rollbackAvailable": true
}
```

Exit `0` here means verification passed. The operator still decides whether to commit or roll back. Commit rechecks the evidence at execution time.

<a id="rhai-remove"></a>

### rhai remove

Create an explicit removal plan using the recorded owner. Exactly one target is required: a complete product installation, one named bundle instance within an installation, or one unused installer-managed provider. Customer data, PVCs, custom resources, CRDs, and shared providers are retained by default. Unknown consumers, ambiguous instance identity, or unresolved ownership block before mutation. Target ambiguity, absence, or mismatch uses `TARGET_AMBIGUOUS`, `TARGET_NOT_FOUND`, or `TARGET_MISMATCH` with exact candidate selectors where available.

**Usage**

```text
rhai remove --context NAME --installation ID [--bundle-instance BUNDLE/INSTANCE]
  [--pause]
  [--yes | --dry-run [--output FILE] | --output FILE]
rhai remove --context NAME --provider ID
  [--pause]
  [--yes | --dry-run [--output FILE] | --output FILE]
```

Product removal requires `--installation`. Named-instance removal additionally requires its stable `BUNDLE/INSTANCE` selector; namespace is resolved rather than accepted as a substitute. Provider removal requires zero recorded and discovered consumers and cannot be combined with installation selectors. Preview classifies each resource and field as delete, retain, orphan to the customer, or transfer owner; shows data, endpoints, finalizers, shared consumers, Helm release or independently reconcilable GitOps application changes, recovery class, and commit boundary; and prints the exact status or recovery command. GitOps output requires a reviewed application handoff, tracking scope, and prune policy before the consumer declaration can disappear.

<a id="work-with-a-saved-plan"></a>

### rhai apply

`rhai apply` executes a direct plan against the cluster or writes a GitOps plan's stages locally for review and a later Argo CD sync. The plan determines the deployer.

For a direct plan, `apply --context` selects the connection; otherwise it uses the current kubeconfig context. The planning context recorded in the plan is a display hint. A different context name is allowed when it reaches the same recorded canonical cluster identity. Apply reports the selected context plus identity provider, type, and value and verifies them before cluster writes, including Lease acquisition. OpenShift uses `ClusterVersion.spec.clusterID`; qualified xKS distributions use the `kube-system` Namespace UID unless their signed adapter declares another stable provider. See [plan execution](cli-automation-and-recovery.md#execute-an-approved-plan).

Before confirmation, interactive `apply` validates the saved plan and displays its human-readable target, changes, recovery behavior, and full digest. Use `--verbose` for the same plan's redacted details. Confirmation authorizes that exact plan; `apply` does not generate a new one and rechecks live state before direct writes. Inspecting the JSON with `cat`, `jq`, or an editor is optional. Non-interactive or JSON execution requires `--approved-digest DIGEST` or a configured signed policy or CI attestation bound to the same digest. See the [saved-plan execution contract](cli-automation-and-recovery.md#contents-and-execution) for validation and recovery rules.

| Usage | Behavior |
| --- | --- |
| `rhai apply PLAN [--context NAME] [--approved-digest DIGEST] [--render-to DIR]` | Verify approval and execute a direct plan or render the saved GitOps stages locally. |

For GitOps, `apply` validates the saved plan and approval without contacting the cluster. In a terminal, choose a directory during review or pass `--render-to DIR`. Direct plans reject this flag. Unattended GitOps rendering requires it, including when you supply `--approved-digest`. Invalid combinations exit `2` before any writes. GitOps stage Jobs recheck the cluster identity, ownership, and live preconditions before mutation.

For the saved upgrade plan above, interactive review shows the recorded changes again:

```bash
rhai apply upgrade.json --context demo-direct
```

```text
Target           demo-direct · 3.7.0 → 3.7.1
Product          OpenShift AI · api.demo-direct.invalid · amd64/cpu
Cluster ID       11111111-2222-4333-8444-555555555555 · planned
Feature bundles  model-serving · retained
Changes          update KServe · retain other selected components
Recovery         in_place · automatic commit after verification closes rollback window
Blockers         none · Technology Preview component refresh
Plan digest      sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
Review           [ Back ]    Apply on demo-direct
```

The example applies a plan created with `demo-direct` using another context for the same cluster:

```bash
rhai apply upgrade.json --context ci-direct --approved-digest sha256:6d316d316d316d316d316d316d316d316d316d316d316d316d316d316d316d31
```

```text
Context          ci-direct
Cluster ID       11111111-2222-4333-8444-555555555555 · matches plan
Release          serving · 3.7.1 · revision 2
Platform         ready
Workload         independent inference check passed
```

```bash
rhai apply gitops-plan.json --approved-digest sha256:b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711b711 --render-to ./gitops/
```

```text
Output           ./gitops/
Next             Review Git, initialize the run journal, then sync through Argo CD.
```

See the [GitOps execution contract](cli-automation-and-recovery.md#gitops-execution) for stage progression and recovery.

<a id="rhai-stage-authorize"></a>

### rhai stage authorize

Submit one inert GitOps stage request through a finite administrator or CI invocation to the configured customer-owned stage authorizer and durable cleanup backend. This command is the reference client for the one-use stage-authorizer contract; a customer-owned approval system may implement the same versioned request and result schema. For a privileged stage, the finite client is never the sole cleanup actor. Effective RBAC and the privileged Job are created through the selected cluster connection by the accepted authorization, never from Git desired state.

**Usage**

```text
rhai stage authorize REQUEST --context NAME --approved-digest DIGEST [--format text|json]
```

`REQUEST` is the exact stage-request document generated by `rhai apply`. `--approved-digest` binds approval to its canonical `stageDigest`. The command verifies the request signature, expiry, hard grant deadline, cleanup-owner acceptance, cluster identity, plan, run, stage digest and unique nonce. It also checks live journal eligibility, independently reconcilable owning applications, required Leases and fencing epochs, and `SelfSubjectAccessReview` results. For a fresh run the [initializer](cli-automation-and-recovery.md#gitops-run-initialization) establishes the journal before the first workload sync or grant. A missing journal on a later stage or any mismatch creates no grant or Job.

The backend enforces the [grant creation and cleanup contract](cli-automation-and-recovery.md#grant-creation-and-cleanup). Each creation must be authorized at the instant it takes effect. Closing invalidates the authorization epoch and consumes the nonce. The cleanup owner must account for in-flight work and verify resource removal before recording `terminal`. The submitting command may exit without weakening cleanup.

Repeating the command observes the existing stage while `active`, observes or requests cleanup while `closing`, and reports the recorded outcome after `terminal`. None of these retries creates a new grant or repeats the operation.

For advancement, commit, or rollback, review the corresponding Git change, obtain its newly generated request and digest, and invoke `stage authorize` again. Rollback never reuses a forward-stage nonce. A customer-owned automation service may perform these calls without retaining an RHAI credential; the selected identity supplies privilege only for the finite authorization. A GitOps environment without a qualified authorizer and durable cleanup backend can execute only plans whose stages require no additional mutation privilege.

Text and JSON results include `requestDigest`, `planDigest`, `stageDigest`, `nonce`, `authorizationState`, `cleanupOwner`, `grantDeadline`, `jobRef` when created, `cleanupState`, `reason`, and `nextAction`. Exit `0` means the stage reached its expected successful or already-completed outcome and cleanup is verified. Exit `1` covers an ineligible, failed, interrupted, or cleanup-incomplete stage and emits the exact retry, recovery, or replan action. Invalid request syntax or flag combinations exit `2`.

<a id="recover-a-run"></a>

### rhai resume, rhai commit, and rhai rollback

**Usage**

```text
rhai resume [--context NAME] [--run ID]
rhai commit [--context NAME] [--run ID]
rhai rollback [--context NAME] [--run ID] [--dry-run] [--output FILE] [--pause]
```

**Before commit**, rollback operates on the pending run. Use `--dry-run` to inspect the effect. For OpenShell, the mock reports the Agent Sandbox provider and its removal or retention in both text and JSON (`dependencies`). **After a management conversion commits**, rollback requires a new plan while the pinned OLM source is eligible. The original run stays committed. A Helm upgrade or configuration change closes eligibility when it changes managed state. Expiry also closes eligibility. A rollback of that later change cannot reopen it.

Interactive rollback identifies the installation and original conversion run before asking for approval. The mock includes `conversionRunId` in the reverse plan and JSON preview. For automation, name the committed conversion and save a fresh plan. Only this new recovery plan accepts `--output` and `--pause`. Verify the digest independently before applying it.

```bash
rhai rollback --context demo-olm --run mig-demo-01 --output restore.json
rhai apply restore.json --context demo-olm --approved-digest "$APPROVED_PLAN_DIGEST"
```

To recover a pending conversion in a terminal, inspect the offered run before confirming.

```bash
rhai rollback --context demo-olm-rollback
```

```text
Target           demo-olm-rollback · Red Hat OpenShift AI 3.7.0
Run              mig-demo-03 · eligible for rollback
Confirm          restore source management? [y/N]
> y
Source           pinned Operator active and verified managing the fixture
Checkpoint       rolled_back
```

The run journal identifies the operation. The CLI checks the recorded plan, checkpoint, recovery class, owner, and live state before presenting or executing an action. It verifies that the selected canonical cluster identity type and value match the run before recovery writes. An unknown run or ineligible action exits nonzero with the next available action. For GitOps-owned runs, direct the administrator to the owning application and the reviewed Git stage change. The [upgrade recovery contract](cli-automation-and-recovery.md#upgrade-recovery-contract) and [migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints) define the actions available for each operation.

`resume` checks the saved plan digest, durable journal, and live ownership before continuing. For interactive `resume`, `commit`, or `rollback` without `--run`, search the current or selected context for runs with an actionable step for that command. Exclude completed runs unless cleanup is pending or a committed conversion is eligible for a new rollback plan. If exactly one matches, show its context, installation, run ID, and intended action and ask for confirmation. If several match, list them and require `--run`; if discovery is incomplete or none match, stop and explain. An explicit run ID can still be used to repeat a completed action. Non-interactive use requires both `--context` and `--run`. Status prints commands with both values filled in. See the [recovery execution rules](cli-automation-and-recovery.md#retry-or-resume).

### rhai images

**Usage** `rhai images --release REF [--from-olm FILE] --config FILE --registry HOST --output FILE`. Generate an inventory of the pinned artifacts required by the resolved bundle, component, and dependency graph, including source and recovery artifacts for migration. Use it to prepare the mirror before disconnected preflight. [Mirror preparation walkthrough](cli-walkthrough.md#disconnected-mirror-preparation-and-verification)

```bash
rhai images --release ./release.yaml --config serving.yaml \
  --registry mirror.demo.invalid --output mirror-images.json
```

```text
Inventory        mirror-images.json
Registry         mirror.demo.invalid
```

For disconnected migration, pass a local source inventory with `--from-olm FILE`. It identifies the exact OLM source build and the pinned artifacts required to restore it. Generate the combined inventory offline from the two local records and selected configuration. Label each entry as target, rollback, or both. Inventory generation requires no cluster or registry connection. A release version must resolve from a local catalog; if it is unavailable, supply a local release path.

For a multi-hop path, prepare the mirror for each hop, including its required migration, source, and recovery artifacts. Generate inventories from the pinned release records and verify each hop's artifacts before executing it.

Use `rhai convert --dry-run --from-olm FILE --release REF --registry HOST` against the target context to check the prepared mirror. Require the source inventory for disconnected migration and match it to the discovered OLM build. Use the same artifact resolution as `rhai images`. A missing artifact or digest mismatch blocks cutover. Name the artifact, its purpose, expected digest, observed digest (or `missing`), and how to repair the mirror.

<a id="support-bundles"></a>

### rhai support

**Usage** `rhai support collect [--context NAME] [--installation ID] [--bundle-instance BUNDLE/INSTANCE] [--run ID] [--dry-run] [--output FILE]`. Use `--dry-run` to preview the proposed contents and redactions without collecting an archive. With `--dry-run --output FILE`, save the redacted preview as JSON, not an archive. Without `--dry-run`, `--output FILE` is required and writes the redacted archive. If neither is supplied, exit `2` without collecting. Use `rhai support analyze FILE` to inspect an archive locally.

Collection is limited to the selected product installation, its installer-managed components and dependencies, and the selected run. When `--bundle-instance` is supplied, `--installation` is required and collection narrows to that instance's declared managed-unit and dependency closure; shared-provider identity and health may be referenced, but unrelated instance resources and fields are excluded. A selected run identifies its installation; any supplied installation or bundle selector must match the run or collection fails with `TARGET_MISMATCH`. When no run is supplied and several installations match, require `--installation` and return `TARGET_AMBIGUOUS` with copyable candidates. The preview and archive manifest include canonical cluster identity, product, installation ID, named-instance selector when present, managed-unit identities, product/payload/qualification identities, install-time trust-policy identity and verdict, current trust-policy identity and re-verification verdict, and run ID when selected. Collection does not discover, identify, or intentionally collect Developer Preview resources or namespaces. This example uses a separate paused run.

```bash
rhai support collect --context demo-olm --installation rhoai-default --run mig-demo-04 --dry-run
```

```text
Contents         plan, release IDs, checkpoints, events, probe summary
Redaction        credentials and workload data omitted
```

```bash
rhai support collect --context demo-olm --installation rhoai-default --run mig-demo-04 --dry-run --output bundle-preview.json
```

```text
Preview          bundle-preview.json · redacted JSON
```

```bash
rhai support collect --context demo-olm --installation rhoai-default --run mig-demo-04 --output run.tar.gz
```

```text
Archive          run.tar.gz
```

```bash
rhai support analyze run.tar.gz
```

```text
Checkpoint       verified
Finding          run was awaiting commit or rollback when the bundle was collected
```

### rhai version

**Usage** `rhai version [--format text|json]`

```bash
rhai version
```

```text
RHAI mock · local fixtures
rhai dev-b6e97fccc083 · plan schema 1
Commit     b6e97fccc0838c60f9aef51e2fd28c46860e2e65
Platform   darwin/arm64
```

The version output identifies the CLI build, source revision when available, platform and supported plan schema. Use it to check the binary supplied to an administrator or CI runner.

### rhai completion

**Usage** `rhai completion bash|zsh|fish|powershell`. Print a shell completion script without contacting a cluster. For example, enable it in the current zsh session with:

```bash
source <(rhai completion zsh)
```

Complete command and option names and kubeconfig contexts. Suggest product profiles, feature bundles, installation IDs, run IDs, and release versions when available from local metadata or bounded, read-only discovery. Completion never prompts or changes cluster state; unavailable data yields no suggestions.

## Shared rules

[Options](#options-and-input-resolution) · [Configuration](#image-overrides-and-hardware-profiles) · [Automation and recovery](#automation-and-recovery) · [Output and exit status](#output-and-exit-status)

### Options and input resolution

**Installation selection.** On a given cluster, `--installation ID` identifies the same installation for `status`, `doctor`, `convert`, `upgrade`, `remove` and `support collect`, regardless of product. A product, instance or run supplied alongside it must agree with that installation. Report `TARGET_MISMATCH` on conflict and `TARGET_NOT_FOUND` for an unknown ID. Never fall back to another installation.

An unfiltered `status` still lists all installations. Where a command permits inference and requires a single target, select the only match or report `TARGET_AMBIGUOUS` with candidates. Guided mode may offer a choice. Explicit targets remain mandatory for removal and named-instance operations. If discovery finds duplicate IDs across products, report the conflicting records and block operations that require a unique installation until the conflict is resolved.

<a id="select-a-release-and-preview-changes"></a>
<a id="shared-options"></a>

Help groups commands by task. Lifecycle help separates common options, automation, advanced options and disconnected environments. Commands expose only applicable flags. `--release` selects a product release for bundle discovery, install, conversion to Helm, upgrade and image inventory. `--channel` and `--advisory` filter upgrade discovery.

| Group | Option | Behavior |
| --- | --- | --- |
| Global | `--demo` | Use local fixtures for the entire command or guided session. Skip kubeconfig and cluster access. Select a fixture with `--context`. Suggested demo commands include `--demo`. |
| Global | `--kubeconfig FILE` | Use only this kubeconfig file for cluster access. If omitted, merge the paths in `KUBECONFIG` or use `$HOME/.kube/config` when the variable is unset or empty. |
| Cluster | `--context NAME` | Select a kubeconfig context. For guided install, supplying this flag skips the context picker. Other guided operations, cluster reads, and saved-plan apply default to the current context. CI planning and non-interactive recovery require an explicit context. Saved plans record the planning context as a display hint and verify the canonical cluster identity type and value at execution. |
| Reporting | `--format text\|json` | Choose the result format on reporting commands. Text is the default. JSON suppresses prompts. |
| Reporting | `--verbose`, `-v` | Expand preview, interactive apply review, and status details, including bundle selection reasons, dependency providers, component changes, resource differences, and lock scopes. |
| Global | `--timeout DURATION` | Override a cluster operation’s deadline using a Go duration such as `5m`. |
| Global | `--help` | Show command-specific usage, flags, examples, and when writes begin. Works offline. |
| Selection | `--profile ID` | Select a named composition for a release that offers profiles. During upgrade, retain the recorded profile or use a release-qualified transition. |
| Release selection | `--release REF` | Select a product version from the configured catalog, or supply an explicit local path to a release bundle or descriptor. A guided connected install starts with its default release. |
| Release selection | `--channel CHANNEL` | For upgrade discovery, limit targets to a release-defined channel such as `stable` or `early-access`. An `early-access` release is still installer-managed and may include Technology Preview components; Developer Preview software is excluded. Non-interactive execution still resolves one immutable product version and release record. |
| Release selection | `--advisory ID` | For upgrade discovery, require a qualified z-stream release that remediates the advisory for the current installation. `--channel` can restrict that discovery. |
| Release selection | `--registry HOST` | Resolve artifacts from a prepared registry for disconnected use. Connected installation is the default. |
| Preview and approval | `--dry-run` | Preview a lifecycle change or support-bundle contents without applying changes or collecting the archive. Add `--output FILE` to save the corresponding preview. |
| Preview and approval | `--output FILE` | On lifecycle commands, save a JSON plan for either deployer. Implies `--dry-run`. Images and support commands write their own files. |
| Preview and approval | `--render-to DIR` | Write Argo CD stages to a new local directory. Required for unattended GitOps `apply`. |
| Preview and approval | `--yes` | Authorize the resolved direct-operation plan without a prompt. Supply all required inputs, including any required dependency provisioning choice. Checks and recovery boundaries still apply. |
| Preview and approval | `--pause` | For an `in_place` upgrade or migration, save the choice to pause at `verified` for a separate commit or rollback. Combine with `--yes` for unattended execution up to that checkpoint. |
| Preview and approval | `--approved-digest DIGEST` | Bind a non-interactive `apply` to the exact reviewed plan. It must match the recomputed canonical digest. Interactive execution may confirm the displayed digest instead. |

For cluster operations, follow the [kubectl loading order](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_config/). Resolve the kubeconfig files first, then select `--context` from the resulting configuration. If the explicit file cannot be read or the requested context is missing, report the error without switching clusters. `--config` supplies product and feature bundle choices. Offline commands and the [local mock](../../cmd/rhai/README.md) do not read kubeconfig.

Resolve a product version such as `3.7.1` through the configured catalog. A local release path must be absolute or begin with `./` or `../` (or the platform's equivalent); report a missing path without falling back to the catalog. Reject other references before catalog lookup and suggest `./` for a bare local filename. Reject ambiguous or unresolved references before writes. Resolve either form to the pinned payload snapshot, product release, qualification attachment and applicable decision ([ADR 0009](../adr/0009-product-composition-and-release-metadata.md)). Combining `--release` with `--channel` or `--advisory` exits `2` before writes; use those filters to discover a target instead.

See [execution modes](cli-automation-and-recovery.md#choose-how-to-run-an-operation) for approval and destination checks. `--format` controls stdout. `--save-config` exports an install selection to a separate YAML file.

For install, the product composition or selected profile supplies required and default bundles. `--enable` adds to that selection. An explicit `featureBundles` list replaces the non-required selection, and `featureBundles: []` starts with required bundles alone. For upgrade, start with the committed requested selection unless config supplies a complete list. For OLM, map the source before applying requested changes. Reject unknown IDs and conflicting flags. If config and flags both specify a product or profile, they must agree. If config supplies a bundle list, enabled IDs must be listed or required, and disabled IDs must be absent. Resolve required and transitive bundles in all cases. Show their inclusion reasons and export the chosen non-required bundles, including accepted defaults. Keep bundles included solely through dependency resolution out of the exported user selection.

Combine requirements from all selected bundles and components. Resolve each dependency to one qualified provider mode and lifecycle owner. Show why each dependency is needed and whether the plan installs, adopts, reuses, or relies on a customer-managed provider. Reuse preserves the existing owner. Recalculate consumers before changing or removing a shared provider and apply retention policy. Block incompatible providers or unknown ownership before writes.

#### Provision missing dependency providers

These rules apply when a selected bundle requires a shared provider that the release can provision through its qualified Helm contract. Reuse a compatible, qualified provider under its existing owner, including when the execution identity lacks permission to create a provider. OLM-backed dependencies are customer-owned external providers in the target model: discover and validate their Subscription, OperatorGroup, install mode, target namespaces, CSV, CRDs, and owner, but do not create or upgrade them. If discovery is incomplete, report the failed check. If a provider exists but is incompatible or its ownership is ambiguous, report the conflict before proposing any install.

When the provider is absent, use `dependencyProvisioning` in the `install` or `upgrade` config to record intent by release-declared dependency ID. Reject unknown IDs and values. This setting applies only to requirements in the resolved selection.

| Config entry | Behavior when the provider is missing |
| --- | --- |
| `allow-install` | Include the qualified install action if the release and cluster policy allow it and the execution identity has the required permissions. Otherwise, block with the specific correction. |
| `reuse-only` | Require a compatible provider to be installed by its administrator. |
| Omitted | In a guided session, ask whether to install the provider when provisioning is permitted. In unattended operation, require an explicit config entry to plan the install. If provisioning is unavailable, report the prerequisite instead. |

Report the selected provider, intended owner, install action, and readiness gate in the plan. For access denied, name the execution identity and the required verb, API group, resource, resource name when applicable, and namespace or cluster scope. An approved plan includes the resolved choice, which `rhai apply` uses as saved. `--yes` approves the resolved plan after input resolution. A dry run never creates a Subscription or other cluster resources.

#### Image overrides and hardware profiles

Explicit defaults do not create a universal override API. The component contract and selected product release define the named configuration points that may be changed, their value constraints, and settings that remain immutable for security, ownership, or lifecycle reasons. Unknown names, arbitrary Helm values, protected settings, and out-of-policy values block planning before writes.

For a declared image override, omitted keys retain their current values. An explicit `null` restores the digest pinned by the qualification. On upgrade, carry forward an override only when the target contract still declares it and the exact artifact remains qualified; otherwise block it for review. Reject invalid or unqualified digests. The plan shows the effective and previous digests. Direct cluster changes outside the declared surface are reported as drift and are never silently converted into supported configuration.

Plan hardware profile imports by name, keep identical profiles in place, preview changes to same-name profiles, and wait for the profile API and namespace before import. A failed profile import after the platform becomes ready reports the failed profile separately and provides the retry or replan command. During migration, map supported OLM CSV overrides by name, report which qualified digests carry forward, and preserve existing profiles by default. Block unresolved overrides until the administrator supplies a supported mapping or explicitly selects the release default.

#### Developer Preview boundary

Developer Preview (Experimental) software is delivered outside `rhai`. It is excluded from the feature bundle picker, signed release and installation records, resolved component graph, support verdict, status, doctor, upgrade plans, image inventory, and support bundles. Its presence does not by itself make the managed base installation unsupported. Its delivery mechanism and documentation own installation, removal, and diagnostics.

When a feature bundle reaches Technology Preview and becomes installer-managed, its product release defines the supported entry path. The path may require removing the Developer Preview installation, installing into a new namespace, or an explicitly qualified migration. `rhai` must not infer or silently adopt the existing instance. A name, namespace, API, or ownership conflict may block the plan. The diagnostic identifies the conflicting resource and corrective action without claiming that `rhai` manages or has classified the Developer Preview software.

### Automation and recovery

- <a id="choose-how-to-run-an-operation"></a>[Preview modes](cli-automation-and-recovery.md#choose-how-to-run-an-operation) · <a id="when-a-preview-is-blocked"></a>[Blocked previews](cli-automation-and-recovery.md#when-a-preview-is-blocked)
- <a id="saved-plans-and-ci-workflow"></a>[Saved plans and CI](cli-automation-and-recovery.md#saved-plans-and-ci-workflow) · <a id="contents-and-execution"></a>[Execution](cli-automation-and-recovery.md#contents-and-execution) · <a id="writing-a-plan-for-ci"></a>[CI example](cli-automation-and-recovery.md#writing-a-plan-for-ci) · <a id="stale-plan-example"></a>[Stale plans](cli-automation-and-recovery.md#stale-plan-example)
- <a id="compatibility-and-recovery-contracts"></a>[Compatibility and recovery](cli-automation-and-recovery.md#compatibility-and-recovery-contracts) · <a id="component-compatibility-envelope"></a>[Component compatibility](cli-automation-and-recovery.md#component-compatibility-envelope) · <a id="upgrade-recovery-contract"></a>[Upgrade recovery](cli-automation-and-recovery.md#upgrade-recovery-contract) · <a id="migration-checkpoints"></a>[Migration checkpoints](cli-automation-and-recovery.md#migration-checkpoints)
- <a id="implementation-and-distribution"></a><a id="go-implementation-and-documentation"></a>[Implementation and documentation](cli-automation-and-recovery.md#go-implementation-and-documentation) · <a id="build-and-distribution"></a>[Distribution rationale](../adr/0007-cli-implementation-language.md#performance-and-binary-distribution)

### Output and exit status

Keep the default preview concise: identify the context, API server, canonical cluster identity, product, optional named profile, release and qualified platform and accelerator scope. Show the installation ID when needed to distinguish targets and always include it in the detailed view. For a named bundle-instance operation, show the bundle and instance name, resolved namespace and units, retained peers, and peer non-mutation checks. Summarize selected and transitive feature bundles, material changes, ownership, dependencies, blockers, recovery boundary, and whether commit is automatic or paused, as applicable. Show the full plan digest at approval. Show required stops, hop boundaries, and warnings when applicable; never hide destructive changes, data-loss risks, or required approvals in details. Use `--verbose` or the guided review's **Details** action to inspect the same plan's component graph, resource differences, retained versions and qualification, artifact digests, and lock scopes. The result shows platform readiness separately from workload verification.

When a concrete next action is known, print a copyable command with the relevant context, installation, and run ID. If no safe command can be determined, explain the next step instead. After saving a plan, suggest using interactive `apply` to review it. CI must supply an independently reviewed digest or trusted attestation; printing a plan digest does not constitute independent approval. Never include secret values in commands.

Install, upgrade, conversion, apply, and resume show progress for the stages that actually run, including waits, verification, failures, and available recovery actions. In a terminal, use a live checklist; for redirected output, use plain lines. Progress goes to stderr, preserving stdout for the result. If a client exits, a direct operation may need recovery from its recorded checkpoint; in-cluster Jobs continue independently.

`--format json` writes a single result object to stdout when a result can be produced. Progress and diagnostic text go to stderr. JSON and redirected output use plain text for progress, without spinners, paging, or terminal escape sequences. Invalid command syntax or an early startup failure can exit with only a stderr message. Start with `schemaVersion: 1`. Additive optional fields can be introduced within a version. Consumers should tolerate additional fields and reject unsupported versions. This versioning promise applies to the results defined by this document; it does not settle the version or compatibility strategy of the release-identity projection introduced by [ADR 0009](../adr/0009-product-composition-and-release-metadata.md), which remains an open schema decision. Use structured `reason` and `nextAction` values for automation. `nextCommand` is for operator review.

When a mutation result reports a run, include the full `planDigest` and recorded `approvalMode` in JSON and show them in text. The modes are `interactive`, `cli-yes`, and `external`; their meanings and limits are defined in the [approval record](cli-automation-and-recovery.md#choose-how-to-run-an-operation). A failure before a run starts may have no approval record.

| Exit | Meaning |
| --- | --- |
| `0` | Command succeeded. A successful `status` read can report a failed run. A successful preview with zero changes also exits zero. |
| `1` | Operation blocked, failed, timed out, or could not complete discovery. `doctor` uses this code when it detects a fault. |
| `2` | Invalid command usage, flag, or combination of arguments. |

See the [failed migration example](cli-walkthrough.md#resume-an-interrupted-run-or-roll-back-before-commit) for a status result in JSON.

Reason codes describe the reported condition.

Target-selection failures include `requestedTarget` and, when discovery found possible matches, a `candidates` array containing copyable product, installation, bundle-instance, provider, or run selectors. Automation must use the reason code rather than parse the human message.

| Reason code | Trigger | Required action |
| --- | --- | --- |
| `PLAN_APPROVAL_REQUIRED` | Non-interactive execution has no acceptable approval binding. | Obtain approval for the reviewed plan digest. |
| `PLAN_DIGEST_MISMATCH` | The supplied approval or saved envelope does not match the recomputed digest. | Use the reviewed plan and matching approval. Review and approve a new plan if it changed. |
| `CLUSTER_ID_MISMATCH` | The selected canonical cluster identity type or value differs from the identity recorded in the plan or run. | Select a context for the recorded cluster, or create and approve a new plan for the intended cluster. |
| `PLAN_STALE` | Live state invalidates the reviewed plan. | Create and review a new plan. |
| `OPERATION_IN_PROGRESS` | Another holder owns a required Lease. | Inspect `rhai status` for the holder and next action. |
| `LEASE_LOST` | Lease renewal, fencing, or journal compare-and-swap fails. | Inspect the run and follow its reported recovery action. |
| `TARGET_AMBIGUOUS` | A single target is required and multiple candidates match, including conflicting installation IDs. | Use an unambiguous selector from `candidates` or resolve duplicate installation IDs before retrying. |
| `TARGET_NOT_FOUND` | The exact supplied selector does not exist in the selected canonical cluster or release source. | Correct the selector or inspect status/catalog output before retrying. |
| `TARGET_MISMATCH` | Supplied product, installation, named-instance, provider, or run selectors resolve to different scopes. | Use selectors from the same reported target; no fallback or partial match is performed. |
| `DEPLOYER_CONFLICT` | Resource ownership conflicts with the proposed deployer. | Follow the owning application's workflow. |
| `FEATURE_BUNDLE_UNAVAILABLE` | A requested or retained feature bundle is not supported by the target composition or qualified scope. | Choose a supported selection or target and preview again. |
| `PROVIDER_CONFLICT` | A dependency has no permitted compatible provider or its ownership cannot be resolved. | Supply a qualified provider or resolve ownership, then preview again. |
| `DEPENDENCY_PROVISIONING_REQUIRED` | A qualified provider is absent and an unattended run needs an explicit choice to plan its installation. | Set `dependencyProvisioning` for that dependency or have an administrator install the provider, then preview again. |
| `DEPENDENCY_PROVISIONING_BLOCKED` | A qualified provider is absent and installation is blocked by the selected policy, release or cluster policy, or execution permissions. | Follow the reported correction, then preview again. |
| `TARGET_APPLY_FAILED` | Applying the target release failed during migration. | Inspect the run and follow its reported recovery action. |
| `STAGE_BLOCKED` | A required stage has not passed or cannot be verified, blocking an operation or the next upgrade. | Inspect the stage; wait if it is running or follow its reported recovery action. |
| `TRANSITION_PATH_UNAVAILABLE` | No qualified path or required transition metadata is available for the requested target. | Choose a supported target or provide the required release metadata, then replan. |

A blocked operation exits `1`. A successful `status` read can report `STAGE_BLOCKED` and still exit `0`.

## References

- Terraform’s plan, inspect, and apply workflow informed the saved-plan commands. [Terraform plan](https://developer.hashicorp.com/terraform/cli/commands/plan) · [Terraform show](https://developer.hashicorp.com/terraform/cli/commands/show) · [Terraform apply](https://developer.hashicorp.com/terraform/cli/commands/apply)
- Terraform’s versioned JSON representation informed the machine-readable output contract. [Terraform JSON output format](https://developer.hashicorp.com/terraform/internals/json-format)
- Cobra documents how to generate a Markdown reference from a Go command tree. [Cobra Markdown generation](https://github.com/spf13/cobra/blob/main/site/content/docgen/md.md)
- GitHub CLI shows parent commands and subcommands in its manual. Kubernetes pairs a syntax synopsis with an operation index. [GitHub CLI manual](https://cli.github.com/manual/gh) · [kubectl reference](https://kubernetes.io/docs/reference/kubectl/)
- GitHub CLI documents terminal and machine-readable output controls. [GitHub CLI environment](https://cli.github.com/manual/gh_help_environment) · [GitHub CLI formatting](https://cli.github.com/manual/gh_help_formatting)
- Docker Compose shows the resolved configuration, and `kubectl diff` shows changes against live state. [Docker Compose config](https://docs.docker.com/reference/cli/docker/compose/config/) · [kubectl diff](https://kubernetes.io/docs/reference/generated/kubectl/kubectl-commands#diff)
- Helm reports release identity and progress. Terraform stops competing writes when state locking fails. [Helm status](https://helm.sh/docs/helm/helm_status/) · [Terraform state locking](https://developer.hashicorp.com/terraform/language/state/locking)
- Red Hat and Open Data Hub document migration readiness, component health checks, and dependency resolution. [Red Hat pre-upgrade checks](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/upgrading_openshift_ai_self-managed/pre-upgrade-checks-for-openshift-ai_upgrade) · [ODH CLI lint design](https://github.com/opendatahub-io/odh-cli/blob/main/docs/lint/architecture.md) · [Red Hat component migration actions](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/assess_and_plan_for_migration_from_openshift_ai_2.25.10_and_later_to_3.5/migration-deploy-a-pod_rhoai-migration) · [Red Hat Helm and GitOps guide](https://developers.redhat.com/articles/2026/08/26/automating-red-hat-openshift-ai-installations-with-helm-and-gitops#how_dependency_resolution_works)
- OpenShift reports upgrade progress separately from initiation. Cilium documents bounded readiness waits and separate diagnostic collection. [OpenShift update documentation](https://docs.redhat.com/en/documentation/openshift_container_platform/4.19/html-multi/updating_clusters/performing-a-cluster-update) · [Cilium installation](https://docs.cilium.io/en/stable/gettingstarted/k8s-install-default/) · [Cilium troubleshooting](https://docs.cilium.io/en/stable/operations/troubleshooting/)
- Release distribution references include GitHub release assets and Red Hat’s versioned `oc` downloads. [GitHub release access](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases) · [Publishing release assets](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository) · [OpenShift CLI installation](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/cli_tools/openshift-cli-oc) · [Versioned client archive](https://docs.redhat.com/en/documentation/openshift_container_platform/4.17/html/deploying_installer-provisioned_clusters_on_bare_metal/ipi-install-installation-workflow)
- GitHub CLI documents command exit behavior. [GitHub CLI exit codes](https://cli.github.com/manual/gh_help_exit-codes)
