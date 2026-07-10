// Package persons provides CLI commands for managing persons.
// All commands route through the running server's HTTP API.
package persons

import (
	"fmt"
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu persons` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "persons",
		Short: "Manage persons (demographic records)",
	}
	cmd.AddCommand(personsCreateCmd(), personsListCmd(), personsGetCmd())
	return cmd
}

func personsCreateCmd() *cobra.Command {
	var (
		givenName, familyName, sex, salutation, middleName string
		email, phone, birthdate                            string
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a person record",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("persons create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{
				"given_name":    givenName,
				"family_name":   familyName,
				"sex":           sex,
				"salutation":    salutation,
				"middle_name":   middleName,
				"email":         email,
				"primary_phone": phone,
				"birthdate":     birthdate,
			}
			resp, err := client.Do(http.MethodPost, "/persons/", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("persons create: %w", err)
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
	c.Flags().StringVar(&email, "email", "", "email address")
	c.Flags().StringVar(&phone, "phone", "", "primary phone number")
	c.Flags().StringVar(&birthdate, "birthdate", "", "birthdate in YYYY-MM-DD format")
	_ = c.MarkFlagRequired("given-name")
	_ = c.MarkFlagRequired("family-name")
	_ = c.MarkFlagRequired("sex")
	return c
}

func personsListCmd() *cobra.Command {
	var query string
	c := &cobra.Command{
		Use:   "list",
		Short: "List persons, optionally filtering by name, email or phone",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			path := "/persons/"
			if query != "" {
				path += "?query=" + query
			}
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("persons list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name, email or phone")
	return c
}

func personsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a person by UUID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/persons/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("persons get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}
