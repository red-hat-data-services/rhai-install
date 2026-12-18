package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

type fakeReader struct {
	targets []core.Target
	problem *core.Problem
	report  core.Inspection
	calls   []string
}

func (f *fakeReader) Contexts() ([]core.Target, *core.Problem) {
	f.calls = append(f.calls, "list")
	return f.targets, f.problem
}

func (f *fakeReader) Inspect(_ context.Context, name string) core.Inspection {
	f.calls = append(f.calls, name)
	r := f.report
	r.Context = name
	return r
}

func TestLiveModeIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo")
	if err := os.WriteFile(path, []byte("invalid fixture state"), 0600); err != nil {
		t.Fatal(err)
	}
	store := mock.Store{Path: path}
	for _, args := range [][]string{
		{"status", "--context", "demo-helm"},
		{"install", "--context", "demo-direct", "--yes"},
		{"apply", "missing-demo-plan.json"},
		{"support", "collect", "--context", "demo-helm"},
	} {
		reader := &fakeReader{report: core.Inspection{Failed: true, Blockers: []*core.Problem{core.Block("ACCESS_DENIED", "Denied.", "Request access.")}}}
		cmd := newCommand(store, reader, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append(args, "--format", "json"))
		if err := cmd.Execute(); !errors.Is(err, Exit(1)) {
			t.Fatal(args, err)
		}
		var got map[string]any
		if json.Unmarshal(out.Bytes(), &got) != nil || got["mode"] != "live" || got["mock"] != false {
			t.Fatal(out.String())
		}
		if args[0] == "status" {
			if len(reader.calls) != 1 || reader.calls[0] != "demo-helm" || got["eligibility"] != "unknown" || !strings.Contains(out.String(), "ACCESS_DENIED") {
				t.Fatal(out.String())
			}
		} else if len(reader.calls) != 0 || got["reason"] != "LIVE_UNAVAILABLE" {
			t.Fatal(out.String())
		}
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "invalid fixture state" {
		t.Fatal("demo state changed")
	}
}

func TestDemoAndHelpNeverReadKubeconfig(t *testing.T) {
	reader := &fakeReader{}
	store := mock.Store{Path: filepath.Join(t.TempDir(), "demo")}
	for _, args := range [][]string{{"--help"}, {"status", "--help"}, {"version"}, {"completion", "zsh"}, {"--demo", "status", "--context", "demo-helm"}, {"status", "--demo", "--context", "demo-direct"}, {"__complete", "--demo", "status", "--context", "demo-"}} {
		cmd := newCommand(store, reader, false)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil || len(reader.calls) != 0 {
			t.Fatal(args, reader.calls, err)
		}
	}
}

func TestLivePickerAndRetry(t *testing.T) {
	reader := &fakeReader{
		targets: []core.Target{{Name: "demo", Server: "https://example.test", Current: true}},
		report:  core.Inspection{APIServer: "https://example.test", Blockers: []*core.Problem{core.Block("PROVIDER_NOT_READY", "Missing gateway.", "Ask the administrator.")}},
	}
	m := &ui{width: 80, height: 24, flow: flow{action: "manage"}, live: &liveSession{reader: reader, ctx: t.Context()}}
	m.set(screenContext)
	requireContent(t, m.View().Content, "Live", "Choose a cluster", "Current · demo", "Try the demo", "https://example.test")
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	esc := tea.KeyPressMsg{Code: tea.KeyEsc}
	read := m.key(enter)
	requireContent(t, m.View().Content, "Reading cluster", "demo")
	stale := read()
	m.key(esc)
	read = m.key(enter)
	m.Update(stale)
	if m.screen != screenReading {
		t.Fatal("a cancelled result replaced a later request")
	}
	m.Update(read())
	requireContent(t, m.View().Content, "blocked", "Missing gateway.", "Ask the administrator.", "Retry checks", "Choose another cluster")
	reader.report.Blockers = nil
	retry := m.key(enter)
	m.Update(retry())
	requireContent(t, m.View().Content, "eligible", "https://example.test")
	if m.flow.context != "demo" || reader.calls[len(reader.calls)-1] != "demo" || strings.Contains(m.View().Content, "Missing gateway.") {
		t.Fatal(reader.calls)
	}
	m.key(esc)
	requireContent(t, m.View().Content, "Choose a cluster", "Current · demo")
}

func TestNoContextAndExplicitDemo(t *testing.T) {
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "missing"))
	store := mock.Store{Path: filepath.Join(t.TempDir(), "demo")}
	cmd := New(store, false)
	cmd.SetArgs([]string{"status", "--format", "json"})
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); !errors.Is(err, Exit(1)) || !strings.Contains(out.String(), "NO_CONTEXTS") {
		t.Fatal(out.String(), err)
	}
	f := &fakeReader{problem: core.Block("NO_CONTEXTS", "No kubeconfig contexts found.", "Set KUBECONFIG and retry.")}
	m := &ui{width: 66, height: 22, flow: flow{action: "manage"}, store: store, live: &liveSession{reader: f, ctx: t.Context()}}
	m.set(screenContext)
	requireContent(t, m.View().Content, "KUBECONFIG", "Try the demo", "Exit")
	m.key(tea.KeyPressMsg{Code: 'f', Text: "f"})
	if m.screen != screenContext {
		t.Fatal("opened fixture tools from live picker")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyDown})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	requireContent(t, m.View().Content, "Choose a demo cluster", "Local demo")
	if m.live != nil || len(f.calls) != 1 {
		t.Fatal("failed to isolate modes")
	}
}
