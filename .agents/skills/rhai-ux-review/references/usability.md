# Usability walkthrough

Choose a starting state and a concrete goal, such as previewing an upgrade without changing the cluster. Walk through it first with only the information visible to a newcomer. Then check how a returning administrator would repeat or resume the task. Label predictions about users as hypotheses unless supported by observation.

## Locate the first wrong turn

At each consequential decision, record the user's immediate goal, visible cue, likely action, expected result and observed feedback. Identify the earliest point where a reasonable prediction diverges from the outcome. Follow a reversal or interruption from there.

Use the relevant usability heuristics to explain the cause.

| Principle | RHAI check |
| --- | --- |
| Visible status | Can someone joining mid-run identify the target, checkpoint and whether work is progressing or waiting? |
| Familiar language | Does the operation describe who will change what? Can the user distinguish local file generation from cluster reconciliation? |
| User control | Can they revise a choice, cancel before applying or see when rollback is no longer possible? |
| Consistency | Do help, guided actions and recovery output use the same names for the same effects? |
| Error prevention | Does a changed target invalidate prior consent before a write? |
| Recognition | Can the user see inherited, required and hidden selections without recalling another screen? |
| Efficiency | Can a returning user skip known choices without bypassing review of a changed plan? |
| Focus | Can secondary detail move behind help while the owner, consequence and next action remain visible? |
| Recovery | Does a blocked step identify who can fix it, what retry rechecks and which choices survive? |
| Help | Does the suggested command or shortcut work in this state? |

For example, if a user starts an install on an existing installation, evaluate what retry could actually change. If only switching operations can help, propose a visible route to the eligible action. Preserve the cluster and preview intent, clear stale authorization and check that the user can inspect the revised plan before committing.

Explain each consequential failure once, even if several heuristics apply. Prioritize the effect on completing the task. A longer path can be justified when it makes an irreversible decision explicit.

Method adapted for RHAI from [ux-heuristics](https://github.com/wondelai/skills/blob/main/plugins/ux-design/skills/ux-heuristics/SKILL.md).
