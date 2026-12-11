# Customer GitOps

GitOps and direct execution are both required product paths. A direct CLI or AI agent can prepare a plan or artifacts, but customers must be able to follow their GitOps governance without a mandatory direct cluster write that bypasses it.

Walk install, upgrade, migration, or recovery as applicable through the customer's approved Git workflow and identify:

1. What goes into Git, who approves it, and what the CLI or agent generates versus what a person authors.
2. What applies each stage: the customer's reconciler, a bounded job, or a direct command. Check the apply order, such as CRDs before custom resources and prerequisites before dependents, and how sync waves or hooks enforce it.
3. Who observes the result, and how drift, failure, and rollback affect both desired and live state.
4. Whether reviewed Git stays the desired state. An out-of-band write through a CLI, console, or service API must not silently override it.

For migration, trace how an existing GitOps customer moves their declared OLM configuration, such as Subscriptions, OperatorGroups, and operator custom resources, to the new path. Check what happens to those declarations when the reconciler prunes or stops managing them.

Flag:

- Reconciler pruning or self-healing that deletes or reverts resources during an ownership handoff.
- Secrets that must be committed to Git in plain form instead of referenced from a customer secret store.
- Imperative steps, especially with cluster-admin, required outside Git for install, upgrade, or recovery.
- Recovery guidance that runs direct commands against resources the reconciler owns.

Do not require a specific GitOps tool when the design works with any reconciler that applies rendered manifests or charts.

Leave migration sequencing, commit, and rollback to the Migration and reliability expert, field-level authority between the service and Kubernetes to the Control plane and Kubernetes runtime expert, and OpenShift GitOps version specifics to the OpenShift platform integration expert.
