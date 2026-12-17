package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
)

// Only offer a draft when the requested bundle list can be resolved without
// guessing at conflicting or unknown inputs. Never save an approval or a plan.
func reusableSelection(source releaseSource, c core.Cluster, r core.Request) *selection {
	if r.Release == "" {
		r.Release = source.DefaultRelease(c.State, r.Operation)
	}
	catalog, err := source.Catalog(r.Release)
	if err != nil {
		return nil
	}
	var current []string
	if c.Installation != nil {
		current = c.Installation.Bundles
	}
	ids, err := r.RequestedBundles(current, catalog)
	if err != nil {
		return nil
	}
	draft := newSelection(ids, r.Provision)
	return &draft
}

func (m *ui) retryChecks() {
	switch {
	case m.flow.context == "":
		m.set(screenContext)
	case m.flow.request.Operation == "" || m.cluster.ID == "":
		m.loadContext()
	case m.problem.Reason == "CONFIG_INVALID":
		m.chooseBundles()
	default:
		m.prepare()
	}
}

type configEdited struct{ err error }

// Pass the file as a separate argument. The editor runs only on explicit selection.
func configEditor() []string {
	for _, env := range []string{"VISUAL", "EDITOR"} {
		value := strings.TrimSpace(os.Getenv(env))
		if value == "" {
			continue
		}
		if _, err := exec.LookPath(value); err == nil {
			return []string{value}
		}
		if fields := strings.Fields(value); len(fields) > 1 {
			if _, err := exec.LookPath(fields[0]); err == nil {
				return fields
			}
		}
	}
	return nil
}

func (m *ui) editConfig() tea.Cmd {
	args := m.editor
	if len(args) == 0 {
		m.feedback = "Set VISUAL or EDITOR, or edit the file externally."
		return nil
	}
	path, err := filepath.Abs(m.flow.config)
	if err != nil {
		m.feedback = displayField(err.Error())
		return nil
	}
	cmd := exec.Command(args[0], append(args[1:], path)...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return configEdited{err} })
}

// Reopening must go through input resolution and review again. Preserve
// preview-only intent while leaving old output paths and approvals behind.
func (m *ui) reopenCommand(path string) string {
	f, r := m.flow, m.flow.request
	args := []string{"rhai", r.Operation, "--context", f.context}
	add := func(flag, value string) {
		if value != "" {
			args = append(args, flag, value)
		}
	}
	add("--installation", f.installation)
	add("--release", r.Release)
	add("--deployer", r.Deployer)
	add("--registry", r.Registry)
	add("--from-olm", f.olmSource)
	add("--config", path)
	if r.Pause {
		args = append(args, "--pause")
	}
	if m.flow.dryRun {
		args = append(args, "--dry-run")
	}
	return commandLine(args...)
}

func commandLine(args ...string) string {
	for i, arg := range args {
		if arg == "" || strings.Trim(arg, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._/-") != "" {
			args[i] = "'" + strings.ReplaceAll(arg, "'", "'\\''") + "'"
		}
	}
	return strings.Join(args, " ")
}
