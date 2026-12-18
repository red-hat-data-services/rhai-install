---
title: Product composition and release metadata
status: accepted
date: 2026-12-18
role: architecture design
---

# Product composition and release metadata

> **Accepted on 2026-12-18.** [ADR 0009](../adr/0009-product-composition-and-release-metadata.md) records the decision to adopt this model, drafted here as research on 2026-12-17. It replaces the parent, variant and promotion release model proposed by [ADR 0006](../adr/0006-independent-variant-promotion.md); the [comparison below](#comparison-with-the-superseded-variant-promotion-model) preserves that analysis. The YAML examples are illustrative: schemas, wire formats and offline freshness rules remain open decisions, and live qualification evidence is still required for pilot acceptance.

## Why separate runtime delivery from product releases?

OpenShift AI `3.8.2` runs KServe `0.15.0` with NVIDIA and AMD serving registrations. A new `vllm-nvidia@2.7.1` chart supports another GPU on AMD64. The controller and APIs already meet its requirements. **Can the customer update just the NVIDIA runtime and stay on `3.8.2`?**

The [installer architecture](installer-architecture.md#21-incremental-releases) already limits work to affected components. It uses a z-stream for a security fix and a prerelease for a managed Technology Preview refresh. It carries unchanged artifacts forward. Under this model, a newly released runtime inside an approved feature's scope no longer needs a new product version; one outside that scope still does. This design records how the additional choice is qualified and published.

A signed payload qualifies that additional choice for `3.8.2`. The administrator reviews one runtime change. The AMD registration, KServe and product defaults stay pinned. A later product can adopt the new default. The release examples are illustrative.

The design assumes that adding a CPU architecture to an established control plane is relatively infrequent. Once teams have ported their controllers and set up builds and tests, they can reuse that work across releases. Individual components may gain support at different times. Each release still needs evidence for the platforms it advertises. Serving runtimes and notebook images can change repeatedly while that control plane stays stable.

## Comparison with the superseded variant-promotion model

### What the superseded model guarantees

The superseded model, proposed in [ADR 0006](../adr/0006-independent-variant-promotion.md) with its [artifact contract](variant-promotion.md), let a product ship on one platform while another was still being qualified. It splits the release decision across three signed artifacts. A **slot** is a permitted combination of CPU architecture and accelerator profile. The CLI mock's release fixtures still model that design. This comparison concerns the superseded and accepted architectures. [Initiative brief](../initiative-brief.md) · [Prototype scope](../../cmd/rhai/README.md#prototype-scope)

1. The **parent product release** fixes the feature bundles, eligible component releases, defaults, supported transitions and permitted slots. Each component release identifies its contract, build inputs and expected outputs.
2. A **variant manifest** references the parent and fills one slot with exact chart, image and lifecycle artifact digests, platform constraints and evidence. A team can revise a candidate while that slot awaits qualification.
3. A **promotion record** authorizes one manifest for that parent and slot. The installer verifies and pins all three digests. Together they form the superseded model's *platform payload*. A discovery catalog helps locate them.

This distinction matters after publication. An ARM64 slot declared at launch can receive its first promotion later. An already promoted AMD64 slot can have only one approved manifest for that parent. An administrator can switch to a previously qualified alternative when the resulting installation remains supported. Adding a newly published component outside that set requires a new product release. [Variant artifact contract](variant-promotion.md) · [Product qualification](../adr/0004-product-scoped-installation.md#allow-independently-targeted-lifecycle-operations-within-the-product-boundary) · [Platform payload](../glossary.md#platform-payload)

### One runtime release under both models

Assume the relevant AMD64 accelerator slot (for example, `linux-amd64-nvidia`) has already been promoted and `2.7.1` falls outside the parent’s qualified set. Both designs let the publisher build the runtime independently, reuse the KServe build and test the affected integration. The difference is **which signed decision can authorize the new runtime**.

| Step | Superseded model | Accepted model |
| --- | --- | --- |
| Qualify the pairing | Expand the eligible set in a new parent product release. Qualify the new AMD64 inventory against it. | Qualify `vllm-nvidia@2.7.1` for the existing `3.8.2` serving feature on AMD64. |
| Publish the result | Publish the new parent, AMD64 variant and its promotion. The original slot stays frozen. | Publish a signed `Payload` snapshot with the new offer. It references the same `3.8.2` product digest. |
| Plan the customer's update | Target the new product version. The plan can reuse the existing controller and change only affected deployments. | Stay on `3.8.2`, select the offer and review the runtime deployment change. |
| Reproduce the selection | Record the parent, variant, promotion and installed artifact identities. | Record the snapshot, product, qualification and selected component artifact identities. |

If `2.7.1` instead requires a newer KServe release outside the product's approved composition, **both paths require a product release**. The payload saves a product release only when the runtime fits an existing feature's approved scope.

### Where the responsibilities go

| Superseded model | Accepted model | Practical effect |
| --- | --- | --- |
| Product identity and parent release | `Product` carries a stable name and one immutable version. | A release file defines the composition and default versions. |
| Reusable feature bundle | `FeatureBundle` names requirements. Each product binds versions. | Two products can already share a bundle. The YAML makes their distinct bindings visible. |
| Component release and variant output | `Component` pins a common chart and any target-specific charts. | A runtime uses the same record. Its role follows from the reference to it. |
| Variant manifest | The payload binds the product to its qualified platforms and executable inventory. | Each qualified target resolves to one chart and executable inventory per component. |
| Promotion record | Productization publishes approved entries in the signed snapshot. | The publisher maintains exact offers and their retirement. The installer consumes the result. |
| Platform payload resolved per slot | One OCI `Payload` lists several product releases and their offers. | One discovery entry point. An offline export still needs the selected products, charts, images and recovery material. |

### When architectures arrive at different times

Suppose KServe is ready for ARM64 in June and the notebook controller follows in July. In the superseded model, a declared ARM64 slot can wait for its remaining components while AMD64 ships. In the accepted model, productization tracks component readiness and lists ARM64 for the product once its advertised composition, including the optional workbenches feature and pinned defaults, qualifies there.

- **Existing pins work on ARM64.** If the same chart and image references already cover ARM64, completing qualification updates the payload and its qualification reference. The product digest stays the same. Optional runtime offers have their own platform lists.
- **A component needs new artifacts.** A new notebook controller release or a changed product pin goes through a product release. A distinct ARM64 chart already pinned in that component release can qualify later. Adding a chart to a published component requires a new component version.
- **Only serving is ready.** The example cannot advertise an ARM64 edition of this product with just serving. Earlier partial availability would require explicit feature-level support rules. A separately qualified serving-only product can ship independently.

### What gets simpler?

Both models expose default versions in the product release. For a platform-specific alternative, the superseded model lists eligible versions in the parent, pins executable digests in the variant and authorizes that variant through its promotion. The accepted payload puts the runtime offer, eligible platforms and referenced chart digest in one file. This is most useful when runtime choices change frequently while the control plane stays stable. [Parent release](variant-promotion.md#parent-product-release) · [Variant discovery](variant-promotion.md#discovery-and-channels)

For one new runtime on one already promoted slot with a direct upgrade path, the superseded model publishes a new parent, variant and promotion. The accepted model reuses the parent product file and publishes a new qualification attachment and payload. Both publish the changed component and evidence. Both still require **one reviewed plan, verification and one commit**. Neither needs to restart an unaffected controller. [Upgrade contract](installer-architecture.md#152-upgrade)

The potential saving is the time to qualify and distribute an offer without coordinating another product version. Maintaining offers across supported patches adds work. For the same runtime change, measure build-to-availability time, artifacts including attachments, approval steps, test runs and affected deployments in both rehearsals. If the measured saving is small, reconsider this direction; the superseded design already handles divergent platform inventories. [Independent deployments](../adr/0003-helm-orchestration-and-journal.md) · [Platform inventories](variant-promotion.md#variant-manifest)

## Design principles

- **Publish immutable releases.** Each new payload is a snapshot with its own digest. A product version keeps its composition and defaults.
- **Qualify once at publication.** The productization pipeline signs the supported combinations. The installer uses that decision for the selected target.
- **Keep installation explicit.** Publication changes availability. A customer-approved operation changes the cluster.
- **Leave placement to the runtime environment.** Runtime charts supply native configuration. Kubernetes and service controllers reconcile workloads and choose nodes.

## Four metadata kinds and the runtime role

**A runtime is a component.** The reference tells the reader how the product uses it. The same chart release can be a default in one product and an optional offer in another. Its `Component` definition stays identical.

![A signed Payload references two Products. Each selects FeatureBundles and binds Component versions. Green boxes show components used as runtime defaults or additional offers.](../research/images/runtime-metadata-relationships.svg)

| Concept | YAML kind | Responsibility |
| --- | --- | --- |
| Product | `Product` | Selects versioned features, binds their required components and chooses defaults. |
| Feature bundle | `FeatureBundle` | Declares the capability, required and optional components, dependencies and runtime roles. |
| Component | `Component` | Pins the chart bindings for one implementation release. |
| Runtime | `Component` | Supplies a serving registration, notebook image or similar implementation for an existing feature. |
| Offer | Entry in `Payload` | Makes one exact runtime release selectable for a specific product release, feature and platform within its signed scope. |
| Payload | `Payload` | Lists product releases, qualified platforms, qualification references and current offers. |

### How to resolve a component

Start with the exact product entry in `Payload.spec.products[]`. Follow its digest-pinned reference to the product file. Each reference below resolves by name and version to a `Component` document in the indicated file.

| Reference | Role | Example | Resolve in |
| --- | --- | --- | --- |
| `Product.spec.features[].components[]` | Required or selected optional implementation | `kserve@0.15.0` | Product file |
| `Product.spec.features[].runtime.defaults[]` | Registrations installed by default with the feature | `vllm-nvidia@2.5.0` | Product file |
| `Payload.spec.products[].runtimes[]` | Additional choice for that product, feature and platform | `vllm-nvidia@2.7.1` | Payload file |

For OpenShift AI `3.8.2`, the reusable `gpu-model-serving@1.0.0` bundle requires `kserve` by name. The product binds KServe and two independently versioned charts. Each chart owns a distinct registration and has its own deployment identity. For example, the [CUDA](https://github.com/opendatahub-io/odh-model-controller/blob/c8eeeb632459e3018c511b9c3b0f7b12add1f95b/config/runtimes/vllm/csr-kserve-vllm-cuda.yaml) and [ROCm](https://github.com/opendatahub-io/odh-model-controller/blob/c8eeeb632459e3018c511b9c3b0f7b12add1f95b/config/runtimes/vllm/csr-kserve-vllm-rocm.yaml) manifests already use distinct names and images. Packaging them separately is adopted here. Within one feature instance the pilot selects one version **per runtime name**. Different names can coexist.

An offer for an existing name replaces only the selected version of that name. A new name adds an optional registration to an existing feature if the product already supports its requirements. New selections require explicit approval. Updates preserve other installed choices. The publisher rejects offers that change the controller, shared API or provider ownership.

## What triggers a release?

| Change | Publication | What customers see |
| --- | --- | --- |
| A controller or runtime chart is ready | Independent component release | Available for product qualification |
| Update a product-pinned component or fix a runtime default | Product z-stream for an eligible patch, then payload refresh | A new product version with new pins |
| Introduce a feature or add a required component to a bundle | Product minor or major release, then payload refresh | A new selectable composition |
| Qualify an optional runtime, including a new patch of that runtime | Payload refresh for the affected product entries | An explicit runtime choice |
| Qualify another platform using the same product artifacts | Payload refresh | The product becomes selectable there. The signed scope determines applicable defaults and offers. |
| Retire an offer | Payload refresh | Future selections from this snapshot exclude that offer. |

### Who validates what?

**The publisher decides which combinations are supported. The CLI verifies that the decision applies here.** Publication is the pipeline action of releasing an approved choice.

| Owner | Responsibility |
| --- | --- |
| Build pipeline | Build and test immutable charts and images, record digests and provenance. |
| Productization pipeline | Check schemas, release identity, references, bindings, platforms, compatibility, rendered scope and recovery paths. Publish the exact approved combinations in the signed snapshot. |
| `rhai` | Authenticate the snapshot under current trust policy. Resolve the requested product and feature, check the selected platform and live installation, and verify fetched artifacts against their trusted digests. |
| Deployer | Apply the reviewed plan under the existing owner and verify the resulting workload. |

### What the signature covers

Each entry in the signed payload pins a product digest, platform list, exact offers and one `qualification.ref`. The reference identifies an immutable OCI attachment by manifest digest. The attachment lists independently approved scopes for that product. Each scope binds a CPU platform, accelerator requirements, applicable runtime names and exact decisions to a stable digest. Two product versions can share a chart without sharing an approval.

| Input | What it contains | Who reads it |
| --- | --- | --- |
| Signed payload and referenced release files | Selectable versions, product and chart digests, platforms and qualification reference | CLI and publisher |
| Selected qualification attachment | Product digest, exact executable inventory, distribution and deployer versions, controlled values, required APIs and driver capabilities, supported source and target digests, retention, recovery and permitted transitions | CLI matches the relevant decision to live facts and pins it in the plan and installation record |
| Evidence referenced by digest | Component contracts, rendered ownership, integration results and reasons for reusing earlier results | Publisher and auditors |

On install, the CLI matches the requested platform and registrations to one approved scope and shows the applicable defaults and offers. It asks for a choice if the target is ambiguous. On upgrade, the recorded scope and installed registrations must match the signed source decision. Changing the accelerator set requires an approved transition. The CLI cannot combine separate approvals or silently drop a registration to make a plan fit.

For example, two AMD64 clusters can run different OpenShift versions. A missing driver or unsupported distribution blocks the selected operation. Missing, ambiguous or mismatched decisions also stop the plan before writes. The CLI checks live ownership, drift, trust and artifact bytes again at execution. It never reconstructs compatibility from version order or reruns the publisher's tests. The [worked decision](#from-customer-selection-to-a-verified-plan) illustrates the required inputs. Its wire format remains a pilot choice. [Artifact trust policy](installer-architecture.md#119-artifact-trust-policy)

### How the publisher qualifies an update

Keep the existing [component contract](installer-architecture.md#114-component-contract) and [deployment profile](installer-architecture.md#612-make-managed-unit-scope-explicit) for each runtime. The short `Component` records below are the chart lookup portion. The pipeline uses the full contracts.

For each release and target, require a digest-bound contract listing the APIs provided and consumed, objects and fields read or written, hooks, shared providers and version constraints, and state restored together before commit. Include runtime selection rules such as formats, protocols, automatic selection and priority. A missing declaration leaves the interaction unknown.

Build a graph from these contracts and rendered resources. Connect providers and consumers, competing selectors, shared writers and deployments that must recover together. Follow changes through the graph, including consumers affected by a shared provider's behavior. Reuse earlier results only when their artifacts, settings and environment still match and no affected path reaches them. Record the compared inputs and why traversal stopped. For example, changing a selector priority can require joint NVIDIA and AMD tests even with disjoint writes.

1. **Render with the qualified inputs.** Compare resource identities, owned fields, shared references and hook effects across the supported deployments. Reject two charts claiming the same object. Consumers must reference shared providers under one owner.
2. **Trace affected dependencies and behavior.** Test the changed registration with KServe, driver requirements and any peers whose selection, APIs, shared state or recovery can change. Two distinct registrations can compete for the same model format. Include all affected consumers together where a shared dependency couples them.
3. **Reuse evidence only where independence holds.** An unchanged notebook deployment with separate ownership and no affected dependency can keep its evidence. For an unknown interaction, widen testing or withhold the offer for that scope. A failed pairing blocks publication even if each chart passed alone.
4. **Cover supported sources.** For the same product release, qualify forward updates and recovery from the default and every applicable earlier supported version, including withdrawn offers still in use. Account for retained peers. Changes of product version require their own signed transitions.

Every choice available together within a scope must be supported. The question for the pilot is how often existing evidence can establish that guarantee. For each release, count eligible combinations, combinations requiring joint tests, those covered by reused evidence alone and those withheld for missing evidence. Track actual joint test runs separately. If most changes involve most peers, the proposed saving disappears. [Current qualification policy](installer-architecture.md#21-incremental-releases)

## Metadata and worked examples

Each of the four release metadata kinds uses `apiVersion`, `kind`, `metadata` and `spec`. These are files for release tooling. They use Kubernetes conventions without requiring CRDs, cluster installation or a `status` field. Each YAML document has an equivalent JSON object. The examples use `---` to group related documents into one file. [Object conventions](https://kubernetes.io/docs/concepts/overview/working-with-objects/) · [YAML streams](https://yaml.org/spec/1.2.2/#91-documents)

| Identifier | Meaning |
| --- | --- |
| `apiVersion` | Schema version. Optional fields preserve prior behavior when omitted. Install-affecting changes require a reader that understands them. |
| `kind`, `metadata.name`, `spec.version` | Stable release key for `Product`, `FeatureBundle` and `Component`, including components used as runtimes. The same key has the same definition wherever packaged. |
| OCI manifest digest | Exact published bytes of an artifact. Identifies a payload snapshot even as the distribution name stays the same. |

Use annotations for display text and labels for discovery. A product declares `support.level` and optionally `support.until`. A feature binding may narrow that support. A component publisher may describe its own maintenance period with `maintenance.until`. Dates describe support commitments independently of snapshot freshness.

### Feature selection policy

Each product binding of a feature declares one of three selection policies:

| Policy | Initial selection | Can the customer omit it? |
| --- | --- | --- |
| `required` | Always included. | No. The installer rejects explicit removal or disablement. |
| `default` | Included unless the customer chooses otherwise. | Yes, unless a selected feature or dependency requires it. |
| `optional` | Included only when the customer selects it. | Yes, unless another selected feature requires it. |

The policy belongs to the product's feature binding, not to the reusable bundle: two products may bind the same bundle with different policies. Dependencies and the qualified graph still constrain every selection. Deselecting a feature that another selected feature requires is blocked, and an explicit selection cannot exceed what the product release qualifies. This feature-level policy is distinct from a bundle's required and optional **components** and from `runtime.defaults`, which chooses component versions and registrations within an enabled feature rather than enabling it.

For example, a product could make serving metrics visible by default while leaving it deselectable:

```yaml
# Illustrative: a feature selected by default that the customer can deselect.
# Not part of the worked examples below.
features:
  - name: serving-metrics-visibility
    version: "1.0.0"
    selection: default
    components:
      - {name: serving-metrics, version: "1.1.0"}
```

The OpenShift AI example below binds both of its features as `optional` and the RHAI Inference example binds serving as `required`; those are each product's policy choices, not constraints of the model.

### OpenShift AI with serving and workbenches

The bundle author defines what satisfies a capability. A product team must bind each required component exactly once and may omit an optional component. Every binding must satisfy its dependencies. The product sets versions, defaults and support policy. An offer must implement a declared role within that policy. Reject unknown roles, undeclared bindings and missing requirements at publication.

For example, the serving bundle needs KServe and a cluster-provided GPU driver for each selected accelerator. Its optional metrics adapter needs KServe and an external metrics API. OpenShift AI below omits the adapter. A product enabling metrics would bind both `kserve@0.15.0` and `serving-metrics@1.1.0`, package both component records and qualify the API. If the API is absent, the CLI blocks that installation and identifies the external prerequisite. The installer leaves the API under its existing owner.

`openshift-ai-3.8.2.yaml` contains the product and copies of all records it pins. Each `spec.features[]` entry binds the requirements of one selected bundle. Shared deployments must resolve to the same component release across features. The pipeline enforces that agreement. Digest placeholders stand for immutable OCI manifest digests.

```yaml
apiVersion: ai.redhat.com/v1alpha1
kind: Product
metadata:
  name: openshift-ai
spec:
  version: "3.8.2"
  support:
    level: ga
    until: "2028-01-01T00:00:00Z"
  features:
    - name: gpu-model-serving
      version: "1.0.0"
      selection: optional
      components:
        - {name: kserve, version: "0.15.0"}
      runtime:
        role: predictor
        defaults:
          - {name: vllm-nvidia, version: "2.5.0"}
          - {name: vllm-amd, version: "2.4.0"}
    - name: workbenches
      version: "1.0.0"
      selection: optional
      support:
        level: technology-preview
      components:
        - {name: notebook-controller, version: "1.2.0"}
      runtime:
        role: notebook-image
        defaults:
          - {name: pytorch-notebook, version: "1.8.0"}
---
apiVersion: ai.redhat.com/v1alpha1
kind: FeatureBundle
metadata:
  name: gpu-model-serving
spec:
  version: "1.0.0"
  capability: gpu-model-serving
  components:
    - {name: kserve, required: true}
    - name: serving-metrics
      required: false
      dependsOn: [kserve]
      external: [metrics-api]
  runtimeRoles:
    - name: predictor
      dependsOn: [kserve]
      external: [gpu-driver-per-accelerator]
---
apiVersion: ai.redhat.com/v1alpha1
kind: FeatureBundle
metadata:
  name: workbenches
spec:
  version: "1.0.0"
  capability: workbenches
  components:
    - {name: notebook-controller, required: true}
  runtimeRoles:
    - {name: notebook-image, dependsOn: [notebook-controller]}
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: kserve
spec:
  version: "0.15.0"
  chart:
    ref: "oci://registry.example.com/charts/kserve@sha256:<kserve-015>"
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: notebook-controller
spec:
  version: "1.2.0"
  chart:
    ref: "oci://registry.example.com/charts/notebook-controller@sha256:<controller-120>"
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: vllm-nvidia
spec:
  version: "2.5.0"
  chart:
    ref: "oci://registry.example.com/charts/vllm-nvidia@sha256:<serving-250>"
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: vllm-amd
spec:
  version: "2.4.0"
  chart:
    ref: "oci://registry.example.com/charts/vllm-amd@sha256:<amd-240>"
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: pytorch-notebook
spec:
  version: "1.8.0"
  chart:
    ref: "oci://registry.example.com/charts/pytorch-notebook@sha256:<notebook-180>"
```

### Hypothetical reuse across two products

The pilot distinguishes OpenShift AI Model serving from portable Inference serving. The example below deliberately assumes a shared GPU feature to demonstrate bundle reuse when two products offer the same capability. The actual pilot can reuse components while keeping distinct bundle identities. [Pilot bundles](../pilot-proposal.md#selected-pilot-bundles) · [Product composition](feature-bundles-and-product-composition.md)

`rhai-inference-1.2.0.yaml` packages the same `gpu-model-serving@1.0.0` definition. The product binds KServe `0.16.0`, makes serving required and defaults to NVIDIA alone. The bundle author maintains one definition. Each product team qualifies its own bindings.

```yaml
apiVersion: ai.redhat.com/v1alpha1
kind: Product
metadata:
  name: rhai-inference
spec:
  version: "1.2.0"
  support:
    level: ga
  features:
    - name: gpu-model-serving
      version: "1.0.0"
      selection: required
      components:
        - {name: kserve, version: "0.16.0"}
      runtime:
        role: predictor
        defaults:
          - {name: vllm-nvidia, version: "2.5.0"}
---
apiVersion: ai.redhat.com/v1alpha1
kind: FeatureBundle
metadata:
  name: gpu-model-serving
spec:
  version: "1.0.0"
  capability: gpu-model-serving
  components:
    - {name: kserve, required: true}
    - name: serving-metrics
      required: false
      dependsOn: [kserve]
      external: [metrics-api]
  runtimeRoles:
    - name: predictor
      dependsOn: [kserve]
      external: [gpu-driver-per-accelerator]
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: kserve
spec:
  version: "0.16.0"
  chart:
    ref: "oci://registry.example.com/charts/kserve@sha256:<kserve-016>"
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: vllm-nvidia
spec:
  version: "2.5.0"
  chart:
    ref: "oci://registry.example.com/charts/vllm-nvidia@sha256:<serving-250>"
```

### One payload for multiple product releases

`payload.yaml` is a separate OCI artifact. Each `spec.products[]` entry identifies a product by name, version and digest-pinned reference. Several versions of the same product can coexist. Each offer names one feature in that entry's product and one `Component` record in this file. The feature binding supplies the runtime role. Package each offered component version once, even when several products offer it.

```yaml
apiVersion: ai.redhat.com/v1alpha1
kind: Payload
metadata:
  name: rhai
spec:
  products:
    - name: openshift-ai
      version: "3.8.2"
      ref: "oci://registry.example.com/products/openshift-ai@sha256:<openshift-ai-382>"
      qualification:
        ref: "oci://registry.example.com/qualifications/openshift-ai-382@sha256:<ai-d>"
      platforms: [linux/amd64, linux/arm64]
      runtimes:
        - name: vllm-nvidia
          version: "2.7.1"
          feature: gpu-model-serving
          platforms: [linux/amd64]
        - name: vllm-amd
          version: "2.6.1"
          feature: gpu-model-serving
          platforms: [linux/amd64]
        - name: pytorch-notebook
          version: "2.4.0"
          feature: workbenches
          platforms: [linux/amd64, linux/arm64]
    - name: rhai-inference
      version: "1.2.0"
      ref: "oci://registry.example.com/products/rhai-inference@sha256:<rhai-inference-120>"
      qualification:
        ref: "oci://registry.example.com/qualifications/rhai-inference-120@sha256:<inference>"
      platforms: [linux/amd64]
      runtimes: []
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: vllm-nvidia
spec:
  version: "2.7.1"
  chart:
    ref: "oci://registry.example.com/charts/vllm-nvidia@sha256:<serving-271>"
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: vllm-amd
spec:
  version: "2.6.1"
  chart:
    ref: "oci://registry.example.com/charts/vllm-amd@sha256:<amd-261>"
---
apiVersion: ai.redhat.com/v1alpha1
kind: Component
metadata:
  name: pytorch-notebook
spec:
  version: "2.4.0"
  chart:
    ref: "oci://registry.example.com/charts/pytorch-notebook@sha256:<notebook-240>"
```

### Which runtimes can coexist?

The diagram and YAML show snapshot D. This AMD64 installation has both types of GPU and meets the signed requirements for both. Each subsequent row changes one chart. A user can also choose any of the approved versions at install time.

| Step on OpenShift AI `3.8.2` | `vllm-nvidia` | `vllm-amd` | `pytorch-notebook` |
| --- | --- | --- | --- |
| Enable serving and workbenches with defaults | 2.5.0 | 2.4.0 | 1.8.0 |
| Update NVIDIA | **2.7.1** | 2.4.0 | 1.8.0 |
| Update AMD | 2.7.1 | **2.6.1** | 1.8.0 |
| Update the notebook image | 2.7.1 | 2.6.1 | **2.4.0** |

The NVIDIA chart pins a CUDA image and the AMD chart pins a ROCm image. Both releases use a common chart across their supported targets. Kubernetes and service controllers place workloads.

### Which artifacts apply to a target?

A component can also pin `spec.chart.targets[]` at release time. Each entry supplies a complete platform and accelerator profile plus a replacement `ref`. For example, a future component might bind `linux/arm64` with the NVIDIA-only profile to `sha256:<arm-nvidia>` and use its common chart elsewhere.

Match the exact CPU and accelerator set. Use the sole matching entry, or the common `chart.ref` only if no entry matches. Reject duplicate matches, missing bindings or an unavailable selected chart. Qualification must pin that same chart and exactly one executable inventory for the target, even when two targets share the chart. A common chart grants no platform support on its own. Reject a missing, conflicting or ambiguous inventory before writes.

For this example the pinned defaults work on both CPU architectures. Each offer lists a nonempty subset of its product's platforms. ARM64 gets the notebook offer only. RHAI Inference has no offers. Neither a shared feature nor a shared chart transfers approval between products.

For this mixed GPU installation with both features enabled, D permits eight fresh AMD64 selections. Including either feature alone gives fourteen nonempty selections. Keeping the retired NVIDIA version in support raises the number of possible installed selections to twenty. These counts describe the support obligation. How many new tests each change requires depends on the interactions above.

### From a chart to running images

The authoritative inventory for a target lives in the qualification attachment. Component builds report digests for every image, including hooks, init containers, sidecars and images a controller can launch later. Productization renders the pinned charts with controlled values, checks those declarations against the manifests and exercises dynamic workload creation. Reject missing or conflicting entries. For an image index, record the index and selected platform manifest digests.

Here is the inventory portion of D's `<ai-d>` attachment for a serving-only AMD64 update. Assume a minimal controller and one predictor per registration, with no auxiliary containers. The two AMD entries cover the old and new artifacts. The retired NVIDIA entry comes from the recorded installation under C. The image digests are synthetic.

```yaml
artifacts:
  kserve@0.15.0:
    chart: "sha256:<kserve-015>"
    images:
      controller: "registry.example.com/kserve@sha256:1111111111111111111111111111111111111111111111111111111111111111"
  vllm-nvidia@2.6.1:
    chart: "sha256:<serving-261>"
    images:
      predictor: "registry.example.com/cuda@sha256:2222222222222222222222222222222222222222222222222222222222222222"
  vllm-amd@2.4.0:
    chart: "sha256:<amd-240>"
    images:
      predictor: "registry.example.com/rocm@sha256:3333333333333333333333333333333333333333333333333333333333333333"
  vllm-amd@2.6.1:
    chart: "sha256:<amd-261>"
    images:
      predictor: "registry.example.com/rocm@sha256:4444444444444444444444444444444444444444444444444444444444444444"
```

For `vllm-amd@2.6.1`, the CLI follows the offer to its `Component`, fetches the Helm chart at `<amd-261>` and verifies its digest against both records. It verifies the rendered `ClusterServingRuntime` predictor image against the inventory and checks the fetched image manifest digest. During verification, run inference and compare the actual predictor pod image digest with the same entry before commit. A mirror needs the full source and target inventories, including images absent from rendered Pods. Reject an incomplete mirror before activation.

### From customer selection to a verified plan

The administrator requests only AMD `2.6.1` on OpenShift AI `3.8.2`, retaining NVIDIA `2.6.1`. Here is one transition from the same qualification attachment. Combine these fields with the preceding `artifacts` map for this example. Each source and target key selects the entire artifact entry. Values digests cover the exact per-deployment inputs for the corresponding state. The signed decision covers all referenced entries, including evidence and recovery constraints.

```yaml
product: "sha256:<openshift-ai-382>"
feature: gpu-model-serving
requires:
  platform: linux/amd64
  accelerators: [amd, nvidia]
  distribution: openshift@4.20.0
  deployer: helm@4.3.3
  apis: [serving.kserve.io/v1alpha1/ClusterServingRuntime]
  drivers: [rocm, cuda]
source:
  decision: "sha256:<mixed-c>"
  components: [kserve@0.15.0, vllm-nvidia@2.6.1, vllm-amd@2.4.0]
  values: "sha256:<values-before>"
target:
  components: [kserve@0.15.0, vllm-nvidia@2.6.1, vllm-amd@2.6.1]
  values: "sha256:<values-after>"
transition:
  operation: update
  replace: {from: vllm-amd@2.4.0, to: vllm-amd@2.6.1}
  retain: [kserve@0.15.0, vllm-nvidia@2.6.1]
  recovery: {restore: source, until: commit, requireCurrentTrust: true}
evidence: "sha256:<mixed-amd-tests>"
```

1. **Resolve.** `rhai upgrade` verifies D and follows the OpenShift AI product and `qualification.ref` digests. The bundle requires KServe and external drivers. The product binds KServe and the AMD default. D supplies the active AMD offer. Match the installation journal and live deployments to the exact source, including the retired NVIDIA chart.
2. **Check the combination.** Match all requirements and exactly one transition for the complete target. Verify both inventories and the rendered values. A cluster with ROCm but no CUDA fails the retained NVIDIA requirement. Report the missing capability and ask the operator to restore it. Two single-GPU approvals also fail. Neither case permits writes.
3. **Review and execute.** On a match, show one Helm update in the installation namespace, AMD `<amd-240>` to `<amd-261>`, and both unchanged deployments. Pin the snapshot, product, attachment, decision, source and target digests in the plan with cluster identity, owner and recovery boundary. After approval, recheck admission and journal the plan digest and source checkpoint before the first write.
4. **Verify or recover.** Probe both predictors as a regular user and check their running digests. Verify KServe and NVIDIA revisions stayed fixed. On failure before commit, the same owner can restore the recorded AMD chart and values while trusted, then repeat the probes. If recovery is revoked, stop for remediation. Commit closes this rollback path.

## OCI packaging

| Artifact | Proposed OCI artifact type | Metadata layer |
| --- | --- | --- |
| Product release | `application/vnd.redhat.rhai.product.v1` | `<product-name>-<version>.yaml` with the product and pinned records |
| Distribution snapshot | `application/vnd.redhat.rhai.payload.v1` | `payload.yaml` with product references, availability and the `Component` records for runtime offers |

Use an OCI image manifest for each artifact, an empty `application/vnd.oci.empty.v1+json` config and one `application/vnd.redhat.rhai.metadata.v1+yaml` layer. Set the filename in `org.opencontainers.image.title`. The external CLI starts from the signed payload. It follows the selected product and qualification references, then the required `chart.ref` values. Charts keep their native Helm packaging. [OCI artifact guidance](https://github.com/opencontainers/image-spec/blob/v1.1.1/manifest.md#guidelines-for-artifact-usage) · [Helm OCI registries](https://helm.sh/docs/topics/registries/)

The manifest protects its layer. References inside YAML identify separate artifacts. An offline exporter must follow the selected references and include the platform's executable inventory, required trust material and recovery inputs. Preserve the signed bytes and map repositories at the mirror. Keep detailed qualification evidence in digest-bound attachments for audit. Include required attachments in the mirror inventory so discovery works when registry referrers are unavailable. [Disconnected preservation](installer-architecture.md#118-oci-relationships-and-disconnected-preservation)

## Installation, updates and retirement

### How the snapshot changes

A through F identify distinct payload digests. P and Q identify immutable OpenShift AI products `3.8.2` and `3.8.3`. Both already pin artifacts for both CPU architectures. RHAI Inference stays at `1.2.0`.

| Event | Snapshot | Product availability | New decision bound by `qualification.ref` |
| --- | --- | --- | --- |
| Publish `3.8.2` | A | P on AMD64 | Approve NVIDIA `2.6.1`, AMD `2.6.1` and notebook `2.4.0` on AMD64. |
| KServe qualifies on ARM64, notebook controller pending | A | Unchanged | None. The whole pinned composition must qualify. |
| Complete ARM64 qualification | B | P on both | Admit the same defaults and the notebook offer on ARM64. Preserve AMD64 approvals. |
| Release NVIDIA `2.7.1` | C | P on both | Add the AMD64 offer and updates from NVIDIA `2.5.0` and `2.6.1`. |
| Retire NVIDIA `2.6.1` | D | P on both | Close new selections of that exact name and version. Retain its installed support, update and recovery paths. AMD `2.6.1` remains selectable. |
| Patch KServe to `0.15.1` | E | P on both, Q on AMD64 | Add Q with the same defaults and all three active AMD64 offers from D. Approve the replacement path below. |
| Complete patch qualification | F | P and Q on both | Extend Q to ARM64 with the notebook offer. Preserve Q's AMD64 decisions, digests and evidence. |

The publisher changes P's qualification reference from A through D. E keeps P's entry intact and adds Q with its own reference. F updates Q's platform and notebook offer lists and its qualification reference. No previously published bytes change.

### What must a maintenance release preserve?

**A patch can ship for a scope only when every supported installation in that scope has a qualified path.** Carry forward each selection or publish a signed replacement or remediation path with recovery instructions. Use the preceding patch's supported installations as the baseline, including combinations with retired runtimes. Omitting a previously supported source from the target list cannot bypass this check. This also applies to security fixes.

For E, the publisher tests Q's new KServe digest against both serving registrations. It qualifies retention of current defaults and offers. For installed NVIDIA `2.6.1`, the signed P-to-Q transition replaces it with `2.7.1` as part of the reviewed patch. It binds the exact source and target product and chart digests, preserves AMD and notebook selections and specifies recovery to the recorded P installation before commit. Q never needs to offer the retired version to fresh installations.

Dropping Q's AMD offer or omitting the NVIDIA replacement would fail this check for the mixed installation. Later offers for an older supported patch must also preserve a path to applicable maintenance releases.

### Can one accelerator qualify first?

Yes. Consider a separate rehearsal of E on AMD64. P supports three accelerator scopes. Each selects the applicable subset of the product's pinned runtime defaults. Keep P available while Q qualifies.

| Recorded P scope | First Q publication | Later Q publication |
| --- | --- | --- |
| NVIDIA only | Admit once all NVIDIA sources have a path. | Reuse that exact decision and its artifacts. |
| AMD only | Pending. Stay on P. | Admit after AMD qualification. |
| NVIDIA and AMD | Pending. Never remove AMD to take the patch. | Admit once coexistence and every supported transition qualify. |

The later payload pins an expanded qualification attachment for the same Q product digest. The first NVIDIA decision keeps its digest. Two separate single-accelerator approvals cannot authorize a mixed installation. If supporting these scopes costs as much as maintaining variants, retain the current model.

### What does retirement permit?

At admission, evaluate each registration against its role in the operation and require one qualified transition for the complete installation.

| Operation | Eligibility in D |
| --- | --- |
| Select a new registration | Use a qualified default or active offer. NVIDIA `2.6.1` is closed to new use. |
| Retain an installed registration | Keep its exact supported digests if the transition permits retention. This includes retired NVIDIA `2.6.1` during the qualified AMD update below. |
| Update a registration | Require an authorized move from the recorded source to an eligible target. NVIDIA can move from retired `2.6.1` to active `2.7.1`. |
| Recover before commit | Restore only the recorded source under the operation's recovery decision and current trust. Retirement alone leaves that path open. |

If retention fails, stop before writes. Identify the affected registration and offer a qualified replacement for separate review, or direct the operator to remediation when no path exists. Never silently replace a peer.

### What the customer sees

| Starting point on AMD64 | Customer action | Result |
| --- | --- | --- |
| Fresh install from D | Enable serving on P for both GPUs | Install both defaults or explicitly select updates by name. |
| Plan approved against C, awaiting admission | Try to install NVIDIA `2.6.1` after the environment accepts D | Stop before writes and request a new selection. An already admitted run may finish or recover under current trust. |
| Installed NVIDIA `2.6.1` and AMD `2.4.0` from C | Update only AMD on P | Apply AMD `2.6.1` from D and keep the supported NVIDIA deployment unchanged. |
| Installed NVIDIA `2.6.1` from C | Update only NVIDIA on P | Select `2.7.1` from D. Pre-commit recovery can restore the recorded `2.6.1`. |
| Installed NVIDIA `2.6.1` from C | Upgrade to Q from E | Review the KServe patch and NVIDIA replacement together. Declining the replacement leaves P unchanged. |
| Installed NVIDIA `2.7.1` and AMD `2.6.1` from D | Upgrade to Q from E | Review the KServe patch. Both registration deployments retain their digests and revisions. |

In GitOps mode, the administrator reviews the pinned chart and values change in Git. Argo CD applies it and reconciles the approved revision. Direct execution uses the existing Helm owner. Both follow the [same approval and recovery contract](../cli/cli-automation-and-recovery.md).

Runtime selection would extend the same-release configuration workflow in `rhai upgrade`. Preview the owning deployment, affected consumers, source and target digests, namespace and recovery boundary. Verify a prediction as a regular user before commit. Revocation can block even previously approved recovery.

### When does approval expire?

Keep the reviewed plan immutable, including its original snapshot digest. At admission, verify the approved plan digest and check current trust, availability and live preconditions. Reconfirm the exact product, selected charts and images, controlled values, applicable decision and authorized transition, including retention and recovery. Check cluster identity, ownership, installed digests and required APIs and drivers. Record the admission snapshot separately in the journal.

Publishing an unrelated notebook offer after approval of a serving-only NVIDIA update leaves that approval valid if all these checks still pass. A changed decision, executable input, transition or relevant cluster state requires a new plan and review. If trust or availability fails or cannot be established, block admission until the cause is resolved. Approval cannot override a withdrawal or revocation.

### How current is a mirror?

A pinned payload proves what the publisher offered at that digest. For a channel claiming current availability, consider a signed channel document binding a payload digest, increasing revision and expiry. Preserve the highest accepted revision per channel across runners. Reject older revisions and conflicting digests at the same revision. Check again at admission so an approved plan cannot bypass retirement.

An offline mirror would import this document and the separately authenticated [trust policy](installer-architecture.md#119-artifact-trust-policy). Without a trusted clock, a trusted starting revision or fresh metadata, report current availability as unknown and block new selections relying on it. A disconnected site can miss a withdrawal until its next refresh or expiry. Decide the permitted delay and bootstrap procedure before claiming current offline availability. Keep installed support, retirement and emergency revocation distinct.

[CLI upgrade workflow](../cli/cli-interface.md#rhai-upgrade) · [Plan approval and recovery](../cli/cli-automation-and-recovery.md)

## Tradeoffs and open decisions

| Choice | Reason to start here | What would change the design |
| --- | --- | --- |
| Exact offers per product, feature and platform | A lookup gives an auditable support decision. | Measure qualification effort and payload growth across two patch lines before adding ranges or grouping. |
| One signed multi-product snapshot | Customers have one entry point and can mirror a selected subset. | Rehearse concurrent and failed releases against the catalog alternative below. |
| Immutable component bindings | A later qualification can select an existing target binding. | If builds routinely diverge after component publication, compare the cost of new releases with independent variant promotion. |
| Publisher decides compatibility | CLI verifies scope, artifacts and live conditions. | Measure joint tests and review errors. A missing dependency can make an entire signed scope unsafe. |
| Maintenance continuity | Preserve installed runtime choices through a patch. | Measure outstanding migrations and delays to urgent fixes. Exercise a qualified remediation path when retaining a vulnerable artifact would be unsafe. |
| Current offers offline | A signed channel revision and expiry could bound staleness. | Agree on bootstrap, clock trust, offline duration and independent emergency revocation before promising freshness. |

### Could products publish independently?

Compare D with a signed discovery catalog mapping each product release to its own signed payload by digest. Both have one entry point. In the catalog design, trust policy identifies the authorized signers for each product. The CLI verifies the catalog and the selected product payload, then follows the same qualification and artifact references. The catalog signer cannot grant product approval.

| Scenario | Multi-product snapshot | Catalog and product payloads |
| --- | --- | --- |
| OpenShift AI and Inference publish concurrently | A common authority signs the combined snapshot. A publisher that loses a conditional channel update must carry forward the winning entries and sign again. | Teams sign their payloads independently. The catalog publisher retries the conflicting pointer update against the latest revision, preserving the other product's digest. |
| Inference signing fails | Keep its last approved entry while publishing OpenShift AI. A failure of the common signer stalls both. | Keep the prior Inference pointer. Publish the verified OpenShift AI pointer independently. A failed catalog update delays discovery of new payloads. |
| Selected payload is missing or invalid | Block use of an invalid shared snapshot for every product. | Block the affected product. Other valid entries remain usable under a trusted, current catalog. |

In either design, verify referenced content before advancing discovery. A retained entry must still pass freshness and revocation checks. Start with one snapshot while a single authority can sign for both products. Prefer the catalog if authorities must differ or rehearsals show repeated cross-product delays justify another signature, lookup and mirror dependency.

## Appendix — Research and pilot acceptance

This Phase 1 research proposal uses repository baseline `4d2a6117346dc39f0881fcb64f2d6e8aaa0e23ff`. Start with a connected OpenShift installation and two coexisting serving registrations. The [initiative gates](../initiative-brief.md#delivery-and-evidence) still require live evidence.

### How often do registrations interact?

A local check rendered three KServe chart revisions with Helm 4.3.3. For each distinct pair of enabled `ClusterServingRuntime` objects, it checked whether both enable automatic selection for the same model format and version, share a protocol and have the same multi-model setting. A pair counts once even if two protocols overlap. This follows the [KServe priority check](https://github.com/opendatahub-io/kserve/blob/ddb1c88a6828263f1c841527ebe53d0de8681940/pkg/webhook/admission/servingruntime/servingruntime_webhook.go#L181-L207).

| Chart revision | Registrations | Pairs | Pairs with overlapping selection |
| --- | ---: | ---: | ---: |
| [0.15.2](https://github.com/opendatahub-io/kserve/tree/9682be26da593e5dd52555848cfc39a0b9fef9cd/charts/kserve-resources) | 11 | 55 | 4 |
| [0.20.0](https://github.com/opendatahub-io/kserve/tree/4b8551567391fb0d60b587441c3b68a6b1e2d97c/charts/kserve-runtime-configs) | 14 | 91 | 4 |
| [0.21.0](https://github.com/opendatahub-io/kserve/tree/dec167bb821c8d6f267ee7eaf8a1281756318284/charts/kserve-runtime-configs) | 15 | 105 | 4 |

For the first revision use `helm template check charts/kserve-resources --show-only templates/clusterservingruntimes.yaml`. For the others use `helm template check charts/kserve-runtime-configs --set kserve.servingruntime.enabled=true` from the linked checkout.

All four pairs had distinct priorities. For example, MLServer and SKLearnServer own different objects but can both serve the same format. This measures one kind of interaction inside a chart. The pilot must measure interactions **between independently released charts**, including shared writes, controllers and recovery. No reduction in qualification time has been demonstrated.

### Evidence to collect

| Scenario | Passing result |
| --- | --- |
| Publication | Trace sources, digests, values, rendered resources and evidence. Reject conflicting bindings, a shared API change, a failing pair of offers and an unqualified update from a supported source. After D, reject reuse of `vllm-nvidia@2.6.1` with a different chart digest. Changed content needs a new version. |
| Artifact selection | Test a common chart with distinct CPU image digests and an ARM64 chart override. Reject duplicate matches, missing inventories and fallback after a failed override fetch. |
| Deployment scope | Reject an unsupported OpenShift version or missing driver before writes. Drain the only eligible AMD64 node with an otherwise suitable ARM64 node available. Check the predictor pod constraints and scheduling events. |
| Independent delivery | Update NVIDIA with AMD and workbenches active. Count shared references, behavioral interactions and joint tests. Inject a duplicate owner and a conflicting selection priority separately. Compare time, approvals and artifacts with the incremental product release path. |
| Maintenance | Exercise E from active and retired NVIDIA versions. Verify retention, replacement and rollback. Remove each path in turn and reject publication for that scope. Stage the three accelerator scopes separately. Upgrade ARM64 at F and verify inference while AMD64-only offers remain unavailable. |
| Workload behavior | Run a prediction as a regular user. Check the actual image digest, service account, admitted SCC, UID and volume access. Probe existing and unrelated consumers through update, restart and rollback. Unaffected Helm revisions, GitOps chart and values digests, pod UIDs and field owners stay unchanged. |
| Shared ownership | Enable two consumers of one shared component. Verify a single deployment and owner. Disable one consumer and confirm the other keeps working without a restart. |
| Retention | Update AMD from `2.4.0` to `2.6.1` with retired NVIDIA `2.6.1`. Verify the NVIDIA digest and revision stay fixed. Remove the retention decision and require a blocked plan with remediation. |
| Plan admission | Add a notebook offer between approval and admission of a serving-only update. Preserve the plan digest. Change a required driver or transition and require fresh review. Revoke a chart and block admission. |
| Retirement | Accept D on one runner. Attempt admission of C's pending NVIDIA `2.6.1` plan on another. Block writes. Show the withdrawn name, digest and next action in text and JSON. AMD `2.6.1` stays selectable. |
| Recovery | Interrupt after the first write and before journal acknowledgement. Recover on a clean runner. Before commit, create a consumer requiring the newly supported GPU. Either defer that use until commit or prove rollback preserves its resource and inference. |
| GitOps | Argo CD owns activation, repair and prune through reviewed Git. With auto-sync enabled, stage without activating and reject stale sync in both directions. After reviewed rollback, queued NVIDIA `2.7.1` cannot undo restored `2.6.1`. Repair only the current trusted revision. |
| Mirroring | Reject an unauthorized signer before export. Compare tested, published, mirrored and consumed chart manifest and image digests and provenance across E and F. With referrers disabled, omit D's attachment. Reject fallback to C, then restore D by digest. |
| Offline recovery | Without upstream access, update NVIDIA from C to D and restore retired `2.6.1` from recovery-only inputs. Verify inference. Repeat after revoking the source. Stop before applying it. Redacted must-gather shows owner, platform, source and target digests, admission snapshot, current trust, failed checkpoint and remediation. |
| Reproducibility | Give an outside operator a pinned revision, commands and expected results for discovery, default install, explicit selection, upgrade, withdrawal and recovery. Confirm JSON outcomes and exit codes. Repeat with a workbench image before claiming equivalent behavior. |

Use explicitly selected signed snapshots in the first rehearsal. Serialize acceptance and first activation across runners. Preserve the approved plan, admission snapshot and durable recovery checkpoint.

### Returning to OLM

Complete the separately approved same-minor conversion and save a return plan. Preview a runtime change and reject it before writes. Confirm the plan remains eligible within the return window. Then approve a change after reviewing the warning that it ends eligibility. Interrupt after approval or Git staging, before activation. A clean runner must still find the plan eligible. Repeat after the first change to Helm-managed state and before journal acknowledgement. From a clean runner, confirm the saved return plan is invalid, even after rolling back the runtime change. Exercise expiry separately. [Pilot migration lane](../pilot-proposal.md#5-exercise-the-openshift-ai-migration-lane) · [Conversion return window](../adr/0005-same-minor-olm-helm-conversion.md#bound-the-return-window) · [CLI recovery](../cli/cli-interface.md#rhai-resume-rhai-commit-and-rhai-rollback)

### Local checks

The original three release metadata streams round-tripped through JSON as 16 documents of four kinds. That exercise predates the expanded bundle and qualification examples. A local model of the mixed AMD64 scope retained all runtime versions for 14 of 20 supported selections in E. The other six replaced NVIDIA `2.6.1`. Removing any one transition or active offer failed the coverage check. A separate simulation rejected single-accelerator approvals for a mixed installation.

ORAS pushed and pulled the two example products, a simulated patch, seven mock qualification artifacts and snapshots A through F by digest in a local OCI layout. The exercise used placeholder chart digests and synthetic decisions. Live signing, registry transfer, compatibility testing and cluster behavior remain pilot work.

### Research references

- Native serving registrations and workbench images provide two places to test independent delivery. [KServe runtimes](https://kserve.github.io/website/docs/concepts/resources/servingruntime) · [OpenShift AI workbench images](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/managing_openshift_ai/creating-custom-workbench-images)
- OCI indexes can group platform manifests. Device selection belongs to workload configuration. [OCI image index](https://github.com/opencontainers/image-spec/blob/v1.1.1/image-index.md) · [Kubernetes DRA](https://kubernetes.io/docs/concepts/resource-management/dynamic-resource-allocation/dra-api/)
- Compare capability ranges, release admission and snapshot freshness when evaluating alternatives. [OSGi version constraints](https://docs.osgi.org/specification/osgi.core/8.0.0/framework.module.html#framework.module.versionconstraints) · [Konflux release admission](https://konflux-ci.dev/docs/releasing/create-release-plan-admission/) · [TUF specification](https://theupdateframework.github.io/specification/latest/index.html)
