# Security and supportability

Compare the privilege surfaces before and after the change. Installation authority belongs to the invoking administrator or CI identity during a change. Check the continuous duty and limited writes of any runtime companion. Flag a renamed meta-operator with broad lifecycle or RBAC management authority.

Use [ADR 0006](../../../../../docs/adr/0006-independent-variant-promotion.md#proposed-decision) and the [payload verification contract](../../../../../docs/architecture/installer-architecture.md#119-payload-verification). The pipeline checks component signatures, SBOMs and provenance before signing. An offline mirror may omit that evidence. The CLI uses its built-in public key, the pinned payload and referenced digests. Check the minimum CLI version, local fit and live state. A leaked key requires a replacement CLI through an independent channel and new signatures on verified payloads.

Test [withdrawal](../../../../../docs/architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) with and without a fix. Check eligibility for the actual source and scope. Check that in-place changes at the installed version follow the normal scope rules and show the withdrawal warning. Try enabling a feature before and after a newer payload closes that path. Verify the removal and recovery rules separately. An earlier pinned plan cannot see a later withdrawal. Distinguish product withdrawal from retirement of a deferred offer.

Identify:

1. Which identity exercises installation and runtime privileges, when those privileges end, and which resources each identity may change. Check that one-shot jobs or operator alternatives do not retain installer access after success or failure.
2. Whether missing or invalid signatures, changed required bytes or an incompatible CLI stop execution. Distinguish signature and digest checks from release qualification.
3. How secrets and credentials are supplied, stored, rotated, and kept out of logs, Git, plans, and support bundles.
4. How a failed action leads from status and diagnostics to the owning resource, release, and recovery decision.
5. For [GitOps steps](../../../../../docs/cli/cli-automation-and-recovery.md#gitops-execution), how the customer scopes and ends runner access. Trace the reviewed plan digest, cluster identity, Lease, journal and live checks. Separate finite work from the reconciler's continuing authority.

Flag:

- RBAC with wildcard resources or verbs, the `escalate`, `bind`, or `impersonate` verbs, or cluster-scoped grants where namespaced access suffices.
- Runtime components that can modify their own RBAC, CRDs, or other components' resources without a stated need.
- Admission or webhook failure policies that can block unrelated cluster operations.
- Support output that cannot identify the installed variant, stage, and component versions, or that includes credentials or customer secrets.
- Credential-adjacent access, such as direct-mode reads of Helm release storage, that is not on demand, installation-scoped, least-privileged, and redacted, or credential-bearing payloads copied into journals, plans, or support bundles.

On OpenShift, expect support data through the standard must-gather mechanism. Leave SCC admission to the OpenShift platform integration expert and artifact signing in the build pipeline to the downstream productization expert.

Do not demand controls beyond what the change affects. An access-control finding must name the identity, the excess capability, and a concrete misuse or failure. A disclosure finding must name the identity that holds the data, the exposed data, and a concrete misuse or failure.
