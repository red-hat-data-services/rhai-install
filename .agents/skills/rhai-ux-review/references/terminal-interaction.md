# Terminal interaction and accessibility

Record the terminal, dimensions, color mode and starting state. Use a PTY for real key and exit behavior. A rendered view test can establish layout, while a screenshot supports only visible observations.

## Follow the keyboard

1. At the cluster picker, identify focus before pressing a key. Move, filter, accept the filter and open help. Check what Esc does at each level and where focus returns. Verify the available hints match the active mode.
2. In the bundle picker, distinguish focus (`>`), selection (`[x]`) and a required dependency (`[+]`). Filter to `openshell`, move between matches, then clear the filter. Check the selected count, hidden selections and highlighted bundle description against the actual selection. Try a filter with no matches.
3. Resize while scrolled near the end. Confirm the visible row, details and Enter action still refer to the same item. Try going back from review and editing a choice. Confirm stale approval cannot follow the change.

## Change the display conditions

- Compare 80×24 with 60×18 and return to the original size. Repeat with `NO_COLOR=1`. Look for clipped actions, ambiguous state markers, disappearing focus and text that depends on hue alone. Check long names and wide characters in display cells after removing styling.
- Read the screen in plain text order. Is the target clear before the action? Can someone who cannot distinguish icons tell what is blocked and why? Identify any equivalent command for a linear transcript. Only claim screen reader behavior after testing it.
- Check local-demo identity on entry, compact context after selection and the documented absence of artwork on return. Compare fitting the last cluster and key hints with reserving space for the logo.
- Inspect the shell after normal exit and cancellation for cursor, echo, stale artwork or escape fragments. For a PyCharm report, check the JetBrains fallback and identify whether the evidence came from a simulated environment or the IDE.

For a Bubble Tea regression, trace the key or resize message through the model update to the rendered view. Locate where focus or layout diverges. Pair a view assertion with the next key's effect when a screenshot alone could conceal an incorrect target.

Method adapted for RHAI from [tui-design](https://github.com/gfargo/tui-design-skill).
