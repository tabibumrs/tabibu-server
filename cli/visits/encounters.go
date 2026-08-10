package visits

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// encountersCmd returns the `tabibu visits encounters` subtree.
func encountersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "encounters",
		Short: "Manage encounters — a visit's individual care steps",
		Long: `Manage encounters — the individual care steps within a visit (e.g.
Triage, Doctor Consultation). list is a single, general-purpose command —
"list every encounter for a visit" is just --visit-id, "for a patient" is
--patient-id, and every filter combines freely. See 'tabibu visits
encounter-types' for the catalog of encounter types.`,
	}
	cmd.AddCommand(encountersListCmd(), encountersGetCmd(), encountersCreateCmd(), encountersUpdateCmd(), encountersDeleteCmd())
	return cmd
}

func encountersListCmd() *cobra.Command {
	var patientID, status string
	var visitID, encounterTypeID, departmentID int64
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List encounters, optionally filtered by visit/patient/type/department/status",
		Long: `List encounters. Every filter is optional and they combine freely:

  --patient-id          exact match — "list this patient's encounters"
  --visit-id             exact match — "list this visit's encounters"
  --encounter-type-id    filter by encounter type id (see 'tabibu visits encounter-types')
  --department-id        filter by department id
  --status               open, ongoing, closed, or cancelled

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(encounter_datetime is the only sortable field today).`,
		Example: `  tabibu visits encounters list --visit-id 42
  tabibu visits encounters list --patient-id 9c1e...
  tabibu visits encounters list --status ongoing`,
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
			if encounterTypeID != 0 {
				v.Set("encounter_type_id", fmt.Sprintf("%d", encounterTypeID))
			}
			if departmentID != 0 {
				v.Set("department_id", fmt.Sprintf("%d", departmentID))
			}
			if status != "" {
				v.Set("status", status)
			}
			path := cli.WithQuery("/encounters/", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounters list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&patientID, "patient-id", "", "filter by patient id")
	c.Flags().Int64Var(&visitID, "visit-id", 0, "filter by visit id")
	c.Flags().Int64Var(&encounterTypeID, "encounter-type-id", 0, "filter by encounter type id")
	c.Flags().Int64Var(&departmentID, "department-id", 0, "filter by department id")
	c.Flags().StringVar(&status, "status", "", "filter by status: open, ongoing, closed, cancelled")
	cli.AddPaginationFlags(c, &pg, ": encounter_datetime")
	return c
}

func encountersGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get an encounter by ID",
		Long:  `Get a single encounter by its numeric ID (see encounters list to find one).`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/encounters/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounters get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}

func encountersCreateCmd() *cobra.Command {
	var encounterTypeID int
	var departmentID, stationID int64
	var chiefComplaint, summary string
	c := &cobra.Command{
		Use:   "create VISIT_ID",
		Short: "Start a new encounter on a visit",
		Long: `Start a new encounter on a visit. --encounter-type-id defaults to the
seeded "Triage" type when omitted.

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu visits encounters create 42 --encounter-type-id 2 --chief-complaint "Fever"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("encounters create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if encounterTypeID != 0 {
				body["encounter_type_id"] = encounterTypeID
			}
			if departmentID != 0 {
				body["department_id"] = departmentID
			}
			if stationID != 0 {
				body["station_id"] = stationID
			}
			if chiefComplaint != "" {
				body["chief_complaint"] = chiefComplaint
			}
			if summary != "" {
				body["summary"] = summary
			}
			resp, err := client.Do(http.MethodPost, "/visits/"+args[0]+"/encounters", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounters create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().IntVar(&encounterTypeID, "encounter-type-id", 0, "encounter type id (default: seeded \"Triage\" type)")
	c.Flags().Int64Var(&departmentID, "department-id", 0, "department this encounter happens in")
	c.Flags().Int64Var(&stationID, "station-id", 0, "station this encounter happens at")
	c.Flags().StringVar(&chiefComplaint, "chief-complaint", "", "patient's chief complaint")
	c.Flags().StringVar(&summary, "summary", "", "encounter summary")
	return c
}

func encountersUpdateCmd() *cobra.Command {
	var encounterTypeID int
	var departmentID, stationID int64
	var chiefComplaint, summary string
	c := &cobra.Command{
		Use:   "update ID",
		Short: "Update an encounter",
		Long: `Update an encounter. Only the flags you pass are changed — omit a flag
to leave that field as-is.

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu visits encounters update 7 --summary "Discharged, no follow-up needed"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("encounters update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if cmd.Flags().Changed("encounter-type-id") {
				body["encounter_type_id"] = encounterTypeID
			}
			if cmd.Flags().Changed("department-id") {
				body["department_id"] = departmentID
			}
			if cmd.Flags().Changed("station-id") {
				body["station_id"] = stationID
			}
			if chiefComplaint != "" {
				body["chief_complaint"] = chiefComplaint
			}
			if summary != "" {
				body["summary"] = summary
			}
			resp, err := client.Do(http.MethodPut, "/encounters/"+args[0], body, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounters update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().IntVar(&encounterTypeID, "encounter-type-id", 0, "encounter type id")
	c.Flags().Int64Var(&departmentID, "department-id", 0, "department this encounter happens in")
	c.Flags().Int64Var(&stationID, "station-id", 0, "station this encounter happens at")
	c.Flags().StringVar(&chiefComplaint, "chief-complaint", "", "patient's chief complaint")
	c.Flags().StringVar(&summary, "summary", "", "encounter summary")
	return c
}

func encountersDeleteCmd() *cobra.Command {
	var reason string
	c := &cobra.Command{
		Use:   "delete ID",
		Short: "Void an encounter",
		Long: `Void (soft-delete) an encounter.

Requires an API key.`,
		Args:    cobra.ExactArgs(1),
		Example: `  tabibu visits encounters delete 7 --reason "entered in error"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("encounters delete requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			path := "/encounters/" + args[0]
			if reason != "" {
				path = cli.WithQuery(path, url.Values{"reason": {reason}})
			}
			resp, err := client.Do(http.MethodDelete, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("encounters delete: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "void encounter "+args[0])
		},
	}
	c.Flags().StringVar(&reason, "reason", "", "optional reason for voiding")
	return c
}
