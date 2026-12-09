---
title: OpenShift AI CLI Quickstart
status: draft
date: 2026-12-09
role: illustrative getting started guide
---

# OpenShift AI CLI quickstart

This guide illustrates the proposed `rhai` workflows. Substitute the pilot's actual build, cluster contexts, release versions, and run IDs. The [CLI interface](cli-interface.md) defines commands and output. The [automation and recovery contract](cli-automation-and-recovery.md) defines plan execution. The [TUI proposal](cli-tui.md) and [pilot walkthrough](cli-walkthrough.md) show the screens and complete rehearsals.

## Check the CLI and cluster

Use a pilot CLI build and a configured kubeconfig context.

```bash
rhai version
rhai status
```

`status` uses the current kubeconfig context. If discovery confirms that OpenShift AI is absent, it suggests `rhai install`. Check the context and API server before making changes.

## Install interactively

Run `rhai` in a terminal to open the TUI home, or start the install workflow directly:

```bash
rhai install
```

Choose **OpenShift AI**, confirm the cluster context and API server, and select optional capabilities such as **Model serving**. Core is required. Review the resolved changes and full plan digest, then confirm. Once the platform is ready and elevated installer access has ended, verify the selected workload as a regular user.

## Preview or save a plan

Preview the installation:

```bash
rhai install --context demo-direct --product openshift-ai \
  --version 0.1.0-demo.1 --enable model-serving --dry-run
```

To save a plan for later review, use `--output FILE` as shown in the [CI example](#review-and-apply-in-ci). The [preview modes](cli-automation-and-recovery.md#choose-how-to-run-an-operation) describe text and JSON output and blocked results.

## Upgrade or migrate

Use `rhai status` to identify the installation and its owner. The following examples use illustrative contexts and release versions. For a Helm-managed installation, run:

```bash
rhai upgrade --context demo-direct --version 0.1.0-demo.2
```

For an OLM-managed installation, run:

```bash
rhai migrate --context demo-olm --version 0.1.0-demo.2
```

An `in_place` upgrade and a supported migration pause at `verified`. Review the workload evidence and choose the eligible action shown by status. For example:

```bash
rhai status --context demo-olm --run mig-demo-01
rhai commit --context demo-olm --run mig-demo-01
```

While rollback is available, `rhai status` can instead suggest `rhai rollback --context demo-olm --run mig-demo-01`. An interrupted run may offer `rhai resume` with its context and run ID. Recovery depends on the run's [checkpoint and contract](cli-automation-and-recovery.md#compatibility-and-recovery-contracts).

## Review and apply in CI

Generate a plan with explicit inputs and stop the job if planning fails:

```bash
set -e
rhai install --context demo-direct --product openshift-ai \
  --enable model-serving --version 0.1.0-demo.1 --output install.json
jq . install.json
```

After review, the approval system supplies the recorded digest as an independent protected input. The execution job applies the original plan with that digest:

```bash
rhai apply install.json --approved-digest "$APPROVED_PLAN_DIGEST" --format json
```

For Argo CD, create the plan with `--deployer argocd`, review it, and render it with its independently approved digest:

```bash
rhai install --context demo-direct --product openshift-ai \
  --enable model-serving --version 0.1.0-demo.1 \
  --deployer argocd --output gitops-plan.json
jq . gitops-plan.json
```

After approval:

```bash
rhai render gitops-plan.json --approved-digest "$APPROVED_GITOPS_PLAN_DIGEST" \
  --output ./gitops/
```

Review the generated configuration in Git and sync through Argo CD. See the [saved-plan contract](cli-automation-and-recovery.md#saved-plans-and-ci-workflow) and [GitOps rehearsal](cli-walkthrough.md#gitops-ownership-test).
