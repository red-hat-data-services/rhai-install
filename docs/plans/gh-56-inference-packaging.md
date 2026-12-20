# Package RHAI Inference for OpenShift and native Kubernetes

[Issue #56](https://github.com/red-hat-data-services/rhai-install/issues/56)
covers a fresh, connected Linux amd64 CPU installation with Helm 4. One
`rhai-inference` product supplies the same KServe controller, runtime and
model on both platforms. Administrators decide whether to reuse or install
certificate services. The target platform determines how installation works.

This is a plan. The charts, tests, release workflow and qualification evidence
are future deliverables. Use a dedicated local worktree based on main.
Treat PRs [#61](https://github.com/red-hat-data-services/rhai-install/pull/61),
[#62](https://github.com/red-hat-data-services/rhai-install/pull/62),
[#63](https://github.com/red-hat-data-services/rhai-install/pull/63) and
[#64](https://github.com/red-hat-data-services/rhai-install/pull/64) as
design inputs without merging them. Before implementation, record the
[#55 approvals](https://github.com/red-hat-data-services/rhai-install/blob/4861af8a9d7e8e6d3c9ebabd63a6e98c5fa99833/docs/design/rhai-inference-poc/approval-records.yaml)
and confirm the execution and publication arrangements in
[#44](https://github.com/red-hat-data-services/rhai-install/issues/44).

Issue #56 supplies charts, lifecycle artifacts, documented contracts and
verification cases. Discovery belongs to #45, resolution to #46 and live
execution to #47. Use direct Helm commands in the walkthroughs. Do not build
a parallel installer or implement product metadata validation from #57.

## Repositories needed for #56

- [rhai-install](https://github.com/red-hat-data-services/rhai-install) holds the design and is where the charts, tests and release workflow belong.
- [odh-gitops](https://github.com/red-hat-data-services/odh-gitops) shows how to install cert-manager via an OpenShift Subscription or directly with Helm on native Kubernetes.
- [kserve](https://github.com/red-hat-data-services/kserve) supplies the controller chart, CRDs, serving runtime definitions and image variable mappings.
- [RHOAI-Build-Config](https://github.com/red-hat-data-services/RHOAI-Build-Config) maps those variables to the image digests shipped with RHAI.

## What to reuse from odh-gitops

The [#55 source trace](https://github.com/red-hat-data-services/rhai-install/blob/4861af8a9d7e8e6d3c9ebabd63a6e98c5fa99833/docs/design/rhai-inference-poc/evidence/sources.yaml)
identifies `odh-gitops@c1972976822cfd5348415131048cb9deb270676d` as the
operator's dependency source. The published 3.6 parent chart came from
[RHOAI-Build-Config](https://github.com/red-hat-data-services/RHOAI-Build-Config/tree/250dc8a62d0b3bf2b842550530205d74c9e0cbeb/helm/rhai-on-xks-chart).
Keep those identities separate. The following comparison uses the dependency
pin and the inspected `rhoai-3.6` revision `675978d222b4af0de39117804fd0b29a9f4dc48f`.

| Upstream evidence | Consequence for #56 |
| --- | --- |
| The [xKS parent](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-xks-chart/Chart.yaml) moved from 3.5.0 to 3.6.0 and gained an xKS gateway dependency. Both revisions use the same local `cert-manager-operator` chart 1.1.0, Git tree `542d2260544e4484ab7240b185beb86f23f5fbb3`. | Import only the [provider](https://github.com/red-hat-data-services/odh-gitops/tree/c1972976822cfd5348415131048cb9deb270676d/charts/dependencies/cert-manager-operator) for native Kubernetes. Keep its own release identity. The platform auth gateway is unrelated to inference routing. |
| The [OpenShift entry point](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-openshift-chart/templates/dependencies/cert-manager/operator.yaml) applies profile values, evaluates `shouldInstall` and checks OLM mode. The [helpers](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-openshift-chart/templates/definitions/_helpers.tpl) resolve true, false or auto from active components, services and dependent features. | Resolve the explicit provider choice once in product planning. Avoid duplicating profile inheritance, automatic installation or cluster lookups in Helm. |
| The [OLM helper](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-openshift-chart/templates/definitions/_operator.tpl) normally creates Namespace, OperatorGroup and Subscription. A version can set startingCSV and switch approval to Manual. | Use only the [standalone Subscription](https://github.com/red-hat-data-services/odh-gitops/blob/c1972976822cfd5348415131048cb9deb270676d/components/operators/cert-manager/subscription.yaml). Require the other two resources beforehand. |
| The [xKS values](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-xks-chart/values.yaml) enable the subchart by default. The [pull-secret template](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-xks-chart/templates/pull-secret.yaml) includes both provider namespaces when selected. | Require explicit opt-in. Accept references to existing pull Secrets. Check access by namespace without copying credentials, logging values or assuming a cluster-wide pull secret. |
| The [xKS walkthrough](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-xks-chart/README.md) warns that waiting for the whole installation can deadlock. Post-install jobs create wrapper CRs, then wait for Gateway APIs, a CA Secret and an Istio class. | Give each dependency a bounded readiness check before deploying its consumer. Omit platform and cloud operators, wrapper CRs, migration hooks, hard-coded Istio assumptions and automatic ownership takeover. |

## One provider choice, two installation paths

Use one optional local chart, `charts/cert-manager`, with two mutually exclusive
templates. `certManager.enabled` is a product choice, default false. The
resolver supplies the chart's required `platform` from the target profile.
An unknown platform or incompatible values must fail before any writes.

| Selection | Render and ownership | Required checks |
| --- | --- | --- |
| Disabled on either platform | Omit the entire provider release, its CRDs, image pulls and permissions. The customer retains ownership. | Verify compatible APIs, controller, webhook, cainjector and a usable issuer. A missing provider blocks until the admin supplies it or opts in. |
| Enabled on OpenShift | Render exactly one `operators.coreos.com/v1alpha1` Subscription named `openshift-cert-manager-operator` in `cert-manager-operator`. OLM and the provider own everything downstream. | Require the namespace, compatible AllNamespaces OperatorGroup, OLM and healthy catalog. Follow the InstallPlan and installed CSV to success, then verify the operand. |
| Enabled on native Kubernetes | Pure Helm installation of the Red Hat cert-manager operator and `CertManager/cluster` using the pinned xKS templates. Stage the provider CRDs separately. No Subscription, OperatorGroup, OLM or OpenShift control plane. | Verify prerequisites, established CRDs, operator rollout, operand pods, webhook endpoints and CA injection. Prove operation on clean Kind without platform API stubs. |

### OpenShift details

Use channel `stable-v1`, source `redhat-operators`, source namespace
`openshift-marketplace` and the upstream default `installPlanApproval: Automatic`.
Make automatic upgrades visible before consent. A moving channel cannot prove
which executable bytes ran. Record the resolved CSV, bundle and operand image
digests during qualification. Block release on missing evidence or a change
outside the approved set. Never infer OpenShift versions from the xKS bundle.
Do not install namespaces, RBAC, an OperatorGroup, CRDs, an operator Deployment
or a CertManager CR from this template. Deleting a Subscription alone does
not prove removal of the installed operator.

### Native Kubernetes details

Copy the minimum provider sources, license and provenance from the pinned
dependency. The [bundle import script](https://github.com/red-hat-data-services/odh-gitops/blob/c1972976822cfd5348415131048cb9deb270676d/charts/dependencies/cert-manager-operator/scripts/update-bundle.sh)
splits bundle content into CRDs and templates. Keep updates deliberate and
reviewable. Normal builds must work offline without fetching a chart or
running that script.

- Distinguish chart 1.1.0, operator bundle v1.18.1 and operand 1.18.4.
  Inventory the operator image and all related image references in its
  [Deployment](https://github.com/red-hat-data-services/odh-gitops/blob/c1972976822cfd5348415131048cb9deb270676d/charts/dependencies/cert-manager-operator/templates/deployment-cert-manager-operator-controller-manager.yaml).
  Deduplicate identical digests and distinguish images used by optional features.
- Prepare and retain `cert-manager-operator` and `cert-manager` namespaces.
  Exclude the upstream Namespace template. The administrator prepares
  both outside Helm so a retry never claims a retained namespace.
  Bind pull Secret references to the operator and controller, webhook and
  cainjector ServiceAccounts. Check the operator preserves those references.
- Inventory the six certificate and ACME CRDs plus the provider's CertManager
  and IstioCSR CRDs. Keep all eight in `components/cert-manager/` outside
  the chart. Helm processes `crds/` independently of template conditions.
  Apply only on native Kubernetes when provisioning is enabled, record the
  field manager and wait for Established before Helm. The provider
  defines its own `operator.openshift.io` APIs on Kubernetes. This does not
  require installing an OpenShift compatibility layer. Do not enable IstioCSR.
- Review upstream cluster RBAC for signing, RBAC mutation, Routes and cluster
  configuration. Remove unused platform grants and test startup, watches,
  issuance and renewal. Keep provider privileges separate from KServe.
  If the operator requires an OpenShift API on Kind, block this managed
  profile and reopen #55. Never fabricate an API or silently swap providers.

### Shared ownership and recovery

Reject conflicting or unknown owners in either mode, including an attempt to
reuse another installation's managed provider as external. A forbidden required
read is a discovery failure. An absent optional OpenShift API on Kind is valid.
For #45 and #46, specify the failing resource, required permission, owner,
deadline, remediation and safe retry point. Never adopt with `--take-ownership`.

For the first profiles require an administrator-provided
`cert-manager.io/ClusterIssuer` named `serving-issuer` by default. Allow an
explicit `componentTLS.issuerRef` pointing to another ClusterIssuer or an
Issuer in the KServe namespace. On a fresh cluster, pause after provider
readiness for the administrator to configure the issuer. Show the exact
reference and wait for Ready before installing KServe. Provider installation
alone does not supply a signing authority. Defer automated issuer creation
until a signing backend and its retention policy are qualified.
The issuer owner keeps signing credentials. KServe owns the Certificate,
cert-manager rotates its Secret and cainjector owns webhook CA fields.
Verify service DNS, issuance, injection, the TLS handshake and reload after
renewal. Prove trust overlap or document a controlled restart before release.
Defer trust-manager until an application consumes a CA bundle.

Removing serving must leave providers, customer data, namespaces and CRDs
intact. On OpenShift verify the serving releases are gone and read back
the retained Subscription, installed CSV and provider deployments. End the
serving cleanup there. Refer explicit OLM removal to the platform owner.
For separate native provider removal, first prove all consumers are detached.
The [xKS cleanup script](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/charts/rhai-on-xks-chart/scripts/remove-certmanager-operands.sh)
sets management state to Removed, waits up to 300 seconds for finalizers,
then stops the operator to prevent default CR recreation before Helm deletion.
Use this ordering only for an explicitly owned native provider. Stop on timeout
and report remaining finalizers. Never run this path for OLM or external providers.

## Package and verify the serving workload

Follow [ADR 0008](../adr/0008-monorepo-layout.md). Put independent charts,
strict values schemas and their defaults in `charts/<name>`. Keep lifecycle
inputs and source pins in `components/<name>`. Create directories only when
they have contents. Use stable release names, explicit namespaces and labels.
Give administrators two copyable walkthroughs with prerequisites, expected
output, failure recovery and safe cleanup.

1. **Preflight.** Target Helm 4.3.3, OpenShift 4.22.27 and Kind v0.33.0
   with Kubernetes v1.35.0. Pin the inspected node image
   `kindest/node:v1.35.0@sha256:4613778f3cfcd10e615029370f5786704559103cf27bef934597ba562b269661`.
   Confirm Linux amd64, AVX2, capacity, credentials and provider ownership.
   These are candidate inputs pending qualification.
2. **Prepare APIs.** Resolve the provider as above. Apply versioned serving
   CRDs via server-side apply with a recorded field manager. Wait for
   Established, preserve existing data and stop on conflicting ownership.
   Keep the model namespace separate from installer and provider namespaces.
3. **Resolve routing.** Use HTTPRoute on both targets with an existing
   Gateway by default. On Kind use cloud-provider-kind v0.12.0 for that lane.
   With `gateway.enabled: true`, install `inference-gateway` to create one
   Gateway with explicit listeners and allowed routes. The platform supplies
   the class, implementation and TLS Secrets. Pass the resolved namespace/name
   to KServe. On Kind also support `endpoint.mode: none` and loopback port
   forwarding without Gateway APIs. Reject contradictory references or modes.
4. **Install KServe.** Import generated inputs from
   [KServe f4d1724](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/charts).
   Record the generation command, base manifests, patches, licenses and refresh
   procedure. Set Standard InferenceService and `serviceClusterIPNone: false`.
   Exclude unused controllers, Knative, service-CA and Route dependencies.
   Verify the controller, certificate and webhook before applying consumers.
5. **Install serving-runtimes.** Reconcile all 26 inspected definitions,
   including Template-only variants, against the
   [runtime source](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/prefetched-manifests-rhoai/modelcontroller/runtimes).
   Preserve metadata and predictor placeholders. Cross-check image keys against
   the pinned build values, especially x86 versus ppc64le/s390x. Render only
   `csr-kserve-vllm-cpu-x86` for this profile. Keep the optional `maas-mock`
   to one inert ConfigMap outside the CPU installation and support claims.
6. **Exercise as a regular user.** Store the
   [shared fixture](https://github.com/red-hat-data-services/rhai-install/blob/4861af8a9d7e8e6d3c9ebabd63a6e98c5fa99833/docs/design/rhai-inference-poc/contracts/validation.yaml)
   in `tests/e2e/rhai-inference`. Pin OPT-125m revision
   `27dcfa74d334bc871f3234de431e71c6eeba5dd6`, vLLM CPU and all late pulls.
   Use the fixed completion request, 900-second readiness deadline and
   30-second request timeout. Have #59 capture model hashes and the exact
   whitespace-normalized answer before candidate freeze. Compare the prediction
   and actual running image digest before commit and again on a fresh instance
   after elevated access ends. Preflight regular-user get/list on pods in the
   model namespace. Match the predictor by InferenceService label and read
   its container status imageID, reporting missing access separately from a
   digest mismatch. Use the same fixture in #48. Exclude it and
   model weights from release artifacts.

Use namespaced write grants and admission controls to limit prediction
workloads. Prove permitted reconciliation succeeds and privileged workloads,
installer mutations, provider changes and cluster RBAC changes fail for
serving and user identities. Check restricted SCC compatibility on OpenShift
and native startup, watches, health and prediction on Kind.

## Prepare releases and SBOMs

The upstream [validation workflow](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/.github/workflows/helm.yaml)
builds dependencies, lints, checks snapshots and regenerates docs. Its
[publisher](https://github.com/red-hat-data-services/odh-gitops/blob/675978d222b4af0de39117804fd0b29a9f4dc48f/.github/workflows/publish-helm-charts.yaml)
packages and pushes to GitHub Packages. Reuse the checks that catch concrete
failures. Omit chart syncing, release-branch edits, registry login and pushes.

- `make charts-check` runs offline Helm lint, schema rejection cases, repeated
  renders, ownership and inventory checks. Compare external, managed and
  conflicting selections. Assert exactly one Subscription on OpenShift,
  including a render with `--include-crds`, no OLM on Kind and no provider
  resources in external mode. Check duplicate
  object identities, CRD staging and retention, webhook gates, routing and
  image pins in configuration as well as pod specs.
- `make charts-package` builds archives and lifecycle artifacts once and
  records versions, source revisions, SHA-256 checksums, image inventory,
  SBOM references and intended `quay.io/rhai-next-poc` destinations.
  Preserve the exact bytes for #58. Report output paths and missing evidence.
- Generate validated SPDX 2.3 JSON per chart and lifecycle artifact with
  source, file checksums and licensing. Bind each distinct selected image
  digest to verified supplier evidence or a Syft scan, including late pulls
  and OLM-resolved images. Reject empty, mismatched and missing evidence
  for release readiness. Keep restricted evidence private. Offline previews
  must identify gaps without claiming readiness. #59 supplies observed OLM
  identities and runtime evidence. #58 verifies complete coverage before signing.
- Reuse the same commands in PR checks and a manual prepare-only GitHub
  Actions workflow. Pin actions and tools, grant read-only contents access,
  upload permitted previews only and never request registry write credentials.
  Use native tools, versioned `go run` or inline `uv run --script` dependencies
  where necessary. Offline checks must work without Docker or a cluster.

## Acceptance and handoff

Before implementation, after the first working version and after material
corrections, run three independent adversarial reviews in clean contexts
using models different from the author. Give reviewers the brief and revision
without the author's reasoning. Record findings, corrections and remaining
evidence gaps.

- **Correctness.** Challenge platform separation, ownership, privilege,
  staged recovery, immutable inputs and SBOM completeness. Include missing
  issuers, conflicting providers, interrupted installation and failed renewal.
- **Simplicity.** Review chart templates and values, directory layout,
  metadata, scripts, tests, CI jobs, permissions and release tooling. Remove
  speculative abstractions, duplicate checks and wrappers. Justify anything
  retained after a material challenge.
- **Usability.** Walk both paths from a clean checkout. Confirm the target,
  owner, effect and next action are clear before changes. Check missing
  prerequisites, timeout and retry guidance, and that a preview is visibly
  distinct from publishing or live qualification.

The initial reviews retained the full runtime inventory and optional Gateway
because the [#55 packaging contract](https://github.com/red-hat-data-services/rhai-install/blob/4861af8a9d7e8e6d3c9ebabd63a6e98c5fa99833/docs/design/rhai-inference-poc/target/composition.yaml)
requires both. Keep non-CPU definitions as data and exercise the Gateway only
on explicit selection. Review also identified the unconditional native CRD
and namespace imports, missing issuer setup and user evidence permissions.
The installation and acceptance steps above address these risks.

Hand component contracts to #57, prepared artifacts to #58 and reference
inputs to #59. Freeze harnesses before candidate publication, then qualify
both targets before final signing. Record actual verification separately.
This planning change includes no implementation, test execution or publication.
