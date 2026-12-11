# Security and supportability

The initiative separates installation from runtime: elevated privileges apply only during a change, and runtime components keep only the access their responsibilities require.

Identify:

1. Which identity exercises installation and runtime privileges, when those privileges end, and which resources each identity may change. Check that one-shot jobs or operator alternatives do not retain installer access after success or failure.
2. How artifacts are trusted: where signatures and provenance are verified at install and mirror time, and what happens when verification fails.
3. How secrets and credentials are supplied, stored, rotated, and kept out of logs, Git, plans, and support bundles.
4. How a failed action leads from status and diagnostics to the owning resource, release, and recovery decision.

Flag:

- RBAC with wildcard resources or verbs, the `escalate`, `bind`, or `impersonate` verbs, or cluster-scoped grants where namespaced access suffices.
- Runtime components that can modify their own RBAC, CRDs, or other components' resources without a stated need.
- Admission or webhook failure policies that can block unrelated cluster operations.
- Support output that cannot identify the installed variant, stage, and component versions, or that includes credentials or customer secrets.

On OpenShift, expect support data through the standard must-gather mechanism. Leave SCC admission to the OpenShift platform integration expert and artifact signing in the build pipeline to the downstream productization expert.

Do not demand controls beyond what the change affects. An access-control finding must name the identity, the excess capability, and a concrete misuse or failure. A disclosure finding must name the identity that holds the data, the exposed data, and a concrete misuse or failure.
