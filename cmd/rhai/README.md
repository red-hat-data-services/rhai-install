---
title: RHAI CLI and TUI mock
status: draft
role: runnable prototype guide
---

# RHAI CLI and TUI mock

The [generated command reference](reference.md) lists the mock commands, options, and feature bundles for each release.

## Run from the repository root

Build with Go 1.26 or later and run from a terminal. Use an isolated state file to start each rehearsal with fresh fixtures.

```bash
demo_dir="$(mktemp -d)"
export RHAI_MOCK_STATE="$demo_dir/state.json"
go -C cmd/rhai build -o "$demo_dir/rhai" .
export PATH="$demo_dir:$PATH"
rhai
```

The Go module, executable source, internal packages, tests, and this guide live under `cmd/rhai`. Run `go -C cmd/rhai test ./...` from the repository root to test the mock. The examples below assume `rhai` is on your `PATH`. With redirected stdin or stdout, use explicit options and `--format json` for automation.

Use a new path in `RHAI_MOCK_STATE` to reset the fixtures. Without it, the mock stores state in `rhai-mock/state.json` under your user cache directory. It stores the latest run per context. File outputs require a new destination. If a process is killed during a state update and leaves a `.lock` file, use a fresh state path for the next rehearsal.

The welcome screen uses the full Red Hat OpenShift AI name and identifies `rhai` and the fixture mode beneath it. Choose **Manage a cluster** to see available actions, or start with `rhai --context demo-helm` to open a specific cluster directly. Wide terminals include an explanation alongside each action. The home and cluster menus show a two-tone RHAI wordmark when the heading has room. It disappears on small terminals and during plan review or recovery. Set `NO_COLOR=1` for monochrome mode. The focus marker, checkbox symbols, and status labels convey the same information in either mode.

## Get help in the terminal

Run `rhai --help` to see all top-level commands and global flags without opening the TUI. `rhai -h` and `rhai help` show the same overview.

For a single command, `rhai help install`, `rhai install --help`, and `rhai install -h` show the same usage, options, and defaults. Nested commands work the same way.

```bash
rhai help feature-bundle list
rhai support-bundle collect -h
```

In the TUI, press **?** to see shortcuts for the current screen and **Esc** to close help.

## Choose a cluster and action

| Cluster state | Try it | Available actions |
| --- | --- | --- |
| Empty | `rhai --context demo-direct` | Start installation |
| Managed installation | `rhai --context demo-helm` | Manage feature bundles at the installed version or upgrade to an available release |
| OLM or standalone Helm | `rhai --context demo-olm` or `rhai --context demo-openshell` | Review an OLM handoff or OpenShell adoption |
| Interrupted handoff | `rhai --context demo-olm-rollback` | Review resume or rollback |
| Verified and paused | Run the paused upgrade below, then `rhai --context demo-olm` | Review commit, rollback, or another verification |

Each cluster also offers status, diagnostics, and **Switch cluster**. If you start `rhai install` on an installed cluster, choose **Upgrade or configure installation** to continue with the installed selection. If you start `rhai upgrade` on an empty cluster, choose **Start installation**. Changing tasks starts a fresh request for the selected cluster and clears previous flags, file destinations, and provider consent. Preview-only requests stay read-only. Each change or recovery action requires review before it updates the fixture.

Unattended commands keep the requested operation and report a conflict if the cluster state prevents it.

## Choose a release and feature bundles

