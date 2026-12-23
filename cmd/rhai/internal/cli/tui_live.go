package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/reference"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/rehearsal"
)

// Live discovery stays read-only until an explicit reference confirmation.
// Selecting the demo discards this session before opening the fixture store.
type liveSession struct {
	install       guidedInstall
	rehearsal     bool
	bundleChoice  []string
	savedReview   string
	approved      string
	simulation    *rehearsal.Plan
	recorded      *rehearsal.Run
	showRun       bool
	reader        ClusterReader
	ctx           context.Context
	cancel        context.CancelFunc
	generation    int
	targets       []pickerTarget
	targetDetails bool
	problem       *core.Problem
	report        core.Inspection
	progress      *discoveryProgress
	frame         int
	warning       *warningPage
	refreshing    bool
	filterOrigin  int
	page          string
	history       []statusLocation
	printCommand  string
}

func (l *liveSession) servingSelected() bool {
	return l.bundleChoice == nil || slices.Contains(l.bundleChoice, core.InferenceBundleID)
}

type liveFrame int

func nextLiveFrame(id int) tea.Cmd {
	return tea.Tick(frameInterval, func(_ time.Time) tea.Msg { return liveFrame(id) })
}

type inspected struct {
	install    guidedInstall
	generation int
	report     core.Inspection
}

func (m *ui) livePicker() {
	l := m.live
	if l.cancel != nil {
		l.cancel()
		l.cancel = nil
	}
	targets, problem := l.reader.Contexts()
	l.targets, l.problem = pickerTargets(targets), problem
	l.targetDetails = false

	if m.flow.context != "" {
		m.details = false
	}
	l.warning, l.refreshing = nil, false
	l.page, l.history = "", nil
	l.bundleChoice = nil
	l.install = guidedInstall{}
	for i, t := range l.targets {
		if t.Name == m.flow.context {
			m.cursor = i
			return
		}
		if t.Current {
			m.cursor = i
		}
	}
}

func (m *ui) inspectTarget(name string) tea.Cmd {
	l := m.live
	m.flow.context = name
	l.refreshing = m.screen == screenStatus
	m.set(screenReading)
	ctx, cancel := context.WithCancel(l.ctx)
	l.cancel = cancel
	l.generation++
	id := l.generation
	progress := &discoveryProgress{}
	l.progress, l.frame = progress, 0
	guided := m.guidedMode()
	return tea.Batch(func() tea.Msg {
		defer cancel()
		msg := inspected{generation: id, report: l.reader.Inspect(ctx, name, progress.update)}
		if guided && reference.Eligible(msg.report) == nil {
			progress.update("Checking pinned test packages")
			msg.install = checkPackages()
		}
		return msg
	}, nextLiveFrame(id))
}

func (l *liveSession) target(key string) (pickerTarget, bool) {
	i, err := strconv.Atoi(key)
	if err != nil || i < 0 || i >= len(l.targets) {
		return pickerTarget{}, false
	}
	return l.targets[i], true
}

