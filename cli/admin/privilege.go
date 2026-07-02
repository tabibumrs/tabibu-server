package admin

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func privilegeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "privilege",
		Short: "Manage role privileges",
	}
	cmd.AddCommand(privilegeGrantCmd(), privilegeRevokeCmd(), privilegeListCmd())
	return cmd
}

func privilegeGrantCmd() *cobra.Command {
	var roleID int
	var privilege string
	c := &cobra.Command{
		Use:   "grant",
		Short: "Grant a privilege to a role",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			body := map[string]string{"privilege": privilege}
			resp, err := client.Do(http.MethodPost, fmt.Sprintf("/admin/roles/%d/privileges", roleID), body)
			if err != nil {
				return fmt.Errorf("privilege grant: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "granted privilege")
		},
	}
	c.Flags().IntVar(&roleID, "role", 0, "role ID")
	c.Flags().StringVar(&privilege, "privilege", "", "privilege string e.g. patients:write")
	_ = c.MarkFlagRequired("role")
	_ = c.MarkFlagRequired("privilege")
	return c
}

func privilegeRevokeCmd() *cobra.Command {
	var roleID int
	var privilege string
	c := &cobra.Command{
		Use:   "revoke",
		Short: "Revoke a privilege from a role",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodDelete,
				fmt.Sprintf("/admin/roles/%d/privileges/%s", roleID, privilege), nil)
			if err != nil {
				return fmt.Errorf("privilege revoke: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "revoked privilege")
		},
	}
	c.Flags().IntVar(&roleID, "role", 0, "role ID")
	c.Flags().StringVar(&privilege, "privilege", "", "privilege string to revoke")
	_ = c.MarkFlagRequired("role")
	_ = c.MarkFlagRequired("privilege")
	return c
}

func privilegeListCmd() *cobra.Command {
	var roleID int
	c := &cobra.Command{
		Use:   "list",
		Short: "List privileges for a role",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet,
				fmt.Sprintf("/admin/roles/%s/privileges", strconv.Itoa(roleID)), nil)
			if err != nil {
				return fmt.Errorf("privilege list: %w", err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			fmt.Fprintln(cmd.OutOrStdout(), string(body))
			return nil
		},
	}
	c.Flags().IntVar(&roleID, "role", 0, "role ID")
	_ = c.MarkFlagRequired("role")
	return c
}
