package visits

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// encounterTypesCmd returns the `tabibu visits encounter-types` subtree.
func encounterTypesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "encounter-types",
		Short: "Manage the catalog of encounter types",
		Long: `Manage the catalog of encounter types (e.g. Triage, Doctor Consultation,
Discharge) — this is what a UI fetches (GET /encounters/types) to render
the encounter-type <select> when starting an encounter, alongside 'visits
types'. Each hospital can declare its own encounter types here; whatever
exists in this catalog is immediately usable when starting an encounter
(POST /visits/:id/encounters) with zero backend code changes.`,
	}
	cmd.AddCommand(encounterTypesListCmd(), encounterTypesGetCmd(), encounterTypesCreateCmd(), encounterTypesUpdateCmd(), encounterTypesDeleteCmd())
	return cmd
}

func encounterTypesListCmd() *cobra.Command {
	var query string
	var includeRetired bool
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List encounter types",
		Long: `List encounter types. Retired types are excluded by default.

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(name is the only sortable field today).`,
		Example: `  tabibu visits encounter-types list
  tabibu visits encounter-types list --query triage
  tabibu visits encounter-types list --include-retired`,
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
			path := cli.WithQuery("/encounters/types", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounter-types list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name or description")
	c.Flags().BoolVar(&includeRetired, "include-retired", false, "include retired encounter types")
	cli.AddPaginationFlags(c, &pg, ": name")
	return c
}

func encounterTypesCreateCmd() *cobra.Command {
	var name, description string
	c := &cobra.Command{
		Use:   "create",
		Short: "Declare a new encounter type",
		Long: `Declare a new encounter type — e.g. a hospital-specific step in the
patient journey beyond the seeded "Triage" type. Takes effect
immediately: POST /visits/:id/encounters can reference it by id right
away, with no other backend change.

Requires an API key.`,
		Example: `  tabibu visits encounter-types create --name "Doctor Consultation"
  tabibu visits encounter-types create --name Discharge --description "Discharge summary and instructions"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("encounter-types create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{
				"name":        name,
				"description": description,
			}
			resp, err := client.Do(http.MethodPost, "/encounters/types", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounter-types create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&name, "name", "", "encounter type name (e.g. \"Doctor Consultation\")")
	c.Flags().StringVar(&description, "description", "", "optional description")
	_ = c.MarkFlagRequired("name")
	return c
}

func encounterTypesGetCmd() *cobra.Command {
	c := &cobra.Command{
		Use:     "get ID",
		Short:   "Get an encounter type by id",
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu visits encounter-types get 3`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/encounters/types/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounter-types get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	return c
}

func encounterTypesUpdateCmd() *cobra.Command {
	var name, description string
	c := &cobra.Command{
		Use:   "update ID",
		Short: "Update an encounter type",
		Long: `Update an encounter type. Only the flags you pass are changed — omit a
flag to leave that field as-is.

Requires an API key.`,
		Args: cobra.ExactArgs(1),
		Example: `  tabibu visits encounter-types update 3 --description "Final discharge checklist"
  tabibu visits encounter-types update 3 --name "Discharge Review"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("encounter-types update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if name != "" {
				body["name"] = name
			}
			if description != "" {
				body["description"] = description
			}
			resp, err := client.Do(http.MethodPut, "/encounters/types/"+args[0], body, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounter-types update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&name, "name", "", "encounter type name")
	c.Flags().StringVar(&description, "description", "", "description")
	return c
}

func encounterTypesDeleteCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "delete ID",
		Short: "Retire an encounter type",
		Long: `Retire (soft-delete) an encounter type. Retired types are excluded from
GET /encounters/types by default (use --include-retired to see them).

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu visits encounter-types delete 3`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("encounter-types delete requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodDelete, "/encounters/types/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounter-types delete: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "retire encounter type "+args[0])
		},
	}
	return c
}
