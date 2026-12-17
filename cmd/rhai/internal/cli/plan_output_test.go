package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestRestoreClaimedOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plan.json")
	claimed := filepath.Join(dir, ".rhai-plan-held")
	if err := os.WriteFile(claimed, []byte("unrelated"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(claimed)
	if err != nil {
		t.Fatal(err)
	}
	var conflict *core.Problem
	err = discardClaimedPlan(mock.Store{}, path, claimed, info)
	if !errors.As(err, &conflict) || conflict.Reason != "OUTPUT_CONFLICT" {
		t.Fatalf("expected output conflict, got %v", err)
	}
	if restored, err := os.Lstat(path); err != nil || !os.SameFile(info, restored) {
		t.Fatalf("original file not restored: %v", err)
	}
	if _, err := os.Lstat(claimed); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected leftover claim: %v", err)
	}
}

func TestClaimedPlanWithConcurrentOutput(t *testing.T) {
	for _, tc := range []struct {
		name     string
		invalid  bool
		replaced bool
	}{
		{name: "verified plan"},
		{name: "invalid plan", invalid: true},
		{name: "different valid plan claimed", replaced: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "plan.json")
			claimed := filepath.Join(dir, ".rhai-plan-held")
			store := mock.Store{Path: filepath.Join(dir, "state.json")}
			save := func(dest, release string) {
				invoke(t, store, 0, "install", "--context", "demo-direct", "--release", release, "--dry-run", "--output", dest)
			}
			save(path, mock.GA)
			original, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			if tc.replaced {
				save(claimed, mock.LatestPatch)
				if err := os.Rename(claimed, path); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Rename(path, claimed); err != nil {
				t.Fatal(err)
			}
			if tc.invalid {
				if err := os.WriteFile(claimed, []byte("unrelated"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before, err := os.ReadFile(claimed)
			if err != nil {
				t.Fatal(err)
			}
			// Another writer publishes after the claim, before cleanup.
			if err := os.WriteFile(path, []byte("new output"), 0600); err != nil {
				t.Fatal(err)
			}
			err = discardClaimedPlan(mock.Store{}, path, claimed, original)
			if data, readErr := os.ReadFile(path); readErr != nil || string(data) != "new output" {
				t.Fatalf("lost concurrent output: %q, %v", data, readErr)
			}
			if !tc.invalid && !tc.replaced {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := os.Lstat(claimed); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("verified plan was not removed: %v", err)
				}
				return
			}
			var conflict *core.Problem
			if !errors.As(err, &conflict) || conflict.Reason != "OUTPUT_CONFLICT" || !strings.Contains(conflict.NextAction, claimed) {
				t.Fatalf("missing recovery path: %+v", conflict)
			}
			if data, err := os.ReadFile(claimed); err != nil || !bytes.Equal(data, before) {
				t.Fatalf("lost preserved file: %v", err)
			}
		})
	}
}

func TestGuidedPreviewDestination(t *testing.T) {
	for _, tc := range []struct{ name, operation, keys string }{
		{"cancel at picker", "upgrade", "\x03"},
		{"switch to upgrade", "install", "\x1b[B\r\r"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store := mock.Store{Path: filepath.Join(dir, "state.json")}
			path := filepath.Join(dir, "plan.json")
			invoke(t, store, 0, "upgrade", "--context", "demo-helm", "--release", mock.GA, "--output", path)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var screen, notices bytes.Buffer
			cmd := New(store, true)
			cmd.SetIn(strings.NewReader(tc.keys))
			cmd.SetOut(&screen)
			cmd.SetErr(&notices)
			cmd.SetArgs([]string{"--demo", tc.operation, "--context", "demo-helm", "--release", mock.LatestPatch, "--output", path})
			if err := cmd.Execute(); !errors.Is(err, Exit(1)) || !strings.Contains(notices.String(), "No new plan saved") {
				t.Fatalf("expected abandoned output to be reported: %v, %s", err, notices.String())
			}
			if tc.operation == "install" && !strings.Contains(screen.String(), "Plan digest") {
				t.Fatal("switch did not finish a preview")
			}
			if after, err := os.ReadFile(path); err != nil || !bytes.Equal(before, after) {
				t.Fatal("abandoned plan was modified")
			}
			if _, err := os.Stat(store.Path); !os.IsNotExist(err) {
				t.Fatal("preview changed fixture state")
			}
		})
	}
}

func TestGuidedPreflightInvalidatesOnlyOnce(t *testing.T) {
	m := taskUI(t, "demo-argocd", "upgrade")
	path := filepath.Join(t.TempDir(), "plan.json")
	save := func() {
		invoke(t, m.store, 0, "upgrade", "--context", "demo-argocd", "--release", mock.GA, "--output", path)
	}
	save()
	info, err := inspectPlan(m.store, path)
	if err != nil {
		t.Fatal(err)
	}
	m.flow.dryRun, m.flow.output, m.flow.previousPlan = true, path, info
	m.flow.request.Deployer = "direct"
	m.prepare()
	if _, err := os.Stat(path); !os.IsNotExist(err) || m.screen != screenBlocked {
		t.Fatal("blocked preflight retained the old plan")
	}
	save()
	m.activate("fix-deployer")
	if m.screen != screenPreviewDone || !verifiedPlan(mock.Store{}, path) || publishPlan(path, m.plan) == nil {
		t.Fatal("retry replaced another preview's output")
	}
}

func TestBlockedRollbackInvalidatesPlan(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "restore.json")
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	invoke(t, store, 0, "convert", "--context", "demo-olm", "--release", mock.GA, "--yes")
	for _, tc := range []struct{ context, run, reason string }{
		{"demo-olm", "mig-demo-99", "RUN_NOT_FOUND"},
		{"demo-olm-rollback", "mig-demo-03", "STAGE_BLOCKED"},
		{"missing", "mig-demo-01", "CONTEXT_NOT_FOUND"},
	} {
		invoke(t, store, 0, "rollback", "--context", "demo-olm", "--run", "mig-demo-01", "--output", path)
		if !verifiedPlan(mock.Store{}, path) {
			t.Fatal("expected executable recovery plan")
		}
		result := invoke(t, store, 1, "rollback", "--context", tc.context, "--run", tc.run, "--output", path)
		if _, err := os.Stat(path); !os.IsNotExist(err) || result["reason"] != tc.reason {
			t.Fatalf("blocked preview left a plan at %s: %v %+v", path, err, result)
		}
	}
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	invoke(t, store, 1, "rollback", "--context", "demo-olm", "--run", "mig-demo-01", "--output", path)
	if got, err := os.ReadFile(path); err != nil || string(got) != "keep" {
		t.Fatal("replaced unrelated file")
	}
}

func TestFailedPlanPublicationCleansOnlyOwnSelection(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "selection.yaml")
	// A missing parent fails publication after the YAML has been created.
	if err := exportPlan(filepath.Join(dir, "missing", "plan.json"), config, core.Plan{}); err == nil {
		t.Fatal("published to a missing directory")
	}
	if _, err := os.Stat(config); !os.IsNotExist(err) {
		t.Fatal("selection left behind after plan publication failed")
	}
	created, err := (selection{}).create(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(config, filepath.Join(dir, "moved.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if discardSelection(config, created) == nil {
		t.Fatal("missed replacement")
	}
	if data, err := os.ReadFile(config); err != nil || string(data) != "replacement" {
		t.Fatal("removed another writer's selection")
	}
}
