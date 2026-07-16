package admin

import (
	"fmt"
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func resourceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "resource",
		Short: "Manage record-level access control on any table",
		Long: `Generic, per-row access control on top of privileges — for the rare case
where a role-level privilege (patients:read) is too coarse, e.g. a VIP
patient record only a named set of users should be able to see regardless
of who else holds patients:read.

restrict marks one row invisible to everyone except super_admin and
explicit grants; grant-access/revoke-access manage that explicit list.
--table is the underlying table name (e.g. patients), --id its primary key.`,
	}
	cmd.AddCommand(
		resourceRestrictCmd(),
		resourceUnrestrictCmd(),
		resourceGrantAccessCmd(),
		resourceRevokeAccessCmd(),
	)
	return cmd
}

func resourceRestrictCmd() *cobra.Command {
	var table, id string
	c := &cobra.Command{
		Use:   "restrict",
		Short: "Mark a row restricted (only explicit grants or super_admin can see it)",
		Example: `  tabibu admin resource restrict --table patients --id 3f9a1c2e-...`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodPost,
				fmt.Sprintf("/admin/resources/%s/%s/restrict", table, id), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("resource restrict: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "restricted resource")
		},
	}
	c.Flags().StringVar(&table, "table", "", "table name (e.g. patients)")
	c.Flags().StringVar(&id, "id", "", "row primary key")
	_ = c.MarkFlagRequired("table")
	_ = c.MarkFlagRequired("id")
	return c
}

func resourceUnrestrictCmd() *cobra.Command {
	var table, id string
	c := &cobra.Command{
		Use:   "unrestrict",
		Short: "Remove a row restriction",
		Long:  `Undo restrict — the row goes back to being visible to anyone whose role privileges cover it, same as any other row. Any access grants made while it was restricted are left in place but become irrelevant.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodDelete,
				fmt.Sprintf("/admin/resources/%s/%s/restrict", table, id), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("resource unrestrict: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "unrestricted resource")
		},
	}
	c.Flags().StringVar(&table, "table", "", "table name")
	c.Flags().StringVar(&id, "id", "", "row primary key")
	_ = c.MarkFlagRequired("table")
	_ = c.MarkFlagRequired("id")
	return c
}

func resourceGrantAccessCmd() *cobra.Command {
	var table, id, userID string
	c := &cobra.Command{
		Use:   "grant-access",
		Short: "Grant a specific user access to a restricted row",
		Long:  `Add one user to a restricted row's explicit access list. Has no effect on a row that isn't currently restricted.`,
		Example: `  tabibu admin resource grant-access --table patients --id 3f9a1c2e-... --user 9b7e4a10-...`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			body := map[string]string{"user_id": userID}
			resp, err := client.Do(http.MethodPost,
				fmt.Sprintf("/admin/resources/%s/%s/access-grants", table, id), body, cmd.Context())
			if err != nil {
				return fmt.Errorf("resource grant-access: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "granted resource access")
		},
	}
	c.Flags().StringVar(&table, "table", "", "table name")
	c.Flags().StringVar(&id, "id", "", "row primary key")
	c.Flags().StringVar(&userID, "user", "", "user UUID to grant access")
	_ = c.MarkFlagRequired("table")
	_ = c.MarkFlagRequired("id")
	_ = c.MarkFlagRequired("user")
	return c
}

func resourceRevokeAccessCmd() *cobra.Command {
	var table, id, userID string
	c := &cobra.Command{
		Use:   "revoke-access",
		Short: "Revoke a specific user's access to a restricted row",
		Long:  `Remove one user from a restricted row's explicit access list. super_admin can still see the row regardless.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodDelete,
				fmt.Sprintf("/admin/resources/%s/%s/access-grants/%s", table, id, userID), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("resource revoke-access: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "revoked resource access")
		},
	}
	c.Flags().StringVar(&table, "table", "", "table name")
	c.Flags().StringVar(&id, "id", "", "row primary key")
	c.Flags().StringVar(&userID, "user", "", "user UUID to revoke")
	_ = c.MarkFlagRequired("table")
	_ = c.MarkFlagRequired("id")
	_ = c.MarkFlagRequired("user")
	return c
}
