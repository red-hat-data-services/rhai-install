# Expert selection

A trigger applies when the change alters that area or a claim in scope depends on it, not when the change only mentions it. Open only the selected profiles and give each expert their own profile.

1. List every role whose trigger applies. Use at least two roles.
2. For initiative-wide or cross-cutting designs that reshape install, upgrade, or migration, use every role.
3. Otherwise use at most five roles. Rank the triggered roles by how directly the change alters their area and drop the lowest. Never drop the role that owns the change's main risk. Report dropped roles under coverage gaps so the reduced scope stays visible.

Smaller panels keep reviews fast and reduce duplicate findings. The cap does not apply to the focused challenge in synthesis.

## Roles

| Role | Trigger |
|---|---|
| [Customer GitOps](experts/customer-gitops.md) | Changes to what is applied from Git, how it is applied, or a step that must happen outside Git |
| [Control plane and Kubernetes runtime](experts/control-plane-and-kubernetes-runtime.md) | Service APIs, workloads, controllers, CRDs, or ownership of a field or resource |
| [Migration and reliability](experts/migration-and-reliability.md) | OLM handoff, state preservation, continuity, or recovery |
| [Operator and developer UX](experts/operator-and-developer-ux.md) | Changes to a command, input, output, error, or documented journey |
| [Helm and release architecture](experts/helm-and-release-architecture.md) | Helm charts, chart lifecycle, OCI artifact format, or release architecture |
| [OpenShift platform integration](experts/openshift-platform-integration.md) | Helm or GitOps behavior specific to OpenShift, OLM platform mechanics, OpenShift APIs or admission, or supported OpenShift versions |
| [Downstream productization](experts/downstream-productization.md) | Pipeline inputs, packaging, versioning, artifact digests, qualification, reuse, signing, or publication |
| [Security and supportability](experts/security-and-supportability.md) | Privileges, artifact trust, credentials, diagnostics, or support handoff |
| [Requirements and qualification](experts/requirements-and-qualification.md) | Every design document or plan. For a PR, only when it claims an acceptance or qualification result, or changes scope or delivery phase |

## Topic owners

Each shared topic has one owning role, so a failure is reported once with full depth. Other roles mention an owned topic only when it changes their own finding.

| Topic | Owner | Other roles keep |
|---|---|---|
| OLM handoff sequencing, commit, and rollback | Migration and reliability | OpenShift: OLM platform mechanics. GitOps: how OLM declarations leave Git. |
| Artifact digest identity from qualification through publication and mirroring | Downstream productization | Helm: OCI artifact format, attachments, and their discovery. |
| Authority for each field or resource between the service, Kubernetes, and GitOps | Control plane and Kubernetes runtime | GitOps: reviewed Git versus out-of-band writes. |
| Claimed versus demonstrated evidence against the brief | Requirements and qualification | All roles: evidence for their own findings. |
