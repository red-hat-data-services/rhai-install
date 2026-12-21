---
title: "ADR 0010: Standardize component certificates and trust on cert-manager"
status: proposed
date: 2026-12-18
role: architecture decision record
---

# ADR 0010: Standardize component certificates and trust on cert-manager

Terminology follows the [shared glossary](../glossary.md). Like every decision record in this repository, this is a draft under broader review. The terms **must**, **should**, and **may** below describe the proposal reviewers are being asked to ratify.

## Context

Product components currently obtain TLS certificates through two mechanisms. On OpenShift, many rely on the platform service CA: service-serving-certificate annotations on Services, injected CA-bundle ConfigMaps, and OpenShift-managed Secrets. On other Kubernetes platforms, the same components use cert-manager `Certificate` and `Issuer` resources. Module operators and charts carry both paths, so every certificate behavior is implemented and qualified twice and a component's TLS contract differs by platform. The [module operator inventory](../architecture/module-operator-inventory.md) records this split throughout, for example in the gateway and KServe trust wiring, and the [dependency inventory](../inventory/dependencies.md) shows cert-manager already required or conditional on many modules' non-OpenShift paths.

The cert-manager project separates three responsibilities this decision treats explicitly:

- **cert-manager** issues and renews certificates through `Certificate` resources referencing `Issuer` or `ClusterIssuer` resources.
- **trust-manager**, a complementary operator, assembles trusted CA certificates into cluster-scoped `Bundle` resources and distributes them primarily to namespace-targeted ConfigMaps.
- **cainjector** populates `caBundle` fields on webhook configurations, conversion CRDs, and `APIService` objects from cert-manager annotations.

Two existing assumptions are superseded for certificates a product component manages itself:

