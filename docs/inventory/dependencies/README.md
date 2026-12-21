# Dependencies

One file per external operator or API package. Use the filename stem as the
[consumer's dependency key](../modules/README.md). For example, [cert-manager](cert-manager.yaml)
has both OLM and Helm installation references.

- `scope` distinguishes platform providers, module-specific providers and accelerators.
  A platform provider applies only where referenced. Accelerator records carry their own
  workload or hardware requirement and condition. They never imply a universal install.
- Check Subscription and chart metadata for `refs.olm` (id and channel) and
  `refs.helm` (id and chart version). Use null for an unknown value on a verified install path.
- Verify sorted `provides` names against the provider's CRDs.
- Optional `shippedChart` records the older XKS cloud manager packaging evidence.
  Its `images` describes the payload at that pin. The chart does not select the installation mechanism for a consumer.

Before changing a definition, search module keys for every affected consumer.
Keep module-specific conditions on those consumers.

[Schema](schema.json) · [Inventory](../README.md)
