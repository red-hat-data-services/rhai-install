---
kind: operator
name: ray-module-operator
role: module
module: ray
---

# Ray module operator

The following source notes describe the [operator snapshot](ray-module-operator.yaml) on
2026-12-11. Use the module and component records for the later dependency baseline.

**Repo:** `opendatahub-io/ray-module-operator` @ `main@35ad65b` (fresh clone). Wraps **KubeRay 1.7.1** (fork `opendatahub-io/kuberay`).

## Operator identity

Framework reconciler for the singleton `Ray` CR (`default-ray`); registers a webhook server in the manager only for TLS scaffolding — no module-CR webhook implementation. Deploys the wrapped `kuberay-operator` (`rayclusters`/`rayjobs`/`rayservices`/`raycronjobs`/`rayhistoryservers` CRDs, webhooks, cert-manager cert `kuberay-webhook-server-cert`).

## Platform data consumed

- `APPLICATIONS_NAMESPACE` — **not read at runtime** by the Go binary; the deployed namespace comes from `Ray.Spec.ApplicationsNamespace` (projected by the platform handler; immutable once set). The chart injects `APPLICATION_NAMESPACE` (singular — contract-name mismatch flag) which appears unused.
- `ODH_MODULE_OPERATOR_PLATFORM_TYPE` — not read at runtime; platform flavor is baked at **image build time** (Dockerfile `ODH_PLATFORM_TYPE` arg chooses `opt/manifests/odh` vs `rhoai` manifests).
- `RELATED_IMAGE_ODH_KUBERAY_OPERATOR_CONTROLLER_IMAGE`, `RELATED_IMAGE_ODH_KUBE_RBAC_PROXY_IMAGE` → params rewrite before render; the KubeRay release version in `status.releases` is derived from the image tag (`releases.go:73`).
- Platform ConfigMap `odh-ray-config` — watched and read for `distribution.name/version` + `platformVersion` (drives `status.distribution`; upgrade hook currently a no-op placeholder).
- Cluster reads: OpenShift `APIServer` TLS profile (pod restart on change), SCC presence probe, cert-manager CRD probe. `spec.podMonitor` is projected from DSC `spec.components.ray.podMonitor`.
- **Namespace behavior is the opposite of trainer:** ray **waits** for the platform to project the namespace; with it empty it skips apply (`ApplicationsNamespaceNotProjected`) rather than creating it.

## Installation logic performed

Pipeline: management state → manifests init (KubeRay `openshift` overlay) → params rewrite incl. rewriting the kustomize namespace transformer to the applications namespace → render with forced namespace + `part-of: ray` stamping → set the `RayClusterPodMonitor` feature gate from spec → cert-manager requirement gate → drop OpenShift SCCs on non-OpenShift → create the well-known `ray` ClusterRole binding Ray permissions for Notebook SAs (RHOAIENG-46748) → SSA deploy → `Ready`=AND(ProvisioningSucceeded, DeploymentsAvailable). Deletion: finalizer `platform.opendatahub.io/finalizer`; direct label/ownerRef deletion of operand sets; **CRDs intentionally survive removal**.

## Install flow

```mermaid
flowchart TD
    CR["Ray CR default-ray"] --> NSP{"spec.applicationsNamespace projected?"}
    NSP -->|"empty"| WAIT["skip apply, ApplicationsNamespaceNotProjected"]
    NSP -->|"set"| INIT["manifests init, KubeRay openshift overlay"]
    INIT --> PR["params rewrite: images,<br/>kustomize namespace transformer rewritten"]
    PR --> RN["render, force namespace, part-of ray labels,<br/>RayClusterPodMonitor gate from spec.podMonitor"]
    RN --> CMG{"rendered set needs cert-manager?"}
    CMG -->|"CRDs absent"| FAIL["degraded with cert-manager requirement"]
    CMG -->|"present"| FIL["drop OpenShift SCCs on non-OpenShift"]
    FIL --> NRB["create ray ClusterRole binding Notebook SAs"]
    NRB --> SSA["SSA deploy"]
    SSA --> OPS["kuberay-operator + webhooks + Ray CRDs,<br/>kube-rbac-proxy sidecar, feature gates"]
    OPS --> ST["Ready = ProvisioningSucceeded AND DeploymentsAvailable"]
```

## Dependencies

- **Hard:** cert-manager (webhook cert `kuberay-webhook-server-cert`; probed, requirement-gated render).
- **Sibling:** none; Kueue appears only in vendored KubeRay CRD CEL rules as an optional dispatcher.
- **Platform:** namespaces arrive **only** via CR spec projection (waits instead of creating); `odh-ray-config` distribution + platformVersion handshake (watched); `APIServer` TLS profile restart-on-change. Platform flavor baked at **image build time**.
- **Consumers:** Notebook SAs rely on its `ray` ClusterRole; Gateway API HTTPRoutes placed via injected `APPLICATION_NAMESPACE`.

## Deployed operands

kuberay-operator (`quay.io/opendatahub/kuberay-operator:v1.7.1`) with injected `APPLICATION_NAMESPACE` (Gateway API HTTPRoute placement) + kube-rbac-proxy sidecar for its auth controller; feature gates `RayClusterStatusConditions`, `RayClusterNetworkPolicy`, `RayClusterMTLS` (+PodMonitor dynamic).

## Duty classification

- **Finite:** render/apply, params/namespace rewrite, SCC filter, ClusterRole apply, GC.
- **Continuous:** standing drift correction loop (ConfigMap watch, deployment watches, TLS watcher); the wrapped KubeRay operator performs continuous RayCluster/RayJob/RayService reconciliation. An explicit `upgrade()` placeholder (`status.go:64`) marks where finite version-transition work will go.

## Migration rationale at this snapshot

As with Trainer, removing the wrapper requires an owner for changes to the TLS profile. The module reads the APIServer TLS profile and restarts on change, and the wrapped KubeRay controller is likewise not shown applying the profile. The reaction needs the same class of named destination before the wrapper goes.
