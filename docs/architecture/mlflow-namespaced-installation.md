---
title: MLflow Current State and Namespaced Installation Deep Dive
status: draft
date: 2026-12-15
role: component architecture analysis
---

# MLflow current state and namespaced installation deep dive

## Decision summary

The current RHAI MLflow installation cannot honestly be modeled as a multi-instance, namespace-scoped feature-bundle implementation without changing its supported controller and integration contracts. Its primary `MLflow` custom resource is cluster-scoped and constrained to the singleton name `mlflow`; the module API is also cluster-scoped; the operator and runtime use shared cluster RBAC; and several consumers discover the service through the custom-resource status contract.

The MLflow server itself does not require that model. Upstream MLflow now publishes an official OCI Helm chart that installs one release into one namespace, creates no MLflow CRD or controller, keeps cluster RBAC disabled unless non-empty rules are supplied, and supports namespaced service, storage, ingress, network policy, garbage collection, and optional monitoring resources. That makes a namespace-scoped RHAI installation feasible, but only after the RHAI-specific status, authentication, routing, rotation, migration, and consumer-discovery duties have explicit replacement owners.

The proposed target is therefore:

- **Experiment tracking** is a reusable, named-instance feature bundle within an RHAI product release.
- Each named instance owns an independently targetable namespace-scoped MLflow deployment and has its own deployer identity, endpoint, metadata store, artifact root, credentials, lifecycle journal, and support evidence.
- The desired chart-only path has no MLflow deployment CRD and no MLflow deployment controller.
- Customer-owned database, object-storage, gateway, certificate, identity, and monitoring providers remain outside the instance lifecycle. Product-side bindings are explicit.
- A cluster-scoped integration is allowed only as a separately declared shared provider or managed unit. Its presence does not make the feature bundle or each MLflow instance cluster-scoped.
- Upgrading one instance is an independent lifecycle operation, but the complete resulting graph remains supported only when one immutable product release qualifies that instance version alongside every retained peer and shared provider.

This document is analysis for a later decision and implementation plan. It does not by itself deprecate the current MLflow APIs or authorize migration.

## Evidence reviewed

The current-state analysis uses the repository's [module-operator inventory](module-operator-inventory.md#module-mlflowoperator) and the following pinned sources:

