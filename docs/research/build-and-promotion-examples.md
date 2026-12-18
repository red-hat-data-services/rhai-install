---
title: Incremental pipeline examples and pilot checks
status: draft
date: 2026-12-18
role: research examples
---

# Incremental pipeline examples and pilot checks

Use these cases to test the [build and promotion pipeline](build-and-promotion-pipeline.md). These are [later rehearsals](https://github.com/red-hat-data-services/rhai-install/blob/a124cd971d1085888984972585b7f715738f23d5/docs/pilot-proposal.md#separate-phase-1-qualification) after the CPU-only install. The KServe merge is real. Product releases, bindings and qualification results are illustrative.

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
3. **Promote.** Publish that exact OpenShift AI digest with its qualification. Keep Inference on `649f06f`. If both installations share one registration that can hold only one digest, hold both.

![Merge the candidate pin, verify component evidence and exercise both serving combinations. A failed xKS probe opens an issue. Only the independent OpenShift AI patch advances.](images/nudge-sequence.svg)

Use one PR writer. Configure a native nudge in Konflux or Renovate in GitHub Actions. Restrict changes to the expected repository and pin file. Check the source stream independently because the [Konflux implementation](https://github.com/konflux-ci/integration-service/blob/fd934f3d22cd58005dd086b4b53aa46d68ae02e1/internal/controller/buildpipeline/buildpipeline_adapter.go#L611-L625) can match by component name alone.

## Add or update a runtime

| Change | Find the affected selections | Checks to run |
| --- | --- | --- |
| First version of a new predictor | Match the proposed offer to eligible products, feature roles and platforms. | Check the runtime, register it with the pinned KServe, run a prediction and verify removal restores the prior state. |
| New version of an existing predictor | Compare current and proposed product bindings and offers. Include each affected feature and supported source version. | Check the changed runtime and its KServe interaction. Test fresh selection, update and recovery for the affected registrations. |

For example, an AMD image update exercises the AMD registration **with** KServe. It does not rerun KServe's standalone suite, the workbench suite or an independent NVIDIA suite. If the registration changes which runtime handles a model format, include the competing predictor in a joint selection test. A shared controller alone does not make all of its clients affected.

### Example Payload for a runtime update

This fixture uses the [Payload format](runtime-release-metadata-proposal.md#one-payload-for-multiple-product-releases). In S1 both products already support AMD `2.4.0` (R1), with chart H, image I1 and a recorded recovery path. Neither offers `2.6.1` (R2). OpenShift AI uses the feature identifier `gpu-model-serving`. The product artifact P already exists.

![Test R2 with pinned KServe and check the affected transitions. Reuse chart H, product P and unaffected evidence. The signed Payload S2 adds R2 for OpenShift AI and retains the prior Inference entry.](images/runtime-offer.svg)

In this example, the new AMD predictor passes on OpenShift and fails on xKS. The new AMD image I2 works with the existing parameterized chart H. The merged nudge pins I2. The qualification records the tested chart and image digests. The publisher checks the previous signed inventories, including retired offers. A different image for the same runtime version and target requires a new implementation version.

| Item | Before | After |
| --- | --- | --- |
| OpenShift AI product and default AMD version | P, `2.4.0` | P, `2.4.0` |
| AMD chart and image for the selected runtime | H, I1 | H, I2 if explicitly selected |
| OpenShift AI qualification attachment | Q1 | Q2 adds a decision for R2 and preserves unchanged decision digests |
| Inference product and qualification | P-inference, Q-inference | Both unchanged after its failed test |
| Signed Payload | S1 | S2 |

Update `qualification.ref` and `runtimes` together. The [attachment](runtime-release-metadata-proposal.md#what-the-signature-covers) contains a decision for the complete target installation. Listing NVIDIA and AMD offers gives no approval to combine them. Require one decision covering both for a mixed installation. Select at most one version per runtime name per feature instance.

Compare the complete [S1 input](../../examples/incremental-pipeline/input.json) with the [S2 decision](../../examples/incremental-pipeline/expected.json). Each item in `baseline` or `next` represents one YAML document. Digest labels are abbreviated. The product pins the default AMD version internally. Preserve the NVIDIA offer and Inference entry. Publication leaves installed registrations untouched.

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

Create `examples/incremental-pipeline/plan.go` using the Go standard library. Read [one JSON object](../../examples/incremental-pipeline/input.json) from stdin and write [one decision](../../examples/incremental-pipeline/expected.json) to stdout. Exit nonzero with empty stdout on error. CI supplies one verified optional runtime and one joint selection per product. Independent selections use `<request ID>/<selection>` identities. Each binding’s `qualification` references a verified attachment. `decisions` maps each qualification ref to illustrative immutable decision digests. `decision` identifies the new selection. The example simulates gates and assembly and cannot infer approval of a mixed selection.

Run the [supplied checks](../../examples/incremental-pipeline/check/main.go) from the repository root. Fix failures until the command prints `All planner checks passed`. The checks compare decoded JSON and include multiple features, conflicts and retries.

```sh
cd examples/incremental-pipeline
go build -o ./plan plan.go && go run check/main.go ./plan
```

1. **Validate before filtering.** Require a request ID, a nonempty base equal to the channel head, `request.component` equal to `candidate.metadata.name` and a nonempty `candidate.spec.version`. Accept `pin-merge` with a digest or `source-merge`. For **every** binding require one baseline product matching name and version, a feature, peers, platforms and a qualification. Reject empty fields or platforms outside that product entry. Reject duplicate product/feature pairs or conflicting qualifications for one product.
2. **Select.** Walk bindings in input order. Keep bindings whose `peers` contain the candidate unless `channel.committed` contains `<request ID>/<product>`. This fixture treats a product's affected bindings as one joint selection, so product ID stands for selection ID. Independent selections use `<request ID>/<selection>`. No groups means four empty lists and `next: null`. For `source-merge`, require `request.revision` and `request.inputs`, the digest of all build inputs. `verifiedBuild` has `id`, `revision`, `inputs` and `digest`. Reuse it only when its ID, revision and inputs match the request and its digest is nonempty. If no output matches, list the candidate once in `build`. A passing test alone cannot identify a build. A `pin-merge` always reuses its pinned digest.
3. **Check.** Follow the table below. Only `pass` and verified `reuse` unlock the next step. List every reached check except `reuse` in `test`, including missing and failed checks. List each selected product in `publish` if its product check passes, otherwise in `hold`. Sort and deduplicate all four lists. Use `[]` for empty lists.
4. **Assemble.** With no passes set `next` to null. Otherwise copy the baseline. Require `decisions` for every referenced qualification and `binding.decision`. For each passing product, the proposed attachment must include its current decision digests plus `binding.decision`. Missing or conflicting evidence is an input error. Preserve winner decisions and requalify changed combinations. Set `qualification.ref` and offers together. An offer matches candidate name/version plus feature/platforms. Preserve other fields. Append missing offers in **binding order**. Match Components by name/version, append the complete candidate if absent, retain it if identical, and reject conflicting content. Keep chart ref separate from image digest.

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
| Qualify ARM64 after AMD64 | Keep ARM64 unavailable until the advertised composition and defaults pass. Expand the attachment and snapshot. Preserve the product, AMD64 decision and executable digests. |
| Add an unrelated offer after review | Record both snapshots. Preserve approval only if the selected decision, inputs, transition and relevant live state still match. |
| Remove a required binding or substitute an untrusted run attempt | Block the affected selection. |
| Keep one consumer queued or failing | Ship the independent consumer. With a shared registration, require joint success. |
| Repeat a failure notification | Update one issue and link recovery. Retry reporting separately. |
| Race two publishers or lose an acknowledgement | Preserve both valid decisions once. Ignore a staged Payload until its Git update succeeds. |
| Race two offers for one product | Reject stale evidence missing the winner's decision. Refreshed evidence contains both decisions. Replay after lost acknowledgement skips publication. |
| Retire and reauthorize an offer | A stale retry cannot undo the newer authorization. Preserve [recovery paths](runtime-release-metadata-proposal.md#what-must-a-maintenance-release-preserve). |
| Use a disconnected mirror | Copy the snapshot unchanged. Verify selected artifacts, attachments, recovery content, signatures and [freshness](runtime-release-metadata-proposal.md#how-current-is-a-mirror) before writes. |
