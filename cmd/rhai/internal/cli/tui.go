package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/spf13/cobra"
)

type screen int

const (
	screenContext screen = iota
	screenReading
	screenCluster
	screenRelease
	screenUnavailable
	screenBundles
	screenProvision
	screenPreviewDone
	screenReview
	screenOptions
	screenSavePlan
	screenDeployer
	screenOutput
	screenSaveSelection
	screenBlocked
	screenStatus
	screenRecovery
	screenFiles
	screenArtifact
	screenProgress
	screenResult
)

type menuItem struct {
	label string
	key   string
}

type ui struct {
	live             *liveSession
	welcomeDismissed bool
	store            Backend
	screen           screen
	flow             flow
	editing          *reviewEdit
	releaseChange    *releaseChange
	contexts         []core.Cluster
	filter           string
	filtering        bool
	help             bool
	progressIndex    int
	completed        *operationDone
	cursor           int
	cluster          core.Cluster
	bundles          []core.Bundle
	selected         map[string]bool
	releases         []string
	plan             core.Plan
	problem          *core.Problem
	draft            *selection
	editor           []string
	feedback         string
	savedPlan        string
	reopen           string
	preflightFailed  bool
	details          bool
	result           string
	runError         error
	progress         string
	pathInput        []rune
	pathTail         int
	images           []core.Image
	evidence         core.Evidence
	height           int
	width            int
	scroll           int
	color            bool
	noColor          bool
	graphics         bool
}

type operationDone struct {
	text    string
	err     error
	cluster *core.Cluster
	steps   []string
}

type renderPathError struct{ err *os.PathError }

func (a *app) runUI(cmd *cobra.Command, initial screen, f flow, saved ...core.Plan) error {
	_, noColor := os.LookupEnv("NO_COLOR")
	m := &ui{store: a.store, screen: initial, flow: f, details: a.verbose, noColor: noColor}
	_, rehearsal := a.reader.(inferenceDemo)
	if (!a.demo || rehearsal) && a.reader != nil {
		m.live = &liveSession{ctx: cmd.Context(), reader: a.reader, rehearsal: rehearsal}
		if f.context != "" {
			m.set(screenReading)
		} else {
			m.set(screenContext)
		}
		defer func() {
			if m.live != nil && m.live.cancel != nil {
				m.live.cancel()
			}
		}()
	} else {
		switch initial {
		case screenContext:
			if f.context != "" {
				m.loadContext()
			} else {
				m.set(screenContext)
			}
		case screenReview:
			m.set(screenReview)
			m.plan = saved[0]
		case screenRecovery:
			m.loadContext()
		}
	}
	if m.screen == screenPreviewDone {
		return a.finish(cmd, m.flow, m.plan, false, "")
	}
	p := tea.NewProgram(m, tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout()))
	_, err := p.Run()
	// The picker can explicitly switch to fixtures. Label any final output
	// with the mode that produced it.
	a.demo = m.live == nil || m.live.rehearsal
	if err != nil {
		return a.fail(cmd, err)
	}
	if rehearsal && m.live != nil && (m.live.approved != "" || m.live.showRun) {
		a.context = m.live.report.Context
		return a.runInferenceDemo(cmd, m.live.approved, "")
	}
	if m.live != nil && m.live.savedReview != "" {
		_, err = fmt.Fprintln(cmd.OutOrStdout(), "Saved non-executable review  "+displayField(m.live.savedReview)+"\nNo cluster changes were made.")
		return err
	}
	if m.live != nil && m.live.printCommand != "" {
		_, err = fmt.Fprintln(cmd.OutOrStdout(), m.live.printCommand)
		return err
	}
	if m.screen == screenPreviewDone {
		if err := a.finish(cmd, m.flow, m.plan, false, ""); err != nil {
			return err
		}
		if f.output == "" || m.flow.output == f.output {
			return nil
		}
	}
	if m.savedPlan != "" {
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "Saved plan    %s\nPlan digest   %s\nNext          %s\n", displayField(m.savedPlan), m.plan.Digest, displayField(a.applyHint(m.plan, m.savedPlan, "", false)))
		return err
	}
	if m.reopen != "" {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Selection saved. Preflight is still blocked.\nReopen with\n"+m.reopen); err != nil {
			return err
		}
	}
	if f.dryRun && f.output != "" {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "No new plan saved to "+displayField(f.output)+".")
		return Exit(1)
	}
	return m.exitStatus()
}

func (m *ui) exitStatus() error {
	if m.runError != nil || m.preflightFailed {
		return Exit(1)
	}
	return nil
}

func (m *ui) Init() tea.Cmd {
	if m.live != nil && m.screen == screenReading {
		return m.inspectTarget(m.flow.context)
	}
	if !m.welcome() || m.noColor {
		return nil
	}
	// JediTerm can leave the Kitty image query on the shell prompt after
	// the alternate screen closes. Use the Unicode hat without probing.
	if strings.EqualFold(os.Getenv("TERMINAL_EMULATOR"), "JetBrains-JediTerm") {
		return nil
	}
	return tea.RequestImageSupport
}

func (m *ui) set(s screen) {
	m.screen, m.cursor, m.scroll = s, 0, 0
	m.pathTail = 0
	m.feedback = ""
	switch s {
	case screenRecovery, screenArtifact, screenResult:
		m.preflightFailed, m.problem = false, nil
	}
	if !m.atHome() {
		m.welcomeDismissed = true
	}
	m.filter, m.filtering, m.help = "", false, false
	if s == screenContext {
		if m.live != nil {
			m.livePicker()
			return
		}
		var err error
		m.contexts, err = m.store.Clusters()
		if err != nil {
			m.block(err)
		}
	}
}

func (m *ui) block(err error) {
	m.draft = nil
	if !errors.As(err, &m.problem) {
		m.problem = core.Block("MOCK_ERROR", err.Error(), "Correct the fixture inputs and retry.")
	}
	if len(m.problem.Choices) > 0 && m.flow.request.Provision == "" {
		m.set(screenProvision)
		return
	}
	// Navigating back changes the displayed problem, but does not fix it.
	m.preflightFailed = true
	m.editor = nil
	if m.flow.config != "" && m.flow.request.Operation != "" {
		m.editor = configEditor()
	}
	m.set(screenBlocked)
}

