//go:generate go run ./internal/gendocs

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/cli"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"golang.org/x/term"
)

func main() {
	path := os.Getenv("RHAI_MOCK_STATE")
	if path == "" {
		dir, err := os.UserCacheDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Set RHAI_MOCK_STATE to a local state file:", err)
			os.Exit(1)
		}
		path = filepath.Join(dir, "rhai-mock", "state.json")
	}
	interactive := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	cmd := cli.New(mock.Store{Path: path}, interactive)
	if err := cmd.Execute(); err != nil {
		var exit cli.Exit
		if errors.As(err, &exit) {
			os.Exit(int(exit))
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
