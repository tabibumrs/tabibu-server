package inventory

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func orderablesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "orderables",
		Short: "Manage the orderable service/item catalog",
		Long: `Manage orderables — priced, orderable services or items. An
orderable can optionally link to an inventory item of any category (e.g.
an "MRI scan" orderable linked to the "MRI machine" equipment item) —
catalog link only, no reservation/availability tracking.`,
	}
	cmd.AddCommand(orderablesCreateCmd(), orderablesListCmd(), orderablesGetCmd())
	return cmd
}

func orderablesCreateCmd() *cobra.Command {
	var (
		code               string
		departmentID       int
		conceptID          int
		price, quantity    float64
		isPanel            bool
		inventoryItemIDStr string
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Catalog an orderable",
		Example: `  tabibu inventory orderables create
  tabibu inventory orderables create --code MRI-SCAN --department-id 2 \
    --price 15000 --concept-id 2001 --inventory-item-id <uuid-of-mri-machine>`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("inventory orderables create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}

			preset := map[string]any{}
			if cmd.Flags().Changed("code") {
				preset["code"] = code
			}
			if cmd.Flags().Changed("department-id") {
				preset["department_id"] = departmentID
			}
			if cmd.Flags().Changed("concept-id") {
				preset["concept_id"] = conceptID
			}
			if cmd.Flags().Changed("price") {
				preset["price"] = price
			}
			if cmd.Flags().Changed("quantity") {
				preset["quantity"] = quantity
			}
			if cmd.Flags().Changed("is-panel") {
				preset["is_panel"] = isPanel
			}
			if cmd.Flags().Changed("inventory-item-id") {
				preset["inventory_item_id"] = inventoryItemIDStr
			}

			fields := []cli.Field{
				{Key: "code", Title: "Code (unique)", Kind: cli.FieldString, Required: true},
				{Key: "department_id", Title: "Department ID", Kind: cli.FieldInt, Required: true},
				{Key: "concept_id", Title: "Concept ID", Kind: cli.FieldInt, Required: true},
				{Key: "price", Title: "Price", Kind: cli.FieldFloat, Required: true},
				{Key: "quantity", Title: "Quantity (optional)", Kind: cli.FieldFloat},
				{Key: "is_panel", Title: "Is this a panel (bundle of other orderables)?", Kind: cli.FieldBool},
				{
					Key: "inventory_item_id", Title: "Link an inventory item (optional, any category)",
					Kind: cli.FieldSearch,
					Search: cli.SearchAPI(client, cmd.Context(), "/inventory/items", "query", func(row map[string]any) string {
						return fmt.Sprintf("%v — %v (%v)", row["item_name"], row["item_code"], row["category"])
					}),
				},
			}
			values, err := cli.RunForm(fields, preset)
			if err != nil {
				return err
			}
			// An empty inventory_item_id (explicitly passed as "" to mean
			// "no link") must not survive into the body as a literal "" —
			// the server binds it straight into a *string and Postgres
			// rejects "" as an invalid uuid.
			if id, ok := values["inventory_item_id"].(string); ok && id == "" {
				delete(values, "inventory_item_id")
			}

			resp, err := client.Do(http.MethodPost, "/inventory/orderables", values, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory orderables create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&code, "code", "", "unique code")
	c.Flags().IntVar(&departmentID, "department-id", 0, "department id")
	c.Flags().IntVar(&conceptID, "concept-id", 0, "concept id")
	c.Flags().Float64Var(&price, "price", 0, "price")
	c.Flags().Float64Var(&quantity, "quantity", 0, "quantity (optional)")
	c.Flags().BoolVar(&isPanel, "is-panel", false, "is a panel/bundle")
	c.Flags().StringVar(&inventoryItemIDStr, "inventory-item-id", "", "linked inventory item id (optional)")
	return c
}

func orderablesListCmd() *cobra.Command {
	var query string
	var departmentID int
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List orderables",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if query != "" {
				v.Set("query", query)
			}
			if departmentID != 0 {
				v.Set("department_id", fmt.Sprintf("%d", departmentID))
			}
			resp, err := client.Do(http.MethodGet, cli.WithQuery("/inventory/orderables", v), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory orderables list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by code")
	c.Flags().IntVar(&departmentID, "department-id", 0, "filter by department id")
	cli.AddPaginationFlags(c, &pg, ": code")
	return c
}

func orderablesGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get an orderable by id",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/inventory/orderables/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory orderables get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}
