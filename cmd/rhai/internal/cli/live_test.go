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

func (f *fakeReader) Inspect(_ context.Context, name string, _ func(string)) core.Inspection {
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
	requireContent(t, m.View().Content, "Live", "Choose a cluster", "> demo", "Current", "Try the offline demo", "https://example.test")
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	esc := tea.KeyPressMsg{Code: tea.KeyEsc}
	read := m.key(enter)
	requireContent(t, m.View().Content, "Reading cluster", "demo")
	stale := read().(tea.BatchMsg)[0]()
	m.key(esc)
	read = m.key(enter)
	m.Update(stale)
	if m.screen != screenReading {
		t.Fatal("a cancelled result replaced a later request")
	}
	m.Update(read().(tea.BatchMsg)[0]())
	requireContent(t, m.View().Content, "Cluster overview", "No installation detected", "View installation prerequisites", "Retry checks", "Choose another cluster")
	m.key(enter)
	requireContent(t, m.View().Content, "Back to overview", "Fresh install Blocked", "Missing gateway.", "Ask the administrator.")
	m.key(esc)
	reader.report.Blockers = nil
	retry := chooseStatusAction(t, m, "Retry checks")
	m.Update(retry().(tea.BatchMsg)[0]())
	requireContent(t, m.View().Content, "No installation detected", "View installation prerequisites")
	if m.flow.context != "demo" || reader.calls[len(reader.calls)-1] != "demo" || strings.Contains(m.View().Content, "Missing gateway.") {
		t.Fatal(reader.calls)
	}
	m.key(esc)
	requireContent(t, m.View().Content, "Choose a cluster", "> demo", "Current")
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
	requireContent(t, m.View().Content, "KUBECONFIG", "Try the offline demo", "Exit")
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

func occupiedCluster() core.Inspection {
	r := core.Inspection{
		Context: "default/api-example-test:6443/administrator", APIServer: "https://api.example.test:6443",
		Platform: "OpenShift", OpenShift: "4.21.19", Kubernetes: "v1.34.8", PlatformStatus: "Available", PlatformWarning: "ClusterOperatorNotAvailable",
		OperatorWarnings: []core.OperatorWarning{{Name: "insights", State: "unavailable", Reason: "NotAuthorized", Requirement: core.OperatorUnknown}},
		TotalNodes:       14, TotalReadyNodes: 14, Workers: 14, ReadyWorkers: 14,
		ReadyNodes: 14, CPU: "133", Memory: "499399144Ki",
		Installation: &core.ObservedInstallation{Product: "OpenShift AI", Manager: "OLM", OperatorVersion: "3.6.0", OperatorNamespace: "redhat-ods-operator", Readiness: "Ready", DSCPhase: "Ready", DSCIPhase: "Ready", OperatorPhase: "Succeeded"},
	}
	r.Records = []core.InstallationRecord{
		{Kind: "dscinitializations", Name: "default-dsci"},
		{Kind: "datascienceclusters", Name: "default-dsc"},
		{Kind: "OLM Subscription", Namespace: "redhat-ods-operator", Name: "rhoai-operator-dev"},
		{Kind: "ClusterServiceVersion", Namespace: "redhat-ods-operator", Name: "rhods-operator.3.6.0"},
	}
	for _, resource := range []string{"DSC", "DSCI", "Subscription", "CSV"} {
		r.Blockers = append(r.Blockers, core.Block("EXISTING_INSTALLATION", resource+" found: test", "Check owner."))
	}
	r.Blockers = append(r.Blockers, core.Block("REQUIREMENTS_PENDING", "Preview prerequisites pending.", "Use a verified build."))
	return r
}

func TestLiveCompactSummary(t *testing.T) {
	r := occupiedCluster()
	for _, size := range [][2]int{{80, 24}, {60, 18}, {48, 16}} {
		m := &ui{width: size[0], height: size[1], noColor: true, live: &liveSession{report: r}, flow: flow{action: "manage"}}
		m.set(screenStatus)
		view := m.View().Content
		requireContent(t, view, "Cluster overview", "OpenShift AI 3.6.0", "OLM", "View cluster details", "View cluster warnings", "> View installation details", "Refresh status")
		if strings.Contains(view, "Fresh install") || strings.Index(view, "14/14 Ready") > strings.Index(view, "OpenShift AI 3.6.0") {
			t.Fatal(view)
		}
		if _, bounds := m.layout(); bounds.end != 0 {
			t.Fatal(view)
		}
		requireContent(t, view, "476.3 GiB", "14/14 Ready", "Available with warnings", "Insights reporting unavailable")
		if strings.Contains(view, "ClusterOperatorNotAvailable") || strings.Contains(view, "clean cluster") || strings.Contains(view, "EXISTING_INSTALLATION") {
			t.Fatal(view)
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		details := m.View().Content
		requireContent(t, details, "Installation details", "OpenShift AI · Ready", "Operator version", "3.6.0", "Managed by", "OLM", "redhat-ods-operator", "Control plane health", "Data Science Cluster", "Cluster initialization", "Operator installation", "Succeeded", "> View managed resources", "Back to overview")
		if _, bounds := m.layout(); bounds.end != 0 || strings.Contains(details, "Fresh install") || strings.Contains(details, "EXISTING_INSTALLATION") || strings.Contains(details, "Evidence") {
			t.Fatal(details)
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		resources := m.View().Content
		requireContent(t, resources, "Managed resources", "DataScienceCluster", "default-dsc", "DSCInitialization", "default-dsci", "Subscription", "rhoai-operator-dev", "ClusterServiceVersion", "rhods-operator.3.6.0", "> Back to installation details")
		if strings.Contains(resources, "Evidence") || strings.Contains(resources, "found:") {
			t.Fatal(resources)
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		requireContent(t, m.View().Content, "> View managed resources")
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		requireContent(t, m.View().Content, "> View installation details")
		m.key(tea.KeyPressMsg{Code: tea.KeyDown})
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		requireContent(t, m.View().Content, "Cluster warnings · 1 of 1", "Insights reporting unavailable", "Back to overview")
		requireContent(t, m.View().Content, "Installation impact not verified", "Copy diagnostic command", "Print command and exit")
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		requireContent(t, m.View().Content, "> View cluster warnings")
	}
}

func TestLiveStatusOutput(t *testing.T) {
	r := occupiedCluster()
	for _, flags := range [][]string{nil, {"--verbose"}, {"--format", "json"}} {
		cmd := newCommand(mock.Store{}, &fakeReader{report: r}, true)
		var out, stderr bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&stderr)
		cmd.SetArgs(append([]string{"status", "--context", r.Context}, flags...))
		if err := cmd.Execute(); err != nil || stderr.Len() != 0 || strings.Contains(out.String(), "\x1b") {
			t.Fatal(err, out.String(), stderr.String())
		}
		switch len(flags) {
		case 0:
			requireContent(t, out.String(), "Existing installation", "Managed by    OLM", "Status        Ready", "14/14 Ready", "Available with warnings", "Insights reporting unavailable", "476.3 GiB", "OpenShift AI 3.6.0", "--context '"+r.Context+"'")
			if strings.Contains(out.String(), "found:") || strings.Contains(out.String(), "clean cluster") || strings.Contains(out.String(), "Fresh install") {
				t.Fatal(out.String())
			}
		case 1:
			requireContent(t, out.String(), r.APIServer, "Fresh install Blocked", "Existing installation detected.", "EXISTING_INSTALLATION", "DSC found: test", "CSV found: test", "Succeeded")
		case 2:
			if strings.Contains(out.String(), "redhat-ods-operator") || strings.Contains(out.String(), "default-dsci") {
				t.Fatal("TUI-only metadata leaked into status JSON")
			}
			var report struct {
				core.Inspection
				Eligibility string `json:"eligibility"`
			}
			if json.Unmarshal(out.Bytes(), &report) != nil || report.Eligibility != "blocked" || report.Installation == nil || report.Installation.Readiness != "Ready" || len(report.Blockers) != 5 || report.Memory != r.Memory || len(report.OperatorWarnings) != 1 || report.ReadyWorkers != 14 || report.OperatorWarnings[0].Requirement != "unknown" || strings.Contains(out.String(), `"required":`) {
				t.Fatal(out.String())
			}
		}
	}
}

func TestLiveProgressAndActionHints(t *testing.T) {
	m := &ui{width: 48, height: 16, flow: flow{action: "manage"}, live: &liveSession{reader: &fakeReader{targets: []core.Target{{Name: "a", Current: true}}}, ctx: t.Context()}}
	m.set(screenContext)
	if strings.Contains(m.View().Content, "f Files") {
		t.Fatal(m.View().Content)
	}
	read := m.inspectTarget("a")().(tea.BatchMsg)
	m.live.progress.update("Checking node capacity")
	requireContent(t, m.View().Content, "⠋", "Checking node capacity")
	m.Update(liveFrame(m.live.generation))
	requireContent(t, m.View().Content, "⠙", "Checking node capacity")
	m.Update(read[0]())
	if _, cmd := m.Update(liveFrame(m.live.generation)); cmd != nil {
		t.Fatal("spinner continued after result")
	}
	for reason, label := range map[string]string{"CONNECTION_FAILED": "Retry checks", "ACCESS_DENIED": "View required access", "CONTEXT_NOT_FOUND": "Choose another cluster", "PROVIDER_NOT_READY": "View installation prerequisites", "REQUIREMENTS_PENDING": "View installation prerequisites"} {
		m.live.report = core.Inspection{Failed: reason != "PROVIDER_NOT_READY" && reason != "REQUIREMENTS_PENDING", Blockers: []*core.Problem{core.Block(reason, "problem", "remedy")}}
		if got := m.liveMenu()[0].label; got != label {
			t.Fatal(reason, got)
		}
	}
}

func TestFilterPreservesLiveTarget(t *testing.T) {
	reader := &fakeReader{targets: []core.Target{{Name: "alpha"}, {Name: "beta", Current: true}, {Name: "gamma"}}}
	enter, esc := tea.KeyPressMsg{Code: tea.KeyEnter}, tea.KeyPressMsg{Code: tea.KeyEsc}
	for _, query := range []string{"", "zzz", "alpha"} {
		for _, apply := range []bool{false, true} {
			if apply && query == "" {
				continue
			}
			m := &ui{width: 60, height: 18, flow: flow{action: "manage"}, live: &liveSession{reader: reader, ctx: t.Context()}}
			m.set(screenContext)
			m.key(tea.KeyPressMsg{Code: tea.KeyDown})
			for _, k := range "/" + query {
				m.key(tea.KeyPressMsg{Code: k, Text: string(k)})
			}
			if apply {
				m.key(enter)
			}
			m.key(esc)
			requireContent(t, m.View().Content, "> gamma")
			read := m.key(enter)
			m.Update(read().(tea.BatchMsg)[0]())
			if reader.calls[len(reader.calls)-1] != "gamma" {
				t.Fatal(reader.calls)
			}
		}
	}
}

func TestLiveTargetChangeResetsDetails(t *testing.T) {
	reader := &fakeReader{targets: []core.Target{{Name: "alpha"}, {Name: "beta", Current: true}}, report: occupiedCluster()}
	m := &ui{flow: flow{action: "manage", context: "removed"}, live: &liveSession{reader: reader, ctx: t.Context()}}
	m.set(screenContext)
	requireContent(t, m.View().Content, "> beta", "Current")
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	read := m.key(enter)
	m.Update(read().(tea.BatchMsg)[0]())
	m.key(enter)
	requireContent(t, m.View().Content, "Installation details")
	chooseStatusAction(t, m, "Back to overview")
	chooseStatusAction(t, m, "Choose another cluster")
	requireContent(t, m.View().Content, "Choose a cluster", "> beta", "Current")
	m.key(tea.KeyPressMsg{Code: tea.KeyUp})
	read = m.key(enter)
	m.Update(read().(tea.BatchMsg)[0]())
	requireContent(t, m.View().Content, "Cluster overview", "alpha", "14/14 Ready")
	if m.details || m.live.warning != nil || m.flow.context != "alpha" {
		t.Fatal(m.View().Content)
	}
}

func TestWarningCommandKeepsExactTarget(t *testing.T) {
	r := occupiedCluster()
	r.Context = "default/" + strings.Repeat("host-", 15) + "/alex's team"
	want := "oc describe clusteroperator insights --context 'default/" + strings.Repeat("host-", 15) + "/alex'\\''s team'"
	for _, width := range []int{48, 60, 80, 100, 160} {
		m := &ui{width: width, height: 24, noColor: true, live: &liveSession{report: r}}
		m.set(screenStatus)
		enter := tea.KeyPressMsg{Code: tea.KeyEnter}
		down := tea.KeyPressMsg{Code: tea.KeyDown}
		m.key(down)
		m.key(enter)
		view := m.View().Content
		if strings.Contains(view, "oc describe clusteroperator insights") != (width > len(want)) || width > len(want) && !strings.Contains(view, want) {
			t.Fatal(view)
		}
		m.key(down)
		cmd := m.key(enter)
		if cmd == nil || cmd() != tea.SetClipboard(want)() {
			t.Fatal("clipboard payload changed")
		}
		m.key(down)
		if m.key(enter) == nil || m.live.printCommand != want {
			t.Fatal(m.live.printCommand)
		}
	}
	r.Context = "bad\ncontext"
	if clusterWarnings(r)[0].command != "" {
		t.Fatal("unsafe context offered for copying")
	}
}

func TestInstallationStatusIsIndependentOfFreshInstall(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		installation                    *core.ObservedInstallation
		blocker, summary, action, check string
	}{
		{"healthy", occupiedCluster().Installation, "EXISTING_INSTALLATION", "Status        Ready", "View installation details", "Blocked"},
		{"unhealthy", &core.ObservedInstallation{Product: "OpenShift AI", Manager: "OLM", Readiness: "Not ready"}, "EXISTING_INSTALLATION", "Status        Needs attention", "View installation details", "Blocked"},
		{"incomplete phases", &core.ObservedInstallation{Product: "OpenShift AI", Manager: "OLM", Readiness: "Unknown"}, "EXISTING_INSTALLATION", "Status        Not verified", "View installation details", "Blocked"},
		{"unknown manager", &core.ObservedInstallation{Product: "OpenShift AI", Readiness: "Unknown"}, "EXISTING_INSTALLATION", "Ownership verification required", "View ownership records", "Blocked"},
		{"ambiguous OLM", &core.ObservedInstallation{Readiness: "Unknown"}, "EXISTING_INSTALLATION", "Ownership verification required", "View ownership records", "Blocked"},
		{"Helm metadata only", nil, "EXISTING_INSTALLATION", "Ownership verification required", "View ownership records", "Blocked"},
		{"empty", nil, "", "No installation detected", "View installation prerequisites", "Ready"},
		{"unqualified", nil, "REQUIREMENTS_PENDING", "No installation detected", "View installation prerequisites", "Not verified"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := core.Inspection{Installation: tc.installation}
			if tc.blocker != "" {
				r.Blockers = []*core.Problem{core.Block(tc.blocker, "Evidence here.", "Next action.")}
			}
			m := &ui{width: 80, height: 24, noColor: true, live: &liveSession{report: r}}
			m.set(screenStatus)
			for _, summary := range []string{inspectionText(r, false), m.View().Content} {
				requireContent(t, summary, tc.summary)
				for _, unexpected := range []string{"Fresh install", "clean cluster", "Evidence here.", "Next action."} {
					if strings.Contains(summary, unexpected) {
						t.Fatal(summary)
					}
				}
			}
			requireContent(t, m.View().Content, "> "+tc.action)
			m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if hasInstallationRecords(r) {
				body := m.View().Content
				if strings.Contains(body, "Fresh install") || strings.Contains(body, "EXISTING_INSTALLATION") {
					t.Fatal(body)
				}
				m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
				chooseStatusAction(t, m, "View cluster details")
				chooseStatusAction(t, m, "View installation prerequisites")
			}
			requireContent(t, m.View().Content, "Installation prerequisites", "Fresh install "+tc.check)
			verbose := inspectionText(r, true)
			requireContent(t, verbose, "Fresh install "+tc.check)
			if tc.blocker != "" {
				requireContent(t, verbose, tc.blocker, "Evidence here.")
			}
		})
	}
	r := core.Inspection{Failed: true, Blockers: []*core.Problem{core.Block("ACCESS_DENIED", "Cannot inspect ownership.", "Check permissions.")}}
	text := inspectionText(r, false)
	requireContent(t, text, "Cannot inspect ownership.", "Check permissions.")
	if strings.Contains(text, "No installation detected") {
		t.Fatal(text)
	}
}

func chooseStatusAction(t *testing.T, m *ui, label string) tea.Cmd {
	t.Helper()
	for i, item := range m.menu() {
		if item.label != label {
			continue
		}
		for range m.cursor - i {
			m.key(tea.KeyPressMsg{Code: tea.KeyUp})
		}
		for range i - m.cursor {
			m.key(tea.KeyPressMsg{Code: tea.KeyDown})
		}
		if m.menu()[m.cursor].label != label {
			t.Fatal(m.View().Content)
		}
		return m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	t.Fatalf("missing action %q in %s", label, m.View().Content)
	return nil
}

func TestReferenceModelSummary(t *testing.T) {
	r := core.Inspection{ReferenceModel: "Ready", Blockers: []*core.Problem{core.Block("EXISTING_INSTALLATION", "Helm", "Check owner")}}
	for _, compact := range []bool{true, false} {
		requireContent(t, inspectionBody(r, compact), "rhai-models/opt-125m · Ready", "Not checked by this CLI", "Blocked · existing Helm records")
	}
}
