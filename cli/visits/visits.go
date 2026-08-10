// Package visits provides CLI commands for browsing/searching visits.
// All commands route through the running server's HTTP API.
package visits

import (
	"fmt"
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu visits` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "visits",
		Short: "Browse and search visits",
		Long: `Browse and search visits. list is a single, general-purpose command —
"list every visit for a patient" is just --patient-id, "search for a
patient's visits by name or ID number" is --patient-query/--patient-identifier,
and every filter combines freely.`,
	}
	cmd.AddCommand(visitsListCmd(), visitsGetCmd(), visitsTypesCmd(), encounterTypesCmd(), encountersCmd())
	return cmd
}

func visitsListCmd() *cobra.Command {
	var (
		patientID, patientQuery, patientIdentifier, patientIdentifierType string
		visitTypeID, visitType, departmentID                              string
		status, careSetting                                               string
	)
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List visits, optionally filtered by patient or visit attributes",
		Long: `List visits. Every filter is optional and they combine freely:

  --patient-id               exact match — "list visits for this patient"
  --patient-query             substring match against the patient's name or phone
  --patient-identifier        substring match against a registered identifier number
  --patient-identifier-type   narrows --patient-identifier to one type (e.g. "National ID")
  --visit-type-id             filter by visit type id (see 'tabibu visits types')
  --visit-type                filter by visit type name (e.g. "outpatient") — a convenience
                               for when you don't know the id; --visit-type-id is preferred
                               when you do
  --department-id             filter by department id
  --status                    active, closed, or cancelled
  --care-setting               outpatient or inpatient

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(date_started is the only sortable field today).

Add --extract data to print only the rows, or --extract options.meta to
just check pagination state — see 'tabibu --help' for the full flag.`,
		Example: `  tabibu visits list
  tabibu visits list --patient-id 9c1e...
  tabibu visits list --patient-query jane
  tabibu visits list --patient-identifier 12345678 --patient-identifier-type "National ID"
  tabibu visits list --visit-type outpatient
  tabibu visits list --status active --care-setting inpatient`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if patientID != "" {
				v.Set("patient_id", patientID)
			}
			if patientQuery != "" {
				v.Set("patient_query", patientQuery)
			}
			if patientIdentifier != "" {
				v.Set("patient_identifier", patientIdentifier)
			}
			if patientIdentifierType != "" {
				v.Set("patient_identifier_type", patientIdentifierType)
			}
			if visitTypeID != "" {
				v.Set("visit_type_id", visitTypeID)
			}
			if visitType != "" {
				v.Set("visit_type", visitType)
			}
			if departmentID != "" {
				v.Set("department_id", departmentID)
			}
			if status != "" {
				v.Set("status", status)
			}
			if careSetting != "" {
				v.Set("care_setting", careSetting)
			}
			path := cli.WithQuery("/visits/", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("visits list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&patientID, "patient-id", "", "exact patient id — list visits for this patient")
	c.Flags().StringVar(&patientQuery, "patient-query", "", "search by patient name or phone")
	c.Flags().StringVar(&patientIdentifier, "patient-identifier", "", "search by patient identifier number")
	c.Flags().StringVar(&patientIdentifierType, "patient-identifier-type", "", "narrow --patient-identifier to one type (e.g. \"National ID\")")
	c.Flags().StringVar(&visitTypeID, "visit-type-id", "", "filter by visit type id")
	c.Flags().StringVar(&visitType, "visit-type", "", "filter by visit type name (e.g. \"outpatient\") — prefer --visit-type-id when known")
	c.Flags().StringVar(&departmentID, "department-id", "", "filter by department id")
	c.Flags().StringVar(&status, "status", "", "filter by status: active, closed, or cancelled")
	c.Flags().StringVar(&careSetting, "care-setting", "", "filter by care setting: outpatient or inpatient")
	cli.AddPaginationFlags(c, &pg, ": date_started")
	return c
}

func visitsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get a visit by ID",
		Long:  `Get a single visit by its numeric ID (see visits list to find one).`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/visits/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("visits get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}

func visitsTypesCmd() *cobra.Command {
	var query string
	var includeRetired bool
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "types",
		Short: "List visit types",
		Long: `List visit types (e.g. Outpatient, Inpatient) — the catalog visit-type-id
filters/fields reference. Retired types are excluded by default.

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(name is the only sortable field today).`,
		Example: `  tabibu visits types
  tabibu visits types --query out
  tabibu visits types --include-retired`,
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
			path := cli.WithQuery("/visits/types", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("visits types: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name or description")
	c.Flags().BoolVar(&includeRetired, "include-retired", false, "include retired visit types")
	cli.AddPaginationFlags(c, &pg, ": name")
	return c
}
