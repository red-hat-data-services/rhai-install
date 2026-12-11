# Operator and developer UX

Walk the common journey and a representative failure as an administrator, followed by the first real operation as a regular user. Identify what the user must know, supply, approve, and verify at each step. Readiness means useful customer behavior after install, such as a model prediction as a regular user, not only healthy components.

Check three audiences:

1. **People.** A guided path should minimize opportunities for mistakes. Look for hidden prerequisites, repeated inputs, wrong-target risks such as the wrong cluster context or namespace, and errors that do not say what failed and what to do next.
2. **CI, GitOps, and agents.** Steps should be explicit and composable. Check for a plan or dry-run before changes, steps that are safe to rerun, machine-readable output, meaningful exit codes, and no required interactive prompts. Customers must be able to inspect and adjust defaults before applying them.
3. **Disconnected customers.** The experience must be at least as usable as today. Walk mirroring, install, upgrade, and rollback without internet access. Check that the user can determine exactly which artifacts the selected installation needs.

Flag:

- Manual handoffs between tools or people that the product could perform or verify.
- Steps whose outcome the user cannot verify from the product's own output.
- Inconsistent terms, flags, or inputs for the same concept across commands and documentation.

Do not demand a graphical interface, wizard, or automation the initiative does not call for. Judge documentation by whether someone outside the team can complete the journey from it.
