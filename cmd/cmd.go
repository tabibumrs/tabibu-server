// Package cmd is the wiring layer. It owns the Cobra root command and
// composes subcommands from the cli/ sub-packages alongside the server start
// logic from cmd/server.go. Nothing in cli/ imports cmd/ — the dependency
// runs one way: cmd → cli/*.
package cmd

import (
	"context"

	"github.com/spf13/cobra"

	cliadmin "github.com/Nexus-Labs-254/Tabibu-Server/cli/admin"
	cliapikey "github.com/Nexus-Labs-254/Tabibu-Server/cli/apikey"
	cliconfig "github.com/Nexus-Labs-254/Tabibu-Server/cli/config"
	clidb "github.com/Nexus-Labs-254/Tabibu-Server/cli/db"
	cliextension "github.com/Nexus-Labs-254/Tabibu-Server/cli/extension"
	climodules "github.com/Nexus-Labs-254/Tabibu-Server/cli/modules"
	clipatients "github.com/Nexus-Labs-254/Tabibu-Server/cli/patients"
	clipersons "github.com/Nexus-Labs-254/Tabibu-Server/cli/persons"
	cliserver "github.com/Nexus-Labs-254/Tabibu-Server/cli/server"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
)

var (
	cfgFile string
	devMode bool
	cfg     *config.Config
)

// Execute is the entry point called by main.go.
func Execute(ctx context.Context) error {
	root := &cobra.Command{
		Use:   "tabibu",
		Short: "Tabibu HIS — server and management CLI",
		Long: `Tabibu is a hospital information system backend.

Run 'tabibu server start' to start the HTTP server.
Run 'tabibu help' to see all available management commands.`,
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path (default: ./tabibu.toml)")
	root.PersistentFlags().String("server", "", "named remote server or URL (see ~/.tabibu-cli.toml)")
	root.PersistentFlags().String("api-key", "", "API key for remote management operations")
	root.PersistentFlags().BoolVar(&devMode, "dev", false, "load .env from the current directory (dev mode)")

	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		cfg = config.Load(cfgFile, devMode)
		return nil
	}

	cfgPtr := func() *config.Config { return cfg }
	ready := make(chan struct{})

	root.AddCommand(
		cliserver.Cmd(Run, cfgPtr, ready),
		cliconfig.Cmd(&cfgFile),
		cliapikey.Cmd(&cfgFile, cfgPtr),
		cliadmin.Cmd(),
		clidb.Cmd(cfgPtr),
		climodules.Cmd(),
		clipersons.Cmd(),
		clipatients.Cmd(),
		cliextension.Cmd(cfgPtr),
	)

	return root.ExecuteContext(ctx)
}
