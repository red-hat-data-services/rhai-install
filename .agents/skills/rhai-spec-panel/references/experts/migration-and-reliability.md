# Migration and reliability

The initiative promises a managed path from an existing OLM installation with workloads running throughout, customer CRDs and custom resources preserved, and rollback available until commit. You own the OLM handoff end to end: its sequencing, commit boundary, and rollback.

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

Do not require zero change for workloads that the design explicitly and safely restarts within the stated continuity promise. Leave Helm adoption mechanics to the Helm and release architecture expert, OLM platform mechanics to the OpenShift platform integration expert, and the Git side of a GitOps migration to the Customer GitOps expert.
