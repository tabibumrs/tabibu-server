package patients

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// queueCmd returns the `tabibu patients queue` subtree.
func queueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "queue",
		Short: "Manage the service queue (journey §1d/§2c)",
		Long: `Manage the service queue — "who's waiting for what" (reception
check-in, triage re-assignment). list serves both "everyone currently
queued" (no filters) and "one patient's own queue history" (--patient-id).`,
	}
	cmd.AddCommand(queueListCmd(), queueCreateCmd(), queueUpdateCmd())
	return cmd
}

func queueListCmd() *cobra.Command {
	var patientID, priority string
	var departmentID int
	var visitID int64
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List queue entries, optionally filtered by patient/visit/department/priority",
		Long: `List queue entries. Every filter is optional and they combine freely:

  --patient-id     exact match — "list this patient's queue history"
  --visit-id       exact match — "this visit's current queue entry, if any"
  --department-id  filter by department id
  --priority       emergency, urgent, or not_urgent

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(created_at is the only sortable field today).`,
		Example: `  tabibu patients queue list
  tabibu patients queue list --patient-id 9c1e...
  tabibu patients queue list --visit-id 42
  tabibu patients queue list --priority emergency`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if patientID != "" {
				v.Set("patient_id", patientID)
			}
			if visitID != 0 {
				v.Set("visit_id", fmt.Sprintf("%d", visitID))
			}
			if departmentID != 0 {
				v.Set("department_id", fmt.Sprintf("%d", departmentID))
			}
			if priority != "" {
				v.Set("priority", priority)
			}
			path := cli.WithQuery("/patients/queue", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("queue list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&patientID, "patient-id", "", "filter by patient id")
	c.Flags().Int64Var(&visitID, "visit-id", 0, "filter by visit id")
	c.Flags().IntVar(&departmentID, "department-id", 0, "filter by department id")
	c.Flags().StringVar(&priority, "priority", "", "filter by triage priority: emergency, urgent, not_urgent")
	cli.AddPaginationFlags(c, &pg, ": created_at")
	return c
}

func queueCreateCmd() *cobra.Command {
	var visitID int64
	var service, priority string
	var departmentID int64
	c := &cobra.Command{
		Use:   "create PATIENT_ID",
		Short: "Add a patient to the service queue",
		Long: `Add a patient to the service queue (journey §1d "Service Pre-Registration
('Queue Check')"). --priority defaults to not_urgent when omitted.

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu patients queue create <patient-uuid> --visit-id 42 --priority urgent`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("queue create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			if visitID == 0 {
				return fmt.Errorf("--visit-id is required")
			}
			body := map[string]any{
				"visit_id": visitID,
				"service":  service,
			}
			if departmentID != 0 {
				body["department_id"] = departmentID
			}
			if priority != "" {
				body["priority"] = priority
			}
			resp, err := client.Do(http.MethodPost, "/patients/"+args[0]+"/queue", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("queue create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().Int64Var(&visitID, "visit-id", 0, "the visit this queue entry belongs to (required)")
	c.Flags().StringVar(&service, "service", "triage", "service being queued for")
	c.Flags().Int64Var(&departmentID, "department-id", 0, "department to queue in")
	c.Flags().StringVar(&priority, "priority", "", "triage priority: emergency, urgent, not_urgent (default not_urgent)")
	_ = c.MarkFlagRequired("visit-id")
	return c
}

func queueUpdateCmd() *cobra.Command {
	var service, priority string
	var departmentID int64
	c := &cobra.Command{
		Use:   "update PATIENT_ID QUEUE_ID",
		Short: "Update a queue entry",
		Long: `Update a queue entry — journey §2c's deferred triage-priority
re-assignment, plus department/service re-routing. Only the flags you pass
are changed — omit a flag to leave that field as-is.

Requires an API key.`,
		Args:    cobra.ExactArgs(2),
		Example: `  tabibu patients queue update <patient-uuid> 7 --priority emergency`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("queue update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if service != "" {
				body["service"] = service
			}
			if cmd.Flags().Changed("department-id") {
				body["department_id"] = departmentID
			}
			if priority != "" {
				body["priority"] = priority
			}
			resp, err := client.Do(http.MethodPut, "/patients/"+args[0]+"/queue/"+args[1], body, cmd.Context())
			if err != nil {
				return fmt.Errorf("queue update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&service, "service", "", "service being queued for")
	c.Flags().Int64Var(&departmentID, "department-id", 0, "department to queue in")
	c.Flags().StringVar(&priority, "priority", "", "triage priority: emergency, urgent, not_urgent")
	return c
}
