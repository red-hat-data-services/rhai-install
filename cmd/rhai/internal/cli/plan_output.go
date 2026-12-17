package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// Check both destinations before invalidating a reviewed plan. The selection
// must be new, even when an existing plan is referenced through another name.
func checkPlanDestinations(plan, selection string) error {
	if _, err := os.Lstat(selection); err == nil {
		return fmt.Errorf("--save-config requires a new file separate from --output, for example --save-config selection.yaml")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// The files may not exist yet. Compare the directories to catch relative
	// paths and symlink aliases, and avoid case-only collisions on macOS.
	planDir, planName := filepath.Split(plan)
	configDir, configName := filepath.Split(selection)
	// Split includes the trailing separator, or returns "" for the current directory.
	configParent, err := os.Stat(configDir + ".")
	if err != nil {
		return err
	}
	planParent, err := os.Stat(planDir + ".")
	if err != nil {
		return err
	}
	if os.SameFile(planParent, configParent) && strings.EqualFold(planName, configName) {
		return fmt.Errorf("choose separate files for --output and --save-config, for example --output plan.json --save-config selection.yaml")
	}
	return nil
}

// Inspect the destination when the command starts, without consuming a plan
// while the user is still choosing a cluster, release or bundles.
func inspectPlan(backend planVerifier, path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || !verifiedPlan(backend, path) {
		return nil, outputConflict(path)
	}
	return info, nil
}

// Invalidate once per attempt. Never claim another preview's output while
// retrying a blocked plan or returning from an interactive picker.
func (f *flow) beginPreview(backend planVerifier) error {
	if f.previousPlan == nil {
		return nil
	}
	path := f.output
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		f.previousPlan = nil
		return nil
	}
	if err != nil {
		return err
	}
	if !os.SameFile(info, f.previousPlan) || info.Size() != f.previousPlan.Size() || !info.ModTime().Equal(f.previousPlan.ModTime()) {
		return outputConflict(path)
	}
	// A regular placeholder also prevents a directory from being moved here.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".rhai-plan-*")
	if err != nil {
		return err
	}
	claimed := tmp.Name()
	if err := tmp.Close(); err != nil {
		_ = os.Remove(claimed)
		return err
	}
	if err := os.Rename(path, claimed); err != nil {
		_ = os.Remove(claimed)
		return err
	}
	if err := discardClaimedPlan(backend, path, claimed, info); err != nil {
		return err
	}
	f.previousPlan = nil
	return nil
}

func outputConflict(path string) *core.Problem {
	return core.Block("OUTPUT_CONFLICT", fmt.Sprintf("Cannot replace %s with a plan.", path), "Choose a new plan file.")
}

func verifiedPlan(backend planVerifier, path string) bool {
	var plan core.Plan
	return decodeJSON(path, &plan) == nil && backend.Verify(plan, plan.Digest) == nil
}

func discardClaimedPlan(backend planVerifier, path, claimed string, original os.FileInfo) error {
	info, err := os.Lstat(claimed)
	if err == nil && os.SameFile(original, info) && verifiedPlan(backend, claimed) {
		return os.Remove(claimed)
	}

	// Rename could overwrite a concurrent writer. Link restores the original
	// name only if it is still free. Keep the claimed file if restoration fails.
	conflict := outputConflict(path)
	if err := os.Link(claimed, path); err != nil {
		conflict.NextAction = fmt.Sprintf("Recover the preserved file at %s. Choose a new plan file.", claimed)
	} else if err := os.Remove(claimed); err != nil {
		conflict.NextAction = fmt.Sprintf("The file was restored. An extra link remains at %s.", claimed)
	}
	return conflict
}

// Publish the executable artifact last. A failed save must leave the next
// review free to export a different selection to the original YAML path.
func exportPlan(path, configPath string, plan core.Plan) error {
	if configPath == "" {
		return publishPlan(path, plan)
	}
	if _, err := os.Lstat(path); err == nil {
		return outputConflict(path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return withSelection(configPath, plan, func() error { return publishPlan(path, plan) })
}

func withSelection(configPath string, plan core.Plan, publish func() error) error {
	if configPath == "" {
		return publish()
	}
	config := newSelection(plan.Payload.Requested, plan.Payload.Provision)
	info, err := config.create(configPath)
	if err != nil {
		return err
	}
	if err := publish(); err != nil {
		return errors.Join(err, discardSelection(configPath, info))
	}
	return nil
}

func discardSelection(path string, created os.FileInfo) error {
	current, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if created == nil || !os.SameFile(created, current) {
		return outputConflict(path)
	}
	return os.Remove(path)
}

// Publish complete JSON without overwriting a destination that appeared
// while the user was reviewing the plan.
func publishPlan(path string, plan core.Plan) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".rhai-plan-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	encoder := json.NewEncoder(tmp)
	encoder.SetIndent("", "  ")
	if err := errors.Join(encoder.Encode(plan), tmp.Close()); err != nil {
		return err
	}
	return os.Link(tmp.Name(), path)
}
