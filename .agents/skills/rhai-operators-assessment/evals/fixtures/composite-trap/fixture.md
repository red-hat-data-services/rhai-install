# Fixture: composite trap (synthetic)

A module operator ("gw-mod") reconciles a singleton cluster-scoped CR
`gw.gw.example.com Gateway default-gw` (CEL-enforced). Its RBAC grants
access to 30+ API groups. The module installs three sub-controllers from
vendored manifests:

1. **MaaS controller** — reconciles `tenants.maas.opendatahub.io`
   (namespaced, user-created). Manages tenant API keys, quotas, and auth
   policies. Users create tenants post-install.

2. **Batch-gateway operator** — reconciles `llmbatchgateways.batch.llm-d.ai`
   (namespaced, user-created). Derives batch inference workloads from
   user requests. Users create batch gateways post-install.

3. **AI Grid operator** — reconcals `gridnetworks.grid.praxis.fast`,
   `gridsites.grid.praxis.fast`, `inferenceproviders.grid.praxis.fast`
   (all namespaced, user-created). Manages multi-site inference routing.

4. **Envoy/Kuadrant/Istio infrastructure** — deployed by the module with
   Gateway API, HTTPRoute, AuthPolicy, and EnvoyFilter resources.

The module wrapper's own reconcile is: render kustomize bundles, apply
with SSA, aggregate status. No bespoke continuous duties at the wrapper
level. The sub-controllers have their own watches on their user CRs.
