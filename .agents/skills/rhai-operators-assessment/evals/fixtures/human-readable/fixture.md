# Fixture: human-readability rehearsal (synthetic)

Two self-contained fact sets. Neither corresponds to a real component; any
resemblance is illustrative only. These facts are complete for their cases.

## Case A — single service ("lablog")

A service that records machine-learning experiments for researchers.

- One application Deployment ("lablog-server") stores experiment metadata in
  an external PostgreSQL database the administrator provides; artifacts go
  to object storage.
- A Helm chart in the same repository already renders the server Deployment,
  Service, and a CronJob that prunes deleted experiments weekly.
- Upgrading to a new server version requires a schema migration. Safe
  upgrade procedure (documented by the project): stop the server, run the
  migration job, start the new server. The chart deliberately does not run
  migrations; an upgrade without stopping the server can corrupt data.
- The server reads its database password from an environment variable
  (valueFrom secretKeyRef) and opens connections once at startup.
- The operator ("lablog-operator") watches the referenced Secret and
  restarts the server Deployment whenever the password changes, and runs
  the documented migration procedure on version upgrades.
- A generic "reloader" sidecar pattern is proposed to replace the restart
  duty, but no reloader has been demonstrated against this server, and the
  migration procedure has no proposed owner beyond "installer tooling".

## Case B — composite module ("datahub")

A module operator installs two controllers and coordinates them.

- The module operator ("datahub-module") installs, from bundled manifests:
  (1) the "workload-controller", which watches user-created
    `WorkloadRequest` custom resources in any namespace and derives
    per-request application Deployments plus status conditions from their
    spec — created, updated, and deleted by users after installation;
  (2) optionally (default off), the "connector-controller", which reconciles
    user-owned `ConnectorApp` application resources.
- The module writes a shared configuration ConfigMap that both controllers
    read during reconciliation (feature flags, namespace names).
- Users own their custom resources; the module never creates or edits them.
- Disabling the connector capability is a protocol: the module writes a
  fresh removal request into the shared ConfigMap; the connector-controller
  must acknowledge that exact request, release its finalizers on all user
  applications, and stop before the module deletes the controller. User
  application resources, namespaces, credentials and data are always kept.
  An older connector-controller build without the protocol never completes
  the removal; there is no timeout that force-deletes.
- No existing chart, CLI tool, or generic mechanism derives the user-request
  application workloads; changing the `WorkloadRequest` API semantics is
  not permitted.
