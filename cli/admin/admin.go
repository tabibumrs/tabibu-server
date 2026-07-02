// Package admin contains management commands for roles, privileges, and
// record-level access control. Commands are reachable as:
//
//	tabibu admin privilege grant/revoke/list
//	tabibu admin resource restrict/unrestrict/grant-access/revoke-access
package admin

import "github.com/spf13/cobra"

// Cmd returns the `tabibu admin` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "admin",
		Short: "Server administration — privileges and resource access control",
	}
	cmd.AddCommand(privilegeCmd(), resourceCmd())
	return cmd
}
