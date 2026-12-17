package version

import (
	"runtime/debug"
	"testing"
)

func TestBuildIdentity(t *testing.T) {
	local := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}}}
	module := func(v string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: v}}
	}
	for _, tc := range []struct {
		source, label, revision string
		build                   *debug.BuildInfo
		wantVersion, wantCommit string
	}{
		{"archive", "0.1.0-alpha.1", "abcdef", local, "0.1.0-alpha.1", "abcdef"},
		{"checkout", "", "", local, "dev-0123456789ab", "0123456789abcdef"},
		{"branch", "", "", module("v0.0.0-20261217091201-b6e97fccc083"), "dev-b6e97fccc083", "b6e97fccc083"},
		{"after tag", "", "", module("v0.1.1-0.20261217091201-b6e97fccc083"), "dev-b6e97fccc083", "b6e97fccc083"},
		{"tag", "", "", module("v0.1.0-alpha.1"), "0.1.0-alpha.1", "unknown"},
		{"no metadata", "", "", nil, "dev", "unknown"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			got := resolve(tc.label, tc.revision, tc.build)
			if got.Version != tc.wantVersion || got.Commit != tc.wantCommit {
				t.Fatalf("unexpected identity: %+v", got)
			}
		})
	}
}
