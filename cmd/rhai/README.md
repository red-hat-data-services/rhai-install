---
title: RHAI CLI and TUI
status: draft
role: runnable prototype guide
---

# RHAI CLI and TUI

The [generated command reference](reference.md) lists the available commands, options and demo catalog.

## Live discovery

Run `rhai` in a terminal. The picker groups kubeconfig contexts by cluster and shows the namespace and configured user. **Current** marks the active kubeconfig context. The **>** cursor starts there when available. Moving it does not change kubeconfig. In narrow terminals the user appears beside the API information below the list.

- Press **/** to filter by cluster, namespace, user, context name or API address. You can also search for `current` or `demo`. **Enter** applies the filter. **Esc** clears it and restores the original selection.
- Check the highlighted API address. Press **d** for the full context name, API address and kubeconfig references. Press **Esc** to return to the list.
- Press **Enter** on a context to start read-only inspection. Choose **Try the offline demo** for local fixtures. **Esc** exits the unfiltered picker.

If no contexts are available, configure kubeconfig and select **Reload kubeconfig**, or use the offline demo.

A spinner shows the current discovery step in the guided UI and interactive text output. **Esc** cancels a guided read. Redirected output and JSON stay free of progress messages.

**Cluster overview** and `rhai status` show platform health, capacity and the current installation. A known installation shows its product, manager and control-plane status. **Needs attention** means a reported phase is unhealthy. **Not verified** means the evidence is incomplete. If the owner is unclear, choose **View ownership records**. **No installation detected** means discovery completed without finding installation records.

Press **d** on the overview to open the first details screen for the selected cluster.

- **View installation details** shows the product, operator version, manager, verified operator namespace and control-plane phases. Choose **View managed resources** to see the resource names grouped by type.
- **View cluster details** shows the API endpoint, cluster identity and node capacity. Choose **View technical diagnostics** for reason codes and supporting evidence, or run `rhai status --verbose`.
- **Installation readiness** opens directly on a fresh target. A confirmed missing prerequisite puts **Resolve prerequisites** first. Use **Refresh checks** there to return to the updated assessment. For an existing installation, open **View installation prerequisites** from **View cluster details**. It explains fresh-install eligibility, passed checks and preview limitations.

An existing installation can be **Ready** while a second installation is **Blocked**. JSON reports these separately in `installation.readiness` and `eligibility`.

Use **PgUp** or **PgDn** to scroll and **Esc** to return to the original action. **Refresh status** and **Retry checks** repeat discovery on the selected context. **Choose another cluster** returns to the picker.

```bash
rhai status
rhai status --context NAME --verbose
rhai status --context NAME --format json
```

The CLI uses the current context unless you specify one. It reads the API server version, API groups and node status. **Workers** counts Ready nodes out of all nodes labeled `node-role.kubernetes.io/worker`. Without that label, **Nodes** covers the whole cluster. **Allocatable** totals CPU and memory across Ready, uncordoned Linux amd64 nodes, including any qualifying control-plane nodes. Existing workloads can already be using this capacity. On OpenShift the identity comes from `ClusterVersion/version.spec.clusterID`. On native Kubernetes it comes from the UID of the existing `kube-system` namespace. An inaccessible OpenShift identity blocks discovery.

When a single OLM Subscription matches its installed ClusterServiceVersion (CSV), the summary shows the operator version and manager. **Ready** requires a succeeded CSV and one Ready DataScienceCluster (DSC) and DSCInitialization (DSCI) each. Missing or ambiguous evidence leaves readiness unknown in JSON. This check does not verify serving workloads. OpenShift can report both availability and a failure through ClusterVersion.

Choose **View cluster warnings** to see the impact and recommended action for each finding. Use **←** and **→** to switch warnings. **d** shows the OpenShift reason codes, the operator requirement and the last condition change in UTC when available. **Esc** returns to the explanation, then to the overview. Refresh keeps the same warning selected if it is still reported. A matching ClusterVersion failure appears in the operator's technical details. Unrelated failures appear separately.

**Copy diagnostic command** copies the command for the displayed finding on terminals that support OSC 52. If clipboard access is unavailable, choose **Print command and exit** to print it at the shell. Both actions preserve the inspected context and leave execution to you. Run `rhai status --verbose` for all findings, technical evidence and diagnostic commands.

**Warning** indicates a cluster issue. **Blocked** identifies a confirmed installation obstacle. **Not verified** means that the preview lacks enough evidence to assess the requirement. **Ready** on an existing installation describes its observed control plane. A fresh install gets **Ready** only after passing the supplied product checks.

When ClusterVersion reports a failure or a product requires specific OpenShift operators, discovery lists ClusterOperators. An unavailable or degraded operator blocks installation only when explicitly required by the selected product. If the CLI lacks permission to list operators, it retains the platform warning and explains the missing access. When a required operator cannot be verified, discovery remains inconclusive.

Use `--verbose` for the full target identity and evidence. JSON preserves raw resource quantities, worker counts and individual blockers. The `installation` object contains the observed installation phases. The `operatorWarnings` array holds per-operator findings separately from `blockers`. Each entry includes `lastTransitionTime` when the operator reports it. Its `requirement` field is `unknown` until the CLI has a matching product qualification. With that qualification it is `required` or `optional`.

Discovery requires cluster-wide list access to nodes, ConfigMaps and Helm Secret metadata. It requests metadata only for ConfigMaps and Helm Secrets. Kubernetes still requires list permission on the underlying resources. It also checks advertised DSC, DSCI and OLM Subscription and ClusterServiceVersion APIs. Known RHOAI installations, likely Helm name conflicts and partial installer records block a fresh install. No resources are written. There is no automatic fallback to fixtures.

| JSON `eligibility` | Meaning | Status exit |
| --- | --- | --- |
| `unknown` | Discovery failed. Check the selected context, access or API availability. | 1 |
| `blocked` | Inspection succeeded and found a conflict or unmet requirement. | 0 |
| `incomplete` | No known blocker, but product checks remain outstanding. | 0 |
| `eligible` | All checks for the supplied qualification passed. Reserved for verified product inputs. | 0 |

Check `eligibility` and `blockers` before proceeding. A successful read alone cannot authorize installation. The [first RHAI Inference targets](https://github.com/red-hat-data-services/rhai-install/issues/42#issuecomment-7838418265) are OpenShift 4.22 and native Kind/Kubernetes. This build cannot confirm product eligibility until [#44](https://github.com/red-hat-data-services/rhai-install/issues/44) supplies pinned platforms, required APIs, permissions, ownership and provider contracts. A missing customer-owned OLM provider must be resolved by an administrator. Discovery never creates a Subscription.

Live execution remains disabled. Saved reviews include the cluster identity and discovery results. `rhai version`, help and the demo work without a cluster. Redact cluster IDs, endpoints, names and namespaces before sharing output.

### Preview a fresh Inference install

From the repository root, run the combined checks against local test fixtures without a cluster.

```bash
go -C cmd/rhai test -count=1 -v ./internal/core ./internal/live ./internal/cli -run 'TestPlatforms|TestInference|TestLiveModeIsolation'
```

To try the guided rehearsal with synthetic observations, run the following command in a terminal. Choose **demo-kind** or **demo-ocp**, then **Select feature bundles**, **Review proposed installation** and **Save review and exit**. Press **Enter** to save the suggested timestamped JSON file in the current directory, or **Ctrl+U** to clear the field and enter another path. Existing files are never overwritten. The example versions and capacities exercise the picker and have no qualification status.

```bash
go -C cmd/rhai run . --demo install --product rhai-inference --dry-run
```

For a scripted rehearsal, run each command separately. Both return **1** with an incomplete review. Use new filenames on each run.

```bash
rhai --demo install --product rhai-inference --dry-run --context demo-kind --output kind.json
rhai --demo install --product rhai-inference --dry-run --context demo-ocp --output ocp.json
```

**Guided test installation** is available on a clean, eligible OpenShift 4.22 test cluster with the [pinned reference inputs](packaging/reference.md). Launch `rhai`, choose the target, then choose **Review and install**. Discovery verifies the pinned test packages. Review rechecks the target and renders the inventory without making changes. Use **Change feature bundles** to edit the default selection.

On **Confirm installation**, check the API server, cluster ID and shared resources. Choose **View resource inventory** or press **d** for the full target identity, resource list and approval digest. **Back** is selected by default. Select **Confirm and install** to authorize the unsigned test deployment. The TUI rechecks the target and plan, shows each stage and waits for model readiness. A failed or interrupted run can leave partial resources. No automatic rollback or prediction request is performed.

The product preview and saved JSON reviews remain non-executable. A cluster warning can block the test installation. Check the warning and refresh after resolving it.

When discovery finds a deployed KServe Helm record in `rhai-inference`, it can read the marked `rhai-models/opt-125m` InferenceService. The overview and `rhai status` show its Ready condition (`referenceModel` in JSON). A missing or unreadable model omits that observation. Ownership remains unverified and fresh installation stays blocked.

For a read-only run against a real cluster, replace `NAME` with an explicit kubeconfig context. Fresh targets open directly on **Installation readiness**.

```bash
rhai status --context NAME --format json
rhai install --context NAME --dry-run
rhai install --context NAME --dry-run --format json --output review.json
```

The preview follows the [proposed CPU path](https://github.com/red-hat-data-services/rhai-install/pull/63) for `rhai-inference` and its default `inference-serving` bundle. It proposes direct Helm, checks for reusable providers and uses HTTPRoute for serving. Discovery reads resource names and scopes from the advertised cert-manager and Gateway API v1 discovery endpoints. An API being served does not establish readiness, permission to use it or ownership. The preview never provisions a provider or creates a Subscription.

Choose **Resolve prerequisites** to see what needs administrator action first. **!** marks a missing or blocked prerequisite, **+** a proposed change and **○** a pending check. **✓** marks completed checks and **✗** marks failures. Press **d** for technical details and **Esc** to return to the summary.

If no GatewayClass exists, choose **View GatewayClass setup instructions**. If a class exists without current acceptance, choose **Check GatewayClass acceptance**. The CLI shows a read-only verification command for the selected context. An administrator manages the class outside the CLI. For OpenShift 4.22, follow [Configuring Gateway API](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/ingress_and_load_balancing/configuring-gateway-api). After the class is accepted, return and select **Refresh checks**. Use `rhai status --verbose` for guidance in text mode.

Discovery lists labeled Deployments across namespaces for the cert-manager controller, webhook and CA injector. A matching set requires current availability in one namespace. Discovery then checks ready EndpointSlices for the standard `cert-manager-webhook` Service. Custom names or labels can leave detection incomplete. Verify the version, ownership and issuer before reuse.

For Gateway API v1, the CLI lists GatewayClasses and checks accepted classes against Gateways across namespaces. A candidate needs current Accepted and Programmed conditions, an address and a ready HTTPRoute listener with resolved references. OpenShift requires HTTPS and a certificate reference. The administrator must still verify the selected owner, hostname, DNS, route access and actual TLS connectivity. Discovery makes no request to the endpoint.

If the cert-manager API group, matching deployments, known cert-manager Helm records and residual cert-manager CRDs are absent, the review automatically proposes the shared cert-manager chart and CRDs before KServe. Try this on `demo-ocp`. On `demo-kind`, inspect the existing provider candidate. Refreshing discovery rebuilds the proposal. Partial installations or denied reads never trigger this suggestion. A proposal grants no permission to install. Verified artifacts, ownership checks, an issuer binding and explicit approval covering the shared provider are still required.

Choose **Change feature bundles** on an eligible test target or **Select feature bundles** in preview mode. Inference Serving starts selected. Focus the bundle and press **Space** or **Enter** to toggle it. Select at least one bundle to continue to review. Inference Serving is the only installable bundle today. It includes KServe and the CPU runtime. Models as a Service (MaaS) is listed for visibility and cannot be selected.

Run `rhai bundles` to inspect the catalog without contacting a cluster. Add `--format json` for component IDs. Use `rhai install --context NAME --enable inference-serving` for a read-only preview. The same selection works with `--dry-run`, the private reference installer and the Inference demo. An explicit selection and the same default selection produce identical reviews.

Shared prerequisites appear separately. Press **d** to inspect the underlying components, including KServe, installation order and source. Choose **View resource and image inventory** for a summary by scope and image use. Press **d** there for ownership, permissions and image digests. **Enter** returns to the proposal by default. Use `--verbose` for detailed text output. Saving the review ends the session without changing the cluster.

When a proposal is available, status and dry-run JSON include `readiness.state`, `readiness.checks` and `readiness.nextAction`. A confirmed missing or blocked external prerequisite makes the proposed path `blocked` while general cluster eligibility and release verification can remain `incomplete`. This still permits a non-executable review. The initial checks distinguish missing dependencies, proposed provisioning and unverified reuse. With one accepted GatewayClass and no Gateways, the review proposes a namespaced Gateway. Existing or ambiguous Gateways require verification. Class, controller, DNS and endpoint credentials stay external. No GatewayClass is created.

A successful status read exits 0 even when eligibility is incomplete. The install preview **exits 1** until verified release inputs are available. JSON includes the inspection and, when discovery succeeds without a known conflict, the proposed order and missing checks under `preview`. A failed read or existing installation suppresses that proposal. The [embedded proposal](internal/core/inference-proposal.json) keeps the default CPU graph from #63 at `4861af8`. The prototype changes the selection policy from required to default. The deployment graph omits MaaS and alternate endpoints. The inventory lists example resource kinds, scopes, expected owners and permissions for review. It includes source image references for installation and model startup. Chart slots remain unresolved until packaging supplies artifacts. Exact target matching, rendered resources, authorization checks and comparison with a qualified Helm deployment remain pending.

With explicit `--dry-run`, `--output FILE` saves the same JSON as `--format json` to a new private file. Compare `preview.reviewDigest` across runs to detect changes to the proposal, cluster identity, platform versions, capacity or observed provider APIs. Context aliases are ignored. The review has `executable: false`, contains no approval digest and cannot be applied. Inspect `result` for `incomplete` versus `blocked`. A blocked attempt creates no review file. Live `--yes`, custom bundle selections and `apply` remain unavailable.

For source-based Helm packages, repeatable renders and separate permission checks, see [Offline RHAI Inference packages](packaging/README.md).

## Rehearse Helm installation offline

Run `rhai --demo install --product rhai-inference` in a terminal. Choose a fixture and review the proposal. **Back** is selected by default. Explicitly approve the simulation to continue. For a scripted run, use a fresh state directory and replace `RUN_ID` with the ID printed by install or status.

```bash
export RHAI_MOCK_STATE="$(mktemp -d)/state.json"
rhai --demo install --product rhai-inference --context demo-ocp --yes
rhai --demo status --context demo-ocp
rhai --demo resume --context demo-ocp --run RUN_ID
```

The OpenShift fixture assumes an accepted GatewayClass and rehearses cert-manager, an issuer, an HTTPS Gateway, KServe and the CPU runtime. The Kind fixture reuses existing providers and rehearses only KServe and the runtime. The Helm SDK uses example charts, in-memory releases and a fake Kubernetes client. Only local checkpoints persist. No cluster resources or CRDs are installed.

Inspect an individual run with `rhai --demo status --context demo-ocp --run RUN_ID`. After an interruption, use the resume command shown by status. A committed simulation reports `verification: postCommitPending` until the second prediction. After commit, run resume once more in a separate invocation to repeat the synthetic prediction and reach `verified`. Readiness, image checks and prediction results use fixtures. Product installation still requires verified release inputs. Adding `--dry-run` produces an incomplete review only.

## Install and verify the CLI

Run `rhai --demo` to choose a simulated cluster. The demo never reads kubeconfig or contacts a cluster. It uses the same local fixture state across runs unless you choose a different `RHAI_MOCK_STATE` path.

Use `--demo` in scripts and saved commands to keep them offline. You can place the flag before or after a command.

### Try the CLI without installing it

With Go 1.26 or later, run the guided demo from any directory. Go resolves `@main` on each run and caches dependencies and build outputs.

```bash
go run github.com/red-hat-data-services/rhai-install/cmd/rhai@main --demo
```

Pass commands and flags after the module path. This example previews an install with fresh fixtures so earlier runs cannot affect the result.

```bash
RHAI_MOCK_STATE="$(mktemp -d)/state.json" \
  go run github.com/red-hat-data-services/rhai-install/cmd/rhai@main --demo install \
  --context demo-direct --release 3.7.1 --dry-run
```

To try a PR, replace `@main` with `@` followed by its commit SHA. Both `go run` and `go install` accept a commit or a published version.

### Reproduce the original demo

The CLI will keep its local demo as live cluster support is added. There is no separate release for the original mock. To replay the guided demo from before the installer core refactor, run the pinned commit with fresh local state.

```bash
RHAI_MOCK_STATE="$(mktemp -d)/state.json" \
  go run github.com/red-hat-data-services/rhai-install/cmd/rhai@4d2a6117346d
```

### Install with Go

Use `go install` with Go 1.26 or later to keep `rhai` on your `PATH`. Rerun the install command to update the binary.

```bash
go install github.com/red-hat-data-services/rhai-install/cmd/rhai@main
bin="$(go env GOBIN)"
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
rhai version --format json
```

Development builds identify the revision as `dev-<short-commit>` when available. A tagged Go module download can report the version without a commit. Packaged builds include the full commit and target platform. Include the version output with feedback.

### Download a build without Go

For a trusted PR or `main` revision, open its **CLI builds** run in [GitHub Actions](https://github.com/red-hat-data-services/rhai-install/actions/workflows/cli-build.yml). Download and unzip the `rhai-dev-<short-commit>` artifact. Preview artifacts are retained for 14 days. Tagged builds appear on [GitHub Releases](https://github.com/red-hat-data-services/rhai-install/releases).

Choose `darwin` for macOS or `linux` for Linux and `arm64` for Apple silicon or ARM64, `amd64` for Intel or AMD x86-64. From a clean directory containing the chosen archive and `checksums.txt`, verify and install it. This example selects macOS on Apple silicon.

```bash
archive="$(echo rhai_*_darwin_arm64.tar.gz)"
grep -F "  $archive" checksums.txt | shasum -a 256 -c - &&
  tar -xzf "$archive" rhai &&
  mkdir -p "$HOME/.local/bin" &&
  install -m 755 rhai "$HOME/.local/bin/rhai"
export PATH="$HOME/.local/bin:$PATH"
rhai version
```

### Build from a checkout

Run these targets from the repository root or `cmd/rhai`.

| Target | Result |
| --- | --- |
| `make build` | Builds the native executable at `cmd/rhai/bin/rhai`. |
| `make install` | Installs the checkout using Go's configured binary directory. |
| `make snapshot` | Replaces `cmd/rhai/dist/` with local archives and SHA-256 checksums. Requires GoReleaser v2 (CI uses v2.20.6) and a Git checkout. Publishes nothing. |

### Release a CLI version

The CLI is a nested Go module. Its Git tag includes the directory prefix, for example `cmd/rhai/v0.1.0-alpha.1`. Push a tag only on the reviewed commit intended for publication. The [CLI builds workflow](../../.github/workflows/cli-build.yml) tests and packages that commit, verifies the archives and runs the Linux AMD64 binary before publishing the same files with generated release notes. Tags ending in `-alpha.N`, `-beta.N` or `-rc.N` produce GitHub prereleases. Plain `vX.Y.Z` versions produce regular releases. The current module path supports major versions 0 and 1.

## Run from the repository root

Build with Go 1.26 or later and run from a terminal. Use an isolated state file to start each rehearsal with fresh fixtures.

```bash
demo_dir="$(mktemp -d)"
export RHAI_MOCK_STATE="$demo_dir/state.json"
go -C cmd/rhai build -o "$demo_dir/rhai" .
export PATH="$demo_dir:$PATH"
rhai --demo
```

The Go module, executable source, internal packages, tests, and this guide live under `cmd/rhai`. Run `make test` from the repository root to test the mock, `make lint` to lint it, and `make fmt` to format it. Lint runs the standard golangci-lint checks — including go vet — and fails on unformatted code; its configuration lives in `cmd/rhai/.golangci.yml`. The `cmd/rhai` Makefile pins the golangci-lint version and runs it through `go run`, so no separate installation is required; the first run downloads the tool and its dependencies. The examples below assume `rhai` is on your `PATH`. With redirected stdin or stdout, use explicit options and `--format json` for automation.

Use a new path in `RHAI_MOCK_STATE` to reset the fixtures. Without it, the mock stores state in `rhai-mock/state.json` under your user cache directory. It stores the latest run per context. Use new destinations for all files and directories except [saved plans](#review-and-apply-a-saved-plan), which can replace a verified mock plan. If a process is killed during a state update and leaves a `.lock` file, use a fresh state path for the next rehearsal.

The TUI opens directly on **Choose a demo cluster**. Use the arrow keys to highlight a fixture, check its API address, and press **Enter** to see the actions for that cluster. Press **Esc** or choose **Switch cluster** to return to the list with the previous cluster highlighted. Use `rhai --demo --context demo-helm` to skip the picker.

Press **f** on the initial list to prepare an image inventory or inspect a saved support bundle without selecting a cluster. To collect a new support bundle, select the source cluster first. Both interfaces validate the complete gzip stream and expect a single `evidence.json` entry in a regular archive file. The mock limits the JSON to 64 KiB and the archive to 128 KiB before and after decompression. Text views escape control characters. JSON output preserves the original field values.

The welcome header shows **Local demo · No cluster connected**. At 80×24 it pairs the RHAI wordmark with a 19×7 red fedora. At 66×22 the fedora shrinks, and at 60×18 the header keeps only the compact fedora and product information. Smaller panes and monochrome sessions use text alone. The header adds a blank row above the artwork when space permits. Short terminals scroll through the 13 fixtures with the focused row in view.

Bubble Tea displays the embedded [Red Hat artwork](https://www.redhat.com/rhdc/managed-files/Logo-Red_Hat-Hat_icon-Standard-RGB.svg) on terminals with Kitty graphics, iTerm2 inline images, or Sixel. Other color terminals, including PyCharm, use Unicode blocks. Choosing a cluster or opening file tools hides the artwork for the rest of the session. Starting with `--context` skips the artwork. Set `NO_COLOR=1` for monochrome mode.

After selection, **Cluster actions** shows the selected fixture and its installation state. The same highlighted row and **>** marker follow you through release selection, bundle selection, and review. Wider panes show action descriptions. Short panes reduce the header to keep the plan digest and controls visible.

## Get help in the terminal

Run `rhai --help` to see commands grouped by task without opening the TUI. `rhai -h` and `rhai help` show the same overview.

For a single command, `rhai help install`, `rhai install --help`, and `rhai install -h` show the same usage, options, and defaults. Lifecycle help groups common options, automation, advanced choices and disconnected environments. Each command lists its own flags. Shell completion suggests fixture contexts, release versions, bundles, installation IDs and run IDs from local metadata.

```bash
rhai help bundles
rhai support collect -h
```

In the TUI, press **?** to see shortcuts for the current screen and **Esc** to close help.

## Choose a cluster and action

| Cluster state | Try it | Available actions |
| --- | --- | --- |
| Empty | `rhai --demo --context demo-direct` | Start installation or review prerequisites |
| Empty GitOps demo | `rhai --demo --context demo-gitops` | Prepare GitOps stages for a new installation |
| Managed installation | `rhai --demo --context demo-helm` | Manage feature bundles at the installed version or upgrade to an available release |
| Managed by Argo CD | `rhai --demo --context demo-argocd` | Prepare bundle changes or an upgrade as GitOps stages |
| Provider blocked | `rhai --demo --context demo-openshell-denied` or `rhai --demo --context demo-openshell-incompatible` | Review prerequisites and retry discovery after administrator action |
| Upgrade through OLM first | `rhai --demo --context demo-olm-earlier` | Read why the existing OLM upgrade path is required |
| Qualified OLM source | `rhai --demo --context demo-olm` | Convert the manager while retaining workloads |
| Unqualified workload | `rhai --demo --context demo-olm-drift` | Inspect a digest mismatch that blocks conversion |
| Expired return period | `rhai --demo --context demo-return-expired` | Inspect why return is unavailable |
| Standalone Helm | `rhai --demo --context demo-openshell` | Review OpenShell adoption |
| Interrupted handoff | `rhai --demo --context demo-olm-rollback` | Review resume or rollback |
| Verified and paused | Run the paused conversion below, then `rhai --demo --context demo-olm` | Review commit, rollback, or another verification |

Each cluster also offers status, diagnostics, and **Switch cluster**. If you start `rhai --demo install` on an installed cluster, choose **Manage feature bundles** to stay on the installed version or choose a supported upgrade or handoff. When the installed version is current, the upgrade action disappears. If you start `rhai --demo upgrade` on an empty cluster, choose **Start installation**. Changing tasks starts a fresh request for the selected cluster and clears previous flags, file destinations, and provider consent. Preview-only requests stay read-only. Each change or recovery action requires review before it updates the fixture.

Use `rhai --demo status --context demo-helm --format json` to inspect `capabilities.availableActions`, `recommendedAction`, `upgradeTargets`, `conversionTargets`, `returnToOLM`, `upToDate`, and any `blocker`. The top-level `nextCommands` array pairs action IDs with executable commands. For example, `configure` opens cluster actions with `rhai --demo --context demo-helm`. These describe the current fixture snapshot. The planner rechecks state before a change. The TUI also offers **Switch cluster** and hides recovery writes in preview mode.

Recovery review identifies the cluster, run, and effect of the action. **Back** is selected by default. Press **d** for the full status and recovery evidence. After applying a plan, the mock replays the recorded steps. Press **Enter** to skip to the result.

Status shows the product version and management method. Press **d** in status or plan review to show the installation ID, or run `rhai --demo status --context demo-helm --verbose`. New mock installations use `rhoai-default`. Existing installations keep their ID through upgrades. For automation, read `installation.id` from `rhai --demo status --format json` and pass it to `--installation` when needed.

Unattended commands keep the requested operation and report a conflict if the cluster state prevents it.

## Choose a release and feature bundles

The CLI build shown by `rhai version` is versioned separately from the OpenShift AI product. Product versions, upgrade paths, bundle policies, and provider availability are illustrative. They do not establish release support.

| OpenShift AI fixture | Role | Feature bundles |
| --- | --- | --- |
| `3.7.1` | Latest patch, first choice for a new installation | 18, including **Agent Ops** and **Agent sandboxing with OpenShell** |
| `3.7.0` | GA, first target for both handoffs | The same 18, including both OpenShell bundles |
| `3.7.0-ea.1` | Early Access | 16, without the two OpenShell bundles |
| `3.6.0` | Earlier OLM or standalone Helm installation | Source only, absent from the release picker |

A guided installation opens the bundle picker at the latest qualified patch. Use **Esc** to choose a different release. A single eligible Helm patch or OLM conversion goes straight to review. Standalone Helm adoption asks for an explicit target. For automation, pin the release for installs, conversions and product upgrades. The release picker shows the number of bundles in each eligible release. `rhai --demo bundles` defaults to `3.7.1`. Use `rhai --demo bundles --release 3.7.0 --format json` to inspect the [product composition](../../docs/architecture/product-composition-and-release-metadata.md). The future `3.8.0` examples in the [CLI walkthrough](../../docs/cli/cli-walkthrough.md) are design scenarios only.

A fresh install preselects `data-science-workspaces`, `model-registry-catalog`, and `model-serving`. Upgrades retain the requested selection. A config file can replace the selection with `featureBundles`, including `featureBundles: []` to start with only the foundation.

When editing an installation, the picker groups installed and available bundles. A blocked bundle appears under **Requires attention** with a reason. The `+N −N` counts include dependencies. Unchecking a bundle that another selection still requires keeps it in the effective plan. If the installation already matches the plan, review shows the installed release once. You can save a newly created plan, but there is nothing to apply.

Press **/** to filter clusters or bundles. **Enter** accepts the filter and **Esc** clears it. On the initial cluster picker, **Esc** exits when there is no filter. On the install bundle picker, **Esc** takes you to release selection when the footer says **Esc Release**. **Space** toggles a bundle. The picker marks selections with `[x]`, automatic dependencies with `[+]`, and unavailable choices with `[-]`. The list shows how many rows remain above and below the visible range. Filtering preserves selections and counts the selected bundles outside the filter. The lower panel explains only the highlighted bundle. Preview the plan to see all dependencies and shared providers.

