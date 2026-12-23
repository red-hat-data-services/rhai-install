package cli

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	headingStyle   = ansi.NewStyle().Bold()
	hatStyle       = ansi.NewStyle().ForegroundColor(ansi.RGBColor{R: 0xee})
	focusStyle     = headingStyle.ForegroundColor(ansi.Cyan)
	rowFocusStyle  = headingStyle.ForegroundColor(ansi.RGBColor{R: 0x59, G: 0xdb, B: 0xef}).BackgroundColor(ansi.RGBColor{R: 0x16, G: 0x31, B: 0x39})
	successStyle   = ansi.NewStyle().ForegroundColor(ansi.Green)
	warningStyle   = headingStyle.ForegroundColor(ansi.Yellow)
	errorStyle     = headingStyle.ForegroundColor(ansi.Red)
	secondaryStyle = ansi.NewStyle().Faint()
)

const (
	productName = "Red Hat OpenShift AI"
	headerWidth = 76
)

func (m *ui) styled(style ansi.Style, text string) string {
	if !m.color || m.noColor || text == "" {
		return text
	}
	return style.Styled(text)
}

// PNG rendered from the official artwork, embedded for offline use.
// https://www.redhat.com/rhdc/managed-files/Logo-Red_Hat-Hat_icon-Standard-RGB.svg
//
//go:embed red-hat.png
var hatPNG []byte

var welcomeHat = sync.OnceValue(func() image.Image {
	img, _ := png.Decode(bytes.NewReader(hatPNG))
	return img
})

func (m *ui) welcome() bool {
	return m.atHome() && !m.welcomeDismissed && !m.help && (m.live == nil || !m.live.targetDetails)
}

// Each row uses Unicode block elements available in JetBrains Mono.
// The masks sample the embedded fedora at the terminal cell aspect ratio.
var (
	wordmark = []string{
		"█████▄  ██  ██   ▄███▄   ██████",
		"██  ██  ██▄▄██  ██   ██    ██",
		"█████▀  ██▀▀██  ███████    ██",
		"██ ▀█▄  ██  ██  ██   ██  ██████",
	}
	smallHat = []string{
		"   ▗▇▆▇█▆▅▃",
		" ▁▂▐███████▎",
		"▇██▃▔▀▀████▘▂",
		"▝▀███▆▅▄▃▃▄▟█▙",
		"   ▔▀▀▜█████▛▘",
	}
	mediumHat = []string{
		"    ▗▇▆▆█▆▅▃",
		"   ▗████████▋",
		"▄▆▇▎▀▜███████▏",
		"▜███▅▃▁▔▀▀▀▀▔▐▅▖",
		" ▝▀████▇▆▆▆▆▇██▉",
		"    ▔▀▀▜██████▀▘",
	}
	largeHat = []string{
		"     ▅▇▆▅█▇▆▄▂",
		"    ▗█████████▙",
		" ▃▄▄▝██████████▍",
		"████▃ ▔▀▀██████▘▃",
		"▝▜████▆▄▂▁    ▁▄██▖",
		"  ▔▀██████████████▊",
		"     ▔▔▀▀▜██████▛▀",
	}
)

// Reserve ten rows for scenarios before sizing the banner. Longer catalogs
// scroll without moving the artwork as the filter changes.
func (m *ui) pickerBanner(width, height int) (lines []string, images []tea.Image) {
	if !m.welcome() || height < 10 {
		return nil, nil
	}
	count := len(m.contexts)
	if m.live != nil {
		// Reserve the column header, demo and its separator. The compact
		// table also puts the focused user on a separate line.
		count = max(6, len(m.live.targets)+3)
		if m.pickerColumns().user == 0 {
			count++
		}
	}
	rows := min(count, max(10, height-11)) // Eight banner lines plus three fixed rows.
	room := height - rows - 3
	if m.live != nil && height <= 16 {
		room = min(room, 2)
	}
	if m.live == nil && width < contextColumns {
		room-- // The highlighted scenario gets its own line.
	}
	title := " " + m.styled(headingStyle, m.productTitle())
	// Keep long prerelease names out of the artwork. The version command
	// always reports the complete build identity.
	build := m.styled(secondaryStyle, ansi.Truncate("rhai "+buildInfo.Version, 22, "…"))
	label := "Local demo · No cluster connected"
	if m.live != nil && !m.live.rehearsal {
		label = "Live · Read-only discovery"
	}
	mode := " " + m.styled(secondaryStyle, label)
	color := m.color && !m.noColor
	var mark []string
	switch {
	case color && width >= 66 && height >= 22 && room >= 8:
		mark = mediumHat
		if width >= 80 && height >= 24 {
			mark = largeHat
		}
		for _, row := range wordmark {
			lines = append(lines, " "+row)
		}
		lines = append(lines, "", title+"   "+build, mode)
	case color && width >= 60 && height >= 18 && room >= 5:
		mark = smallHat
		lines = []string{"", title, " " + build, mode, ""}
	default:
		if ansi.StringWidth(title)+3+ansi.StringWidth(build) <= width {
			title += "   " + build
		}
		lines = []string{title, mode}
	}
	right := min(width-2, headerWidth)
	// In short panes, prioritize the compact hat and cluster rows.
	if height >= 16 && len(lines) < room && (len(mark) == 0 || len(lines)+1 < room) {
		lines = append(lines, m.divider(width))
	}
	top := 0
	if len(lines) < room && (len(mark) > 0 || height > 16) {
		lines = append([]string{""}, lines...)
		top = 1
	}
	if len(mark) == 0 {
		return lines, nil
	}

	// Use one rectangle for the native image and Unicode fallback, including
	// the top margin. Detection must not move the picker or cover its text.
	cols := 0
	for _, row := range mark {
		cols = max(cols, ansi.StringWidth(row))
	}
	x := right - cols
	if m.graphics {
		if img := welcomeHat(); img != nil {
			return lines, []tea.Image{{Image: img, X: x, Y: top, Width: cols, Height: len(mark)}}
		}
	}
	for i, row := range mark {
		line := lines[top+i]
		padding := max(0, x-ansi.StringWidth(line))
		lines[top+i] = line + strings.Repeat(" ", padding) + m.styled(hatStyle, row)
	}
	return lines, nil
}

