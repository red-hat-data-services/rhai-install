# OpenShift platform integration

Assess whether the proposed customer workflow works on the OpenShift Container Platform (OCP) versions it claims to support. Identify the platform capabilities it depends on and how the chart handles their absence on other Kubernetes distributions.

## Helm on OpenShift

Walk the install, upgrade, and recovery path with the supported Helm client, target cluster context and project, effective values, chart source, and permissions for the installer and workloads. Use the Red Hat guide and its linked Helm compatibility matrix for the target OCP version. Evaluate the Developer Catalog and web console only when the design offers that path. `HelmChartRepository` and `ProjectHelmChartRepository` configure chart discovery in the console. For an OCI chart, verify that each proposed consumer can retrieve the pinned chart with the required credentials and registry trust, including from a disconnected mirror when applicable. [Red Hat OCP 4.21 Helm guide](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/building_applications/working-with-helm-charts)

For GitOps, trace who fetches, renders, syncs, and recovers the chart. When Argo CD renders a chart as an application source, Argo CD owns the application lifecycle. A direct Helm CLI or console action against those resources can conflict with that ownership. Check how a reviewed Git change advances or recovers the deployment. Verify OCI retrieval, chart values, hooks, and CRD handling with the supported OpenShift GitOps or other Argo CD version used for that path. [Argo CD Helm guide](https://argo-cd.readthedocs.io/en/stable/user-guide/helm/#declarative)

## Platform fit and evidence

- Check Security Context Constraints (SCCs), namespace-assigned UIDs, volume permissions, and any required privileges with the actual runtime service accounts. A chart that renders can still fail admission or start with incorrect filesystem permissions. If the standard restricted path fails, ask for the smallest chart or image correction and explicit evidence for any SCC exception. [Red Hat OCP 4.21 SCC guide](https://docs.redhat.com/en/documentation/openshift_container_platform/4.21/html/authentication_and_authorization/managing-pod-security-policies)
- Check Routes, service serving certificates and CA trust, and other OpenShift-specific prerequisites when affected. For OLM, check platform mechanics such as Subscription, CSV, InstallPlan, OperatorGroup, and catalog behavior when they are removed or left in place. Leave handoff sequencing, commit, and rollback to the Migration and reliability expert. Identify which capabilities the cluster provides, which ones the customer supplies, and who owns them during upgrade and rollback. Keep OpenShift-specific resources conditional if the chart claims to support other distributions.
- Ask for evidence from the supported target and claimed execution path. For example, verify that the expected service account's workload starts under the target SCC and a regular user can reach the expected endpoint after install or upgrade. An upstream Kubernetes rehearsal can cover portable behavior. Use OpenShift evidence for OpenShift-specific claims.

Do not propose a broad SCC grant, a custom operator, or OpenShift-specific chart packaging when a chart value, image change, or conditional resource fixes the problem.
