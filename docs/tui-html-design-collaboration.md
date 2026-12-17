# Design a Vulpine terminal screen in HTML

Deliver one self-contained HTML file that opens offline. Show each state on a
fixed grid of terminal cells. Keep any browser controls for switching scenes
outside the grid. Vulpine implements the screen with Bubble Tea and Lip Gloss.

## Show the layout at these sizes

| Columns × rows | What to show |
| --- | --- |
| 120 × 34 and 80 × 20 | The same content at normal and narrow widths |
| 109 × 34 and 110 × 34 | With the sidebar enabled, show it hidden at 109 and visible at 110 |
| 80 × 14 | For tall forms, keep the question and actions visible and show which rows disappear |

Use one monospace font size. Count borders, gaps and padding in whole cells.
Allow two columns on each side, one spare column on the right and one row at
the top. At 120 columns, that leaves 115 inside. A visible sidebar takes 26%
of the inner width rounded down, clamped to 36–58 columns, plus a three-column
gap. At 120 columns, the transcript gets 76 columns.

## Make keyboard behavior visible

Show the initial focus, a changed selection and a long example with both
English and Chinese text. Draw the actual line breaks, ellipsis or scrolled
rows. Check unfamiliar glyphs with `lipgloss.Width`. Use a marker as well as
color for focus. Every action must be reachable without hovering.

Annotate each scene in the HTML. For example, a single-choice question could use
this comment.

```html
<!-- 80x20, question
Focus order: Alpha, Beta, free text. Up and Down move focus.
Enter submits the choice or typed answer. Esc cancels the question.
Ctrl+C stops the current run. Keep both shortcuts visible.
Wrap long descriptions. At 80x14, show an ellipsis for omitted rows.
-->
```

## Match terminal rendering

Use solid foreground and background colors, bold, dim, underline, reverse
video and character borders. Use discrete frames for motion. Avoid pixel
positioning, overlays with transparency, shadows, gradients, images and smooth
transitions. The default `codex` theme follows the user's terminal. Check
contrast on light and dark backgrounds.

Run `vulpine render -list` and compare against the closest built-in scene at the
same dimensions. The HTML export uses a fixed Monokai Pro palette. Compare
spacing, wrapping, focus and contrast without requiring identical RGB values.

```sh
vulpine render -scene ask-form -width 80 -height 20 -out question.html
vulpine render -scene sidebar -width 110 -height 34 -out sidebar.html
```