- The [installer architecture, section 6.13](../architecture/installer-architecture.md#613-keep-infrastructure-customer-owned-by-default) permits OpenShift service-serving-certificate integration as an OpenShift adapter.
- [ADR 0005](0005-same-minor-olm-helm-conversion.md#change-management-not-workloads) treats every conversion-induced control-plane restart as a workload change. This record defines one narrow, qualified exception.

## Proposed decision

### Require cert-manager for component-managed TLS

Every product component uses cert-manager for the TLS certificates it manages, on OpenShift and on every other supported Kubernetes platform: webhook and control-plane serving certificates, internal service APIs, metrics endpoints, and component-to-component TLS where the component already requires it. This standardizes the certificate interface; it does not introduce TLS or mutual TLS where a component does not otherwise use it.

OpenShift service-CA issuance and injection is not a permanent component contract. Portable cert-manager mechanisms, including cainjector annotations such as `cert-manager.io/inject-ca-from`, remain valid on all platforms.

### Distribute application trust through trust-manager

Components that consume CA trust bundles use trust-manager `Bundle` resources for application trust-store distribution and cainjector for Kubernetes API machinery `caBundle` fields. Issuing a certificate, distributing a bundle, injecting an API `caBundle`, and reloading a consumer are distinct duties: trust-manager distributes ConfigMaps but does not mount or reload them, and cert-manager issues certificates but does not watch the OpenShift APIServer TLS profile.

Each component contract therefore declares its issuer references, the authorized trust sources, the owner of each bundle, Secret, and ConfigMap it reads or writes, the namespace scope, the owner of consumer refresh and reload when trust material changes, and the health or failure signal for issuance and trust. Trust bundles contain public CA certificates only; CA private keys are never distributed through them. This record selects no shared trust domain, universal bundle, or cluster-wide trust policy.

### Keep customer-owned integrations outside the mandate

Certificates for customer-owned ingress and external services remain outside this decision. A product may consume their declared CA trust as an integration input; consumption does not transfer the provider's lifecycle ownership, following the customer-owned integration pattern of [ADR 0004](0004-product-scoped-installation.md#use-customer-owned-cli-assisted-integrations). Platform CA certificates, including OpenShift trust, may likewise remain declared trust inputs for integration and transition; removing them from unchanged consumers is not part of this record.

### Support assisted installation and existing-provider reuse

`rhai` may help install a qualified cert-manager and trust-manager provider where a product release includes one, and must support reusing a compatible existing deployment. Existing-provider reuse follows the qualified provider modes already defined by [ADR 0004](0004-product-scoped-installation.md) and the [shared glossary](../glossary.md): reuse never replaces, upgrades, or adopts the provider, and the installer records the external owner rather than absorbing the provider into the managed inventory.

### Require qualified production support

Findings reviewed 2026-12-18: the cert-manager Operator for Red Hat OpenShift can manage trust-manager as an optional operand, introduced in operator 1.19; the [official documentation](https://docs.redhat.com/en/documentation/openshift_container_platform/4.22/html/security_and_compliance/cert-manager-operator-for-red-hat-openshift#cert-manager-trust-manager) retrieved at that date describes the trust-manager operand as Technology Preview, outside production service-level agreements, and not installed by default.

A product release may target this contract on a platform only where a qualified, supported provider combination exists for it. Availability of an integration is not production support: upstream compatibility, a development branch, or a separately installed upstream chart does not satisfy this gate. The supported version matrix is a product qualification outcome, not a fixed requirement of this record.

### Adopt gradually

Fresh target component configurations follow this contract. Existing running workloads may retain legacy issuance and trust paths through conversion and move only in a separately planned, qualified lifecycle operation.

During management conversion under [ADR 0005](0005-same-minor-olm-helm-conversion.md), qualified certificate and trust configuration changes, and the rolling restarts they require, are permitted only for explicitly identified product control planes: controllers and webhooks. A control plane is eligible only when its controller or webhook process is architecturally separate from, and does not itself serve, application data-plane traffic; a component that mixes the two roles is treated as a running application workload. Their binary identities and executable digests stay unchanged; this is not a product upgrade or general reconfiguration permission. Conversion must never mutate, roll, restart, or recreate running application workloads, their sidecars, effective configuration or trust inputs, data, APIs, or endpoints, including indirect effects through shared Secrets and ConfigMaps or controller reactions. Ordinary workload activity, accepted writes, and existing certificate renewal are not frozen.

Each qualified conversion names the eligible control-plane objects and the protected workload resources and trust inputs; ambiguous or unsafe classification blocks or defers the change. Legacy issuance, renewal, and trust distribution remain owned and available while retained consumers need them. Pre-commit rollback and post-commit conversion return must restore usable control-plane issuance and trust under the same protections, including return after ordinary certificate renewal during the open return window: restored source reconciliation must not depend on expired certificate material or change protected workload trust inputs.

## Decision drivers

- One certificate contract per component across OpenShift and other Kubernetes platforms removes a duplicated implementation and qualification surface.
- cert-manager is the de facto standard for Kubernetes certificate issuance, and trust-manager is its established companion for trust distribution.
- Explicit trust sources and reload ownership replace implicit platform injection that hides failure modes.
- The same install model on OpenShift and conformant Kubernetes requires portable component contracts.
- Existing installations must migrate without workload disruption, so adoption must be gradual.

## Consequences

### Positive

- One issuance, distribution, and injection mechanism per component, qualified once across platforms.
- Trust bundles become declared, reviewable resources instead of platform-specific side effects.
- Component contracts make reload and rotation responsibilities explicit instead of implicit.
- The non-OpenShift code paths stop being a parallel implementation of the same behavior.

### Negative

- OpenShift clusters gain cert-manager and trust-manager as dependencies that a customer or provider must own and operate.
- Components must implement consumer reload and restart reactions that service-CA injection previously hid.
- Production adoption on OpenShift waits for a qualified, supported trust-manager combination; the documented operand is Technology Preview at review date.
- Trust-root rollover requires overlap handling and qualification rather than implicit platform rotation.
- Migration adds qualified conversion work before legacy service-CA machinery can be retired.

## Alternatives considered

| Criterion | Retain service-CA on OpenShift | cert-manager without standardized bundle distribution | cert-manager with trust-manager (proposed) |
| --- | --- | --- | --- |
| Portability | Two implementations and qualification surfaces per component | One issuance surface; trust distribution left per component | One contract across platforms |
| Ownership | Platform-owned and implicit | Provider-owned; trust handling ad hoc | Provider-owned with explicit component contracts |
| Operation | No added dependency on OpenShift | Adds cert-manager | Adds cert-manager and trust-manager |
| Security and trust scope | Defined by the platform | Per-component and uneven | Declared sources, reviewable bundles, no CA keys in bundles |
| Migration | None; status quo preserved | Rewrites issuance only | Rewrites issuance and trust; coexistence and rollover qualified |
| Recovery | Platform-managed rotation | Provider contracts only | Provider contracts plus rollover and return evidence |

Keeping the service CA on OpenShift remains the transition state for existing workloads. It is rejected as the permanent component contract because it preserves the split this record removes. cert-manager without standardized bundle distribution is rejected because trust distribution, the most-shared platform data in the current inventory, would remain ad hoc and platform-specific.

## Required proof

This proposal is ready for adoption only when validation shows:

1. A representative component deploys with cert-manager-issued serving, webhook, and metrics certificates on OpenShift and on a qualified non-OpenShift platform without rendering OpenShift-only certificate APIs.
2. `rhai`-assisted provider installation and reuse of a compatible pre-existing provider both complete with provider ownership unchanged and recorded.
3. After `rhai` exits, certificate renewal and trust-bundle updates reach consumers through the declared reload or restart path without installer involvement.
4. A CA root rollover keeps old and new roots trusted simultaneously, verifies consumers, and retires the old root only after consumers move.
5. Webhook, conversion, and aggregated API availability hold across issuance and trust changes.
6. Direct and GitOps deployment modes produce the same certificate and trust result.
7. A qualified conversion and its return run with mixed legacy workloads: declared control-plane certificate changes apply and verify, running application workloads receive no mutation, restart, or trust-input change, and legacy issuance and trust machinery remains available to retained consumers.
8. Conversion return after ordinary certificate renewal during the open return window restores usable source control-plane reconciliation without expired certificate material and without changing protected workload trust inputs.
9. A conversion or install with unqualified provider support, unknown provider ownership, or unclassified trust changes rejects before mutation.
10. A component that mixes control-plane and data-plane roles is classified as a running application workload and excluded from the conversion exception; a qualification attempt that includes it fails before mutation.

## Deferred decisions

- Issuer and CA topology, CA backend, and shared versus per-component issuers.
- Certificate durations, key algorithms, and renewal policy.
- Resource names and namespace scope for issuers, bundles, and trust sources.
- The exact qualified provider versions and the supported OpenShift trust-manager and operator combination.
- The component-by-component rollout schedule and the release that first requires the contract.
- Who publishes approved public CA material into the configured trust namespace.

## Reconsideration

Revisit this decision if qualified product support for trust-manager cannot be established on a required platform, a required component or provider cannot meet the contract, or migration and rotation evidence cannot preserve workload-continuity and recovery guarantees. Any replacement must still provide one portable certificate contract and explicit ownership and trust declarations.

## Relationship to existing work

- Narrows the service-serving-certificate adapter allowance in [installer architecture, section 6.13](../architecture/installer-architecture.md#613-keep-infrastructure-customer-owned-by-default) to ingress and customer-owned integrations; component-managed TLS follows this record on all platforms.
- Adds the qualified control-plane certificate and trust exception to [ADR 0005](0005-same-minor-olm-helm-conversion.md#change-management-not-workloads) without changing its running-workload guarantees, single-writer fencing, rollback, or return-window rules.
- Preserves [ADR 0004](0004-product-scoped-installation.md) customer-owned integration ownership: certificate providers are discovered, validated, and wired, never silently adopted.
