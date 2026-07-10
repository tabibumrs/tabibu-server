package admin

import (
	"fmt"
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func resourceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "resource",
		Short: "Manage record-level access control on any table",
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
			return cli.CheckResponse(resp, "restricted resource")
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
			return cli.CheckResponse(resp, "unrestricted resource")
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
			return cli.CheckResponse(resp, "granted resource access")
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
			return cli.CheckResponse(resp, "revoked resource access")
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
