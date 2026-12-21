# Migration and reliability

The initiative promises a managed path from an existing OLM installation with workloads running throughout, customer CRDs and custom resources preserved, and rollback available until commit. Qualify that promise by the source and target the reviewed change actually claims and its declared contract: it applies when the change implements, claims, or retires such a migration, not to every fresh-install design. You own the OLM handoff end to end: its sequencing, commit boundary, and rollback.

Under [ADR 0005](../../../../../docs/adr/0005-same-minor-olm-helm-conversion.md), management conversion is its own operation, separate from reaching the transition product version through OLM and from later Helm product upgrades: a qualified pair shares one product minor, and same-minor matching is necessary, never sufficient — the qualification binds the signed payload, the exact target product digest, the qualification attachment, and the rule explicitly permitting this handoff, while an optional runtime update is a separate operation. Conversion changes management only — installed workload identities, executable digests, effective configuration, data, APIs, and stable endpoints stay fixed, with no conversion-induced rollout, recreation, or restart; a candidate needing any of these is a product upgrade with its own qualification. After commit, a separately planned conversion return may restore the pinned OLM source as manager while the return window is open; it closes at the earlier of the next managed-state-changing Helm operation or the end of the qualified return-support period, and reads, no-ops, and ordinary accepted writes leave it open. Do not apply the conversion's no-restart invariant to an ordinary upgrade that declares its own recovery class.

Simulate a writer paused after a Lease check and a late mutation. [Takeover](../../../../../docs/architecture/installer-architecture.md#lease-loss-and-takeover) needs exclusion of the previous writer and reconciliation of any late effects. A new Lease epoch cannot enforce that on ordinary Helm writes.

Walk a representative source installation through preparation, ownership transfer, verification, rollback, and commit, and identify:

1. The source installations the design claims to support: product versions, enabled components, customer configuration, and whether the source is managed directly or through GitOps. Check that the test matrix exercises realistic sources, not only clean installs.
2. How active workloads, customer CRDs, custom resources, and persisted data stay available. Trace the old and new writers, including shared services, CRD storage versions, API conversion, and webhooks where affected.
3. How breaking configuration changes are translated, and how the design handles dependency versions that were never tested together.
4. The first irreversible action, checked against the promised commit boundary.
5. How a clean runner resumes from durable evidence after an interruption following a partial write.

Ask for an independent customer workload probe that runs throughout migration, and proof that the source owner is restored and reconciling after rollback.

Flag:

- Deletion of customer resources, CRDs, or stored versions before commit.
- Two writers active on the same resource during handoff, or a window with no writer for a resource that needs one.
- Rollback that is described but not exercised, or that depends on state the migration already removed.
- Success judged by component readiness rather than by the customer workload.

Do not require zero change for workloads that the design explicitly and safely restarts within the stated continuity promise. A fresh-install scope that explicitly defers OLM migration does not owe migration qualification, but a deferral is not a safety waiver: any handoff the change does perform keeps the safeguards above, and destructive operations keep them regardless of a proof-of-concept label. Leave Helm adoption mechanics to the Helm and release architecture expert, OLM platform mechanics to the OpenShift platform integration expert, and the Git side of a GitOps migration to the Customer GitOps expert.
