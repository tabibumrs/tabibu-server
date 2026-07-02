// Package modules contains per-module management commands for the Tabibu CLI.
//
// Each module that needs its own CLI operations gets a sub-package here:
//
//	cli/modules/patients/    →  tabibu modules patients ...
//	cli/modules/orders/      →  tabibu modules orders ...
//
// Commands in each sub-package should follow the same local/remote dual-mode
// pattern as cli/admin: pass --server + --api-key for remote API calls, or
// connect to the database directly via DB_URL for local operations.
// Register each sub-command in Cmd() below.
package modules

import "github.com/spf13/cobra"

// Cmd returns the `tabibu modules` subtree.
// Add sub-commands as per-module operations are built out.
func Cmd() *cobra.Command {
	return &cobra.Command{
		Use:   "modules",
		Short: "Per-module management operations (patients, orders, …)",
	}
}
