package mock

import (
	"slices"
	"time"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// Illustrative qualification for one fixture pair. The fixture clock keeps
// saved plans reproducible and lets tests cross the support boundary.
const supportEnd = "2027-06-01"

func qualifiedPair() core.Qualification {
	q := core.Qualification{Source: GA, Parent: GA, Variant: "mock-amd64-cpu-" + GA,
		Promotion: "mock-serving-" + GA, SupportEnd: supportEnd}
	for _, component := range []string{"foundation", "kserve"} {
		q.Workloads = append(q.Workloads, core.Workload{Component: component, Release: GA, Digest: digest([]string{component, GA})})
	}
	return q
}

func (c Cluster) returnSupported() bool {
	_, err := time.Parse(time.DateOnly, c.FixtureDate)
	return err == nil && c.FixtureDate < supportEnd
}

func (c Cluster) conversionBlocker() *core.Problem {
	inst := c.Installation
	if inst == nil || inst.Manager != "OLM" {
		return core.Block("OLM_SOURCE_REQUIRED", "Conversion requires an OLM installation.", "Check installation management in status.")
	}
	if inst.Release == MigrationSource {
		return core.Block("OLM_UPGRADE_REQUIRED", "Upgrade through OLM first.", "Use the existing OLM upgrade path. Rehearse the next step with demo-olm.")
	}
	q := qualifiedPair()
	if inst.Release != q.Source || !slices.Equal(inst.Bundles, []string{"model-serving"}) || !slices.Equal(c.Workloads, q.Workloads) {
		return core.Block("CONVERSION_UNQUALIFIED", "No qualified pair retains the installed workloads.", "Check the exact source, selection and executable digests.")
	}
	if !c.returnSupported() {
		return core.Block("CONVERSION_UNQUALIFIED", "OLM return support is unavailable.", "Choose a pair with active return support.")
	}
	return nil
}

// Older fixtures kept only the pinned OLM installation. The latest journal
// can supply the missing ID only if it is the matching committed conversion.
func (c *Cluster) restoreConversionID() {
	w, run := c.Return, c.Run
	if w == nil || w.RunID != "" || run == nil || !run.Completed("commit") || run.Source == nil {
		return
	}
	p := run.Plan.Payload
	if p.Operation == "convert" && p.SourceManager == "OLM" && p.Deployer == "direct" &&
		p.ClusterID == c.ID && p.Context == c.Context && p.Installation == w.Source.ID &&
		p.SourceRelease == w.Source.Release && slices.Equal(p.Requested, w.Source.Bundles) &&
		digest(run.Source) == digest(w.Source) && Verify(run.Plan, run.Plan.Digest) == nil {
		w.RunID = run.ID
	}
}

func (c Cluster) returnEligibility() (bool, string) {
	ok, reason := c.returnConditions()
	if !ok {
		return false, reason
	}
	if c.Run != nil && c.Run.Plan.Payload.Operation == "return" && len(core.Actions(c.Run)) > 0 {
		return false, "Restoration in progress · " + c.Run.ID
	}
	if c.Return.RunID == "" {
		return false, "Missing conversion run ID"
	}
	return true, reason
}

// A reverse handoff already in progress can predate the conversion run ID.
// Recheck its pinned source and support limits independently of that ID.
func (c Cluster) returnConditions() (bool, string) {
	if c.Return == nil {
		return false, ""
	}
	if c.Return.Closed {
		return false, "Closed by a Helm change"
	}
	if !c.returnSupported() {
		return false, "Closed at support end " + supportEnd
	}
	inst := c.Installation
	source := c.Return.Source
	if inst == nil || inst.Manager != "direct" || source.ID != inst.ID || source.Release != inst.Release || !slices.Equal(source.Bundles, inst.Bundles) {
		return false, "Blocked by installation drift"
	}
	c.Installation = &source
	if c.conversionBlocker() != nil {
		return false, "Blocked by source or workload drift"
	}
	return true, "Available until " + supportEnd + " or the next Helm change"
}

func ReturnNotice(p core.Payload) string {
	switch {
	case p.Operation == "convert" && p.Conversion != nil:
		return "Roll back to OLM until " + p.Conversion.SupportEnd + " or the next Helm change"
	case p.ClosesReturn:
		return "This change closes rollback to OLM"
	}
	return ""
}

func (c Cluster) checkOperation(r core.Request) error {
	switch r.Operation {
	case "convert":
		if blocker := c.conversionBlocker(); blocker != nil {
			return blocker
		}
	case "return":
		if eligible, reason := c.returnEligibility(); !eligible {
			return core.Block("RETURN_UNAVAILABLE", "Rollback to OLM is unavailable. "+reason, "Inspect conversion eligibility in status.")
		}
		if r.Deployer != "" && r.Deployer != "direct" {
			return core.Block("DEPLOYER_CONFLICT", "Return uses the existing direct deployer.", "Use the existing deployer.")
		}
	case "upgrade":
		if c.Installation == nil {
			return core.Block("TRANSITION_PATH_UNAVAILABLE", "No installation to upgrade.", "Choose an installed fixture or use rhai --demo install.")
		}
		if c.Installation.Manager == "OLM" {
			return core.Block("CONVERSION_REQUIRED", "Change management separately from a product upgrade.", "rhai --demo convert --context "+c.Context+" --release "+GA+" --dry-run")
		}
	case "install":
		if c.Installation != nil {
			return core.Block("DEPLOYER_CONFLICT", "An installation already exists under "+c.Installation.Manager, "Review available actions in status.")
		}
	default:
		return core.Block("UNKNOWN_OPERATION", "Unsupported operation "+r.Operation, "Review available actions in status.")
	}
	return nil
}
