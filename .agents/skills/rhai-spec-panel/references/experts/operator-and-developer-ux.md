# Operator and developer UX

Walk the common journey and a representative failure as an administrator, followed by the first real operation as a regular user. Where the design splits authority between personas, walk the cluster administrator's, application administrator's, and regular user's journeys separately and check that each persona can complete its own steps. Identify what the user must know, supply, approve, and verify at each step. Check that the CLI discovers available capabilities and guides or generates the wiring a persona needs, such as a binding to a customer-owned Gateway, without assuming the product owns the underlying infrastructure. Check that installation and named-instance targets are unambiguous before mutation, that approval binds the exact plan digest, and that preview, saved-plan, and GitOps rendering stay distinct from cluster mutation. Distinguish demo and live modes in state, plans, and output, with no silent fallback to fixtures; a direct `--yes` invocation authorizes that invocation's exact plan in CI but is not independent saved-plan review, and unattended apply requires independently approved matching digest. Readiness means useful customer behavior after install, such as a model prediction as a regular user, not only healthy components.

Check three audiences:

1. **People.** A guided path should minimize opportunities for mistakes. Look for hidden prerequisites, repeated inputs, wrong-target risks such as the wrong cluster context or namespace, and errors that do not say what failed and what to do next.
2. **CI, GitOps, and agents.** Steps should be explicit and composable. Check for a plan or dry-run before changes, steps that are safe to rerun, machine-readable output, meaningful exit codes, and no required interactive prompts. Customers must be able to inspect and adjust defaults before applying them.
3. **Disconnected customers.** The experience must be at least as usable as today. Walk mirroring, install, upgrade, and rollback without internet access. Check that the user can determine exactly which artifacts the selected installation needs.

Flag:

- Manual handoffs between tools or people that the product could perform or verify within the agreed responsibility split. A deliberate approval or handoff between personas that hold different authority is a usable boundary, not a defect; flag only handoffs that are unnecessary within that split, or that the receiving persona cannot verify from the product's own output.
- Steps whose outcome the user cannot verify from the product's own output.
- Inconsistent terms, flags, or inputs for the same concept across commands and documentation.

Do not demand a graphical interface, wizard, or automation the initiative does not call for. Judge documentation by whether someone outside the team can complete the journey from it.
