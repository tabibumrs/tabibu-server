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
		Short: "Server administration — users, roles, privileges and resource access control",
		Long: `Server administration: staff accounts (users), what a role can do
(roles/privilege), and per-record access on top of that (resource).

users/roles/privilege/resource are layered: a user has a role (roles),
a role holds privileges granting access to whole categories of data
(privilege), and resource optionally restricts individual rows beyond
that — e.g. a specific patient record visible only to an explicit list
of users regardless of their role's privileges. All commands here talk
to a running server's HTTP API.`,
	}
	cmd.AddCommand(usersCmd(), rolesCmd(), departmentsCmd(), privilegeCmd(), resourceCmd(), installationCmd())
	return cmd
}
