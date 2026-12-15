package cli

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

func (a *app) images() *cobra.Command {
	var release, source, config, registry, output string
	cmd := &cobra.Command{
		Use: "images", Short: "Write an offline inventory of fixture image references", Args: cobra.NoArgs,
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
			images, err := mock.Images(release, registry, selection.Bundles, source != "")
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
	defer file.Close()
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
	if source.Release != mock.MigrationSource {
		return mock.Block("TRANSITION_PATH_UNAVAILABLE", "This source inventory does not match the 3.6.0 OLM fixture.", "Use a source YAML with release: \"3.6.0\".")
	}
	return nil
}

func inventoryData(release, registry string, images []mock.Image) map[string]any {
	return map[string]any{"schemaVersion": 1, "mock": true, "release": release, "registry": registry, "images": images}
}

func evidenceText(e mock.Evidence) string {
	lines := []string{"Context       " + e.Context}
	if e.RunID != "" {
		lines = append(lines, "Run           "+e.RunID, "Checkpoint    "+e.Checkpoint, "Plan digest   "+e.PlanDigest)
	}
	if e.Reason != "" {
		lines = append(lines, "Fault         "+e.Reason)
	}
	return strings.Join(lines, "\n")
}

func (a *app) support() *cobra.Command {
	group := &cobra.Command{Use: "support-bundle", Short: "Preview, collect, and inspect local fixture evidence"}
	var run, output string
	var dry bool
	collect := &cobra.Command{
		Use: "collect", Short: "Collect redacted mock run evidence", Args: cobra.NoArgs,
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
			evidence := mock.SupportEvidence(c)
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
		Use: "analyze FILE", Short: "Inspect a local mock support archive", Args: cobra.ExactArgs(1),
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

func writeSupport(path string, evidence mock.Evidence) error {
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
		os.Remove(path)
		return err
	}
	return nil
}

func readSupport(path string) (mock.Evidence, error) {
	var evidence mock.Evidence
	file, err := os.Open(path)
	if err != nil {
		return evidence, err
	}
	defer file.Close()
	zip, err := gzip.NewReader(file)
	if err != nil {
		return evidence, err
	}
	defer zip.Close()
	archive := tar.NewReader(zip)
	header, err := archive.Next()
	if err != nil {
		return evidence, err
	}
	if header.Name != "evidence.json" || header.Typeflag != tar.TypeReg || header.Size > 65536 {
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
	return evidence, nil
}
