//go:generate go run ./internal/gendocs

package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/cli"
	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/mock"
	"golang.org/x/term"
)

func main() {
	interactive := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	cmd := cli.New(mock.Store{Path: os.Getenv("RHAI_MOCK_STATE")}, interactive)
	if err := cmd.Execute(); err != nil {
		var exit cli.Exit
		if errors.As(err, &exit) {
			os.Exit(int(exit))
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
