---
name: rhai-helm
description: Review RHAI Helm charts, dependency conditions, values and release boundaries. Use to reproduce shared-resource conflicts locally or compare install, upgrade and removal renders.
license: MIT
---

# RHAI Helm Review

Identify the chart, Helm version, release, namespace, values and dependency versions under review. Inspect `Chart.yaml`, defaults, schema, helpers and conditions. Check the pinned artifact identity separately from the chart version. Treat [the packaging experiment](../../../examples/helm-feature-releases/README.md) as a fixture and [ADR 0003](../../../docs/adr/0003-helm-orchestration-and-journal.md) as proposed behavior.

## Reproduce the fixture locally

From the repository root, with Helm 4, Python 3 and PyYAML available, run the [fixture check](scripts/check_ownership.py).

```bash
python3 .agents/skills/rhai-helm/scripts/check_ownership.py
```

It stages the checked-in chart dependencies in a temporary directory, lints and renders them locally, and compares object identities. It requires no registry, cluster, release installation or writes to the chart tree. The deliberate duplicate is a positive control. A successful run confirms both the collision and the single-owner alternatives. It cannot prove Helm revision history, OCI integrity or live reconciliation.

## Review another chart

1. Inspect dependency names, aliases, conditions and lock data. Use the supplied dependency artifacts. Report missing inputs before fetching or regenerating dependencies.
2. Use `helm lint` and `helm template` with explicit release, namespace and matching value inputs. Compare the default render, explicit overrides, `--is-upgrade` and disabling a consumer. Keep sensitive values out of reports.
3. Compare identities and field owners across renders. Count duplicate documents even in a single release. Test two releases in one namespace and in separate namespaces. Check cluster-scoped resources separately. For a shared provider, establish who owns it and how consumers omit it from their releases.
4. Report chart and values, affected resources, expected owner, actual render and smallest correction. A chart-local rollback cannot establish recovery across an installer handoff. Identify the journal and workload evidence needed for that claim.

Adapted for this repository from [greedychipmunk/agent-skills · helm](https://github.com/greedychipmunk/agent-skills/blob/8de9f2bdda9748778581b8f06dd4bc4aa783e5ba/helm/SKILL.md) ([MIT](LICENSE)). The workflow and examples have been modified for RHAI.
