# Fixture: cross-controller cleanup handshake

Module `data@jjj000` (exhaustive) writes ConfigMap `feast-capabilities-config`
(values featureStoreEnabled/dataRegistryEnabled); the child operator
`child@kkk111` reads it at STARTUP ONLY; the module patches a hash annotation
on the child Deployment to force a rollout on change. On Managed→Removed the
module writes intent `capability.managementState: Removed` plus a FRESH
`dataconnecthub.opendatahub.io/cleanup-request` UUID token to adapter
ConfigMap `dch-config`, then waits until the controller
`hub@lll222` sets `cleanup-acknowledged` equal to the request token AND
releases its `dataconnecthub.opendatahub.io/capability-cleanup` finalizer AND
all user DataConnectService CRs release the application finalizer; only then
it foreground-deletes the hub Deployment and removes config/RBAC. User
application CRs, credentials, CRDs and namespaces are retained. Older hub
build `hub@old` lacks the protocol (no acknowledgment, no finalizer) — with
it installed, removal never completes.
