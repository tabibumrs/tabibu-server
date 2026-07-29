package persons

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// relationshipTypesCmd returns the `tabibu persons relationship-types` subtree.
func relationshipTypesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "relationship-types",
		Short: "Manage the catalog of next-of-kin relationship types",
		Long: `Manage the catalog of relationship types (e.g. Spouse, Daughter, Son,
Next of Kin, Other) — this is what a UI fetches (GET
/persons/relationship-types) to render the "relationship to patient"
<select> when capturing next of kin.`,
	}
	cmd.AddCommand(relationshipTypesListCmd(), relationshipTypesCreateCmd(), relationshipTypesUpdateCmd(), relationshipTypesDeleteCmd())
	return cmd
}

func relationshipTypesListCmd() *cobra.Command {
	var query string
	var includeRetired bool
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List relationship types",
		Long: `List relationship types. Retired types are excluded by default.

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(a_is_to_b is the only sortable field).`,
		Example: `  tabibu persons relationship-types list
  tabibu persons relationship-types list --query spouse
  tabibu persons relationship-types list --include-retired`,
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
			path := cli.WithQuery("/persons/relationship-types", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("relationship-types list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by relationship name or description")
	c.Flags().BoolVar(&includeRetired, "include-retired", false, "include retired relationship types")
	cli.AddPaginationFlags(c, &pg, ": a_is_to_b")
	return c
}

func relationshipTypesCreateCmd() *cobra.Command {
	var aIsToB, bIsToA, description string
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a new relationship type",
		Long: `Create a new relationship type. a_is_to_b/b_is_to_a describe both
directions of the relationship (e.g. "Daughter"/"Parent").

Requires an API key.`,
		Example: `  tabibu persons relationship-types create --a-is-to-b Daughter --b-is-to-a Parent`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("relationship-types create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{
				"a_is_to_b":   aIsToB,
				"b_is_to_a":   bIsToA,
				"description": description,
			}
			resp, err := client.Do(http.MethodPost, "/persons/relationship-types", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("relationship-types create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&aIsToB, "a-is-to-b", "", "relationship name, a-to-b direction (e.g. \"Daughter\")")
	c.Flags().StringVar(&bIsToA, "b-is-to-a", "", "relationship name, b-to-a direction (e.g. \"Parent\")")
	c.Flags().StringVar(&description, "description", "", "optional description")
	_ = c.MarkFlagRequired("a-is-to-b")
	_ = c.MarkFlagRequired("b-is-to-a")
	return c
}

func relationshipTypesUpdateCmd() *cobra.Command {
	var aIsToB, bIsToA, description string
	c := &cobra.Command{
		Use:   "update ID",
		Short: "Update a relationship type",
		Long: `Update a relationship type. Only the flags you pass are changed — omit a
flag to leave that field as-is.

Requires an API key.`,
		Args: cobra.ExactArgs(1),
		Example: `  tabibu persons relationship-types update 3 --description "Legally adopted daughter"
  tabibu persons relationship-types update 3 --a-is-to-b Stepdaughter`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("relationship-types update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if aIsToB != "" {
				body["a_is_to_b"] = aIsToB
			}
			if bIsToA != "" {
				body["b_is_to_a"] = bIsToA
			}
			if description != "" {
				body["description"] = description
			}
			resp, err := client.Do(http.MethodPut, "/persons/relationship-types/"+args[0], body, cmd.Context())
			if err != nil {
				return fmt.Errorf("relationship-types update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&aIsToB, "a-is-to-b", "", "relationship name, a-to-b direction")
	c.Flags().StringVar(&bIsToA, "b-is-to-a", "", "relationship name, b-to-a direction")
	c.Flags().StringVar(&description, "description", "", "description")
	return c
}

func relationshipTypesDeleteCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "delete ID",
		Short: "Retire a relationship type",
		Long: `Retire (soft-delete) a relationship type. Retired types are excluded from
GET /persons/relationship-types by default (use --include-retired to see them).

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu persons relationship-types delete 3`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("relationship-types delete requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodDelete, "/persons/relationship-types/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("relationship-types delete: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "retire relationship type "+args[0])
		},
	}
	return c
}
