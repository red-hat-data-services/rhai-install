# Istio inference Gateway

Install the Gateway API CRDs and wait for Istio to accept the GatewayClass.
The default listener serves HTTPS on port 443 through a ClusterIP Service.
The example has no client authentication. Keep the Service internal.

The release name is the Gateway name. Set `gatewayRef` on the KServe release
to `<namespace>/<release>` and use the same `routeNamespace` on both charts.

## Choose a certificate

By default cert-manager uses `ClusterIssuer/serving-issuer` and writes the
certificate to `<release>-tls`. To use an existing Secret in the Gateway
namespace, supply a certificate that covers the hostname clients use.

```sh
helm install inference-gateway charts/inference-gateway -n kserve \
  --set hostname=models.example.org --set tls.existingSecret=models-tls
```

For HTTP only, set `tls.enabled=false` and set `gatewayScheme=http` on KServe.
See [values.yaml](values.yaml) for listener ports, DNS names and renewal settings.
