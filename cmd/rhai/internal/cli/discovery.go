package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type nextCommand struct {
	Action  string `json:"action"`
	Command string `json:"command"`
}

// Keep copied commands on fixtures even when live discovery becomes the default.
func demoCommand(args ...string) string {
	for i, arg := range args {
		args[i] = shellArgument(arg)
	}
	return "rhai --demo " + strings.Join(args, " ")
}

func shellArgument(arg string) string {
	if arg == "" || strings.Trim(arg, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._/-") != "" {
		return "'" + strings.ReplaceAll(arg, "'", "'\\''") + "'"
	}
	return arg
}

// Action IDs describe intent. Include the actual command path for each
// preview or recovery choice instead of treating IDs as command names.
func (a *app) nextCommands(c core.Cluster, caps core.Capabilities) []nextCommand {
	var steps []nextCommand
	for _, action := range caps.Actions {
		args := []string{action, "--context", c.Context}
		switch action {
		case "configure":
			args = []string{"--context", c.Context}
		case "install":
			args = append(args, "--release", a.store.DefaultRelease(c.State, "install"), "--dry-run")
		case "upgrade":
			args = append(args, "--release", caps.Upgrades[0], "--dry-run")
			if c.Installation.Manager == "standalone Helm" {
				args = append(args, "--enable", "agent-ops")
			}
		case "convert":
			args = append(args, "--release", caps.Conversions[0], "--dry-run")
		case "rollback", "resume", "commit":
			if pendingRun(c) {
				args = append(args, "--run", c.Run.ID)
			} else {
				args = append(args, "--run", c.Return.RunID, "--dry-run")
			}
		case "doctor":
			if c.Diagnostic == nil {
				continue
			}
		default:
			continue
		}
		steps = append(steps, nextCommand{action, demoCommand(args...)})
	}
	return steps
}

func (a *app) configureCommands(root *cobra.Command) {
	root.AddGroup(
		&cobra.Group{ID: "start", Title: "Getting started"},
		&cobra.Group{ID: "plans", Title: "Review and automation"},
		&cobra.Group{ID: "recovery", Title: "Recovery"},
		&cobra.Group{ID: "tools", Title: "Diagnostics and tools"},
	)
	root.SetHelpCommandGroupID("tools")
	for _, cmd := range root.Commands() {
		switch cmd.Name() {
		case "status", "install", "upgrade", "convert":
			cmd.GroupID = "start"
		case "apply", "bundles":
			cmd.GroupID = "plans"
		case "resume", "rollback", "commit":
			cmd.GroupID = "recovery"
		default:
			cmd.GroupID = "tools"
		}
	}
	for _, cmd := range append(root.Commands(), root) {
		if cmd.HasParent() && cmd.Name() != "version" && cmd.Name() != "bundles" && cmd.Name() != "install" && cmd.Name() != "status" && cmd.Name() != "completion" && cmd.Name() != "help" {
			cmd.Short += " (--demo)"
		}
		if cmd.Name() == "support" {
			for _, child := range cmd.Commands() {
				child.Short += " (--demo)"
				a.commandFlags(child)
			}
		} else {
			a.commandFlags(cmd)
		}
	}
}

func (a *app) commandFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	switch cmd.Name() {
	case "completion":
		return
	case "bundles", "version", "images", "analyze":
	case "collect":
		flags.StringVar(&a.context, "context", "", "kubeconfig context or demo fixture name")
	default:
		flags.StringVar(&a.context, "context", "", "kubeconfig context or demo fixture name")
		verboseHelp := "show plan and status details, including the installation ID"
		if !cmd.HasParent() || cmd.Name() == "status" {
			verboseHelp = "show target identity, checks and status evidence"
		}
		flags.BoolVarP(&a.verbose, "verbose", "v", false, verboseHelp)
	}
	if cmd.HasParent() {
		flags.StringVar(&a.format, "format", "text", "result format (text or json)")
	}
	if flags.Lookup("dry-run") != nil || cmd.Name() == "apply" {
		cmd.SetHelpFunc(groupedHelp)
	}
	for _, key := range []string{"context", "release", "enable", "disable", "installation", "product", "run", "format", "deployer"} {
		if flags.Lookup(key) == nil {
			continue
		}
		err := cmd.RegisterFlagCompletionFunc(key, func(cmd *cobra.Command, _ []string, prefix string) ([]string, cobra.ShellCompDirective) {
			values := a.suggestions(cmd, key)
			return slices.DeleteFunc(values, func(s string) bool { return !strings.HasPrefix(s, prefix) }), cobra.ShellCompDirectiveNoFileComp
		})
		if err != nil {
			panic(err)
		}
	}
}

