# Fixture: wrapper component (exhaustive)

Module operator `wrapper@aaa111` (single file `main.go`, exhaustive): reconciles
cluster-scoped singleton CR `wrappers.example.io Wrapper default-wrapper`.
Renders from embedded templates: Deployment `wrapper` (image from values),
Service, ServiceAccount, ClusterRole/Binding (static names). `SetupWithManager`
registers `For(Wrapper)` only — no `Owns`, no `Watches`, no RequeueAfter.
No finalizers, no webhooks, no consumers of `Wrapper` status, no CronJobs,
no secrets. Teardown = delete CR (owner refs GC everything). No chart exists
in the fixture repository. Fixture is the complete source of truth.