func (m *ui) loadContext() {
	var err error
	m.cluster, err = m.store.Get(m.flow.context)
	if err != nil {
		m.block(err)
		return
	}
	if m.flow.request.Operation == "return" {
		m.prepare()
		return
	}
	if err := checkSelectors(m.cluster, m.flow.installation, m.flow.run, ""); err != nil {
		m.block(err)
		return
	}
	if m.flow.action == "prerequisites" {
		if problem := m.cluster.Capabilities.Blocker; problem != nil {
			m.block(problem)
			return
		}
		m.preflightFailed, m.problem = false, nil
		m.set(screenStatus)
		return
	}
	if m.flow.action == "manage" {
		m.set(screenCluster)
		return
	}
	if m.flow.request.Operation == "" {
		if m.flow.action == "collect" {
			m.evidence = m.store.SupportEvidence(m.cluster)
			m.set(screenArtifact)
			return
		}
		switch m.flow.action {
		case "resume", "commit", "rollback":
			run := m.cluster.Run
			if run != nil && (slices.Contains(core.Actions(run), m.flow.action) || (m.flow.run != "" && run.Completed(m.flow.action))) {
				m.set(screenRecovery)
				return
			}
			m.block(core.Block("STAGE_BLOCKED", "No eligible run for "+m.flow.action, demoCommand("status", "--context", m.cluster.Context)))
			return
		}
		m.set(screenStatus)
		return
	}
	if m.flow.action == "configure" {
		if !slices.Contains(m.cluster.Capabilities.Actions, "configure") {
			m.set(screenCluster)
			return
		}
		m.flow.request.Release = m.cluster.Installation.Release
	}
	r := m.flow.request
	if wrongOperation(r.Operation, m.cluster) || pendingRun(m.cluster) {
		m.preflightFailed = true
		m.set(screenCluster)
		return
	}
	if r.Operation == "convert" && m.cluster.Capabilities.Blocker != nil {
		m.prepare()
		return
	}
	if r.Release == "" && r.Operation == "install" && !m.flow.dryRun {
		// Keep the choices for Back from the initial bundle picker.
		m.releases = m.store.Releases()
		m.flow.request.Release = m.store.DefaultRelease(m.cluster.State, "install")
		if m.flow.request.Release == "" {
			m.pickRelease()
			return
		}
		m.chooseBundles()
		return
	}
	if r.Release == "" && (r.Operation == "install" || m.cluster.NeedsHandoff() || len(r.Enable)+len(r.Disable) == 0 && m.flow.config == "") {
		m.pickRelease()
		return
	}
	m.chooseBundles()
}

func (m *ui) pickRelease() {
	m.releases = m.store.Releases()
	if m.cluster.Installation != nil {
		caps := m.cluster.Capabilities
		m.releases = caps.Upgrades
		if m.flow.request.Operation == "convert" {
			m.releases = caps.Conversions
		}
	}
	if len(m.releases) == 0 {
		if m.cluster.Installation == nil {
			m.block(core.Block("TRANSITION_PATH_UNAVAILABLE", "No installable release is available.", "Check the release source and retry."))
			return
		}
		m.set(screenCluster)
		return
	}
	// A qualified conversion still requires explicit review of the handoff.
	if len(m.releases) == 1 && m.cluster.Installation != nil && m.cluster.Installation.Manager != "standalone Helm" {
		m.flow.request.Release = m.releases[0]
		m.releases = nil
		m.chooseBundles()
		return
	}
	m.set(screenRelease)
	m.cursor = max(0, slices.Index(m.releases, m.flow.request.Release))
}

func (m *ui) chooseBundles() {
	if m.flow.request.Operation == "convert" || m.flow.request.Operation == "return" ||
		(m.flow.request.Operation == "upgrade" && m.flow.action != "configure" && !m.flow.dryRun &&
			!m.cluster.NeedsHandoff() && m.cluster.Installation != nil && m.flow.request.Release != "" && m.flow.request.Release != m.cluster.Installation.Release) {
		m.prepare()
		return
	}
	r, err := m.flow.inputs()
	if err != nil {
		m.block(err)
		return
	}
	if r.Bundles != nil || len(r.Enable)+len(r.Disable) > 0 {
		m.prepare()
		return
	}
	m.editBundles()
}

func (m *ui) editBundles() {
	release := m.flow.request.Release
	if release == "" {
		release = m.store.DefaultRelease(m.cluster.State, m.flow.request.Operation)
	}
	bundles, err := m.store.Catalog(release)
	if err != nil {
		m.block(err)
		return
	}
	m.bundles = bundles
	r, err := m.flow.inputs()
	if err != nil {
		m.block(err)
		return
	}
	m.selected = map[string]bool{}
	current := r.Bundles
	if current == nil && m.flow.request.Operation == "upgrade" && m.cluster.Installation != nil {
		current = m.cluster.Installation.Bundles
	}
	if current == nil && m.flow.request.Operation != "upgrade" {
		current = core.Defaults(bundles)
	}
	for _, id := range append(append([]string{}, current...), r.Enable...) {
		m.selected[id] = true
	}
	for _, id := range r.Disable {
		delete(m.selected, id)
	}
	if m.flow.request.Operation == "upgrade" && m.cluster.Installation != nil && m.cluster.Installation.Manager == "standalone Helm" && r.Bundles == nil && len(r.Enable) == 0 && len(r.Disable) == 0 {
		m.selected["agent-ops"] = true
	}
	m.set(screenBundles)
	if m.cluster.NeedsHandoff() && m.cluster.Installation.Manager == "standalone Helm" {
		m.cursor = max(0, slices.IndexFunc(m.menu(), func(item menuItem) bool {
			return item.key == "agent-ops" && m.selected[item.key]
		}))
	}
}

