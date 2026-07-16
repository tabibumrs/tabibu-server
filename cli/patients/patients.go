// Package patients provides CLI commands for managing patients.
// All commands route through the running server's HTTP API.
package patients

import (
	"fmt"
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu patients` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "patients",
		Short: "Manage patient records",
		Long: `Manage patients — clinical records layered on top of a person's core
demographics. register creates the underlying person and the patient
record together in one call; use tabibu persons create instead only if
you want a bare demographic record with no patient role attached.`,
	}
	cmd.AddCommand(patientsRegisterCmd(), patientsListCmd(), patientsGetCmd())
	return cmd
}

func patientsRegisterCmd() *cobra.Command {
	var (
		givenName, familyName, sex, salutation, middleName string
		birthdate, bloodGroup, allergyStatus               string
		email, phone                                       string
		birthdateEstimated                                 bool
	)
	c := &cobra.Command{
		Use:   "register",
		Short: "Register a new patient",
		Long: `Create the underlying person and the linked patient record together in
one atomic call — the normal way to register a new patient, vs. calling
tabibu persons create and linking a patient row by hand.

Requires an API key.`,
		Example: `  tabibu patients register \
    --given-name Jane --family-name Doe --sex female --birthdate 1990-05-14`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("patients register requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{
				"given_name":          givenName,
				"family_name":         familyName,
				"sex":                 sex,
				"salutation":          salutation,
				"middle_name":         middleName,
				"birthdate":           birthdate,
				"birthdate_estimated": birthdateEstimated,
				"blood_group":         bloodGroup,
				"allergy_status":      allergyStatus,
				"primary_phone":       phone,
				"email":               email,
			}
			resp, err := client.Do(http.MethodPost, "/patients/", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("patients register: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&givenName, "given-name", "", "given (first) name")
	c.Flags().StringVar(&familyName, "family-name", "", "family (last) name")
	c.Flags().StringVar(&sex, "sex", "", "sex (M / F / other)")
	c.Flags().StringVar(&salutation, "salutation", "", "salutation e.g. Dr, Mr, Mrs")
	c.Flags().StringVar(&middleName, "middle-name", "", "middle name")
	c.Flags().StringVar(&birthdate, "birthdate", "", "birthdate in YYYY-MM-DD format")
	c.Flags().BoolVar(&birthdateEstimated, "birthdate-estimated", false, "set if birthdate is estimated")
	c.Flags().StringVar(&bloodGroup, "blood-group", "", "blood group e.g. A+, O-")
	c.Flags().StringVar(&allergyStatus, "allergy-status", "unknown", "allergy status")
	c.Flags().StringVar(&email, "email", "", "email address")
	c.Flags().StringVar(&phone, "phone", "", "primary phone number")
	_ = c.MarkFlagRequired("given-name")
	_ = c.MarkFlagRequired("family-name")
	_ = c.MarkFlagRequired("sex")
	_ = c.MarkFlagRequired("birthdate")
	return c
}

func patientsListCmd() *cobra.Command {
	var query, identifier string
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List patients, optionally filtering by name/phone or identifier",
		Long: `List patients, optionally filtering by name/phone or identifier.

Filters (combine freely — a phone-number substring can never accidentally
match an ID number or vice versa, since they're separate params):
  --query        substring match against name or phone
  --identifier   substring match against a registered National ID/Passport/
                 Birth Certificate number

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(created_at is the only sortable field today).

Add --extract data to print only the rows, or --extract options.meta to
just check pagination state — see 'tabibu --help' for the full flag.`,
		Example: `  tabibu patients list
  tabibu patients list --query jane
  tabibu patients list --identifier 12345678
  tabibu patients list --sort created_at --order asc --per-page 50`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if query != "" {
				v.Set("query", query)
			}
			if identifier != "" {
				v.Set("identifier", identifier)
			}
			path := cli.WithQuery("/patients/", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("patients list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name or phone")
	c.Flags().StringVar(&identifier, "identifier", "", "search by National ID/Passport/Birth Certificate number")
	cli.AddPaginationFlags(c, &pg, ": created_at")
	return c
}

func patientsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get a patient by UUID",
		Long:  `Get a single patient record by UUID (see patients list to find one).`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/patients/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("patients get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}