func (m *ui) liveMenu() []menuItem {
	switch m.screen {
	case screenReading, screenSavePlan:
		return nil
	case screenStatus:
		return m.statusActions()
	}
	return m.pickerItems()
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
	case "copy":
		if command := m.live.warning.current().command; command != "" {
			m.feedback = "Copy requested. If unavailable, use Print."
			return tea.SetClipboard(command)
		}
	case "print":
		m.live.printCommand = m.live.warning.current().command
		return tea.Quit
	case "show-run":
		if m.live.recorded != nil {
			m.live.showRun = true
			return tea.Quit
		}
	case "simulate":
		if m.live.rehearsal && m.flow.action == "simulate" && m.live.simulation != nil {
			m.live.approved = m.live.simulation.Digest
			return tea.Quit
		}
	case "prepare-install":
		return m.startInstall(false)
	case "approve-install":
		return m.startInstall(true)
	case "reference-review":
		if command := referenceReviewCommand(m.live.report); command != "" && !m.live.rehearsal {
			m.live.printCommand = command
			return tea.Quit
		}
	case "save-review":
		m.pathInput = []rune(time.Now().UTC().Format("./rhai-review-20060102-150405Z.json"))
		m.set(screenSavePlan)
	case "toggle-serving":
		if m.live.servingSelected() {
			m.live.bundleChoice = []string{}
		} else {
			m.live.bundleChoice = []string{core.InferenceBundleID}
		}
	case "install-inventory":
		m.details, m.cursor, m.scroll = !m.details, 0, 0
	case "proposal":
		if core.ValidateInferenceSelection(m.live.bundleChoice) == nil {
			m.openStatusPage(key)
		}
	case "gateway-guide", "feature-bundles", "remedies", "inventory", "warnings", "installation", "resources", "ownership", "cluster", "prerequisites", "diagnostics":
		m.openStatusPage(key)
	case "return":
		m.backToStatus()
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
	case screenSavePlan:
		body := "This JSON includes cluster details and proposed changes.\nIt cannot be applied. No cluster changes will be made."
		if m.feedback != "" {
			body += "\n\n" + m.feedback
		}
		note := " New JSON file · relative to the current directory"
		if filepath.IsAbs(string(m.pathInput)) {
			note = " New JSON file · absolute path"
		}
		return m.render("Save installation review", "", body, note, "←/→ Move    Ctrl+U Clear    Enter Save and exit    Esc Back")
	case screenReading:
		line := "Loading cluster context…"
		if m.live.progress != nil {
			line = m.live.progress.line(m.live.frame)
		}
		return m.render("Reading cluster", displayField(m.flow.context), line, "", "Esc Cancel")
	case screenStatus:
		r := m.live.report
		title := "Cluster overview"
		compact := m.height > 0 && m.height < 24 || m.width > 0 && m.width < 55
		var body, note string
		switch {
		case m.live.warning != nil:
			page := m.live.warning
			w := page.current()
			title = fmt.Sprintf("Cluster warnings · %d of %d", page.index+1, len(page.items))
			if m.details {
				title = fmt.Sprintf("Technical details · %d of %d", page.index+1, len(page.items))
			}
			body = w.text(m.details)
			if m.height < 22 {
				body = strings.ReplaceAll(body, "\n\n", "\n")
			}
			if w.command != "" && ansi.StringWidth(w.command) < m.width && m.height >= 22 {
				note = " " + w.command
			}
			if m.feedback != "" {
				note = " " + m.feedback
			}
		case strings.HasPrefix(m.live.page, "install-"):
			title, body = m.installPanel()
			if m.live.installing() {
				hint := "Esc Cancel checks"
				if m.live.page == "install-run" {
					hint = "Ctrl+C Stop installation"
				}
				return m.render(title, "", body, "", hint)
			}
			if m.live.page == "install-complete" || m.live.page == "install-incomplete" {
				return m.render(title, "", body, "", "Enter Exit")
			}
		case m.live.page == "installation":
			title, body = "Installation details", installationDetails(r.Installation, compact)
		case m.live.page == "resources":
			title, body = "Managed resources", installationRecords(r, compact)
		case m.live.page == "ownership":
			title, body = "Ownership records", installationRecords(r, compact)
		case m.live.page == "cluster":
			title, body = "Cluster details", clusterDetails(r)
		case m.live.page == "prerequisites":
			title, body = "Installation prerequisites", prerequisiteDetails(r)
		case m.live.page == "remedies":
			title = "Installation prerequisites"
			if m.details {
				title = "Prerequisite details"
			}
			if m.testTarget() {
				body = m.testPrerequisites()
			} else {
				body = prerequisites(core.PreviewInference(r), m.width, compact, m.details)
			}
		case m.live.page == "gateway-guide":
			title = "GatewayClass guidance"
			_, body = gatewayGuide(r)
		case m.live.page == "feature-bundles":
			title = "Select feature bundles"
			count := "1 bundle selected"
			if !m.live.servingSelected() {
				count = "Select at least one bundle to continue."
			}
			body = "Inference Serving includes the CPU runtime.\nModels as a Service · Coming soon\n\n" + count
			return m.render(title, "", body, "", "↑↓ Move    Space Toggle    Enter Select    Esc Back")
		case m.live.page == "proposal":
			p := core.PreviewInference(r)
			title, body = "Proposed installation", proposalSummary(p)
			if !m.live.rehearsal && r.HasWarnings() {
				body = "Installation blocked · check cluster warnings.\n" + body
			}
			if m.details {
				title, body = "Installation details", previewText(p)
			}
			if m.live.simulation != nil {
				title = "Review offline simulation"
				body = simulationSummary(p)
				if m.details {
					body += "\n\n" + simulationDigests(m.live.simulation)
				}
			}
		case m.live.page == "inventory":
			title, body = "Proposed inventory", inventoryText(core.PreviewInference(r), m.details)
			note = m.feedback
		case m.live.page == "diagnostics":
			title, body = "Technical diagnostics", inspectionDetails(r)
			if r.Failed && len(r.Blockers) > 0 {
				failure := r.Blockers[len(r.Blockers)-1]
				body = displayField(failure.Message) + "\n" + displayField(failure.NextAction) + "\n" + body
			}
		default:
			if r.Failed {
				title = "Discovery failed"
			}
			body = inspectionBody(r, compact)
			if p := core.PreviewInference(r); p != nil && r.ServedAPIs != nil {
				title, body = "Installation readiness", m.readinessBody(p)
				if !m.live.rehearsal && r.HasWarnings() {
					body += "\n! " + clusterWarnings(r)[0].title
				}
				if m.height >= 20 {
					note = m.feedback
				}
				if run := m.live.recorded; m.live.simulation != nil && run != nil {
					title, body = "Existing simulation", "Run "+displayField(run.ID)+" · "+displayField(run.Phase)+"\nA second installation will not overwrite this run."
				}
			}
		}
		hints := "↑↓ Move    Enter Select"
		if m.supportsDetails() {
			hints += "    " + m.detailHint()
		}
		hints += "    Esc Back"
		if p := m.live.warning; p != nil && len(p.items) > 1 {
			hints = "←→ Warnings    " + hints
		}
		return m.render(title, "", body, note, hints)
	}
	return m.pickerLayout()
}

