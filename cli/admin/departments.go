package admin

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// departmentsCmd returns the `tabibu admin departments` subtree.
func departmentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "departments",
		Short: "Manage hospital departments",
		Long: `Manage departments — the organizational unit users, stations, and visits
are assigned to (e.g. Reception, Records, Pharmacy). GET /admin/departments
is auth-only (no special privilege, same as GET /enums) since every client
app fetches it on startup to render a "department" <select> wherever one
is needed; create/update require admin:departments:manage.`,
	}
	cmd.AddCommand(departmentsListCmd(), departmentsCreateCmd(), departmentsUpdateCmd(), departmentsDeleteCmd())
	return cmd
}

func departmentsListCmd() *cobra.Command {
	var query string
	var includeRetired bool
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List departments",
		Long: `List departments. Retired departments are excluded by default.

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(display_order, the on-screen order a hospital configured, is the
default; name is also sortable).`,
		Example: `  tabibu admin departments list
  tabibu admin departments list --query records
  tabibu admin departments list --include-retired`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if query != "" {
				v.Set("query", query)
			}
			if includeRetired {
				v.Set("include_retired", "true")
			}
			path := cli.WithQuery("/admin/departments", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("departments list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name, code, or description")
	c.Flags().BoolVar(&includeRetired, "include-retired", false, "include retired departments")
	cli.AddPaginationFlags(c, &pg, ": display_order, name")
	return c
}

func departmentsCreateCmd() *cobra.Command {
	var name, code, group, classification, phone, email, description string
	var displayOrder int
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a new department",
		Long: `Create a new department.

Requires an API key.`,
		Example: `  tabibu admin departments create --name Pharmacy --code PHARMACY --group clinical`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("departments create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{
				"name":             name,
				"code":             code,
				"department_group": group,
				"classification":   classification,
				"contact_phone":    phone,
				"contact_email":    email,
				"description":      description,
				"display_order":    displayOrder,
			}
			resp, err := client.Do(http.MethodPost, "/admin/departments", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("departments create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&name, "name", "", "department name")
	c.Flags().StringVar(&code, "code", "", "unique department code (e.g. \"PHARMACY\")")
	c.Flags().StringVar(&group, "group", "", "department group e.g. clinical, admin")
	c.Flags().StringVar(&classification, "classification", "", "optional classification")
	c.Flags().StringVar(&phone, "phone", "", "contact phone")
	c.Flags().StringVar(&email, "email", "", "contact email")
	c.Flags().StringVar(&description, "description", "", "optional description")
	c.Flags().IntVar(&displayOrder, "display-order", 0, "display order relative to other departments (lower first)")
	_ = c.MarkFlagRequired("name")
	_ = c.MarkFlagRequired("code")
	_ = c.MarkFlagRequired("group")
	return c
}

func departmentsUpdateCmd() *cobra.Command {
	var name, code, group, classification, phone, email, description string
	var displayOrder int
	var isActive bool
	c := &cobra.Command{
		Use:   "update ID",
		Short: "Update a department",
		Long: `Update a department. Only the flags you pass are changed — omit a flag
to leave that field as-is.

Requires an API key.`,
		Args: cobra.ExactArgs(1),
		Example: `  tabibu admin departments update 3 --description "Now includes lab pickup"
  tabibu admin departments update 3 --display-order 2
  tabibu admin departments update 3 --active=false`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("departments update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if name != "" {
				body["name"] = name
			}
			if code != "" {
				body["code"] = code
			}
			if group != "" {
				body["department_group"] = group
			}
			if classification != "" {
				body["classification"] = classification
			}
			if phone != "" {
				body["contact_phone"] = phone
			}
			if email != "" {
				body["contact_email"] = email
			}
			if description != "" {
				body["description"] = description
			}
			if cmd.Flags().Changed("display-order") {
				body["display_order"] = displayOrder
			}
			if cmd.Flags().Changed("active") {
				body["is_active"] = isActive
			}
			resp, err := client.Do(http.MethodPut, "/admin/departments/"+args[0], body, cmd.Context())
			if err != nil {
				return fmt.Errorf("departments update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&name, "name", "", "department name")
	c.Flags().StringVar(&code, "code", "", "unique department code")
	c.Flags().StringVar(&group, "group", "", "department group")
	c.Flags().StringVar(&classification, "classification", "", "classification")
	c.Flags().StringVar(&phone, "phone", "", "contact phone")
	c.Flags().StringVar(&email, "email", "", "contact email")
	c.Flags().StringVar(&description, "description", "", "description")
	c.Flags().IntVar(&displayOrder, "display-order", 0, "display order")
	c.Flags().BoolVar(&isActive, "active", true, "set active/inactive (use --active=false to deactivate)")
	return c
}

func departmentsDeleteCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "delete ID",
		Short: "Retire a department",
		Long: `Retire (soft-delete) a department. Retired departments are excluded from
GET /admin/departments by default (use --include-retired to see them).

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu admin departments delete 3`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("departments delete requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodDelete, "/admin/departments/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("departments delete: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "retire department "+args[0])
		},
	}
	return c
}
