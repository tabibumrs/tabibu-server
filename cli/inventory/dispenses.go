package inventory

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func dispensesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dispenses",
		Short: "Record a dispense against an inventory item",
		Long: `Record a dispense — the stock effect (current_quantity decrement +
movement row) is applied asynchronously after this call returns, so a
freshly-dispensed item's current_quantity may take a moment to reflect it
(see 'tabibu inventory items get').`,
	}
	cmd.AddCommand(dispensesCreateCmd())
	return cmd
}

func dispensesCreateCmd() *cobra.Command {
	var inventoryItemID, batchID, patientID, notes string
	var departmentID, orderID, drugOrderID int
	var quantity float64
	c := &cobra.Command{
		Use:   "create",
		Short: "Record a dispense",
		Long: `Record a dispense. --patient-id/--order-id can be looked up
interactively (search by name / browse recent orders) when omitted.`,
		Example: `  tabibu inventory dispenses create --inventory-item-id <id> \
    --department-id 1 --quantity 2 --order-id 42`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("inventory dispenses create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			if inventoryItemID == "" {
				return fmt.Errorf("inventory dispenses create: --inventory-item-id is required")
			}

			preset := map[string]any{"inventory_item_id": inventoryItemID}
			if cmd.Flags().Changed("department-id") {
				preset["department_id"] = departmentID
			}
			if cmd.Flags().Changed("patient-id") {
				preset["patient_id"] = patientID
			}
			if cmd.Flags().Changed("quantity") {
				preset["quantity"] = quantity
			}
			if cmd.Flags().Changed("order-id") {
				preset["order_id"] = orderID
			}
			if cmd.Flags().Changed("drug-order-id") {
				preset["drug_order_id"] = drugOrderID
			}
			if cmd.Flags().Changed("batch-id") {
				preset["batch_id"] = batchID
			}
			if cmd.Flags().Changed("notes") {
				preset["notes"] = notes
			}

			fields := []cli.Field{
				{Key: "department_id", Title: "Department ID", Kind: cli.FieldInt, Required: true},
				{
					Key: "patient_id", Title: "Patient (search by name)", Kind: cli.FieldSearch,
					Search: cli.SearchAPI(client, cmd.Context(), "/patients/", "query", func(row map[string]any) string {
						return fmt.Sprintf("%v %v", row["given_name"], row["family_name"])
					}),
				},
				{Key: "quantity", Title: "Quantity", Kind: cli.FieldFloat, Required: true},
				{Key: "order_id", Title: "Related order ID (optional)", Kind: cli.FieldInt},
				{Key: "drug_order_id", Title: "Related drug order ID (optional)", Kind: cli.FieldInt},
				{Key: "batch_id", Title: "Specific batch ID (optional)", Kind: cli.FieldString},
				{Key: "notes", Title: "Notes (optional)", Kind: cli.FieldString},
			}
			values, err := cli.RunForm(fields, preset)
			if err != nil {
				return err
			}

			resp, err := client.Do(http.MethodPost, "/inventory/dispenses", values, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory dispenses create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&inventoryItemID, "inventory-item-id", "", "inventory item id")
	c.Flags().IntVar(&departmentID, "department-id", 0, "department id")
	c.Flags().StringVar(&patientID, "patient-id", "", "patient id")
	c.Flags().Float64Var(&quantity, "quantity", 0, "quantity dispensed")
	c.Flags().IntVar(&orderID, "order-id", 0, "related order id (optional)")
	c.Flags().IntVar(&drugOrderID, "drug-order-id", 0, "related drug order id (optional)")
	c.Flags().StringVar(&batchID, "batch-id", "", "specific batch id (optional)")
	c.Flags().StringVar(&notes, "notes", "", "notes (optional)")
	_ = c.MarkFlagRequired("inventory-item-id")
	return c
}
