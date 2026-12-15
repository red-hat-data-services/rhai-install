---
title: OLM configuration mapping for the KServe pilot
status: draft
date: 2026-12-14
role: proposed pilot migration contract
---

# OLM configuration mapping for the KServe pilot

For an OLM handoff, translate the effective source configuration into an explicit target selection before approving the plan. This pilot covers one CPU model-serving path and its shared dependencies. The handoff must preserve serving behavior while changing which manager owns it. [Issue #19](https://github.com/red-hat-data-services/rhai-install/issues/19) tracks the remaining KServe settings and other components. See [DSC and DSCI compatibility](../architecture/modular-operator-component-migration.md#9-dsc-and-dsci-compatibility).

## Scope and release identity

The [pilot cases](fixtures/kserve-olm-configuration.yaml) use the walkthrough's illustrative OpenShift AI 3.6.0 OLM source and `0.1.0-demo.2` CPU target. They pin the [3.6 source contract revision](https://github.com/red-hat-data-services/rhods-operator/tree/03c2e873cc7d8f1d6c485dd81d6ab47731864348) and the target policy in the fixture. The version labels and source code revision do not qualify an operator image or target product release. Before a live rehearsal, bind the mapping to the discovered source CSV and operator image digest, the source API and defaulting behavior, and the exact parent release, variant, and promotion digests for the target. Retain the pinned source artifacts for rollback. [Pilot release and workload](../pilot-proposal.md#shared-release-record-and-test-workload)

## How to resolve the mapping

1. Read the live DSC and DSCI specifications, source release identity, qualified operator configuration, current managers, and affected resources. Resolve defaults using the pinned source API, admission and conversion behavior, and component contract. Distinguish omitted values from explicit empty values. A sample manifest does not establish the effective default. Use observed state to check the result and identify drift.
2. Translate supported values to bundle intent, component configuration, or a dependency choice. Materialize the effective source value where the target would default differently. Keep intent and ownership for out-of-scope components with their existing manager. Block the handoff if an out-of-scope setting affects a migrated component and its behavior cannot be preserved.
3. Resolve the full target composition. An explicit target configuration may change mapped intent only when the change is supported and visible in the reviewed plan. Conflicting old inputs or target requests must be resolved explicitly. A required bundle, dependency, or new target default must not silently enable a previously disabled capability.
4. Record the mapping revision and source and target identities in the digest-bound plan. Show the field path, effective source value and origin, resulting selection or setting, and any owner change or blocker. Include source input and ownership preconditions and recheck them before the handoff or on resume, accounting for changes already recorded in the run journal. If new drift invalidates the plan, stop and require a fresh review. Keep credentials out of the plan and use references for protected values. [Saved-plan contract](../cli/cli-automation-and-recovery.md#saved-plans-and-ci-workflow)

## Field mapping

Target fields below describe normalized plan values. The released component contract controls which configuration points the installer can set.

| Source input | Target mapping and handoff condition |
| --- | --- |
| DSC `spec.components.kserve.managementState` | `Managed` selects `model-serving`. `Removed` preserves disabled intent, including against target defaults. Block if the resulting selection requires model serving. The pinned source handler treats an empty state as `Removed` after source defaulting and enables only `Managed`. Any other effective state or unexpected live manager requires review before planning adoption. [Source handler](https://github.com/red-hat-data-services/rhods-operator/blob/03c2e873cc7d8f1d6c485dd81d6ab47731864348/internal/controller/modules/kserve/handler.go#L142-L155) |
| DSC `spec.components.kserve.rawDeploymentServiceConfig` | For selected model serving, preserve the effective `Headless` or `Headed` service mode as qualified KServe configuration. The pinned source defines `Headless` as the default. Block if the target cannot reproduce the resolved mode. [KServe source types](https://github.com/red-hat-data-services/rhods-operator/blob/03c2e873cc7d8f1d6c485dd81d6ab47731864348/api/components/v1alpha1/kserve_types.go) |
| Other KServe configuration and dependent consumers | The fixture uses CPU serving with NIM and ModelExpress disabled. Check `nim`, `modelExpress`, `modelCache`, `oauthProxy`, LLM serving settings, live model workloads, and the AI Hub or registry integration before approving this mapping. If an effective setting needs a path outside this pilot, require a qualified equivalent or leave the group with the source manager. KServe alone does not select `optimized-inference`. Preserve existing custom resources, endpoint identities, and compatible registry discovery across the handoff. [KServe settings and defaults](https://github.com/red-hat-data-services/rhods-operator/blob/03c2e873cc7d8f1d6c485dd81d6ab47731864348/api/components/v1alpha1/kserve_types.go) · [Registry state projection](https://github.com/red-hat-data-services/rhods-operator/blob/03c2e873cc7d8f1d6c485dd81d6ab47731864348/internal/controller/modules/kserve/handler.go#L167-L181) |
| DSCI `spec.applicationsNamespace` | Preserve the effective namespace and existing workload references. Block if the target requires relocation outside the qualified transition. [Source DSCI sample](https://github.com/red-hat-data-services/rhods-operator/blob/03c2e873cc7d8f1d6c485dd81d6ab47731864348/config/rhoai/samples/dscinitialization_v2_dscinitialization.yaml#L12-L15) |
| DSCI `spec.trustedCABundle.managementState` and `customCABundle` | Preserve the trust distribution mode and effective bundle. For `Managed`, keep the existing producer while it remains qualified, including future CA updates. Transfer it only with a separate qualified owner and consumer handoff. For `Unmanaged`, do not start managing or removing retained ConfigMaps. Verify any externally maintained bundle required by the workload. For `Removed`, leave distribution disabled and block if a required trust path has no qualified provider. An empty custom bundle means no custom CA contribution. [Source trust fields](https://github.com/red-hat-data-services/rhods-operator/blob/03c2e873cc7d8f1d6c485dd81d6ab47731864348/api/dscinitialization/v2/dscinitialization_types.go#L34-L43) · [Documented CA management](https://docs.redhat.com/en/documentation/red_hat_openshift_ai_self-managed/3.5/html/installing_and_uninstalling_openshift_ai_self-managed_in_a_disconnected_environment/working-with-certificates_certs) |
| Observed gateway, certificate, and other shared providers | Reuse the qualified provider and its existing owner. Treat provider availability and adoption permission as separate facts. Block an incompatible, unknown, or conflicting owner when a required dependency cannot be satisfied safely. Show any required provider change explicitly before approval. [Dependency policy](../architecture/feature-bundles-and-product-composition.md#54-dependency) |

## Provider qualification

For each required dependency, compare the observed `provider`, `mode`, `owner`, `version`, and `digest` with a **single** entry in `target.providerAllowlists`. All five values must match exactly. The fixture uses synthetic provider versions and artifact digests. The digest identifies the provider artifact, independently of the CA content it distributes.

- When model serving is enabled, check `gateway`. Reuse the matching platform provider under its current owner. When serving is disabled, omit the KServe configuration and gateway choice. Preserve the shared namespace and trust settings in both cases.
- Select `trust.Managed` or `trust.Unmanaged` using the effective DSCI management state. For `Managed`, also require the observed custom CA to match the effective DSCI value, including an explicit empty string. For `Unmanaged`, retain the external producer and its observed CA without taking ownership.
- Missing evidence, an empty allowlist, or no matching entry blocks preflight with `no-qualified-dependency-provider`. Report the missing or unlisted field. Report the dependency path itself if the allowlist is empty or the values are individually allowed but come from different entries. For example, `block-mixed-gateway-artifacts` pairs version `1.2.0` with the digest allowed only for `1.2.1`.
- Record the matched provider identity, owner, mode, version, and digest in the reviewed choice. Recheck that evidence before changing ownership. A match permits reuse only.

## How to check the fixtures

Start each case from fresh copies of `baseline` and `target`. Recursively merge `input` into the first and `targetOverride` into the second. Replace lists and scalars. Then delete the input paths in `omit` before resolving source defaults. Under `dsc` and `dsci`, the entire `spec.*` suffix is one literal key. Under `observed`, follow nested keys. For `approvedCase`, first plan and approve the referenced ready case, then recheck that plan against the current case's inputs.

Compare the pilot mapping result with `expected` by **exact structural equality** after expanding YAML aliases. Map order is irrelevant. List order and scalar types are significant. Missing, extra, empty, and null values are distinct. The comparison covers the following output fields, separate from run IDs, timestamps, and other plan metadata.

| Result | Required fields and assertions |
| --- | --- |
| `ready` | `result`, `featureBundles`, `excludedFeatureBundles`, `componentConfig`, `applicationsNamespace`, `dependencyChoices`, and `mappingOrigins`. Compare every nested value, including unchanged settings. An empty configuration means no KServe settings. An absent gateway means no gateway action. |
| `blocked` | `result`, `fields`, `reason`, `ownershipChanges`, and `workloadChanges`. Compare the field paths and reason exactly. Count attempted ownership and workload changes in the test harness and require both counts to be zero. |

Each dependency choice contains the five matched fields and an `action`. The trust choice also includes `managementState` and the effective `customCABundle`. `mappingOrigins` records each mapped input as `explicit`, `source-default`, or `observed`. Record the live CA path for externally maintained trust. Omit the service-mode origin when serving is disabled. For example, `preserve-explicit-headed-serving` must keep the namespace, gateway, and trust choices even though only the service mode and its origin differ from the baseline case.

## Acceptance evidence

- Compare the effective source and planned target for all fixture cases. A successful case preserves bundle intent, component behavior, and shared ownership. A blocked case names the conflicting or unmapped source field and makes no workload or ownership changes.
- Rehearse one direct CPU KServe handoff with a supported OLM source and the verified target artifacts. Keep a regular-user inference probe running. Compare the existing endpoint, inference resources, and trust behavior before, during, and after handoff. Verify that an existing shared provider retains its owner and that the source controller can resume and reconcile before the rollback window closes.
- For a GitOps-managed source, show how equivalent requests produce the same translation. Keep the reviewed Git ownership handoff and rollback sequence, including protection from prune or source recreation. Repeat preflight after changing mapped source intent and verify that the original approved plan cannot proceed. [Migration evidence](../pilot-proposal.md#migration-evidence) · [GitOps ownership](../cli/cli-automation-and-recovery.md#gitops-ownership-and-operational-state)

These fixtures are inputs and expected results for a future planner test. They do not establish a supported release transition or replace the live pilot.
