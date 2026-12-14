# Control plane and Kubernetes runtime

Walk one representative operation and identify:

1. The caller-facing API, who changes desired state, and where that state lives.
2. The service control plane that acts on desired state and the data plane workloads that handle traffic or process data.
3. The Kubernetes resources needed to run both, who manages them during install and upgrade, and who responds at runtime after a restart, drift, or dependency failure.

REST is an interface choice. A service can expose REST for configuration and run as Helm-installed Deployments and Services with native Kubernetes reconciliation. If requests create per-tenant workloads or trigger other ongoing changes, trace how the service or its controller records intent, retries, and recovers. Check that GitOps and the service API have an explicit contract for configuration and a single authority for each field or resource. You own this authority question across the service, Kubernetes, and GitOps.

Compare Kubernetes built-ins, the customer's GitOps reconciler, the service's own control plane, finite jobs or CLI operations, and a scoped component controller as applicable. A custom controller needs a named runtime invariant and a failure case that the simpler mechanisms cannot handle. A CRD needs an API or compatibility reason, such as a Kubernetes-native contract with existing consumers. Count manifest files only as a packaging or UX observation. For removal, map each responsibility and supported API to its new owner or transition. Flag steady-state dependence on a continuously running installer CLI or agent, including one disguised as an external reconciliation service.
