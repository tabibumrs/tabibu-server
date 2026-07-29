package persons

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// attributeTypesCmd returns the `tabibu persons attribute-types` subtree.
func attributeTypesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "attribute-types",
		Short: "Manage the catalog of capturable person attributes",
		Long: `Manage the catalog of capturable person attributes (e.g.
preferred_language, occupation) — this is what a UI fetches (GET
/persons/attribute-types) to dynamically render attribute-capture fields
during registration/the patient journey, instead of a hardcoded field
list. Each hospital can declare its own attributes here; whatever exists
in this catalog is immediately usable with persons create-attribute (or
POST /persons/:id/attributes directly) with zero backend code changes.`,
	}
	cmd.AddCommand(attributeTypesListCmd(), attributeTypesGetCmd(), attributeTypesCreateCmd(), attributeTypesUpdateCmd(), attributeTypesDeleteCmd())
	return cmd
}

func attributeTypesListCmd() *cobra.Command {
	var query string
	var includeRetired bool
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List attribute types",
		Long: `List attribute types. Retired types are excluded by default.

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(sort_weight, the display order a UI should render fields in, is the
default; name is also sortable).`,
		Example: `  tabibu persons attribute-types list
  tabibu persons attribute-types list --query occup
  tabibu persons attribute-types list --include-retired`,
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
			path := cli.WithQuery("/persons/attribute-types", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("attribute-types list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name or description")
	c.Flags().BoolVar(&includeRetired, "include-retired", false, "include retired attribute types")
	cli.AddPaginationFlags(c, &pg, ": sort_weight, name")
	return c
}

func attributeTypesCreateCmd() *cobra.Command {
	var name, description, datatype string
	var sortWeight int
	c := &cobra.Command{
		Use:   "create",
		Short: "Declare a new capturable person attribute type",
		Long: `Declare a new capturable person attribute type — e.g. a hospital-specific
field to capture during registration. Takes effect immediately: any
existing "persons create-attribute"-style call (POST /persons/:id/attributes)
can reference it by name with no other backend change.

--datatype defaults to "text" if omitted. Valid values: text, numeric,
boolean, date, datetime, coded.

Requires an API key.`,
		Example: `  tabibu persons attribute-types create --name blood_type --description "ABO blood type"
  tabibu persons attribute-types create --name religion --sort-weight 3`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("attribute-types create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{
				"name":        name,
				"description": description,
				"datatype":    datatype,
				"sort_weight": sortWeight,
			}
			resp, err := client.Do(http.MethodPost, "/persons/attribute-types", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("attribute-types create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&name, "name", "", "attribute name (e.g. \"occupation\")")
	c.Flags().StringVar(&description, "description", "", "optional description")
	c.Flags().StringVar(&datatype, "datatype", "", "value datatype: text, numeric, boolean, date, datetime, or coded (default: text)")
	c.Flags().IntVar(&sortWeight, "sort-weight", 0, "display order relative to other attribute types (lower first)")
	_ = c.MarkFlagRequired("name")
	return c
}

func attributeTypesGetCmd() *cobra.Command {
	c := &cobra.Command{
		Use:     "get ID",
		Short:   "Get an attribute type by id",
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu persons attribute-types get 3`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/persons/attribute-types/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("attribute-types get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	return c
}

func attributeTypesUpdateCmd() *cobra.Command {
	var name, description, datatype string
	var sortWeight int
	c := &cobra.Command{
		Use:   "update ID",
		Short: "Update an attribute type",
		Long: `Update an attribute type. Only the flags you pass are changed — omit a
flag to leave that field as-is.

Requires an API key.`,
		Args: cobra.ExactArgs(1),
		Example: `  tabibu persons attribute-types update 3 --description "ABO/Rh blood type"
  tabibu persons attribute-types update 3 --sort-weight 2`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("attribute-types update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if name != "" {
				body["name"] = name
			}
			if description != "" {
				body["description"] = description
			}
			if datatype != "" {
				body["datatype"] = datatype
			}
			if cmd.Flags().Changed("sort-weight") {
				body["sort_weight"] = sortWeight
			}
			resp, err := client.Do(http.MethodPut, "/persons/attribute-types/"+args[0], body, cmd.Context())
			if err != nil {
				return fmt.Errorf("attribute-types update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&name, "name", "", "attribute name")
	c.Flags().StringVar(&description, "description", "", "description")
	c.Flags().StringVar(&datatype, "datatype", "", "value datatype: text, numeric, boolean, date, datetime, or coded")
	c.Flags().IntVar(&sortWeight, "sort-weight", 0, "display order relative to other attribute types (lower first)")
	return c
}

func attributeTypesDeleteCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "delete ID",
		Short: "Retire an attribute type",
		Long: `Retire (soft-delete) an attribute type. Retired types are excluded from
GET /persons/attribute-types by default (use --include-retired to see them).

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu persons attribute-types delete 3`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("attribute-types delete requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodDelete, "/persons/attribute-types/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("attribute-types delete: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "retire attribute type "+args[0])
		},
	}
	return c
}