func (m *ui) prepare() {
	if err := m.flow.beginPreview(m.store); err != nil {
		m.block(err)
		return
	}
	c, err := m.store.Get(m.flow.context)
	if err != nil {
		m.block(err)
		return
	}
	if m.flow.request.Operation == "return" && (c.Return == nil || c.Return.RunID != m.flow.run) {
		m.block(core.Block("PLAN_STALE", "The original conversion has changed.", demoCommand("status", "--context", c.Context)))
		return
	}
	if err := checkSelectors(c, m.flow.installation, "", ""); err != nil {
		m.block(err)
		return
	}
	m.cluster = c
	// Recheck when state has changed since the picker was opened.
	if wrongOperation(m.flow.request.Operation, c) || pendingRun(c) || (m.flow.action == "configure" && c.Installation.Release != m.flow.request.Release) {
		m.preflightFailed = true
		m.set(screenCluster)
		return
	}
	r, err := m.flow.inputs()
	if err != nil {
		m.block(err)
		return
	}
	m.plan, err = m.store.Plan(c, r)
	if err != nil {
		var conflict core.SelectionConflict
		if errors.As(err, &conflict) {
			err = core.Block("SELECTION_CONFLICT", err.Error(), "Edit the bundle selection and review the plan again.")
		}
		m.block(err)
		if r.Operation == "install" || r.Operation == "upgrade" {
			m.draft = reusableSelection(m.store, c, r)
		}
		return
	}
	m.preflightFailed, m.problem = false, nil
	m.editing = nil
	if m.flow.dryRun {
		// Bubble Tea can redraw before processing Quit. The previous screen
		// may still refer to the preflight problem we just cleared.
		m.set(screenPreviewDone)
		return
	}
	m.set(screenReview)
}

func (m *ui) menu() []menuItem {
	if m.live != nil {
		return m.liveMenu()
	}
	switch m.screen {
	case screenCluster:
		return m.clusterMenu()
	case screenContext:
		return m.contextMenu()
	case screenUnavailable:
		return []menuItem{{"Keep current release", "keep"}, {"Continue without unavailable bundles", "continue"}}
	case screenRelease:
		items := []menuItem{}
		for _, release := range m.releases {
			kind, compact := "GA", "GA"
			switch release {
			case mock.LatestPatch:
				kind, compact = "Latest patch", "Patch"
			case mock.EarlyAccess:
				kind, compact = "Early Access", "EA"
			}
			if m.width > 0 && m.width < 42 {
				kind = compact
			}
			catalog, _ := m.store.Catalog(release)
			label := fmt.Sprintf("%-13s  %-12s  %d feature bundles", release, kind, len(catalog))
			if m.width > 0 && m.width < 52 {
				label = fmt.Sprintf("%s · %s · %d bundles", release, kind, len(catalog))
			}
			items = append(items, menuItem{label, release})
		}
		return items
	case screenBundles:
		items, _ := m.bundleRows()
		return items
	case screenProvision:
		return []menuItem{{m.problem.Choices[0], "allow-install"}, {m.problem.Choices[1], "reuse-only"}}
	case screenOptions:
		return m.reviewOptions()
	case screenReview:
		if len(m.plan.Payload.Changes) == 0 {
			items := []menuItem{{"Back", "back"}, {"Cluster actions", "manage"}}
			if m.flow.action != "apply" {
				items = append(items, menuItem{"Save plan", "save-plan"})
			}
			return items
		}
		label := "Install on " + m.plan.Payload.Context
		if m.plan.Payload.Operation == "upgrade" {
			label = "Upgrade on " + m.plan.Payload.Context
		}
		if configurationChange(m.plan.Payload) {
			label = "Apply configuration on " + m.plan.Payload.Context
		}
		if m.plan.Payload.Operation == "return" {
			label = "Restore OLM on " + m.plan.Payload.Context
		}
		if m.plan.Payload.SourceManager == "OLM" {
			label = "Start handoff on " + m.plan.Payload.Context
		}
		if m.plan.Payload.SourceManager == "standalone Helm" {
			label = "Adopt OpenShell on " + m.plan.Payload.Context
		}
		if m.plan.Payload.Deployer == "argocd" {
			label = "Render GitOps stages"
			if m.flow.output == "" {
				label = "Choose GitOps directory"
			}
		}
		if m.width > 0 && ansi.StringWidth(label)+3 > m.width {
			label = strings.Split(label, " on ")[0]
		}
		items := []menuItem{{"Back", "back"}, {label, "approve"}}
		if m.plan.Payload.Deployer == "argocd" && m.flow.output != "" {
			items = append(items, menuItem{"Change GitOps directory", "directory"})
		}
		if m.flow.action != "apply" {
			if len(m.reviewOptions()) > 1 {
				items = append(items, menuItem{"Edit options", "options"})
			}
			items = append(items, menuItem{"Save plan", "save-plan"})
		}
		return items
	case screenDeployer:
		return []menuItem{{"Direct · update fixture state", "direct"}, {"Argo CD · render stage descriptions", "argocd"}}
	case screenBlocked:
		return m.blockedMenu()
	case screenStatus:
		items := []menuItem{}
		if pendingRun(m.cluster) {
			items = m.recoveryMenu()
		} else if m.flow.action == "prerequisites" || m.cluster.Installation == nil {
			action := m.cluster.Capabilities.Recommended
			items = append(items, menuItem{actionLabel(m.cluster, action), action})
		}
		return append(items, menuItem{"Cluster actions", "back"})
	case screenRecovery:
		return []menuItem{{"Back", "back"}, {recoveryAction(m.flow.action) + " " + m.cluster.Run.ID, "recover"}}
	case screenFiles:
		return []menuItem{{"Prepare an image inventory", "images"}, {"Inspect a support bundle", "analyze"}}
	case screenArtifact:
		label := "Save fixture inventory"
		if m.flow.action == "collect" {
			label = "Collect mock support archive"
		}
		return []menuItem{{"Back", "back"}, {label, "save"}}
	case screenResult:
		items := []menuItem{{"Choose a cluster", "switch"}, {"Exit", "exit"}}
		if m.cluster.ID != "" {
			items[0] = menuItem{"Cluster actions", "manage"}
		}
		if m.runError == nil && m.cluster.Run != nil && m.progress != "" {
			items = append(items, m.recoveryMenu()...)
		}
		return items
	default:
		return nil
	}
}

