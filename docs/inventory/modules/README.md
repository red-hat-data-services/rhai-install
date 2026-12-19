# Modules

A module groups functionality deployed or integrated together. Start with
[one record](kserve.yaml) and follow only the relevant references.

- `dependencies` maps [provider IDs](../dependencies/README.md) to effective prerequisites, including transitive ones.
  Preserve `required`, `conditional` or `optional` and every applicable `when`. The map does not encode paths or assign requirements to individual children.
- `consumes` lists directly used external Kubernetes APIs, including sibling APIs read by operands.
  `managementAPIs` lists the module's own APIs. Union these with child `provides` for the full capability set.
- `webhooks` records admission or conversion type, intercepted resources, delivered targets and a brief description.
  Project each rule separately. Preserve subresources and wildcards. Use null for unknown details. Merge identical routes and sort by type, intercepts and targets.
  The compact records omit versions, operations and raw match criteria.
- `images` lists consumed `RELATED_IMAGE_*` names. Platform injection is recorded [separately](../operators/README.md).

An API union includes conditional capabilities. Check each child's `when` before assuming availability.
`note` records source gaps, differences between paths and limits on what a missing entry means.
`coverage.images` tracks consumer discovery only. Resolved values and per-variable conditions stay in research evidence.

Keep dependency keys, APIs and images sorted. API names use versionless `resource.group` with the plural resource name.
Check chart conditions, handler registration, active manifests and controller code before updating.

`coverage` tracks child discovery, API supply (including children), webhooks and images independently.
`complete` means all applicable paths were checked, `partial` means some remain unchecked and
`unknown` means insufficient evidence. Only complete coverage supports an absence claim for that field.
A module can have no children, as in [Kueue](kueue.yaml).

[Schema](schema.json) · [Inventory](../README.md)
