# Inventory guide: sources, schema, and pitfalls

Use the [inventory guide](../../../../docs/inventory/README.md) for lookup paths.
Each kind's schema defines its record format. Use this guide for source research.

## Source research

Resolve sources at one explicit, immutable baseline; ask which release/refs to
study when unspecified. Never mix version lines or substitute a component
branch HEAD for an integrated pin. Record in scratch which commit produced
each fact; keep baseline notes with the relevant records.

Five source categories, none of them privileged — conflicts are recorded, not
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
   scope, and date. A Draft ADR is not accepted support policy. The catalog records
   requirements, not installation authority.
3. **architecture-context**: versioned component indexes, maps, generated
   summaries, and active overlays. A repository/image/index entry is a lead,
   not proof of product integration or support; observed code outranks both.
4. **Component and operator sources**: the deploying operator's
   `manifests-config.yaml` (`components`, `componentCharts`, `ccmCharts`; pick
   the intended `rhoai`/`odh` block explicitly) with its `branch@SHA` pins and
   `sourcePath`. **Composition evidence** lives in each module repository's
   reconciler — the resources it renders per submodule/management-state gate
   (`initialize`, `components.go` registry tables, manifest-info structures) —
   not in image lists or directory names alone. **API definitions** live in
   CRD packages (`config/crd`, `api/`, `crds/`, chart `crds/`) — the module's
   own wrapper CRD plus each functional child's installed definitions.
   Webhook evidence lives in code (admission registration, handler packages,
   CEL in ValidatingAdmissionPolicies) as much as in YAML. Image-consumption
   evidence lives in module handler config (`ControllerImage`,
   `RelatedImages`, dynamic `os.Getenv`), chart/Kustomize templates,
   image-parameter maps and operand manifests. Discover the roster from
   module registrations, never from today's catalog — nothing in it is an
   allowlist.
5. **Release/build configuration**: `manifests-config.yaml` `imageOverrides`
   and the pinned Build-Config (CSV deployment env/relatedImages, Helm
   payload values) resolve `RELATED_IMAGE_*` values. A list entry is a lead,
   not consumption proof, and an absent entry is not non-consumption.
   `component-params-env.yaml`-style files distinguish known-missing
   mappings, platform-only variables and metadata variables.

## Frozen-source discipline

Read clean, verified checkouts or committed blobs at the recorded commit.
Acquire missing sources read-only at their exact immutable ref per your
environment's checkout conventions; never modify, refresh or fork a reference
source, and never substitute a digest for a Git revision. Composition,
webhooks and images must be evidenced from the **selected install path at the
same baseline**: an unselected overlay, a registered-but-unrouted handler, a
test/sample fixture, or a variable forwarded only on an unselected platform is
not active on the studied path. A dormant entry in a components registry is
not integration — follow its `enabled` gate and cleanup code; a leftover
prefetched directory is not a live child.

## What counts as a dependency

External **operator prerequisites and installable API packages** of the kinds
the catalog represents — not language libraries, Go imports, databases, PVCs,
identity services, or internal deployment machinery. Runtime services with no
installable operator supplier stay out with a short note.

**Flat transitive closure.** Prerequisites of prerequisites appear as
siblings. Conditions propagate: a child of a conditional parent is active only
on the selected parent path — keep the parent's condition on the child, never
promote it to unconditional. One-mechanism prerequisites keep that mechanism
named in their `when`. Cycles: do not revisit a node already active on the
current route. Chart-declared dependency paths are real edges, but chart
defaults are not runtime requirements — record code/chart disagreements
instead of picking a winner.

**Install refs.** One logical name per operator. `refs.olm.id` = Subscription
name, `refs.olm.channel` = channel; `refs.helm.id` = chart name,
`refs.helm.version` = chart `version` (never `appVersion`, never an image
tag). Unknown values are `null`; no ref entry without an established
mechanism. Shared definitions list the union of their mechanisms; references
select any offered mechanism without per-module selectors.

## Module composition

List functional children under `components/<module>/`. A functional component is a controller,
operator or service family the module renders and activates — grouped by
function, not by pod: one child per functional unit; tightly coupled helper
deployments of one unit (init containers, sidecars, metrics proxies) fold
into that unit and are never separate children. Runtimes and standalone
images are not children; they are already recorded as image inputs.

