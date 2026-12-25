---
kind: operator
name: localmodel-controller
role: operand
module: kserve
component: local-model-cache
---

# Local model controller

The controller reconciles `LocalModelCache` and `LocalModelNamespaceCache`
and manages persistent volumes and claims per node group.
Node agents run download Jobs. The module operator handles the cache namespace and migration.

The [KServe module operator](kserve-module-operator.md) deploys this [operand](localmodel-controller.yaml)
for the [local-model-cache component](../components/kserve/local-model-cache.yaml).
See the [3.7 EA architecture snapshot](https://github.com/opendatahub-io/architecture-context/blob/04d189c7885287d15f476e4fcc0388e377f9b3d0/architecture/rhoai-3.7-ea.1/kserve.md).
