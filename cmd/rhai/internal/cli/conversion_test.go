package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestConversionReturn(t *testing.T) {
	const context = "demo-olm"
	m := taskUI(t, context, "manage")
	m.width, m.height = 80, 24
	m.activate("convert")
	if m.screen != screenReview {
		t.Fatal(m.View().Content)
	}
	requireContent(t, m.View().Content, "Roll back to OLM until", "next Helm change", "Retain", "kserve")
	m.back()
	if m.screen != screenCluster {
		t.Fatal("conversion must not edit the selection")
	}
	m.activate("convert")
	plan := m.plan
	converted := invoke(t, m.store, 0, "convert", "--context", context, "--release", mock.GA, "--yes")
	if converted["planDigest"] != plan.Digest {
		t.Fatal(converted)
	}
	noop := invoke(t, m.store, 0, "upgrade", "--context", context, "--release", mock.GA, "--yes")
	if noop["result"] != "no-op" {
		t.Fatal(noop)
	}
	invoke(t, m.store, 0, "status", "--context", context)
	m.startTask(context, "manage")
	expectActions(t, m, "configure", "rollback", "upgrade")
	m.activate("rollback")
	requireContent(t, m.View().Content, "Helm (rhai) → OLM", "Restore OLM on demo-olm", converted["runId"].(string), m.plan.Payload.Installation)
	path := filepath.Join(t.TempDir(), "return.json")
	review := invoke(t, m.store, 0, "rollback", "--context", context, "--run", converted["runId"].(string), "--output", path)
	if review["planDigest"] != m.plan.Digest || review["targetManager"] != "OLM" {
		t.Fatal(review)
	}
	returned := invoke(t, m.store, 0, "apply", path, "--context", context, "--approved-digest", m.plan.Digest)
	c, err := m.store.Get(context)
	if err != nil || returned["runId"] == converted["runId"] || c.Installation.Manager != "OLM" || c.Installation.Release != mock.GA || !slices.Equal(c.Workloads, plan.Payload.Conversion.Workloads) || c.Return != nil {
		t.Fatalf("return failed: %+v %v", c, err)
	}
}

func TestHelmChangeClosesReturn(t *testing.T) {
	for _, change := range [][]string{{"--release", mock.LatestPatch}, {"--enable", "ai-pipelines"}} {
		store := mock.Store{Path: filepath.Join(t.TempDir(), "state.json")}
		invoke(t, store, 0, "convert", "--context", "demo-olm", "--release", mock.GA, "--yes")
		args := append([]string{"upgrade", "--context", "demo-olm", "--pause"}, change...)
		preview := invoke(t, store, 0, append(args, "--dry-run")...)
		if preview["closesReturn"] != true || !strings.Contains(preview["returnNotice"].(string), "closes rollback") {
			t.Fatal(preview)
		}
		invoke(t, store, 0, "rollback", "--context", "demo-olm", "--run", "mig-demo-01", "--dry-run")
		started := invoke(t, store, 0, append(args, "--yes")...)
		if started["closesReturn"] != true || started["returnNotice"] != preview["returnNotice"] {
			t.Fatal("lost rollback warning", started)
		}
		invoke(t, store, 0, "rollback", "--context", "demo-olm", "--run", started["runId"].(string))
		blocked := invoke(t, store, 1, "rollback", "--context", "demo-olm", "--run", "mig-demo-01", "--dry-run")
		if blocked["reason"] != "RETURN_UNAVAILABLE" {
			t.Fatal(blocked)
		}
	}
}