- A module's own control-plane wrapper is **not** a compulsory artificial
  child. Record wrapper APIs in `managementAPIs`. In-tree integrations
  can have no child records.
- External prerequisite operators never become owned children, no matter
  which chart installs them or which module applies their CRs. Retired,
  Developer-Preview and non-integrated paths stay out.
- Use a stable kebab-case filename within the module. Record purpose,
  supplied APIs, coverage and any activation gate, including defaults
  and teardown windows. Use `provides: []` for a service with no APIs.
- Component enablement does not equal API lifetime: CRDs retained after a
  controller is `Removed` (or through a teardown grace window) are noted so
  the aggregate is not read as "always installable" by default.

## Provided APIs (supplier evidence, two levels)

All API lists use exact resource identifiers — `plural.group`, versionless,
sorted, unique — whether provided or consumed. `provides` on a **child**
lists the Kubernetes APIs that child actually defines/owns on an integrated
supply path. Derive the aggregate as the sorted union of child API names
and the module's evidenced `managementAPIs`. Never store a second copy.

Ownership discipline (same as ever, now applied per child):

- Producer evidence: the child's own CRD definitions (or an explicit producer
  statement), installed from a selected path. Applying someone else's CRs —
  external operator CRs, upstream APIs consumed by rendering — is **not**
  supply. Vendored copies of partner/upstream CRDs count only when the module
  itself installs and operates them as its own operand's interface on the
  selected path; a bundled-but-unreachable CRD is not an integrated API.
- Include the full owned set across conditional paths (a default-`Removed`
  child's APIs still appear in the aggregate, qualified by the child's
  `when`), not just APIs already visible in some other list.
