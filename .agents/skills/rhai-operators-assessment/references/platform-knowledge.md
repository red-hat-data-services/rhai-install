# Platform-specific knowledge

Concrete findings from the 2026-12-15/16 survey of all 16 registered
modules. A future assessment should not re-derive these; verify them at
the current baseline and update if changed.

## Finding the component boundary

Use the [inventory](../../../../docs/inventory/README.md) to find children,
operator implementations, upstream and database notes. Verify each claim
against the selected sources. Check [assessments](../../../../docs/research/operators.md)
for changes since the operator snapshot, particularly Feast and MLflow.

## Assessment examples

- [KServe](../../../../docs/research/operators/kserve.md) shows how a wrapper can own continuous work.
- [Feast](../../../../docs/research/operators/feast.md) shows why cleanup needs a fresh acknowledgement from the running child.
- [MLflow](../../../../docs/research/operators/mlflow.md) illustrates the difference between a proposed replacement and a verified one.
- [AI Gateway](../../../../docs/research/operators/aigateway.md) combines chart rendering and domain controllers in one module.

The December survey used these examples to test replacement proposals. Verify each claim at the selected ref.

- **Deployment-wrapper CRD**: `LLMBatchGateway` — spec mirrors Helm
  values; controller has `--batch-gateway-chart-path` args; admins
  create instances once; nothing else reads the CRD. Replace with
  Helm + Argo CD; delete the CRD.

- **CRD that earns its place**: `InferenceService` — "serve this model"
  hides predictor pods, routing, storage; data scientists create via
  dashboard (frequent, immediate); odh-model-controller and KEDA read
  it; status includes model-level readiness. The controller does
  runtime selection (vLLM/OVMS/MLServer) and complex derivation.

- **Hypothesis for a thin wrapper**: MLflow's operator — renders from
  an embedded chart (which already exists standalone), runs migrations
  (chart README documents the manual runbook), rotates credentials
  (generic reloader pattern), wires routes (chart values), syncs RBAC
  (Git), publishes status (explicit config). The proposed generic owner for rotation still needs verification.

- **Wrapper that earns its loop**: KServe's module wrapper — watches
  Nodes and DRA ResourceSlices for hardware-aware preset rendering,
  self-heals deleted presets (deliberately outside ownerRef chain),
  manages 7 component bundles with per-component image maps and
  cert-manager parameters. Genuinely bespoke continuous work.

- **Cross-controller teardown protocol**: Feast's DCH removal — module
  writes a fresh `cleanup-request` UUID token; dc-controller must
  acknowledge that exact token, release finalizers on all user
  applications, and stop; only then does the module foreground-delete
  the controller. User CRDs, namespaces, credentials, and data are
  always kept. An incompatible dc-controller never completes removal
  (fail-closed; no timeout force-deletes).

## Integration boundaries

Review the [platform handoff](../../../../docs/inventory/operators/opendatahub-operator.md)
for values projected by the platform operator. For each value, identify
its reader and a proposed owner after handoff. Check the handshake,
trust distribution and live status updates separately.
