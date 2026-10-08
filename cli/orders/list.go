package orders

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func ordersListCmd() *cobra.Command {
	var patientID, encounterID, status, paymentStatus string
	var departmentID, stationID int
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List orders",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if patientID != "" {
				v.Set("patient_id", patientID)
			}
			if encounterID != "" {
				v.Set("encounter_id", encounterID)
			}
			if departmentID != 0 {
				v.Set("department_id", fmt.Sprintf("%d", departmentID))
			}
			if stationID != 0 {
				v.Set("station_id", fmt.Sprintf("%d", stationID))
			}
			if status != "" {
				v.Set("status", status)
			}
			if paymentStatus != "" {
				v.Set("payment_status", paymentStatus)
			}
			resp, err := client.Do(http.MethodGet, cli.WithQuery("/orders/", v), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("orders list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&patientID, "patient-id", "", "filter by patient id")
	c.Flags().StringVar(&encounterID, "encounter-id", "", "filter by encounter id")
	c.Flags().IntVar(&departmentID, "department-id", 0, "filter by department id")
	c.Flags().IntVar(&stationID, "station-id", 0, "filter by station id")
	c.Flags().StringVar(&status, "status", "", "filter by order status")
	c.Flags().StringVar(&paymentStatus, "payment-status", "", "filter by payment status")
	cli.AddPaginationFlags(c, &pg, ": date_activated")
	return c
}
