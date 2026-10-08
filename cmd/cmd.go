// Package cmd is the wiring layer. It owns the Cobra root command and
// composes subcommands from the cli/ sub-packages alongside the server start
// logic from cmd/server.go. Nothing in cli/ imports cmd/ — the dependency
// runs one way: cmd → cli/*.
package cmd

import (
	"context"

	"github.com/spf13/cobra"

	cliadmin "github.com/tabibumrs/tabibu-server/cli/admin"
	cliapikey "github.com/tabibumrs/tabibu-server/cli/apikey"
	cliconcepts "github.com/tabibumrs/tabibu-server/cli/concepts"
	cliconfig "github.com/tabibumrs/tabibu-server/cli/config"
	clidb "github.com/tabibumrs/tabibu-server/cli/db"
	cliextension "github.com/tabibumrs/tabibu-server/cli/extension"
	cliinventory "github.com/tabibumrs/tabibu-server/cli/inventory"
	cliorders "github.com/tabibumrs/tabibu-server/cli/orders"
	clipatients "github.com/tabibumrs/tabibu-server/cli/patients"
	clipersons "github.com/tabibumrs/tabibu-server/cli/persons"
	cliserver "github.com/tabibumrs/tabibu-server/cli/server"
	clivisits "github.com/tabibumrs/tabibu-server/cli/visits"
	"github.com/tabibumrs/tabibu-server/config"
)

var (
	cfgFile string
	devMode bool
	cfg     *config.Config
)

//go:generate go run ./gendocs

// NewRootCommand builds the full tabibu command tree without running it —
// used by Execute below and by cmd/gendocs (which walks the tree to
// generate docs/man/*.1 and docs/cli-reference.md, never invoking RunE/
// PersistentPreRunE, so calling this standalone has no side effects: no
// config file is loaded, no server starts).
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "tabibu",
		Short: "Tabibu HIS — server and management CLI",
		Long: `Tabibu is a hospital information system backend.

Run 'tabibu server start' to start the HTTP server.
Run 'tabibu help' to see all available management commands.
Add --extract KEY to any command to print just one part of its JSON
response instead of the full body (e.g. --extract data, repeatable or
comma-separated for more than one key; supports array indexing, e.g.
--extract data[0].id).
Add --raw alongside a single --extract key to print a scalar result
(string/number/bool) bare so it drops straight into command substitution example: 
tabibu visits encounters list
--patient-id "$(tabibu patients list --extract data[0].id --raw)".
Add --output FILE.json to write the response to a file instead of
printing it (falls back to stdout if the extension isn't .json).`,
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path (default: ./tabibu.toml)")
	root.PersistentFlags().String("server", "", "named remote server or URL (see ~/.tabibu-cli.toml)")
	root.PersistentFlags().String("api-key", "", "API key for remote management operations")
	root.PersistentFlags().BoolVar(&devMode, "dev", false, "load .env from the current directory (dev mode)")
	root.PersistentFlags().StringSlice("extract", nil,
		"print only these dot-path key(s) from the JSON response instead of the full body "+
			"(repeatable, or comma-separated: --extract data,options.meta; supports array "+
			"indexing, e.g. data[0].id)")
	root.PersistentFlags().Bool("raw", false,
		"with a single --extract key that resolves to a scalar (string/number/bool), print it "+
			"bare for use in command substitution. Ignored otherwise"+
			"(multiple --extract keys, no --extract, or a non-scalar result).")
	root.PersistentFlags().String("output", "",
		"write the JSON response to this file instead of stdout — must end in "+
			".json (relative paths resolve against the current directory); "+
			"any other extension falls back to stdout with a warning")

	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		cfg = config.Load(cfgFile, devMode)
		return nil
	}

	cfgPtr := func() *config.Config { return cfg }

	root.AddCommand(
		cliserver.Cmd(Run, cfgPtr),
		cliconfig.Cmd(cfgPtr),
		cliapikey.Cmd(cfgPtr),
		cliadmin.Cmd(),
		clidb.Cmd(cfgPtr),
		clipersons.Cmd(),
		clipatients.Cmd(),
		clivisits.Cmd(),
		cliextension.Cmd(cfgPtr),
		cliconcepts.Cmd(cfgPtr),
		cliinventory.Cmd(),
		cliorders.Cmd(),
	)

	return root
}

// Execute is the entry point called by main.go.
func Execute(ctx context.Context) error {
	return NewRootCommand().ExecuteContext(ctx)
}