- OpenDataHub MLflow Operator [architecture at `d782d64`](https://github.com/opendatahub-io/mlflow-operator/blob/d782d6483b63c49f2f84c593cb950f892f3a9061/ARCHITECTURE.md), including the cluster-scoped singleton input, platform routing, namespace RBAC controller, and runtime/controller ownership split.
- OpenDataHub MLflow [CRD at `d782d64`](https://github.com/opendatahub-io/mlflow-operator/blob/d782d6483b63c49f2f84c593cb950f892f3a9061/config/crd/bases/mlflow.opendatahub.io_mlflows.yaml), which declares `scope: Cluster` and validates `metadata.name == 'mlflow'`.
- Upstream MLflow [Helm chart at `d30e797`](https://github.com/mlflow/mlflow/tree/d30e7976eec2a2634499b23b0441ce8ec7da1163/charts), whose chart version and application version are both `3.18.1` at that revision.
- Upstream chart [values](https://github.com/mlflow/mlflow/blob/d30e7976eec2a2634499b23b0441ce8ec7da1163/charts/values.yaml) and [RBAC template](https://github.com/mlflow/mlflow/blob/d30e7976eec2a2634499b23b0441ce8ec7da1163/charts/templates/rbac.yaml), which default both namespace and cluster rule lists to empty and render cluster RBAC only when explicitly configured.
- Upstream [Kubernetes Helm deployment guide](https://github.com/mlflow/mlflow/blob/d30e7976eec2a2634499b23b0441ce8ec7da1163/docs/docs/self-hosting/kubernetes-helm.mdx), [tracking-server architecture](https://github.com/mlflow/mlflow/blob/d30e7976eec2a2634499b23b0441ce8ec7da1163/docs/docs/self-hosting/architecture/tracking-server.mdx), [Kubernetes client authentication](https://github.com/mlflow/mlflow/blob/d30e7976eec2a2634499b23b0441ce8ec7da1163/docs/docs/self-hosting/security/kubernetes.mdx), and [workspace configuration](https://github.com/mlflow/mlflow/blob/d30e7976eec2a2634499b23b0441ce8ec7da1163/docs/docs/self-hosting/workspaces/configuration.mdx).

The pinned evidence matters because upstream capabilities are changing quickly. Product qualification must select an exact component release and executable chart manifest digest rather than treating the upstream default branch as installable metadata.

## Current RHAI model

### Lifecycle topology

The supported deployment is one shared MLflow service:

```text
DataScienceCluster
  └─ MLflowOperator module CR (cluster-scoped singleton)
       └─ mlflow-operator Deployment and cluster RBAC
            └─ MLflow CR named mlflow (cluster-scoped singleton)
                 ├─ MLflow tracking Deployment and Service
                 ├─ optional artifact Deployment and Service
                 ├─ PVC or external metadata and artifact stores
                 ├─ ServiceAccounts, ClusterRoles, and bindings
                 ├─ HTTPRoutes, TLS, NetworkPolicy, and ServiceMonitor
                 └─ status.url, status.artifactsUrl, status.address.url
```

The operator embeds a Helm chart, but the Helm templates are an implementation detail behind the cluster-scoped API. They do not make the installed service a native Helm release or an independently addressable namespace-scoped unit.

### Why the current model is cluster-scoped

Several independent constraints reinforce the singleton topology:

1. The `MLflow` CRD is cluster-scoped and rejects every name except `mlflow`.
2. The `MLflowOperator` module CR is a cluster-scoped singleton that gates the domain reconciler.
3. The operator owns cluster-wide API, RBAC, ConsoleLink, and Gateway integration resources.
4. The MLflow runtime's Kubernetes workspace and authorization integration reads cluster state and relies on shared cluster roles.
5. The namespace RBAC controller watches labeled Namespaces and the platform Auth CR, then continuously reconciles RoleBindings across those namespaces.
6. Downstream consumers use `MLflow` CR status or the singleton service convention to discover the tracking endpoint.

Installing the operator twice in two namespaces would not fix these constraints. Both installations would still compete for the same CRD, singleton custom-resource name, cluster roles, shared integration objects, and status contract.

### Duties that the controller owns today

Removing the CRD and controller changes more than packaging. The current implementation owns or coordinates:

- rendering and repairing the tracking and optional artifact deployments;
- status conditions and endpoint publication;
- database migration with workload quiescence and restoration;
- Secret, ConfigMap, and CA-change detection that triggers workload rollout;
- platform Gateway API routes, compatibility rewrites, and ConsoleLink;
- OpenShift service certificates and non-OpenShift TLS inputs;
- Kubernetes-aware authentication, workspace selection, and cluster RBAC;
- namespace-label and Auth-driven RoleBinding reconciliation;
- garbage collection, trace archival, storage constraints, NetworkPolicy, and monitoring integration.

The architecture may replace a finite duty with chart output or an installer stage. A continuous duty needs a runtime owner, and an externally consumed API or status field needs a compatible replacement and migration. Calling the operator “thin” does not remove those obligations.

## How it must be modeled today

Until the current contracts change, the RHAI product metadata should model Experiment tracking as a one-time selection, not a named-instance bundle:

| Managed unit | Scope | Cardinality | Lifecycle owner |
| --- | --- | --- | --- |
| MLflow module API and controller | Cluster | Singleton | Current RHAI/ODH installation chain |
| MLflow deployment CR and shared integration contract | Cluster | Singleton, fixed identity | MLflow Operator |
| Tracking and artifact workloads | Namespace | One rendered operand set for the singleton CR | MLflow Operator |
| Namespace workspace bindings | Namespace resources selected by cluster-wide policy | Multiple targets, one shared reconciler | Namespace RBAC controller |
| Database, artifact storage, Gateway, certificate, identity, and monitoring providers | Provider-specific | Shared or dedicated as declared | Customer or explicit provider owner |

The feature bundle may contain units at different scopes, but the current singleton contract means the product can support only one selected Experiment tracking outcome. Advertising `bundleInstances` or independent per-instance upgrades against this graph would create an API promise the controller cannot satisfy.

## What upstream MLflow changes

### The tracking server is independently deployable

The upstream chart renders ordinary namespace-scoped workload resources from a Helm release. Its default service account does not automount a token. Namespace `Role` and `RoleBinding` objects appear only when namespace rules are supplied; `ClusterRole` and `ClusterRoleBinding` objects appear only when cluster rules are supplied. The chart does not install an MLflow deployment CRD or controller.

A production-oriented instance can use:

- a Deployment and Service in the instance namespace;
- a distinct external SQL database or schema for metadata;
- a distinct object-storage prefix and credentials for artifacts;
- an existing TLS Secret and customer-owned Ingress or Gateway integration;
- a namespaced garbage-collection CronJob and NetworkPolicy;
- an optional ServiceMonitor only when the customer provides that API.

This is sufficient to run multiple isolated Helm releases in different namespaces, including different MLflow versions, provided their shared providers and product integrations qualify the combination.

### Upstream workspaces are not multiple installations

MLflow workspaces partition experiments, models, prompts, artifacts, and permissions inside one server and its backing stores. Kubernetes-namespaced client authentication can supply a workspace header derived from the caller namespace. That is useful tenancy, but it does not provide separate Helm release identities, server versions, upgrade boundaries, databases, endpoints, or rollback decisions.

The product may offer either one shared instance with workspaces or multiple named installations. Those are different supported topologies and must not share one ambiguous “namespace-scoped” label.

### Cluster-scoped dependencies do not defeat named instances

An instance that uses customer-owned Gateway API, an ingress controller, a certificate provider, the Prometheus Operator, External Secrets Operator, or a shared Kubernetes authorization contract still has a namespace-scoped MLflow lifecycle unit. The cluster capability remains a separately owned provider. Several instances may reuse it when the product release qualifies their exact requirements.

If RHAI keeps Kubernetes workspace authorization that requires shared cluster roles or namespace discovery, the bundle can still support named instances, but that integration becomes an explicit cluster-scoped shared unit. Its owner, version, consumers, field ownership, and removal policy must be recorded independently of every MLflow server instance.

## Desired RHAI model

### Feature-bundle contract

The desired Experiment tracking declaration has `instantiation: named`. Its public selector is installation ID, bundle ID, and instance name. For example:

```yaml
bundleInstances:
  experiment-tracking:
    research:
      namespace: mlflow-research
    regulated:
      namespace: mlflow-regulated
```

Each entry resolves to an independently targetable namespace-scoped unit with:

- a stable native Helm release or independently reconcilable GitOps application identity;
- an exact MLflow component release and chart/image manifest digests;
- an endpoint and product-side integration binding unique to the instance;
- a separate metadata database or schema and artifact root;
- Secret references, backup and restore policy, retention, and deletion classification;
- lifecycle stages for schema migration, verification, rollback, and cleanup;
- live health and customer-workload evidence without an MLflow deployment CR.

Resource names, Services, routes, databases, artifact paths, CronJobs, monitoring objects, field managers, and selectors must derive from the instance identity. No fixed `mlflow` object may collide across instances.

### Qualified integration modes

At least two shapes are possible, and the product release must select rather than blur them:

1. **Namespace-contained instance.** The server uses MLflow-native authentication or a customer-owned proxy, a namespace-scoped service account, external SQL and object storage, and customer-owned ingress/certificates. Upstream chart cluster RBAC stays empty. This is the cleanest proof that the server lifecycle is namespace-scoped.
2. **Kubernetes-integrated instance.** The server uses the RHAI Kubernetes authentication and workspace contracts. Any shared cluster roles, workspace discovery, or namespace policy become separately declared cluster-scoped units or providers. The product must prove that their naming, authorization decisions, and routing distinguish multiple MLflow instances.

The first implementation should prove the namespace-contained shape before adding shared cluster integration. Otherwise the new design can accidentally preserve the singleton through a different API.

### Replacement ownership map

| Current duty | Desired owner |
| --- | --- |
| Render and reconcile steady-state workload | Native Helm release or customer GitOps application per instance |
| Component and product compatibility | Parent product release, variant manifest, and promotion record |
| Endpoint discovery for customers and sibling components | Installation record plus explicit instance binding or configuration reference |
| Health and version status | Live Helm or GitOps state, Deployment/Service health, MLflow `/health`, and a real tracking probe |
| Database schema migration | Digest-pinned finite installer stage per instance with quiescence and rollback evidence |
| Gateway, DNS, and certificate lifecycle | Customer-owned providers; `rhai` renders or applies only the product-side binding |
| Secret and CA rotation | Secret provider plus a declared reload mechanism; use a scoped companion only if projected updates or provider-native rollout cannot meet the duty |
| Namespace access policy | MLflow-native authorization, customer identity integration, or one separately qualified shared RHAI provider |
| Console and dashboard discovery | Product UI reads the installation/integration contract, not the singleton MLflow CR |
| Garbage collection and trace archival | Namespaced CronJobs from the qualified instance chart |
| Diagnostics | Instance-scoped status, doctor, must-gather, and support-bundle collectors |

Consumers that currently list `MLflow` CRs or read `status.address.url` must move to an explicit instance selector and endpoint reference. A product with two instances cannot preserve an unqualified “the MLflow endpoint” lookup.

## Independent upgrade within the product boundary

Suppose a product installation contains `research` and `regulated` instances. The installed product release qualifies:

- `research` on MLflow component release A;
- `regulated` on component release A;
- the shared database, object-storage, gateway, and identity provider contracts;
- the coexistence of both instance deployment profiles.

To upgrade only `research` to component release B, publish a new product z-stream that qualifies the complete resulting graph: `research` at B, `regulated` retained at A, and the unchanged shared providers. The plan targets only `experiment-tracking/research`, but its preflight checks the whole product support boundary.

The operation uses only the `research` deployer and data stores, runs its schema and workload checks, and records peer non-mutation evidence. The `regulated` Helm revision or GitOps sync identity, pods, endpoint, database, artifact root, and managed fields must not change. Commit updates the product installation record to the newly qualified mixed-version graph. If release B requires a shared API or provider version that A cannot use, the resolver blocks the isolated upgrade or plans the larger qualified closure.

Independent lifecycle does not mean independent support. Component release B is not eligible merely because upstream published it.

## Migration from the current singleton

The first supported migration maps the existing shared service to one named target instance; it does not split historical data into several instances automatically.

1. Inventory the source CR, status consumers, routes, certificates, RBAC, database, artifact locations, PVCs, Secrets, CA inputs, CronJobs, and current owners.
2. Resolve a target instance identity and render the exact chart, integration bindings, and finite database-migration stages.
3. Prepare the target manager without creating a second active database writer or changing the stable endpoint.
4. Fence and quiesce the source controller and workloads, run any required schema migration once, then transfer the declared resources and fields to the target Helm release or GitOps application.
5. Verify the MLflow health endpoint and a real client flow that creates an experiment, logs parameters, metrics, and an artifact, and reads them back through the stable endpoint.
6. Before commit, rollback must restore the pinned operator and singleton CR as manager, restore its status contract and integration declarations, and prove it reconciles a controlled change while the client probe still passes.
7. At commit, update each migrated consumer to the explicit instance endpoint contract. Remove the CRD, operator, or shared RBAC only in post-commit cleanup after no remaining consumer or stored resource requires it.

A second named instance is then a fresh namespace-scoped installation. Moving or copying experiments between instances is a separate data-migration product feature with its own ownership, audit, and rollback requirements.

## Qualification plan

The design is ready for a decision only after a prototype proves:

1. Two named instances install into different namespaces with separate deployer identities, endpoints, databases or schemas, artifact roots, credentials, and support evidence.
2. The namespace-contained mode renders no MLflow CRD, controller, ClusterRole, ClusterRoleBinding, ConsoleLink, Route, SCC, or OLM resource.
3. Both direct and GitOps paths reach the same normalized qualified state while retaining their deployer-specific identity and ownership.
4. Each instance passes an authenticated create/log/read artifact workflow after the installer exits.
5. One instance upgrades and rolls back without changing the peer's Helm revision or GitOps sync identity, pods, data, endpoint, or managed fields.
6. Removing one instance retains shared providers and the peer; removing the final consumer follows the provider's declared policy.
7. Database migration, Secret and CA rotation, garbage collection, backup and restore, and endpoint certificate rotation have named owners and failure tests.
8. A current singleton migrates to one named instance with continuous client evidence and proven source reconciliation after pre-commit rollback.
9. OpenShift and at least one qualified non-OpenShift Kubernetes lane pass restricted admission, storage, ingress, and workload tests.
10. Status, doctor, and support bundles select an instance unambiguously and do not expose database, object-storage, or authentication credentials.

## Open decisions

- Whether RHAI adopts the upstream chart directly, contributes missing product requirements upstream, or publishes a thin downstream chart whose divergence and update policy are explicit.
- Which authentication mode is the first supported namespace-contained profile and how existing Kubernetes workspace permissions migrate.
- Whether endpoint discovery is a generated ConfigMap/Secret reference, a product integration API, or another versioned contract that does not recreate a privileged assembly controller.
- What mechanism reacts to database credential and CA rotation when an application restart is required.
- Which current consumers can accept an explicit instance selector and which need a compatibility adapter during migration.
- Whether one shared MLflow instance with upstream workspaces remains a separate supported topology alongside multiple named installations.

## Recommendation

Prototype the upstream chart as a namespace-contained Experiment tracking instance with external PostgreSQL and object storage, cluster RBAC disabled, customer-owned ingress and certificates, and no MLflow CRD. In parallel, inventory and replace every consumer of the singleton status contract. Do not claim multi-instance support through the existing CRD/controller, and do not retain that controller solely to deploy a chart that upstream Helm can manage directly.