// Keep both ends of generated kubeconfig names visible in narrow terminals.
func compactLabel(label string, width int) string {
	n := ansi.StringWidth(label)
	if n <= width || width < 8 {
		return ansi.Truncate(label, width, "…")
	}
	tail := width / 3
	return ansi.Truncate(label, width-tail, "…") + ansi.Cut(label, n-tail, n)
}

// Save the action key so a refresh that adds or drops a warnings row
// cannot move focus to a different action when navigating back.
type statusLocation struct {
	page, action string
	scroll       int
}

func (m *ui) openStatusPage(page string) {
	l := m.live
	pos := statusLocation{page: l.page, scroll: m.scroll}
	items := m.statusActions()
	if m.cursor < len(items) {
		pos.action = items[m.cursor].key
	}
	l.history = append(l.history, pos)
	l.page = page
	if page == "install-check" || page == "feature-bundles" || page == "inventory" || page == "proposal" || page == "remedies" || page == "gateway-guide" {
		m.details = false
	}
	if page == "warnings" {
		l.warning = &warningPage{items: clusterWarnings(l.report)}
	}
	m.cursor, m.scroll, m.feedback = 0, 0, ""
}

func (m *ui) backToStatus() {
	l := m.live
	if strings.HasPrefix(l.page, "install-") {
		l.install.plan = reference.Plan{}
	}
	m.details, l.warning, m.feedback = false, nil, ""
	n := len(l.history) - 1
	pos := l.history[n]
	// Returning from an optional view should resume the main task.
	if l.page == "inventory" || pos.page == "" && m.canInstall() {
		pos.action, pos.scroll = "", 0
	}
	l.page, l.history = pos.page, l.history[:n]
	m.scroll = pos.scroll
	m.cursor = max(0, slices.IndexFunc(m.statusActions(), func(item menuItem) bool { return item.key == pos.action }))
}

func primaryDetails(r core.Inspection) menuItem {
	switch {
	case r.Failed:
		if len(r.Blockers) > 0 && r.Blockers[len(r.Blockers)-1].Reason == "ACCESS_DENIED" {
			return menuItem{"View required access", "diagnostics"}
		}
		return menuItem{"View technical diagnostics", "diagnostics"}
	case identifiedInstallation(r):
		return menuItem{"View installation details", "installation"}
	case hasInstallationRecords(r):
		return menuItem{"View ownership records", "ownership"}
	default:
		return menuItem{"View installation prerequisites", "prerequisites"}
	}
}