func (m *ui) divider(width int) string {
	return " " + m.styled(secondaryStyle, strings.Repeat("─", max(0, min(width-2, headerWidth))))
}

// Keep the welcome typography after selection without repeating the artwork.
func (m *ui) productTitle() string {
	if m.live != nil {
		if m.live.rehearsal || m.live.report.ClusterID != "" && !m.live.report.Failed && !hasInstallationRecords(m.live.report) && m.screen != screenContext && m.screen != screenReading {
			return "RHAI Inference"
		}
		if m.live.report.Installation == nil || m.screen == screenContext || m.screen == screenReading {
			return "Red Hat AI"
		}
	}
	return productName
}

// Leave short panes room for the target, approval digest and keyboard hints.
func (m *ui) taskBanner(width, height int) []string {
	if width < 34 || height < 14 || (height < 16 && m.screen != screenCluster && m.screen != screenRelease) {
		return nil
	}
	right := min(width-2, headerWidth)
	title := m.styled(headingStyle, m.productTitle())
	mode := "Local demo"
	if m.live != nil && !m.live.rehearsal {
		mode = "Live · Read-only"
		if m.testTarget() {
			mode = "Live · Test install"
		}
		switch m.live.page {
		case "install-confirm":
			mode = "Live · Confirm"
		case "install-run":
			mode = "Live · Installing"
		case "install-complete", "install-incomplete":
			mode = "Live · Result"
		}
	}
	build := "   rhai " + buildInfo.Version
	if ansi.StringWidth(title+build+mode)+3 <= right {
		title += m.styled(secondaryStyle, build)
	}
	gap := max(1, right-ansi.StringWidth(title+mode))
	lines := []string{" " + title + strings.Repeat(" ", gap) + m.styled(secondaryStyle, mode), m.divider(width)}
	if m.live != nil && m.screen == screenStatus && height < 18 {
		return lines[:1]
	}
	if height >= 18 {
		lines = append([]string{""}, lines...)
	}
	return lines
}

