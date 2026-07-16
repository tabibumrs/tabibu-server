package admin

import (
	"fmt"
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func privilegeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "privilege",
		Short: "Manage role privileges",
		Long: `Manage what a role can do — grant/revoke individual privilege strings
(e.g. patients:write) or apply/revoke a whole named policy at once. A role
must exist first (admin roles create).`,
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
		Long: `Grant privileges to a role. Accepts exactly one of:
  --privilege   a single privilege string, e.g. patients:write
  --policy      a named policy — grants every privilege it resolves to at once

Named policies: SystemAdministrator, Clinician, Receptionist, ReadOnly. See
admin privilege list-policies for what each one currently resolves to
(SystemAdministrator auto-expands as new modules register privileges).`,
		Example: `  tabibu admin privilege grant --role 1 --policy SystemAdministrator
  tabibu admin privilege grant --role 2 --privilege patients:read`,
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
			return cli.CheckResponse(cmd, resp, "granted")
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
		Long:  `Remove one privilege string from a role. To revoke a whole policy's worth at once, use revoke-policy instead.`,
		Example: `  tabibu admin privilege revoke --role 2 --privilege patients:write`,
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
			return cli.CheckResponse(cmd, resp, "revoked")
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
		Long: `Remove every privilege a named policy currently resolves to from a role in
one call — the inverse of grant --policy. Only removes what the policy
grants today; a privilege the role holds for some other reason is untouched.`,
		Example: `  tabibu admin privilege revoke-policy --role 1 --policy Clinician`,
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
			return cli.CheckResponse(cmd, resp, "revoked policy")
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
		Short: "List privileges — all declared, or granted to a specific role with --role",
		Long: `With no flags, lists every privilege string declared across every
registered module (the full catalog). With --role, lists only what that
specific role currently holds.`,
		Example: `  tabibu admin privilege list                # full catalog
  tabibu admin privilege list --role 1        # what role 1 actually has`,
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
		Long: `List the built-in named policies (SystemAdministrator, Clinician,
Receptionist, ReadOnly) with the exact privilege strings each one
currently resolves to — module-derived policies like SystemAdministrator
expand automatically as new modules register privileges, so this always
reflects the live set, not a fixed list.`,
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
