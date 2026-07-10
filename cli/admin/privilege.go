package admin

import (
	"fmt"
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func privilegeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "privilege",
		Short: "Manage role privileges",
	}
	cmd.AddCommand(
		privilegeGrantCmd(),
		privilegeRevokeCmd(),
		privilegeRevokeBatchCmd(),
		privilegeListCmd(),
		privilegeListPoliciesCmd(),
	)
	return cmd
}

func privilegeGrantCmd() *cobra.Command {
	var roleID int
	var privilege string
	var policy string
	c := &cobra.Command{
		Use:   "grant",
		Short: "Grant a privilege or apply a named policy to a role",
		Long: `Grant privileges to a role. Accepts one of:
  --privilege <string>   grant a single privilege string
  --policy <name>        apply a named policy (grants all its privileges at once)

Named policies: SystemAdministrator, Clinician, Receptionist, ReadOnly`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if privilege == "" && policy == "" {
				return fmt.Errorf("one of --privilege or --policy is required")
			}
			body := map[string]any{
				"privilege":  privilege,
				"privileges": []string{},
				"policy":     policy,
			}
			resp, err := client.Do(http.MethodPost, fmt.Sprintf("/admin/roles/%d/privileges", roleID), body, cmd.Context())
			if err != nil {
				return fmt.Errorf("privilege grant: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "granted")
		},
	}
	c.Flags().IntVar(&roleID, "role", 0, "role ID")
	c.Flags().StringVar(&privilege, "privilege", "", "privilege string e.g. patients:write")
	c.Flags().StringVar(&policy, "policy", "", "named policy e.g. Clinician")
	_ = c.MarkFlagRequired("role")
	return c
}

func privilegeRevokeCmd() *cobra.Command {
	var roleID int
	var privilege string
	c := &cobra.Command{
		Use:   "revoke",
		Short: "Revoke a single privilege from a role",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodDelete,
				fmt.Sprintf("/admin/roles/%d/privileges/%s", roleID, privilege), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("privilege revoke: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "revoked")
		},
	}
	c.Flags().IntVar(&roleID, "role", 0, "role ID")
	c.Flags().StringVar(&privilege, "privilege", "", "privilege string to revoke")
	_ = c.MarkFlagRequired("role")
	_ = c.MarkFlagRequired("privilege")
	return c
}

func privilegeRevokeBatchCmd() *cobra.Command {
	var roleID int
	var policy string
	c := &cobra.Command{
		Use:   "revoke-policy",
		Short: "Revoke all privileges belonging to a named policy from a role",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			body := map[string]any{
				"privileges": []string{},
				"policy":     policy,
			}
			resp, err := client.Do(http.MethodPost,
				fmt.Sprintf("/admin/roles/%d/privileges/revoke", roleID), body, cmd.Context())
			if err != nil {
				return fmt.Errorf("privilege revoke-policy: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "revoked policy")
		},
	}
	c.Flags().IntVar(&roleID, "role", 0, "role ID")
	c.Flags().StringVar(&policy, "policy", "", "named policy whose privileges to revoke")
	_ = c.MarkFlagRequired("role")
	_ = c.MarkFlagRequired("policy")
	return c
}

func privilegeListCmd() *cobra.Command {
	var roleID int
	c := &cobra.Command{
		Use:   "list",
		Short: "List privileges — all declared (no --role) or granted to a specific role (--role <id>)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			var path string
			if roleID != 0 {
				path = fmt.Sprintf("/admin/roles/%d/privileges", roleID)
			} else {
				path = "/admin/privileges"
			}
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("privilege list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().IntVar(&roleID, "role", 0, "role ID (omit to list all declared privileges and policies)")
	return c
}

func privilegeListPoliciesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list-policies",
		Short: "List all built-in policies and the privileges they grant",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/admin/privileges", nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("privilege list-policies: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}
