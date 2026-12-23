# Private OpenShift CPU reference

Use a clean, disposable OpenShift 4.22 test cluster with amd64 workers. This administrator experiment installs unsigned charts, shared CRDs, RBAC and admission webhooks. It leaves workloads running. Use an isolated cluster where other users cannot submit workloads or reach sensitive data. The private listener provides TLS, without end-user authentication. Plan to retire the test cluster after use. There is no automatic rollback.

## Prepare and inspect

[Download the pinned inputs](README.md#get-the-inputs-once) first. Keep the same shell and work directory. Confirm that the Ingress Operator has accepted the externally managed `openshift-default` GatewayClass. Check for existing providers, serving APIs, releases and namespaces. Stop on conflicts. The cluster needs registry access and outbound access to Hugging Face. Review the OPT-125m license before downloading the weights.

Run each block from the repository root in Bash. Set `ctx` to the exact test context. Inspect the generated manifests and the RBAC in the packaging directory before proceeding.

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

## Install shared and private infrastructure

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

## Install Inference Serving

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
