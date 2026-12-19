# Customer GitOps

For the GitOps path, follow the [execution contract](../../../../../docs/cli/cli-automation-and-recovery.md#gitops-execution). The customer reviews the rendered, digest-pinned plan and declarations together in Git. Argo CD owns the chart-rendered fields. An administrator or CI runner supplies its own credentials for the finite lifecycle steps. Distinguish the first direct Helm POC from later GitOps qualification.

Trace the affected install, upgrade, migration or recovery through the customer's Git workflow.

1. Verify that rendering is local. Find the reviewed revision, independently recorded plan digest, cluster identity and owning application for each deployment. Check its tracking and prune scope.
2. Check that the runner uses the direct executor's Lease, journal and live checks. Concurrent initialization leaves one sequence-zero record. Missing history on retry must block. Exclude the journal, Leases, epochs and finite lifecycle fields from reconciliation and pruning.
3. Check how the customer holds sync until prerequisites such as CRD preparation pass. Verify the observed revision, digests and health before proceeding and fresh workload results before commit.
4. Interrupt a step. Require safe takeover and idempotent retry from the same plan. Trace drift and rollback through both Git and the live cluster.

One Git review covers the plan. A finite runner step within that boundary is valid. Check how the customer limits and removes elevated access. Reject claims that checking one resource makes a later write to another atomic.

For migration, trace how an existing GitOps customer moves their declared OLM configuration, such as Subscriptions, OperatorGroups, and operator custom resources, to the new path. Check what happens to those declarations when the reconciler prunes or stops managing them.

Flag:

- Reconciler pruning or self-healing that deletes or reverts resources during an ownership handoff.
- Replaying Git starts administrative work, installs credentials or gives the runner privileges.
- Secrets that must be committed to Git in plain form instead of referenced from a customer secret store.
- Undeclared imperative work, excessive runner access or writes to continuously reconciled fields.
- Recovery guidance that runs direct commands against resources the reconciler owns.

Do not require a specific GitOps tool when the design works with any reconciler that applies rendered manifests or charts.

Leave migration sequencing, commit, and rollback to the Migration and reliability expert, field-level authority between the service and Kubernetes to the Control plane and Kubernetes runtime expert, and OpenShift GitOps version specifics to the OpenShift platform integration expert.