- Exclude core built-ins, and APIs owned by prerequisite operators (they
  appear in that dependency's `provides`).
- Exact `metadata.name` plurals: never assign a whole group from one Kind;
  watch for group spellings (`monitoring.rhobs`, `trainer.kubeflow.org`).
- An API the module merely **consumes** (records in `consumes`), or that its
  webhooks merely **intercept** or are **targeted** by, never lands in
  `provides` on that strength, and a parent-child pair is one supplier.

`consumes` (module level) keeps its prior meaning: external APIs directly
used by the module or its folded operands — controller client calls, applied
resources, webhook/TLS code, explicit probes — excluding self-owned APIs,
built-ins, APIs used only by dependencies, and platform-projected values.

## Compact webhooks

Webhook records are the module's interception surface, in the same resource
notation as the API lists. Scope, routing and ownership disciplines are
unchanged (active routing required; component-specific functions hosted in
the product operator are attributed to their module; moved handlers follow
the active owner; API-server ValidatingAdmissionPolicies are not webhooks;
names/endpoints/TLS/failure policy are never catalog facts). Distinct
behaviors sharing an identical type+intercepts+targets triple merge into one
record; records whose triples differ stay separate.

Record shape (exact keys):

```yaml
webhooks:
  - type: mutating            # mutating | validating | conversion
    intercepts:
    - notebooks.demo.io
    targets:
    - notebooks.demo.io
    description: Apply the selected profile's resource settings to the request.
```

- `intercepts` and `targets` are sorted, unique lists of `resource.group`
  identifiers, or the record-level `null` (unavailable/unresolved) or `[]`
  (inspected, none — rare). Core resources are unqualified plurals: `pods`,
  `secrets`, `namespaces`, `configmaps`.
- **`intercepts` names the routed admission resource, projected per-rule then
  unioned.** Preserve literal subresources (`captures/status.serving.kserve.io`,
  `pods/status`) and wildcards (`"*/scale.*"`, quoted in YAML). Never
  cross-multiply groups of one rule with resources of another.

- **`targets` names the delivered/handler-side object resources** — what the
  admission server hands to the webhook, resolved from producer
  definitions/scheme evidence, never by singularizing or pluralizing a rule
  resource. An `apps` `deployments/scale` rule intercepts
  `deployments/scale.apps` and targets `scales.autoscaling`; a pod mutator
  lists `pods` in both fields. Conversion records carry the CRD's resource in
  both lists.
- `description` is one short source-derived sentence about what the webhook
  is/does ("Patch predictor pods of an InferenceService from the serving
  configuration."), with no verb/version enumeration, selector reproduction
  or condition lists in the sentence. Supporting reads, gates, selectors,
  narrower-than-obvious exceptions (grandfathered updates, retry-only paths)
  and detailed effects stay in scratch evidence. `description` may be `null`
  when the handler source is unavailable.
- Records with an identical type+intercepts+targets triple merge into one
  with a merged one-sentence description; proven-equivalent API-version
  variants collapse into the same identifiers. Do not merge records whose
  type, intercepts or targets differ, and do not merge variants of unproven
  equivalence into an invented single record — keep both triples.

- The result is a compact interception surface, **intentionally not a
  deployable admission specification**: versions, operations, matching
  policy, GVK detail, behavior prose, reads and conditions are deliberately
  omitted from publication. When migrating legacy records, keep the old→new
  record correspondence and the raw evidence in scratch to verify nothing
  was dropped or invented.
- Interceptions and targets never silently change `consumes`, dependency
  ownership or install requirements.

## Related images (`RELATED_IMAGE_*` inputs)

Each module's `images` is a flat, sorted, unique list of `RELATED_IMAGE_*`
environment variable **names** — plain strings, block-style sequences, no
image references and no per-entry conditions. Scope = variables the module's
controller, operands or runtimes actually consume on the selected path
(module `ControllerImage`/`RelatedImages`/env forwarding, image-parameter
maps, chart defaults, dynamic `os.Getenv`, runtime-image templates); a
central list entry alone is a lead, not consumption proof. Exclude
`*_UPSTREAM_VERSION` metadata, test-only, retired, Developer-Preview and
platform-only variables; shared variables repeat under every consuming
module. Resolved references, per-variable conditions and conflict analysis
are research evidence kept in scratch — values are never published, so no
`null`/unset distinction exists in the catalog, and `coverage.images`
qualifies only consumer-list discovery.

## Research coverage

Every module carries four coverage fields; every child carries
`coverage.provides`. Values: `complete` (all applicable discovery paths and
required sources examined), `partial` (known records exist but a required
source/path remains unchecked), `unknown` (no adequate source coverage).

Discipline (unchanged mechanics, new fields):

- Use lists for API, webhook and image collections and a map for dependencies. Established records
  survive partial/known coverage; `[]` with complete means examined absence;
  `[]` with partial/unknown claims nothing.
- `components` covers functional-child discovery; `provides` covers the
  child-ownership and management-API research behind the aggregate. Module
  `provides` coverage is **complete** only when membership, child-API and
  management-API research are all complete — a mechanically consistent union
  of incomplete parts never upgrades it. A child with verified "supplies no
  API" can be `provides: []` / complete.
- API-definition coverage is distinct from webhook-handler coverage: complete
  producer CRD evidence coexists with partial webhook research, and removing
  published detail never upgrades coverage. Non-enumerable wildcard
  intercepts are not coverage gaps when the routed rules are established.

## Updating records

Check the matching schema and compare the selected files against their
baseline. Record each provider once. A change to a shared provider can
affect multiple modules even when only one consumer is under review.

## Read-only dependency and API questions

Read-only questions never authorize edits, migration, publication or
installs. Answer from the relevant records; consult same-baseline
pinned sources only for missing detail, and state when an answer is
catalog-recorded versus source-confirmed. Bound negative answers to the
searched catalog/source scope; coverage fields cover their named areas only
(there is no coverage for "exhaustive consumer audit" — never imply one).

- **Forward requirements** ("what does module X require?"): X's effective
  dependency list with each entry's required/conditional/optional
  classification and every applicable `when` — including alternatives and
  accelerator-level workload/hardware conditions, which are never universal
  mandatory installs. Without a caller-supplied scenario, report the
  conditions rather than silently selecting a profile/platform/hardware
  configuration.
- **Reverse requirements** ("who requires operator O?"): match O against
  module dependency keys and provider definitions. Report each recorded consumer with its own classification and
  conditions; a shared platform definition is not itself consumed by all
  modules. Accelerator entries are cross-cutting and conditional.
- **Providers** ("who provides API A?"): resolve `resource.group` against
  child `provides`, module `managementAPIs` and provider `provides`.
  Report the supplying level. Count each child once.
- **Consumers** ("who consumes A?"): recorded `consumes` is direct external
  use; webhook interception records are a separate fact when relevant — their
  supporting reads are scratch evidence and not a published consumption
  relationship. Composition membership (A child of B) is not
  consumption and not a prerequisite edge.
- **Directness/paths**: dependency lists are flattened effective closure —
  no direct-edge flags, no stored paths, no per-child attribution. Never
  call every listed operator a direct prerequisite, never reconstruct chains
  from sibling order, never assign a module's prerequisite to each of its
  children, and never turn "beta consumes an API alpha supplies" into an
  unconditional install requirement. Stronger claims need same-baseline
  source evidence; if that is unavailable, say so.

## Validation

Check the schema in each kind directory, the repository validator, and
the cases below that apply to the selected scope. Compare unchanged
records with the baseline and report unresolved source conflicts.

## Regression list

Spot checks worth re-running on every pass (established instances):

- Trainer → job-set (required) and the chart-declared cert-manager on the
  JobSet install path (conditional), while trainer source relies on service
  CA — disagreement preserved.
- Ray's cert-manager requirement activates only when the rendered manifest
  set contains cert-manager resources.
- KServe's removed WVA path must not resurrect — neither as a dependency nor
  as a component nor as a child API (`variantautoscalings.llmd.ai` stays out;
  a dormant registry entry with cleanup-only code is not a live child).
- Platform-path bleed: sail-operator gates KServe's inference gateway on XKS
  only; a `when` conditioned on one platform never bleeds to the other.
- Monitoring → COO → OpenTelemetry chain via the chart-declared dependency
  path.
- AI Gateway composition: maas and the ai-gateway-controller share the
  `modelsAsAService` gate (the controller has no independent knob), batch
  gateway and AI Grid have their own states; AI Grid `Removed` keeps its
  CRDs — registered APIs are not "deleted"; `aiguardrails.aigateway.opendatahub.io`
  belongs to the gateway-controller child and RHCL `authpolicies.kuadrant.io`
  remains a dependency API.
- Workbenches: two distinct behaviors both intercept `notebooks.kubeflow.org`
  — profile mutation and connection injection — distinct in scratch evidence,
  and merging into one published record with a sentence naming both effects;
  the profile path's supporting reads (`hardwareprofiles.infrastructure.opendatahub.io`,
  DRA's `resourceclaimtemplates.resource.k8s.io`) and the connection path's
  `secrets` are scratch evidence. Serving profile admission on
  `inferenceservices`/`llminferenceservices` belongs to KServe's
  model-controller, not Workbenches.
- KServe kernel-cache pod hook: intercepts `pods`, targets `pods` (scratch:
  reads configmaps and the kernelcache family in `serving.kserve.io`); the
  status validator intercepts `kernelcachecaptures/status.serving.kserve.io`
  and targets `kernelcachecaptures.serving.kserve.io` (subresource must
  persist in intercepts).
- Monitoring injectors intercept `podmonitors`/`servicemonitors` in both
  `monitoring.coreos.com` and `monitoring.rhobs` groups; the namespace
  opt-in label and not-already-labeled exclusion are scratch evidence.
- Spark's job-namespace selectors are rewritten at deploy time from module
  `jobNamespaces` — the static manifest default is not universal coverage
  (scratch evidence; not published).
- Trainer validation: DRA fields rejected on create and on
  introduction-by-update unless the feature gate is enabled; TrainJobs
  already carrying DRA fields stay updatable (scratch evidence for the
  description sentence).
- Conversions only from real `strategy: Webhook` CRDs (kserve LLMISVC and
  LLMInferenceServiceConfig pairs, MCP `mcpservers.mcp.x-k8s.io`, spark's
  single-version patches stated as such); a "conversion"-named patch that
  only injects a CA annotation creates no record.
- Scale/wildcard projection: scale rule intercepts `deployments/scale.apps`
  with `scales.autoscaling` as its delivered targets; `"*/scale.*"` stays a
  literal quoted intercept; per-rule projection never cross-multiplies groups.
