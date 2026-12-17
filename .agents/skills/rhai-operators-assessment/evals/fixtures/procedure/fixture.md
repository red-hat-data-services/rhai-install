# Fixture: procedure + rotation

Operator `proc@fff666`: migration flow scales Deployments `api` and `worker`
to 0, waits for live replicas 0, suspends CronJob `rollups` and drains its
active Jobs, then runs an alembic Job with typed exit codes (10 version
mismatch terminal; 15 retryable), records success only after rollout Ready.
Chart `charts/proc` in the same repo has a `pre-upgrade` hook Job running
migrations with NO quiescing and no drain. The api server reads DB URI from
env (`valueFrom.secretKeyRef`) and builds its engine once at startup.
A generic Reloader-class companion is proposed but not present in the
fixture and its equivalence is unverified.
