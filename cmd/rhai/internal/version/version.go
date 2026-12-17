// Package version identifies the CLI build independently of the product catalog.
package version

import (
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
)

// GoReleaser sets both values. Source installs use Go's embedded build info.
var name, commit string

type Info struct {
	Version  string
	Commit   string
	Platform string
}

func Current() Info {
	build, _ := debug.ReadBuildInfo()
	return resolve(name, commit, build)
}

// go install module@branch records a pseudo-version with a timestamp and
// abbreviated revision instead of local VCS settings.
var pseudoVersion = regexp.MustCompile(`[.-][0-9]{14}-([0-9a-f]{12})$`)

func resolve(label, revision string, build *debug.BuildInfo) Info {
	if build != nil && revision == "" {
		for _, setting := range build.Settings {
			if setting.Key == "vcs.revision" {
				revision = setting.Value
			}
		}
	}
	if build != nil && label == "" {
		v := build.Main.Version
		if match := pseudoVersion.FindStringSubmatch(v); match != nil {
			if revision == "" {
				revision = match[1]
			}
		} else if v != "(devel)" {
			label = strings.TrimPrefix(v, "v")
		}
	}
	if label == "" {
		label = "dev"
		if revision != "" {
			label += "-" + revision[:min(12, len(revision))]
		}
	}
	if revision == "" {
		revision = "unknown"
	}
	return Info{label, revision, runtime.GOOS + "/" + runtime.GOARCH}
}
