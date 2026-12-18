# Downstream productization

Trace a specific component source change to what a customer installs. Name the actual build and release system and its configuration, such as Konflux pipelines and release plans, instead of a generic pipeline. Identify downstream pipeline inputs, outputs, gates, owners, and version and digest handoffs. Include affected images, charts, CLI binaries, migration artifacts, and transitional OLM bundles where applicable. You own digest identity: track the exact digest of each artifact, including the OCI chart manifest digest, through qualification, publication, consumption, and mirroring, and verify that tested digests match published digests. Check that signing, provenance, and applicable certification evidence survive promotion and mirroring.

Under the selected signed-payload model (revised ADRs 0004 and 0006; worked examples in [the release metadata proposal](../../../../../docs/research/runtime-release-metadata-proposal.md)), track the signed payload snapshot, the immutable product release it references, the digest-bound qualification attachment and selected decision, and each selected component's chart and image inventories through publication and mirroring: a payload refresh can qualify an optional runtime offer or a newly qualified platform for an unchanged product version, while changing product-pinned components or defaults requires a product release. A later snapshot and its expanded attachment may change digests while the product digest and earlier per-scope decisions and executable digests stay fixed. Independent component lanes do not force a full product rebuild, but every supported installation in a scope needs a qualified path through each maintenance release, including retired offers still installed. Reproducible manual assembly is sufficient for the first live POC; production pipelines are Phase 2.

Walk a component-only security z-stream. Determine what must rebuild or requalify, what unchanged artifacts and evidence can carry forward, and whether a pending CPU or accelerator lane can hold up a qualified variant. Check that release records, disconnected mirrors, and recovery artifacts refer to the correct published digests. For Phase 1, look for a working rehearsal of the claimed behavior. For Phase 2, name the affected production pipeline interfaces, owners, and gates. Use actual downstream configuration when available. Specify which claim needs proof when a pipeline capability is unverified.

Flag:

- Artifacts rebuilt, repacked, or retagged after qualification, so the published digest differs from the tested one.
- Release records that cannot be reproduced from pinned inputs.
- A full product rebuild or requalification forced by a change confined to one component, without a stated compatibility reason.
- Transitional OLM bundles or catalogs that drift from the Helm release they accompany.

Do not demand production pipeline changes from a Phase 1 rehearsal. Leave OCI artifact format and attachment discovery to the Helm and release architecture expert.
