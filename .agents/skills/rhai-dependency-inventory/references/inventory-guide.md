# Inventory guide: sources, schema, and pitfalls

On-demand reference for [SKILL.md](../SKILL.md). Load it before source
analysis and before writing either catalog file. The catalog lives at
`docs/inventory/` by default; follow an explicit request or an existing
catalog's established location when they differ, and substitute that
destination wherever this guide says "the inventory".

## Source research

Resolve sources at one explicit, immutable baseline; ask which release/refs to
study when unspecified. Never mix version lines or substitute a component
branch HEAD for an integrated pin. Record in scratch which commit produced
each fact; the published files carry no provenance.

Four source categories, none of them privileged — conflicts are recorded, not
silently resolved:

1. **odh-gitops charts** (`charts/rhai-on-openshift-chart`,
   `charts/rhai-on-xks-chart`, `charts/dependencies/*`, `components/operators/*`,
   `configurations/*`): install declarations, subscription names/channels,
   chart versions, dependency toggles and their activation logic
   (`_helpers.tpl`: `shouldInstall`, `isRequiredByDependency`), transitive
   dependency declarations, and provider CRD bundles under `crds/`/`templates/`.
   The OpenShift and XKS charts are different installation paths — evidence in
   one is not blanket proof of equivalent support in the other.
2. **architecture-decision-records**: policy and design with their real status,
   scope, and date. A Draft ADR is not accepted support policy. ADR-0007 gives
   administrators day-2 ownership of external operators; overlay 0008 (in
   architecture-context) forbids auto-managing them. The installer proposals in
   this repository are drafts that differ from that policy — the catalog
   records requirements, not installation authority.
3. **architecture-context**: versioned component indexes, maps, generated
   summaries, and active overlays. A repository/image/index entry is a lead, not
   proof of product integration or support. Release-applicable active overlays
   correct generated summaries; observed code outranks both.
4. **Component and operator sources**: the deploying operator's
   `manifests-config.yaml` (`components`, `componentCharts`, `ccmCharts`; pick
   the intended `rhoai`/`odh` block explicitly — never infer a repository from
   a component key) with its `branch@SHA` pins and `sourcePath`. Discover the
   roster from module registrations and the DSC/Platform APIs, not from today's
   catalog. Nothing in the current catalog is an allowlist: a newly integrated
   prerequisite of the represented kinds belongs in the inventory once verified.

## Frozen-source discipline

Read clean, verified checkouts or committed blobs at the recorded commit.
When a source is not available locally, acquire it read-only at its exact
immutable ref in whatever isolated, disposable location your environment's
checkout conventions call for — the point is never to modify, refresh, or fork
a reference source, and never to let research state leak into another
checkout. Verify repository identity and the exact commit before trusting
working-tree reads. An image digest is never a Git revision.

## What counts as a dependency

External **operator prerequisites and installable API packages** of the kinds
the catalog represents — not language libraries, Go imports, databases, PVCs,
identity services, sidecars, or internal Kustomize deployment machinery.
Services consumed at runtime (PostgreSQL, object storage) are not operator
dependencies; if no installable operator supplies them, they stay out with a
short note.

**Flat transitive closure.** If Foo needs Bar, both appear in the effective
list as siblings. Conditions propagate: a child of a conditional parent is
active only when the parent path is selected — keep the parent's condition on
the child (or its `when`), never promote it to unconditional. Prerequisites
specific to one install mechanism keep that mechanism named in their `when`.
Handle cycles by not revisiting a node already active on the current route.
Chart-declared dependency paths (e.g. `dependencies.<x>.dependencies.<y>: true`)
are real transitive edges, but chart defaults are not runtime requirements —
when code disagrees with the chart, record the disagreement instead of picking
a winner silently.

**Install refs.** One logical name per operator. `refs.olm.id` = Subscription
name, `refs.olm.version` = OLM channel; `refs.helm.id` = chart name,
`refs.helm.version` = chart version (`Chart.yaml` `version`, never `appVersion`
and never an image tag). Unknown ids/versions are `null`. An operator with no
established install mechanism gets no ref entry — a short note in the Markdown
explains it; never guess a type or ref to complete a row. A central definition
lists the union of its verified mechanisms; component references may select
any mechanism the definition offers (do not add per-component mechanism
selectors).

