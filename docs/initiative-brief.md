---
title: OpenShift AI installation, upgrade, and migration initiative brief
role: versioned synthesis of the initiative source
source_reviewed: 2026-12-11
source_revision: AHj4eMRTT-PnXixmGHsOINrd5mDknsO9-wA-IYgfG2rNmjBWbACgBz6817VSL-8eg3LflP7bLf3Ep_d_R55S227y7KuHY49o3INl3Q7Fz5c
---

# OpenShift AI installation, upgrade, and migration initiative brief

This brief summarizes the initiative at the Google Docs revision recorded above. It captures the outcomes and delivery commitments used in RHAI design reviews. The installer architecture and pilot describe proposed implementation and validation. [OpenShift AI Installation, Upgrade & Migration Reboot](https://docs.google.com/document/d/1dIbzrUv_nypNhCwtK6fJUavKLPMjmpmphyFueGSX9jo/edit) · [Installer architecture](architecture/installer-architecture.md) · [Pilot proposal](pilot-proposal.md)

> **Direction after the recorded source review:** [ADR 0004](adr/0004-product-scoped-installation.md) proposes independent products composed from explicitly scoped lifecycle units, removal of the RHAI Operator and module operators from the target, customer-owned infrastructure integrations, and product-specific status. The refocused pilot validates Model Serving, xKS Inference Serving, and xKS Agent Sandboxing bundles. These updates do not rewrite the source commitments summarized below; they record the current proposal for satisfying or revisiting them.

## Customer outcomes and commitments

- **Make it easier to stay current.** Reduce upgrade friction, support escalations, and the time it takes to ship fixes. Use one Helm-based install model across OpenShift and other Kubernetes environments. Keep service APIs and component contracts portable where possible.
- **Support customer GitOps and direct execution.** Helm packages the software. A common CLI makes workflows approachable for people, agents, and CI and works with GitOps tooling. Customers can break a workflow into individual steps and inspect and adjust its defaults.
- **Separate installation from runtime.** Admins, CI, or GitOps use elevated installation privileges during a change. Runtime components keep only the access their responsibilities require. Services can own their APIs and control planes while Kubernetes supplies the infrastructure they run on.
- **Manage the move from OLM.** The initiative targets the customer transition for 3.7. Prove a managed path from an existing OLM installation to the target, with workloads running throughout, customer CRDs and custom resources preserved, and rollback available until commit. Exercise migration against realistic source installations.
- **Make installation composable.** Assemble one product version from a minimal core and optional components with declared dependencies, versioned contracts, and compatibility tests. Support customer-provided shared services and mirror only the artifacts the selected installation needs. Gate new behavior so it can ship dark. Allow experimental capabilities to ship outside the product build, alongside supported installations.
- **Make releases incremental.** Pin built artifacts in the product release record. Rebuild changed components, exercise the affected compatibility boundaries, carry forward unchanged artifacts, and allow each CPU architecture or accelerator variant to ship once its required gates pass.
- **Build in diagnosis and verification.** Provide health checks, diagnostics, and support bundles. Make install, upgrade, migration, and recovery playbooks repeatable by a person, CI, or an agent. Verify customer workflows and the running workload.

## Delivery and evidence

Phase 1 proves a working variant in isolated repositories or branches. The initiative calls for a shared architecture, charts and a versioned release record, a CLI, OLM migration, repeatable playbooks, lifecycle CI, health and diagnosis tools, support tooling, and installation documentation. The pod demonstrates progress weekly and makes deliverables usable by someone outside the pod, with a link, a command, and a demo.

Before integration, show an OLM migration with no workload downtime, a passing CI matrix across supported versions, install setups and architectures, and a z-stream rehearsal that carries forward unchanged components and releases variants independently. Phase 2 reviews and integrates the variant, including changes to the production build and release process.

## Stakeholder questions

- How much prerequisite setup is automated, who owns shared dependencies, and what happens when those dependencies still ship through OLM?
- Does a disconnected customer get an experience at least as usable as today, including complete artifact mirroring, upgrade, and rollback?
- Does the migration handle breaking configuration changes and previously untested dependency versions? How does an existing GitOps customer move their declared OLM configuration to the new path?
- When the installation reports healthy, can a regular user actually use the selected features? Which platform prerequisites and customer-provided inputs still need work?

## Decisions to reconcile

- **3.7 scope.** The initiative describes the move from OLM at the 3.7 upgrade. The current proposal treats 3.7 as an aggressive demonstration window and defers any time-bounded Option A bridge decision to a late-January 2027 evidence checkpoint. Confirm the customer promise and qualification scope at that checkpoint. [Product composition ADR](adr/0004-product-scoped-installation.md) · [Earlier hybrid proposal](architecture/rhoai-3.7-hybrid-management-decision.md)
- **Product boundary.** Confirm that RHAI Inference, Training, Agentic, and later offerings are independent lifecycle and support boundaries rather than mandatory members of one RHAI platform.
- **Infrastructure ownership.** Confirm which provider-side resources remain customer-owned and which product-side bindings `rhai` may render or apply with approval.
- **Pilot bundles.** Define the exact membership and distinct acceptance criteria for Model Serving, xKS Inference Serving, and xKS Agent Sandboxing.
- **Developer Preview.** The initiative calls for independently delivered experimental components to use the same contracts and dependency checks. The draft keeps Developer Preview outside installer-managed contracts, planning, and visibility. Clarify who enforces compatibility for these external components. [Installer architecture, section 6.9](architecture/installer-architecture.md#69-keep-developer-preview-outside-the-installer)
- **Overrides.** The initiative describes overridable defaults. The draft exposes a qualified set of configuration points and protects security and lifecycle settings. Confirm which defaults customers need to override and document those limits. [Installer architecture, section 6.10](architecture/installer-architecture.md#610-expose-explicit-configuration-not-universal-overrides)
