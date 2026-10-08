// Package orders provides CLI commands for managing orders.
// All commands route through the running server's HTTP API.
package orders

import "github.com/spf13/cobra"

// Cmd returns the `tabibu orders` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "orders",
		Short: "Manage orders",
		Long: `Manage orders — drug orders and catalog (orderable) orders alike.
Drugs and orderables themselves live under 'tabibu inventory', which
orders depends on for catalog lookups and an informational stock check at
order creation (never a block — see available_stock_at_order on the
response).`,
	}
	cmd.AddCommand(ordersCreateCmd(), ordersListCmd(), ordersGetCmd())
	return cmd
}
