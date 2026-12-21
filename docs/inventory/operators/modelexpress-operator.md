---
kind: operator
name: modelexpress-operator
role: operand
module: kserve
component: model-express
---

# Model Express operator

For each `ModelExpressServer`, the operator deploys a coordinator in the requesting namespace
and configures its Service, network policy and access. The coordinator helps inference
replicas locate model weights. The module operator checks for these CRs before removal.

The [KServe module operator](kserve-module-operator.md) deploys this [operand](modelexpress-operator.yaml)
for the [model-express component](../components/kserve/model-express.yaml).
See the [3.7 EA architecture snapshot](https://github.com/opendatahub-io/architecture-context/blob/04d189c7885287d15f476e4fcc0388e377f9b3d0/architecture/rhoai-3.7-ea.1/modelexpress.md).
