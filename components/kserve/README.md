# KServe APIs on Kind

For the [LLM pilot](llmisvc/README.md), stage only its two APIs.
The six standard InferenceService definitions below are separate.

## Standard InferenceService

Use Helm 4.3.3 and a clean checkout of
[KServe at f4d1724](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de)
under `.context`. Set `KSERVE` to that checkout. Render locally so the
upstream ClusterStorageContainer lookup cannot skip a definition.

```sh
set -eu
test "$(git -C "$KSERVE" rev-parse HEAD)" = f4d172447ecc578535743eab64bb582ff0fae6de
crds=.context/kserve-crds.yaml
helm template kserve-crd "$KSERVE/charts/kserve-crd" -n kserve > "$crds"
kubectl config current-context
kubectl get -f "$crds" --ignore-not-found
```

On a fresh cluster expect no objects. Stop on unknown ownership.
After an interruption check managed fields and compare
the live schemas with these inputs before resuming. Never force conflicts.

```sh
kubectl apply --server-side --field-manager=rhai-kserve -f "$crds"
kubectl wait --for=condition=Established --timeout=90s -f "$crds"
kubectl api-resources --api-group=serving.kserve.io
```

Expect six APIs. On timeout inspect the affected CRD conditions before retrying.
Keep all six on removal to preserve customer resources.

When refreshing the pin, review all six rendered schemas. Keep the rendered YAML in `.context`.
