# Fixture: exposure portability

Component `exp@hhh888` creates an OpenShift Route `route.openshift.io/v1`
with `spec.tls.termination: re-encrypt`, `destinationCACertificate` from an
injected bundle, and `spec.host` + path-rewrite annotations consumed by the
cluster's default ingress controller (behavior verified only for that
controller). Target environment supplies a plain `networking.k8s.io/v1
Ingress` with no TLS configuration and no rewrite capability; no Gateway API
implementation exists there. The component serves TLS in-pod and requires the
caller token to be forwarded end-to-end.
