package inventory

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func batchesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "batches",
		Short: "Receive new stock into an existing inventory item",
	}
	cmd.AddCommand(batchesCreateCmd())
	return cmd
}

func batchesCreateCmd() *cobra.Command {
	var inventoryItemID, batchNumber, expiryDate string
	var quantity float64
	c := &cobra.Command{
		Use:   "create",
		Short: "Receive a new batch of stock (e.g. a fresh shipment)",
		Example: `  tabibu inventory batches create --inventory-item-id <id> \
    --batch-number LOT-2026-01 --quantity 500 --expiry-date 2027-06-30`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("inventory batches create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			if inventoryItemID == "" || batchNumber == "" || quantity <= 0 {
				return fmt.Errorf("inventory batches create: --inventory-item-id, --batch-number, and a positive --quantity are required")
			}
			body := map[string]any{
				"batch_number": batchNumber,
				"quantity":     quantity,
			}
			if expiryDate != "" {
				body["expiry_date"] = expiryDate
			}
			resp, err := client.Do(http.MethodPost, "/inventory/items/"+inventoryItemID+"/batches", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory batches create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&inventoryItemID, "inventory-item-id", "", "inventory item id")
	c.Flags().StringVar(&batchNumber, "batch-number", "", "batch number")
	c.Flags().Float64Var(&quantity, "quantity", 0, "quantity received")
	c.Flags().StringVar(&expiryDate, "expiry-date", "", "expiry date (YYYY-MM-DD, optional)")
	_ = c.MarkFlagRequired("inventory-item-id")
	_ = c.MarkFlagRequired("batch-number")
	_ = c.MarkFlagRequired("quantity")
	return c
}
