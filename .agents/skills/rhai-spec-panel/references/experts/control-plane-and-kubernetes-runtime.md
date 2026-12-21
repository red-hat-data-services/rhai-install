# Control plane and Kubernetes runtime

Walk one representative operation and identify:

1. The caller-facing API, who changes desired state, and where that state lives.
2. The service control plane that acts on desired state and the data plane workloads that handle traffic or process data.
3. The Kubernetes resources needed to run both, who manages them during install and upgrade, and who responds at runtime after a restart, drift, or dependency failure.

REST is an interface choice. A service can expose REST for configuration and run as Helm-installed Deployments and Services with native Kubernetes reconciliation. If requests create per-tenant workloads or trigger other ongoing changes, trace how the service or its controller records intent, retries, and recovers. Check that GitOps and the service API have an explicit contract for configuration and a single authority for each field or resource. You own this authority question across the service, Kubernetes, and GitOps.

Identify the installation, deployments and shared APIs, controllers and CRDs. Check installation ID uniqueness, ownership, schema compatibility and watch scope. Each shared resource has one owner. Check all selections and changes against one signed scope. A mixed accelerator set needs its own scope. Unknown ownership or incompatible versions, CRDs, webhooks, fields or configuration block changes. Preserve continuous runtime duties and require a justified owner for the status and APIs the product consumes.

Trace disablement through status and the next upgrade. Keep the installation record and any provider still in use. Consumer qualification comes from the committed installation, or the [aggregate decision](../../../../../docs/architecture/installer-architecture.md#aggregate-commit) during finalization. Check interruption before and after the single commit. Reject managed sharing across installations outside the deferred experiment. Allow customer-owned infrastructure under its existing owner.

Under [ADR 0004](../../../../../docs/adr/0004-product-scoped-installation.md#identify-each-product-installation), each feature appears once at most in an installation. Distinguish workload namespaces from the feature and its selected runtime names. [ADR 0009](../../../../../docs/adr/0009-product-composition-and-release-model.md#alternatives-and-consequences) defers independently versioned named feature instances. If a proposal explores them, assess its own claims about targeting, concurrent versions and isolation. Separate namespaces alone cannot establish that an update or removal leaves other workloads intact.

Compare Kubernetes built-ins, the customer's GitOps reconciler, the service's own control plane, finite jobs or CLI operations, and a scoped component controller as applicable. A custom controller needs a named runtime invariant and a failure case that the simpler mechanisms cannot handle. A CRD needs an API or compatibility reason, such as a Kubernetes-native contract with existing consumers. Count manifest files only as a packaging or UX observation. For removal, map each responsibility and supported API to its new owner or transition. Flag steady-state dependence on a continuously running installer CLI or agent, including one disguised as an external reconciliation service.
