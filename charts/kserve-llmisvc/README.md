# LLMInferenceService controller on Kind

**Use an isolated cluster.** The controller can read Secrets cluster-wide.
Install once in `kserve` because the conversion webhooks in the bundled CRDs
point there. Helm retains those CRDs on uninstall.

Create the namespace selected by `routeNamespace` (default `models`).
The controller can write Deployments and Secrets there. Choose a dedicated
namespace to keep those permissions away from the controller and signing CA.
Helm validates the namespace name and leaves the isolation decision to you.

Provide a ready cert-manager issuer for the webhook and a CA Secret for
workload certificates.
See [values.yaml](values.yaml) for the default names and all overrides.

## Configure a release

Save overrides in a file such as `kserve.yaml`. This example uses a programmed
HTTPS Gateway and an existing registry Secret in `kserve`.

```yaml
gatewayRef: kserve/inference-gateway
controller:
  imagePullSecrets:
    - name: registry
  resources:
    limits:
      memory: 512Mi
storageInitializer:
  cpuLimit: "2"
```

```sh
helm upgrade --install kserve charts/kserve-llmisvc -n kserve -f kserve.yaml --wait
```

- Set `controller.image` and `storageInitializer.image` separately to mirror
  the two images. The initializer runs in the model pod and needs registry
  access there. The model's serving image comes from its workload configuration.
- Set `routeNamespace` on both charts to the workload namespace. This scopes
  the reconciler Role even when the Gateway is disabled.
- Leave `gatewayRef` empty for direct access. For a plaintext Gateway use
  `gatewayScheme: http`. Changing the reference rolls the controller.
