package cli

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
)

func TestSupportEvidenceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "support.tar.gz")
	e := core.Evidence{Mock: true, SchemaVersion: 1, Context: "demo-helm", RunID: "run-1", Checkpoint: "verified", PlanDigest: "sha256:1234", Reason: "line one\nline two"}
	if err := writeSupport(path, e); err != nil {
		t.Fatal(err)
	}
	if got, err := readSupport(path); err != nil || !reflect.DeepEqual(got, e) {
		t.Fatalf("unexpected evidence %+v: %v", got, err)
	}
	text := evidenceText(e)
	if strings.Count(text, "\n") != 4 || !strings.Contains(text, "line one\\nline two") {
		t.Fatal(text)
	}
	result := invoke(t, mock.Store{Path: filepath.Join(dir, "state.json")}, 0, "support", "analyze", path)
	if result["evidence"].(map[string]any)["reason"] != e.Reason {
		t.Fatal("text formatting changed JSON")
	}
}

func TestSupportArchiveBoundaries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "support.tar.gz")
	if err := writeSupport(path, core.Evidence{Mock: true, SchemaVersion: 1, Context: "demo-direct"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	compress := func(b []byte) []byte {
		var out bytes.Buffer
		w := gzip.NewWriter(&out)
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	badChecksum := bytes.Clone(data)
	badChecksum[len(data)-8] ^= 1
	for name, contents := range map[string][]byte{
		"checksum":        badChecksum,
		"truncated":       data[:len(data)-1],
		"missing tar end": compress(raw[:len(raw)-1024]),
		"extra entry":     compress(append(bytes.Clone(raw[:len(raw)-1024]), raw...)),
		"extra stream":    append(bytes.Clone(data), data...),
		"excess padding":  compress(append(bytes.Clone(raw), make([]byte, maxArchiveSize)...)),
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, contents, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := readSupport(path); err == nil {
				t.Fatal("accepted malformed archive")
			}
		})
	}
	if _, err := readSupport(dir); err == nil {
		t.Fatal("accepted a directory")
	}
}

func TestConversionSupportIdentity(t *testing.T) {
	dir := t.TempDir()
	store := mock.Store{Path: filepath.Join(dir, "state.json")}
	path := filepath.Join(dir, "evidence.tar.gz")
	invoke(t, store, 0, "support", "collect", "--context", "demo-olm-rollback", "--output", path)
	e, err := readSupport(path)
	if err != nil || e.Release != mock.GA || e.Variant == "" || len(e.Workloads) != 2 {
		t.Fatalf("missing conversion evidence %+v: %v", e, err)
	}
	requireContent(t, evidenceText(e), "Release       "+mock.GA, e.Variant, "foundation "+mock.GA, "kserve "+mock.GA, "model-serving · kserve", e.Workloads[0].Digest)
}
