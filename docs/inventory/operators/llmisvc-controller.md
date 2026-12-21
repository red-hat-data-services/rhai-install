---
kind: operator
name: llmisvc-controller
role: operand
module: kserve
component: kserve
---

# LLMInferenceService controller

The controller reconciles `LLMInferenceService` and `LLMInferenceServiceConfig`.
It creates Deployments or LeaderWorkerSets and configures routing and scheduling.
The module operator supplies hardware-specific presets.

The [KServe module operator](kserve-module-operator.md) deploys this [operand](llmisvc-controller.yaml)
for the [kserve component](../components/kserve/kserve.yaml).
See the [3.7 EA architecture snapshot](https://github.com/opendatahub-io/architecture-context/blob/04d189c7885287d15f476e4fcc0388e377f9b3d0/architecture/rhoai-3.7-ea.1/kserve.md).
