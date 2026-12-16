# Command design

Start with an administrator's goal in their own words. Try to construct the command using only the help they can reach. Then repeat the task as a script author.

## Trace discovery and inputs

- Start at `rhai --help`. Follow the verb or resource to command help, then compare usage, examples and defaults with the parser and generated reference. Identify the first point where a reader must guess. Check nested paths such as `rhai help feature-bundle list`.
- For each input that changes the target or effect, record where it came from. When multiple sources exist, try conflicting values and check the documented precedence or rejection. Distinguish omitted values from explicit empty ones. For example, compare a missing bundle selection with `featureBundles: []`.
- Verify the user can tell a product release from the CLI version. Check whether the suggested remedy names a valid operation for this cluster and preserves preview intent. Prefer fixing an existing example or default before adding syntax.

## Compare outcomes

Use matching fixture state. Capture the exact invocation and observable effect for the relevant rows.

| Case | Inspect |
| --- | --- |
| Interactive terminal | Which choices remain open? What does accepting the default authorize? Can the user cancel before a write? |
| Redirected input or output | Does the command finish without waiting for input? Separate a missing argument from a conflict with the discovered installation. |
| Machine output | Parse the entire stdout stream as the documented result. Inspect stderr and exit status separately. Check that decoration, prompts and progress cannot corrupt the result. |
| Preview, saved plan or GitOps export | Compare the promised effect with fixture state and files created. Distinguish an explicitly requested file from applying a change. |

For a confusing error, show the failed command, the information missing from the response and a corrected message or copyable next step. Verify the command exists and retains relevant constraints. A script requesting installation on an occupied cluster must not silently upgrade it.

Method adapted for RHAI from [create-cli](https://github.com/steipete/agent-scripts/tree/main/skills/create-cli).
