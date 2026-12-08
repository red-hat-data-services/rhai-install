# RHAI terminal UI proposal

`rhai tui [--context NAME]` opens a keyboard-driven interface for installing a product, inspecting its owner, or diagnosing a failed operation. These screen designs use the pilot fixtures and illustrate the proposed Go CLI.

[Start at Home](#try-the-terminal-ui) · [Choose a cluster](#choose-a-cluster) · [Choose components](#choose-components) · [Review an install](#review-an-install) · [Diagnose and recover](#diagnose-and-recover) · [Go implementation](#go-implementation)

## Try the terminal UI

```bash
rhai tui
```

![Home screen with Install a product focused. View installation status and Diagnose a problem are the other choices.](images/tui-home.png)

Press **Enter** on **Install a product**. The first picker lists the products available from the release catalog. Choose **OpenShift AI** for this rehearsal. Opening the UI and browsing the pickers are read-only. From Home, **Esc** returns to the shell.

## Choose a cluster

![OpenShift AI cluster picker. The cursor highlights demo-direct and its API server. A second row lists demo-gitops.](images/tui-context.png)

Check the API address before accepting the highlighted context. The current kubeconfig context is initially selected when available. With no current context, choose a row explicitly. With no configured contexts, the picker explains how to configure kubeconfig. A context supplied with `--context NAME` skips this screen and still appears in review.

## Choose components

![Component picker for demo-direct. Core is required, Model serving is checked and focused, and AutoRAG and OpenShell are unchecked.](images/tui-components.png)

Start with **Core** included. Use the arrow keys to focus an optional component and **Space** to toggle it. **AutoRAG** and **OpenShell** illustrate additional choices a release catalog could offer. For this rehearsal, select **Model serving** and press **Enter** to review its dependencies before installation.

## Review an install

![Review for demo-direct showing the core, KServe, and cert-manager to install, a shared gateway to reuse, and no blockers. Back has focus.](images/tui-review.png)

Press **Enter** on the initially focused **Back** action to revise capabilities and rebuild the plan. To proceed, move right to **Install on demo-direct**, press **Enter**, and confirm the named cluster. If preflight finds an incompatible dependency, the review names the resource, observed and supported versions, and corrective action. Installation remains unavailable until the check passes.

After confirmation, progress shows the current operation. Leaving progress opens Status. A successful install can show **Platform ready** and **Workload unverified** together. Deploy the model as a regular user and check a prediction. To rehearse the preview alone, exit before confirmation.

## Diagnose and recover

On the rollback fixture, open **View installation status**, select the failed migration, then choose **Diagnose**. **Diagnose a problem** on Home also opens diagnostics after target selection. This example shows a separate run in which ownership changed before the target chart failed to apply.

![Doctor identifies TARGET_APPLY_FAILED at the adopted checkpoint and displays a rollback command for demo-olm-rollback and run mig-demo-03.](images/tui-doctor.png)

The displayed shell command is available to copy. Press **Esc** to return to the run. Status offers actions according to live ownership and the recorded checkpoint.

| When Status shows… | Available action |
| --- | --- |
| A Helm-managed installation | Review an upgrade. For a GitOps-owned installation, follow the link or identifier for the owning application. |
| An OLM-managed installation | Review the migration plan, including preserved resources and rollback conditions. |
| An interrupted migration | Inspect the checkpoint and resume if eligible. Show rollback while the source can resume management. |
| A verified migration | Choose commit or rollback. Commit rechecks evidence and requires explicit confirmation that finalizing ownership closes rollback. |

Show the equivalent command with context and run ID for recovery actions. If the terminal closes during a write, reopen Status or run `rhai status` to find the recorded state. The TUI requires interactive input and output. When redirected, it exits with usage guidance. Scripts use the [CLI interface](cli-interface.md).

## Go implementation

Build the TUI in **Go with Bubble Tea v2** and ship it in the same `rhai` binary. Administrators install one tool, and both interfaces can call the same Go functions for discovery, preflight, planning, execution, diagnostics, and recovery.

**Cobra** registers `rhai tui`, validates its flags, and passes the selected context to the TUI. **Bubble Tea** manages the active screen, keyboard focus, and selections. Run cluster calls asynchronously and deliver their results as messages so the screen can show progress and respond to navigation.

For example, selecting **Model serving** asks the shared install planner to resolve dependencies. The review screen displays the returned plan. Confirming **Install on demo-direct** passes that reviewed plan to the same executor used by `rhai apply`, which rechecks cluster state before writing. If the session closes during migration, either interface can read the recorded checkpoint and show the available recovery actions.

## Design references

- Bubble Tea documents the Go model, update, and view functions and the commands that return messages for asynchronous work. [Bubble Tea v2](https://pkg.go.dev/charm.land/bubbletea/v2)
- Cobra provides the command tree, flag parsing, and help used to expose the TUI alongside the other Go CLI commands. [Cobra](https://github.com/spf13/cobra)
- OpenCode lets users discover actions available in the current view and backs out of shell mode with Esc. RHAI applies those ideas with a short footer that names the available keys and where Back leads. [OpenCode TUI](https://opencode.ai/docs/cli/tui/)
- Codex shows the active working directory near the top and presents named choices for review. RHAI uses that space for the cluster and API server and puts the target name in the installation action. [Codex CLI](https://learn.chatgpt.com/docs/codex/cli)