func (a *app) suggestions(cmd *cobra.Command, key string) []string {
	if cmd.Name() == "install" {
		if key == "product" {
			if a.demo {
				return []string{mock.Product, core.InferenceProduct}
			}
			return []string{core.InferenceProduct}
		}
		if product, _ := cmd.Flags().GetString("product"); key == "enable" && (!a.demo || product == core.InferenceProduct) {
			return []string{core.InferenceBundleID}
		}
		if product, _ := cmd.Flags().GetString("product"); a.demo && product == core.InferenceProduct {
			switch key {
			case "context":
				return []string{"demo-kind", "demo-ocp"}
			case "deployer":
				return []string{"direct"}
			case "format":
				return []string{"text", "json"}
			}
			return nil
		}
	}
	if !a.demo {
		if cmd.Name() == "bundles" && key == "product" {
			return []string{core.InferenceProduct}
		}
		if key == "format" {
			return []string{"text", "json"}
		}
		if key == "context" && (cmd.Name() == "status" || cmd.Name() == "install" || !cmd.HasParent()) {
			targets, _ := a.reader.Contexts()
			var names []string
			for _, t := range targets {
				if displayField(t.Name) == t.Name {
					names = append(names, t.Name)
				}
			}
			return names
		}
		return nil
	}
	switch key {
	case "format":
		return []string{"text", "json"}
	case "deployer":
		return []string{"direct", "argocd"}
	case "product":
		if cmd.Name() == "status" || cmd.Name() == "bundles" {
			return []string{mock.Product, core.InferenceProduct}
		}
		return []string{mock.Product}
	case "context":
		cs, _ := a.store.Clusters()
		var names []string
		if cmd.Name() == "status" || cmd.Name() == "resume" {
			names = append(names, "demo-kind", "demo-ocp")
			if product, _ := cmd.Flags().GetString("product"); product == core.InferenceProduct {
				return names
			}
		}
		for _, c := range cs {
			names = append(names, c.Context)
		}
		return names
	case "enable", "disable":
		release, _ := cmd.Flags().GetString("release")
		if release == "" {
			release = a.store.DefaultRelease(core.State{}, "install")
			if cmd.Name() == "upgrade" && a.context != "" {
				if c, err := a.store.Get(a.context); err == nil {
					release = a.store.DefaultRelease(c.State, "upgrade")
				}
			}
		}
		catalog, _ := a.store.Catalog(release)
		var ids []string
		for _, b := range catalog {
			ids = append(ids, b.ID)
		}
		return ids
	}
	if key == "release" && (a.context == "" || cmd.Name() == "install") {
		if product, _ := cmd.Flags().GetString("product"); cmd.Name() == "bundles" && product == core.InferenceProduct {
			version, _, err := core.InferenceCatalog()
			if err != nil {
				return nil
			}
			return []string{version}
		}
		return a.store.Releases()
	}
	c, err := a.store.Get(a.contextOrDefault())
	if err != nil {
		return nil
	}
	switch key {
	case "run":
		switch cmd.Name() {
		case "resume", "commit", "rollback":
			if !slices.Contains(c.Capabilities.Actions, cmd.Name()) {
				return nil
			}
			if cmd.Name() == "rollback" && !pendingRun(c) {
				return []string{c.Return.RunID}
			}
		}
		if c.Run != nil {
			return []string{c.Run.ID}
		}
	case "installation":
		if c.Installation != nil {
			return []string{c.Installation.ID}
		}
	case "release":
		caps := c.Capabilities
		if cmd.Name() == "convert" {
			return caps.Conversions
		}
		if cmd.Name() == "upgrade" && !slices.Contains(caps.Actions, "upgrade") && !slices.Contains(caps.Actions, "configure") {
			return nil
		}
		return a.store.Targets(c.Installation)
	}
	return nil
}

func groupedHelp(cmd *cobra.Command, _ []string) {
	out := cmd.OutOrStdout()
	_, _ = fmt.Fprintf(out, "%s\n\nUsage\n  %s\n", cmd.Short, cmd.UseLine())
	if cmd.Long != "" && cmd.Long != cmd.Short {
		_, _ = fmt.Fprintln(out, "\n"+cmd.Long)
	}
	if cmd.Example != "" {
		_, _ = fmt.Fprintf(out, "\nExamples\n%s\n", cmd.Example)
	}
	var groups [4]pflag.FlagSet
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		group := 0
		switch f.Name {
		case "format", "yes", "approved-digest", "render-to":
			group = 1
		case "deployer", "installation", "product", "pause", "save-config", "verbose":
			group = 2
		case "registry", "from-olm":
			group = 3
		}
		groups[group].AddFlag(f)
	})
	for i, title := range []string{"Common options", "Automation", "Advanced options", "Disconnected environments"} {
		if groups[i].HasAvailableFlags() {
			_, _ = fmt.Fprintf(out, "\n%s\n%s", title, groups[i].FlagUsagesWrapped(86))
		}
	}
}
