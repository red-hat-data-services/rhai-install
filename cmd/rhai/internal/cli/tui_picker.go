package cli

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// The short labels are for display only. Activation always uses Target.Name.
type pickerTarget struct {
	core.Target
	cluster, user string
	showAlias     bool
}

func pickerTargets(targets []core.Target) []pickerTarget {
	rows := make([]pickerTarget, len(targets))
	for i, t := range targets {
		cluster, user := targetNames(t)
		rows[i] = pickerTarget{Target: t, cluster: cluster, user: user}
	}
	slices.SortFunc(rows, func(a, b pickerTarget) int {
		return cmp.Or(cmp.Compare(a.cluster, b.cluster), cmp.Compare(a.Server, b.Server),
			cmp.Compare(a.Namespace, b.Namespace), cmp.Compare(a.user, b.user), cmp.Compare(a.Name, b.Name))
	})
	// Keep otherwise identical contexts distinguishable even before opening Details.
	for i := 1; i < len(rows); i++ {
		a, b := &rows[i-1], &rows[i]
		if a.cluster == b.cluster && a.Server == b.Server && a.Namespace == b.Namespace && a.user == b.user {
			a.showAlias, b.showAlias = true, true
		}
	}
	return rows
}

type pickerColumns struct {
	cluster, namespace, user int
}

func (m *ui) pickerColumns() pickerColumns {
	width := m.width
	if width <= 0 {
		width = 80
	}
	// Leave room for the cursor and a trailing Current marker on every row.
	room := width - 3 - 9
	c := pickerColumns{cluster: 7, namespace: 9, user: 4}
	for _, t := range m.live.targets {
		c.cluster = max(c.cluster, ansi.StringWidth(t.cluster))
		c.namespace = max(c.namespace, ansi.StringWidth(displayField(t.Namespace)))
		c.user = max(c.user, ansi.StringWidth(t.user))
	}
	c.namespace = min(c.namespace, max(5, room/4))
	c.cluster = min(c.cluster, max(7, room-c.namespace-2))
	if c.cluster+c.namespace+c.user+4 > room || width < contextColumns {
		c.user = 0
	}
	return c
}

func (c pickerColumns) row(cluster, namespace, user string) string {
	cell := func(value string, width int) string {
		text := compactLabel(value, width)
		return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
	}
	line := cell(cluster, c.cluster) + "  " + cell(namespace, c.namespace)
	if c.user > 0 {
		line += "  " + cell(user, c.user)
	}
	return line
}

const demoLabel = "Try the offline demo"

func (m *ui) pickerItems() []menuItem {
	cols := m.pickerColumns()
	var items []menuItem
	for i, t := range m.live.targets {
		search := strings.Join([]string{t.Name, t.Server, t.Cluster, t.cluster, t.Namespace, t.User}, " ")
		if t.Current {
			search += " Current"
		}
		if !m.matches(search) {
			continue
		}
		label := cols.row(t.cluster, displayField(t.Namespace), t.user)
		if t.Current {
			label += "  " + m.styled(successStyle, "Current")
		}
		items = append(items, menuItem{strings.TrimRight(label, " "), strconv.Itoa(i)})
	}
	if m.live.problem != nil && m.matches("Reload kubeconfig") {
		items = append(items, menuItem{"Reload kubeconfig", "back"})
	}
	if !m.live.rehearsal && m.matches(demoLabel) {
		items = append(items, menuItem{demoLabel, "demo"})
	}
	return items
}

func (m *ui) pickerLayout() (tea.View, scrollBounds) {
	var body, note string
	if p := m.live.problem; p != nil {
		body = p.Message + "\n" + p.NextAction
	}
	action := "Enter Select"
	items := m.liveMenu()
	if m.cursor < len(items) {
		if t, ok := m.live.target(items[m.cursor].key); ok {
			if m.live.targetDetails {
				body := fmt.Sprintf("Context    %s\nAPI        %s\nCluster    %s\nNamespace  %s\nUser       %s",
					displayField(t.Name), displayField(t.Server), displayField(t.Cluster), displayField(t.Namespace), displayField(t.User))
				return m.render("Context details", "", body, "", "Enter Inspect    Esc Back")
			}
			action = "Enter Inspect    d Details"
			width := m.width
			if width <= 0 {
				width = 80
			}
			server := displayField(t.Server)
			if server == "" {
				server = "Unavailable"
			}
			if ansi.StringWidth(server) > width-7 {
				if https, ok := strings.CutPrefix(server, "https://"); ok {
					server = strings.TrimSuffix(https, ":443")
				}
			}
			note = " API   " + compactLabel(server, max(1, width-7))
			if t.showAlias {
				note = " Context  " + compactLabel(displayField(t.Name), max(1, width-10)) + "\n" + note
			}
			if m.pickerColumns().user == 0 && t.user != "" {
				note = " User  " + compactLabel(t.user, max(1, width-7)) + "\n" + note
			}
		}
	}
	return m.render("Choose a cluster", "", body, note, "↑↓ Move    / Filter    "+action+"    "+m.pickerEscape())
}

func (m *ui) pickerHeading(items []menuItem) string {
	count := len(items)
	if count > 0 && items[count-1].key == "demo" {
		count--
	}
	if m.filter != "" {
		return fmt.Sprintf("%d of %d contexts", count, len(m.live.targets))
	}
	if count == 1 {
		return "1 context"
	}
	return fmt.Sprintf("%d contexts", count)
}
