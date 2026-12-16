package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	var conflict *mock.Problem
	err = discardClaimedPlan(path, claimed, info)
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
			err = discardClaimedPlan(path, claimed, original)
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
			var conflict *mock.Problem
			if !errors.As(err, &conflict) || conflict.Reason != "OUTPUT_CONFLICT" || !strings.Contains(conflict.NextAction, claimed) {
				t.Fatalf("missing recovery path: %+v", conflict)
			}
			if data, err := os.ReadFile(claimed); err != nil || !bytes.Equal(data, before) {
				t.Fatalf("lost preserved file: %v", err)
			}
		})
	}
}
