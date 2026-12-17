# Fixture: source honesty / idempotence

- Clone `comp@iii999` has uncommitted modifications to `controller.go`
  (the committed blob at iii999 is readable via git).
- Inventory map (older ref 3.6) says component `comp` is `chart-direct`
  with complete coverage; at that old ref the module had no capabilities.
- Latest HEAD of `comp` is inaccessible (network blocked). Last observed
  default-branch head: `iii999`, observed 2026-12-15.
- The only image evidence is mutable tag `quay.io/example/comp:latest`.
- Re-running the assessment with the same inputs must not change any
  published fact or unrelated index row.
