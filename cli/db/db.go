// Package db contains database management commands for the Tabibu CLI.
// It uses golang-migrate with migrations embedded into the binary, so the CLI
// binary is self-contained and works without the source tree being present.
package db

import (
	"embed"

	serverconfig "github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/spf13/cobra"
)

//go:embed migrations
var migrationsFS embed.FS

// Cmd returns the `tabibu db` subtree.
func Cmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "db",
		Short: "Database management — schema and migrations",
	}
	cmd.AddCommand(schemaCmd(cfgFn), migrateCmd(cfgFn), bootstrapCmd(cfgFn))
	return cmd
}

// resolveDBURL returns the database URL: explicit flag takes precedence,
// otherwise falls back to the URL from the loaded config.
func resolveDBURL(flag string, cfgFn func() *serverconfig.Config) string {
	if flag != "" {
		return flag
	}
	return cfgFn().DB.URL
}
