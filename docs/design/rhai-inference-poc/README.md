# RHAI Inference POC design package (#55)

This directory holds the design deliverables of [issue #55](https://github.com/red-hat-data-services/rhai-install/issues/55): the decomposition of the shipped 3.6 assembly and the proposed target architecture for RHAI Inference on OpenShift 4.22 and native Kubernetes (CPU, Helm 4). It is a **design package** — no chart, controller, metadata record or artifact has been implemented, and no cluster has run anything.

This package applies the fixed defaults and signed scope rules from the proposed *ADR 0009 — Compose products from versioned features and components*. The product and test targets follow [#42](https://github.com/red-hat-data-services/rhai-install/issues/42) and [#44](https://github.com/red-hat-data-services/rhai-install/issues/44). Both targets use the same `rhai-inference` product digest. Each needs its own platform evidence.

## Reading order

| File | What it holds | Task |
| --- | --- | --- |
| [sources.yaml](evidence/sources.yaml) | Verified 3.6 identities, evidence method, chain, findings, boundaries | 001 |
| [assembly-map.yaml](evidence/assembly-map.yaml) | All 37 duties with dispositions + post-install visibility inventory | 002 |
| [prerequisites.yaml](contracts/prerequisites.yaml) | Capability contracts: detection, readiness, outcomes, remediation | 003 |
| [ownership.yaml](contracts/ownership.yaml) | Post-exit owners per managed unit (CRDs, certs, credentials, readiness, cleanup, recovery) | 003 |
| [security-and-recovery.md](contracts/security-and-recovery.md) | Enforceable authority classes, lifecycle, recovery contracts | 003 |
| [composition.yaml](target/composition.yaml) | Selected CPU graph, runtime default, endpoint modes, profiles and artifact slots | 004 |
| [validation.yaml](contracts/validation.yaml) | Reference workload, regular-user probes and expected results | 004 |
| [design.md](design.md) | Consolidated narrative: decomposition (Part I), target selection (Part II), fork decision (Part III) | 002/004 |
| [target-contract.yaml](target/target-contract.yaml) | Authoritative integration: graph, profiles, ordering, gates, blockers, non-claims | 005 |
| [schema-spec.md](target/schema-spec.md) | Field-level specification for #57/#46 plus the embedded worked example (Product/bundle/components/provider/ownership records with the real POC values; illustrative, fails released-mode by design) | 005 |
| [approval-records.yaml](approval-records.yaml) | Review-set digest manifest and acceptance records | 005 |

## Status legend

Used across the YAML records: `verified-source` (identity confirmed against the published artifact or the exact commit that built it), `inspected` (exact commit read locally), `not-verified` (named gap; nothing may build on it without closing the gap), `proposed-pending-acceptance` (awaiting the recorded approvals).

## Boundaries

- **Models as a Service (MaaS) is explicitly not included in this POC** — not installed, not qualified, not advertised; see `target/target-contract.yaml` (`explicit_exclusions`). The optional `maas` bundle in the composition is an **inert mock** (one ConfigMap, `maturity: mock`) that demonstrates the optional-capability selection path only. Full MaaS surface inventory: `evidence/assembly-map.yaml` (`CHART-MAAS-AIGRID`, `DEP-RHCL`).
- Source identities are verified and digest-pinned; **target artifacts are named slots with producers** (#56–#59) — no fabricated digests.
- Design approval (when recorded) authorizes packaging to start under the gh-44 plan gates; it is not runtime compatibility, effective-authority proof, prediction correctness, publication or qualification.
- Entitled Red Hat images are consumed by digest only; no redistribution right is granted or assumed.
- Open blockers (platform versions, oracle golden value, model content digests, unassigned #46 owner) are recorded in [target-contract.yaml](target/target-contract.yaml) — they are facts to close downstream, not gaps papered over.

## Serving runtimes

The product pins the [serving-runtimes chart](design.md#serving-runtime-packaging) for `inference-serving`. It packages the standard RHAI runtimes and renders the Kubernetes resources qualified for the target. The CPU POC uses only the pinned default. The proposal defers independent runtime offers pending pilot evidence.

## Certificate providers

Following the [certificate management proposal in PR #61](https://github.com/red-hat-data-services/rhai-install/pull/61), KServe needs cert-manager and cainjector on both targets. Reuse an existing installation by default or set `certManager.enabled: true` to select a qualified shared chart. The issuer binding is a separate input. Application CA bundles activate the equivalent trust-manager choice. The current webhook needs only API trust injection.

See [provider inputs](target/schema-spec.md#certificate-provider-selection) and [ownership after installation](contracts/ownership.yaml).

## Gateway selection

For `endpoint.mode: httproute`, supply a customer Gateway by namespace and name (default), or set `gateway.enabled: true` to deploy the separate `inference-gateway` chart. KServe receives the same reference shape either way. The platform supplies the implementation and GatewayClass. For customer-defined routing on Kind, `endpoint.mode: none` skips both Gateway provisioning and KServe route creation.

See [configuration examples](target/schema-spec.md#gateway-selection) and [ownership and replacement](design.md#gateway-ownership-and-replacement). The POC targets fresh direct installs. GitOps uses the same selection rules in the proposed design.

## Downstream handoff

Each downstream issue receives named records from this package. Nothing here unblocks another workstream by itself: the gh-44 gates (execution approval, publication-arrangement confirmation, worktree-only implementation) still apply to #56–#59, and #45/#46 consume these records as inputs, not as authorization to skip their own acceptance.

## #45 — live cluster discovery and preflight (assigned: LukaszCmielowski)

Accepts and implements, verbatim:

- **Detection/readiness/outcome records** for all eight capabilities in `contracts/prerequisites.yaml`: read-only operations, required permissions, probe semantics, deadlines, and the four outcome codes with administrator remediation.
- **Applicability rule**: absent optional OpenShift/OLM APIs on native Kubernetes never mark discovery incomplete; forbidden required discovery and missing *selected* providers do block.
- **Certificate discovery** verifies external providers and issuers or checks the feasibility of explicit managed stages. Reject providers managed by another installation, even with matching pins. The product Certificate is verified only after deployment.
- **Gateway discovery** checks the existing parent in external mode or the class and planned identity in managed mode. Only the latter waits for creation during deployment.
- **Identity contract**: OpenShift `ClusterVersion/version.spec.clusterID`; qualified Kubernetes pre-existing `kube-system` Namespace UID (existing repository contract; unchanged by this design).
- **Existing-installation rule**: an observed RHOAI installation or unknown-owner provider blocks a fresh install; presence alone is never readiness (the shipped Unmanaged shortcut is explicitly not copied).

Acceptance evidence: #45's contact confirms in the task-005 review that these records are implementable as written, or files the corrections (which reopen the owning task).

## #46 — release loading and deterministic planning (owner: UNASSIGNED — blocker)

Consumes:

- The **selected graph** (`target/composition.yaml`): product, bundle and component identities, the pinned runtime default and input profiles for qualification.
- The [schema specification](target/schema-spec.md#payload-and-reference-resolution) covers release verification, scope matching, inventory and error handling. Check the minimum CLI version, validate customer inputs and record each deployment’s effective configuration digest. The #46 contact reviews the proposed source fields and supporting contracts.
- **Provider and ownership records** determine the selected deployment graph. Bind the Gateway choice, parent identity, controlled values and deployment owner into the plan. Omit the optional release when disabled.

Blocker: an accountable #46 owner must be named before task 005 can close.

## #56 — component packaging (per the gh-44 plan)

Receives:

- **Runtime packaging** covers the full pinned RHAI set, including variants supplied only as templates. Compare the inventory with the source definitions and verify the CPU render separately.
- **KServe packaging** follows the vendored import contract in `design.md` Part III. Set Standard mode and `serviceClusterIPNone: false` explicitly. Map each endpoint mode to the KServe flags in `target/composition.yaml` and use the pinned images from `evidence/sources.yaml`.
- **Certificate providers** require independent deployment identities, versioned CRD stages and complete image inventories for each advertised managed choice. Record the issuer source and component reload behavior.
- **Gateway charts** must keep provisioning separate. The optional `inference-gateway` chart renders one Gateway. The KServe chart consumes the resolved reference and never renders the Gateway.
- **CRD lifecycle artifact**: explicit stage, established-check, retention policy from `contracts/ownership.yaml` (`serving-crds`).
- **Portability checklist**: `KSM-XKS-OVERLAY-EXCLUSIONS` duties — no OpenShift-only objects, no service-CA annotations, no OLM APIs required.
- **Ordering**: the ordered stages from `target/target-contract.yaml`.

Not received: authorization to fork anything, or to invent digests for unbuilt bytes.

## #57 — metadata and offline validation (per the gh-44 plan)

Receives: `target/schema-spec.md` (implementable field semantics + valid/invalid cases), the composition/provider/ownership records as the first conforming instance set, and the cross-record rules (identity resolution, target matching, phase closure, slot discipline, approval binding).

## #58 — release engineering (per the gh-44 plan)

Publish a signed payload only after the release gates pass. Pin the product and qualification attachment by digest. Include scope rules, publisher values, customer input constraints, recovery and the complete executable inventory for each qualified target.

Receives: the named **artifact slots** (`target/composition.yaml`) with producers and requirements; prepared-byte sealing requirements (digest-only identities; the moving-tag evidence in `evidence/sources.yaml` motivates them); publication boundaries (no redistribution of entitled images; no public mirroring authorization).

## #59 — qualification (per the gh-44 plan)

Receives:

- **Reference verification** records the CPU model, prediction and running image digest for #48 to verify before CLI commit. After elevated access ends, have the regular user deploy a fresh instance of the same model and repeat the prediction. Denied pod admission and an unexpected digest must each prevent commit.
- **Fixture contract**: revision-pinned URI, request body, decoding controls, exact-match oracle policy with capture procedure, deadlines and capacity/ISA values (`contracts/validation.yaml`).
- **Effective-authority tests**: the positive/negative test requirements per identity class (`contracts/security-and-recovery.md` §2).
- **Certificate qualification** verifies that a second installation cannot reuse a managed provider or bypass that restriction by selecting external mode. It covers each advertised provider combination, existing-owner preservation, issuance, injection, rotation, trust overlap, reload after exit and safe cleanup. Compare direct and GitOps results when the GitOps lane is qualified.
- **Endpoint verification** covers each advertised external and managed binding on OpenShift and Kind. Check the installed parent reference, HTTPRoute attachment, prediction, Headed Service and provider isolation on removal. On Kind also exercise `none` plus port-forward without Gateway APIs or OpenShift APIs.

## Acceptance flow (task 005)

1. The review set and its digest manifest are prepared in `approval-records.yaml`.
2. The design owner (user) accepts the exact digest set — recorded with reviewer, date, scope and source.
3. The #45 contact (LukaszCmielowski) accepts the discovery/planning records — via an authenticated GitHub comment (posted only with separate approval) or explicit user-relayed confirmation.
4. The #46 contact accepts the schema/graph records — **blocked until an owner is named**.
5. Any correction reopens the owning task, invalidates the affected acceptance, and re-runs this flow. A "ready for review" state is not acceptance.