Search by bundle ID, display name, or component. For example, type **/openshell** and press **Enter**. Both **Agent Ops** and **Agent sandboxing with OpenShell** use OpenShell. The CLI uses the same case-insensitive search.

```bash
rhai --demo bundles --filter openshell
rhai --demo bundles --filter "Agent Ops" --format json
```

## Install and upgrade

Run these commands from the repository root to rehearse the original two-bundle mock. It uses a single installation. The [Product and feature bundle pilot](../../docs/pilot-proposal.md#selected-pilot-bundles) requires three product and bundle pairs and [installation isolation](../../docs/pilot-proposal.md#check-installation-isolation). The [selection file](examples/two-bundle-pilot.yaml) requests Model serving and Agent Ops from the full catalog and explicitly allows installation of the missing Agent Sandbox provider in the fixture. The patch updates KServe and retains the rest of the selection.

```bash
rhai --demo bundles
rhai --demo install --context demo-direct --release 3.7.0 --config cmd/rhai/examples/two-bundle-pilot.yaml
rhai --demo upgrade --context demo-direct --release 3.7.1
```

For the original KServe example with Model serving and Optimized inference, use [`kserve.yaml`](examples/kserve.yaml) instead. It requires no Agent Sandbox provisioning.

Omit `--config` to explore the full picker. Model serving is already checked. For the two-bundle selection, also check Agent Ops and clear the other defaults. When prompted on `demo-direct`, choose **Add Agent Sandbox to the plan** to match the example. The footer shows whether **Enter** opens review, prints a preview or saves it to a file. At review, press **d** for details and select the action naming your fixture to approve its digest. Press **Esc** or select **Back** to revise the selection before approval. In a short terminal, use **PgUp** and **PgDn** to scroll long details. Start on `demo-helm` to rehearse an upgrade with an installation already in place.

## Review and apply a saved plan

From guided review, choose **Edit options** to revise the plan. Press **Esc** in the release, deployer or unfiltered bundle picker to cancel the edit. Press **Esc** again to return to the original review. Changing release keeps compatible bundles, the deployer and the pause setting. If any selections are unavailable, the picker names them and defaults to **Keep current release**. Choose **Continue without unavailable bundles** to drop those selections.

**Manage feature bundles** keeps the installed release. Use **Upgrade installation** to change versions. Choose **Save plan** and a new JSON file to exit without applying or rendering. The CLI prints the digest and a command to reopen that exact plan. With `--format json`, the `nextAction` command uses `$APPROVED_PLAN_DIGEST` for independent approval. For GitOps, replace the example `--render-to ./gitops` destination with a new directory of your choice. A saved plan is read-only during approval.

Use a fresh state path or a fixture that still has no installation. Use `--dry-run` to print a preview. On install, conversion and upgrade, `--output FILE` implies `--dry-run` and saves the same JSON plan for review. This works for direct and Argo CD plans. You can still specify both flags. Use separate paths for `--output` and `--save-config`. If **Save plan** encounters an existing file, you can edit the selection and retry with a new path. Both exports use the final reviewed selection. In a path field, move with **←** and **→** or jump to the start and end with **Home** and **End**. Paste inserts text at the cursor.

The saved plan determines what `rhai --demo apply PLAN` does after approval. Direct plans update local fixture state. Argo CD plans write `stage-preview.json` in a new directory. See the [execution modes](../../docs/cli/cli-automation-and-recovery.md#choose-how-to-run-an-operation).

```bash
rhai --demo install --context demo-direct --release 3.7.0 \
  --config cmd/rhai/examples/two-bundle-pilot.yaml --output ./install-plan.json
rhai --demo apply ./install-plan.json --context demo-direct
rhai --demo status --context demo-direct --format json
```

For unattended mock apply, supply `--approved-digest` with the independently approved digest. Direct apply also checks fixture identity and state. Unattended GitOps rendering in the mock requires both `--approved-digest` and `--render-to DIR`. It writes a local preview only. The [proposed live interface](../../docs/cli/cli-interface.md#rhai-apply) renders before Git review and uses `--stage` for administrator or CI steps. The mock does not implement `--stage`.

An empty `demo-gitops` fixture defaults to Argo CD. To rehearse a direct install there, choose **Edit options** → **Change deployer** at review or pass `--deployer direct`. Subsequent upgrades follow the installed owner. For a GitOps rehearsal, run the following commands and check the output directory on the review screen before confirming. Rendering writes a synthetic stage description with `deployable: false` and leaves the fixture unchanged.

```bash
rhai --demo install --context demo-gitops --release 3.7.1 --output ./gitops-plan.json
rhai --demo apply ./gitops-plan.json
```

Select **Choose GitOps directory**, enter a new path such as `./gitops`, then check the destination before selecting **Render GitOps stages**. Press **Esc** during path entry to cancel without writing files. Use **Change GitOps directory** to correct the path before rendering. If the destination already exists or cannot be written, edit the path and confirm again. The plan and digest stay the same. A rejected directory leaves `--save-config` pending, so you can still edit the plan before retrying or saving. To skip the picker, run `rhai --demo apply ./gitops-plan.json --render-to ./gitops`.

Treat a plan file as the output of one preview. When reusing a path, the mock invalidates the previous verified mock plan before preflight. If planning blocks, discard the old approval. Use a separate path for each concurrent preview. The mock rejects unrelated files and never replaces a GitOps stage directory. A usage error leaves the previous file intact. In the guided picker, cancelling or switching tasks before preflight preserves the old file. A request for `--output FILE` exits with status 1 if the session ends without saving a new plan there. Applying an approved empty plan returns `result: no-op` with the reviewed digest, preserves the previous run and creates no GitOps directory.

If another writer changes the file during invalidation, the mock tries to restore the displaced file without overwriting newer output. If restoration fails, `OUTPUT_CONFLICT` identifies the preserved `.rhai-plan-*` file in the same directory. Inspect both files before retrying with a fresh path.

The mock reads older pilot state using the new product versions. You can resume or roll back an existing run. Regenerate and review saved plans that reference retired pilot versions before applying them.

## Rehearse OLM handoff and recovery

The mock rehearses the proposal in [ADR 0005](../../docs/adr/0005-same-minor-olm-helm-conversion.md). Commands, dates and versions are illustrative. Use fresh state for this exercise. Older combined handoff plans must be regenerated. Existing journals remain recoverable. For older state, the mock can identify the original conversion from a matching committed journal. An already paused reverse handoff keeps its own run ID and approved digest. Regenerate any unexecuted reverse plan that lacks `conversionRunId` before seeking approval.

1. Inspect `demo-olm-earlier`. Reaching the transition version requires an upgrade through OLM outside the installer. Switch to `demo-olm` to start from that baseline.
2. Choose **Convert OLM to Helm** and confirm the qualified target. This example accepts only the exact `3.7.0` pair and the installed Model serving selection. Press **d** to compare retained component identities and digests. The preview identifies the mock variant and promotion in JSON. `demo-olm-drift` demonstrates why a version match alone is insufficient.
3. Review the pause and return conditions. Before commit, choose rollback to restore the original manager or commit to open a separate return window.

```bash
rhai --demo status --context demo-olm-earlier
rhai --demo convert --context demo-olm --release 3.7.0 --pause
rhai --demo status --context demo-olm
rhai --demo commit --context demo-olm --run mig-demo-01
```

After commit, compare two previews. **Roll back to OLM** creates a new plan that restores the pinned manager. The Helm patch changes KServe and ends return eligibility when it starts. Reads, previews and applied no-ops keep it open. The other limit is the fixture support end on 2027-06-01. The mock uses a fixed date of 2027-01-01 for the eligible source and the support end date for the expired fixture.

```bash
rhai --demo status --context demo-olm --format json
rhai --demo rollback --context demo-olm --run mig-demo-01 --dry-run
rhai --demo upgrade --context demo-olm --release 3.7.1 --dry-run
```

Before commit, `rhai --demo rollback` reverses the pending run. After conversion commits, the same command prepares a separate reverse handoff with its own digest. Check the original conversion run ID and installation at review. JSON previews identify the original run in `conversionRunId`. An unattended request to roll back the original run cannot authorize that new plan. Use the conversion run ID from status and have the new digest approved independently.

```bash
rhai --demo rollback --context demo-olm --run mig-demo-01 --output restore.json
rhai --demo apply restore.json --context demo-olm --approved-digest "$APPROVED_PLAN_DIGEST"
```

To complete the round trip interactively from the same committed baseline, run `rhai --demo rollback --context demo-olm --run mig-demo-01` and review the new plan. For a later Helm upgrade instead, omit `--dry-run` on the patch and review the warning. Only the direct fixture changes state. Argo CD conversion renders a stage preview. The mock cannot prove fencing, continuity, preservation of live writes or GitOps return.

Run IDs in this example assume fresh fixtures. Use the run ID printed by status after subsequent operations. For a seeded fault, use `rhai --demo doctor --context demo-olm-rollback --run mig-demo-03`. Status shows the failed checkpoint and the available resume and rollback actions. Doctor exits `1` for a recorded run fault or a discovery blocker. For example, `rhai --demo doctor --context demo-openshell-denied` explains which prerequisite requires administrator action. The support bundle includes the reason, affected dependency and next action.

Conversion and upgrade previews with `--format json` include `recoveryClass`, `pauseBeforeCommit` and `rollbackBoundary`. A direct upgrade closes rollback after verification (`automatic-commit`) or waits for a separate decision (`explicit-commit`). The other boundary values are `gitops` for reviewed stage changes and `no-op` for an unchanged plan.

The TUI review shows source and target management, what the handoff preserves, and when commit ends pre-commit rollback. Returning to OLM after commit requires a new plan. For a direct conversion or upgrade, press **p** at review to toggle the pause before commit. After the mock saves the local change, the checklist replays the completed steps. Press **Enter** to skip to the result. A paused run offers commit or rollback. The status screen shows the last committed installation, active target, and observed bundle conditions. A bundle with no fixture observation for that release reads **Unknown**. Platform readiness and workload verification each have their own row.

For a disconnected preview, use [`olm-source.yaml`](testdata/olm-source.yaml) for `--from-olm` and specify a demo mirror with `--registry mirror.demo.invalid`. The mock checks the source release. Use [serving-only.yaml](testdata/serving-only.yaml) for the matching selection. A combined inventory does not qualify a bundle change during conversion. The offline `images` command produces synthetic digest references from the selected catalog release and feature bundles. Support bundle collection and inspection use local mock archives containing fixture metadata. `rhai --demo support analyze FILE` shows the recorded release and planned bundle components when available. Conversion evidence also includes the qualified variant and retained workload versions and digests.

## Preview OpenShell adoption

The guided adoption flow preselects **Agent Ops** (`agent-ops`). The mock also accepts `agent-sandboxing` as a separate selection for existing examples. Both resolve to OpenShell in the mock. The live pilot [defers standalone OpenShell adoption](../../docs/pilot-proposal.md#explicitly-deferred). Selecting both shares one Helm release and one Agent Sandbox provider decision. The release catalog determines which components appear in the plan and image inventory.

This scenario adopts a standalone OpenShell Helm release from `3.6.0` into `3.7.0`. Regenerate and review any saved OpenShell plans from older builds that included a companion. In-progress runs retain their original recovery journal.

```bash
rhai --demo upgrade --context demo-openshell --release 3.7.0 --enable agent-ops
```

The mock simulates Subscription creation. In the [live pilot](../../docs/pilot-proposal.md#test-direct-helm-installation-first), an administrator manages OLM subscriptions.

In the mock, a missing Agent Sandbox provider triggers a guided choice. Select **Add Agent Sandbox to the plan** to add a Subscription and readiness gate to the plan, or **I’ll ask my administrator** to see the prerequisite and retry checks. Use `demo-openshell-reuse` to see automatic reuse under the existing owner, `demo-openshell-denied` to see the permission blocker, and `demo-openshell-incompatible` to see a provider conflict.

To rehearse recovery, add `--pause` and choose rollback after verification. Run `rhai --demo rollback --context NAME --run ID --dry-run --format json` and inspect the `dependencies` array for the Agent Sandbox owner and the `remove` or `retain` action. In `demo-openshell`, rollback restores standalone Helm and removes the Agent Sandbox provider created exclusively for this run. In `demo-openshell-reuse`, the external provider stays in place. The mock models a single installation per fixture. A live run must verify ownership, remaining consumers, and removal permissions before cleanup.

For an unattended preview, pass a config containing the provisioning choice. `--yes` approves the resolved plan and still requires explicit provisioning intent for a missing provider.

```yaml
dependencyProvisioning:
  agent-sandbox-api: allow-install
```

### Recover from a blocked preview

Try `rhai --demo upgrade --context demo-openshell --release 3.7.0 --enable agent-ops --dry-run`. Choose **I’ll ask my administrator** to rehearse a blocked preview.

- **Retry checks** reloads the config and fixture state. A successful retry returns to review or finishes the preview for `--dry-run`.
- **Edit config** opens the file supplied with `--config` using `VISUAL` or `EDITOR`. Use a terminal editor or a command that waits for the editor to close. If neither is available, edit the displayed path externally and retry. The mock keeps picker choices for unchanged fields.
- **Save selection and exit** writes the requested bundles and any explicit provider choice to a new YAML file. The terminal prints a command to reopen it with the same context and preview mode. The blocked command still exits `1`. Reopening runs preflight again and requires a separate review before applying changes.
- **Esc** returns to cluster actions. **d** shows the diagnostic reason and **Ctrl+C** exits without applying changes.

### Review provider access

For a provider installation, press **d** in review or use `--verbose` in the CLI. The plan shows who will create the Subscription, the required permission, the target name and namespace, and the readiness check. An Argo CD preview identifies the mock stage service account `rhai-dependency-provider`. Reusing a provider requires no create permission.

The plan digest covers this access information. Regenerate and review older saved plans that install Agent Sandbox without recording it. Existing recovery journals continue to use their original digests.

## Run the scenario tests

From the repository root, run the [scenario tests](internal/cli/scenarios_test.go) with the rest of the mock suite. Each test starts with a temporary state file and needs no cluster credentials.

```bash
go -C cmd/rhai test -count=1 ./...
go -C cmd/rhai test -v -run TestPilotPreviews ./internal/cli
```

Use the same input files to repeat a scenario manually with a fresh mock state. In the example below, replace the config path with another install selection from the table.

```bash
rhai --demo install --context demo-direct --release 3.7.0 \
  --config cmd/rhai/testdata/agent-ops.yaml --dry-run --format json
```

| Scenario | Input | Expected result |
| --- | --- | --- |
| Foundation only | [foundation.yaml](testdata/foundation.yaml) | The explicit empty selection skips all default bundles. |
| Model serving alone | [serving-only.yaml](testdata/serving-only.yaml) | KServe reuses Gateway API. |
| Agent Ops alone | [agent-ops.yaml](testdata/agent-ops.yaml) | OpenShell requires one Agent Sandbox provider. |
| Combined install | [two-bundle-pilot.yaml](examples/two-bundle-pilot.yaml) | CLI and TUI resolve the same digest. The patch changes KServe only. |
| Provider reuse | [reuse-only.yaml](testdata/reuse-only.yaml) with `upgrade --enable agent-ops --release 3.7.0` | `demo-openshell` blocks. `demo-openshell-reuse` retains the external provider through disablement. |
| Disconnected migration | [olm-source.yaml](testdata/olm-source.yaml) with `--from-olm` | The inventory includes the rollback image. A mirror-based OLM handoff blocks without the source inventory. |

The suite also exercises interrupted runs, plan replacement after a blocked preview, empty plans, and GitOps rendering.

## Prototype scope

The CLI and TUI share a [read-only discovery interface](internal/cli/backend.go) and [inspection results](internal/core/discovery.go). The [live reader](internal/live) has no installer or recovery methods. The [demo backend](internal/mock) supplies synthetic release data, local state, lifecycle simulations and failure scenarios. The demo cannot prove cluster readiness. The [reference executor](internal/reference) uses the Helm SDK on an explicitly approved test target. Signed product release resolution and workload probes remain future work.

## Update the reference

After changing commands, flags, or release catalogs, run the following from the repository root and commit the updated [reference](reference.md).

```bash
go -C cmd/rhai generate ./...
go -C cmd/rhai test ./...
```

The generator reads Cobra help and the local catalog. The tests regenerate the reference in memory and compare it with the committed file.
