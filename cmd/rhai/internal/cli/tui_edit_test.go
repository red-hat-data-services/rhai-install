package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestReleaseEditPreservesSelection(t *testing.T) {
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m := taskUI(t, "demo-direct", "install")
	m.selected["agent-ops"] = true
	delete(m.selected, "model-serving")
	m.key(enter)
	m.activate("allow-install")
	original := m.plan
	m.activate("options")
	m.activate("release")
	m.activate(mock.GA)
	m.key(enter)
	p := m.plan.Payload
	if m.screen != screenReview || p.TargetRelease != mock.GA || m.plan.Digest == original.Digest ||
		!slices.Equal(p.Requested, original.Payload.Requested) || p.Provision != "allow-install" {
		t.Fatalf("lost choices after release edit: %s", m.View().Content)
	}
	digest := m.plan.Digest
	for _, accept := range []bool{false, true} {
		m.activate("options")
		m.activate("release")
		m.activate(mock.EarlyAccess)
		requireContent(t, m.View().Content, "agent-ops", mock.EarlyAccess, "> Keep current release")
		if !accept {
			m.key(enter)
			if m.screen != screenOptions {
				t.Fatal("keep did not return to edit options")
			}
			m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
			if m.screen != screenReview || m.plan.Digest != digest {
				t.Fatal("keep changed the reviewed plan")
			}
			continue
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyDown})
		m.key(enter)
		m.key(enter)
		p = m.plan.Payload
		if m.screen != screenReview || p.TargetRelease != mock.EarlyAccess || p.Provision != "" ||
			!slices.Equal(p.Requested, []string{"data-science-workspaces", "model-registry-catalog"}) {
			t.Fatalf("unexpected selection after accepting exclusions: %v", p.Requested)
		}
	}
}

func TestReleasePickerPreservesUnsavedChoices(t *testing.T) {
	m := taskUI(t, "demo-direct", "install")
	esc := tea.KeyPressMsg{Code: tea.KeyEsc}
	m.selected = map[string]bool{"agent-ops": true}
	m.key(esc)
	m.activate(mock.EarlyAccess)
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.screen != screenBundles || !slices.Equal(m.selectedIDs(), []string{"agent-ops"}) {
		t.Fatal("keeping the release reset the pending selection")
	}
	clear(m.selected)
	m.key(esc)
	m.activate(mock.GA)
	if m.screen != screenBundles || len(m.selectedIDs()) != 0 {
		t.Fatal("restored defaults over a foundation-only choice")
	}
}

func TestCancelReviewEdit(t *testing.T) {
	m := taskUI(t, "demo-direct", "install")
	m.selected["agent-ops"] = true
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.activate("allow-install")
	digest := m.plan.Digest
	esc := tea.KeyPressMsg{Code: tea.KeyEsc}
	for _, choice := range []string{"release", "deployer", "bundles"} {
		m.activate("options")
		m.cursor = slices.IndexFunc(m.menu(), func(item menuItem) bool { return item.key == choice })
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		if choice == "bundles" {
			m.filter = "agent ops"
			m.key(tea.KeyPressMsg{Code: tea.KeySpace})
			if m.selected["agent-ops"] {
				t.Fatal("did not edit Agent Ops")
			}
			m.key(esc) // clear filter
		}
		m.key(esc)
		if m.screen != screenOptions || m.menu()[m.cursor].key != choice {
			t.Fatalf("lost focus after cancelling %s", choice)
		}
		m.key(esc)
		if m.screen != screenReview || m.menu()[m.cursor].key != "back" || m.plan.Digest != digest ||
			!m.selected["agent-ops"] || m.flow.request.Provision != "allow-install" {
			t.Fatalf("lost review after cancelling %s", choice)
		}
	}
}

