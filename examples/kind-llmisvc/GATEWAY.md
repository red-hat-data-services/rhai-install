# Route OPT-125m through Gateway API on Kind

Start with the [administrator setup](README.md#install-as-administrator).
Stop before creating the service. If the loopback example is running,
stop its port forward and [delete just the service](README.md#clean-up).
Use the same isolated Kind cluster. Istio terminates HTTPS at the Gateway.
Traffic from the Gateway to the model uses HTTP. Inference has no client
authentication. Other clients in the cluster can reach the Gateway.

The [xKS chart](https://github.com/red-hat-data-services/RHOAI-Build-Config/blob/250dc8a62d0b3bf2b842550530205d74c9e0cbeb/helm/rhai-on-xks-chart/values.yaml)
separates KServe inference from the platform OIDC gateway. We use its
namespace selector and the [KServe xKS overlay](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/config/overlays/odh-xks)
Gateway reference. The controller creates an HTTPRoute from the
[route preset](route.yaml). Only the path rule for a single Service is
needed. The request skips the scheduler and InferencePool.

## Choose a Gateway

Reuse a programmed Gateway when available. It must accept HTTPRoutes from
`models`, support prefix rewrites and have an HTTPS listener on port 443
for this walkthrough. For a fresh cluster, follow the [platform setup](#install-the-kind-platform)
first, then install the optional Gateway as administrator.

```sh
set -eu
test "$(kubectl config current-context)" = kind-rhai-gh56
helm install inference-gateway charts/inference-gateway -n kserve
kubectl -n kserve wait --for=condition=Ready certificate/inference-gateway --timeout=120s
```

The [Gateway values](../../charts/inference-gateway/values.yaml) follow the
[xKS TLS settings](https://github.com/red-hat-data-services/odh-gitops/blob/c1972976822cfd5348415131048cb9deb270676d/charts/rhai-on-xks-chart/values.yaml#L64-L76).
The Kind defaults use `ClusterIssuer/serving-issuer` and the internal Istio
Service DNS name. Supply overrides with `helm install -f` or `helm upgrade -f`.

| Setting | Effect |
| --- | --- |
| `tls.issuerRef.name`, `tls.issuerRef.kind` | Select a ready ClusterIssuer or an Issuer in the Gateway namespace. |
| `tls.existingSecret` | Reference a TLS Secret in the Gateway namespace and skip certificate creation. |
| `hostname` | Restrict the listener to this hostname and include it on the issued certificate. |
| `clusterDomain`, `tls.additionalSANs` | Set the internal DNS suffix and extra certificate names. |
| `tls.duration`, `tls.renewBefore` | Override the issuer's default certificate lifetime and renewal window. |
| `gatewayClassName`, `serviceType`, `routeNamespace` | Select the Gateway class, Istio Service type and permitted HTTPRoute namespace. Set the same `routeNamespace` on KServe to scope its workload permissions. |
| `ports.https`, `ports.http` | Set the active listener port. Only one protocol is served. |
| `tls.enabled=false` | Use HTTP only. Set `gatewayScheme=http` on the KServe release and forward the HTTP port. |

For a shared Gateway with both protocols, `gatewayScheme` selects which
URL KServe prefers. The default is `https`.

For reuse, skip that install and set the namespace, Gateway and backing
Service names below to the existing values. The controller discovers the
APIs at startup. Changing `gatewayRef` rolls the controller and enables
HTTPRoute writes only in `models`. No Gateway write permission is needed.

```sh
set -eu
test "$(kubectl config current-context)" = kind-rhai-gh56
d=examples/kind-llmisvc
ns=kserve
gateway=inference-gateway
proxy=inference-gateway-istio
kubectl -n "$ns" wait --for=condition=Programmed --timeout=150s \
  "gateway.gateway.networking.k8s.io/$gateway"
test "$(kubectl -n "$ns" get service "$proxy" -o jsonpath='{.spec.type}')" = ClusterIP
helm upgrade kserve charts/kserve-llmisvc -n kserve --reset-then-reuse-values \
  --set "gatewayRef=$ns/$gateway" --wait --timeout 3m
```

Check admission after the rollout. If the webhook times out during leader
election, wait for the new controller to start its workers and repeat the
dry run. If it still fails, inspect the controller logs and webhook endpoints.

```sh
kubectl create --dry-run=server -f "$d/route.yaml"
kubectl create -f "$d/route.yaml"
kubectl wait --for=condition=Ready -f "$d/route.yaml" --timeout=120s
```

## Create the routed service

The patch adds `spec.router.route` locally. The model user creates the
service with the same permissions as the loopback example.

```sh
model_user() {
  kubectl --context kind-rhai-gh56 --as=system:serviceaccount:models:model-user -n models "$@"
}
kubectl patch --local --type=merge -f "$d/service.yaml" --patch-file "$d/router-patch.yaml" -o yaml |
  model_user create -f -
model_user wait --for=condition=Ready -f "$d/service.yaml" --timeout=900s
model_user get -f "$d/service.yaml"
```

As administrator, check the route and forward the Gateway port locally.
Expect `Accepted=True` and `ResolvedRefs=True` for the selected parent.
If readiness times out, inspect these conditions, the listener's namespace
selector and the backend Service before retrying.

```sh
kubectl -n models describe httproute opt-125m-kserve-route
kubectl -n "$ns" port-forward --address 127.0.0.1 "service/$proxy" 18443:443
```

In a second terminal use the public CA certificate for the disposable
Kind issuer. For an existing Gateway use its trusted CA and hostname.
The connection goes to loopback while curl verifies the Gateway DNS name.

```sh
set -eu
mkdir -p dist
kubectl -n cert-manager get secret serving-ca -o jsonpath='{.data.tls\.crt}' |
  base64 -d > dist/serving-ca.pem
host=inference-gateway-istio.kserve.svc.cluster.local
curl --fail-with-body --max-time 30 --json @examples/kind-llmisvc/request.json \
  --cacert dist/serving-ca.pem --noproxy "$host" --connect-to "$host:443:127.0.0.1:18443" \
  "https://$host/models/opt-125m/v1/completions"
```

The [packaged smoke test](README.md#smoke-test-the-packaged-charts)
requires a successful HTTPS response with nonempty completion text.
The wording can vary.

## Return to loopback

Stop the forward with Ctrl-C. Delete the routed service before removing
the preset or disabling route writes. The controller owns its HTTPRoute.

```sh
model_user delete -f "$d/service.yaml" --timeout=90s
kubectl -n models wait --for=delete httproute/opt-125m-kserve-route --timeout=90s
kubectl delete -f "$d/route.yaml" --timeout=90s
helm upgrade kserve charts/kserve-llmisvc -n kserve --reset-then-reuse-values \
  --set-string gatewayRef= --wait --timeout 3m
```

Only for the optional Gateway you installed here, run
`helm uninstall inference-gateway -n kserve`. Leave shared Gateways, Istio
and CRDs intact. Resume the [loopback example](README.md#run-as-the-model-user).

## Install the Kind platform

Skip this section if the cluster already provides Gateway API and Istio.
Use the local packages only on a fresh disposable platform. Check for
existing CRDs and releases first. Do not adopt or replace existing owners.

The [xKS dependency chart](https://github.com/red-hat-data-services/odh-gitops/tree/c1972976822cfd5348415131048cb9deb270676d/charts/dependencies/gateway-api)
ships the standard Gateway APIs separately. For Kind we use Gateway API
v1.4.1 from
[KServe's xKS setup](https://github.com/red-hat-data-services/kserve/blob/f4d172447ecc578535743eab64bb582ff0fae6de/test/scripts/kind/setup-odh-xks.sh).
The local `gateway-api-crds` chart uses Helm's `crds/` directory, so uninstall
retains all six definitions. Helm skips existing CRDs on install. Have
their owner handle upgrades.

The local `sail-operator` chart follows the [xKS cloud manager](https://github.com/red-hat-data-services/rhods-operator/blob/7dccfa10f672c53db4923f161b02642104bd1ec2/internal/controller/cloudmanager/common/charts.go#L121-L143).
It is a copy of the [pinned Sail chart](https://github.com/red-hat-data-services/odh-gitops/tree/c1972976822cfd5348415131048cb9deb270676d/charts/dependencies/sail-operator)
including its Namespace template. Keep the release in `default` so the chart
can create `istio-system`. Kind supplies registry access. The chart
installs the Red Hat operator, its CRDs and `Istio/default`. Sail manages
the `default-base` and `default-istiod` releases. Do not upgrade those
releases directly. The shipped `v1.30-latest` resolved to
`v1.30.4` with bundle 3.4.2 on ARM64. Check that revision and both operand
digests when refreshing the operator.

The Gateway API chart includes the pinned standard CRDs.
Keep existing mesh installations under their original
owner. Never install Sail over a direct Istio release or its retained CRDs.

```sh
set -eu
test "$(kubectl config current-context)" = kind-rhai-gh56
g=charts/gateway-api-crds/crds
kubectl get -f "$g/standard-install.yaml" --ignore-not-found
kubectl get crd -o name
helm list -A
```

Use the release namespace provisioned by the [administrator setup](README.md#install-as-administrator).
On an empty platform install the APIs before the control plane.

```sh
helm install gateway-api charts/gateway-api-crds -n gateway-system --wait --timeout 2m
kubectl wait --for=condition=Established --timeout=90s -f "$g/standard-install.yaml"
helm install sail-operator charts/sail-operator -n default --set-json 'imagePullSecrets=[]' --wait --timeout 3m
kubectl wait --for=condition=Ready istio.sailoperator.io/default --timeout=180s
kubectl wait --for=condition=Accepted gatewayclass/istio --timeout=120s
```

Only for this new Sail installation, apply the [cloud manager workaround](https://github.com/red-hat-data-services/rhods-operator/blob/7dccfa10f672c53db4923f161b02642104bd1ec2/internal/controller/cloudmanager/common/hooks.go#L30-L55)
for repeated reconciliation on vanilla Kubernetes. This tells Sail to ignore
updates to these two webhooks. Admission remains enabled.

```sh
kubectl annotate --overwrite mutatingwebhookconfiguration/istio-sidecar-injector \
  validatingwebhookconfiguration/istio-validator-istio-system sailoperator.io/ignore=true
kubectl get istiorevisions.sailoperator.io
```

Continue with [Choose a Gateway](#choose-a-gateway).
