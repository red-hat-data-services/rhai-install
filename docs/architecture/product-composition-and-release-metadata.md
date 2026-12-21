---
title: Product composition and release metadata
status: draft
date: 2026-12-19
role: product composition and release design
---

# Product composition and release metadata

[ADR 0009](../adr/0009-product-composition-and-release-model.md) defines product bindings. [ADR 0006](../adr/0006-independent-variant-promotion.md#proposed-decision) assigns release authority to the pipeline. **Start with fixed pins and one signed release.** The [first live POC](../pilot-proposal.md#first-live-poc) needs one CPU scope and no optional offers or cross-product provider changes. The larger examples below explore [deferred extensions](../pilot-proposal.md#when-to-extend-the-release-model). All versions, ranges and digests are illustrative. See the [qualification contract](variant-promotion.md) for planning and execution and the [research comparison](../research/runtime-delivery-comparison.md) for alternatives.

## What the first install needs

For the [first install](../pilot-proposal.md#first-live-poc), the publisher ships one RHAI Inference product with a CPU-only scope and target-specific inventories for OpenShift 4.22 and Kind. The installer needs no catalog of possible installations.

| Step | Fixed-pin baseline |
| --- | --- |
| Bind | The product selects Inference serving, pins KServe and binds a CPU runtime component as the default. |
| Publish | Sign the payload with the product and qualification digests. The scope lists `linux/amd64`, an empty accelerator set, platform bounds, prerequisites, values, permitted operations and recovery. The inventory pins the chart and image bytes. |
| Plan | Verify the release, check the cluster and record actual inputs, owners and digests for customer review. |
| Execute | Recheck the plan, pinned bytes and live cluster. Apply the approved plan, verify a prediction and its running image digest, then commit. |
| Patch | To change the default, ship a new product version listing the old product digest as an eligible source. Reuse unchanged artifacts and skip unaffected deployments. |

## What can change at the same product version?

Suppose OpenShift AI `3.8.2` runs KServe `0.15.0` with NVIDIA and AMD registrations. A new NVIDIA runtime supports another GPU without requiring a controller change. With fixed pins, updating that default requires a new product release. The deferred offer design lets the publisher qualify an additional runtime for the same product and publish a new payload. An administrator can then update just NVIDIA. KServe, AMD and the product defaults stay pinned. If the runtime requires a newer KServe, the publisher must release a new product version.

## Design principles

- **Publish immutable releases.** Each new payload is a snapshot with its own digest. A product version keeps its composition and defaults.
- **Publish the supported choices.** The pipeline qualifies all combinations and moves the scope permits. The installer checks the requested change against those facts.
- **Keep installation explicit.** Publication changes availability. A customer-approved operation changes the cluster.
- **Leave placement to the runtime environment.** Runtime charts supply native configuration. Kubernetes and service controllers reconcile workloads and choose nodes.

## Four metadata kinds and the runtime role

**A runtime is a component.** The reference tells the reader how the product uses it. The same chart release can be a default in one product and an optional offer in another. Its `Component` definition stays identical.

![A signed Payload references two Products. Each selects FeatureBundles and binds Component versions. Green boxes show components used as runtime defaults or additional offers.](images/runtime-metadata-relationships.svg)

| Concept | YAML kind | Responsibility |
| --- | --- | --- |
| Product | `Product` | Selects versioned features, binds their required components and chooses defaults. |
| Feature bundle | `FeatureBundle` | Declares the capability, required and optional components, dependencies and an optional runtime role. |
| Component | `Component` | Pins the chart bindings for one implementation release. |
| Runtime | `Component` | Supplies a serving registration, notebook image or similar implementation for an existing feature. |
| Offer (deferred) | Entry in `Payload` | Makes one exact runtime release selectable for a specific product release, feature and platform within its signed scope. |
| Payload | `Payload` | Lists product releases, CPU platforms, qualification references and any experimental offers. |

### How to resolve a component

Start with the exact product entry in `Payload.spec.products[]`. Follow its digest-pinned reference to the product file. Each reference below resolves by name and version to a `Component` document in the indicated file.

| Reference | Role | Example | Resolve in |
| --- | --- | --- | --- |
| `Product.spec.features[].components[]` | Required or selected optional implementation | `kserve@0.15.0` | Product file |
| `Product.spec.features[].runtime.defaults[]` | Registrations installed by default with the feature | `vllm-nvidia@2.5.0` | Product file |
| `Payload.spec.products[].runtimes[]` | Additional choice for that product, feature and platform (deferred) | `vllm-nvidia@2.7.1` | Payload file |

For OpenShift AI `3.8.2`, the reusable `gpu-model-serving@1.0.0` bundle requires `kserve` by name. The product binds KServe and two independently versioned charts. Each chart owns a distinct registration and has its own deployment identity. For example, the [CUDA](https://github.com/opendatahub-io/odh-model-controller/blob/c8eeeb632459e3018c511b9c3b0f7b12add1f95b/config/runtimes/vllm/csr-kserve-vllm-cuda.yaml) and [ROCm](https://github.com/opendatahub-io/odh-model-controller/blob/c8eeeb632459e3018c511b9c3b0f7b12add1f95b/config/runtimes/vllm/csr-kserve-vllm-rocm.yaml) manifests already use distinct names and images. Packaging them separately is proposed here. For each selected feature the design permits at most one version **per runtime name**. Different names can coexist.

In the deferred design an offer for an existing name replaces only the selected version of that name. A new name adds an optional registration to an existing feature if the product already supports its requirements. New selections require explicit approval. Updates preserve other installed choices. The publisher rejects offers that change the controller, shared API or provider ownership.

In this proposal `FeatureBundle.spec.runtimeRoles` contains **zero or one role**. Without a role the product omits `runtime` for that feature and the payload cannot offer it runtimes. Otherwise `Product.spec.features[].runtime.role` must match the declared name. All defaults and offers for the feature use that role. A predictor role can have both NVIDIA and AMD registrations. Reject a second role, a missing or mismatched binding or an offer for a roleless feature at publication.

### From feature selection to deployments

A customer chooses features from one product release. Include required features, apply the product defaults and honor explicit choices for optional features. A feature can use several charts. Many workloads can use the same feature. For example, enabling Model serving once can support predictions in multiple namespaces.

1. Resolve each enabled feature against the target product's pins and applicable runtime defaults. A changed pin is an explicit change in the product upgrade plan. In the deferred offer design, preserve supported installed alternatives unless the administrator reviews a change. Adding an offer always requires an explicit selection.
2. Combine the dependencies of all selected features. Check the exact product pin and the signed requirements for each consumer. Discover external providers and verify their capabilities under their existing owners. Block incompatible live requirements or unknown ownership before writes.
3. Check all selections, changes and recovery against the rules for the product and scope. A shared provider has one owner. Consumer charts reference its objects and disabling one consumer preserves the provider for the others. Until [cross-product patching](variant-promotion.md#shared-provider-patches) qualifies, keep installer-managed providers within one product installation.
4. Plan only the deployments that must change. [ADR 0003](../adr/0003-helm-orchestration-and-journal.md) assigns each its own Helm release or GitOps application. Verify affected workloads before committing the installation. On interruption, reconcile live state with the journal before resuming or recovering.

See the [implementation guide](../feature-bundle-implementation-guide.md) for chart boundaries and resolver checks. The [illustrative catalog](../research/feature-bundle-candidates.md) explores possible product offerings.

## What triggers a release?

| Change | Publication | What customers see |
| --- | --- | --- |
| A controller or runtime chart is ready | Independent component release | Available for product qualification |
| Update a product-pinned component or fix a runtime default | Product z-stream for an eligible patch, then payload refresh | A new product version with new pins |
| Introduce a feature or add a required component to a bundle | Product minor or major release, then payload refresh | A new selectable composition |
| Qualify an optional runtime or update one (deferred) | Payload refresh for the affected product entries | An explicit runtime choice |
| Qualify another CPU or accelerator scope using the same product artifacts | Payload refresh | Only the newly approved scope gains availability. The scope lists applicable defaults and offers. |
| Retire an offer (deferred) | Payload refresh | Future selections from this snapshot exclude that offer. |
| Withdraw a product version | New payload marking that product entry as withdrawn, even before a fix exists | [Block new installs and moves into that version](#withdrawing-a-product-release) and warn installed customers. Offer a fix only when eligible. |

### Who validates what?

Follow [ADR 0006](../adr/0006-independent-variant-promotion.md#proposed-decision) for the release boundary. Publication and the customer's plan approval are separate steps.

| Owner | Responsibility |
| --- | --- |
| Build pipeline | Build and test immutable charts and images, record digests and provenance. |
| Protected release step | Complete the [release gates](../research/build-and-promotion-pipeline.md#release-gates), bind the tested artifacts and sign the payload. |
| `rhai` | Verify the payload signature and minimum CLI version, check each referenced digest and evaluate the requested operation against the cluster. |
| Customer administrator or CI runner | Approve or use the reviewed plan, run finite lifecycle steps and verify the resulting workload before commit. |
| Helm or Argo CD | Apply the planned chart resources under the recorded owner. |

### What the signature covers

The pipeline signs the immutable `Payload` manifest. Its metadata includes `spec.minCliVersion`. After signature verification, an older CLI stops and reports the required version. Each product entry binds the product digest, CPU platforms and one `qualification.ref` by OCI manifest digest. This attachment is part of the signed release. It groups rules and inventories by scope. It needs no separate approval per installation, combination or source–target pair. Two product versions can share chart bytes without sharing eligibility.

| Input | What it contains | Who reads it |
| --- | --- | --- |
| Signed payload and referenced release files | Minimum CLI version, product availability and withdrawals, product and chart digests, platforms and qualification reference | CLI and publisher |
| Selected qualification attachment | CPU and accelerator sets, allowed platform versions, publisher values, customer input rules, external requirements, executable inventory, allowed sources and moves, replacements and recovery | CLI checks the scope and records which release facts it used |
| Evidence referenced by digest | Component contracts, rendered ownership, integration results and reasons for reusing earlier results | Publisher and auditors |

A scope identifies a CPU platform, an exact accelerator set (empty for CPU-only use) and the applicable runtime names. Use one eligible scope for the product. If the administrator must choose a target, show the supported sets and defaults first. Reject an absent, pending or ambiguous match. Never combine two single-accelerator scopes to admit a mixed installation. Changing accelerator sets requires an explicit path.

Use only the listed distribution and deployer versions or bounded ranges. A scope can list multiple supported environments. Check the actual distribution and deployment mode together. Compare numeric major, minor and patch in order within the named family. Exclusions take precedence. No prerelease or unlisted version qualifies by inference. A patch inside a supported interval needs no new publication. Record exact observed versions in the local plan and test evidence. Check required APIs, drivers, ownership, drift and artifact digests before writes. See the [worked scope](#from-customer-selection-to-a-verified-plan) and [payload verification](installer-architecture.md#119-payload-verification).

### What the publisher can sign

The publisher pins the values it controls and a schema for customer inputs, including permitted overrides and their bounds. For example, two customers may choose different namespaces, storage classes or endpoints under the same release. An image override must still select an exact qualified digest. Changing a protected value or supplying an unknown field fails validation.

For each deployment, `rhai` validates customer inputs, resolves defaults and records the digest of the normalized, effective configuration in the plan. Include secret references only. Recheck the digest before execution and store it in the installation record at commit. A change to a reviewed input requires a new plan. Recovery uses the recorded source configuration.

### How to match an installed source

Check the committed state against live deployments and the release's allowed sources. Verify the product digest, scope, complete feature selection, registrations, chart and image digests, publisher settings and locally recorded configuration digests. A fresh install and an upgrade that reached the same supported state can take the same next step. Keep the previous snapshot and attachment digests for audit. Block drift, unknown sources and unlisted moves.

### How the publisher qualifies an update

Keep the existing [component contract](installer-architecture.md#114-component-contract) and [deployment profile](installer-architecture.md#612-define-deployment-ownership) for each runtime. The short `Component` records below are the chart lookup portion. The pipeline uses the full contracts.

For each release and target, require a digest-bound contract listing the APIs provided and consumed, objects and fields read or written, hooks, shared providers and version constraints, and state restored together before commit. Include runtime selection rules such as formats, protocols, automatic selection and priority. A missing declaration leaves the interaction unknown.

The publisher checks those constraints against the product's exact component and provider bindings. If one selected feature requires a newer release than the shared pin, reject that combination before publication. The qualification attachment carries the resolved pins and the external provider checks that remain for installation, including API versions, capabilities and allowed provider versions. The CLI verifies these against live providers and all consumers. It cannot substitute a newer release to satisfy a constraint.

Build a graph from these contracts and rendered resources. Connect providers and consumers, competing selectors, shared writers and deployments that must recover together. Follow changes through the graph, including consumers affected by a shared provider's behavior. Reuse earlier results only when their artifacts, settings and environment still match and no affected path reaches them. Record the compared inputs and why traversal stopped. For example, changing a selector priority can require joint NVIDIA and AMD tests even with disjoint writes.

1. **Render with the qualified inputs.** Compare resource identities, owned fields, shared references and hook effects across the supported deployments. Reject two charts claiming the same object. Consumers must reference shared providers under one owner.
2. **Trace affected dependencies and behavior.** Test the changed registration with KServe, driver requirements and any peers whose selection, APIs, shared state or recovery can change. Two distinct registrations can compete for the same model format. Include all affected consumers together where a shared dependency couples them.
3. **Reuse evidence only where independence holds.** An unchanged notebook deployment with separate ownership and no affected dependency can keep its evidence. For an unknown interaction, widen testing or withhold the offer for that scope. A failed pairing blocks publication even if each chart passed alone.
4. **Cover supported sources.** List eligible source product digests for a product change. Within a product, list permitted moves for each registration, including any retired versions still supported. Account for retained peers and recovery. Availability at both endpoints alone gives no upgrade path.

Every choice available together within a scope must be supported. The same guarantee applies to simultaneous moves allowed by its rules. If two choices conflict, withhold a choice or narrow the scope before publication. Do not rely on the client to discover conflicts. Measure eligible combinations, joint tests, reuse and withheld cases separately. [Qualification policy](installer-architecture.md#21-incremental-releases)

## Metadata and worked examples

The worked examples exercise the deferred offer design with a larger product. The [first CPU installation](#what-the-first-install-needs) uses the same four kinds, with no offers, retention exceptions or cross-product changes.

Each of the four release metadata kinds uses `apiVersion`, `kind`, `metadata` and `spec`. These are files for release tooling. They use Kubernetes conventions without requiring CRDs, cluster installation or a `status` field. Each YAML document has an equivalent JSON object. The examples use `---` to group related documents into one file. [Object conventions](https://kubernetes.io/docs/concepts/overview/working-with-objects/) · [YAML streams](https://yaml.org/spec/1.2.2/#91-documents)

| Identifier | Meaning |
| --- | --- |
| `apiVersion` | Schema version. Optional fields preserve prior behavior when omitted. Install-affecting changes require a reader that understands them. |
| `kind`, `metadata.name`, `spec.version` | Stable release key for `Product`, `FeatureBundle` and `Component`, including components used as runtimes. The same key has the same definition wherever packaged. |
| OCI manifest digest | Exact published bytes of an artifact. Identifies a payload snapshot even as the distribution name stays the same. |

Use annotations for display text and labels for discovery. A product declares `support.level` and optionally `support.until`. A feature binding may narrow that support. A component publisher may describe its own maintenance period with `maintenance.until`. The dates describe support commitments. They do not tell the customer whether a newer payload exists.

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

The pilot distinguishes OpenShift AI Model serving from portable Inference serving. The example below deliberately assumes a shared GPU feature to demonstrate bundle reuse when two products offer the same capability. The actual pilot can reuse components while keeping distinct bundle identities. [Pilot bundles](../pilot-proposal.md#selected-pilot-bundles)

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

`payload.yaml` is a separate OCI artifact. Each `spec.products[]` entry identifies a product by name, version and digest-pinned reference. Several versions of the same product can coexist. Each offer names one feature in that entry's product and one `Component` record in this file. The feature's single bound role applies to every offer for that feature. Package each offered component version once, even when several products offer it.

Product and offer `platforms` filter by CPU. List a CPU only if at least one scope qualifies there for an install or an update. For the exact accelerator set, including the empty CPU-only set, report `availability` from the attachment.

| Availability | What the installer can do |
| --- | --- |
| `general` | Offer fresh installs when `freshInstall` is true and allow updates from listed sources. |
| `targeted` | Offer the [security fix](#what-must-a-maintenance-release-preserve) only to explicitly covered installed sources. Require `freshInstall: false`. |
| `pending` | Show the scope as pending. Do not select it. |

An absent scope is unavailable. Reject unknown states and conflicting rules. A discovery listing alone cannot establish that a cluster qualifies.

```yaml
apiVersion: ai.redhat.com/v1alpha1
kind: Payload
metadata:
  name: rhai
spec:
  minCliVersion: "0.1.0"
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

For this mixed GPU installation with both features enabled, D permits eight fresh AMD64 selections. Including either feature alone gives fourteen nonempty selections. Keeping the retired NVIDIA version in support raises the number of possible installed selections to twenty. These are [support cases](../research/runtime-delivery-comparison.md#counting-supported-states), not separate signed records. New test runs depend on the interactions above.

### From a chart to running images

The authoritative inventory for a target lives in the qualification attachment. Component builds report digests for every image, including hooks, init containers, sidecars and images a controller can launch later. Productization renders the pinned charts with controlled values, checks those declarations against the manifests and exercises dynamic workload creation. Reject missing or conflicting entries. For an image index, record the index and selected platform manifest digests.

This inventory for D's mixed scope in `<ai-d>` includes the pinned controllers, all selectable runtimes and one retired registration. It assumes one image per deployment or registration. Each chart has a complete OCI reference, including retired NVIDIA `2.6.1` from C. A clean runner can locate that chart from D for qualified retention or recovery even though D has no corresponding offer. Its presence in the inventory grants no new selection rights. Digests are illustrative.

```yaml
artifacts:
  kserve@0.15.0:
    chart: "oci://registry.example.com/charts/kserve@sha256:<kserve-015>"
    images:
      controller: "registry.example.com/kserve@sha256:1111111111111111111111111111111111111111111111111111111111111111"
  vllm-nvidia@2.5.0:
    chart: "oci://registry.example.com/charts/vllm-nvidia@sha256:<serving-250>"
    images:
      predictor: "registry.example.com/cuda@sha256:7777777777777777777777777777777777777777777777777777777777777777"
  vllm-nvidia@2.6.1:
    chart: "oci://registry.example.com/charts/vllm-nvidia@sha256:<serving-261>"
    images:
      predictor: "registry.example.com/cuda@sha256:2222222222222222222222222222222222222222222222222222222222222222"
  vllm-nvidia@2.7.1:
    chart: "oci://registry.example.com/charts/vllm-nvidia@sha256:<serving-271>"
    images:
      predictor: "registry.example.com/cuda@sha256:8888888888888888888888888888888888888888888888888888888888888888"
  vllm-amd@2.4.0:
    chart: "oci://registry.example.com/charts/vllm-amd@sha256:<amd-240>"
    images:
      predictor: "registry.example.com/rocm@sha256:3333333333333333333333333333333333333333333333333333333333333333"
  vllm-amd@2.6.1:
    chart: "oci://registry.example.com/charts/vllm-amd@sha256:<amd-261>"
    images:
      predictor: "registry.example.com/rocm@sha256:4444444444444444444444444444444444444444444444444444444444444444"
  notebook-controller@1.2.0:
    chart: "oci://registry.example.com/charts/notebook-controller@sha256:<controller-120>"
    images:
      controller: "registry.example.com/notebook-controller@sha256:5555555555555555555555555555555555555555555555555555555555555555"
  pytorch-notebook@1.8.0:
    chart: "oci://registry.example.com/charts/pytorch-notebook@sha256:<notebook-180>"
    images:
      notebook: "registry.example.com/pytorch-notebook@sha256:6666666666666666666666666666666666666666666666666666666666666666"
  pytorch-notebook@2.4.0:
    chart: "oci://registry.example.com/charts/pytorch-notebook@sha256:<notebook-240>"
    images:
      notebook: "registry.example.com/pytorch-notebook@sha256:9999999999999999999999999999999999999999999999999999999999999999"
```

For `vllm-amd@2.6.1`, the CLI follows the offer to its `Component`, fetches the Helm chart at `<amd-261>` and verifies its digest against both records. It verifies the rendered `ClusterServingRuntime` predictor image against the inventory and checks the fetched image manifest digest. During verification, run inference and compare the actual predictor pod image digest with the same entry before commit. A mirror needs the full source and target inventories, including images absent from rendered Pods. Reject an incomplete mirror before activation.

### From customer selection to a verified plan

The publisher writes the rules once. Here is the mixed-GPU scope in D, including the deferred offer fields. These rules reference the inventory above by component name and version. The names and serialization remain provisional.

```yaml
product: "sha256:<openshift-ai-382>"
scopes:
  - platform: linux/amd64
    accelerators: [amd, nvidia]
    distribution: {name: openshift, minInclusive: "4.20.0", maxExclusive: "4.21.0"}
    deployer: {name: helm, minInclusive: "4.3.3", maxExclusive: "4.4.0"}
    publisherValues: "sha256:<publisher-values>"
    customerInputSchema: "sha256:<allowed-inputs>"
    availability: general
    freshInstall: true
    upgradeFrom: []
    featureChanges: [enable, disable]
    features:
      - name: gpu-model-serving
        apis: [serving.kserve.io/v1alpha1/ClusterServingRuntime]
        drivers: [rocm, cuda]
        defaults: [vllm-nvidia, vllm-amd]
        offers:
          - {name: vllm-nvidia, version: "2.7.1", from: ["2.5.0", "2.6.1"]}
          - {name: vllm-amd, version: "2.6.1", from: ["2.4.0"]}
        retainOnly: [vllm-nvidia@2.6.1]
      - name: workbenches
        defaults: [pytorch-notebook]
        offers:
          - {name: pytorch-notebook, version: "2.4.0", from: ["1.8.0"]}
    recovery: {class: in_place, until: commit}
```

- **Fresh selection.** Require `freshInstall` for a new installation. Resolve required and selected optional features against the product. A scope cannot omit a required feature. In this example at least one of the two optional features must be enabled. `defaults` selects applicable names from its pinned bindings. Each scope offer must reference an active payload entry for this product, feature and CPU. An empty offer list leaves only the applicable defaults.
- **Changing an installation.** For a product change, require the source product digest in the target scope's `upgradeFrom`. An empty list here excludes upgrades from other releases. In-place changes use the scope rules in the plan's payload even when the installed release is [withdrawn](#withdrawing-a-product-release). Keep the recorded scope and enabled features unless the rules allow a change. Check each optional feature change and each registration independently within this scope. A move to an offer requires its listed `from` version for an existing name. New selections follow the fresh rules. Never infer moves from version order.
- **Keeping a registration.** An unchanged version must still be a default, active choice or listed in `retainOnly`. Disabling and enabling a feature again counts as a new selection. A required replacement on a product upgrade takes precedence over retention. Missing rules grant no permission.
- **Recovery.** [`in_place`](installer-architecture.md#16-rollback-and-recovery) allows the recorded owner to restore the previous deployment and configuration before commit without restoring application data. Verify the source digests against the pinned inventory. A fresh install can remove only newly created resources that are safe to remove. A change that needs migration or a different recovery procedure requires an explicit qualified path.

The **local plan** is where the concrete states belong. Suppose an administrator requests only AMD `2.6.1` on OpenShift AI `3.8.2`, OpenShift `4.20.4` and Helm `4.3.3`.

| Deployment | Recorded source | Reviewed target | Rule |
| --- | --- | --- | --- |
| KServe | 0.15.0 | 0.15.0 | Product pin |
| NVIDIA | 2.6.1 | 2.6.1 | Retain only |
| AMD | 2.4.0 | 2.6.1 | Listed source for the AMD offer |
| Notebook controller | 1.2.0 | 1.2.0 | Product pin |
| Notebook image | 1.8.0 | 1.8.0 | Product default |

1. **Resolve.** `rhai upgrade` verifies D and follows the product and `qualification.ref` digests. Check the recorded installation against live deployments and resolve both features in the mixed scope. Missing CUDA, an unaccounted workbench or two separate single-GPU scopes block the plan.
2. **Review.** Verify the [inventories](#from-a-chart-to-running-images) and validate customer inputs. Pin the snapshot, product, attachment, scope, relevant rules, exact source and target digests, effective configuration, cluster, owners and recovery boundary. Show the AMD change from `<amd-240>` to `<amd-261>` and the four unchanged deployments.
3. **Apply.** After customer approval, recheck the plan digest, payload, selected bytes and live state. Journal the plan digest and source checkpoint before modifying the AMD deployment. Probe both predictors as a regular user and check running digests. Verify unchanged revisions and the workbench workload.
4. **Recover or commit.** Before commit the same owner can restore the recorded AMD chart and values after checking their digests, then repeat the probes. Missing or mismatched recovery bytes block restoration. Commit closes this rollback path.

### A deferred shared-provider patch

This example applies only after the [shared-provider experiment](../pilot-proposal.md#check-a-shared-provider-security-fix) succeeds. The signed release lists the provider change and the required product versions together. The publisher must qualify the participating products together.

```yaml
provider:
  name: example-provider
  source: {component: "sha256:<provider-2.1.0>"}
  target: {component: "sha256:<provider-2.1.1>"}
consumers:
  - name: example-serving
    source: {product: "sha256:<serving-1.2.0>"}
    target: {product: "sha256:<serving-1.2.1>"}
  - name: example-notebooks
    source: {product: "sha256:<notebooks-3.4.0>"}
    target: {product: "sha256:<notebooks-3.4.1>"}
```

Both products move from provider `2.1.0` to `2.1.1` under the same owner and deployer. All other bindings stay fixed. Each product's scope rules cover its supported installations. The [patch rules](variant-promotion.md#shared-provider-patches) require the full consumer set, verified coexistence and recovery of the previous provider and both source products. The local plan supplies the actual installation IDs and states. It uses [one commit](installer-architecture.md#aggregate-commit).

## OCI packaging

| Artifact | Proposed OCI artifact type | Metadata layer |
| --- | --- | --- |
| Product release | `application/vnd.redhat.rhai.product.v1` | `<product-name>-<version>.yaml` with the product and pinned records |
| Distribution snapshot | `application/vnd.redhat.rhai.payload.v1` | `payload.yaml` with product references, availability and any experimental runtime offer definitions |

Use an OCI image manifest for each artifact, an empty `application/vnd.oci.empty.v1+json` config and one `application/vnd.redhat.rhai.metadata.v1+yaml` layer. Set the filename in `org.opencontainers.image.title`. The external CLI starts from the signed payload. It follows the selected product and qualification references, then the required `chart.ref` values. Charts keep their native Helm packaging. [OCI artifact guidance](https://github.com/opencontainers/image-spec/blob/v1.1.1/manifest.md#guidelines-for-artifact-usage) · [Helm OCI registries](https://helm.sh/docs/topics/registries/)

Copy the signed manifest and signature, the selected product and qualification attachment, and all referenced executable and recovery inputs needed for the operation. Preserve their bytes and digests. Map repositories locally. Evidence such as SBOMs and provenance is optional for the mirror. [Disconnected preservation](installer-architecture.md#118-oci-relationships-and-disconnected-preservation)

## Installation, updates and retirement

### How the snapshot changes

A through F identify distinct payload digests. P and Q identify immutable OpenShift AI products `3.8.2` and `3.8.3`. Both already pin artifacts for both CPU architectures. RHAI Inference stays at `1.2.0`.

| Event | Snapshot | Product availability | Rules bound by `qualification.ref` |
| --- | --- | --- | --- |
| Publish `3.8.2` | A | P on AMD64 | Approve NVIDIA `2.6.1`, AMD `2.6.1` and notebook `2.4.0` on AMD64. |
| KServe qualifies on ARM64, notebook controller pending | A | Unchanged | None. The whole pinned composition must qualify. |
| Complete ARM64 qualification | B | P on both | Admit the same defaults and the notebook offer on ARM64. Keep AMD64 rules unchanged. |
| Release NVIDIA `2.7.1` | C | P on both | Add the AMD64 offer and updates from NVIDIA `2.5.0` and `2.6.1`. |
| Retire NVIDIA `2.6.1` | D | P on both | Close new selections of that exact name and version. Retain its installed support, update and recovery paths. AMD `2.6.1` remains selectable. |
| Patch KServe to `0.15.1` | E | P on both, Q on AMD64 | Add Q with the same defaults and all three active AMD64 offers from D. Approve the replacement path below. |
| Complete patch qualification | F | P and Q on both | Extend Q to ARM64 with the notebook offer. Preserve Q's AMD64 rules, digests and evidence. |

The publisher changes P's qualification reference from A through D. E keeps P's entry intact and adds Q with its own reference. F updates Q's platform and notebook offer lists and its qualification reference. No previously published bytes change.

### What must a maintenance release preserve?

**General availability requires a path for every supported installation in the advertised scope.** Use the preceding patch's support commitments, including any retired registrations still in use. Carry each choice forward or specify a required replacement or remediation with recovery. Omitting an inconvenient source cannot end its support.

A security fix can reach a subset earlier. Publish a **targeted fix** with explicit eligible sources, required changes and recovery in the same signed release format. Show the outstanding sources as blocked, identify the remediation owner and next action, and keep their support obligation open. No untested source can take that fix. Promote the patch generally only when coverage is complete. A targeted fix cannot split a shared provider or admit a withdrawn target.

For example, suppose the only missing path is from retired NVIDIA `2.6.1`. Here are the fields that would restrict an early Q release for the mixed scope.

```yaml
availability: targeted
freshInstall: false
upgradeFrom:
  - product: "sha256:<openshift-ai-382>"
    sourceVersionsIfPresent:
      - {feature: gpu-model-serving, name: vllm-nvidia, versions: ["2.5.0", "2.7.1"]}
recovery: {class: in_place, until: commit}
```

Check the committed source before applying requested changes. A workbench-only installation has no NVIDIA registration and passes this filter. A serving installation with NVIDIA `2.6.1` fails even if the request disables serving. An unreadable source always blocks the change. The filter admits 14 of the 20 supported installations. The other six still need a fix.

For E, the publisher tests Q's new KServe digest against both serving registrations. It qualifies retention of current defaults and offers and a replacement for NVIDIA `2.6.1`. A new snapshot can now publish the same Q product for the full mixed scope. Replace the targeted filter with the following rules.

```yaml
availability: general
freshInstall: true
upgradeFrom:
  - product: "sha256:<openshift-ai-382>"
    replacements:
      - {feature: gpu-model-serving, name: vllm-nvidia, from: "2.6.1", to: "2.7.1"}
recovery: {class: in_place, until: commit}
```

Apply the replacement only when that source is installed. Reject requests that conflict with it. The plan binds the exact product and chart digests on both sides, preserves AMD and notebook selections and specifies recovery to the recorded P installation before commit. Q never needs to offer the retired version to fresh installations.

Dropping Q's AMD offer or omitting the NVIDIA replacement would block general availability for the mixed installation. Later offers for an older supported patch must also preserve a path to applicable maintenance releases.

### Can one accelerator qualify first?

Yes. Consider a separate rehearsal of E on AMD64. P supports three accelerator scopes. Each selects the applicable subset of the product's pinned runtime defaults. Keep P available while Q qualifies. Q can list `linux/amd64` once the NVIDIA-only scope passes. Discovery must still show AMD-only and mixed clusters as pending for Q. They stay on P until their own scopes qualify.

| Recorded P scope | First Q publication | Later Q publication |
| --- | --- | --- |
| NVIDIA only | Admit once all NVIDIA sources have a path. | Preserve those rules and artifacts. |
| AMD only | Pending. Stay on P. | Admit after AMD qualification. |
| NVIDIA and AMD | Pending. Never remove AMD to take the patch. | Admit once coexistence and every supported transition qualify. |

The later payload pins an expanded qualification attachment for the same Q product digest. The NVIDIA rules and artifacts stay unchanged. Two separate single-accelerator scopes cannot authorize a mixed installation. If supporting these scopes costs as much as maintaining variants, reconsider the earlier model.

### Withdrawing a product release

Ship an ordinary security correction as a z-stream. If a release must no longer be installed, keep its identity in the next signed payload and mark the product entry `withdrawn` across all scopes. Withdrawal overrides general and targeted availability for new installs and moves into that version. **Publish the withdrawal even if there is no fix yet.**

Require `reason` and `advisory`. Omit `fixedVersion` until a fix qualifies for at least one affected source and scope. For example, the first notice for RHAI Inference `1.2.0` contains the first two fields under `withdrawn`. A later payload adds the last field as shown here.

```yaml
name: rhai-inference
version: "1.2.0"
ref: "oci://registry.example.com/products/rhai-inference@sha256:<rhai-inference-120>"
withdrawn:
  reason: "A new installation can corrupt the model store."
  advisory: "EXAMPLE-001"
  fixedVersion: "1.2.1"  # Omit until a fix qualifies.
```

When present, `fixedVersion` points to a separate, non-withdrawn entry for the same product in this payload. Check the scope and prerequisites before recommending it. A new installation requires `freshInstall: true`. An upgrade requires the withdrawn product digest in the fix's `upgradeFrom` rule and a match for any source filters. A targeted fix may cover only some installations.

Qualify recovery for the upgrade. If returning would be unsafe, override the scope's recovery class for this source.

```yaml
upgradeFrom:
  - product: "sha256:<rhai-inference-120>"
    recovery:
      class: forward_only
      boundary: firstStoreWrite
      procedure: resumeStoreRepair
```

The release binds the tested procedure and its artifacts. Show the boundary before approval. After `firstStoreWrite`, resume the repair and verify the workload. Never reinstall the unsafe source past that boundary.

For new plans, apply the following rules to the complete operation, including implicit dependency changes. Show the withdrawal warning, reason and advisory in status and in plans affecting the withdrawn version. Leave workloads running until the customer approves a change.

| Operation with a payload that records the withdrawal | Result |
| --- | --- |
| Install the withdrawn version, use it as an upgrade destination or intermediate hop, or switch managers to it | Block before writes, including an explicit version or an OLM conversion at the same version. |
| Check for a fix | If `fixedVersion` is absent, report that this payload lists no fix and point to the advisory. If the fix excludes this scope or source, explain the blocker and next action. Offer only an eligible path. |
| Upgrade away from the withdrawn version | Check the actual installed source against the destination's signed rules and review the recovery boundary. |
| Change features or settings at the same version | Apply the normal scope rules and show the withdrawal warning in the plan. |
| Uninstall | Allow the normal reviewed [removal procedure](installer-architecture.md#153-disablement-and-removal). |
| Recover an existing run | Use its pinned plan, journal, recovery class and boundary. A status warning cannot change them. |

In-place changes keep the same installation, product digest, scope and manager. Allow any change the scope permits. All normal ownership, drift, verification and recovery checks still apply. If enabling a feature is unsafe, the publisher closes that path in the next payload using the scope's existing feature rules.

In the [OpenShift AI example](#openshift-ai-with-serving-and-workbenches), a customer with both features can disable optional serving, keep workbenches and re-enable serving while the scope permits it. [RHAI Inference](#hypothetical-reuse-across-two-products) requires serving, so disabling it would fail even before withdrawal.

A [plan pinned to an earlier payload](#when-does-approval-expire) cannot see the later withdrawal. Withdrawing a release never changes the product digest, removes resources or schedules an upgrade. [Retiring one offer](#what-does-retirement-permit) has a narrower effect.

### What does retirement permit?

Using the plan's payload, check each registration against its role in the operation and apply the same scope rules to the complete installation.

| Operation | Eligibility in D |
| --- | --- |
| Select a new registration | Use a qualified default or active offer. NVIDIA `2.6.1` is closed to new use. |
| Retain an installed registration | Keep its exact supported digests if the transition permits retention. This includes retired NVIDIA `2.6.1` during the [AMD update](#from-customer-selection-to-a-verified-plan). |
| Update a registration | Require an authorized move from the recorded source to an eligible target. NVIDIA can move from retired `2.6.1` to active `2.7.1`. |
| Recover before commit | Restore only the recorded source under the plan's recovery rules after checking the source digests. Retirement alone leaves that path open. |

If retention fails, stop before writes. Identify the affected registration and offer a qualified replacement for separate review, or direct the operator to remediation when no path exists. Never silently replace a peer.

### What the customer sees

| Starting point on AMD64 | Customer action | Result |
| --- | --- | --- |
| Fresh install from D | Enable serving on P for both GPUs | Install both defaults or explicitly select updates by name. |
| Plan pinned to C | Install NVIDIA `2.6.1` after D is published | C still permits the selection. A new plan using D rejects it. |
| Installed NVIDIA `2.6.1` and AMD `2.4.0` from C | Update only AMD on P | Apply AMD `2.6.1` from D and keep the supported NVIDIA deployment unchanged. |
| Installed NVIDIA `2.6.1` from C | Update only NVIDIA on P | Select `2.7.1` from D. Pre-commit recovery can restore the recorded `2.6.1`. |
| Installed NVIDIA `2.6.1` from C | Upgrade to Q from E | Review the KServe patch and NVIDIA replacement together. Declining the replacement leaves P unchanged. |
| Installed NVIDIA `2.7.1` and AMD `2.6.1` from D | Upgrade to Q from E | Review the KServe patch. Both registration deployments retain their digests and revisions. |

For GitOps, review the rendered plan and pinned chart and values changes together in Git. An administrator or CI runner initializes the journal and performs finite lifecycle work. Argo CD applies the chart changes and reconciles the approved revision. Direct execution uses the existing Helm owner. Both follow the [same approval and recovery contract](../cli/cli-automation-and-recovery.md).

Runtime selection would extend the same-release configuration workflow in `rhai upgrade`. Preview the owning deployment, affected consumers, source and target digests, namespace and recovery boundary. Verify a prediction as a regular user before commit.

### When does approval expire?

A plan uses the payload digest it pins. A later publication does not change it. Before writing, verify the approved plan digest, payload signature, minimum CLI version and referenced digests. Recheck cluster identity, platform, source state, configuration, prerequisites, ownership and drift. Resume against the same plan and journal, accounting for work already completed.

A changed executable input, target, payload or relevant live precondition requires a new plan and review. A failed verification blocks execution. A cluster patch inside a supported interval needs no new publication but can still change a reviewed precondition.

### How current is a mirror?

A mirror knows only the payload it carries. The signature authenticates that snapshot. It cannot reveal a withdrawal published later. Show the digest in use. To see newer withdrawals, import a newer signed payload and use it for status and new plans. The same limitation applies to a connected runner using an older pinned payload. No online check is required.

[CLI upgrade workflow](../cli/cli-interface.md#rhai-upgrade) · [Plan approval and recovery](../cli/cli-automation-and-recovery.md)
