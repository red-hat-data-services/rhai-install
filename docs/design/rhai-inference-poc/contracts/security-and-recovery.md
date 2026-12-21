---
title: Security and recovery design requirements for the RHAI Inference POC
status: draft
date: 2026-12-18
role: effective-authority and recovery contract for #55 task 003
---

# Security and recovery design requirements

This document defines the security boundary the target must *demonstrate*, and the recovery behavior each owner must *provide*, once the finite installer has exited. It is a requirements record: no RBAC, chart, or admission policy is implemented here, and no cluster is contacted. Tests named below are design requirements for the qualification child (#59 under #44) — none has been executed.

## 1. Why "the code never touches it" is not a security boundary

The shipped operator's ClusterRole carries 95 rules, including `apiGroups: ["*"]` over deployments, services and statefulsets with full verbs. Removing the *code* that installs controllers does not remove that *authority pattern*: any runtime identity granted a broad Deployment write can modify its own controller Deployment, roll back an image, or add a privileged container — regardless of what its reconciler code intends. Ordinary RBAC cannot restrict verbs "by purpose" or "by label": a `create/update deployments` grant in a scope applies to every Deployment in that scope.

The design rule adopted here: **every authority grant is scoped by namespace or by named API group, never by intent**. Anything that cannot be expressed that way must be covered by an admission-level denial and verified by a negative test.

## 2. The enforceable boundary (design requirement)

Three identity classes, each with a testable contract:

1. **Installer identity** — transient, human/CI-supplied, cluster-scoped. Exists only during install/upgrade/remove stages; holds no long-lived credential afterwards. Allowed: install CRD stages, Helm releases, product wiring. Verified by: no installer ServiceAccount with standing cluster privileges remaining after install.
   - Explicit provider installation uses the shared deployment's own permissions and CRD stage. Existing external providers stay read-only. KServe receives no authority to deploy providers or read signing keys.
   - When provisioning is enabled, the chosen deployer may manage the dedicated Gateway in the product namespace. In external mode it only reads the referenced Gateway. Neither path changes the GatewayClass, implementation or customer TLS Secrets.
2. **Runtime domain identities** (serving controllers, and odh-model-controller if selected) — permanent, narrowly scoped:
   - **Allowed (positive tests required)**: reconcile their own domain API groups (`serving.kserve.io`, and `route.openshift.io` for odh-model-controller *only on OpenShift*); create/patch predictor workload objects in **user-serving namespaces** per user ISVC requests; read the objects their contracts list.
   - In HTTPRoute mode KServe may reconcile HTTPRoutes in serving namespaces. It cannot change Gateways, GatewayClasses, listeners or TLS Secrets. The Gateway owner controls which namespaces may attach routes through `allowedRoutes`.
   - **Denied (negative tests required)**: any write to **installer-owned namespaces** (their own Deployment, its ServiceAccount, RBAC, CRDs, webhook configurations); any CRD, ClusterRole, ClusterRoleBinding, or Namespace mutation; any privileged pod (privileged/escalate capabilities, hostPath/hostNetwork); any OLM object. Denial is enforced by (a) RBAC scopes where expressible, and (b) an admission-policy requirement (namespace labels + deny rules) where the domain grant is inherently broad — e.g. a KServe controller legitimately creates Deployments in user namespaces, so the *installer-namespace* exclusion must be admission-checked, not intent-checked.
   - OpenShift additionally: restricted-SCC-compatible pods (arbitrary UID, no fixed-UID smell like the inspected `runAsUser: 1000` smoke fixture), `drop ALL` capabilities, `runAsNonRoot`, read-only root filesystem except the runtime's documented writable paths.
3. **Regular user identity** — namespaced only. Can create the pinned model fixture in their namespace and invoke the endpoint; **cannot** create/modify CRDs, cluster RBAC, namespaces, or provider objects (verified by negative tests). This is the #42 regular-user acceptance basis.

Every rule above is a *requirement to verify*, not a claim: the qualification child must show allowed actions succeed and forbidden actions fail against the actual installed graph.

## 3. Certificate and credential lifecycle

- **Issuance.** The KServe chart owns the Certificate and issuer reference. The issuer owner controls signing credentials. cert-manager writes and renews the serving Secret in the component namespace. The component mounts only its serving material.
- **API trust.** The component declares injection annotations and cainjector manages webhook `caBundle` fields. Helm and GitOps must preserve those injected fields. Verify the webhook against the expected service name and CA without reading private keys.
- **Application trust.** For a declared trust store, the component owns its Bundle specification. trust-manager distributes only authorized public CA material to ConfigMaps in selected namespaces. The component mounts and reloads them. The webhook alone requires no trust-manager installation.
- **Reload.** Before qualification, each consumer must name its automatic reload mechanism or the owner and trigger of a controlled restart. Verify convergence after the installer exits. Keep the existing CA trusted through rollover until all consumers accept the new chain.
- **Ingress.** Customer Gateway and external service certificates retain their existing issuance and renewal owners.
- **Registry pull secret**: referenced by name in the product namespaces, values user/administrator-supplied via the documented contract; never committed, never logged, never read by the installer beyond existence checks.
- **Storage credentials** (fixture model source): user-owned Secret in the model namespace; the installer never reads values.
- **No installer credentials persist** after stages complete.

## 4. Recovery contracts (post-install, installer absent)

| Event | Expected behavior | Owner | Verification (downstream) |
| --- | --- | --- | --- |
| Serving controller pod restart | Re-watch + reconcile user objects; no manual steps | domain controller | #59 restart-and-probe case |
| Certificate renewal | Renew the serving Secret, refresh injected trust and verify webhook TLS after reload | Selected cert-manager and component owner | #59 rotation after installer exit |
| CA rollover | Distribute overlapping roots, verify the new chain, then retire the old root | Issuer owner, cainjector, trust-manager where selected and component owners | #59 rollover and webhook availability |
| Provider removal or failed replacement | Keep the current provider and trust inputs while consumers remain or ownership is uncertain | Shared provider owner | #59 cleanup and retention |
| Gateway implementation restart | Verify the selected Gateway recovers, the route remains attached and the probe succeeds | Customer restores provider, KServe reconciles routes | #59 provider recovery with each selected binding |
| Interrupted Gateway replacement | Keep the old managed deployment until the replacement serves traffic and all consumers have moved. Block early GitOps pruning. | Deploying administrator or GitOps owner | Future change qualification |
| Predictor pod failure | Domain controller recreates workload; workload probe recovers | domain controller | #59 |
| Uninstall (fresh-install POC) | Ordered stages preserve: user objects, CRDs, namespaces-with-content, external providers. Two-phase semantics from assembly-map (`CCM-TWOPHASE-REMOVAL`): product objects removed; nothing of the customer's is touched | installer removal stages | #59 cleanup case |

Out of scope for this POC (recorded, not silently dropped): upgrade/migration between product versions, drifted-state repair, disconnected recovery, installer resume/rollback.

## 5. What this requires from tasks 004/005 and the downstream issues

- **Task 004** must: ratify the identity classes above against the final graph; select the admission-mechanism option (native PodSecurity + RBAC scopes vs. an explicit policy layer) per target; record each selected controller's cert-reload behavior; freeze fixture security values (UID strategy, writable paths, resource/ISA limits).
- **Task 005** must: carry these requirements into the target contract's security section and hand the positive/negative test list to the qualification child; obtain contact acceptance (the #46 owner is still unassigned — a recorded blocker).
- **#45/#46** consume the prerequisite detection/outcome records and this authority model as planning inputs — the CLI enforces exactly these boundaries, no others.
