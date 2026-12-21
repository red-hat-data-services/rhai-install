package rehearsal

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gofrs/flock"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// The journal holds only offline observations. It cannot be submitted to apply.
type Run struct {
	ID         string  `json:"runId"`
	Context    string  `json:"context"`
	Digest     string  `json:"simulationDigest"`
	Phase      string  `json:"phase"`
	Releases   []stage `json:"releases"`
	Prediction string  `json:"prediction,omitempty"`
}

type Plan struct {
	Digest string
	Stages []stage
	values map[string]any
}

func Resolve(ctx context.Context, r core.Inspection) (Plan, error) {
	stages, values, err := prepare(ctx, r)
	if err != nil {
		return Plan{}, err
	}
	data, err := json.Marshal([]any{"offline-helm-v1", r.Context, core.PreviewInference(r).ReviewDigest, stages, modelRequest})
	if err != nil {
		return Plan{}, err
	}
	return Plan{fmt.Sprintf("sha256:%x", sha256.Sum256(data)), stages, values}, nil
}

func Load(path string) (Run, error) {
	var r Run
	raw, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}
	err = json.Unmarshal(raw, &r)
	if err == nil && (r.ID == "" || r.Digest == "" || r.Context == "") {
		err = errors.New("invalid simulation journal")
	}
	return r, err
}

func (r Run) save(path string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".rhai-rehearsal-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err := errors.Join(json.NewEncoder(f).Encode(r), f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Execute rebuilds the immutable fixture under a per-target lock. A retry
// reconstructs Helm's memory store and checks the completed release prefix.
func Execute(ctx context.Context, path string, inspect func() core.Inspection, approval, resume string) (Run, error) {
	return execute(ctx, path, inspect, approval, resume, fixtureObservation)
}

func execute(ctx context.Context, path string, inspect func() core.Inspection, approval, resume string, observe func(string) observation) (Run, error) {
	var run Run
	if approval == "" && resume == "" {
		return run, errors.New("missing simulation approval")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return run, err
	}
	lock := flock.New(path + ".lock")
	ok, err := lock.TryLock()
	if err != nil {
		return run, err
	}
	if !ok {
		return run, errors.New("another rehearsal is running")
	}
	defer func() { _ = lock.Unlock() }()
	r := inspect()
	plan, err := Resolve(ctx, r)
	if err != nil {
		return run, err
	}
	run, err = Load(path)
	switch {
	case errors.Is(err, os.ErrNotExist) && resume == "":
		if plan.Digest != approval {
			return Run{}, errors.New("simulation approval no longer matches the target or manifests")
		}
		run = Run{Context: r.Context, Digest: approval, ID: "inference-" + approval[7:19], Phase: "approved"}
		if err := run.save(path); err != nil {
			return Run{}, err
		}
	case err != nil:
		return Run{}, err
	case resume == "":
		return run, errors.New("a rehearsal exists for this fixture")
	case run.ID != resume || run.Context != r.Context || run.Digest != plan.Digest || len(run.Releases) > len(plan.Stages) || !slices.Equal(run.Releases, plan.Stages[:len(run.Releases)]):
		return Run{}, errors.New("run identity or reviewed inputs changed")
	case run.Phase == "verified":
		return run, errors.New("rehearsal already complete")
	}
	check := func(phase string) error {
		run.Phase = phase
		return run.save(path)
	}
	if run.Phase == "committed" {
		if len(run.Releases) != len(plan.Stages) || run.Prediction != "matched" {
			return run, errors.New("incomplete commit evidence")
		}
		if err := validatePrediction(observe("after-exit"), plan.values); err != nil {
			return run, err
		}
		run.Prediction = "matched before commit and after exit"
		return run, check("verified")
	}
	cfg := memoryHelm()
	for i, s := range plan.Stages {
		if err := ctx.Err(); err != nil {
			return run, err
		}
		if i >= len(run.Releases) {
			if err := check("installing " + s.Name); err != nil {
				return run, err
			}
		}
		actual, err := runHelm(ctx, cfg, s, plan.values, false)
		if err != nil {
			return run, err
		}
		if actual != s.Digest {
			return run, fmt.Errorf("manifest drift for %s", s.Name)
		}
		if i >= len(run.Releases) {
			run.Releases = append(run.Releases, s)
			if err := check("installed " + s.Name); err != nil {
				return run, err
			}
		}
	}
	if err := check("checking prediction"); err != nil {
		return run, err
	}
	if err := validatePrediction(observe("before-commit"), plan.values); err != nil {
		return run, err
	}
	run.Prediction = "matched"
	return run, check("committed")
}

// This synthetic response tests the comparison rules only. The real reference
// completion and model content digest must come from qualification.
const modelRequest = `{"prompt":"Hello, my name is","max_tokens":10,"temperature":0,"seed":0}`

type observation struct {
	Ready           bool
	Image, Response string
}

func fixtureObservation(_ string) observation {
	return observation{true, "registry.redhat.io/rhaii/vllm-cpu-rhel9@sha256:599229f81c2b56aa23c6cff4f5e1e0fbf865f5343fa608ab6ba4ea672041e979", `{"choices":[{"text":" synthetic CPU result "}]}`}
}
func validatePrediction(o observation, values map[string]any) error {
	var answer struct{ Choices []struct{ Text string } }
	if !o.Ready {
		return errors.New("predictor not ready")
	}
	if o.Image == "" || o.Image != values["images"].(map[string]any)["vllm-cpu"] {
		return errors.New("running predictor image mismatch")
	}
	if json.Unmarshal([]byte(o.Response), &answer) != nil || len(answer.Choices) != 1 || strings.TrimSpace(answer.Choices[0].Text) != "synthetic CPU result" {
		return errors.New("prediction mismatch")
	}
	return nil
}
