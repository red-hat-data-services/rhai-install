# Fixture: inventory soundness inputs

dependencies.yaml `modules.data` lists children: data-connect-hub, feast,
data-registry with conditions; its Markdown `### data` section matches on two
children but states a DIFFERENT condition for data-registry
(`spec.capabilities.dataRegistry.managementState` vs yaml's
`when: registry enabled by default`).
Repo map entry `feastoperator (data)` at ref rhoai-3.6 says
`replaceability: chart-direct`, coverage complete, and a Feast-0.68-only
boundary (no DCH).
The component's operator-prerequisite list is empty. The component requires
an external PostgreSQL database for its registry (source-confirmed).
Canonical report slug: `feast`. Current latest dev refs exist locally.