func recoveryLabel(action string) string {
	switch action {
	case "commit":
		return "Commit installation"
	case "rollback":
		return "Roll back installation"
	default:
		return "Resume or refresh verification"
	}
}

func (m *ui) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.screen == screenPreviewDone {
		return m, tea.Quit
	}
	switch msg := msg.(type) {
	case installDone:
		m.finishInstall(msg)
	case liveFrame:
		if m.live != nil && (m.screen == screenReading || m.live.installing()) && int(msg) == m.live.generation {
			m.live.frame++
			return m, nextLiveFrame(int(msg))
		}
	case inspected:
		if m.live != nil && m.screen == screenReading && msg.generation == m.live.generation {
			m.live.install = msg.install
			m.finishInspection(msg.report)
		}
	case tea.PasteMsg:
		if m.editingPath() {
			path := strings.TrimRight(msg.Content, "\r\n")
			if strings.IndexFunc(path, unicode.IsControl) < 0 {
				m.insertPath(path)
			}
		}
	case configEdited:
		if msg.err != nil {
			m.feedback = "Editor failed. Correct the file and retry checks. " + displayField(msg.err.Error())
		} else {
			m.retryChecks()
			if m.screen == screenPreviewDone {
				return m, tea.Quit
			}
		}
	case tea.WindowSizeMsg:
		m.height, m.width = msg.Height, msg.Width
		m.clampCursor(len(m.menu()))
	case tea.ImageSupportMsg:
		// Keep the Unicode rendering unless the terminal supports inline images.
		m.graphics = msg.Protocol == tea.ImageProtocolKitty || msg.Protocol == tea.ImageProtocolITerm2 || msg.Protocol == tea.ImageProtocolSixel
	case tea.ColorProfileMsg:
		m.color = !m.noColor && msg.Convert(ansi.Red) != nil
	case advanceStep:
		if m.completed != nil {
			m.progressIndex++
			if m.progressIndex < len(m.completed.steps) {
				return m, nextStep()
			}
			m.finishResult(*m.completed)
		}
	case renderPathError:
		m.runError = msg.err
		m.pathInput = []rune(m.flow.output)
		m.flow.output = ""
		m.set(screenOutput)
		m.feedback = "Cannot write here. " + displayField(msg.err.Err.Error()) + ". Choose another directory."
		if errors.Is(msg.err, os.ErrExist) {
			m.feedback = "That path already exists. Choose a new directory."
		}
	case operationDone:
		if len(msg.steps) > 0 && msg.err == nil {
			m.completed = &msg
			m.progressIndex = 0
			return m, nextStep()
		}
		m.finishResult(msg)
	case tea.KeyPressMsg:
		return m, m.key(msg)
	}
	return m, nil
}

type advanceStep struct{}

func nextStep() tea.Cmd {
	return tea.Tick(180*time.Millisecond, func(time.Time) tea.Msg { return advanceStep{} })
}

func (m *ui) finishResult(msg operationDone) {
	m.completed = nil
	m.result, m.runError = msg.text, msg.err
	if msg.cluster != nil {
		m.cluster = *msg.cluster
	} else {
		m.progress = ""
	}
	m.set(screenResult)
}

func (m *ui) supportsDetails() bool {
	if m.live != nil && m.screen == screenStatus {
		return m.live.page == "" || m.live.page == "install-confirm" || m.live.page == "proposal" || m.live.page == "inventory" || m.live.page == "remedies" || m.live.warning != nil
	}
	return m.screen == screenReview || m.screen == screenStatus || m.screen == screenRecovery || m.screen == screenBlocked
}

func (m *ui) detailHint() string {
	if m.live != nil && m.screen == screenStatus && m.live.warning != nil {
		if m.details {
			return "d Warning"
		}
		return "d Technical details"
	}
	if m.details {
		return "d Summary"
	}
	return "d Details"
}

func (m *ui) clampCursor(count int) {
	m.cursor = max(0, min(m.cursor, count-1))
}

