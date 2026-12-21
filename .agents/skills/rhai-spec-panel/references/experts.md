# Expert selection

A trigger applies when the change alters that area or a claim in scope depends on it, not when the change only mentions it. Open only the selected profiles and give each expert their own profile.

1. List every role whose trigger applies. Use at least two roles.
2. For initiative-wide or cross-cutting designs that reshape install, upgrade, or migration, use every role.
3. Otherwise use at most five roles. Rank the triggered roles by how directly the change alters their area and drop the lowest. Never drop the role that owns the change's main risk. Report dropped roles under coverage gaps so the reduced scope stays visible.

Smaller panels keep reviews fast and reduce duplicate findings. The cap does not apply to the focused challenge in synthesis.

A PR that triggers more than five roles is itself worth reporting: the change may be too broad to review, revert, or qualify as one unit. Keep the cap as written and raise an Advisory finding that names the areas spanned and suggests a split, or accepts the span when the change cannot be divided without moving its main risk. Do not apply this to documents: designs legitimately span areas, and rule 2 convenes every role for the ones that reshape install, upgrade, or migration.

## Roles

| Role | Trigger |
|---|---|
| [Customer GitOps](experts/customer-gitops.md) | Changes to what is applied from Git, how it is applied, or a step that must happen outside Git |
| [Control plane and Kubernetes runtime](experts/control-plane-and-kubernetes-runtime.md) | Service APIs, workloads, controllers, CRDs, product or instance scope, shared-cluster-resource ownership, or ownership of a field or resource |
| [Migration and reliability](experts/migration-and-reliability.md) | OLM handoff, state preservation, continuity, or recovery |
| [Operator and developer UX](experts/operator-and-developer-ux.md) | Changes to a command, input, output, error, or documented journey, including persona-scoped journeys and approval boundaries |
| [Helm and release architecture](experts/helm-and-release-architecture.md) | Helm charts, chart lifecycle, OCI artifact format, release metadata and distribution, or release and resource coexistence across instances |
| [OpenShift platform integration](experts/openshift-platform-integration.md) | Helm or GitOps behavior specific to OpenShift, OLM platform mechanics, OpenShift APIs or admission, supported OpenShift versions, or claimed portable behavior on other Kubernetes distributions |
| [Downstream productization](experts/downstream-productization.md) | Pipeline inputs, packaging, versioning, artifact digests, qualification, reuse, signing, or publication |
| [Security and supportability](experts/security-and-supportability.md) | Privileges, artifact trust, credentials, diagnostics, support handoff, or removed and recreated privilege surfaces |
| [Requirements and qualification](experts/requirements-and-qualification.md) | Every design document or plan. For a PR, only when it claims an acceptance or qualification result, changes scope or delivery phase, or presents a proposal as settled |

## Topic owners

Each shared topic has one owning role, so a failure is reported once with full depth. A selected expert who detects a material failure in a topic owned by another role reports it as a finding, because the expert cannot know whether the owner is on the panel. Synthesis consolidates such a finding under the topic owner when that owner ran, and otherwise reports it once under the topic, crediting the detecting role. Profile lines that leave an area to another role delegate that role's review depth, not the detection of a failure: a selected expert who observes a material failure, or a claim in the delegated area that cannot be assessed, reports it as a finding, and the moderator consolidates it under the role named in the profile, crediting the detecting role when the named role did not run.

| Topic | Owner | Other roles keep |
|---|---|---|
| OLM handoff sequencing, commit, and rollback | Migration and reliability | OpenShift: OLM platform mechanics. GitOps: how OLM declarations leave Git. |
| Artifact digest identity from qualification through publication and mirroring | Downstream productization | Helm: OCI artifact format, attachments, and their discovery. |
| Authority for each field or resource between the service, Kubernetes, and GitOps | Control plane and Kubernetes runtime | GitOps: reviewed Git versus out-of-band writes. |
| Product and instance scope, identity, shared artifacts, and multi-instance coexistence | Control plane and Kubernetes runtime | Helm: release and resource collisions across instances. Security: effective privilege of shared artifacts. Platform: capability and ownership split across customer, cluster, and product. |
| Claimed versus demonstrated evidence against the baselines | Requirements and qualification | All roles: evidence for their own findings. |
