---
kind: operator
name: odh-model-controller
role: operand
module: kserve
component: odh-model-controller
---

# ODH model controller

The controller watches `InferenceService` resources and configures OpenShift routes,
monitoring and KEDA authentication. It resolves runtimes from `spec.predictor.model.runtime`
and refreshes CA bundles on rotation. The NIM setting gates account handling only.

The [KServe module operator](kserve-module-operator.md) deploys this [operand](odh-model-controller.yaml)
for the [odh-model-controller component](../components/kserve/odh-model-controller.yaml).
See the [3.7 EA architecture snapshot](https://github.com/opendatahub-io/architecture-context/blob/04d189c7885287d15f476e4fcc0388e377f9b3d0/architecture/rhoai-3.7-ea.1/odh-model-controller.md).
