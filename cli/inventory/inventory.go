// Package inventory provides CLI commands for managing inventory items,
// drugs, orderables, batches, adjustments, and dispenses.
// All commands route through the running server's HTTP API.
package inventory

import "github.com/spf13/cobra"

// Cmd returns the `tabibu inventory` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "inventory",
		Short: "Manage inventory items, drugs, orderables, stock, and dispenses",
		Long: `Manage the inventory module — stock-tracked items (drugs, supplies,
equipment), the drug and orderable catalog it owns, batches (restocking),
adjustments (manual corrections), and dispenses.`,
	}
	cmd.AddCommand(
		itemsCmd(),
		drugsCmd(),
		orderablesCmd(),
		batchesCmd(),
		adjustmentsCmd(),
		dispensesCmd(),
	)
	return cmd
}
