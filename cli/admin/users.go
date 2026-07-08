package admin

import (
	"fmt"
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func usersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "users",
		Short: "Manage Tabibu users",
	}
	cmd.AddCommand(
		usersCreateCmd(),
		usersListCmd(),
		usersGetCmd(),
		usersGetByEmailCmd(),
		usersResetPasswordCmd(),
		usersActivateCmd(),
		usersDeactivateCmd(),
	)
	return cmd
}

func usersCreateCmd() *cobra.Command {
	var (
		givenName, familyName, sex, salutation string
		email, phone                            string
		username, password                      string
		roleID                                  int
		departmentID                            int64
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a person and linked user account in one step",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("users create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{
				"given_name":    givenName,
				"family_name":   familyName,
				"sex":           sex,
				"salutation":    salutation,
				"email":         email,
				"primary_phone": phone,
				"username":      username,
				"password":      password,
				"role_id":       roleID,
				"department_id": departmentID,
			}
			resp, err := client.Do(http.MethodPost, "/admin/users/full", body)
			if err != nil {
				return fmt.Errorf("users create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&givenName, "given-name", "", "given (first) name")
	c.Flags().StringVar(&familyName, "family-name", "", "family (last) name")
	c.Flags().StringVar(&sex, "sex", "", "sex (M / F / other)")
	c.Flags().StringVar(&salutation, "salutation", "", "salutation e.g. Dr, Mr, Mrs")
	c.Flags().StringVar(&email, "email", "", "email address")
	c.Flags().StringVar(&phone, "phone", "", "primary phone number")
	c.Flags().StringVar(&username, "username", "", "login username")
	c.Flags().StringVar(&password, "password", "", "login password")
	c.Flags().IntVar(&roleID, "role", 0, "role ID")
	c.Flags().Int64Var(&departmentID, "department", 0, "department ID")
	_ = c.MarkFlagRequired("given-name")
	_ = c.MarkFlagRequired("family-name")
	_ = c.MarkFlagRequired("sex")
	_ = c.MarkFlagRequired("username")
	_ = c.MarkFlagRequired("password")
	_ = c.MarkFlagRequired("role")
	_ = c.MarkFlagRequired("department")
	return c
}

func usersListCmd() *cobra.Command {
	var query string
	var roleID int
	c := &cobra.Command{
		Use:   "list",
		Short: "List users, optionally filtering by name/username/email",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			path := "/admin/users"
			sep := "?"
			if query != "" {
				path += sep + "query=" + query
				sep = "&"
			}
			if roleID != 0 {
				path += sep + "role=" + fmt.Sprint(roleID)
			}
			resp, err := client.Do(http.MethodGet, path, nil)
			if err != nil {
				return fmt.Errorf("users list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name, username or email")
	c.Flags().IntVar(&roleID, "role", 0, "filter by role ID")
	return c
}

func usersGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a user by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/admin/users/"+args[0], nil)
			if err != nil {
				return fmt.Errorf("users get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}

func usersGetByEmailCmd() *cobra.Command {
	var email string
	c := &cobra.Command{
		Use:   "get-by-email",
		Short: "Get a user by email address",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/admin/users/by-email/"+email, nil)
			if err != nil {
				return fmt.Errorf("users get-by-email: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&email, "email", "", "email address to look up")
	_ = c.MarkFlagRequired("email")
	return c
}

func usersResetPasswordCmd() *cobra.Command {
	var password string
	c := &cobra.Command{
		Use:   "reset-password <id>",
		Short: "Reset a user's password",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			body := map[string]string{"password": password}
			resp, err := client.Do(http.MethodPost, "/admin/users/"+args[0]+"/reset-password", body)
			if err != nil {
				return fmt.Errorf("users reset-password: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "password reset")
		},
	}
	c.Flags().StringVar(&password, "password", "", "new password")
	_ = c.MarkFlagRequired("password")
	return c
}

func usersActivateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "activate <id>",
		Short: "Activate a user account",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodPut, "/admin/users/"+args[0]+"/active", map[string]bool{"active": true})
			if err != nil {
				return fmt.Errorf("users activate: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "user activated")
		},
	}
}

func usersDeactivateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "deactivate <id>",
		Short: "Deactivate a user account",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodPut, "/admin/users/"+args[0]+"/active", map[string]bool{"active": false})
			if err != nil {
				return fmt.Errorf("users deactivate: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "user deactivated")
		},
	}
}

