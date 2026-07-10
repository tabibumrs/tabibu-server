package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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
		usersUnlockCmd(),
		usersActivateCmd(),
		usersDeactivateCmd(),
	)
	return cmd
}

// addUserLookupFlags registers --username and --email on cmd, for commands
// that resolve a target user without requiring the caller to already know
// their UUID. Every RunE that uses these must call resolveUserID.
func addUserLookupFlags(cmd *cobra.Command, username, email *string) {
	cmd.Flags().StringVar(username, "username", "", "target user's username (looked up via /admin/users/by-username)")
	cmd.Flags().StringVar(email, "email", "", "target user's email (looked up via /admin/users/by-email); ignored if --username is also set")
}

// resolveUserID returns the target user's ID: the positional id if provided,
// otherwise resolves --username or --email via the by-username/by-email
// lookup routes. --username takes priority when both are set, to avoid
// undefined behavior from conflicting flags.
func resolveUserID(client *cli.APIClient, id, username, email string, ctx context.Context) (string, error) {
	if id != "" {
		return id, nil
	}
	if username == "" && email == "" {
		return "", fmt.Errorf("provide <id>, --username, or --email")
	}

	var path string
	switch {
	case username != "":
		path = "/admin/users/by-username/" + username
	case email != "":
		path = "/admin/users/by-email/" + email
	default:
		return "", fmt.Errorf("provide <id>, --username, or --email")
	}

	resp, err := client.Do(http.MethodGet, path, nil, ctx)
	if err != nil {
		return "", fmt.Errorf("resolve user: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		if e.Error != "" {
			return "", fmt.Errorf("resolve user (%d): %s", resp.StatusCode, e.Error)
		}
		return "", fmt.Errorf("resolve user failed (%d)", resp.StatusCode)
	}

	var u struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &u); err != nil {
		return "", fmt.Errorf("resolve user: parse response: %w", err)
	}
	if u.ID == "" {
		return "", fmt.Errorf("resolve user: empty id in response")
	}
	return u.ID, nil
}

func usersCreateCmd() *cobra.Command {
	var (
		givenName, familyName, sex, salutation string
		email, phone                           string
		username, password                     string
		roleID                                 int
		departmentID                           int64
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
			resp, err := client.Do(http.MethodPost, "/admin/users/full", body, cmd.Context())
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
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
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
	var username, email string
	c := &cobra.Command{
		Use:   "get [id]",
		Short: "Get a user by ID, --username, or --email",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			var id string
			if len(args) > 0 {
				id = args[0]
			}
			id, err = resolveUserID(client, id, username, email, cmd.Context())
			if err != nil {
				return fmt.Errorf("users get: %w", err)
			}
			resp, err := client.Do(http.MethodGet, "/admin/users/"+id, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("users get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	addUserLookupFlags(c, &username, &email)
	return c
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
			resp, err := client.Do(http.MethodGet, "/admin/users/by-email/"+email, nil, cmd.Context())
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
	var password, username, email string
	c := &cobra.Command{
		Use:   "reset-password [id]",
		Short: "Reset a user's password, identified by ID, --username, or --email",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			var id string
			if len(args) > 0 {
				id = args[0]
			}
			id, err = resolveUserID(client, id, username, email, cmd.Context())
			if err != nil {
				return fmt.Errorf("users reset-password: %w", err)
			}
			body := map[string]string{"password": password}
			resp, err := client.Do(http.MethodPost, "/admin/users/"+id+"/reset-password", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("users reset-password: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "password reset")
		},
	}
	c.Flags().StringVar(&password, "password", "", "new password")
	_ = c.MarkFlagRequired("password")
	addUserLookupFlags(c, &username, &email)
	return c
}

func usersUnlockCmd() *cobra.Command {
	var username, email string
	c := &cobra.Command{
		Use:   "unlock [id]",
		Short: "Clear an account's failed-login count and lockout, identified by ID, --username, or --email",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			var id string
			if len(args) > 0 {
				id = args[0]
			}
			id, err = resolveUserID(client, id, username, email, cmd.Context())
			if err != nil {
				return fmt.Errorf("users unlock: %w", err)
			}
			resp, err := client.Do(http.MethodPost, "/admin/users/"+id+"/unlock", nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("users unlock: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "user unlocked")
		},
	}
	addUserLookupFlags(c, &username, &email)
	return c
}

func usersActivateCmd() *cobra.Command {
	var username, email string
	c := &cobra.Command{
		Use:   "activate [id]",
		Short: "Activate a user account, identified by ID, --username, or --email",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			var id string
			if len(args) > 0 {
				id = args[0]
			}
			id, err = resolveUserID(client, id, username, email, cmd.Context())
			if err != nil {
				return fmt.Errorf("users activate: %w", err)
			}
			resp, err := client.Do(http.MethodPut, "/admin/users/"+id+"/active", map[string]bool{"active": true}, cmd.Context())
			if err != nil {
				return fmt.Errorf("users activate: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "user activated")
		},
	}
	addUserLookupFlags(c, &username, &email)
	return c
}

func usersDeactivateCmd() *cobra.Command {
	var username, email string
	c := &cobra.Command{
		Use:   "deactivate [id]",
		Short: "Deactivate a user account, identified by ID, --username, or --email",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			var id string
			if len(args) > 0 {
				id = args[0]
			}
			id, err = resolveUserID(client, id, username, email, cmd.Context())
			if err != nil {
				return fmt.Errorf("users deactivate: %w", err)
			}
			resp, err := client.Do(http.MethodPut, "/admin/users/"+id+"/active", map[string]bool{"active": false}, cmd.Context())
			if err != nil {
				return fmt.Errorf("users deactivate: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "user deactivated")
		},
	}
	addUserLookupFlags(c, &username, &email)
	return c
}
