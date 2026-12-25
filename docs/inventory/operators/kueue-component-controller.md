---
kind: operator
name: kueue-component-controller
role: in-tree
module: kueue
---

# Kueue in-tree component controller

Source snapshot on 2026-12-11. The chart conditions in the [module record](../modules/kueue.yaml) cover a separate baseline.

The [operator record](kueue-component-controller.yaml) describes the in-tree handler.
The DSC field `spec.components.kueue.autoCreateQueues` defaults to false.

**Platform operator code:** `internal/controller/components/kueue` (runlevel 31 with the serving stack).

## Identity and correction to a common assumption

The `Kueue` component CR (`components.platform.opendatahub.io/v1alpha1`, singleton `default-kueue`) is the only in-tree component left — and the platform operator **never deploys Kueue controller images**. It renders no manifests at all (`rr.Manifests` stays empty; Kueue is absent from `manifests-config.yaml`); it is a *gate + config projection* in front of the **externally installed** Red Hat `kueue-operator` (detected via OLM v0 OperatorCondition or OLMv1 ClusterExtension). **`Managed` is not supported** — a precondition rejects it; only `Unmanaged` works, and the shipped sample defaults to `Removed`.

## Platform data consumed/produced

- Consumes DSC `spec.components.kueue` (`autoCreateQueues`, default queue names), the applications namespace, the **`kueue-manager-config` ConfigMap** (key `controller_manager_config.yaml` — created by other components, e.g. DSP, never by this repo), the **`Auth` service CR** (`spec.adminGroups` → `kueue-admin-rolebinding` ClusterRoleBinding), node allocatable CPU/memory/GPU, namespaces labeled `kueue.openshift.io/managed`, and the installed Kueue CRD version (v1beta1/v1beta2 discriminated).
- Produces: the external operator's **`Kueue CR (cluster, kueue.openshift.io)`** translated from the ConfigMap (integrations incl. Pod/Deployment/RayJob/JobSet/TrainJob/LeaderWorkerSet/SparkApplication with version gates, gang scheduling, fair-sharing preemption), all annotated `ManagedByODHOperator: false` so the platform never claims the external operator's resources; optional default ResourceFlavors/ClusterQueue/LocalQueues; DSC status.

## Install flow

```mermaid
flowchart TD
    DSC["DSC spec.components.kueue, Unmanaged only"] --> CK{"external kueue-operator installed?<br/>OLM OperatorCondition or ClusterExtension"}
    CK -->|"no"| STOP["stop, KueueOperatorNotInstalled"]
    CK -->|"yes"| TR["translate kueue-manager-config ConfigMap<br/>into external Kueue CR cluster,<br/>integrations with version gates,<br/>ManagedByODHOperator false"]
    TR --> AQ{"spec.autoCreateQueues?"}
    AQ -->|"true"| QES["default ResourceFlavors + ClusterQueue sized<br/>to node allocatable + LocalQueue per kueue-managed ns"]
    AQ -->|"false"| RBK
    TR --> RBK["kueue-admin-rolebinding from Auth adminGroups<br/>+ batch-user ClusterRole label"]
    RBK --> MONI["watch external Kueue CR + operator condition<br/>for Degraded, report DependenciesAvailable"]
```

## Dependencies

- **Hard:** the **external** Red Hat kueue-operator (OLM/ClusterExtension, `openshift-kueue-operator`) — `Managed` unsupported, `Unmanaged` requires it installed; its `Kueue` CR (`cluster, kueue.openshift.io`) is both output and health-watch target.
- **Sibling:** the `kueue-manager-config` ConfigMap — created by **DSP**, not by this component; the `Auth` service CR (adminGroups); namespaces labeled `kueue.openshift.io/managed`.
- **Consumers (reverse):** trainer/ray/spark workloads dispatch through Kueue per the platform-side pairing; TrustyAI JobMgr and EvalHub bind to Kueue Workloads; odh-observability attributes GPU hours per Kueue queue.
- **Platform:** node allocatable for queue sizing; Kueue CRD version discrimination (v1beta1/v1beta2).

## Duty classification

Continuous but lightweight: reacts to namespace labels, the Auth CR, queue-CR and operator-condition changes. The heavy continuous scheduling duty belongs to the external operator. **No operand duty, no CRD ownership, no images** — for the migration this is the cleanest shape in the product: pure configuration against a foreign controller.

*(Vestigial finding: the embedded kueue PrometheusRules (`kueue/monitoring/kueue-prometheusrules.tmpl.yaml`) are dead content on `main` — nothing consumes `ComponentRulesFS` since the monitoring service moved out-of-tree.)*

## Migration implication

The review proposed chart packaging because the component projects configuration onto the externally installed Kueue operator and deploys no images itself, so the projected config and default queues render from the installer's plan-time aggregation of the pipelines-computed input, and the Auth-derived admin binding moves to the auth service's projections. One continuous reaction stays unplaced: with `autoCreateQueues`, the component watches namespaces labeled `kueue.openshift.io/managed` and creates their LocalQueues, so a plan-time render cannot serve namespaces enrolled after installation. A continuous owner takes that reaction, or the enrollment workflow explicitly reruns the installer, or the changed queue-creation workflow is accepted and recorded; the auth-service binding does not cover it. The wrapper is transition-phase, not a permanent fixture: it is slated for removal once that condition is met, and the proposal deliberately invests no further in kueue-specific machinery beyond that handoff.
