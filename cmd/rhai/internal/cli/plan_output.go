package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

// A bare --output is a plan file only for direct operations. A GitOps
// directory belongs to rendering, never to preview cleanup.
func (f flow) prepareDirectOutput(c mock.Cluster) error {
	if f.dryRun || f.output == "" || f.request.Operation == "" || f.action == "apply" {
		return nil
	}
	if f.request.Deployer != "" && f.request.Deployer != "direct" {
		return nil
	}
	if c.Installation != nil && !c.NeedsHandoff() && c.Installation.Manager != "direct" {
		return nil
	}
	return invalidatePlan(f.output)
}

// Reject unrelated output in place, then claim and recheck the plan. Cleanup
// must never remove the public path, which may belong to another preview.
func invalidatePlan(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || !verifiedPlan(path) {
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
	return discardClaimedPlan(path, claimed, info)
}

func outputConflict(path string) *mock.Problem {
	return mock.Block("OUTPUT_CONFLICT", fmt.Sprintf("Cannot replace %s with a plan.", path), "Choose a new plan file.")
}

func verifiedPlan(path string) bool {
	var plan mock.Plan
	return decodeJSON(path, &plan) == nil && mock.Verify(plan, plan.Digest) == nil
}

func discardClaimedPlan(path, claimed string, original os.FileInfo) error {
	info, err := os.Lstat(claimed)
	if err == nil && os.SameFile(original, info) && verifiedPlan(claimed) {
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

// Publish complete JSON without overwriting a destination that appeared
// while the user was reviewing the plan.
func publishPlan(path string, plan mock.Plan) error {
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