func (m *ui) statusActions() []menuItem {
	l := m.live
	r := l.report
	retry := menuItem{"Refresh status", "retry"}
	if r.Failed || r.Eligibility() == "blocked" && !hasInstallationRecords(r) {
		retry.label = "Retry checks"
	}
	up := menuItem{"Back to overview", "return"}
	if n := len(l.history); n > 0 {
		switch l.history[n-1].page {
		case "diagnostics":
			up.label = "Back to diagnostics"
		case "feature-bundles":
			up.label = "Back to feature bundles"
		case "proposal":
			up.label = "Back to installation review"
		case "remedies":
			up.label = "Back to prerequisites"
		case "":
			if r.ServedAPIs != nil && core.PreviewInference(r) != nil {
				up.label = "Back to installation readiness"
			}
		case "prerequisites":
			up.label = "Back to prerequisites"
		case "installation":
			up.label = "Back to installation details"
		case "cluster":
			up.label = "Back to cluster details"
		}
	}
	review := menuItem{"Review and install", "prepare-install"}
	switch l.page {
	case "install-check", "install-run":
		return nil
	case "install-confirm":
		if m.details {
			return []menuItem{{"Back to confirmation", "install-inventory"}}
		}
		return []menuItem{{"Back", "return"}, {"Confirm and install", "approve-install"}, {"View resource inventory", "install-inventory"}}
	case "install-error":
		return []menuItem{up, {"Exit", "exit"}}
	case "install-complete", "install-incomplete":
		return []menuItem{{"Exit", "exit"}}
	case "warnings":
		items := []menuItem{up}
		if l.warning.current().command != "" {
			items = append(items, menuItem{"Copy diagnostic command", "copy"}, menuItem{"Print command and exit", "print"})
		}
		return append(items, retry)
	case "installation":
		return []menuItem{{"View managed resources", "resources"}, retry, up}
	case "resources":
		return []menuItem{up}
	case "cluster":
		items := []menuItem{up}
		if hasInstallationRecords(r) {
			items = append(items, menuItem{"View installation prerequisites", "prerequisites"})
		}
		return append(items, menuItem{"View technical diagnostics", "diagnostics"}, retry)
	case "prerequisites":
		if core.PreviewInference(r) != nil {
			return []menuItem{{"Select feature bundles", "feature-bundles"}, {"Resolve prerequisites", "remedies"}, {"Refresh checks", "retry"}, up}
		}
		return []menuItem{up, retry}
	case "gateway-guide":
		return []menuItem{up}
	case "remedies":
		if m.canInstall() {
			return []menuItem{review, up, {"Refresh checks", "retry"}}
		}
		if m.testTarget() && l.install.packageError != "" {
			return []menuItem{{"Refresh checks", "retry"}, up}
		}
		items := []menuItem{{"Refresh checks", "retry"}, up}
		if label, _ := gatewayGuide(r); label != "" {
			items = slices.Insert(items, 0, menuItem{label, "gateway-guide"})
		} else if p := core.PreviewInference(r); p != nil && p.Readiness().State != "blocked" {
			return []menuItem{{"Select feature bundles", "feature-bundles"}, up, {"Exit", "exit"}}
		}
		return items
	case "feature-bundles":
		if !l.servingSelected() {
			return []menuItem{{"[ ] Inference Serving", "toggle-serving"}, up}
		}
		items := []menuItem{{"[x] Inference Serving", "toggle-serving"}}
		if m.canInstall() {
			return append(items, review, menuItem{"Save preview and exit", "save-review"}, up)
		}
		return append(items, menuItem{"Review proposed installation", "proposal"}, up)
	case "proposal":
		if l.simulation != nil {
			if l.recorded != nil {
				return []menuItem{up}
			}
			return []menuItem{up, {"Approve simulation on " + r.Context, "simulate"}}
		}
		if p := core.PreviewInference(r); p != nil && p.Readiness().State != "blocked" {
			items := []menuItem{{"Save review and exit", "save-review"}, {"View resource and image inventory", "inventory"}, up, {"Exit without saving", "exit"}}
			if !l.rehearsal && r.HasWarnings() {
				return slices.Insert(items, 0, menuItem{"View cluster warnings", "warnings"})
			}
			if !l.rehearsal && referenceReviewCommand(r) != "" {
				items = slices.Insert(items, 1, menuItem{"Print test install review command and exit", "reference-review"})
			}
			return items
		}
		return []menuItem{up, {"View resource and image inventory", "inventory"}, {"Save review and exit", "save-review"}}
	case "inventory":
		return []menuItem{up, {"Save review and exit", "save-review"}}
	case "diagnostics":
		if core.PreviewInference(r) != nil {
			return []menuItem{{"Select feature bundles", "feature-bundles"}, up, retry}
		}
		return []menuItem{up, retry}
	case "ownership":
		return []menuItem{up, retry}
	}
	back := menuItem{"Choose another cluster", "back"}
	if l.recorded != nil {
		return []menuItem{{"Show run and exit", "show-run"}, back, {"Exit", "exit"}}
	}
	exit := menuItem{"Exit", "exit"}
	details := primaryDetails(r)
	items := []menuItem{details, {"View cluster details", "cluster"}, retry, back, exit}
	if p := core.PreviewInference(r); r.ServedAPIs != nil && p != nil {
		items = []menuItem{{"Select feature bundles", "feature-bundles"}, {"Resolve prerequisites", "remedies"}, {"View cluster details", "cluster"}, {"Refresh checks", "retry"}, back, exit}
		if m.canInstall() {
			items[0].label = "Change feature bundles"
			items[1].label = "View prerequisites"
			items = slices.Insert(items, 0, review)
		} else if m.testTarget() && l.install.packageError != "" {
			items[1].label = "Resolve test packages"
			items[0], items[1] = items[1], items[0]
		} else if l.simulation == nil && p.Readiness().State == "blocked" {
			items[0], items[1] = items[1], items[0]
		} else if !l.rehearsal {
			items[1].label = "View prerequisites"
		}
	}
	if r.Failed && len(r.Blockers) > 0 {
		switch r.Blockers[len(r.Blockers)-1].Reason {
		case "ACCESS_DENIED":
			items = []menuItem{details, retry, back, exit}
		case "CONTEXT_NOT_FOUND", "TARGET_INVALID", "KUBECONFIG_INVALID", "NO_CONTEXTS":
			items = []menuItem{back, retry, details, exit}
		default:
			items = []menuItem{retry, details, back, exit}
		}
	}
	if r.HasWarnings() {
		items = slices.Insert(items, 1, menuItem{fmt.Sprintf("View cluster warnings (%d)", len(clusterWarnings(r))), "warnings"})
	}
	return items
}

