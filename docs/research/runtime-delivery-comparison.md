---
title: Runtime delivery alternatives and pilot evidence
status: draft
date: 2026-12-19
role: research and pilot acceptance
---

# Runtime delivery alternatives and pilot evidence

The [architecture proposal](../architecture/product-composition-and-release-metadata.md) starts with fixed product pins, one signed release and independent platform qualification. This research compares the [earlier design](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/architecture/installer-architecture.md) with the deferred offer experiment in [snapshots A through F](../architecture/product-composition-and-release-metadata.md#how-the-snapshot-changes). No live evidence of savings is available.

## Why separate runtime delivery from product releases?

OpenShift AI `3.8.2` runs KServe `0.15.0` with NVIDIA and AMD serving registrations. A new `vllm-nvidia@2.7.1` chart supports another GPU on AMD64. The controller and APIs already meet its requirements. **Can the customer update just the NVIDIA runtime and stay on `3.8.2`?**

The [earlier draft](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/architecture/installer-architecture.md#21-incremental-releases) already limits work to affected components. It uses a z-stream for a security fix and a prerelease for a managed Technology Preview refresh. It carries unchanged artifacts forward. A newly released runtime outside the approved set still needs a new product version. The draft leaves the release classification of a new generally available GPU option open.

**With fixed pins the customer takes a product release.** The alternative explored here uses a signed payload to qualify an additional choice for `3.8.2`. The administrator reviews one runtime change. The AMD registration, KServe and product defaults stay pinned. A later product can adopt the new default.

The design assumes that adding a CPU architecture to an established control plane is relatively infrequent. Once teams have ported their controllers and set up builds and tests, they can reuse that work across releases. Individual components may gain support at different times. Each release still needs evidence for the platforms it advertises. Serving runtimes and notebook images can change repeatedly while that control plane stays stable.

## Comparison with the earlier draft

### What the earlier model guarantees

The earlier draft, proposed in [the original ADR 0006](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/adr/0006-independent-variant-promotion.md), lets a product ship on one platform while another is still being qualified. It splits the release decision across three signed artifacts. A **slot** is a permitted combination of CPU architecture and accelerator profile. The CLI currently implements a prototype. This comparison concerns the two proposed architectures. [Initiative brief](../initiative-brief.md) · [Prototype scope](../../cmd/rhai/README.md#prototype-scope)

1. The **parent product release** fixes the feature bundles, eligible component releases, defaults, supported transitions and permitted slots. Each component release identifies its contract, build inputs and expected outputs.
2. A **variant manifest** references the parent and fills one slot with exact chart, image and lifecycle artifact digests, platform constraints and evidence. A team can revise a candidate while that slot awaits qualification.
3. A **promotion record** authorizes one manifest for that parent and slot. The installer verifies and pins all three digests. Together they form the earlier draft's *platform payload*. A discovery catalog helps locate them.

This distinction matters after publication. An ARM64 slot declared at launch can receive its first promotion later. An already promoted AMD64 slot can have only one approved manifest for that parent. An administrator can switch to a previously qualified alternative when the resulting installation remains supported. Adding a newly published component outside that set requires a new product release. [Variant artifact contract](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/architecture/variant-promotion.md) · [Product qualification](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/adr/0004-product-scoped-installation.md#allow-independently-targeted-lifecycle-operations-within-the-product-boundary) · [Platform payload](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/glossary.md#platform-payload)

### One runtime release under both models

Assume the relevant AMD64 accelerator slot (for example, `linux-amd64-nvidia`) has already been promoted and `2.7.1` falls outside the parent’s qualified set. Both designs let the publisher build the runtime independently, reuse the KServe build and test the affected integration. The difference is **whether a product release is needed**.

| Step | Earlier draft | Deferred offer experiment |
| --- | --- | --- |
| Qualify the pairing | Expand the eligible set in a new parent product release. Qualify the new AMD64 inventory against it. | Qualify `vllm-nvidia@2.7.1` for the existing `3.8.2` serving feature on AMD64. |
| Publish the result | Publish the new parent, AMD64 variant and its promotion. The original slot stays frozen. | Publish a signed `Payload` snapshot with the new offer. It references the same `3.8.2` product digest. |
| Plan the customer's update | Target the new product version. The plan can reuse the existing controller and change only affected deployments. | Stay on `3.8.2`, select the offer and review the runtime deployment change. |
| Reproduce the selection | Record the parent, variant, promotion and installed artifact identities. | Record the snapshot, product, qualification and selected component artifact identities. |

If `2.7.1` instead requires a newer KServe release outside the product's approved composition, **both paths require a product release**. The offer experiment saves a product release only when the runtime fits an existing feature's approved scope.

### Where the responsibilities go

| Earlier draft | Signed release with experimental offers | Practical effect |
| --- | --- | --- |
| Product identity and parent release | `Product` carries a stable name and one immutable version. | A release file defines the composition and default versions. |
| Reusable feature bundle | `FeatureBundle` names requirements. Each product binds versions. | Two products can already share a bundle. The YAML makes their distinct bindings visible. |
| Component release and variant output | `Component` pins a common chart and any target-specific charts. | A runtime uses the same record. Its role follows from the reference to it. |
| Variant manifest | The payload binds the product to its qualified platforms and executable inventory. | Each qualified target resolves to one chart and executable inventory per component. |
| Promotion record | Productization publishes approved entries in the signed snapshot. | Scope rules cover all combinations and permitted changes. The installer checks the customer's choices. |
| Platform payload resolved per slot | One OCI `Payload` lists several product releases and their offers. | One discovery entry point. An offline export still needs the selected products, charts, images and recovery material. |

### When architectures arrive at different times

Suppose KServe is ready for ARM64 in June and the notebook controller follows in July. In the earlier draft, a declared ARM64 slot can wait for its remaining components while AMD64 ships. Under the signed release rules, productization tracks component readiness and lists ARM64 for the product once its advertised composition, including the optional workbenches feature and pinned defaults, qualifies there.

- **Existing pins work on ARM64.** If the same chart and image references already cover ARM64, completing qualification updates the payload and its qualification reference. The product digest stays the same. Optional runtime offers have their own platform lists.
- **A component needs new artifacts.** A new notebook controller release or a changed product pin goes through a product release. A distinct ARM64 chart already pinned in that component release can qualify later. Adding a chart to a published component requires a new component version.
- **Only serving is ready.** The example cannot advertise an ARM64 edition of this product with just serving. Earlier partial availability would require explicit feature-level support rules. A separately qualified serving-only product can ship independently.

### What gets simpler?

Both models expose default versions in the product release. For a platform-specific alternative, the earlier draft lists eligible versions in the parent, pins executable digests in the variant and authorizes that variant through its promotion. The experimental payload puts the runtime offer, eligible platforms and referenced chart digest in one file. This is most useful when runtime choices change frequently while the control plane stays stable. [Parent release](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/architecture/installer-architecture.md#111-parent-product-release) · [Variant discovery](https://github.com/red-hat-data-services/rhai-install/blob/cb50c4f01311d9529c09f539f49938dd7c25d746/docs/architecture/variant-promotion.md#discovery-and-channels)

For one new runtime on one already promoted slot with a direct upgrade path, the earlier draft publishes a new parent, variant and promotion. The offer experiment reuses the parent product file and publishes a new qualification attachment and payload. Both publish the changed component and evidence. Both still require **one reviewed plan, verification and one commit**. Neither needs to restart an unaffected controller. [Upgrade contract](../architecture/installer-architecture.md#152-upgrade)

Measure the same change through a fixed-pin z-stream and a same-version offer. Include time to availability, engineering hours, mirror size, qualification runs, retirement and recovery across supported patches. [Experiment thresholds](../pilot-proposal.md#when-to-extend-the-release-model) determine whether there is a case for changing the baseline.

## Counting supported states

In [snapshot D](../architecture/product-composition-and-release-metadata.md#which-runtimes-can-coexist) a mixed AMD64 cluster can enable serving, workbenches or both. Serving includes both GPU names. Each name has two fresh versions. Only NVIDIA has a third, retired version that can stay installed.

| Case | Count | Calculation |
| --- | ---: | --- |
| Fresh selections | 14 | `(1 + 2 × 2) × (1 + 2) − 1` |
| Supported installations | 20 | `(1 + 3 × 2) × (1 + 2) − 1` |
| Forward changes with the same enabled features | 43 | `(1 + 5 × 3) × (1 + 3) − 1 − 20` |
| Forward changes including feature changes | 153 | `26 × 8 − 15 − 21 + 1 − 20` |

For this count, allow simultaneous forward moves in one step and retention of an installed version. Never select a retired version afresh. NVIDIA permits three unchanged pairs and two moves to the newest version. AMD and the notebook each permit two unchanged pairs and one move. Exclude an empty installation and no-ops.

With feature changes, serving has 15 enabled pairs, six disables, four enables and one absent pair. Workbenches has three enabled pairs, two disables, two enables and one absent pair. Of the 208 pairs, 15 start empty and 21 end empty. Add the doubly excluded empty pair back once, then subtract 20 no-ops.

These totals measure the support obligation. A publisher that enumerates transitions repeats common facts across these pairs. The [scope rules](../architecture/product-composition-and-release-metadata.md#from-customer-selection-to-a-verified-plan) represent the same permission with lists of choices and moves. This alone saves no tests. If any permitted pairing fails, withhold or narrow the affected choice.

## Tradeoffs and open decisions

| Choice | Reason to start here | What would change the design |
| --- | --- | --- |
| Optional runtime offers | A same-version update might reach customers earlier. | Retain fixed pins unless the [comparison](../pilot-proposal.md#when-to-extend-the-release-model) meets both time and effort thresholds. |
| One signed multi-product snapshot | Customers have one entry point and can mirror a selected subset. | Rehearse concurrent and failed releases against the catalog alternative below. |
| Immutable component bindings | A later qualification can select an existing target binding. | If builds routinely diverge after component publication, compare the cost of new releases with independent variant promotion. |
| Publisher decides compatibility | CLI verifies scope, artifacts and live conditions. | Measure joint tests and review errors. A missing dependency can make an entire signed scope unsafe. |
| Maintenance continuity | Preserve installed runtime choices through a patch. | Measure outstanding migrations and delays to urgent fixes. Exercise a qualified remediation path when retaining a vulnerable artifact would be unsafe. |
| Offline visibility | The pinned payload works without an online check. | Rehearse a later [withdrawal](../architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release). Measure how long a customer takes to refresh a mirror and see the warning. |

### Could products publish independently?

The [proposed design](../adr/0006-independent-variant-promotion.md) signs one multi-product payload. A catalog would instead point to a separate payload for each product by digest. Compare the cost of the extra lookup, signatures and mirror dependencies before considering that alternative.

| Scenario | Multi-product snapshot | Catalog and product payloads |
| --- | --- | --- |
| OpenShift AI and Inference publish concurrently | A common authority signs the combined snapshot. A publisher that loses a conditional channel update must carry forward the winning entries and sign again. | Teams sign their payloads independently. The catalog publisher retries the conflicting pointer update against the latest revision, preserving the other product's digest. |
| Inference signing fails | Keep its last approved entry while publishing OpenShift AI. A failure of the common signer stalls both. | Keep the prior Inference pointer. Publish the verified OpenShift AI pointer independently. A failed catalog update delays discovery of new payloads. |
| Selected payload is missing or invalid | Block use of an invalid shared snapshot for every product. | Block the affected product. Other valid entries remain usable if the catalog itself verifies. |

The publisher verifies referenced content before updating discovery. Carry forward withdrawals when combining entries. Start with one snapshot. Revisit the catalog only if rehearsals show repeated cross-product delays that justify the additional complexity.

## Deferred experiment

Use repository baseline `4d2a6117346dc39f0881fcb64f2d6e8aaa0e23ff` for the historical comparison. Only after a documented need, start this experiment with a connected OpenShift installation and two coexisting serving registrations. The [first live POC](../pilot-proposal.md#first-live-poc) needs only one CPU default.

### How often do registrations interact?

A local check rendered three KServe chart revisions with Helm 4.3.3. For each distinct pair of enabled `ClusterServingRuntime` objects, it checked whether both enable automatic selection for the same model format and version, share a protocol and have the same multi-model setting. A pair counts once even if two protocols overlap. This follows the [KServe priority check](https://github.com/opendatahub-io/kserve/blob/ddb1c88a6828263f1c841527ebe53d0de8681940/pkg/webhook/admission/servingruntime/servingruntime_webhook.go#L181-L207).

| Chart revision | Registrations | Pairs | Pairs with overlapping selection |
| --- | ---: | ---: | ---: |
| [0.15.2](https://github.com/opendatahub-io/kserve/tree/9682be26da593e5dd52555848cfc39a0b9fef9cd/charts/kserve-resources) | 11 | 55 | 4 |
| [0.20.0](https://github.com/opendatahub-io/kserve/tree/4b8551567391fb0d60b587441c3b68a6b1e2d97c/charts/kserve-runtime-configs) | 14 | 91 | 4 |
| [0.21.0](https://github.com/opendatahub-io/kserve/tree/dec167bb821c8d6f267ee7eaf8a1281756318284/charts/kserve-runtime-configs) | 15 | 105 | 4 |

For the first revision use `helm template check charts/kserve-resources --show-only templates/clusterservingruntimes.yaml`. For the others use `helm template check charts/kserve-runtime-configs --set kserve.servingruntime.enabled=true` from the linked checkout.

All four pairs had distinct priorities. For example, MLServer and SKLearnServer own different objects but can both serve the same format. This measures one kind of interaction inside a chart. The experiment must measure interactions **between independently released charts**, including shared writes, controllers and recovery. No reduction in qualification time has been demonstrated.

### Evidence to collect

| Scenario | Passing result |
| --- | --- |
| Publication | Trace sources, digests, values, rendered resources and evidence. Reject conflicting bindings, a shared API change, a failing pair of offers and an unqualified update from a supported source. After D, reject reuse of `vllm-nvidia@2.6.1` with a different chart digest. Changed content needs a new version. |
| Customer input and source state | Install in two allowed namespaces. Confirm distinct effective configuration digests under the same scope rules. Reach identical installed state through two histories and match the same next transition. Reject an unknown input, a protected override and drift after approval. |
| Artifact selection | Test a common chart with distinct CPU image digests and an ARM64 chart override. Reject duplicate matches, missing inventories and fallback after a failed override fetch. |
| Deployment scope | Accept an in-range OpenShift patch without republication. Reject an excluded version, an unsupported distribution or a missing driver before writes. Drain the only eligible AMD64 node with an otherwise suitable ARM64 node available. Check the predictor pod constraints and scheduling events. |
| Independent delivery | Update NVIDIA with AMD and workbenches active. Count shared references, behavioral interactions and joint tests. Inject a duplicate owner and a conflicting selection priority separately. Compare time, approvals and artifacts with the incremental product release path. |
| Maintenance | Exercise E from active and retired NVIDIA versions. Verify retention, replacement and rollback. Remove each path in turn and reject general availability for that scope. Check a targeted fix reaches only covered sources. Stage the three accelerator scopes separately. Upgrade ARM64 at F and verify inference while AMD64-only offers remain unavailable. |
| Workload behavior | Run a prediction as a regular user. Check the actual image digest, service account, admitted SCC, UID and volume access. Probe existing and unrelated consumers through update, restart and rollback. Unaffected Helm revisions, GitOps chart and values digests, pod UIDs and field owners stay unchanged. |
| Shared ownership | Enable two features in one installation as consumers of one shared component. Verify a single deployment and owner. Disable one consumer and confirm the other works without a restart. Check the surviving installation ID, release, scope and provider references in status, then upgrade the product in direct and GitOps runs and probe the remaining feature again. |
| Retention | Update AMD from `2.4.0` to `2.6.1` with retired NVIDIA `2.6.1`. Verify the NVIDIA digest and revision stay fixed. Remove the `retainOnly` entry and require a blocked plan with remediation. |
| Pinned plan | Add a notebook offer after approval of a serving-only change. The customer uses the same payload and plan digest. A changed plan or incompatible driver blocks execution. A modified chart fails digest verification. |
| Retirement | A runner using D blocks new NVIDIA `2.6.1` selections. AMD `2.6.1` stays selectable. A valid plan pinned to C still follows C even after D is published. |
| Recovery | Interrupt after the first write and before journal acknowledgement. Recover on a clean runner. Before commit, create a consumer requiring the newly supported GPU. Either defer that use until commit or prove rollback preserves its resource and inference. |
| GitOps | Review the rendered plan in Git. Exercise runner interruption and recovery with sync held until prerequisites pass. Verify the observed Argo CD revision and workload before commit. During rollback, prevent a queued NVIDIA `2.7.1` sync from overwriting restored `2.6.1`. |
| Mirroring | Reject an invalid payload signature before export. Compare tested, published, mirrored and consumed chart manifest and image digests across E and F. With referrers disabled, omit D's attachment. Reject fallback to C, then restore D by digest. |
| Offline recovery | [Prepare two mirrors](../cli/cli-walkthrough.md#prepare-a-disconnected-runtime-update) for NVIDIA `2.7.1` from `2.5.0` and retired `2.6.1`. Reject ambiguous input and a swapped source. On a clean runner with D and its mirrored inputs, resolve retired `2.6.1` by its complete chart reference. Without upstream access, update and restore each recorded predecessor from its own recovery inputs. Verify inference and running digests. Corrupt the rollback chart and block its use. Redacted must-gather shows owner, platform, source and target digests, pinned payload digest, failed checkpoint and remediation. |
| Reproducibility | Give an outside operator a pinned revision, commands and expected results for discovery, default install, explicit selection, upgrade, offer retirement and recovery. Confirm JSON outcomes and exit codes. Repeat with a workbench image before claiming equivalent behavior. |

Use explicitly selected signed snapshots in the first rehearsal. Preserve the approved plan, pinned payload and durable recovery checkpoint. Check the Leases and journal before a replacement runner writes.

### Returning to OLM

Complete the separately approved same-minor conversion and save a return plan. Preview a runtime change and reject it before writes. Confirm the plan remains eligible within the return window. Then approve a change after reviewing the warning that it ends eligibility. Interrupt after approval or Git staging, before activation. A clean runner must still find the plan eligible. Repeat after the first change to Helm-managed state and before journal acknowledgement. From a clean runner, confirm the saved return plan is invalid, even after rolling back the runtime change. Exercise expiry separately. [Pilot migration lane](../pilot-proposal.md#5-exercise-the-openshift-ai-migration-lane) · [Conversion return window](../adr/0005-same-minor-olm-helm-conversion.md#bound-the-return-window) · [CLI recovery](../cli/cli-interface.md#rhai-resume-rhai-commit-and-rhai-rollback)

### Local checks

The example product and payload streams contain 16 documents of four kinds. A local model of the mixed AMD64 scope retained all runtime versions for 14 of 20 supported installations in E. The other six replaced NVIDIA `2.6.1`. Removing the replacement or an active choice left sources uncovered. Single-accelerator scopes cannot cover a mixed installation.

An earlier ORAS rehearsal pushed and pulled the two example products, a simulated patch, seven mock qualification artifacts and snapshots A through F by digest in a local OCI layout. The exercise used placeholder chart digests and synthetic qualification data. It predates the current scope rules. Live signing, registry transfer, compatibility testing and cluster behavior remain pilot work.

### Research references

- Native serving registrations and workbench images provide two places to test independent delivery. [KServe runtimes](https://kserve.github.io/website/docs/concepts/resources/servingruntime) · [OpenShift AI workbench images](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/managing_openshift_ai/creating-custom-workbench-images)
- OCI indexes can group platform manifests. Device selection belongs to workload configuration. [OCI image index](https://github.com/opencontainers/image-spec/blob/v1.1.1/image-index.md) · [Kubernetes DRA](https://kubernetes.io/docs/concepts/resource-management/dynamic-resource-allocation/dra-api/)
- Compare capability ranges and pipeline release admission when evaluating alternatives. [OSGi version constraints](https://docs.osgi.org/specification/osgi.core/8.0.0/framework.module.html#framework.module.versionconstraints) · [Konflux release admission](https://konflux-ci.dev/docs/releasing/create-release-plan-admission/)