## Provided APIs (supplier evidence)

Both API lists use exact resource identifiers: `plural.group` (CRD
`metadata.name`), no versions, no verbs, sorted and unique. Distinct
disciplines apply to the two lists.

`provides` (on a dependency definition): APIs **supplied** by that operator.
Verify against the provider's CRD bundle, package, or an explicit producer
statement. A consumer's RBAC, an error message ("install COO"), or a bundled
but unused CRD is not ownership evidence. Don't infer a whole API family from
one used Kind (cert-manager ships more than Issuer/Certificate); don't assign
all monitoring APIs to COO — Perses and Prometheus-family APIs have distinct
suppliers. Watch for groups without `.io` (`monitoringstacks.monitoring.rhobs`)
and groups that differ from the operator's name
(`telemetrypolicies.extensions.kuadrant.io`).

## Consumed APIs (direct use)

`consumes` (on a component): APIs **directly** used by the component or its
  folded operands — controller client calls and watches, applied/rendered
  resources, webhook and TLS/PKI code, explicit runtime prerequisite probes.
  Exclude: APIs the component itself supplies, core Kubernetes built-ins, APIs
  used only by its dependencies (flattening an operator does not import its
  private consumption), and platform-operator reads projected into the
  component's configuration (e.g. Workbenches' `gatewayDomain` is copied from
  GatewayConfig by the platform handler — that is not Workbenches consuming
  GatewayConfig).

**Resource APIs are not always literal CRDs.** OpenShift aggregated-API
resources such as `imagestreams.image.openshift.io` and `routes.route.openshift.io`
are external resource APIs served by the platform cluster; consuming one does
not imply that a CustomResourceDefinition object with that name is installed or
that any single operator supplies it. Record such consumption under `consumes`
as-is (the catalog tracks resource identifiers, not CRD objects), but never
claim a provider for them in `provides` without producer evidence. Conversely,
a component that owns a kind (KServe owns `inferenceservices.serving.kserve.io`)
never lists it in its own `consumes`.

Owner boundary: fold child operators and operands into their main component;
retired components (legacy Training Operator, removed WVA), standalone runtime
images, explicit Developer Preview, and non-integrated candidates stay out of
the catalog.

## Output schema

```yaml
platform:
  dependencies:
    - name: <operator>            # multiply-used: 2+ distinct components
      refs:                       # alternative mechanisms — install exactly one
        olm: {id: <subscription>, version: <channel>}
        helm: {id: <chart>, version: <chart-version>}
      provides: [<plural.group>, ...]
accelerators:
  dependencies:
    - name: <operator>            # e.g. nvidia-gpu-operator, nfd
      refs: {...}
      provides: [...]
      requirement: conditional
      when: <gpu-workload condition>
components:
  <component>:
    dependencies:
      - name: <platform-op>       # reference: no refs/provides here
        requirement: required|conditional|optional
        when: <condition>         # required for conditional entries
      - name: <single-user-op>    # inline: defined where it is used
        refs: {...}
        provides: [...]
        requirement: ...
        when: ...
    consumes: [<plural.group>, ...]
```

(Illustrative entry; actual channels/versions come from the studied baseline.)

Rules:

- `platform.dependencies` holds definitions used by **multiple** components;
  single-consumer operators are defined **inline** at their one consumer. A
  platform definition is not mandatory for anyone — the requirement lives on
  each reference.
- `accelerators.dependencies` holds cross-cutting hardware enablement
  (NVIDIA GPU operator + NFD) with workload/hardware conditions applying to
  every component; their own prerequisites stay flat siblings here. Never
  present accelerator stacks as universally required or as covering non-NVIDIA
  hardware without established mechanisms.
- Component blocks have exactly `dependencies` and `consumes`. References
  (platform names) resolve uniquely; inline names never collide with platform
  names, and no operator name is ever inlined under more than one component —
  a repeat means a missed promotion to platform (shared-impact approval
  applies), never a tolerated duplicate.
