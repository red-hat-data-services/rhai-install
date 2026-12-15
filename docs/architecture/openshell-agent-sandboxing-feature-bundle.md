---
title: OpenShell Agent Sandboxing Feature Bundle
status: draft
date: 2026-12-14
role: illustrative feature-bundle and transition proposal
---

# OpenShell Agent Sandboxing Feature Bundle

## Status and assumptions

This document is an illustrative application of the proposed product-composition model and the selected [Option C runtime-companion design](operator-migration-options.md#option-c-direct-components-with-runtime-companions), not accepted OpenShell packaging or support policy. It assumes that OpenShell is Technology Preview in OpenShift AI 3.6, is installed through its standalone Helm chart, and becomes General Availability in OpenShift AI 3.7. Product management, OpenShell, Agent Sandbox, support, security, release engineering, and qualification owners must approve the actual contract.

The proposal addresses [issue #21](https://github.com/red-hat-data-services/rhai-install/issues/21). Terminology follows the [shared glossary](../glossary.md) and [feature-bundle model](feature-bundles-and-product-composition.md).

## Proposed decision

Expose `agent-sandboxing` as an optional OpenShift AI feature bundle. The customer selects that outcome; the installer resolves its implementation:

```text
feature bundle: agent-sandboxing
    component: OpenShell
    runtime companion: agent-sandboxing companion controller
        bounded integration reconciliation
        observed status -> FeatureBundle/agent-sandboxing
    dependency: Agent Sandbox API and controller
        provider: reuse a qualified existing installation
               or install the qualified OLM bundle
```

OpenShell is an installer-managed Helm component. A separately identifiable companion-controller chart implements Option C for the bundle. Agent Sandbox is a required cluster-scoped shared dependency, not the companion controller, not another customer selection, and not a subchart hidden inside the OpenShell release. The dependency provider keeps its own lifecycle and owner because another product or feature bundle may already consume it.

Selecting `agent-sandboxing` guarantees that the Agent Sandbox capability is satisfied. It does not guarantee that `rhai` owns the provider.

The installer and its installation record are the sole installation authority. The companion never installs, upgrades, adopts, removes, or rolls back OpenShell or an Agent Sandbox provider.

## Why the boundary matters

OpenShell and Agent Sandbox have different lifecycle boundaries:

- OpenShell is a namespaced product component with its own chart, configuration, workloads, endpoints, health, and retained data.
- Agent Sandbox supplies cluster-scoped APIs and a controller that can serve more than one consumer.
- Agent Sandbox may be absent, installed independently through OLM, or installed by an earlier `rhai` plan.
- Disabling or removing OpenShell must not remove an externally owned or still-consumed Agent Sandbox provider.
- Upgrading OpenShell must not silently change another owner's OLM Subscription, channel, or approval policy.

Putting both implementations in one chart would hide ownership, make shared-provider retention unsafe, and couple otherwise independent upgrades. Making customers select two feature bundles would expose an implementation prerequisite as product vocabulary. A required dependency with qualified provider choices preserves both concerns.

The Agent Sandbox controller is a domain controller: it reconciles Sandbox resources that belong to its API. It is not the Option C companion. The companion represents the product bundle, observes OpenShell and its selected dependency provider, and owns only narrowly declared integration resources and the bundle's observed-status projection.

## Option C companion contract

The companion is shipped as a pinned chart artifact in the OpenShell component release and is installed, upgraded, and removed only by `rhai`. It has two responsibilities:

1. Reconcile bundle-owned platform integration that must react between installer runs. Each writable resource kind, namespace, field, and owner must be enumerated in the release contract. If no such continuous integration duty is identified, the permitted integration-write set is empty.
2. Observe OpenShell, the resolved Agent Sandbox provider, and declared platform integrations, then project conditions and release identities to `FeatureBundle/agent-sandboxing`.

The `FeatureBundle` resource is observed state only. Product status, diagnostics, and support collection may read it. OpenShell, the Agent Sandbox controller, other components, and the installer planner must not watch it as desired state or use it to trigger lifecycle actions. The installation record remains authoritative for committed selection, artifacts, provider ownership, and recovery.

The companion uses a dedicated service account and namespaced Roles. It requires no ClusterRoleBinding and has no cluster-scoped writes. RoleBindings in the product namespace, the Agent Sandbox operator namespace, and explicitly enrolled workload namespaces grant only the reads needed there. Its RBAC permits reads of declared health inputs, status writes to its one namespaced `FeatureBundle` resource, and explicitly enumerated namespaced bundle-owned integration writes. It cannot mutate Helm-owned OpenShell resources, OLM Subscriptions, InstallPlans, Agent Sandbox CRDs or controller Deployments, installation records, or another bundle's status. Admission and qualification tests enforce that boundary.

| Actor | Permitted lifecycle authority |
| --- | --- |
| `rhai` | Install and upgrade OpenShell and its companion; resolve, adopt when explicitly authorized, or install the Agent Sandbox provider; commit and recover the product operation. |
| Agent-sandboxing companion | Reconcile declared bundle-owned integration and project observed conditions and releases; no component or dependency lifecycle authority. |
| Agent Sandbox controller | Reconcile its own Sandbox API resources; no OpenShell, companion, or product lifecycle authority. |

## User authorization

The release publishes an `rhai-agent-sandboxing-admin` authorization profile for a person or automation identity that plans and applies this feature bundle. It is a convenient way to grant the required permissions. It is separate from the companion service account and does not grant permissions to the companion.

The profile is delivered as a reusable ClusterRole plus RoleBindings in only the product namespace, the designated Agent Sandbox operator namespace, and workload namespaces explicitly enrolled for management. A separate read-only discovery rule may be bound cluster-wide when the platform requires it; the profile grants no general cluster-scoped mutation. Namespace creation and OperatorGroup creation remain bootstrap operations for a broader administrator.

| Scope | Required user capabilities |
| --- | --- |
| Product namespace | Manage the OpenShell and companion Helm resources, their service accounts and namespaced RBAC, the namespaced `FeatureBundle` object, configuration references, network policy, Jobs, PVCs, and installation coordination objects declared by the plan. |
| Agent Sandbox operator namespace | Read provider state; when the plan installs the provider, create the qualified `agent-sandbox-operator` Subscription and perform any additional Subscription or InstallPlan operations required by its pinned approval policy. |
| Enrolled workload namespaces | Manage only the bundle-owned bindings, policies, and Sandbox resources declared by the component contract. |
| Cluster scope | Read API availability, provider identity, and ownership evidence required for planning; no CRD, ClusterRole, ClusterRoleBinding, SCC, node, namespace, or cluster-operator mutation. |
| Explicit denials | No `escalate`, `bind`, or `impersonate`; no unrestricted Secret reads; no access to unrelated feature bundles or providers. |

The installer never creates an arbitrary Subscription. Release metadata pins the `agent-sandbox-operator` package, catalog source, channel, version, namespace, and approval policy, and the approved plan shows that exact object. Cluster admission policy may constrain OLM installation further, but this design does not require a new installer-specific admission guard.

`rhai` authorizes the exact plan through `SelfSubjectAccessReview` or equivalent checks for every planned verb, API group, resource, resource name when known, namespace, and subresource. Role and group names are never inputs to the authorization decision and there is no role-name allowlist. A subject may receive the permissions from `rhai-agent-sandboxing-admin`, `cluster-admin`, `dedicated-admin`, another custom role, or several bindings combined. The plan proceeds whenever all required checks pass and blocks whenever any check fails. This accommodates managed-service restrictions and locally modified roles without silently assuming privilege.

The published feature role is a convenience superset for install, upgrade, migration, disablement, recovery, and status work. Each command checks only its actual operation: status and planning require reads, provider reuse does not require OLM mutation, and provider installation adds the exact Subscription and, when applicable, InstallPlan permissions. A user with narrower custom bindings can therefore run a read-only or provider-reuse operation without receiving the full feature role.

When Agent Sandbox is absent, preflight checks whether the invoking subject can create the planned Subscription before any cluster mutation. If authorized, the Subscription remains part of the reviewed plan and `rhai` creates it during execution. If unauthorized, preflight keeps the current guided choices and reports a waiting-for-external-action result with the denied check and the exact qualified provider. The user can ask an administrator either to grant the missing permission or to install that provider. **Retry checks** then rebuilds the plan: a newly granted permission keeps provider installation installer-managed, while an administrator-created compatible provider is discovered and reused without transferring its ownership. Non-interactive execution exits with the structured blocker and performs no writes.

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
    runtimeCompanion:
      chart: sha256:<agent-sandboxing-companion-chart>
      statusResource: FeatureBundle/agent-sandboxing
      serviceAccountScope: namespaced
      clusterRoleBindingRequired: false
      clusterScopedWrites: []
      permittedWrites:
        - feature-bundle-status
        - declared-bundle-owned-integration
      forbiddenWrites:
        - component-lifecycle
        - dependency-provider-lifecycle

authorization:
  publishedRole: rhai-agent-sandboxing-admin
  decision: subject-access-review
  roleNameMatching: false
  permissionsDerivedFromPlan: true
  providerProvisioning:
    package: agent-sandbox-operator
    preflightPermission: create:subscriptions.operators.coreos.com
    onDenied: wait-for-external-provider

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

The promoted variant pins the OpenShell chart, companion chart and image, verification artifact, support collector, and exact Agent Sandbox provider versions and digests. The component contract declares the supported OpenShell configuration surface and the companion's exact read/write boundary rather than exposing arbitrary Helm values.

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
5. Evaluate the invoking subject against every permission required by the exact plan. Do not treat a known role name as proof. If Agent Sandbox is absent and the subject cannot create the planned Subscription, stop before mutation and report the administrative handoff and retry path.
6. Validate that the companion chart, image, namespaced RBAC, watched resources, writable fields, and `FeatureBundle` status schema exactly match the qualified release contract and require no ClusterRoleBinding or cluster-scoped write.
7. Block incompatible, ambiguous, drifted, unsupported, unauthorized, or over-privileged source, provider, and companion states before mutation.
8. Install the companion chart through the installer in an observation-only transition phase. It projects the source release and transition condition but performs no adoption, integration mutation, or lifecycle step.
9. Upgrade the existing OpenShell Helm release in place under the reviewed `rhai` plan, preserving stable identities and data. Enable only the integration writes declared for the target after their prerequisites are ready.
10. Record OpenShell and the companion as installer-managed, and record the selected Agent Sandbox provider and lifecycle owner.
11. Verify the existing workload, create a new sandbox through the target APIs, verify authentication and policy enforcement, check that the provider owner remains correct, and require the companion to project the expected release identities and reasoned conditions.
12. Commit the complete product operation only after all selected components, shared dependencies, and companion evidence pass.

Before commit, recovery restores the pinned standalone Helm release, removes a plan-created companion, and removes only dependency resources created exclusively by the failed plan. It never removes an external provider. The companion reports recovery progress but does not sequence it. After commit, the 3.7 installation record is the source of truth for later OpenShell and companion upgrades.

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

Authorization
  allow    exact plan checks passed

Components
  adopt    existing OpenShell Helm release
  upgrade  OpenShell 0.1.x -> 1.0.0

Dependencies
  reuse    Agent Sandbox 0.10.0
           owner remains existing OLM Subscription

Runtime companion
  install  agent-sandboxing companion
  observe  OpenShell and the selected Agent Sandbox provider
  project  FeatureBundle/agent-sandboxing status
  RBAC     namespaced Roles and explicit RoleBindings
  deny     ClusterRoleBinding, cluster-scoped writes, and lifecycle writes

Preserved
  namespace, endpoints, policies, Secrets, PVCs, and Sandbox resources
```

If Agent Sandbox is absent, the dependency section instead shows the exact OLM bundle to install, cluster-scoped changes, lifecycle owner, and removal policy. Plans disclose Technology Preview or unsupported providers as blockers rather than silently lowering the 3.7 support verdict.

The preview also lists the permission checks for the invoking subject. A missing general permission blocks before mutation and identifies the resource, verb, namespace, and binding or administrative action required. When only Agent Sandbox Subscription creation is missing, the guided flow waits for the permission grant or external provider installation and offers **Retry checks**.

```text
Waiting          Agent Sandbox provider is absent
Permission       create subscriptions.operators.coreos.com
Namespace        <agent-sandbox-operator-namespace>
Current subject  denied
Request          Install the pinned agent-sandbox-operator provider, or grant this permission
Next             Retry checks after the administrator completes the action
Cluster changes  none
```

## Disablement and removal

Disabling `agent-sandboxing` removes or stops OpenShell according to its component retention policy. Workspace data, customer policy, and protected configuration are retained by default unless the approved plan names their deletion explicitly.

The companion remains running until it has projected the terminal disabled condition and `rhai` has verified the removal plan. The installer then removes the companion chart and its observed-state resource. The companion never removes itself or drives OpenShell teardown.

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
- Companion installation and removal, observed status, least-privileged RBAC, forbidden lifecycle writes, and status-schema compatibility.
- Permissions granted through the published feature role, broader administrative roles, custom roles, or combined bindings; missing permissions; no role-name special casing; and authorized versus externally fulfilled provider provisioning.

Qualification must additionally prove direct and GitOps parity, disconnected inventory, no-op reapply, interruption and resume at each durable stage, pre-commit recovery, stable endpoints and data, existing and new sandbox workloads, provider-owner preservation, least-privileged user and runtime RBAC, zero companion cluster-scoped writes, rejected out-of-contract companion writes, permission checks against the exact plan, zero-write preflight on denied Subscription creation, both administrative retry paths, reasoned condition coverage, observed-generation staleness, diagnostics, and redacted support collection.

## Current implementation evidence

- The official 3.6 Early Access release notes describe OpenShell images and the CLI as Technology Preview artifacts delivered through the modular architecture, while describing OpenShell integration as Developer Preview. They do not define an OpenShell modular-operator or DSC lifecycle contract. [RHOAI 3.6 Early Access release notes](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/3.6_early_access_release_notes/release-notes-3-6-ea_release-notes-3-6-ea)
- The official 3.5 release notes describe the preview as a Helm deployment that uses upstream artifacts. [RHOAI 3.5 Developer Preview release notes](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/release_notes/developer-preview-features_relnotes)
- The RHOAI 3.6 build configuration lists OpenShell CLI, dashboard, gateway, sandbox, and supervisor images as related images. [RHOAI bundle CSV](https://github.com/red-hat-data-services/RHOAI-Build-Config/blob/beaaa814f30f92f42460f09fceb3c25312ede66d/bundle/manifests/rhods-operator.clusterserviceversion.yaml#L1639-L1648)
- The OpenShell chart requires the Agent Sandbox CRDs and controller and does not install that cluster-scoped dependency. [OpenShell chart prerequisites](https://github.com/red-hat-data-services/openshell/blob/480b6c7dda42702acae185e9878bb51601ca6d16/deploy/helm/openshell/README.md#L136-L153)
- The RHOAI Helm configuration models `agent-sandbox-operator` as a separate OLM dependency. [RHOAI dependency configuration](https://github.com/red-hat-data-services/RHOAI-Build-Config/blob/beaaa814f30f92f42460f09fceb3c25312ede66d/helm/rhai-on-openshift-chart/values.yaml#L488-L497)
- OpenShift Dedicated documents that `dedicated-admin` users can install catalog Operators and receive broad `operators.coreos.com` permissions, but the plan must still verify the exact operations allowed on the target cluster. [OpenShift Dedicated service definition](https://docs.redhat.com/en/documentation/openshift_dedicated/4/html/introduction_to_openshift_dedicated/policies-and-service-definition)

These sources establish the current packaging boundary only. They do not establish an Option C companion, the hypothetical 3.7 support policy, or the transition contract proposed here.
