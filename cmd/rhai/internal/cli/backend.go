package cli

import "github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"

// Release lookups are shared by completion, selection and plan review.
// These methods read local release inputs without contacting a cluster.
type releaseSource interface {
	Releases() []string
	DefaultRelease(core.State, string) string
	Targets(*core.Installation) []string
	Catalog(release string) ([]core.Bundle, error)
}

type planVerifier interface {
	Verify(plan core.Plan, approval string) error
}

// Backend supplies a single source of discovery, release and lifecycle data
// for a command and any guided session it starts.
type Backend interface {
	releaseSource
	planVerifier
	DefaultContext() string
	Clusters() ([]core.Cluster, error)
	Get(context string) (core.Cluster, error)
	Plan(core.Cluster, core.Request) (core.Plan, error)
	Apply(context string, plan core.Plan, digest, approval string) (core.Result, error)
	Recover(context, runID, action string) (core.Result, error)
	Images(release, registry string, bundles []string, includeRollback bool) ([]core.Image, error)
	SupportEvidence(core.Cluster) core.Evidence
}
