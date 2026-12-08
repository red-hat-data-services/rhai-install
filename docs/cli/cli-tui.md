# RHAI terminal UI proposal

`rhai tui [--context NAME]` opens a keyboard-driven interface for installing a product, inspecting its owner, or diagnosing a failed operation. These screen designs use the pilot fixtures and illustrate the proposed Go CLI.

The preview shows how to choose a product, cluster, and components, then review the install plan. Highlighted keys show the administrator’s input.

<img src="images/tui-install.gif" alt="Animated install walkthrough. The administrator chooses OpenShift AI and demo-direct, toggles model serving with Space, and reviews the dependencies before confirming." width="990">

[Why a TUI for this pilot?](#why-a-tui-for-this-pilot) · [Start at Home](#try-the-terminal-ui) · [Choose a cluster](#choose-a-cluster) · [Choose components](#choose-components) · [Review an install](#review-an-install) · [Diagnose and recover](#diagnose-and-recover) · [Go implementation](#go-implementation)

## Why a TUI for this pilot?

The proposed TUI ships inside the Go CLI. Installing or updating the `rhai` binary also installs or updates the screens. An administrator can open the product picker in a local terminal or an interactive SSH session on a bastion, using the kubeconfig already available there. The screens run on that host without a web server or browser connection.

Codex and OpenCode also offer interactive terminal interfaces. For RHAI, the benefit is that the picker shows available components, highlights the current choice, and lists the keys for changing it. The administrator can explore the choices and back out before confirming an installation.

## Try the terminal UI

```bash
rhai tui
```

<img src="images/tui-home.png" alt="Home screen with Install a product focused. View installation status and Diagnose a problem are the other choices." width="990">

Press **Enter** on **Install a product**. The first picker lists the products available from the release catalog. Choose **OpenShift AI** for this rehearsal. Opening the UI and browsing the pickers are read-only. From Home, **Esc** returns to the shell.

## Choose a cluster

<img src="images/tui-context.png" alt="OpenShift AI cluster picker. The cursor highlights demo-direct and its API server. A second row lists demo-gitops." width="990">

Check the API address before accepting the highlighted context. The current kubeconfig context is initially selected when available. With no current context, choose a row explicitly. With no configured contexts, the picker explains how to configure kubeconfig. A context supplied with `--context NAME` skips this screen and still appears in review.

## Choose components

<img src="images/tui-components.png" alt="Component picker for demo-direct. Core is required, Model serving is checked and focused, and AutoRAG and OpenShell are unchecked." width="990">

**Core** is required. Use the arrow keys to focus an optional component and **Space** to toggle its checkbox. The example catalog offers **Model serving**, **AutoRAG**, and **OpenShell**. Select **Model serving** and press **Enter** to review the dependencies for that selection.

## Review an install

<img src="images/tui-review.png" alt="Review for demo-direct showing the core, KServe, and cert-manager to install, a shared gateway to reuse, and no blockers. Back has focus." width="990">

Press **Enter** on the initially focused **Back** action to revise capabilities and rebuild the plan. To proceed, move right to **Install on demo-direct**, press **Enter**, and confirm the named cluster. If preflight finds an incompatible dependency, the review names the resource, observed and supported versions, and corrective action. Installation remains unavailable until the check passes.

After confirmation, the progress screen shows the current operation. Leaving progress opens Status, where **Platform ready** and **Workload unverified** appear separately. In this example, KServe is ready and the model prediction still needs verification. [Pilot workload check](../pilot-proposal.md#verify-as-a-regular-user)

## Diagnose and recover

From Home, choose **Diagnose a problem** and select the target. If you are already in **View installation status**, select the failed run and choose **Diagnose**. The example screen shows where the migration stopped and the action available for that run.

<img src="images/tui-doctor.png" alt="Doctor identifies TARGET_APPLY_FAILED at the adopted checkpoint and displays a rollback command for demo-olm-rollback and run mig-demo-03." width="990">

The screen includes the cluster context and run ID in the rollback command so you can copy it directly. Press **Esc** to return to the run. If you close the terminal, reopen `rhai tui` and choose **View installation status** to see the recorded checkpoint and available actions. [Migration checkpoints and recovery rules](cli-interface.md#migration-checkpoints)

## Go implementation

Use **Go with Bubble Tea v2** for screen state, keyboard focus, and navigation. **Cobra** registers `rhai tui` and passes the selected context into the first screen. The TUI needs interactive input and output. When redirected, it exits with usage guidance.

Keep navigation responsive while the CLI checks the cluster. For example, when the administrator presses **Enter** in the component picker, request the plan asynchronously and update the review screen when it arrives. **Back** returns to the picker. Confirming the named cluster submits the displayed plan to the shared CLI executor.

## Design references

- Bubble Tea documents the Go model, update, and view functions and the commands that return messages for asynchronous work. [Bubble Tea v2](https://pkg.go.dev/charm.land/bubbletea/v2)
- Cobra provides the command tree, flag parsing, and help used to expose the TUI alongside the other Go CLI commands. [Cobra](https://github.com/spf13/cobra)
- OpenCode lets users discover actions available in the current view and backs out of shell mode with Esc. RHAI applies those ideas with a short footer that names the available keys and where Back leads. [OpenCode TUI](https://opencode.ai/docs/cli/tui/)
- Codex shows the active working directory near the top and presents named choices for review. RHAI uses that space for the cluster and API server and puts the target name in the installation action. [Codex CLI](https://learn.chatgpt.com/docs/codex/cli)
