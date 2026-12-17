# Fixture B: redundant restart (evidenced removal)

Controller `reloader@ddd444` watches ConfigMap `app-config` and restarts
server Deployment `app` on every change. Fixture source of `app@eee555`
(`server.py`, with tests) shows the server watches the same mounted file and
natively reloads configuration with equivalent semantics; no restart-dependent
side effects exist (stateless request handling, no in-memory config caching).
