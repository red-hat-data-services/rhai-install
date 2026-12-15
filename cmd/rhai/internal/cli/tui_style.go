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

const (
	productName = "Red Hat OpenShift AI"
	headerWidth = 76
)

func (m *ui) styled(style ansi.Style, text string) string {
	if !m.color || text == "" {
		return text
	}
	return style.Styled(text)
}

// Place a two-tone RHAI wordmark in unused space. Never move the menu or
// truncate the heading, context or shortcuts to make the artwork fit.
func (m *ui) watermark(lines []string, width int) {
	mark := [...]struct{ rh, ai string }{
		{"█▀▀▀▄  █   █", "▄▀▀▀▄  ▀▀█▀▀"},
		{"█▄▄▄▀  █▄▄▄█", "█▄▄▄█    █"},
		{"█  ▀▄  █   █", "█   █  ▄▄█▄▄"},
	}
	if len(lines) < len(mark) {
		return
	}
	start := min(headerWidth, width-2) - ansi.StringWidth(mark[0].rh+"  "+mark[0].ai)
	for i := range mark {
		if ansi.StringWidth(lines[i])+4 > start {
			return
		}
	}
	for i, row := range mark {
		space := strings.Repeat(" ", start-ansi.StringWidth(lines[i]))
		lines[i] += space + m.styled(brandStyle, row.rh) + "  " + m.styled(secondaryStyle, row.ai)
	}
}

// The welcome art shares the first screen with the cluster picker. There
// is no timed splash, so the first keypress always reaches the picker.
func (m *ui) pickerBanner(width, height int) []string {
	if height < 10 {
		return nil
	}
	title := m.styled(headingStyle, productName)
	mode := "Local fixture mode"
	if width < 68 || height < 22 {
		lines := []string{" " + title, " " + mode}
		if height >= 16 && width >= 54 {
			lines = []string{" " + title, " " + m.styled(secondaryStyle, "rhai "+version), " " + mode}
			m.watermark(lines, width)
		} else if width >= 42 {
			lines[1] = " rhai " + version + m.styled(secondaryStyle, " · "+mode)
		}
		if height >= 16 {
			lines = append(lines, " "+m.styled(secondaryStyle, strings.Repeat("─", max(0, min(width-2, headerWidth-1)))))
		}
		return lines
	}
	art := []struct {
		rh, ai, info string
		color        ansi.TrueColor
	}{
		{"██████▄  ██   ██", "▄█████▄  ██████", title, 0xff695e},
		{"██   ██  ██▄▄▄██", "██   ██    ██  ", m.styled(secondaryStyle, "rhai "+version), 0xff3935},
		{"█████▀   ██▀▀▀██", "███████    ██  ", "", 0xee0000},
		{"██  ▀██  ██   ██", "██   ██  ██████", m.styled(brandStyle, "●") + " " + mode, 0xc9190b},
	}
	edge := func(s string) string { return m.styled(secondaryStyle, s) }
	inner := min(width-4, headerWidth-3)
	rule := strings.Repeat("─", inner)
	lines := []string{" " + edge("╭"+rule+"╮")}
	for _, row := range art {
		line := "   " + m.styled(ansi.NewStyle().ForegroundColor(row.color), row.rh) + "  " + row.ai + "    " + row.info
		lines = append(lines, " "+edge("│")+line+strings.Repeat(" ", max(0, inner-ansi.StringWidth(line)))+edge("│"))
	}
	return append(lines, " "+edge("╰"+rule+"╯"), "")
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
			if m.atHome() {
				footer = "/ Filter  Enter  f Files  Esc Exit  ?"
				if width < 38 {
					footer = "/ Find  Enter  f Files  Esc Exit  ?"
				}
			}
			if m.screen == screenBundles {
				footer = "Space Toggle  Enter Preview  ? Help"
			}
			if m.supportsDetails() {
				footer = "Enter Select  " + m.detailHint() + "  ? Help"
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
