package inventory

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func adjustmentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "adjustments",
		Short: "Manually correct an inventory item's stock",
	}
	cmd.AddCommand(adjustmentsCreateCmd())
	return cmd
}

func adjustmentsCreateCmd() *cobra.Command {
	var inventoryItemID, batchID, reason string
	var delta float64
	c := &cobra.Command{
		Use:   "create",
		Short: "Apply a manual stock correction (breakage, expiry write-off, physical count)",
		Example: `  tabibu inventory adjustments create --inventory-item-id <id> \
    --delta -5 --reason "breakage during handling"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("inventory adjustments create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			if inventoryItemID == "" || reason == "" {
				return fmt.Errorf("inventory adjustments create: --inventory-item-id and --reason are required")
			}
			body := map[string]any{
				"delta":  delta,
				"reason": reason,
			}
			if batchID != "" {
				body["batch_id"] = batchID
			}
			resp, err := client.Do(http.MethodPost, "/inventory/items/"+inventoryItemID+"/adjustments", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory adjustments create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&inventoryItemID, "inventory-item-id", "", "inventory item id")
	c.Flags().Float64Var(&delta, "delta", 0, "quantity change (can be negative)")
	c.Flags().StringVar(&reason, "reason", "", "reason for the adjustment")
	c.Flags().StringVar(&batchID, "batch-id", "", "specific batch id (optional)")
	_ = c.MarkFlagRequired("inventory-item-id")
	_ = c.MarkFlagRequired("reason")
	return c
}
