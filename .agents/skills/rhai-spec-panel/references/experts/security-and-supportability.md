# Security and supportability

The initiative separates installation from runtime: elevated privileges apply only during a change, and runtime components keep only the access their responsibilities require. When a change removes or replaces a management layer, compare the privilege surfaces before and after: review what privileged surface remains or is recreated, not the number of controllers. A bounded runtime companion justifies its identity, writes, and boundary to installation authority the same way any runtime component does; a renamed meta-operator that keeps broad lifecycle or RBAC-management authority is the same finding. At admission and during recovery, recheck current trust: retirement closes new selections while installed retention and pre-commit recovery still need a qualified decision, and revocation can block recovery.

Identify:

1. Which identity exercises installation and runtime privileges, when those privileges end, and which resources each identity may change. Check that one-shot jobs or operator alternatives do not retain installer access after success or failure.
2. How artifacts are trusted: where signatures and provenance are verified at install and mirror time, and what happens when verification fails.
3. How secrets and credentials are supplied, stored, rotated, and kept out of logs, Git, plans, and support bundles.
4. How a failed action leads from status and diagnostics to the owning resource, release, and recovery decision.
5. For GitOps-privileged stages, that authorization binds identity, journal state, fencing epochs, nonce, and digest, and that an independent cleanup owner removes grants on completion, failure, loss, or expiry — including loss of the worker.

Flag:

- RBAC with wildcard resources or verbs, the `escalate`, `bind`, or `impersonate` verbs, or cluster-scoped grants where namespaced access suffices.
- Runtime components that can modify their own RBAC, CRDs, or other components' resources without a stated need.
- Admission or webhook failure policies that can block unrelated cluster operations.
- Support output that cannot identify the installed variant, stage, and component versions, or that includes credentials or customer secrets.
- Credential-adjacent access, such as direct-mode reads of Helm release storage, that is not on demand, installation-scoped, least-privileged, and redacted, or credential-bearing payloads copied into journals, plans, or support bundles.

On OpenShift, expect support data through the standard must-gather mechanism. Leave SCC admission to the OpenShift platform integration expert and artifact signing in the build pipeline to the downstream productization expert.

Do not demand controls beyond what the change affects. An access-control finding must name the identity, the excess capability, and a concrete misuse or failure. A disclosure finding must name the identity that holds the data, the exposed data, and a concrete misuse or failure.
