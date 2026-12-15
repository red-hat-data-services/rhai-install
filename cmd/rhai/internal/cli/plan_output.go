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

// Only a verified mock plan may be replaced. Leave unrelated files, links
// and directories untouched even when the caller retries a blocked preview.
func invalidatePlan(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var old mock.Plan
	if !info.Mode().IsRegular() || decodeJSON(path, &old) != nil || mock.Verify(old, old.Digest) != nil {
		return mock.Block("OUTPUT_CONFLICT", fmt.Sprintf("Cannot replace %s with a plan.", path), "Choose a new plan file. Discard any previous output.")
	}
	return os.Remove(path)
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