func (m *ui) menuLine(label string, focused bool) string {
	if focused {
		if m.color && !m.noColor {
			row := " > " + label
			padding := max(0, min(m.width-2, headerWidth)+1-ansi.StringWidth(row))
			return m.styled(rowFocusStyle, row+strings.Repeat(" ", padding))
		}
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
		case m.live != nil && line == "Fresh install Blocked":
			lines[i] = m.styled(errorStyle, line)
		case m.live != nil && strings.HasPrefix(line, "Warning "):
			lines[i] = m.styled(warningStyle, line)
		case m.live != nil && (line == "Impact" || line == "Recommended action" || line == "Existing installation" || line == "Cluster" || line == "Cluster warnings" || line == "Control plane health" || line == "Preview limitation" || line == "Passed checks"):
			lines[i] = m.styled(headingStyle, line)
		case m.live != nil && (m.live.page == "resources" || m.live.page == "ownership") && !strings.HasPrefix(line, " "):
			lines[i] = m.styled(headingStyle, line)
		case strings.HasPrefix(line, "Readiness    "), m.live != nil && (strings.HasPrefix(line, "Installation  ") || strings.HasPrefix(line, "Status        ") || strings.HasPrefix(line, "Fresh install ") || line == "Ownership verification required" || m.live.page == "installation" && strings.Contains(line, " · ")):
			style := warningStyle
			if strings.HasSuffix(line, " Ready") {
				style = successStyle
			}
			lines[i] = m.styled(style, line)
		case strings.HasPrefix(line, "> "):
			lines[i] = m.styled(focusStyle, line)
		case strings.HasPrefix(line, "! "):
			lines[i] = m.styled(warningStyle, line)
		case strings.HasPrefix(line, "○ "):
			lines[i] = m.styled(headingStyle, line)
		case strings.HasPrefix(line, "✓ "):
			lines[i] = m.styled(successStyle, "✓") + strings.TrimPrefix(line, "✓")
		case strings.HasPrefix(line, "✗ "):
			lines[i] = m.styled(errorStyle, line)
		case strings.HasPrefix(line, "+ "):
			lines[i] = m.styled(successStyle, "+") + line[1:]
		case strings.HasPrefix(line, "− "):
			lines[i] = m.styled(errorStyle, line)
		case strings.HasPrefix(line, "[x] "):
			lines[i] = m.styled(successStyle, "[x]") + line[3:]
		case strings.HasPrefix(line, "Rollback available"), strings.HasPrefix(line, "Rollback closes"), strings.HasPrefix(line, "Target apply failed"):
			lines[i] = m.styled(warningStyle, line)
		case strings.HasPrefix(line, "  Fault "):
			lines[i] = m.styled(errorStyle, line)
		case line == "Changes" || line == "Shared providers" || line == "Feature bundles" ||
			line == "Shared prerequisites" || line == "Before installation" ||
			line == "Target details" || line == "Next step" || line == "Last committed installation" ||
			line == "Active run" || line == "Last run" || line == "Verification" ||
			strings.HasPrefix(line, "Observed bundle conditions · "):
			lines[i] = m.styled(headingStyle, line)
		}
	}
	return strings.Join(lines, "\n")
}

func (m *ui) hints(width int, footer string) string {
	if m.live != nil && m.live.page == "feature-bundles" && !m.help && width < 52 {
		return " Space Toggle  Enter  Esc Back"
	}
	if m.live != nil && m.screen == screenStatus && m.live.warning != nil && !m.help && width < ansi.StringWidth(footer)+1 {
		hint := "d Details"
		if m.details {
			hint = "d Warning"
		}
		if len(m.live.warning.items) > 1 {
			hint = "←→ Warnings  " + hint
		}
		if strings.Contains(footer, "PgUp/PgDn") {
			hint = "PgUp/PgDn  " + hint
		} else {
			hint = "↑↓  Enter  " + hint
		}
		return " " + hint + "  Esc Back"
	}
	if width < ansi.StringWidth(footer)+1 {
		footer = strings.ReplaceAll(footer, "    ", "  ")
		if m.live != nil && m.screen == screenContext && !m.filtering && !m.help {
			footer = strings.TrimSuffix(footer, "  ? Help")
			if ansi.StringWidth(footer)+1 <= width {
				return " " + footer
			}
			footer = strings.ReplaceAll(footer, "↑↓ Move  / Filter  ", "/ Find  ")
			if ansi.StringWidth(footer)+1 > width {
				footer = strings.ReplaceAll(footer, "/ Find  ", "/  ")
			}
			return " " + footer
		}
		if ansi.StringWidth(footer)+1 > width {
			footer = "↑↓ Move  Enter Select  Esc Back  ?"
			if m.screen == screenContext {
				footer = "/ Find  Enter Select  " + m.pickerEscape() + "  ?"
				if m.live == nil && m.atHome() {
					footer = "/ Find  Enter  f Files  " + m.pickerEscape() + "  ?"
					if width >= 54 {
						footer = "↑↓ Move  / Find  Enter Select  f Files  " + m.pickerEscape() + "  ?"
					} else if ansi.StringWidth(footer)+1 > width {
						footer = "/ Find  Enter  f Files  " + m.pickerEscape()
					}
				}
			}
			if m.screen == screenBundles {
				footer = "/ Find  Space Toggle  " + m.bundleEnter() + "  " + m.pickerEscape() + "  ?"
				if ansi.StringWidth(footer)+1 > width {
					footer = "Space  " + m.bundleEnter() + "  " + m.pickerEscape()
				}
				if ansi.StringWidth(footer)+1 > width {
					footer = m.bundleEnter() + "  " + m.pickerEscape()
				}
			}
			if m.editingPath() {
				footer = "←/→ Move  Enter Save  Esc Back"
				if m.screen == screenOutput {
					footer = "←/→ Move  Enter Use  Esc Back"
				}
			}
			if m.supportsDetails() {
				footer = "Enter Select  " + m.detailHint() + "  Esc Back"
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
