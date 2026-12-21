---
kind: operator
name: kserve-controller
role: operand
module: kserve
component: kserve
---

# KServe controller

The controller reconciles `InferenceService` workloads, configures routing and reports status.
It also handles `InferenceGraph`, `TrainedModel` and serving runtimes.
The module operator writes `inferenceservice-config` and rolls the controller when that configuration changes.

The [KServe module operator](kserve-module-operator.md) deploys this [operand](kserve-controller.yaml)
for the [kserve component](../components/kserve/kserve.yaml).
See the [3.7 EA architecture snapshot](https://github.com/opendatahub-io/architecture-context/blob/04d189c7885287d15f476e4fcc0388e377f9b3d0/architecture/rhoai-3.7-ea.1/kserve.md).
