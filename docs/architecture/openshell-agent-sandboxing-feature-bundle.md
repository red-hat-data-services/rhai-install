---
title: OpenShell Agent Sandboxing Feature Bundle
status: draft
date: 2026-12-14
role: illustrative feature-bundle and transition proposal
---

# OpenShell Agent Sandboxing Feature Bundle

## Status and assumptions

This document is an illustrative application of the proposed product-composition and migration models, not accepted OpenShell packaging or support policy. It assumes that OpenShell is Technology Preview in OpenShift AI 3.6, is installed through its standalone Helm chart, and becomes General Availability in OpenShift AI 3.7. Product management, OpenShell, Agent Sandbox, support, security, release engineering, and qualification owners must approve the actual contract.

The proposal addresses [issue #21](https://github.com/red-hat-data-services/rhai-install/issues/21). Terminology follows the [shared glossary](../glossary.md) and [feature-bundle model](feature-bundles-and-product-composition.md).

## Proposed decision

Expose `agent-sandboxing` as an optional OpenShift AI feature bundle. The customer selects that outcome; the installer resolves its implementation:

```text
feature bundle: agent-sandboxing
    component: OpenShell
        dependency: Agent Sandbox API and controller
            provider: reuse a qualified existing installation
                   or install the qualified OLM bundle
```

OpenShell is an installer-managed Helm component. Agent Sandbox is a required cluster-scoped shared dependency, not another customer selection and not a subchart hidden inside the OpenShell release. The dependency provider keeps its own lifecycle and owner because another product or feature bundle may already consume it.

Selecting `agent-sandboxing` guarantees that the Agent Sandbox capability is satisfied. It does not guarantee that `rhai` owns the provider.

## Why the boundary matters

OpenShell and Agent Sandbox have different lifecycle boundaries:

- OpenShell is a namespaced product component with its own chart, configuration, workloads, endpoints, health, and retained data.
- Agent Sandbox supplies cluster-scoped APIs and a controller that can serve more than one consumer.
- Agent Sandbox may be absent, installed independently through OLM, or installed by an earlier `rhai` plan.
- Disabling or removing OpenShell must not remove an externally owned or still-consumed Agent Sandbox provider.
- Upgrading OpenShell must not silently change another owner's OLM Subscription, channel, or approval policy.

Putting both implementations in one chart would hide ownership, make shared-provider retention unsafe, and couple otherwise independent upgrades. Making customers select two feature bundles would expose an implementation prerequisite as product vocabulary. A required dependency with qualified provider choices preserves both concerns.

## Illustrative release representation

The final schema remains an implementation decision. The 3.7 parent release needs semantics equivalent to:

```yaml
product:
  id: openshift-ai
  version: 3.7.0

featureBundles:
  agent-sandboxing:
    selection: optional
    supportLevel: general-availability
    components: [openshell]

components:
  openshell:
    release: sha256:<openshell-component-release>
    dependencies: [agent-sandbox-api]

dependencies:
  agent-sandbox-api:
    scope: cluster
    sharing: shared
    requiredSupportLevel: general-availability
    requiredAPIs:
      - agents.x-k8s.io/v1beta1
    providers:
      - mode: external
        conformance: sha256:<provider-conformance-contract>
      - mode: installer-managed-olm
        package: agent-sandbox-operator
        channel: stable
        bundle: sha256:<qualified-agent-sandbox-bundle>
```

The promoted variant pins the OpenShell chart, images, verification artifact, support collector, and exact Agent Sandbox provider versions and digests. The component contract declares the supported OpenShell configuration surface rather than exposing arbitrary Helm values.

OpenShell can resolve as General Availability only when the complete selected graph is GA-qualified. A Technology Preview Agent Sandbox provider makes the resolved outcome Technology Preview or blocks a release that promises GA; the feature-bundle label cannot override its weakest required dependency.

## Provider resolution

Discovery treats provider availability, compatibility, lifecycle ownership, and adoption permission as separate facts.

| Observed Agent Sandbox state | Planned action |
| --- | --- |
| Absent | Install the exact qualified OLM bundle and record `rhai` as lifecycle owner. |
| Compatible and externally owned | Reuse it, retain its owner and Subscription policy, and record OpenShell as a consumer. |
| Compatible and already owned by this installation | Retain it and add or preserve the OpenShell consumer edge. |
| Compatible but an upgrade is required | Upgrade only through a qualified provider transition and with authority to change its owner-managed configuration. |
| Incompatible API or version | Block before changing OpenShell. |
| Unknown owner or more than one active provider | Block until ownership and the single-writer boundary are resolved. |
| Below the target support level | Block GA resolution or select another qualified provider. |

The installation record stores the provider identity, exact version and digest, provider mode, lifecycle owner, consumers, and conformance evidence. Reuse does not transfer ownership. Adoption is a separate explicit transition.

## OpenShift AI 3.6 source state

For this scenario, the 3.6 installation has two independently managed parts:

1. A standalone OpenShell Helm release, possibly with customer values and retained workspace data.
2. An Agent Sandbox controller that may be absent or independently installed.

The 3.6 RHOAI bundle may distribute OpenShell images without managing the Helm release. Related-image inclusion establishes artifact availability and disconnected mirroring, not lifecycle ownership. Source discovery must inspect the live Helm release, chart and image versions, values, Secrets by reference, namespace, RBAC, endpoints, PVCs, Sandbox resources, Agent Sandbox APIs, OLM resources, field managers, and other consumers.

## Upgrade to OpenShift AI 3.7

The 3.7 transition publishes a version-pair-specific `standalone-helm-to-rhai` contract. `rhai upgrade` discovers the source; a matching name or namespace is not sufficient authorization to adopt it.

Planning proceeds as follows:

1. Pin the source Helm chart, images, values checksum, namespace, release identity, and artifacts needed for recovery.
2. Validate that the source release is a qualified 3.6 OpenShell source and that its configuration maps without loss to the 3.7 component contract.
3. Inventory customer changes, retained data, cluster-scoped RBAC, endpoints, Sandbox resources, and active workloads.
4. Resolve the Agent Sandbox dependency independently. Reuse a qualified provider without changing ownership, or install the qualified OLM provider when absent.
5. Block incompatible, ambiguous, drifted, or unsupported source and provider states before mutation.
6. Upgrade the existing Helm release in place under the reviewed `rhai` plan, preserving stable identities and data.
7. Record OpenShell as installer-managed and record the selected Agent Sandbox provider and lifecycle owner.
8. Verify the existing workload, create a new sandbox through the target APIs, verify authentication and policy enforcement, and check that the provider owner remains correct.
9. Commit the complete product operation only after all selected components and shared dependencies pass.

Before commit, recovery restores the pinned standalone Helm release and removes only dependency resources created exclusively by the failed plan. It never removes an external provider. After commit, the 3.7 installation record is the source of truth for later OpenShell upgrades.

An unqualified standalone Helm release is not silently converted into supported state. The plan reports the conflicting artifact or value and the supported corrective action.

## CLI behavior

The user selects one outcome:

```bash
rhai upgrade --context production --release 3.7.0 \
  --enable agent-sandboxing --dry-run --output upgrade.json
```

A representative preview is:

```text
Feature bundle  agent-sandboxing (General Availability)

Components
  adopt    existing OpenShell Helm release
  upgrade  OpenShell 0.1.x -> 1.0.0

Dependencies
  reuse    Agent Sandbox 0.10.0
           owner remains existing OLM Subscription

Preserved
  namespace, endpoints, policies, Secrets, PVCs, and Sandbox resources
```

If Agent Sandbox is absent, the dependency section instead shows the exact OLM bundle to install, cluster-scoped changes, lifecycle owner, and removal policy. Plans disclose Technology Preview or unsupported providers as blockers rather than silently lowering the 3.7 support verdict.

## Disablement and removal

Disabling `agent-sandboxing` removes or stops OpenShell according to its component retention policy. Workspace data, customer policy, and protected configuration are retained by default unless the approved plan names their deletion explicitly.

Agent Sandbox is evaluated separately after recalculating all consumers:

- Retain an externally owned provider.
- Retain an installer-owned provider while any selected feature bundle or recorded external consumer needs it.
- Remove it only when `rhai` owns it, no consumers remain, the release contract permits removal, and the plan shows the cluster-scoped deletion.
- Never infer provider removal from the OpenShell chart disappearing.

Re-enablement reuses retained qualified state where the target release permits it.

## Required evidence

The [fixture cases](fixtures/openshell-agent-sandboxing.yaml) define normalized expected decisions for:

- Clean installation with an absent or external provider.
- Upgrade of a qualified standalone Helm release with an existing or missing provider.
- Incompatible, ambiguous, drifted, and support-level-conflicting providers.
- Disablement with external, exclusively owned, and shared providers.

Qualification must additionally prove direct and GitOps parity, disconnected inventory, no-op reapply, interruption and resume at each durable stage, pre-commit recovery, stable endpoints and data, existing and new sandbox workloads, provider-owner preservation, least-privileged RBAC, diagnostics, and redacted support collection.

## Current implementation evidence

- The official 3.6 Early Access release notes describe OpenShell images and the CLI as Technology Preview artifacts delivered through the modular architecture, while describing OpenShell integration as Developer Preview. They do not define an OpenShell modular-operator or DSC lifecycle contract. [RHOAI 3.6 Early Access release notes](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/3.6_early_access_release_notes/release-notes-3-6-ea_release-notes-3-6-ea)
- The official 3.5 release notes describe the preview as a Helm deployment that uses upstream artifacts. [RHOAI 3.5 Developer Preview release notes](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/release_notes/developer-preview-features_relnotes)
- The RHOAI 3.6 build configuration lists OpenShell CLI, dashboard, gateway, sandbox, and supervisor images as related images. [RHOAI bundle CSV](https://github.com/red-hat-data-services/RHOAI-Build-Config/blob/beaaa814f30f92f42460f09fceb3c25312ede66d/bundle/manifests/rhods-operator.clusterserviceversion.yaml#L1639-L1648)
- The OpenShell chart requires the Agent Sandbox CRDs and controller and does not install that cluster-scoped dependency. [OpenShell chart prerequisites](https://github.com/red-hat-data-services/openshell/blob/480b6c7dda42702acae185e9878bb51601ca6d16/deploy/helm/openshell/README.md#L136-L153)
- The RHOAI Helm configuration models `agent-sandbox-operator` as a separate OLM dependency. [RHOAI dependency configuration](https://github.com/red-hat-data-services/RHOAI-Build-Config/blob/beaaa814f30f92f42460f09fceb3c25312ede66d/helm/rhai-on-openshift-chart/values.yaml#L488-L497)

These sources establish the current packaging boundary only. They do not establish the hypothetical 3.7 support policy or transition contract proposed here.
