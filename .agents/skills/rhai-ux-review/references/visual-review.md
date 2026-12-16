# Visual review and comparison

Identify the task and point to visible evidence by screen, row or exact label. Note cropping, dimensions, theme and differences in fixture data. For alternatives, compare the same decision under equivalent conditions or qualify what the differences prevent you from concluding.

## Review the screen

| Dimension | Inspect |
| --- | --- |
| Orientation | Can the reader find the product, demo status, selected cluster and current step without scanning unrelated detail? |
| Hierarchy | What draws the eye first? Does the logo, heading weight or repeated metadata compete with the action or a warning? |
| Readability | Check indentation, column alignment, line breaks, whitespace and emphasis. Can the reader distinguish similar names and read the meaningful end of a truncated value? |
| State and accessibility | Does focus remain distinct from selection, required items and errors? Check the text and symbols that carry meaning without color. |
| Decision and consequence | Can the reader see what Enter will do, where it applies and how to back out? Can they distinguish preview, export and apply? |

For each proposed change, show the existing element, a replacement and the reason it improves this task. For example, when a generic “Continue” writes local GitOps files, show “Write GitOps files” with the destination nearby. Check that the replacement fits the smallest supported view and accurately describes the implementation. Label proposed mockups as proposals.

## Compare or score when requested

For alternatives, use one table with a row per relevant dimension, a column per variant and evidence for the difference. Use the same scale for every variant. For a requested score, apply this rubric to a single screen as well.

- **2** — The cue is clear at the decision point.
- **1** — The cue is present but ambiguous or difficult to find.
- **0** — The cue is missing or misleading in a complete view where it is needed.
- **Unknown** — The evidence cannot establish this dimension. Exclude it from totals and explain the gap.

If reporting a total, give the earned points and possible points for dimensions observed in every variant. Name the preferred option for the task, the trade-off and a test that could change the recommendation. Withhold a winner when the deciding evidence is missing. Never average away a risk of acting on the wrong cluster or approving an unintended change.

Method adapted for RHAI from [design-review](https://github.com/humbleteam/design-review).
