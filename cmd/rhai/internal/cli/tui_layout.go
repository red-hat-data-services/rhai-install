package cli

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func contextState(c mock.Cluster) string {
	state := "Empty · ready to install"
	if c.Context == "demo-gitops" {
		state = "Empty · GitOps rehearsal"
	}
	if inst := c.Installation; inst != nil {
		state = inst.Release + " · " + deployerLabel(inst.Manager)
	}
	if pendingRun(c) {
		state = c.Run.Checkpoint + " · recovery available"
	}
	return state
}

func (m *ui) contextMenu() []menuItem {
	items := make([]menuItem, 0, len(m.contexts))
	for _, c := range m.contexts {
		state := contextState(c)
		if !m.matches(c.Context + " · " + state) {
			continue
		}
		if len(items) != m.cursor {
			style := secondaryStyle
			if pendingRun(c) {
				style = warningStyle
			}
			state = m.styled(style, state)
		}
		label := c.Context + " · " + state
		if m.width >= 66 {
			label = fmt.Sprintf("%-29s %s", c.Context, state)
		}
		items = append(items, menuItem{label, c.Context})
	}
	return items
}

func (m *ui) matches(label string) bool {
	return strings.Contains(strings.ToLower(label), strings.ToLower(m.filter))
}

func (m *ui) editFilter(key tea.KeyPressMsg) tea.Cmd {
	switch key.String() {
	case "esc":
		m.filter = ""
		m.filtering = false
	case "enter":
		m.filtering = false
		return nil
	case "backspace":
		runes := []rune(m.filter)
		if len(runes) > 0 {
			m.filter = string(runes[:len(runes)-1])
		}
	default:
		m.filter += key.Text
	}
	m.cursor = 0
	return nil
}

func (m *ui) selectedIDs() []string {
	ids := []string{}
	for _, b := range m.bundles {
		if m.selected[b.ID] {
			ids = append(ids, b.ID)
		}
	}
	return ids
}

func (m *ui) bundleMenu() []menuItem {
	effective := mock.Expand(m.bundles, m.selectedIDs())
	var items []menuItem
	for _, b := range m.bundles {
		if !m.matches(b.ID + " " + b.Label + " " + strings.Join(b.Components, " ")) {
			continue
		}
		mark := "[ ]"
		label := b.Label
		if m.selected[b.ID] {
			mark = "[x]"
		} else if slices.Contains(effective, b.ID) {
			mark = "[+]"
			label += " · required by " + mock.RequiredBy(m.bundles, effective, b.ID)
		}
		if b.SupportLevel == "Technology Preview" {
			label += " · TP"
		}
		items = append(items, menuItem{mark + " " + label, b.ID})
	}
	return items
}

func (m *ui) bundleSummary() (string, string) {
	release := m.flow.request.Release
	if release == "" {
		release = mock.DefaultRelease(m.cluster, m.flow.request.Operation)
	}
	ids := m.selectedIDs()
	effective := mock.Expand(m.bundles, ids)
	summary := fmt.Sprintf("%s · %d selected · %d required", release, len(ids), len(effective)-len(ids))
	if m.flow.context != "" {
		summary = m.flow.context + " · " + summary
	}
	items := m.menu()
	if m.cursor >= len(items) {
		return summary, ""
	}
	id := items[m.cursor].key
	for _, bundle := range m.bundles {
		if bundle.ID != id {
			continue
		}
		hint := bundle.ID + " · " + bundle.Selection + " · " + bundle.SupportLevel
		if len(bundle.Requires) > 0 {
			hint += " · requires " + strings.Join(bundle.Requires, ", ")
		}
		preview := []string{hint, "Components · " + strings.Join(bundle.Components, ", ")}
		if slices.Contains(effective, "model-serving") && m.flow.action != "images" {
			preview = append(preview, "Reuse Gateway API · platform")
		}
		if slices.Contains(effective, "distributed-training") && m.flow.action != "images" {
			preview = append(preview, "Reuse Kueue · external")
		}
		if consumers := mock.OpenShellBundles(m.bundles, effective); len(consumers) > 0 && m.flow.action != "images" {
			if len(consumers) > 1 {
				preview = append(preview, "Shared OpenShell release · "+strings.Join(consumers, ", "))
			}
			switch m.cluster.Provider {
			case "external", "installer":
				preview = append(preview, "Reuse Agent Sandbox · "+m.cluster.Provider)
			case "denied", "incompatible":
				preview = append(preview, "Agent Sandbox · administrator action required")
			default:
				preview = append(preview, "Agent Sandbox · provider choice required")
			}
		}
		return summary, strings.Join(preview, "\n")
	}
	return summary, ""
}

func fitLines(lines []string, width, height int) string {
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "…")
	}
	return strings.Join(lines[:min(height, len(lines))], "\n")
}

type scrollBounds struct {
	rows int
	end  int
}

