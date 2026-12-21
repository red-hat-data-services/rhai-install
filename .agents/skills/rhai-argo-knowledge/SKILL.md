---
name: rhai-argo-knowledge
description: Design or explain OpenShift GitOps delivery for RHAI. Use for Argo CD Application boundaries, ApplicationSet generation, tracking, sync, pruning and staged handoffs.
license: MIT
---

# RHAI OpenShift GitOps Design

Identify the target product, installation, selected bundles, desired deployer and independently targetable deployments. Consult [ADR 0003](../../../docs/adr/0003-helm-orchestration-and-journal.md) and the [GitOps execution proposal](../../../docs/cli/cli-automation-and-recovery.md#gitops-execution). Check which parts are implemented before describing an example as runnable.

## Choose the reconciliation boundary

| Situation | Proposed representation | Trade-off |
| --- | --- | --- |
| A few individually configured deployments | One Application per independently managed deployment | Explicit and easy to inspect, with more declarations to maintain |
| Repeated deployments with common inputs | ApplicationSet generating a stable child Application per deployment | Less repetition, with additional generator and deletion behavior to test |
| Chart and values from different sources | Multiple sources in the same Application for one lifecycle | Sources share sync, health and prune behavior |
| Two features in one installation use a managed provider | One independent provider owner and product-side bindings | Consumer removal needs a check for remaining users |

For each deployment, identify the Application, destination, pinned source, rendered resource identities, field owners and exclusions. Check the configured tracking method. Label tracking can collide with Helm labels. Annotation tracking separates tracking identity from labels. Verify the actual controller settings before assuming either.

## Trace a change

1. Trace local rendering, one Git review of the complete plan, administrator or CI preparation, Argo CD sync and verification. Check the reviewed digest, target cluster, credentials, Lease and journal. Require initialization before sync and CRDs before their consumers. Sync waves can order resources within a sync. They cannot establish approval or verify the workload.
2. Apply the [ownership and operational state rules](../../../docs/cli/cli-automation-and-recovery.md#gitops-ownership-and-operational-state). Identify what protects journal state, Leases, provider resources and fields written by other controllers when pruning or self-healing runs. Compare observed sync with the approved revision. Identify the last safe cancellation point and how to roll back.
3. For an OLM handoff, trace suspension of the old writer and restoration on rollback. For a generated child, test removal of the corresponding generator input. Identify exactly which resources survive.
4. Report the proposed mapping, the hardest failure case and a verification step. If generating YAML, check the requested controller version and CRD schema. Label examples that only passed a syntax check. Local mock stage descriptions cannot be synced to a cluster.

Use [the repository audit](../rhai-argo-repo-audit/SKILL.md) when the question concerns actual rendered or checked-in manifests.

Adapted for this repository from [redhat-developer/agentic-skills · argo-knowledge](https://github.com/redhat-developer/agentic-skills/blob/7544320c484e694b8cccc44b7395f58629837fe7/skills/gitops/argo-knowledge/SKILL.md) ([MIT](LICENSE)). The workflow and examples have been modified for RHAI.
