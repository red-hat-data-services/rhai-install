---
title: Incremental pipeline examples and pilot checks
status: draft
date: 2026-12-18
role: research examples
---

# Incremental pipeline examples and pilot checks

Use these cases to test the [build and promotion pipeline](build-and-promotion-pipeline.md). The KServe merge is real. Product releases, bindings and qualification results are illustrative. The [first live POC](../pilot-proposal.md#first-live-poc) uses fixed defaults. Runtime offers and cross-product provider changes are [deferred experiments](../pilot-proposal.md#when-to-extend-the-release-model).

[Controller update](#a-kserve-nudge-pr-from-build-to-payload) · [Runtime offer](#add-or-update-a-runtime) · [Other changes](#other-changes) · [Acceptance cases](#acceptance-cases) · [Go pilot](#implement-the-first-step-in-go)

## A KServe nudge PR from build to Payload

On 14 December 2026 the Konflux bot updated the KServe controller in [rhods-operator PR #63326](https://github.com/red-hat-data-services/rhods-operator/pull/63326/files). The [merge](https://github.com/red-hat-data-services/rhods-operator/commit/c2d008416ebf3f4b1536384701098ef132463df9) changed `RELATED_IMAGE_ODH_KSERVE_CONTROLLER_IMAGE` in `build/operator-nudging.yaml` on `rhoai-3.7-ea.1`. The [subsequent run](https://github.com/red-hat-data-services/rhods-operator/actions/runs/49379031790) failed while committing and pushing changes. The merge proves which digest entered Git. Delivery remains unconfirmed.

### Proposed replay

The [downstream producer](https://github.com/red-hat-data-services/kserve/blob/e6033523d662f5bc09274487485d29c2a4cb6788/.tekton/odh-kserve-controller-v3-7-ea-1-push.yaml#L11-L22) already updates an operator pin. Preserve that target while OLM delivery needs it. Suppose the installer also tracks the same repository in `components/kserve/candidate.yaml`. OpenShift AI and RHAI Inference both use this controller in independent installations. The new PR changes just that candidate pin.

```diff
 images:
-  controller: quay.io/rhoai/odh-kserve-controller-rhel9@sha256:649f06f68edb1ce14c53d73b268a5115db9f9a53973e11711569a78d117b229b
+  controller: quay.io/rhoai/odh-kserve-controller-rhel9@sha256:824b86bd22e8f52433fb1ceb8951495e1c1e43266280ef2329431f01bebb25a8
```

1. **Review and merge.** Verify the producer, source stream, trusted build identity, intended file and digest. Run source checks. Accept the candidate without changing either product's approved controller.
2. **Qualify.** Reuse the built image. Verify its SBOM, contracts and startup. Test it with the predictor bound by each product. The OpenShift probe passes. The portable Kubernetes (xKS) probe fails. Skip the dependent Inference product checks. Notify the Inference team and link one issue from the PR. The controller pin changed, so package a new OpenShift AI patch. Verify update and recovery from every supported source.
3. **Promote.** Publish that exact OpenShift AI digest with its qualification. Keep Inference on `649f06f`. Reject managed sharing between installations. The deferred [joint provider patch experiment](../pilot-proposal.md#check-a-shared-provider-security-fix) can proceed only after both products qualify the same replacement and recovery together.

![Merge the candidate pin, verify component evidence and exercise both serving combinations. A failed xKS probe opens an issue. Only the independent OpenShift AI patch advances.](images/nudge-sequence.svg)

Use one PR writer. Configure a native nudge in Konflux or Renovate in GitHub Actions. Restrict changes to the expected repository and pin file. Check the source stream independently because the [Konflux implementation](https://github.com/konflux-ci/integration-service/blob/fd934f3d22cd58005dd086b4b53aa46d68ae02e1/internal/controller/buildpipeline/buildpipeline_adapter.go#L611-L625) can match by component name alone.

## Add or update a runtime

A new runtime default ships through a product release. The following cases exercise an optional additional choice for an existing role.

| Change | Find the affected selections | Checks to run |
| --- | --- | --- |
| First version of a new predictor | Match the proposed offer to eligible products, feature roles and platforms. | Check the runtime, register it with the pinned KServe, run a prediction and verify removal restores the prior state. |
| New version of an existing predictor | Compare current and proposed product bindings and offers. Include each affected feature and supported source version. | Check the changed runtime and its KServe interaction. Test fresh selection, update and recovery for the affected registrations. |

For example, an AMD image update exercises the AMD registration **with** KServe. It does not rerun KServe's standalone suite, the workbench suite or an independent NVIDIA suite. If the registration changes which runtime handles a model format, include the competing predictor in a joint selection test. A shared controller alone does not make all of its clients affected.

### Example Payload for a runtime update

S1 and S2 form a self-contained example of the [Payload format](../architecture/product-composition-and-release-metadata.md#one-payload-for-multiple-product-releases). Use the [pipeline fixture](../../examples/incremental-pipeline/input.json) for its bindings. The [bundle reuse example](../architecture/product-composition-and-release-metadata.md#hypothetical-reuse-across-two-products) uses a separate hypothetical catalog. Keep the two sets of example versions and digests separate.

In S1, OpenShift AI uses `gpu-model-serving` and RHAI Inference uses `inference-serving`. Both products already support AMD `2.4.0` (R1), with chart H, image I1 and a recorded recovery path. Neither offers `2.6.1` (R2). The OpenShift AI product artifact P already exists.

![Test R2 with pinned KServe and check the affected transitions. Reuse chart H, product P and unaffected evidence. The signed Payload S2 adds R2 for OpenShift AI and retains the prior Inference entry.](images/runtime-offer.svg)

In this example, the new AMD predictor passes on OpenShift and fails on xKS. The new AMD image I2 works with the existing parameterized chart H. The merged nudge pins I2. The qualification records the tested chart and image digests. The publisher checks the previous signed inventories, including retired offers. A different image for the same runtime version and target requires a new implementation version.

| Item | Before | After |
| --- | --- | --- |
| OpenShift AI product and default AMD version | P, `2.4.0` | P, `2.4.0` |
| AMD chart and image for the selected runtime | H, I1 | H, I2 if explicitly selected |
| OpenShift AI qualification attachment | Q1 | Q2 adds R2 to its eligible scope and preserves unaffected rules and inventories |
| Inference product and qualification | P-xks, Q-xks | Both unchanged after its failed test |
| Signed Payload | S1 | S2 |

Update `qualification.ref` and `runtimes` together. The [attachment](../architecture/product-composition-and-release-metadata.md#what-the-signature-covers) lists eligible versions, supported sources, moves and recovery. Qualify every combination the rules permit. A mixed installation needs its own scope. Select at most one version per runtime name per feature.

Compare the complete [S1 input](../../examples/incremental-pipeline/input.json) with the [expected S2 planner output](../../examples/incremental-pipeline/expected.json). Each item in `baseline` or `next` represents one YAML document. Digest labels are abbreviated. The product pins the default AMD version internally. Preserve the NVIDIA offer and Inference entry. Publication leaves installed registrations untouched.

## Other changes

A library fix starts with a dependency PR. A prior SBOM can identify the AMD image that contains the library. Rebuild that image, nudge its pin and use the product bindings to find both serving tests.

![A library fix triggers an AMD rebuild. After the nudge merges, test the new digest with each product's pinned KServe.](images/consumer-graph.svg)

| Change | Expected result |
| --- | --- |
| Correct a notebook volume mount | Repackage the chart, retain the image and test the affected profiles. Start a notebook, save a file, upgrade and recover. Verify the file survives. Skip serving probes unless a shared storage contract changes. |
| Add Optimized inference | Resolve Model Express with the pinned KServe. Test enablement, coexistence with Model serving and removal. Publish a new product definition while reusing compatible images and charts. |
| Change a shared feature requirement | Resolve every consuming product, including products that pin different versions. Test the changed interactions. A changed bundle pin requires a new product version. |
| Support a new model on a GPU | Use the existing runtime when possible. Check scheduling, model loading and prediction with the proposed driver. Extend only the applicable qualification. Repeat on another driver to prove the evidence is target-specific. |
| Promote early access to stable | Verify the prior approval, required soak, stable policy and advisory. Copy missing artifacts by digest. Run missing checks, publish the approved snapshot and update stable discovery. |

## Implement the first step in Go

Create `examples/incremental-pipeline/plan.go` using the Go standard library. Read [one JSON object](../../examples/incremental-pipeline/input.json) from stdin and write [one plan](../../examples/incremental-pipeline/expected.json) to stdout. Exit nonzero with empty stdout on error. CI supplies one verified optional runtime and one joint selection per product. Independent selections use `<request ID>/<selection>` identities. Each binding’s `qualification` references a verified attachment.

This test fixture predates the scope rules and `spec.minCliVersion`. Its partial payload is unsuitable for installation. Its `decisions` map and `binding.decision` hold synthetic evidence IDs for a publisher retry test. Preserve them for the supplied checks. They are never installer inputs. The fixture checks that a retry preserves evidence. It cannot prove compatibility or authorize a mixed installation.

Run the [supplied checks](../../examples/incremental-pipeline/check/main.go) from the repository root. Fix failures until the command prints `All planner checks passed`. The checks compare decoded JSON and include multiple features, conflicts and retries.

```sh
cd examples/incremental-pipeline
go build -o ./plan plan.go && go run check/main.go ./plan
```

1. **Validate before filtering.** Require a request ID, a nonempty base equal to the channel head, `request.component` equal to `candidate.metadata.name` and a nonempty `candidate.spec.version`. Accept `pin-merge` with a digest or `source-merge`. For **every** binding require one baseline product matching name and version, a feature, peers, platforms and a qualification. Reject empty fields or platforms outside that product entry. Reject duplicate product/feature pairs or conflicting qualifications for one product.
2. **Select.** Walk bindings in input order. Keep bindings whose `peers` contain the candidate unless `channel.committed` contains `<request ID>/<product>`. This fixture treats a product's affected bindings as one joint selection, so product ID stands for selection ID. Independent selections use `<request ID>/<selection>`. No groups means four empty lists and `next: null`. For `source-merge`, require `request.revision` and `request.inputs`, the digest of all build inputs. `verifiedBuild` has `id`, `revision`, `inputs` and `digest`. Reuse it only when its ID, revision and inputs match the request and its digest is nonempty. If no output matches, list the candidate once in `build`. A passing test alone cannot identify a build. A `pin-merge` always reuses its pinned digest.
3. **Check.** Follow the table below. Only `pass` and verified `reuse` unlock the next step. List every reached check except `reuse` in `test`, including missing and failed checks. List each selected product in `publish` if its product check passes, otherwise in `hold`. Sort and deduplicate all four lists. Use `[]` for empty lists.
4. **Assemble.** With no passes set `next` to null. Otherwise copy the baseline. Require `decisions` for every referenced qualification and `binding.decision`. For each passing product, the proposed attachment must include its current evidence IDs plus `binding.decision`. Missing or conflicting evidence is an input error. Preserve the winner's evidence and requalify changed combinations. Set `qualification.ref` and offers together. An offer matches candidate name/version plus feature/platforms. Preserve other fields. Append missing offers in **binding order**. Match Components by name/version, append the complete candidate if absent, retain it if identical, and reject conflicting content. Keep chart ref separate from image digest.

| Check ID | When to run |
| --- | --- |
| `component/<name>` | Once for the candidate |
| `integration/<product>/<feature>` | Every selected binding after the component passes, independently of sibling results |
| `product/<product>` | Once after **all** selected integrations for this product pass |

## Acceptance cases

After the CPU install, run these against either CI option with real bindings, digests and evidence.

| Challenge | Required outcome |
| --- | --- |
| Deliver a build event and its merged nudge | Qualify once on merge. Reuse the image and unaffected peers. |
| Add a GPU for an existing runtime | With existing pins, build nothing. Test the exact accelerator set, driver, prediction and recovery. Require a qualified transition to change the installed set. |
| Qualify ARM64 after AMD64 | Keep ARM64 unavailable until the advertised composition and defaults pass. Expand the attachment and snapshot. Preserve the product, AMD64 rules and executable digests. |
| Add an unrelated offer after review | Apply the plan using its pinned payload. Verify the approved digest, required inputs and live state before writes. |
| Remove a required binding or substitute an untrusted run attempt | Block publication of the affected release. |
| Keep one consumer queued or failing | Ship the independent consumer. Block managed reuse across installations outside the deferred experiment. |
| Repeat a failure notification | Update one issue and link recovery. Retry reporting separately. |
| Race two publishers or lose an acknowledgement | Preserve both valid changes once. Channel discovery follows the winning Git pointer. A client with a pinned signed payload can use it independently of the pointer. |
| Race two offers for one product | Reject stale evidence missing the winner's change. Refreshed evidence covers both changes and their interaction. Replay after lost acknowledgement skips publication. |
| Retire and reauthorize an offer | A stale retry cannot undo the newer authorization. Preserve [recovery paths](../architecture/product-composition-and-release-metadata.md#what-must-a-maintenance-release-preserve). |
| Use a disconnected mirror | Preserve the payload and signature. Verify the minimum CLI version and referenced digests, including recovery content. An [older mirror](../architecture/product-composition-and-release-metadata.md#how-current-is-a-mirror) cannot report a later withdrawal. |
| Withdraw an unsafe release | Preserve its digest. Publish the reason and advisory before any fix is ready. Add a fix for one scope, then verify that another scope sees the advisory without an upgrade offer. Test eligible upgrades and recovery. |
