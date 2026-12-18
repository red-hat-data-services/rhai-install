package cli

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

func pickerFixture(t *testing.T) (*ui, *fakeReader) {
	t.Helper()
	var targets []core.Target
	for _, row := range [][3]string{
		{"team-test", "batch", "alex"},
		{"alpha-west", "default", "alpha-west-adm"},
		{"alpha-north", "default", "alpha-north-adm"},
		{"atlas-lab-1", "default", "kube:admin"},
		{"batch-cluster-pool-test1", "default", "batch-cluster-adm"},
		{"ml-model-pipeline-dev", "default", "kube:admin"},
		{"team-test", "default", "alex"},
	} {
		host := "api." + row[0] + ".test.us.platforms.example:443"
		cluster := strings.ReplaceAll(host, ".", "-")
		targets = append(targets, core.Target{
			Name: row[1] + "/" + cluster + "/" + row[2], Current: row[0] == "alpha-west",
			Cluster: cluster, Server: "https://" + host, Namespace: row[1], User: row[2] + "/" + cluster,
		})
	}
	reader := &fakeReader{targets: targets}
	m := &ui{width: 80, height: 24, flow: flow{action: "manage"}, live: &liveSession{reader: reader, ctx: t.Context()}}
	m.set(screenContext)
	return m, reader
}

func TestLivePickerLayout(t *testing.T) {
	m, reader := pickerFixture(t)
	for _, color := range []bool{false, true} {
		m.color, m.noColor = color, !color
		for _, size := range [][2]int{{80, 24}, {60, 18}, {48, 16}} {
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			raw := m.View().Content
			view := ansi.Strip(raw)
			requireContent(t, view, "7 contexts", "Cluster", "Namespace", "User", "> alpha-west", "Current", "alpha-west-adm", "api.alpha-west.test.us.platforms.example", "Try the offline demo", "Enter Inspect", "d Details", "Esc Exit")
			if strings.Contains(view, reader.targets[1].Name) || strings.Count(view, "team-test") != 2 || !color && raw != view {
				t.Fatal(view)
			}
			lines := strings.Split(view, "\n")
			for i, line := range lines {
				if strings.Contains(line, "team-test") && strings.Contains(line, "batch") {
					requireContent(t, lines[i+1], "team-test", "default")
				}
				if ansi.StringWidth(line) > size[0] {
					t.Fatal(line)
				}
			}
		}
	}
	if len(reader.calls) != 1 {
		t.Fatal(reader.calls)
	}
}

func TestLivePickerDetailsAndFilter(t *testing.T) {
	m, reader := pickerFixture(t)
	key := func(code rune) { m.key(tea.KeyPressMsg{Code: code}) }
	filter := func(q string) {
		for _, r := range "/" + q {
			m.key(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
		key(tea.KeyEnter)
	}
	filter("CURRENT")
	requireContent(t, m.View().Content, "1 of 7 contexts", "> alpha-west")
	key(tea.KeyEsc)
	filter("demo")
	requireContent(t, m.View().Content, "> Try the offline demo")
	key(tea.KeyEsc)
	filter("team-test")
	key(tea.KeyDown)
	key('d')
	want := reader.targets[6]
	requireContent(t, m.View().Content, "Context details", want.Name, want.Server, want.User, "Enter Inspect", "Esc Back")
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 16})
	key(tea.KeyUp)
	key(tea.KeyEsc)
	requireContent(t, m.View().Content, "> team-test", "2 of 7 contexts")
	if len(reader.calls) != 1 {
		t.Fatal(reader.calls)
	}
	key('d')
	read := m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(read().(tea.BatchMsg)[0]())
	if reader.calls[1] != want.Name || m.screen != screenStatus {
		t.Fatal(reader.calls)
	}
	key(tea.KeyEsc)
	requireContent(t, m.View().Content, "> team-test", "7 contexts")
}

func TestLivePickerUsesConfiguredMetadata(t *testing.T) {
	m, reader := pickerFixture(t)
	target := core.Target{Name: "other/stage/admin", Cluster: "team", Server: "https://api.production.example:6443", Namespace: "research", User: "viewer/team", Current: true}
	reader.targets = []core.Target{target}
	reader.report.LocalTarget = target
	m.set(screenContext)
	view := m.View().Content
	requireContent(t, view, "> production", "research", "viewer", "Current")
	if strings.Contains(view, "admin") || strings.Contains(view, "other") {
		t.Fatal(view)
	}
	read := m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(read().(tea.BatchMsg)[0]())
	requireContent(t, m.View().Content, "production · research / viewer")
	if reader.calls[len(reader.calls)-1] != target.Name {
		t.Fatal(reader.calls)
	}

	alias := target
	alias.Name, alias.Current = "other alias", false
	reader.targets = append(reader.targets, alias)
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	requireContent(t, m.View().Content, target.Name)
	m.key(tea.KeyPressMsg{Code: tea.KeyUp})
	requireContent(t, m.View().Content, alias.Name)
}

func TestLivePickerLongDetails(t *testing.T) {
	m, reader := pickerFixture(t)
	target := reader.targets[1]
	target.User = strings.Repeat("界", 400) + "suffix"
	reader.targets = []core.Target{target}
	m.set(screenContext)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 16})
	m.key(tea.KeyPressMsg{Code: 'd'})
	if _, bounds := m.layout(); bounds.end == 0 {
		t.Fatal("expected scrollable context details")
	}
	requireContent(t, m.View().Content, "PgUp/PgDn", "Enter Inspect", "Esc Back")
	for i := 0; i < 10; i++ {
		m.key(tea.KeyPressMsg{Code: tea.KeyPgDown})
	}
	requireContent(t, m.View().Content, "suffix")
	m.key(tea.KeyPressMsg{Code: 'd'})
	requireContent(t, m.View().Content, "> alpha-west")
}
