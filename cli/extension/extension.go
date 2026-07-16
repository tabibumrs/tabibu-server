// Package extension provides the `tabibu extension` CLI subtree for managing
// installed extensions and scaffolding new ones.
package extension

import (
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu extension` command subtree.
func Cmd(cfgFn func() *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "extension",
		Aliases: []string{"ext"},
		Short:   "Manage Tabibu extensions",
		Long: `Manage Tabibu extensions — the plugin mechanism for adding domain
functionality (payment providers, document generators, lab/imaging
integrations, ...) without changing core server code.

Two separate lifecycles: authoring (init/validate/build) works entirely
on local files, no server needed; management (search/list/info/install/
remove/enable/disable/start/stop/reload/update/set/logs) talks to a
running server's HTTP API, which supervises extensions as separate
processes. "ext" works as a shorthand for "extension" everywhere.`,
	}
	cmd.AddCommand(
		initCmd(),
		validateCmd(),
		buildCmd(),
		searchCmd(cfgFn),
		listCmd(),
		infoCmd(),
		installCmd(),
		removeCmd(),
		enableCmd(),
		disableCmd(),
		startCmd(),
		stopCmd(),
		reloadCmd(),
		updateCmd(),
		setCmd(),
		logsCmd(),
	)
	return cmd
}