func (m *ui) key(msg tea.KeyPressMsg) tea.Cmd {
	if m.live != nil && m.screen == screenStatus {
		l := m.live
		if l.installing() {
			if l.page == "install-check" && (msg.String() == "esc" || msg.String() == "ctrl+c") {
				l.cancel()
				l.generation++
				m.backToStatus()
			} else if msg.String() == "ctrl+c" {
				l.cancel()
				l.progress.update("Stopping installation")
			}
			return nil
		}
		if !m.help && msg.String() == "esc" && (l.page == "install-complete" || l.page == "install-incomplete") {
			return tea.Quit
		}
	}
	if m.screen == screenProgress {
		if msg.String() == "ctrl+c" && m.completed != nil {
			return tea.Quit
		}
		if m.completed != nil && msg.String() == "enter" {
			m.finishResult(*m.completed)
		}
		return nil
	}
	if m.editingPath() && msg.String() != "pgup" && msg.String() != "pgdown" {
		return m.editOutput(msg)
	}
	if msg.String() == "ctrl+c" {
		return tea.Quit
	}
	if m.help {
		if msg.String() == "?" || msg.String() == "esc" {
			m.help = false
		}
		return nil
	}
	if m.filtering {
		return m.editFilter(msg)
	}
	if msg.String() == "?" {
		m.help = true
		return nil
	}
	if m.live != nil && m.screen == screenStatus && m.live.warning != nil {
		page := m.live.warning
		switch msg.String() {
		case "left", "right":
			step := 1
			if msg.String() == "left" {
				step = -1
			}
			page.index = (page.index + step + len(page.items)) % len(page.items)
			m.scroll, m.cursor, m.feedback = 0, 0, ""
			return nil
		case "d", "esc":
			if msg.String() == "esc" && !m.details {
				m.backToStatus()
			} else {
				m.details, m.scroll, m.feedback = !m.details, 0, ""
			}
			return nil
		}
	}
	if m.live != nil && m.screen == screenContext && m.live.targetDetails {
		switch msg.String() {
		case "esc", "d":
			m.live.targetDetails, m.scroll = false, 0
			return nil
		case "pgup", "pgdown", "enter":
			// Keep the original selection fixed while reading its details.
		default:
			return nil
		}
	}
	if m.screen == screenContext || m.screen == screenBundles {
		if msg.String() == "/" {
			if m.live != nil && m.filter == "" {
				m.live.filterOrigin = m.cursor
			}
			m.scroll = 0
			m.filtering = true
			return nil
		}
		if msg.String() == "esc" && m.filter != "" {
			m.clearFilter()
			return nil
		}
	}
	items := m.menu()
	if m.cursor < 0 || m.cursor >= len(items) {
		m.clampCursor(len(items))
		if msg.String() == "enter" || msg.String() == "space" {
			return nil // The selected row disappeared. Do not activate another one.
		}
	}
	switch msg.String() {
	case "p":
		if m.screen == screenReview && len(m.plan.Payload.Changes) > 0 && m.flow.action != "apply" && m.plan.Payload.Operation != "install" && m.plan.Payload.Deployer == "direct" {
			return m.activate("pause")
		}
	case "f":
		if m.live == nil && m.atHome() {
			m.startTask("", "files")
		}
	case "esc":
		if m.atHome() {
			return tea.Quit
		}
		if m.live != nil && m.screen == screenStatus && m.live.page != "" {
			if m.details && (m.live.page == "remedies" || m.live.page == "install-confirm") {
				m.details, m.scroll = false, 0
				return nil
			}
			m.backToStatus()
			return nil
		}
		if m.live != nil {
			m.set(screenContext)
			return nil
		}
		m.back()
	case "up", "k", "shift+tab":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j", "tab":
		if m.cursor+1 < len(items) {
			m.cursor++
		}
	case "d":
		if m.live != nil && m.screen == screenContext && m.cursor < len(items) {
			_, m.live.targetDetails = m.live.target(items[m.cursor].key)
			m.scroll = 0
		} else if m.live != nil && m.screen == screenStatus {
			switch m.live.page {
			case "install-confirm":
				return m.liveAction("install-inventory")
			case "inventory", "proposal", "remedies":
				m.details = !m.details
				m.scroll = 0
			case "":
				if m.live.report.ServedAPIs != nil && core.PreviewInference(m.live.report) != nil {
					m.openStatusPage("remedies")
				} else {
					m.openStatusPage(primaryDetails(m.live.report).key)
				}
			}
		} else if m.supportsDetails() {
			m.details = !m.details
			m.scroll = 0
		}
	case "pgup", "pgdown":
		_, bounds := m.layout()
		delta := min(5, bounds.rows)
		if msg.String() == "pgup" {
			delta = -delta
		}
		m.scroll = max(0, min(bounds.end, min(m.scroll, bounds.end)+delta))
	case "space":
		if m.live != nil && m.screen == screenStatus && m.live.page == "feature-bundles" {
			if m.cursor < len(items) && items[m.cursor].key == "toggle-serving" {
				return m.liveAction("toggle-serving")
			}
			return nil
		}
		if m.screen == screenBundles {
			key := items[m.cursor].key
			if !m.selected[key] && m.cluster.ProviderBlocker != nil && len(mock.OpenShellBundles(m.bundles, []string{key})) > 0 {
				return nil
			}
			m.selected[key] = !m.selected[key]
			if len(mock.OpenShellBundles(m.bundles, []string{key})) > 0 {
				m.flow.request.Provision = ""
			}
		}
	case "enter":
		cmd := m.activate(items[m.cursor].key)
		if m.screen == screenPreviewDone {
			return tea.Quit
		}
		return cmd
	}
	return nil
}

func (m *ui) editingPath() bool {
	return m.screen == screenOutput || m.screen == screenSaveSelection || m.screen == screenSavePlan
}

func (m *ui) editOutput(key tea.KeyPressMsg) tea.Cmd {
	if m.live != nil && m.screen == screenSavePlan {
		m.feedback = ""
		switch key.String() {
		case "ctrl+u":
			m.pathInput, m.pathTail = nil, 0
			return nil
		case "enter":
			if strings.TrimSpace(string(m.pathInput)) == "" {
				m.feedback = "Enter a new filename, for example review.json."
				return nil
			}
		}
	}
	switch key.String() {
	case "esc":
		if m.live != nil {
			m.set(screenStatus)
			m.cursor = max(0, slices.IndexFunc(m.statusActions(), func(item menuItem) bool { return item.key == "save-review" }))
			return nil
		}
		if m.screen == screenSaveSelection {
			m.set(screenBlocked)
			return nil
		}
		switch m.flow.action {
		case "collect", "images":
			m.set(screenArtifact)
		case "analyze":
			m.set(screenFiles)
		default:
			m.set(screenReview)
		}
	case "ctrl+c":
		return tea.Quit
	case "home", "ctrl+a":
		m.pathTail = len(m.pathInput)
	case "end", "ctrl+e":
		m.pathTail = 0
	case "left":
		m.pathTail = min(len(m.pathInput), m.pathTail+1)
	case "right":
		m.pathTail = max(0, m.pathTail-1)
	case "backspace":
		if i := m.pathIndex(); i > 0 {
			m.pathInput = slices.Delete(m.pathInput, i-1, i)
		}
	case "delete":
		if i := m.pathIndex(); i < len(m.pathInput) {
			m.pathInput = slices.Delete(m.pathInput, i, i+1)
			m.pathTail--
		}
	case "enter":
		if len(m.pathInput) > 0 {
			if m.screen == screenSavePlan {
				if m.live != nil {
					r := m.live.report
					p := core.PreviewInference(r)
					if p == nil {
						m.feedback = "Refresh status before saving."
						return nil
					}
					path := string(m.pathInput)
					if err := writeJSON(path, reviewFields(r, p, m.live.rehearsal)); err != nil {
						m.feedback = "Choose a new file. " + displayField(err.Error())
						if errors.Is(err, os.ErrExist) {
							m.feedback = "File already exists. Choose a new file."
						}
						return nil
					}
					m.live.savedReview = path
					return tea.Quit
				}
				if err := m.saveReviewedPlan(string(m.pathInput)); err != nil {
					m.feedback = "Choose a new file. " + displayField(err.Error())
					return nil
				}
				return tea.Quit
			}
			if m.screen == screenSaveSelection {
				path := string(m.pathInput)
				if err := m.draft.save(path); err != nil {
					m.feedback = "Choose a new file. " + displayField(err.Error())
					return nil
				}
				m.reopen = m.reopenCommand(path)
				return tea.Quit
			}
			m.flow.output = string(m.pathInput)
			if m.flow.action == "images" || m.flow.action == "collect" {
				m.set(screenArtifact)
				m.cursor = 1
				return nil
			}
			if m.flow.action == "analyze" {
				m.set(screenProgress)
				return m.runArtifact
			}
			m.set(screenReview)
			m.cursor = 1
		}
	default:
		m.insertPath(key.Text)
	}
	return nil
}

