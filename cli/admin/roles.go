package admin

import (
	"fmt"
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func rolesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "roles",
		Short: "Manage Tabibu roles",
		Long: `Manage roles — the layer between a user and the privileges they hold.
See admin privilege to grant/revoke privileges on a role once it exists.`,
	}
	cmd.AddCommand(rolesCreateCmd(), rolesListCmd(), rolesGetCmd())
	return cmd
}

func rolesCreateCmd() *cobra.Command {
	var name, group, description string
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a new role",
		Long: `Create a new role. A role by itself grants nothing — use admin privilege
grant afterward to give it privileges, and admin users create --role to
assign it to a user.

Requires an API key.`,
		Example: `  tabibu admin roles create --name Receptionist --group clinical`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("roles create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]string{
				"name":        name,
				"group":       group,
				"description": description,
			}
			resp, err := client.Do(http.MethodPost, "/admin/roles", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("roles create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&name, "name", "", "role name")
	c.Flags().StringVar(&group, "group", "", "role group e.g. clinical, admin")
	c.Flags().StringVar(&description, "description", "", "optional description")
	_ = c.MarkFlagRequired("name")
	_ = c.MarkFlagRequired("group")
	return c
}

func rolesListCmd() *cobra.Command {
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List all roles",
		Long: `List all roles.

No filters — roles has no soft-delete/retired column, so this always
returns the full catalog. Results are paginated (20 per page by default).
Use --page/--per-page to move through the list, and --sort/--order to
change how it's ordered (name is the only sortable field today).

Add --extract data to print only the rows, or --extract options.meta to
just check pagination state — see 'tabibu --help' for the full flag.`,
		Example: `  tabibu admin roles list
  tabibu admin roles list --sort name --order desc
  tabibu admin roles list --page 2 --per-page 50`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			path := cli.WithQuery("/admin/roles", pg.Values())
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("roles list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	cli.AddPaginationFlags(c, &pg, ": name")
	return c
}

func rolesGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get a role by ID",
		Long:  `Get a single role by its numeric ID (see admin roles list to find one).`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/admin/roles/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("roles get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}
