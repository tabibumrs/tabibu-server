// Package concepts provides the `tabibu concepts` CLI subtree for managing
// concept-dictionary settings.
package concepts

import (
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu concepts` subtree.
func Cmd(cfgFn func() *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "concepts",
		Short: "Manage Tabibu concept dictionary settings",
		Long: `Manage this installation's connection to the Concept Gateway (the source
of the clinical concept dictionary — vitals, diagnoses, lab tests, ...)
and pull data from it. gateway manages the connection settings; seed
fetches and applies the actual concept data.`,
	}
	cmd.AddCommand(gatewayCmd(), seedCmd(cfgFn))
	return cmd
}

func gatewayCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gateway",
		Short: "Manage the Concept Gateway connection (base_url, hospital_id)",
		Long: `Manage the Tabibu server's own record of how to reach the Concept
Gateway. Changing these settings requires tabibu server restart to take
effect — the running server doesn't hot-reload them.`,
	}
	cmd.AddCommand(gatewayShowCmd(), gatewaySetCmd())
	return cmd
}