func (m *ui) back() {
	if m.editing != nil {
		switch m.screen {
		case screenRelease, screenBundles, screenDeployer, screenBlocked:
			m.cancelEdit()
			return
		}
	}
	switch m.screen {
	case screenUnavailable:
		m.releaseChange = nil
		m.pickRelease()
	case screenReview, screenProvision:
		if m.flow.action == "apply" {
			m.chooseCluster()
		} else if m.flow.request.Operation == "convert" || m.flow.request.Operation == "return" ||
			(m.flow.request.Operation == "upgrade" && len(m.bundles) == 0 && m.screen == screenReview && !m.cluster.NeedsHandoff()) {
			m.startTask(m.cluster.Context, "manage")
		} else {
			m.editBundles()
		}
	case screenRecovery:
		m.set(screenStatus)
	case screenDeployer, screenOptions:
		m.set(screenReview)
	case screenArtifact:
		if m.flow.action == "images" {
			m.set(screenBundles)
		} else {
			m.startTask(m.flow.context, "manage")
		}
	case screenCluster:
		m.chooseCluster()
	case screenBlocked:
		if m.cluster.ID != "" {
			m.startTask(m.cluster.Context, "manage")
		} else {
			m.chooseCluster()
		}
	case screenBundles, screenRelease, screenStatus:
		if m.screen == screenBundles && len(m.releases) > 0 {
			release := m.flow.request.Release
			m.set(screenRelease)
			m.cursor = max(0, slices.Index(m.releases, release))
			return
		}
		if m.flow.action == "images" {
			m.startTask("", "files")
			return
		}
		m.startTask(m.cluster.Context, "manage")
	default:
		m.chooseCluster()
	}
}

func (m *ui) activate(key string) tea.Cmd {
	if m.live != nil {
		return m.liveAction(key)
	}
	switch m.screen {
	case screenCluster:
		m.clusterAction(key)
	case screenContext:
		m.flow.context = key
		m.loadContext()
	case screenRelease:
		m.selectRelease(key)
	case screenUnavailable:
		change := m.releaseChange
		m.releaseChange = nil
		if key == "continue" {
			m.changeRelease(change)
		} else if m.editing != nil {
			m.cancelEdit()
		} else {
			m.set(screenBundles)
		}
	case screenBundles:
		m.flow.request.Bundles = m.selectedIDs()
		m.flow.request.Enable, m.flow.request.Disable = nil, nil
		if m.flow.action == "images" {
			var err error
			m.images, err = m.store.Images(m.flow.request.Release, "mirror.demo.invalid", m.flow.request.Bundles, false)
			if err != nil {
				m.block(err)
				return nil
			}
			m.set(screenArtifact)
			return nil
		}
		m.prepare()
	case screenProvision:
		m.flow.request.Provision = key
		m.prepare()
	case screenReview, screenOptions:
		if m.screen == screenOptions && key != "back" {
			m.beginEdit()
		}
		switch key {
		case "options":
			m.set(screenOptions)
		case "save-plan":
			m.pathInput = nil
			m.set(screenSavePlan)
		case "bundles":
			m.editBundles()
		case "release":
			m.pickRelease()
		case "manage":
			m.startTask(m.plan.Payload.Context, "manage")
		case "directory":
			m.pathInput = []rune(m.flow.output)
			m.set(screenOutput)
		case "approve":
			if len(m.plan.Payload.Changes) == 0 {
				return nil
			}
			if m.plan.Payload.Deployer == "argocd" && m.flow.output == "" {
				m.pathInput = nil
				m.set(screenOutput)
				break
			}
			m.progress = runChecklist(m.plan, "")
			m.set(screenProgress)
			return m.execute
		case "deployer":
			m.set(screenDeployer)
			if m.plan.Payload.Deployer == "argocd" {
				m.cursor = 1
			}
		case "pause":
			m.flow.request.Pause = !m.plan.Payload.Pause
			m.prepare()
		default:
			m.back()
		}
	case screenDeployer:
		if m.plan.Payload.Deployer != key {
			m.flow.output = ""
			m.flow.request.Provision = ""
		}
		m.flow.request.Deployer = key
		if key == "argocd" {
			m.flow.request.Pause = false
		}
		m.prepare()
	case screenBlocked:
		switch key {
		case "retry", "reconsider":
			if key == "reconsider" {
				m.flow.request.Provision = ""
			}
			m.retryChecks()
		case "edit-config":
			return m.editConfig()
		case "save-selection":
			m.pathInput = []rune(m.flow.saveConfig)
			m.set(screenSaveSelection)
		case "exit":
			return tea.Quit
		case "edit":
			m.editBundles()
		case "release":
			m.flow.request.Release = ""
			m.flow.request.Provision = ""
			m.bundles = nil
			m.pickRelease()
		case "clear-source":
			m.flow.olmSource = ""
			m.prepare()
		case "fix-deployer":
			if m.gitOps() && m.flow.request.Pause {
				m.flow.request.Pause = false
			} else {
				m.flow.request.Deployer = ""
				// A dry run saves JSON regardless of the corrected owner.
				if !m.flow.dryRun {
					m.flow.output = ""
				}
			}
			m.flow.request.Provision = ""
			m.prepare()
		default:
			m.clusterAction(key)
		}
	case screenStatus:
		if key == "back" {
			m.back()
		} else {
			m.clusterAction(key)
		}
	case screenRecovery:
		if key == "recover" {
			if m.flow.run == "" {
				m.flow.run = m.cluster.Run.ID
			}
			m.progress = recoveryLabel(m.flow.action) + " · " + m.flow.run
			m.set(screenProgress)
			return m.recover
		}
		m.back()
	case screenFiles:
		if key == "images" {
			m.startTask("", "images")
		} else {
			m.flow.action = "analyze"
			m.pathInput = nil
			m.set(screenOutput)
		}
	case screenArtifact:
		if key == "back" {
			m.back()
		} else if m.flow.output == "" {
			m.pathInput = nil
			m.set(screenOutput)
		} else {
			m.set(screenProgress)
			return m.runArtifact
		}
	case screenResult:
		if key == "exit" {
			return tea.Quit
		}
		m.clusterAction(key)
	}
	return nil
}

