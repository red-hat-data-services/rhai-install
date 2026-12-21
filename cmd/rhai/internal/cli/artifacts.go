package cli

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

func (a *app) images() *cobra.Command {
	var release, source, config, registry, output string
	cmd := &cobra.Command{
		Example: "  rhai --demo images --release 3.7.1 --config cmd/rhai/testdata/serving-only.yaml --registry mirror.demo.invalid --output images.json",
		Use:     "images", Short: "Write an offline inventory of fixture image references", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if release == "" || config == "" || registry == "" || output == "" {
				return fmt.Errorf("images requires --release, --config, --registry, and --output")
			}
			selection, err := readSelection(config)
			if err != nil {
				return a.fail(cmd, err)
			}
			if source != "" {
				if err := readOLMSource(source); err != nil {
					return a.fail(cmd, err)
				}
			}
			images, err := a.store.Images(release, registry, selection.Bundles, source != "")
			if err != nil {
				return a.fail(cmd, err)
			}
			data := inventoryData(release, registry, images)
			if err := writeJSON(output, data); err != nil {
				return a.fail(cmd, err)
			}
			data["output"] = output
			return a.output(cmd, "Inventory     "+output+"\nRegistry      "+registry, data)
		},
	}
	cmd.Flags().StringVar(&release, "release", "", "fixture catalog release")
	cmd.Flags().StringVar(&source, "from-olm", "", "fixture source inventory YAML")
	cmd.Flags().StringVar(&config, "config", "", "feature selection YAML")
	cmd.Flags().StringVar(&registry, "registry", "", "mirror prefix for synthetic references")
	cmd.Flags().StringVar(&output, "output", "", "new JSON inventory file")
	return cmd
}

func readOLMSource(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	var source struct {
		Release string `yaml:"release"`
	}
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&source); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one OLM source document")
	}
	if source.Release != mock.GA {
		return core.Block("TRANSITION_PATH_UNAVAILABLE", "This source inventory does not match the 3.7.0 OLM fixture.", "Use a source YAML with release: \"3.7.0\".")
	}
	return nil
}

func inventoryData(release, registry string, images []core.Image) map[string]any {
	return map[string]any{"schemaVersion": 1, "mock": true, "release": release, "registry": registry, "images": images}
}

// Keep archived fields on a single line in both text views. JSON keeps raw values.
func displayField(value string) string {
	quoted := strconv.Quote(value)
	return quoted[1 : len(quoted)-1]
}

func evidenceText(e core.Evidence) string {
	lines := []string{"Context       " + displayField(e.Context)}
	if e.Release != "" {
		lines = append(lines, "Release       "+displayField(e.Release))
	}
	if e.RunID != "" {
		lines = append(lines, "Run           "+displayField(e.RunID), "Checkpoint    "+displayField(e.Checkpoint), "Plan digest   "+displayField(e.PlanDigest))
	}
	if e.Reason != "" {
		lines = append(lines, "Fault         "+displayField(e.Reason))
	}
	if e.Dependency != "" {
		lines = append(lines, "Dependency    "+displayField(e.Dependency))
	}
	if e.NextAction != "" {
		lines = append(lines, "Next          "+displayField(e.NextAction))
	}
	if e.Variant != "" {
		lines = append(lines, "Variant       "+displayField(e.Variant))
	}
	for _, w := range e.Workloads {
		lines = append(lines, "Retained      "+displayField(w.Component+" "+w.Release+" "+w.Digest))
	}
	for _, id := range slices.Sorted(maps.Keys(e.BundleComponents)) {
		lines = append(lines, "Planned       "+displayField(id+" · "+strings.Join(e.BundleComponents[id], ", ")))
	}
	return strings.Join(lines, "\n")
}