func (m *ui) render(title, header, body, note, footer string) (tea.View, scrollBounds) {
	var bounds scrollBounds
	width, height := m.width, m.height
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	var content string
	switch {
	case m.help:
		shortcuts := strings.Split(footer, "    ")
		shortcuts = append(shortcuts, "PgUp/PgDn Scroll content", "Ctrl+C Exit")
		if m.screen == screenReview && m.flow.action != "apply" && m.plan.Payload.Operation == "upgrade" && m.plan.Payload.Deployer == "direct" {
			shortcuts = append(shortcuts, "p Toggle pause before commit")
		}
		lines := []string{" " + m.styled(headingStyle, "Keyboard shortcuts"), ""}
		for _, hint := range shortcuts {
			lines = append(lines, "  "+m.hints(width, hint))
		}
		lines = append(lines, "", " Esc Close")
		content = fitLines(lines, width, height)
	default:
		content, bounds = m.panel(width, height, title, header, body, note, footer)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view, bounds
}

func (m *ui) panel(width, height int, title, header, body, note, footer string) (string, scrollBounds) {
	var bounds scrollBounds
	style := headingStyle
	switch {
	case m.screen == screenBlocked || (m.screen == screenResult && m.runError != nil):
		style = errorStyle
	case m.screen == screenProvision:
		style = warningStyle
	}
	var lines []string
	if m.atHome() && !m.welcomeDismissed {
		lines = m.pickerBanner(width, height)
	}
	titleLine := len(lines)
	heading := " " + m.styled(style, title)
	if titleLine == 0 {
		heading += m.styled(secondaryStyle, "  · mock")
	}
	items := m.menu()
	if m.atHome() && width >= 48 {
		count := fmt.Sprintf("%d available", len(m.contexts))
		if m.filter != "" {
			count = fmt.Sprintf("%d of %d", len(items), len(m.contexts))
		}
		heading += m.styled(secondaryStyle, "  ·  "+count)
	}
	lines = append(lines, heading)
	if m.filtering || m.filter != "" {
		lines = append(lines, " / "+m.filter)
	}
	if m.filtering {
		footer = "Enter Apply filter    Esc Clear"
	} else if m.screen != screenProgress && m.screen != screenOutput {
		footer += "    ? Help"
	}
	if m.filter != "" && len(items) == 0 {
		body = "No matches. Esc clears the filter."
	}
	if m.screen == screenReview && width < 86 {
		note = m.plan.Digest
	}
	var tail []string
	if note != "" {
		tail = strings.Split(ansi.Hardwrap(note, width, true), "\n")
	}
	if footer != "" {
		tail = append(tail, m.hints(width, footer))
	}
	// Reserve the digest and keyboard actions before allocating the scrolling region.
	bodyReserve := 5
	if m.screen == screenContext {
		bodyReserve = 0
	} else if m.screen == screenBundles {
		bodyReserve = 8
	}
	menuRows := min(len(items), max(1, height-len(lines)-len(tail)-bodyReserve))
	available := height - len(lines) - len(tail) - menuRows
	if available > 5 && len(items) > 0 && (header != "" || body != "") {
		lines = append(lines, "")
		available--
	}
	// Keep the approval target visible while the user scrolls through changes.
	if m.screen == screenReview {
		target, rest, _ := strings.Cut(header, "\n")
		pinned := strings.Split(ansi.Wrap(target, max(1, width-1), ""), "\n")
		if len(pinned)+2 <= available {
			for _, line := range pinned {
				lines = append(lines, " "+line)
			}
			header = rest
			available -= len(pinned)
		}
	}
	text := strings.TrimSpace(header + "\n" + body)
	if text != "" {
		wrapped := strings.Split(ansi.Wrap(text, max(1, width-1), ""), "\n")
		if len(wrapped) < available && len(items) > 0 {
			available--
		}
		available = max(1, available)
		if len(wrapped) > available {
			bounds = scrollBounds{rows: available, end: len(wrapped) - available}
			offset := min(m.scroll, bounds.end)
			indicator := fmt.Sprintf("  %d–%d/%d", offset+1, offset+available, len(wrapped))
			if ansi.StringWidth(lines[titleLine])+len(indicator) <= width {
				lines[titleLine] += indicator
			}
			if footer != "" && !m.filtering {
				hint := "PgUp/PgDn Scroll    Enter Select    ? Help"
				if m.supportsDetails() {
					hint = "PgUp/PgDn Scroll    " + m.detailHint() + "    Enter Select    Esc Back    ? Help"
					if width < 60 {
						hint = "PgUp/PgDn Scroll  " + m.detailHint() + "  ? Help"
					}
				}
				tail[len(tail)-1] = m.hints(width, hint)
			}
			wrapped = wrapped[offset : offset+available]
		}
		for _, line := range wrapped {
			lines = append(lines, " "+m.bodyStyle(line))
		}
	}
	if len(items) > 0 {
		if len(lines)+len(tail)+menuRows < height {
			lines = append(lines, "")
		}
		first := max(0, min(m.cursor-menuRows/2, len(items)-menuRows))
		for i, item := range items[first : first+menuRows] {
			lines = append(lines, m.menuLine(item.label, i+first == m.cursor))
		}
		if menuRows < len(items) {
			lines[titleLine] += fmt.Sprintf("  %d/%d", m.cursor+1, len(items))
		}
	}
	if len(lines)+len(tail) < height && len(tail) > 0 {
		lines = append(lines, "")
	}
	return fitLines(append(lines, tail...), width, height), bounds
}
