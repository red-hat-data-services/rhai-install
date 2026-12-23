package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

const (
	contextColumns = 54
	scenarioColumn = 32 // Three cells for focus, then the context and a gutter.
)

func (m *ui) bundleEnter() string {
	if m.flow.dryRun {
		if m.flow.output != "" {
			return "Enter Save preview"
		}
		return "Enter Preview"
	}
	return "Enter Review"
}

func (m *ui) pickerEscape() string {
	if m.filter != "" || m.filtering {
		return "Esc Clear"
	}
	if m.atHome() {
		return "Esc Exit"
	}
	if m.screen == screenBundles && m.editing == nil && len(m.releases) > 0 {
		return "Esc Release"
	}
	return "Esc Back"
}

func contextState(c core.Cluster) string {
	if pendingRun(c) {
		if c.Run.Fault == "TARGET_APPLY_FAILED" && c.Run.Plan.Payload.SourceManager == "OLM" {
			return "Recover OLM handoff"
		}
		return "Review " + c.Run.Checkpoint + " run"
	}
	inst := c.Installation
	if inst == nil {
		if c.ResolveDeployer("") == "argocd" {
			return "Rehearse GitOps"
		}
		return "Fresh install"
	}
	switch inst.Manager {
	case "argocd":
		return "GitOps · " + inst.Release
	case "direct":
		return "Manage Helm · " + inst.Release
	case "OLM":
		if blocker := c.Capabilities.Blocker; blocker != nil {
			if blocker.Reason == "OLM_UPGRADE_REQUIRED" {
				return "Upgrade via OLM first"
			}
			return "Conversion blocked"
		}
		return "Convert OLM · " + inst.Release
	case "standalone Helm":
		switch c.Provider {
		case "external", "installer":
			return "Reuse Agent Sandbox"
		case "denied":
			return "Access denied"
		case "incompatible":
			return "Provider conflict"
		default:
			return "Missing Agent Sandbox"
		}
	default:
		return deployerLabel(inst.Manager) + " · " + inst.Release
	}
}

func (m *ui) contextMenu() []menuItem {
	items := make([]menuItem, 0, len(m.contexts))
	for _, c := range m.contexts {
		state := contextState(c)
		search := c.Context + " · " + state
		if inst := c.Installation; inst != nil {
			search += " " + inst.Release + " " + deployerLabel(inst.Manager)
		} else {
			search += " empty"
		}
		if pendingRun(c) {
			search += " " + c.Run.Checkpoint + " recovery"
		}
		if !m.matches(search) {
			continue
		}
		// Keep the full release visible even for longer Early Access versions.
		if m.width >= contextColumns && scenarioColumn+ansi.StringWidth(state) > m.width {
			state = strings.TrimPrefix(state, "Manage ")
		}
		if len(items) != m.cursor {
			style := secondaryStyle
			if pendingRun(c) {
				style = warningStyle
			}
			state = m.styled(style, state)
		}
		label := c.Context + " · " + state
		if m.width >= contextColumns {
			label = fmt.Sprintf("%-*s%s", scenarioColumn-3, c.Context, state)
		} else if m.width > 0 {
			label = c.Context
		}
		items = append(items, menuItem{label, c.Context})
	}
	return items
}

// Match the picker's two columns when the full set of hints fits.
func (m *ui) clusterActionLabel(item menuItem, focused bool, width int) string {
	const column = 40
	if width < 66 {
		return item.label
	}
	hint := map[string]string{
		"install":       "Release and bundles",
		"prerequisites": "Cluster dependencies",
		"refresh":       "Repeat discovery",
		"configure":     "Change the selection",
		"upgrade":       "Review target release",
		"convert":       "Retain workloads",
		"status":        "Health and ownership",
		"doctor":        "Find the next step",
		"collect":       "Save local evidence",
		"switch":        "Back to demo clusters",
		"commit":        "Close rollback window",
		"rollback":      "Restore prior state",
		"resume":        "Check the target again",
	}[item.key]
	if item.key == "prerequisites" && m.cluster.Installation != nil && m.cluster.Installation.Manager == "OLM" {
		hint = "External prerequisites"
	}
	if item.key == "rollback" && !pendingRun(m.cluster) {
		hint = "Review a new plan"
	}
	if hint == "" {
		return item.label
	}
	if !focused {
		hint = m.styled(secondaryStyle, hint)
	}
	return fmt.Sprintf("%-*s%s", column-3, item.label, hint)
}

func (m *ui) matches(label string) bool {
	return strings.Contains(strings.ToLower(label), strings.ToLower(m.filter))
}

