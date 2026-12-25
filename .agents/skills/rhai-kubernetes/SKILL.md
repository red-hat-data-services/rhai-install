---
name: rhai-kubernetes
description: Review RHAI Kubernetes objects, rendered manifests and dependency contracts for OpenShift compatibility, resource scope, OLM ownership, API drift and workload readiness.
license: MIT
---

# RHAI Kubernetes Review

Start with the target platform and version, namespace, workload, deployer and current provider owner. Record exact test versions separately from signed distribution and deployer bounds. Test an in-range patch and an exclusion. For [Lease takeover](../../../docs/architecture/installer-architecture.md#lease-loss-and-takeover), check for a stale runner paused before a workload write. Lease expiry alone cannot exclude it. Record unknown inputs. Check [installation ownership](../../../docs/adr/0004-product-scoped-installation.md), [product bindings and runtime choices](../../../docs/adr/0009-product-composition-and-release-model.md) and the [pilot](../../../docs/pilot-proposal.md) for the applicable support boundary.

## Select checks from the failure scenario

| Failure | Look for |
| --- | --- |
| Two installations claim one object | Group, kind, scope, namespace, name and lifecycle owner. Check CRD scope or discovery for unfamiliar kinds. A namespace does not isolate a ClusterRole. |
| Operator prerequisite missing | Required API and version, CRD owner, readiness, compatible existing provider and administrator remedy. Distinguish customer-owned OLM prerequisites from installer-managed wiring. |
| Admission or startup failure | OpenShift arbitrary UID compatibility, writable paths, service account, required permissions, requests and scheduling constraints. Check target policy before proposing a permission change. |
| Workload unreachable | Service selectors and target ports, readiness, network policy and exposure through the selected gateway, Route or ingress. Keep distribution-specific bindings out of portable manifests. |
| Upgrade fails or data disappears | Served and stored API versions, conversion readiness, retained volumes, shared consumers, order of changes and recovery boundary. |

## Verify the claim

Start with local manifests or [rendered Helm fixtures](../rhai-helm/SKILL.md). Parse all documents, resolve omitted namespaces only for namespaced kinds and compare object identity across releases. Check actual selectors and references. If matching schemas are available, validate against the target Kubernetes version and installed custom APIs. Report any unvalidated kinds.

Separate local findings from admission, live discovery and workload checks. Only use a cluster when the user requests that scope and the target is clear. A server-side dry run contacts the API server. For fresh-install claims, check the regular-user workload and running image digests before commit, then repeat the customer probe after installer access ends.

Return the affected object and owner, observed failure or unknown, minimal remedy, validation and rollback implications. For a missing customer-owned operator, explain what the administrator must provide and how retry can prove readiness. The OpenShell simulation in the mock is fixture evidence.

Adapted for this repository from [LukasNiessen/kubernetes-skill · kubernetes-skill](https://github.com/LukasNiessen/kubernetes-skill/blob/34f93c1e409156958cc7c410ab1aa88ab512f10f/SKILL.md) ([MIT](LICENSE)). The workflow and examples have been modified for RHAI.
