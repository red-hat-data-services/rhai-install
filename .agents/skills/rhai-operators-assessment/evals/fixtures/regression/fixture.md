# Fixture: classification challenges

(a) CRD `widgets.example.io` with `spec.scope: Namespaced`; instances are
created per-namespace.
(b) Namespaced RoleBinding `odh-group-widget-view` in namespace `team-a`
references ClusterRole `widget-view` labeled `aggregate-to-view/edit/admin`.
(c) Sidecar `ca-merge` watches a mounted ConfigMap file and rebuilds a bundle
file; whether the server re-reads the bundle is unspecified in the fixture.
(d) Chart `charts/x` pre-upgrade hook Job `migrate` holds RBAC allowing
`deployments/patch` and `cronjobs/patch` in its namespace.
(e) A hypothetical component retains its controller, but the controller is
installed via a Helm chart.