func TestSaveEditedPlanAfterRejectedRender(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "selected.yaml")
	m := taskUI(t, "demo-gitops", "install")
	m.flow.saveConfig = config
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m.key(enter)
	before := m.plan.Payload.Requested
	m.flow.output = dir
	m.Update(m.activate("approve")())
	if _, err := os.Stat(config); !os.IsNotExist(err) || m.screen != screenOutput {
		t.Fatal("failed render published a selection")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.activate("options")
	m.activate("bundles")
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	m.key(enter)
	path := filepath.Join(dir, "edited.json")
	if err := m.saveReviewedPlan(path); err != nil {
		t.Fatal(err)
	}
	selection, err := readSelection(config)
	if err != nil || slices.Equal(before, selection.Bundles) || !slices.Equal(selection.Bundles, m.plan.Payload.Requested) {
		t.Fatalf("selection and edited plan differ: %v, %v", selection, err)
	}
	if _, err := os.Stat(fixturePath(t, m)); !os.IsNotExist(err) {
		t.Fatal("saving the plan changed the fixture")
	}
}

func TestCompactConfirmationDetails(t *testing.T) {
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	gitops := taskUI(t, "demo-argocd", "upgrade")
	gitops.activate("options")
	gitops.activate("bundles")
	gitops.key(tea.KeyPressMsg{Code: tea.KeySpace})
	gitops.selected["agent-ops"] = true
	gitops.key(enter)
	gitops.activate("allow-install")
	gitops.activate("approve")
	gitops.pathInput = []rune("./gitops")
	gitops.key(enter)
	collect := taskUI(t, "demo-olm-rollback", "manage")
	collect.activate("collect")
	collect.activate("save")
	collect.pathInput = []rune("evidence.tar.gz")
	collect.key(enter)
	for _, size := range [][2]int{{60, 18}, {80, 24}} {
		for _, scroll := range []int{0, 999} {
			for _, m := range []*ui{gitops, collect} {
				m.width, m.height, m.scroll = size[0], size[1], scroll
				assertFits(t, m)
			}
			requireContent(t, strings.ReplaceAll(gitops.View().Content, "\n", ""), "Remove model-serving · retain customer data",
				"Agent Sandbox OLM Subscription", "Output  ./gitops", "> Render GitOps stages", gitops.plan.Digest)
			requireContent(t, collect.View().Content, "Output  evidence.tar.gz", "> Collect mock support archive")
		}
	}
}

func TestSameReleaseNoChanges(t *testing.T) {
	m := taskUI(t, "demo-helm", "configure")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	requireContent(t, m.View().Content, "Already matches", "Save plan")
	for _, text := range []string{preview(m.store, m.plan, false), m.View().Content} {
		if strings.Contains(text, mock.GA+" → "+mock.GA) {
			t.Fatalf("misleading upgrade: %s", text)
		}
	}
}

func TestCompactBundleShortcuts(t *testing.T) {
	m := taskUI(t, "demo-direct", "install")
	m.width, m.height = 60, 18
	requireContent(t, m.View().Content, "Enter Review", "Esc Release")
	m.filter = "openshell"
	m.flow.dryRun = true
	requireContent(t, m.View().Content, "Enter Preview", "Esc Clear")
	m.flow.output = "plan.json"
	requireContent(t, m.View().Content, "Enter Save preview", "Esc Clear")
	assertFits(t, m)
}

func TestLongPathEditing(t *testing.T) {
	m := taskUI(t, "demo-helm", "upgrade")
	m.activate("save-plan")
	m.width, m.height = 60, 18
	prefix := strings.Repeat("界面/", 100)
	m.Update(tea.PasteMsg{Content: prefix + "file.jsox"})
	requireContent(t, m.View().Content, "…", "file.jsox│", "Enter Save and exit")
	m.key(tea.KeyPressMsg{Code: tea.KeyLeft})
	m.key(tea.KeyPressMsg{Code: tea.KeyDelete})
	m.Update(tea.PasteMsg{Content: "n"})
	m.key(tea.KeyPressMsg{Code: tea.KeyHome})
	requireContent(t, m.View().Content, "│界面/")
	m.key(tea.KeyPressMsg{Code: tea.KeyRight})
	m.Update(tea.PasteMsg{Content: "a"})
	requireContent(t, m.View().Content, "界a│面/")
	m.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
	requireContent(t, m.View().Content, "file.json│")
	if string(m.pathInput) != prefix+"file.json" {
		t.Fatal("editing corrupted the path")
	}
	assertFits(t, m)
}
