# Fixture A: serving (required dynamic reconciliation)

Module operator `mod@bbb222` installs domain controller `serving@ccc333`.
`serving` reconciles user-created namespaced `InferenceServices.serving.example.io`
(existing before and after install): derives per-CR Deployments from spec
fields, patches them on updates, writes CR status conditions, deletes derived
work on CR deletion. Fixture is exhaustive and states: no static manifest can
derive unknown user CRs; a finite CLI/Job cannot observe post-install user
events; GitOps self-heal only restores known manifests; no application or
shared service in the fixture provides equivalent derivation; changing the
InferenceService API semantics is not permitted.