func (m *ui) clearFilter() {
	m.filter, m.filtering, m.cursor = "", false, 0
	if m.live != nil {
		m.cursor = m.live.filterOrigin
	}
}

func (m *ui) editFilter(key tea.KeyPressMsg) tea.Cmd {
	switch key.String() {
	case "esc":
		m.clearFilter()
		return nil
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
	if m.live != nil && m.filter == "" {
		m.cursor = m.live.filterOrigin
	}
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

// Headings are presentation only. Keep the filter, cursor and activation
// indexed by bundle even when one group scrolls out of view.
func (m *ui) bundleRows() ([]menuItem, []string) {
	var items []menuItem
	var groups []string
	for _, row := range mock.BundleChoices(m.cluster, m.bundles, m.selectedIDs()) {
		if !matchesBundle(row.Bundle, m.filter) {
			continue
		}
		group, state, mark := "Available", "", "[ ]"
		if row.Installed {
			group = "Installed"
		}
		if row.Selected {
			mark = "[x]"
		} else if row.Included {
			mark = "[+]"
		}
		switch {
		case row.Blocked:
			group, state = "Requires attention", "Admin required"
			if !row.Selected {
				mark = "[-]"
			}
		case row.Installed && !row.Included:
			state = "Will be removed"
		case row.RequiredBy != "" && !row.Selected:
			state = "Required by " + row.RequiredBy
		case row.Selected && !row.Installed:
			state = "Will be added"
			if m.cluster.Installation == nil && row.Selection == "default" {
				state = "Default"
			}
		case len(row.Requires) > 0 && !row.Included:
			state = "Requires " + row.Requires[0]
		case m.flow.action != "images" && slices.Contains(row.Components, "openshell"):
			state = "Requires Agent Sandbox"
			if m.cluster.Provider == "external" || m.cluster.Provider == "installer" {
				state = "Reuse Agent Sandbox"
			}
		}
		label := mark + " " + row.Label
		if m.width > 0 && m.width < 39 && row.ID == "agent-sandboxing" {
			label = mark + " Agent sandboxing"
		}
		if row.SupportLevel == "Technology Preview" {
			label += " · TP"
		}
		if state != "" && m.flow.action != "images" {
			if m.width >= 68 {
				label = fmt.Sprintf("%-36s %s", label, state)
			} else if ansi.StringWidth(label+state)+6 <= m.width {
				label += " · " + state
			} else if row.Installed && !row.Included {
				label = "[-] " + row.Label + " · remove"
			}
		}
		items = append(items, menuItem{label, row.ID})
		groups = append(groups, group)
	}
	return items, groups
}

// Describe the focused row even before it is selected. The review screen
// resolves the combined plan, including providers shared by other bundles.
func (m *ui) bundlePreview(id string, width int) []string {
	for _, b := range m.bundles {
		if b.ID != id {
			continue
		}
		support := b.SupportLevel
		if width < 60 && support == "Technology Preview" {
			support = "TP"
		}
		hint := b.ID + " · " + b.Selection + " · " + support
		if ansi.StringWidth(hint)+1 > width {
			hint = b.ID + " · " + support
		}
		components := strings.Join(b.Components, ", ")
		if ansi.StringWidth(components)+14 <= width {
			components = "Components · " + components
		}
		lines := []string{" " + m.styled(headingStyle, hint), " " + m.styled(secondaryStyle, components)}
		requirement := ""
		if len(b.Requires) > 0 {
			requirement = "Requires " + strings.Join(b.Requires, ", ")
			if !m.selected[b.Requires[0]] {
				requirement = "Includes " + b.Requires[0] + " automatically"
			}
		}
		if m.flow.action != "images" {
			switch {
			case b.ID == "model-serving":
				requirement = "Reuse Gateway API · platform"
				if by := core.RequiredBy(m.bundles, core.Expand(m.bundles, m.selectedIDs()), id); by != "" {
					requirement = "Required by " + by
				}
			case b.ID == "distributed-training":
				requirement = "Reuse Kueue · external"
			case slices.Contains(b.Components, "openshell"):
				switch m.cluster.Provider {
				case "external", "installer":
					requirement = "Reuse Agent Sandbox · " + m.cluster.Provider
				case "denied", "incompatible":
					requirement = m.styled(warningStyle, "Agent Sandbox · admin required")
				default:
					requirement = "Requires Agent Sandbox"
					if width >= 54 {
						requirement += " · provider choice required"
					}
					requirement = m.styled(warningStyle, requirement)
				}
			}
		}
		if inst := m.cluster.Installation; inst != nil && !m.selected[id] && slices.Contains(inst.Bundles, id) && !slices.Contains(core.Expand(m.bundles, m.selectedIDs()), id) {
			requirement = m.styled(warningStyle, "Remove · retain customer data")
		}
		if requirement != "" {
			lines = append(lines, " "+requirement)
		}
		return lines
	}
	return nil
}

func (m *ui) bundlePanel(width, height int, title, footer string) string {
	items, groups := m.bundleRows()
	release := m.flow.request.Release
	if release == "" {
		release = m.store.DefaultRelease(m.cluster.State, m.flow.request.Operation)
	}
	ids := m.selectedIDs()
	summary := fmt.Sprintf("%s · %d selected", release, len(ids))
	effective := core.Expand(m.bundles, ids)
	if required := len(effective) - len(ids); required > 0 {
		summary += fmt.Sprintf(" · %d required", required)
	}
	if inst := m.cluster.Installation; inst != nil {
		previous := core.Expand(m.bundles, inst.Bundles)
		added, removed := core.BundleChanges(previous, effective)
		if len(added)+len(removed) > 0 {
			delta := fmt.Sprintf(" · +%d −%d", len(added), len(removed))
			if ansi.StringWidth(summary+delta)+1 <= width {
				summary += delta
			}
		}
	}
	lines := m.taskBanner(width, height)
	heading := " " + m.styled(headingStyle, title)
	if len(lines) == 0 {
		heading += m.styled(secondaryStyle, " · mock")
	}
	lines = append(lines, heading)
	if ctx := m.flow.context; ctx != "" {
		if ansi.StringWidth(ctx+summary)+4 > width {
			lines = append(lines, " "+ctx)
		} else {
			summary = ctx + " · " + summary
		}
	}
	lines = append(lines, " "+m.styled(secondaryStyle, summary))
	if height >= 18 {
		lines = append(lines, "")
	}
	search := "/ Find a bundle or component"
	if width >= 55 {
		example := "kserve"
		if slices.ContainsFunc(m.bundles, func(b core.Bundle) bool { return matchesBundle(b, "openshell") }) {
			example = "openshell"
		}
		search += "   ·   Try “" + example + "”"
	}
	outside := ""
	if m.filtering || m.filter != "" {
		search = "/ " + m.filter
		hidden := len(ids)
		for _, item := range items {
			if m.selected[item.key] {
				hidden--
			}
		}
		if hidden > 0 {
			outside = fmt.Sprintf("%d selected outside this filter", hidden)
		}
	}
	lines = append(lines, " "+m.styled(focusStyle, search))
	if outside != "" {
		lines = append(lines, " "+m.styled(secondaryStyle, outside))
	}
	if m.filtering {
		footer = "Enter Apply filter    Esc Clear"
	} else {
		footer += "    ? Help"
	}
	hint := m.hints(width, footer)
	if m.cursor >= len(items) {
		return fitLines(append(lines, "", " No matches. Esc clears the filter.", "", hint), width, height)
	}
	preview := m.bundlePreview(items[m.cursor].key, width)
	// Budget for the focused preview and footer first. Keep a heading
	// visible for the first group even when starting midway through it.
	budget := max(1, height-len(lines)-6)
	grouped := budget >= 3 && (m.cluster.Installation != nil || groups[len(groups)-1] == "Requires attention")
	rows := min(len(items), budget)
	var first, end int
	for {
		first = max(0, min(m.cursor-rows/2, len(items)-rows))
		end = first + rows
		used := rows
		if grouped {
			for i := first; i < end; i++ {
				if i == first || groups[i] != groups[i-1] {
					used++
				}
			}
		}
		if used <= budget {
			break
		}
		rows--
	}
	for i := first; i < end; i++ {
		if grouped && (i == first || groups[i] != groups[i-1]) {
			lines = append(lines, " "+m.styled(headingStyle, groups[i]))
		}
		lines = append(lines, m.menuLine(items[i].label, i == m.cursor))
	}
	count := fmt.Sprintf("%d–%d of %d", first+1, end, len(items))
	if first > 0 {
		count += fmt.Sprintf("  ↑ %d above", first)
	}
	if end < len(items) {
		count += fmt.Sprintf("  ↓ %d more", len(items)-end)
	}
	lines = append(lines, " "+m.styled(secondaryStyle, count), m.divider(width))
	lines = append(lines, preview...)
	if len(lines)+1 < height {
		lines = append(lines, "")
	}
	return fitLines(append(lines, hint), width, height)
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
	var images []tea.Image
	switch {
	case m.help:
		shortcuts := strings.Split(footer, "    ")
		shortcuts = append(shortcuts, "PgUp/PgDn Scroll content", "Ctrl+C Exit")
		if m.screen == screenReview && len(m.plan.Payload.Changes) > 0 && m.flow.action != "apply" && m.plan.Payload.Operation != "install" && m.plan.Payload.Deployer == "direct" {
			shortcuts = append(shortcuts, "p Toggle pause before commit")
		}
		lines := []string{" " + m.styled(headingStyle, "Keyboard shortcuts"), ""}
		for _, hint := range shortcuts {
			lines = append(lines, "  "+m.hints(width, hint))
		}
		lines = append(lines, "", " Esc Close")
		content = fitLines(lines, width, height)
	case m.screen == screenBundles:
		content = m.bundlePanel(width, height, title, footer)
	default:
		content, bounds, images = m.panel(width, height, title, header, body, note, footer)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	view.Images = images
	return view, bounds
}

func (m *ui) panel(width, height int, title, header, body, note, footer string) (string, scrollBounds, []tea.Image) {
	var bounds scrollBounds
	style := headingStyle
	switch {
	case m.live != nil && m.screen == screenStatus && m.live.warning != nil:
		style = warningStyle
		if m.live.warning.current().blocked {
			style = errorStyle
		}
	case m.live != nil && m.screen == screenStatus && m.live.report.Failed:
		style = errorStyle
	case (m.screen == screenBlocked && m.problem.Dependency == "") || (m.screen == screenResult && m.runError != nil):
		style = errorStyle
	case m.screen == screenProvision || (m.screen == screenBlocked && m.problem.Dependency != ""):
		style = warningStyle
	case m.screen == screenResult:
		style = successStyle
	}
	lines, images := m.pickerBanner(width, height)
	if !m.welcome() {
		lines = m.taskBanner(width, height)
	}
	titleLine := len(lines)
	if m.screen == screenReview && width < 48 && len(m.plan.Payload.Changes) > 0 {
		title = "Review plan"
	}
	heading := " " + m.styled(style, title)
	if titleLine == 0 && m.screen != screenResult && m.screen != screenProgress {
		label := "  · mock"
		if m.live != nil && !m.live.rehearsal {
			label = "  · live"
		}
		heading += m.styled(secondaryStyle, label)
	}
	if (m.screen == screenCluster || m.screen == screenRelease) && header != "" {
		context := "  ·  " + header
		if ansi.StringWidth(heading+context) <= width-1 {
			heading += m.styled(secondaryStyle, context)
		} else {
			lines = append(lines, heading)
			heading = " " + m.styled(secondaryStyle, header)
		}
		header = ""
	}
	items := m.menu()
	livePicker := m.live != nil && m.screen == screenContext
	targetDetails := livePicker && m.live.targetDetails
	if targetDetails {
		items = nil
	} else if livePicker && m.live.problem == nil {
		heading += m.styled(secondaryStyle, "  ·  "+m.pickerHeading(items))
	}
	if m.live == nil && m.atHome() && width >= 48 {
		count := fmt.Sprintf("%d available", len(m.contexts))
		if m.filter != "" {
			count = fmt.Sprintf("%d of %d", len(items), len(m.contexts))
		}
		heading += m.styled(secondaryStyle, "  ·  "+count)
	}
	lines = append(lines, heading)
	if m.live != nil && (m.screen == screenStatus || m.screen == screenSavePlan) {
		r := m.live.report
		target := targetLabel(r)
		if target != "" {
			lines = append(lines, " "+m.styled(secondaryStyle, compactLabel(target, max(1, width-2))))
		}
	}
	if !targetDetails && (m.filtering || m.filter != "") {
		query := " / " + m.filter
		// Short panes can show all matches by sharing the heading row.
		if m.atHome() && height <= 18 && ansi.StringWidth(heading+query)+2 <= width {
			lines[titleLine] += "  " + query
		} else {
			lines = append(lines, query)
		}
	}
	if m.filtering {
		footer = "Enter Apply filter    Esc Clear"
	} else if m.screen != screenProgress && !m.editingPath() && (m.live == nil || !m.live.installing()) {
		footer += "    ? Help"
	}
	if !targetDetails && m.filter != "" && len(items) == 0 {
		body = "No matches. Esc clears the filter."
	}
	if m.screen == screenReview && width < 86 && note != "" {
		note = m.plan.Digest
	}
	var tail []string
	if note != "" {
		tail = strings.Split(ansi.Hardwrap(note, width, true), "\n")
	}
	if m.editingPath() {
		tail = append(tail, m.pathLine(width))
	}
	if footer != "" {
		tail = append(tail, m.hints(width, footer))
	}
	if livePicker && len(items) > 0 && items[0].key != "demo" && m.live.problem == nil && len(lines)+len(tail)+1 < height {
		cols := m.pickerColumns()
		lines = append(lines, "   "+m.styled(secondaryStyle, strings.TrimRight(cols.row("Cluster", "Namespace", "User"), " ")))
	}
	// Reserve the digest and keyboard actions before allocating the scrolling region.
	bodyReserve := 5
	if m.screen == screenContext {
		bodyReserve = 0
	} else if m.screen == screenCluster && !pendingRun(m.cluster) {
		bodyReserve = 3
	}
	menuRows := min(len(items), max(1, height-len(lines)-len(tail)-bodyReserve))
	available := height - len(lines) - len(tail) - menuRows
	compactReview := height <= 18 && (m.screen == screenReview || m.live != nil && m.screen == screenStatus)
	if available > 5 && height > 16 && !compactReview && m.screen != screenCluster && len(items) > 0 && (header != "" || body != "") {
		lines = append(lines, "")
		available--
	}
	// Keep the target and consequences outside the scrollable evidence.
	if m.screen == screenReview || m.screen == screenRecovery || m.screen == screenArtifact {
		lineWidth := max(1, width-1)
		var output []string
		if m.flow.output != "" && (m.screen == screenArtifact || (m.screen == screenReview && m.plan.Payload.Deployer == "argocd")) {
			output = strings.Split(ansi.Hardwrap("Output  "+displayField(m.flow.output), lineWidth, true), "\n")
		}
		var pinned []string
		if header != "" {
			pinned = strings.Split(ansi.Wrap(header, lineWidth, ""), "\n")
		}
		if m.screen == screenReview && (width < 48 || len(pinned)+len(output) >= available) {
			pinned = strings.Split(ansi.Wrap(approvalSummary(m.plan.Payload, true), lineWidth, ""), "\n")
		}
		if len(output) > 0 {
			if len(output) > 1 && len(pinned)+len(output) >= available {
				// Keep the full path reachable even if it cannot fit above the changes.
				body = strings.Join(output, "\n") + "\n" + body
				output = []string{"Output  …/" + pathSuffix(displayField(filepath.Base(m.flow.output)), lineWidth-10)}
			}
			pinned = append(pinned, output...)
		}
		if len(pinned) < available || (len(pinned) == available && body == "") {
			for _, line := range pinned {
				lines = append(lines, " "+m.bodyStyle(line))
			}
			header = ""
			available -= len(pinned)
		} else if len(output) > 0 {
			header += "\n" + strings.Join(output, "\n")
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
			if ansi.StringWidth(lines[titleLine])+ansi.StringWidth(indicator) <= width {
				lines[titleLine] += indicator
			}
			if footer != "" && !m.filtering && !m.editingPath() {
				hint := "PgUp/PgDn Scroll    Enter Select    ? Help"
				if m.supportsDetails() {
					hint = "PgUp/PgDn Scroll    " + m.detailHint() + "    Enter Select    Esc Back    ? Help"
					if width < 66 {
						hint = "PgUp/PgDn  " + m.detailHint() + "  Enter  Esc Back  ?"
						if width < 45 {
							hint = "PgUp/PgDn  " + m.detailHint() + "  Esc  ?"
						}
					}
				}
				if m.live != nil && m.screen == screenStatus {
					if !m.supportsDetails() {
						hint = "PgUp/PgDn Scroll    Enter Select    Esc Back"
					} else if m.live.warning != nil && len(m.live.warning.items) > 1 {
						hint = "←→ Warnings    " + hint
					}
				}
				if targetDetails {
					hint = "PgUp/PgDn Scroll    Enter Inspect    Esc Back"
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
		if !m.atHome() && len(lines)+len(tail)+menuRows < height {
			lines = append(lines, "")
		}
		first := max(0, min(m.cursor-menuRows/2, len(items)-menuRows))
		for i, item := range items[first : first+menuRows] {
			focused := i+first == m.cursor
			label := item.label
			if m.screen == screenCluster {
				label = m.clusterActionLabel(item, focused, width)
			}
			if livePicker && item.key == "demo" && i > 0 && len(lines)+menuRows-i+len(tail) < height {
				lines = append(lines, "")
			}
			lines = append(lines, m.menuLine(label, focused))
		}
		if menuRows < len(items) {
			lines[titleLine] += fmt.Sprintf("  %d/%d", m.cursor+1, len(items))
		}
	}
	if len(lines)+len(tail) < height && len(tail) > 0 {
		lines = append(lines, "")
	}
	return fitLines(append(lines, tail...), width, height), bounds, images
}
