# Components

Each `<module>/<component>.yaml` describes one functional controller or service family.
Find [Feast](data/feast.yaml) under `data` and [Model Registry](aihub/model-registry.yaml) under `aihub`.
A name is unique within its parent. Keep sidecars with the service they support.

Record a short `purpose`, the activation gate in `when` if conditional, and sorted
`provides` entries for APIs the component owns on an active deployment path.
Verify CRDs and installation code. Retained CRDs can outlive an enabled controller.
Use `coverage.provides` with the [module coverage meanings](../modules/README.md).
An empty list can represent a service with no Kubernetes API.

Use `note` for qualifications such as a feature gate that leaves its controller running.
Optional `database` and `upstream` summarize evidence from the operator assessments.
Omission leaves the question open. Check the parent module's coverage after changing a child.

[Schema](schema.json) · [Inventory](../README.md)