func (m *ui) runArtifact() tea.Msg {
	path := m.flow.output
	switch m.flow.action {
	case "images":
		err := writeJSON(path, inventoryData(m.flow.request.Release, "mirror.demo.invalid", m.images))
		return operationDone{text: "Saved mock image inventory to " + path, err: err}
	case "collect":
		err := writeSupport(path, m.evidence)
		return operationDone{text: "Saved mock support archive to " + path, err: err}
	default:
		evidence, err := readSupport(path)
		return operationDone{text: evidenceText(evidence), err: err}
	}
}

func (m *ui) execute() tea.Msg {
	if m.plan.Payload.Deployer == "argocd" {
		dir := m.flow.output
		if dir == "" {
			return operationDone{err: fmt.Errorf("choose a new directory to render mock GitOps stages")}
		}
		err := renderStages(m.store, dir, m.plan, m.plan.Digest, "interactive", m.flow.saveConfig)
		var pathErr *os.PathError
		if errors.As(err, &pathErr) && pathErr.Path != m.flow.saveConfig {
			return renderPathError{pathErr}
		}
		return operationDone{text: "Rendered mock stage descriptions to " + dir, err: err}
	}
	if path := m.flow.saveConfig; path != "" {
		if err := writeSelection(path, m.plan); err != nil {
			return operationDone{err: err}
		}
	}
	result, err := m.store.Apply(m.flow.context, m.plan, m.plan.Digest, "interactive")
	if err != nil {
		return operationDone{err: err}
	}
	c := result.Cluster
	if c.Run == nil || c.Run.Plan.Digest != m.plan.Digest {
		return operationDone{text: strings.Join(result.Events, "\n")}
	}
	text := "Run " + c.Run.ID + " · " + c.Run.Checkpoint + "\n\n" + runChecklist(c.Run.Plan, c.Run.Checkpoint)
	return operationDone{text: text, cluster: &c, steps: result.Events}
}

func (m *ui) recover() tea.Msg {
	result, err := m.store.Recover(m.flow.context, m.flow.run, m.flow.action)
	if err != nil {
		return operationDone{err: err}
	}
	c := result.Cluster
	text := statusView(m.store, c, false)
	if c.Run.Checkpoint == "verified" || c.Run.Checkpoint == "committed" {
		text = "Run " + c.Run.ID + " · " + c.Run.Checkpoint + "\n\n" + runChecklist(c.Run.Plan, c.Run.Checkpoint)
	}
	return operationDone{text: text, cluster: &c}
}

func (m *ui) View() tea.View {
	view, _ := m.layout()
	return view
}