| Mock release | Available bundles | Source |
| --- | --- | --- |
| `0.1.0-demo.1`, `0.1.0-demo.2` | Two optional bundles, `model-serving` and `optimized-inference` | [CLI pilot](../../docs/cli/cli-interface.md) and [KServe example in PR #20](https://github.com/red-hat-data-services/rhai-install/pull/20) |
| `3.7.0-ea.1` | 16 illustrative bundles, including `ai-pipelines`, `agentic-ai`, and `model-optimization` | [Product composition](../../docs/architecture/feature-bundles-and-product-composition.md) and [CLI walkthrough](../../docs/cli/cli-walkthrough.md) |
| `3.7.0` | The same 16 plus optional `agent-sandboxing` | [OpenShell adoption in PR #22](https://github.com/red-hat-data-services/rhai-install/pull/22) |

The 3.7 fixtures combine the proposed examples for exploration. A fresh install preselects `data-science-workspaces`, `model-registry-catalog`, and `model-serving`. Upgrades retain the requested selection. A config file can replace the selection with `featureBundles`, including `featureBundles: []` to start with only the foundation. Defaults, support levels, component mappings, and provider availability are illustrative. Use `rhai feature-bundle list --release 3.7.0 --format json` to inspect the bundle metadata.

Press **/** to filter clusters or bundles. **Enter** accepts the filter and **Esc** clears it. **Space** toggles a bundle. The picker marks selected bundles with `[x]` and dependencies with `[+]`. Filtering keeps selections outside the current view.

## Install and upgrade

```bash
rhai feature-bundle list --release 0.1.0-demo.1
rhai install --context demo-direct --release 0.1.0-demo.1
rhai upgrade --context demo-direct --release 0.1.0-demo.2
```

In the picker, press **Space** to select a bundle and **Enter** to preview. Selecting Optimized inference adds Model serving transitively. At review, press **d** for details and select the action naming your fixture to approve its digest. Press **Esc** or select **Back** to revise the selection before approval. In a short terminal, use **PgUp** and **PgDn** to scroll long details. Start on `demo-helm` to rehearse an upgrade with an installation already in place.

## Review and apply a saved plan

Use a fresh state path or a fixture that still has no installation.

```bash
rhai install --context demo-direct --release 0.1.0-demo.1 \
  --enable optimized-inference --dry-run --output ./install-plan.json
rhai apply ./install-plan.json --context demo-direct
rhai status --context demo-direct --format json
```

For unattended apply, supply `--approved-digest` with the digest from the reviewed file. Apply checks the digest and fixture cluster ID and rejects a plan that no longer matches fixture state. For a GitOps rehearsal, preview an install on `demo-gitops` with `--deployer argocd --dry-run --output ./gitops-plan.json`, then use `rhai apply ./gitops-plan.json --output ./gitops`. The stage description is synthetic JSON with `deployable: false`.

## Rehearse OLM handoff and recovery

```bash
rhai upgrade --context demo-olm --release 0.1.0-demo.2 --pause-before-commit
rhai status --context demo-olm
rhai commit --context demo-olm --run mig-demo-01
```

Run IDs in this example assume fresh fixtures. Use the run ID printed by status after subsequent operations. For a seeded fault, use `rhai doctor --context demo-olm-rollback --run mig-demo-03`. Status shows the failed checkpoint and the available resume and rollback actions. Doctor exits `1` when it finds the fault.

The TUI review shows source and target management, what the handoff preserves, and when commit closes the rollback window. For a direct upgrade, press **p** at review to toggle the pause before commit. After the mock saves the local change, the checklist replays the completed steps. Press **Enter** to skip to the result. A paused run offers commit or rollback. The status screen shows the last committed installation, active target, and observed bundle conditions. A bundle with no fixture observation for that release reads **Unknown**. Platform readiness and workload verification each have their own row.

For a disconnected preview, use a local YAML file with `release: "3.6.0"` for `--from-olm` and specify a demo mirror with `--registry mirror.demo.invalid`. The mock checks that the source inventory matches the fixture. The offline `images` command produces synthetic digest references from the selected catalog release and feature bundles. Support bundle collection and inspection use local mock archives containing fixture metadata.

## Preview OpenShell adoption

This scenario rehearses the dependency choice proposed in [PR #23](https://github.com/red-hat-data-services/rhai-install/pull/23).

```bash
rhai upgrade --context demo-openshell --release 3.7.0 --enable agent-sandboxing
```

The missing Agent Sandbox provider triggers a guided choice. Select **Install the required provider** to add a Subscription and readiness gate to the plan, or **Have an administrator install it** to see the prerequisite and retry checks. Use `demo-openshell-reuse` to see automatic reuse under the existing owner, `demo-openshell-denied` to see the permission blocker, and `demo-openshell-incompatible` to see a provider conflict.

For an unattended preview, pass a config containing the provisioning choice. `--yes` approves the resolved plan and still requires explicit provisioning intent for a missing provider.

```yaml
dependencyProvisioning:
  agent-sandbox-api: allow-install
```

## Prototype scope

The executable uses built-in releases and contexts and simulates verification and lifecycle transitions. It has no kubeconfig, Kubernetes, Helm, registry, or Argo CD integration. Release profiles, real RBAC checks, multi-hop upgrades, and customer workload probes remain part of the [design](../../docs/cli/cli-interface.md).

## Update the reference

After changing commands, flags, or release catalogs, run the following from the repository root and commit the updated [reference](reference.md).

```bash
go -C cmd/rhai generate ./...
go -C cmd/rhai test ./...
```

The generator reads Cobra help and the local catalog. The tests regenerate the reference in memory and compare it with the committed file.
