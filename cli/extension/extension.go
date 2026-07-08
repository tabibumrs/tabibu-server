// Package extension provides the `tabibu extension` CLI subtree for managing
// installed extensions and scaffolding new ones.
package extension

import (
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu extension` command subtree.
func Cmd(cfgFn func() *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "extension",
		Aliases: []string{"ext"},
		Short:   "Manage Tabibu extensions",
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