func (m *ui) layout() (tea.View, scrollBounds) {
	if m.live != nil {
		return m.liveLayout()
	}
	var title, header, body, note, footer string
	footer = "↑↓ Move    Enter Select    Esc Back"
	switch m.screen {
	case screenCluster:
		title, header, body = m.clusterView()
	case screenContext:
		title = "Choose a cluster"
		footer = "↑↓ Move    / Filter    Enter Select"
		if m.atHome() {
			title = "Choose a demo cluster"
			footer += "    f Files"
		} else if m.flow.request.Operation != "" {
			title += " for " + m.flow.request.Operation
		}
		footer += "    " + m.pickerEscape()
		if items := m.menu(); m.cursor < len(items) {
			key := items[m.cursor].key
			for _, c := range m.contexts {
				if c.Context != key {
					continue
				}
				note = " " + m.styled(secondaryStyle, "API  "+c.APIServer)
				if m.width > 0 && m.width < contextColumns {
					note = " " + m.styled(secondaryStyle, contextState(c)) + "\n " + c.APIServer
				}
				break
			}
		}
	case screenUnavailable:
		change := m.releaseChange
		title, header = "Review selection changes", m.flow.context+" · "+m.flow.request.Release+" → "+change.target
		body = "Unavailable in " + change.target + "\n− " + strings.Join(change.missing, "\n− ") +
			fmt.Sprintf("\n\nSelections to keep · %d", len(change.keep))
	case screenRelease:
		title, header = "Choose a target release", m.flow.context
		if inst := m.cluster.Installation; inst != nil {
			body = "Installed · " + inst.Release + " · " + deployerLabel(inst.Manager)
			if len(m.releases) > 0 {
				body += "\nRecommended · " + m.releases[0]
			}
		}
	case screenBundles:
		title = "Choose feature bundles"
		footer = "↑↓ Move    / Filter    Space Toggle    " + m.bundleEnter() + "    " + m.pickerEscape()
	case screenPreviewDone:
		return tea.View{AltScreen: true}, scrollBounds{}
	case screenProvision:
		title, header = "Agent Sandbox is missing", m.flow.context+" · "+strings.Join(m.problem.Bundles, ", ")
		body = m.problem.Message + "\n\nReview the OLM Subscription in the plan before approving any changes."
	case screenOptions:
		title, header = "Edit options", m.plan.Payload.Context
		body = "Changes require a fresh review."
	case screenSavePlan:
		title, header = "Save plan", m.plan.Payload.Context+" · New JSON file · no installation changes"
		body, footer = m.feedback, "←/→ Move    Enter Save and exit    Esc Back"
	case screenReview:
		title = "Review and approve the plan"
		if configurationChange(m.plan.Payload) {
			title = "Review configuration"
		}
		if m.plan.Payload.Operation == "return" {
			title = "Roll back management conversion"
		}
		if len(m.plan.Payload.Changes) == 0 {
			title = "Already matches the plan"
		}
		header, body = reviewView(m.store, m.plan, m.details)
		if len(m.plan.Payload.Changes) > 0 || m.details {
			note = "Plan digest " + m.plan.Digest
		}
		footer = "↑↓ Move    Enter Select    " + m.detailHint() + "    Esc Back"
	case screenDeployer:
		title, header = "Choose a deployer", displayField(m.flow.context)
	case screenOutput:
		title = "GitOps output directory"
		header = m.plan.Payload.Context + " · New local directory · review before writing"
		switch m.flow.action {
		case "collect", "images":
			title, header = "Output file", ""
		case "analyze":
			title, header = "Mock archive to inspect", ""
		}
		body, footer = m.feedback, "←/→ Move    Enter Use path    Esc Back"
	case screenSaveSelection:
		title, header = "Save selection and exit", displayField(m.flow.context)+" · New YAML file · no installation changes"
		body = strings.TrimSpace(m.feedback + "\n\nBundles  " + strings.Join(m.draft.Bundles, ", "))
		if consent := m.draft.Provision[mock.AgentSandbox]; consent != "" {
			body += "\nAgent Sandbox  " + consent
		}
		footer = "←/→ Move    Enter Save and exit    Esc Back"
	case screenBlocked:
		title, header = "Preflight blocked", m.flow.context
		footer += "    " + m.detailHint()
		if m.details && m.problem.Dependency != "" {
			header += " · " + m.problem.Dependency
		}
		body = m.problem.Message + "\n\nNext step\n  " + m.problem.NextAction
		if m.problem.Dependency == mock.AgentSandbox && !m.details && m.cluster.Provider == "" {
			title = "Agent Sandbox is missing"
			body = "You chose to reuse an existing provider. None was found.\nAsk an administrator to install Agent Sandbox, then retry."
		}
		if m.problem.Dependency == mock.AgentSandbox && (m.cluster.Provider == "denied" || m.cluster.Provider == "incompatible") {
			if !m.details {
				title = "Agent Sandbox access denied"
				if m.cluster.Provider == "incompatible" {
					title = "Agent Sandbox conflict"
				}
				body = "Administrator action\n  Install a compatible Agent Sandbox operator in openshift-operators and verify API readiness."
			} else {
				body = m.problem.Message + "\n\nAdministrator action\n  Provide a compatible Agent Sandbox operator in openshift-operators and verify the Agent Sandbox API is ready."
			}
		}
		if len(m.problem.Bundles) > 0 {
			header += "\nRequired by  " + strings.Join(m.problem.Bundles, ", ")
		}
		if m.flow.config != "" && m.flow.request.Operation != "" {
			body += "\nConfig  " + displayField(m.flow.config)
			if len(m.editor) == 0 {
				body += "\nEdit the file externally, then retry checks."
			}
		}
		if m.feedback != "" {
			body += "\n" + m.feedback
		}
		note = " No fixture changes"
		if m.details {
			note = " " + m.problem.Reason + " · No fixture changes"
		}
	case screenStatus:
		title, body = "Installation status", statusView(m.store, m.cluster, m.details)
		footer += "    " + m.detailHint()
		if m.flow.action == "prerequisites" {
			title, body = "Prerequisites", prerequisiteSummary(m.cluster)
			if m.details {
				body += "\n\n" + statusView(m.store, m.cluster, true)
			}
		}
		if m.flow.action == "doctor" {
			title = "Diagnose or recover a run"
			finding, next := diagnosis(m.cluster)
			if m.cluster.Installation == nil && !pendingRun(m.cluster) {
				next = "Start an installation on this cluster."
			}
			header = finding + "\n" + next
		}
	case screenRecovery:
		title = "Review " + m.flow.action
		header = recoverySummary(m.cluster, m.flow.action)
		if m.details {
			body = statusView(m.store, m.cluster, true)
		}
		footer += "    " + m.detailHint()
	case screenFiles:
		title = "File tools"
	case screenArtifact:
		if m.flow.action == "collect" {
			title, body = "Review fixture evidence", evidenceText(m.evidence)
		} else {
			title = "Review mock image inventory"
			lines := []string{m.flow.request.Release + " · mirror.demo.invalid"}
			for _, image := range m.images {
				lines = append(lines, image.Component+" · "+image.Purpose)
			}
			body = strings.Join(lines, "\n")
		}
	case screenProgress:
		title, body, footer = "Mock operation in progress", m.progress, ""
		if m.completed != nil {
			var events []string
			for i, event := range m.completed.steps {
				mark := "○ "
				if i < m.progressIndex {
					mark = "✓ "
				}
				if i == m.progressIndex {
					mark = ">   "
				}
				events = append(events, mark+event)
			}
			title = "Mock operation summary"
			header = fmt.Sprintf("Step %d of %d · %s", m.progressIndex+1, len(events), m.flow.context)
			body = strings.Join(events, "\n")
			footer = "Enter Show result"
		} else if body == "" {
			body = "Preparing the local artifact."
		}
	case screenResult:
		title, header, body = "✓ Mock operation complete", displayField(m.flow.context), m.result
		if m.runError != nil {
			title = "✗ Mock operation failed"
			body = m.runError.Error()
		}
	}
	return m.render(title, header, body, note, footer)
}
