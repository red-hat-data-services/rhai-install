# Operators

Search for `^module: kserve$` in this directory to find the KServe records.
Each module has one integration record and can have several documented operands.

| `role` | Responsibility | Example |
| --- | --- | --- |
| `platform` | Installs module operators and runs shared services | [Open Data Hub](opendatahub-operator.yaml) |
| `module` | Reconciles a module CR and deploys its operands | [KServe module operator](kserve-module-operator.yaml) |
| `in-tree` | Runs a component controller inside the platform operator | [Kueue](kueue-component-controller.yaml) |
| `operand` | Reconciles workloads or integrates them with platform services | [ODH model controller](odh-model-controller.yaml) |

Use the same name for each YAML and Markdown pair. Module operator names end in
`-module-operator`. Names identify records and may differ from repository or binary names.
Markdown frontmatter carries `kind: operator`, the filename stem as `name`, and the YAML
`role` and `module`. Only the platform omits `module`. Operand documents also copy
`component` into frontmatter and link to the corresponding component YAML in the body.
Validation checks these fields and links.

Operand records currently cover selected KServe controllers. Follow `component` to
`../components/<module>/<component>.yaml` for APIs and enablement. Other modules
describe operands in their installation notes. For external prerequisites use
[dependencies](../dependencies/README.md).

## Module and in-tree records

- `purpose`, `handler`, `dscField` and the module or component CR describe the platform integration.
  [Kueue](kueue-component-controller.yaml) projects configuration to an external operator.
- `instances` names example tenant or instance CRs. `platformInputs` describes how the operator or its operands use
  `APPLICATIONS_NAMESPACE`, `MONITORING_NAMESPACE`, `ODH_MODULE_OPERATOR_PLATFORM_TYPE`, the gateway domain,
  trusted CA, Auth and sibling resources. An unused environment variable can still have an equivalent spec input.
- `duties.continuous` covers work outside installation, upgrade and migration windows, including drift repair
  and trust rotation. `duties.finite` covers bounded work such as installation, migration and removal.
- `operatorRepo` and `analyzedRef` identify the development source. Check the platform handler and
  `manifests-config.yaml` for `packaging` and `shippedManifests` (repository, branch@commit, source path).
- `operandImageGroups` groups handler inputs, including version metadata.
  `notInjected` records exceptions such as parameters, chart defaults and user-supplied images.
- `historicalVerdict` records the December 11 migration hypothesis. No verdict is an approved change.

For a source trace, open the Markdown file beside the operator record.
For example, [KServe](kserve-module-operator.md) includes the installation flow, code locations,
input handling and runtime duties. Check the date and any corrections at the top.

[Platform](opendatahub-operator.yaml) holds shared handlers and libraries. [Retired](retired.yaml)
tracks legacy fields and replacements. See [platform integration](opendatahub-operator.md)
for handoff analysis and [Kueue](kueue-component-controller.md) for the in-tree integration.

Verify the shipped variant against the platform's `internal/controller/modules/builtin/handlers.go`,
`api/datasciencecluster/v2/datasciencecluster_types.go` and `pkg/cluster/gvk/gvk.go`.
The repository map also cites `api/datasciencecluster/v2/types.go` for component stanzas.
The December 11 draft used `APP_NS` and `MON_NS` as abbreviations for the two namespace variables.
The review used `→spec` for a projected value. The YAML spells out the projection path,
including `→spec.gateway.domain`, `→spec.gatewayDomain/ingresses`, `→spec.oidc` and `→spec.platform`.
The platform vendors manifests from each module repository’s `config` tree.
The original review tracked only shipped RHOAI pins while Boring Builds was consolidating the ODH/RHOAI build split.
When the single-source build lands, follow the release record. A `kustomize-bundle` renders
the module's config overlays, a `helm-chart` renders the chart, and an `in-tree` handler runs
inside the platform operator. Image group keys are single tokens.
Check `notInjected` separately when binding release-record digests. Chart values, config,
spec inputs and fixed `params.env` values can bypass platform injection.

[Schema](schema.json) · [Inventory](../README.md)