func (a *app) support() *cobra.Command {
	group := &cobra.Command{Use: "support", Short: "Preview, collect, and inspect local fixture evidence"}
	var run, output string
	var dry bool
	collect := &cobra.Command{
		Example: "  rhai --demo support collect --context demo-helm --output support.tar.gz",
		Use:     "collect", Short: "Collect redacted mock run evidence", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !dry && output == "" {
				return fmt.Errorf("collect requires --dry-run or --output FILE")
			}
			c, err := a.store.Get(a.contextOrDefault())
			if err != nil {
				return a.fail(cmd, err)
			}
			if err := checkSelectors(c, "", run, ""); err != nil {
				return a.fail(cmd, err)
			}
			evidence := a.store.SupportEvidence(c)
			if output != "" {
				if dry {
					err = writeJSON(output, evidence)
				} else {
					err = writeSupport(output, evidence)
				}
				if err != nil {
					return a.fail(cmd, err)
				}
			}
			return a.output(cmd, evidenceText(evidence)+"\nContents      fixture release and checkpoint metadata", map[string]any{
				"evidence": evidence, "output": output,
			})
		},
	}
	collect.Flags().StringVar(&run, "run", "", "fixture run ID")
	collect.Flags().StringVar(&output, "output", "", "new archive or dry-run JSON file")
	collect.Flags().BoolVar(&dry, "dry-run", false, "preview evidence without collecting an archive")
	analyze := &cobra.Command{
		Example: "  rhai --demo support analyze support.tar.gz",
		Use:     "analyze FILE", Short: "Validate and inspect a local mock support archive", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			evidence, err := readSupport(args[0])
			if err != nil {
				return a.fail(cmd, err)
			}
			return a.output(cmd, evidenceText(evidence), map[string]any{"evidence": evidence})
		},
	}
	group.AddCommand(collect, analyze)
	return group
}

func writeSupport(path string, evidence core.Evidence) error {
	data, err := json.Marshal(evidence)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	zip := gzip.NewWriter(file)
	archive := tar.NewWriter(zip)
	err = archive.WriteHeader(&tar.Header{Name: "evidence.json", Mode: 0600, Size: int64(len(data))})
	if err == nil {
		_, err = archive.Write(data)
	}
	if err := errors.Join(err, archive.Close(), zip.Close(), file.Close()); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

const (
	maxEvidenceSize = 64 << 10
	maxArchiveSize  = 128 << 10
)

func readSupport(path string) (core.Evidence, error) {
	var evidence core.Evidence
	file, err := os.OpenFile(path, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return evidence, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return evidence, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxArchiveSize {
		return evidence, fmt.Errorf("expected a regular mock support archive up to 128 KiB")
	}

	// Read through the gzip trailer before accepting any JSON. Bound both the
	// compressed input and the expanded tar, including headers and padding.
	input := bufio.NewReader(io.LimitReader(file, maxArchiveSize+1))
	zip, err := gzip.NewReader(input)
	if err != nil {
		return evidence, err
	}
	defer func() { _ = zip.Close() }()
	zip.Multistream(false)
	data, err := io.ReadAll(io.LimitReader(zip, maxArchiveSize+1))
	if err != nil {
		return evidence, err
	}
	if len(data) > maxArchiveSize {
		return evidence, fmt.Errorf("expanded mock archive exceeds 128 KiB")
	}
	if _, err := input.Peek(1); err != io.EOF {
		return evidence, fmt.Errorf("unexpected data after the mock gzip stream")
	}
	payload := bytes.NewReader(data)
	archive := tar.NewReader(payload)
	header, err := archive.Next()
	if err != nil {
		return evidence, err
	}
	if header.Name != "evidence.json" || header.Typeflag != tar.TypeReg || header.Size > maxEvidenceSize {
		return evidence, fmt.Errorf("expected the mock evidence.json archive entry")
	}
	decoder := json.NewDecoder(archive)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&evidence); err != nil {
		return evidence, err
	}
	if decoder.Decode(new(any)) != io.EOF || !evidence.Mock || evidence.SchemaVersion != 1 {
		return evidence, fmt.Errorf("unsupported mock evidence format")
	}
	// The mock writer emits one entry followed by two zero blocks.
	tail := data[len(data)-payload.Len():]
	if _, err := archive.Next(); err != io.EOF || len(tail) < 1024 || len(data)%512 != 0 || len(bytes.Trim(tail, "\x00")) != 0 {
		return evidence, fmt.Errorf("expected only evidence.json and a complete tar trailer")
	}
	return evidence, nil
}