- Requirements: `required` = needed whenever the component is enabled;
  `conditional` = load-bearing for a selected path — the path fails or is
  unsupported without it; `optional` = the component integrates with the
  operator when present, but its paths still function without it. If absence
  only removes a capability no selected path needs, the entry is `optional`,
  not `conditional`, and the label should be consistent across components for
  the same kind of need. Conditional entries carry a `when`; multiple
  activation paths for the same operator within one component merge into one
  entry whose `when` names each path as a disjunction — never duplicate a
  name within one component's list.
- Three top-level groups only — no `shared`, no schemaVersion, no context
  matrices, no evidence IDs, no per-component mechanism selectors.
- `dependencies.md` mirrors the YAML: Platform / Accelerators / Components
  sections, a short legend (alternatives, channel-vs-chart-version, platform
  definitions not mandatory, accelerator conditions), per-component tables and
  consumes lines, and brief local caveats for real-but-unrepresentable
  prerequisites. No provenance sections, no verification reports, no long gap
  lists — those live in scratch.

## Regression list

Source-fact spot checks worth re-running on every pass (established instances
of the pitfalls above):

- Trainer → job-set (required) and the chart-declared cert-manager on the JobSet
  install path (conditional), while trainer source relies on service CA —
  disagreement preserved, not silently resolved.
- Ray's cert-manager requirement activates only when the rendered manifest set
  contains cert-manager resources — not unconditional on every platform.
- KServe's removed WVA/KEDA path must not resurrect as an active dependency.
- Platform-path bleed: sail-operator (Istio) gates KServe's inference gateway
  on the XKS path; the OpenShift gateway path never requires it. A `when`
  conditioned on one platform's path must not bleed onto the other — and a
  cert-manager requirement conditioned on XKS PKI does not silently become an
  OpenShift requirement just because an OpenShift chart-installed dependency
  path exists (those keep their own path-specific `when`).
- Monitoring → COO → OpenTelemetry chain: the chart declares
  `clusterObservability.dependencies.opentelemetry: true`, so OpenTelemetry
  appears wherever the COO chart-installation path is a condition.
- `gatewayconfigs.services.platform.opendatahub.io` is a product API read by
  the platform operator; it must not appear in any component's `consumes` on
  the strength of the domain projection alone.
- AIHub's catalog consumes ImageStreams via OpenShift's aggregated API —
  `imagestreams.image.openshift.io` belongs in `consumes`, but no operator
  definition `provides` it without producer evidence.
- ClusterLogForwarder is `observability.openshift.io`, not `logging.*`;
  MonitoringStack/ThanosQuerier are `monitoring.rhobs` without `.io`.

## Checks before reporting

One-off Python (PyYAML) with a duplicate-key-rejecting loader:

- document parses; exactly `platform`, `accelerators`, `components`
- platform references resolve uniquely and carry no refs/provides; inline
  entries carry refs+provides; no inline name collides with a platform name
- no operator name is inlined under more than one component — if it is, that
  is a missed promotion to platform: promote it (shared-impact approval
  applies per the SKILL.md gate), never leave it duplicated inline
- every `provides`/`consumes` list is sorted, unique, matches
  `^[a-z][a-z0-9-]*\.[a-z0-9.-]+$`
- conditional entries all carry `when`; requirement values in the allowed set;
  requirement labels consistent across components for the same kind of need
  (a same-shape need labeled `optional` in one place and `conditional` in
  another is a finding to resolve, not a variant to keep)
- YAML/Markdown parity per definition and per component (refs, provides,
  requirement, when, consumes), verified item-by-item against the Markdown
  tables, not by substring search
- selected updates: git-diff unselected components against the baseline — only
  approved shared/accelerator changes appear

Re-run the semantic spot checks from the regression list against source facts;
a YAML lint pass is not semantic completeness. Report changed
components/definitions/APIs and remaining unknowns briefly; keep the long
evidence trail in ignored scratch.