type warningPage struct {
	items []clusterWarning
	index int
}

func (p *warningPage) current() clusterWarning { return p.items[p.index] }

func (m *ui) finishInspection(r core.Inspection) {
	l := m.live
	previous := l.report
	l.simulation = nil
	l.recorded = nil
	if l.rehearsal && m.flow.action == "simulate" && !r.Failed {
		plan, err := rehearsal.Resolve(l.ctx, r)
		if err != nil {
			r.Failed = true
			r.Blockers = append(r.Blockers, core.Block("SIMULATION_INVALID", err.Error(), "Check the embedded fixture charts."))
		} else {
			l.simulation = &plan
			if store, ok := m.store.(inferenceStorage); ok {
				if path, e := store.RehearsalPath(r.Context); e == nil {
					if prior, e := rehearsal.Load(path); e == nil && prior.Context == r.Context {
						l.recorded = &prior
					}
				}
			}
		}
	}
	if previous.ClusterID != r.ClusterID || previous.Context != r.Context {
		l.bundleChoice = nil
	}
	l.report = r
	m.set(screenStatus)
	if !l.refreshing {
		if m.details {
			m.details = false
			m.openStatusPage("diagnostics")
		}
		return
	}
	l.refreshing = false
	reviewPage := l.page == "feature-bundles" || l.page == "inventory" || l.page == "proposal" || l.page == "remedies"
	if reviewPage && core.PreviewInference(r) == nil || r.Failed || previous.Failed || primaryDetails(previous).key != primaryDetails(r).key || r.ClusterID != previous.ClusterID {
		l.warning, m.details, l.page, l.history = nil, false, "", nil
		return
	}
	if p := l.warning; p != nil {
		items := clusterWarnings(r)
		i := slices.IndexFunc(items, func(f clusterWarning) bool { return f.key == p.current().key })
		if i < 0 {
			// An absent warning can also mean that a check could not be repeated.
			// Return to the updated overview without claiming resolution.
			m.backToStatus()
			if len(items) == 0 {
				m.cursor = 0
			}
			return
		}
		p.items, p.index = items, i
	}
	if l.page == "remedies" {
		m.backToStatus()
		m.cursor = 0
		if p := core.PreviewInference(r); p != nil && p.Readiness().State == "blocked" {
			m.feedback = "Checks refreshed · prerequisites still need attention"
		}
		return
	}
	if l.page == "" && m.testTarget() {
		m.cursor = 0
		return
	}
	if i := slices.IndexFunc(m.statusActions(), func(item menuItem) bool { return item.key == "retry" }); i >= 0 {
		m.cursor = i
	}
}

func referenceReviewCommand(r core.Inspection) string {
	if reference.Eligible(r) != nil || displayField(r.Context) != r.Context {
		return ""
	}
	return "rhai install --context=" + shellArgument(r.Context) + " --reference DIR --enable " + core.InferenceBundleID + " --dry-run"
}
