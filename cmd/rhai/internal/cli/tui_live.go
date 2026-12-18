package cli

import (
	"context"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// Live sessions expose only the context picker and a read-only inspection.
// Selecting the demo discards this session before opening the fixture store.
type liveSession struct {
	reader     ClusterReader
	ctx        context.Context
	cancel     context.CancelFunc
	generation int
	targets    []core.Target
	problem    *core.Problem
	report     core.Inspection
}

type inspected struct {
	generation int
	report     core.Inspection
}

func (m *ui) livePicker() {
	l := m.live
	if l.cancel != nil {
		l.cancel()
		l.cancel = nil
	}
	l.targets, l.problem = l.reader.Contexts()
	preferred := m.flow.context
	for i, t := range l.targets {
		if t.Name == preferred || (preferred == "" && t.Current) {
			m.cursor = i
		}
	}
}

func (m *ui) inspectTarget(name string) tea.Cmd {
	l := m.live
	m.flow.context = name
	m.set(screenReading)
	ctx, cancel := context.WithCancel(l.ctx)
	l.cancel = cancel
	l.generation++
	id := l.generation
	return func() tea.Msg {
		defer cancel()
		return inspected{id, l.reader.Inspect(ctx, name)}
	}
}

func (l *liveSession) target(key string) (core.Target, bool) {
	i, err := strconv.Atoi(key)
	if err != nil || i < 0 || i >= len(l.targets) {
		return core.Target{}, false
	}
	return l.targets[i], true
}

func (m *ui) liveMenu() []menuItem {
	switch m.screen {
	case screenReading:
		return nil
	case screenStatus:
		return []menuItem{{"Retry checks", "retry"}, {"Choose another cluster", "back"}, {"Exit", "exit"}}
	}
	var items []menuItem
	for i, t := range m.live.targets {
		if !m.matches(t.Name + " " + t.Server) {
			continue
		}
		label := displayField(t.Name)
		if t.Current {
			label = "Current · " + label
		}
		items = append(items, menuItem{label, strconv.Itoa(i)})
	}
	if m.filter == "" {
		if m.live.problem != nil {
			items = append(items, menuItem{"Reload kubeconfig", "back"})
		}
		items = append(items, menuItem{"Try the demo · offline", "demo"}, menuItem{"Exit", "exit"})
	}
	return items
}

func (m *ui) liveAction(key string) tea.Cmd {
	switch key {
	case "exit":
		return tea.Quit
	case "demo":
		m.live = nil
		m.welcomeDismissed = true
		m.startTask("", "manage")
	case "back":
		m.set(screenContext)
	case "retry":
		return m.inspectTarget(m.flow.context)
	default:
		if t, ok := m.live.target(key); ok {
			return m.inspectTarget(t.Name)
		}
	}
	return nil
}

func (m *ui) liveLayout() (tea.View, scrollBounds) {
	switch m.screen {
	case screenReading:
		return m.render("Reading cluster", displayField(m.flow.context), "Checking identity, access and ownership…", "", "Esc Cancel")
	case screenStatus:
		return m.render("Cluster readiness", "", inspectionText(m.live.report, m.details), "", "↑↓ Move    Enter Select    "+m.detailHint()+"    Esc Back")
	}
	var body, note string
	if p := m.live.problem; p != nil {
		body = p.Message + "\n" + p.NextAction
	}
	items := m.liveMenu()
	if m.cursor < len(items) {
		key := items[m.cursor].key
		if t, ok := m.live.target(key); ok {
			note = " API  " + ansi.Truncate(displayField(t.Server), max(1, m.width-7), "…")
		}
	}
	return m.render("Choose a cluster", "", body, note, "↑↓ Move    / Filter    Enter Select    "+m.pickerEscape())
}
