# RHAI inventory

Start with a filename. Each YAML record owns one set of research facts.
The directory and filename give the identifier. Read only the records needed for the question.

| If you know | Start here | Follow up |
| --- | --- | --- |
| Module | [modules](modules/README.md) `<module>.yaml` | List `components/<module>/` for its children |
| Component | [components](components/README.md) `*/<component>.yaml` | Its parent directory names the module |
| Operator or controller | [operators](operators/README.md) `<name>.yaml` | Check `role` and `module`, then open `<name>.md` for evidence |
| External provider | [dependencies](dependencies/README.md) `<provider>.yaml` | Search module dependency keys for consumers |

## Targeted lookups

Run from the repository root. Match the field in each result before inferring a relationship.

```sh
# Find Feast, then read its parent module and operator.
ls docs/inventory/components/*/feast.yaml
cat docs/inventory/modules/data.yaml docs/inventory/operators/feast-module-operator.yaml

# Find the KServe module operator and its documented operands.
rg -l '^module: kserve$' docs/inventory/operators -g '*.yaml'

# Find an operator by repository or a legacy DSC field such as modelregistry.
rg -li 'modelregistry' docs/inventory/operators -g '*.yaml'

# Find prerequisites and API references without reading unrelated files.
rg -l '^  cert-manager:' docs/inventory/modules -g '*.yaml'
rg -lF 'mlflows.mlflow.opendatahub.io' docs/inventory -g '*.yaml'
```

For API ownership check `provides` and `managementAPIs`. For use check `consumes`.
Webhook matches and install prerequisites answer separate questions.
Check module notes for coverage gaps. For historical platform inputs, continuous duties and
install steps, read the matching operator and its adjacent Markdown file. For example,
[Feast](components/data/feast.yaml) belongs to [data](modules/data.yaml). For the teardown protocol, see the
[installation evidence](operators/feast-module-operator.md) for its [module operator](operators/feast-module-operator.yaml).

## Evidence and updates

These snapshots support installer research. Release qualification is separate.

- Modules, components and dependency refs use RHOAI `rhoai-3.7-ea.1` development snapshots and GitOps charts (main, integrated pin and XKS 3.6.0).
  We checked MLflow reads in Feast and AI Pipelines, KubeRay lineage and platform ownership of Kueue against
  [architecture-context at 04d189c](https://github.com/opendatahub-io/architecture-context/tree/04d189c7885287d15f476e4fcc0388e377f9b3d0/architecture/rhoai-3.7-ea.1).
- Module operator sources and shipped charts use the [platform snapshot](operators/opendatahub-operator.yaml) and RHOAI 3.6 pins.
  Later operator assessments supplied the database and upstream notes.

The [pre-migration revision](https://github.com/red-hat-data-services/rhai-install/tree/9848a64fe486eefecc04029f46ceb749b1d559e3/docs)
records the original source wording. The YAML records here own maintained facts. Dated [operator notes](operators/README.md)
retain historical evidence, including findings superseded by later reviews.

Use lowercase names with hyphens as needed. Edit the owning record and check the adjacent
`schema.json`. Keep source differences explicit. Run `uv run .github/scripts/validate-repo-data.py`
from the repository root to check schemas and references.
