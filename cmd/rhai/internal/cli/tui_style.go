package cli

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

var (
	headingStyle   = ansi.NewStyle().Bold()
	brandStyle     = ansi.NewStyle().ForegroundColor(ansi.TrueColor(0xee0000))
	focusStyle     = headingStyle.ForegroundColor(ansi.Cyan)
	successStyle   = ansi.NewStyle().ForegroundColor(ansi.Green)
	warningStyle   = headingStyle.ForegroundColor(ansi.Yellow)
	errorStyle     = headingStyle.ForegroundColor(ansi.TrueColor(0xf0561d))
	secondaryStyle = ansi.NewStyle().Faint()
)

const homeProductName = "Red Hat OpenShift AI"

func (m *ui) styled(style ansi.Style, text string) string {
	if !m.color || text == "" {
		return text
	}
	return style.Styled(text)
}

func (m *ui) homeView(width, height int) string {
	product := m.styled(headingStyle, homeProductName)
	context := m.baseContext
	if context == "" {
		context = "Choose a cluster to begin"
	}
	title := " " + m.styled(brandStyle, "▌") + " " + product
	if width >= 50 {
		title += m.styled(secondaryStyle, "    rhai "+version)
	}
	lines := []string{title, "   Local fixture mode"}
	if height >= 16 {
		lines = append(lines, "   Context   "+context, " "+m.styled(secondaryStyle, strings.Repeat("─", max(0, min(width-2, 68)))))
	}
	sections := map[string]string{"manage": "Manage installation", "status": "Inspect and recover", "images": "Work with files"}
	descriptions := map[string]string{"manage": "Install, upgrade or configure", "status": "Health and ownership", "doctor": "Troubleshooting", "images": "Disconnected environments", "support": "Local diagnostics"}
	if height >= 14 {
		lines = append(lines, "")
	}
	for i, item := range home {
		if section := sections[item.key]; height >= 21 && section != "" {
			if i > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, " "+m.styled(headingStyle, section))
		}
		line := m.menuLine(item.label, i == m.cursor)
		if width >= 70 {
			line += strings.Repeat(" ", max(1, 42-ansi.StringWidth(line))) + m.styled(secondaryStyle, descriptions[item.key])
		}
		lines = append(lines, line)
	}
	if height > len(lines)+1 {
		lines = append(lines, "")
	}
	lines = append(lines, m.hints(width, "↑/↓ Move    Enter Select    Esc Exit    ? Help"))
	return fitLines(lines, width, height)
}

func (m *ui) menuLine(label string, focused bool) string {
	if focused {
		return " " + m.styled(focusStyle, "> "+label)
	}
	if after, ok := strings.CutPrefix(label, "[x]"); ok {
		label = m.styled(successStyle, "[x]") + after
	}
	return "   " + label
}

func (m *ui) bodyStyle(body string) string {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "+ "):
			lines[i] = m.styled(successStyle, "+") + line[1:]
		case strings.HasPrefix(line, "− "):
			lines[i] = m.styled(errorStyle, line)
		case strings.HasPrefix(line, "[x] "):
			lines[i] = m.styled(successStyle, "[x]") + line[3:]
		case strings.HasPrefix(line, "Rollback available"):
			lines[i] = m.styled(warningStyle, line)
		case strings.HasPrefix(line, "  Fault "):
			lines[i] = m.styled(errorStyle, line)
		case line == "Changes" || line == "Shared providers" || line == "Feature bundles" ||
			line == "Target details" || line == "Next step" || line == "Last committed installation" ||
			line == "Active run" || line == "Last run" || line == "Verification" ||
			strings.HasPrefix(line, "Observed bundle conditions · "):
			lines[i] = m.styled(headingStyle, line)
		}
	}
	return strings.Join(lines, "\n")
}

func (m *ui) hints(width int, footer string) string {
	if width < ansi.StringWidth(footer)+1 {
		footer = strings.ReplaceAll(footer, "    ", "  ")
		if ansi.StringWidth(footer)+1 > width {
			footer = "↑↓ Move  Enter Select  ? Help"
			if m.screen == screenHome {
				footer = "↑↓ Move  Enter  Esc Exit  ? Help"
			}
			if m.screen == screenBundles {
				footer = "Space Toggle  Enter Preview  ? Help"
			}
			if m.screen == screenReview {
				footer = "Enter Select  d Details  ? Help"
			}
			if m.filtering {
				footer = "Enter Apply  Esc Clear"
			}
			if m.help {
				footer = "Esc Close"
			}
		}
		return " " + footer
	}
	parts := strings.Split(strings.TrimSpace(footer), "    ")
	for i, part := range parts {
		key, rest, found := strings.Cut(part, " ")
		if found {
			parts[i] = m.styled(headingStyle, key) + " " + rest
		}
	}
	return " " + strings.Join(parts, " · ")
}
