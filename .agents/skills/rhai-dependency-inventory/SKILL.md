---
name: rhai-dependency-inventory
description: "Use when building, refreshing, updating, or migrating a RHAI dependency inventory (docs/inventory/ by default), or answering read-only who-depends, requires, provides, or consumes-what questions: trace module composition, operator prerequisites, webhooks, related images (RELATED_IMAGE_*), and provided/consumed APIs from odh-gitops charts, ADRs, and component sources at a chosen ref. Not for package/SBOM audits, cluster installs or diagnostics, installer code, or authoring other skills."
---

# RHAI dependency inventory

Start with the [inventory](../../../docs/inventory/README.md). These are research
snapshots. Keep install decisions and release qualification separate.

## Answer a question

Use filenames to narrow the search before reading records. From `docs/inventory/`:

- Read `modules/<id>.yaml` for effective prerequisites, direct API use,
  webhook routes and image inputs. Follow only the needed `dependencies/<id>.yaml`.
- Glob `components/*/<name>.yaml` to find an owner. List `components/<id>/`
  for one module's composition. Combine child `provides` with `managementAPIs`
  only when asked for the module's full API set.
- Search `operators/*.yaml` for `^module: <id>$`. Use `role: module` or `role: in-tree`
  for integration and `role: operand` for individual controllers where documented.
  Open the adjacent Markdown file for detailed evidence.
  Match a legacy name against DSC fields or handler paths.
- For reverse lookups, search YAML for the exact provider key or API, then
  verify the matching field. Distinguish consumption, prerequisites and
  webhook interception. Report applicable conditions, coverage and source
  boundaries. Avoid inferring dependency paths from a flat closure.

Read-only queries never authorize edits. For missing facts, verify against the
same baseline and distinguish recorded facts from source-confirmed details.

## Build or refresh

1. Confirm the selected scope and source baseline. Read the relevant kind
   guides and schemas and the [research guide](references/inventory-guide.md).
   Capture the affected records first. Use ignored scratch for raw evidence.
2. Trace the selected modules, children and providers through active source
   paths. Preserve established facts when evidence is incomplete. Report
   gaps using coverage and short notes. Keep different snapshots distinct.
3. Edit only requested YAML records in the inventory or explicit destination.
   Check all consumers before changing a shared definition. Seek approval
   for changes outside the selected scope. Preserve unrelated records,
   source pins and assessments. Keep the guides free of record mirrors.
4. Run `uv run .github/scripts/validate-repo-data.py` from the repository root.
   Check source regressions and report changed facts, gaps and affected users.

Do not modify reference checkouts, clusters or registries. Never automatically
stage, commit, push or publish. Route package audits, deployment tasks and
operator replacement assessments to their respective workflows.
