package cli

import (
	"slices"

	"github.com/charmbracelet/x/ansi"
)

// Counting from the end keeps the cursor after a prefilled destination.
func (m *ui) pathIndex() int {
	return max(0, len(m.pathInput)-m.pathTail)
}

func (m *ui) insertPath(text string) {
	if m.live != nil && text != "" {
		m.feedback = ""
	}
	m.pathInput = slices.Insert(m.pathInput, m.pathIndex(), []rune(text)...)
}

func pathSuffix(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if n := ansi.StringWidth(s) - width; n > 0 {
		return ansi.TruncateLeft(s, n, "")
	}
	return s
}

// Keep the insertion point visible when resizing or pasting a long path.
// The viewport moves in display cells, while edits affect the original runes.
func (m *ui) pathLine(width int) string {
	i := m.pathIndex()
	left, right := displayField(string(m.pathInput[:i])), displayField(string(m.pathInput[i:]))
	space := max(1, width-5)
	leftWidth := ansi.StringWidth(left)
	if leftWidth+ansi.StringWidth(right) > space {
		budget := space - min(space/2, ansi.StringWidth(right))
		if leftWidth > budget {
			left = "…" + pathSuffix(left, budget-1)
		}
		right = ansi.Truncate(right, space-ansi.StringWidth(left), "…")
	}
	return " > " + left + "│" + right
}
