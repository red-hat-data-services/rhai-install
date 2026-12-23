# Private OpenShift CPU reference

Use a clean, disposable OpenShift 4.22 test cluster with amd64 workers. This administrator experiment installs unsigned charts, shared CRDs, RBAC and admission webhooks. It leaves workloads running. Use an isolated cluster where other users cannot submit workloads or reach sensitive data. The private listener provides TLS, without end-user authentication. Plan to retire the test cluster after use. There is no automatic rollback.

## Prepare and inspect

[Download the pinned inputs](README.md#get-the-inputs-once) first. Keep the same shell and work directory. Confirm that the Ingress Operator has accepted the externally managed `openshift-default` GatewayClass. Check for existing providers, serving APIs, releases and namespaces. Stop on conflicts. The cluster needs registry access and outbound access to Hugging Face. Review the OPT-125m license before downloading the weights.

Run the preparation block from the repository root in Bash. Then choose the guided, command-line or manual installation path. Set `ctx` to the exact test context. Inspect the generated manifests and the RBAC in the packaging directory before proceeding.

```bash
set -eu
ctx='REPLACE_WITH_TEST_CONTEXT'
pkg=cmd/rhai/packaging
out="$work/reference"
python3 -B "$pkg/reference.py" "$work" "$out"
cluster() { oc --context "$ctx" "$@"; }
cluster whoami --show-server
cluster get gatewayclass openshift-default -o yaml
cluster get namespaces
helm list --kube-context "$ctx" -A
cluster get crds | grep -E 'cert-manager.io|serving.kserve.io' || true
```

## Install in the TUI

Place the generated directory beside the executable under the name `reference`, or set `RHAI_REFERENCE_DIR` to its absolute path. For this checkout, run the following after preparing the inputs above.

```bash
RHAI_REFERENCE_DIR="$out" cmd/rhai/bin/rhai --context "$ctx"
```

Choose **Review and install** on the readiness screen. Use **Change feature bundles** to edit the selection first if needed. Check the target and use **d** to inspect the inventory. **Back** on the confirmation screen discards the approval digest. **Confirm and install** starts the same live executor as the command line. Keep the terminal open through model readiness. On success, skip to [testing the endpoint](#test-the-private-endpoint). If the installation stops, inspect the failed stage before attempting recovery.

## Install with the CLI

Use Kubernetes 1.35 with verified API server TLS. Keep the same context, package directory and CLI build between review and execution. The CLI verifies the [pinned input digests](../internal/reference/pins.txt), renders five Helm releases and checks the target for conflicting resources. This experiment requires a fresh target and a single accepted GatewayClass. The CLI does not adopt a manual deployment.

```bash
cmd/rhai/bin/rhai install --context "$ctx" --reference "$out" --enable inference-serving --dry-run --verbose
```

Review the cluster ID, user, resource list, shared changes and model license. The command above uses GET requests only. A successful review exits 0 and prints an approval digest. JSON includes `reference.approvalDigest`. A regular product preview, saved review or `--yes` cannot authorize this operation. A dry run does not prove write permissions, admission or available capacity.

To install, use the printed command after review, or replace the placeholder below with the complete digest including `sha256:`.

```bash
cmd/rhai/bin/rhai install --context "$ctx" --reference "$out" --enable inference-serving --approve-reference 'REPLACE_WITH_REVIEWED_DIGEST'
cmd/rhai/bin/rhai status --context "$ctx"
```

The CLI repeats discovery, checks the digest and creates resources in stages. It waits for the shared provider, issuer, private Gateway, serving APIs, controller, webhook trust and model readiness. It creates an internal DNS alias and records completion in `rhai-inference/rhai-installation-reference`. A receipt is observation evidence only. On success, skip to [testing the endpoint](#test-the-private-endpoint). The CLI does not send a prediction.

If execution fails, inspect the reported stage, `helm list --kube-context "$ctx" -A --all` and namespace events. Keep partial resources for diagnosis. Automatic cleanup and resume are unavailable. A second install on an occupied target is blocked. Use a new disposable cluster for another attempt.

### Test the executor locally

Use the generated inputs with the test suite to exercise the approval boundary against a local TLS API and rehearse all stages using Helm client rendering and simulated API responses. These tests do not write to a real cluster.

```bash
RHAI_TEST_REFERENCE="$out" make test
```

## Manual alternative

Use the following blocks only if you skipped CLI execution. They reproduce the individual steps without writing a CLI receipt.

### Install shared and private infrastructure

The quota prevents a LoadBalancer Service if the Gateway implementation ignores the ClusterIP annotation. The issuer creates a private CA for the experiment. Keep the CA private key in the cluster.

```bash
install_stage() {
  local stage="$1"
  local args=("$stage" "$out/$stage-0.1.0-poc.tgz" --kube-context "$ctx"
              -n rhai-inference --timeout 3m --wait=legacy --hide-notes)
  helm install "${args[@]}" --dry-run=server --hide-secret >/dev/null
  helm install "${args[@]}"
}
create_checked() {
  cluster create --dry-run=server -f "$1" -o name
  cluster create -f "$1" -o name
}
helm install cert-manager "$work/cert-manager-v1.21.4.tgz" --kube-context "$ctx" \
  -n cert-manager --create-namespace -f "$out/cert-values.json" --timeout 4m --wait=legacy
cluster create namespace rhai-inference
cluster -n rhai-inference create quota private-reference --hard=services.loadbalancers=0
cluster create namespace rhai-models
install_stage serving-issuer
cluster -n rhai-inference wait --for=condition=Ready certificate/inference-gateway --timeout=3m
install_stage inference-gateway
cluster -n rhai-inference wait --for=condition=Programmed gateway/inference-gateway --timeout=3m
cluster -n rhai-inference get svc inference-gateway-openshift-default
```

Confirm the Service is ClusterIP. Stop if the listener is public or the Gateway is unhealthy.

### Install Inference Serving

The OpenShift controller watches API server TLS profiles and Routes. It also attempts cleanup of a model-specific image volume binding, even when the binding is absent. The namespaced cleanup role covers only that name. The pod mutation webhook is limited to the test namespace. Serving API webhooks apply cluster-wide.

```bash
create_checked "$out/serving-crds.yaml"
cluster wait --for=condition=Established -f "$out/serving-crds.yaml" --timeout=2m
create_checked "$pkg/openshift-tls.yaml"
create_checked "$pkg/model-cleanup.yaml"
install_stage kserve
cluster -n rhai-inference wait --for=condition=Ready certificate/serving-cert --timeout=3m
cluster -n rhai-inference rollout status deployment/kserve-controller-manager --timeout=3m
create_checked "$out/serving-webhooks.yaml"
cluster get -f "$out/serving-webhooks.yaml" -o json | jq -e 'all(.items[].webhooks[]; (.clientConfig.caBundle | length) > 0)'
cluster create --dry-run=server -f "$out/serving-runtimes.yaml" -o name
install_stage serving-runtimes
create_checked "$pkg/opt-125m.yaml"
cluster -n rhai-models wait --for=condition=Ready isvc/opt-125m --timeout=900s
cluster -n rhai-models get httproutes,pods
cluster -n rhai-models create service externalname opt-125m-rhai-models \
  --external-name=inference-gateway-openshift-default.rhai-inference.svc.cluster.local
cmd/rhai/bin/rhai status --context "$ctx"
```

If CA injection is still pending, repeat the CA check before testing admission. Do not rerun completed create or install steps. For a failed model, inspect the InferenceService conditions, pod events and the storage-initializer and kserve-container logs.

The ExternalName Service gives the model a cluster-local DNS alias. In-cluster clients can use `https://opt-125m-rhai-models.rhai-models.svc.cluster.local/v1/completions` with the public CA below.

## Test the private endpoint

Keep the shell above open. Save the public CA from the webhook that shares the Gateway issuer. Start a loopback-only port forward.

```bash
cluster get validatingwebhookconfiguration inferenceservice.serving.kserve.io \
  -o jsonpath='{.webhooks[0].clientConfig.caBundle}' | base64 --decode > "$work/ca.crt"
cluster -n rhai-inference port-forward svc/inference-gateway-openshift-default 18443:443 --address 127.0.0.1 &
forward_pid=$!
```

Wait for the forwarding message. The connection override preserves the TLS hostname and skips the need for public DNS. Check the returned text twice and stop the forward.

```bash
host=opt-125m-rhai-models.rhai-models.svc.cluster.local
for run in 1 2; do
  curl --noproxy '*' -fsS --max-time 30 --cacert "$work/ca.crt" \
    --connect-to "$host:443:127.0.0.1:18443" "https://$host/v1/completions" \
    -H 'Content-Type: application/json' \
    -d '{"prompt":"Hello, my name is","max_tokens":10,"temperature":0,"seed":0}' \
    > "$work/result-$run.json"
  jq -er '.choices[0].text | select(length > 0)' "$work/result-$run.json" > "$work/text-$run"
done
kill "$forward_pid"
diff "$work/text-1" "$work/text-2"
cat "$work/text-1"
```

Matching completions are a smoke check. Release qualification also needs an independently frozen expected answer, verified artifacts, a regular-user run, a second new workload after CLI exit and recovery testing.
