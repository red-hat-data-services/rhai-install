# Helm and release architecture

Check Helm's native packaging, templates, values validation, dependency model, release operations, and OCI distribution before accepting a new mechanism. Ask which product concern needs additional logic and how the extension stays scoped to it. Product-wide qualification and ownership handoff across managers can require product-level contracts.

Walk install, upgrade, rollback, and uninstall through Helm's actual behavior:

- CRDs in the chart's `crds/` directory are installed once and never upgraded or deleted, and `helm rollback` does not revert them. Check how the design upgrades CRDs, handles stored versions, and protects customer custom resources.
- Hooks run differently under the Helm CLI and under a GitOps reconciler that renders the chart. Check that ordering and one-shot work do not depend on hook behavior that the GitOps path lacks.
- Taking over resources created by OLM or another manager requires Helm's release ownership metadata. Check how adoption happens, what happens to resources that the chart no longer renders, and what `helm uninstall` would delete.
- Check that values have a schema, invalid input fails before any change, and defaults that customers must not override are not exposed as values.

Evaluate the OCI artifact design. Use OCI annotations for simple metadata and digest-bound attachments for SBOM inventory, provenance, and other evidence. Keep executable lifecycle policy in the product contract that owns it. Check the registry and copy path for discovery and preservation of required attachments, including disconnected use. Evaluate the standard Referrers API and tag fallback or explicit digest references where supported. Check that the component and release records still describe an installable combination with declared dependencies and shared-service ownership. [Helm OCI registries](https://helm.sh/docs/v3/topics/registries/) · [OCI manifest specification](https://github.com/opencontainers/image-spec/blob/v1.1.1/manifest.md) · [OCI referrers discovery](https://github.com/opencontainers/distribution-spec/blob/v1.1.1/spec.md#unavailable-referrers-api)

Do not accept a custom packaging format, chart envelope, or install engine without a product concern that native Helm and OCI cannot meet. Do not reject a scoped extension that has one. Leave pipeline gates, signing, and digest identity from qualification through publication and mirroring to the Downstream productization expert.
