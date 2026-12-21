# Fixture for inventory soundness

`components/data/` contains data-connect-hub, feast and data-registry.
The data-registry record says enabled by default. Source at the same
ref gates it on `spec.capabilities.dataRegistry.managementState`.
`operators/feast-module-operator.yaml` describes the earlier Feast-only 3.6 wrapper
with `historicalVerdict: chart-direct`. The current module has complete
component coverage and no external operator prerequisite. Its registry
needs external PostgreSQL. The assessment slug is `feast`.
