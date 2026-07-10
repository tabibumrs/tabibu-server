package admin

import (
	"fmt"
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func rolesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "roles",
		Short: "Manage Tabibu roles",
	}
	cmd.AddCommand(rolesCreateCmd(), rolesListCmd(), rolesGetCmd())
	return cmd
}

func rolesCreateCmd() *cobra.Command {
	var name, group, description string
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a new role",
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
	return &cobra.Command{
		Use:   "list",
		Short: "List all roles",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/admin/roles", nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("roles list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}

func rolesGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a role by ID",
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
