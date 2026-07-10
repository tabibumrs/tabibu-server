// Package patients provides CLI commands for managing patients.
// All commands route through the running server's HTTP API.
package patients

import (
	"fmt"
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu patients` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "patients",
		Short: "Manage patient records",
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
	var query string
	c := &cobra.Command{
		Use:   "list",
		Short: "List patients, optionally filtering by name",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			path := "/patients/"
			if query != "" {
				path += "?query=" + query
			}
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("patients list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name")
	return c
}

func patientsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a patient by UUID",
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
