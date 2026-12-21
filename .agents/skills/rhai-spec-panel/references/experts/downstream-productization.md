# Downstream productization

Trace a specific component source change to what a customer installs. Name the actual build and release system and its configuration, such as Konflux pipelines and release plans, instead of a generic pipeline. Identify downstream pipeline inputs, outputs, gates, owners, and version and digest handoffs. Include affected images, charts, CLI binaries, migration artifacts, and transitional OLM bundles where applicable. You own digest identity: track the exact digest of each artifact, including the OCI chart manifest digest, through qualification, publication, consumption, and mirroring, and verify that tested digests match published digests. Follow the [protected release gates](../../../../../docs/research/build-and-promotion-pipeline.md#release-gates). Check separation of build and signing identities, independent policy review, evidence retention, key rotation and withdrawal. Trace component signatures, provenance and SBOMs to pipeline checks. The installer and mirror need the payload signature and required content by digest. Publisher evidence is optional mirror content.

Under proposed ADRs 0009 and 0006, trace the [signed snapshot](../../../../../docs/architecture/product-composition-and-release-metadata.md#what-the-signature-covers), product and qualification attachment by digest. Check every permitted combination and move, not just each component in isolation. Keep exact source and target plans local. Preserve applicable rules and executable digests when adding a scope. A new pin or default requires a product release. Test a routine patch within declared platform bounds and a blocked exclusion. Reproducible manual assembly suffices for the first live POC. Production pipelines are Phase 2.

Check managed dependency constraints at publication and external provider requirements at installation. Test a feature with several runtime names under its single role. Match complete source and target selections by state, including retained features. Earlier release references record provenance. A CPU listing alone cannot authorize an accelerator set.

Check the [experiment thresholds](../../../../../docs/pilot-proposal.md#when-to-extend-the-release-model) before assuming optional offers or shared-provider patches. A mixed scope must support all listed choices. A joint patch requires a release covering every consumer, tested together with the same provider digests and owner. General maintenance covers all supported sources, including retained versions. A targeted fix must identify eligible sources, blocked sources and their remediation.

Walk a component-only security z-stream. Determine what must rebuild or requalify, what unchanged artifacts and evidence can carry forward, and whether a pending CPU or accelerator lane can hold up a qualified variant. Check that release records, disconnected mirrors, and recovery artifacts refer to the correct published digests. For Phase 1, look for a working rehearsal of the claimed behavior. For Phase 2, name the affected production pipeline interfaces, owners, and gates. Use actual downstream configuration when available. Specify which claim needs proof when a pipeline capability is unverified.

Exercise [withdrawal](../../../../../docs/architecture/product-composition-and-release-metadata.md#withdrawing-a-product-release) before a fix exists. Require the reason, advisory and unchanged product digest. When `fixedVersion` appears, check the non-withdrawn target, qualified sources, scope coverage and recovery. Reject claims that one covered scope makes the fix available to every customer. An older pinned payload cannot see the change.

Flag:

- Artifacts rebuilt, repacked, or retagged after qualification, so the published digest differs from the tested one.
- Release records that cannot be reproduced from pinned inputs.
- A full product rebuild or requalification forced by a change confined to one component, without a stated compatibility reason.
- Transitional OLM bundles or catalogs that drift from the Helm release they accompany.

Do not demand production pipeline changes from a Phase 1 rehearsal. Leave OCI artifact format and attachment discovery to the Helm and release architecture expert.
