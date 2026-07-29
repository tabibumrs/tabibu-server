// Package persons provides CLI commands for managing persons.
// All commands route through the running server's HTTP API.
package persons

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// Cmd returns the `tabibu persons` subtree.
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "persons",
		Short: "Manage persons (demographic records)",
		Long: `Manage persons — core demographic records shared by every human Tabibu
tracks (patients, staff, next-of-kin). A patient is always backed by a
person record; not every person is a patient. Use tabibu patients register
instead of persons create when the person being registered is a patient —
it creates both rows together in one call. All commands here talk to a
running server's HTTP API.`,
	}
	cmd.AddCommand(personsCreateCmd(), personsListCmd(), personsGetCmd(), personsUpdateCmd(), attributeTypesCmd(), relationshipTypesCmd())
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
		Long: `Create a bare person record — demographics only, no patient/staff role
attached. Use tabibu patients register instead if this person is a
patient (creates the linked patient row in the same call); use
tabibu admin users create if they're staff needing a login.

Requires an API key.`,
		Example: `  tabibu persons create --given-name Jane --family-name Doe --sex female`,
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
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List persons, optionally filtering by name, email or phone",
		Long: `List persons, optionally filtering by name, email or phone.

Filters:
  --query   substring match against given name, family name, email, or phone

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(created_at is the only sortable field today).

Add --extract data to print only the rows, or --extract options.meta to
just check pagination state — see 'tabibu --help' for the full flag.`,
		Example: `  tabibu persons list
  tabibu persons list --query jane
  tabibu persons list --sort created_at --order asc --page 2`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if query != "" {
				v.Set("query", query)
			}
			path := cli.WithQuery("/persons/", v)
			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("persons list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by name, email or phone")
	cli.AddPaginationFlags(c, &pg, ": created_at")
	return c
}

func personsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get a person by UUID",
		Long:  `Get a single person record by UUID (see persons list to find one).`,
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

func personsUpdateCmd() *cobra.Command {
	var givenName, familyName, sex, salutation, email, phone string
	c := &cobra.Command{
		Use:   "update ID",
		Short: "Update a person record",
		Long: `Update a person record. Only the flags you pass are changed — omit a
flag to leave that field as-is.

Requires an API key.`,
		Args: cobra.ExactArgs(1),
		Example: `  tabibu persons update <uuid> --email jane.doe@example.com
  tabibu persons update <uuid> --phone +254700000000`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("persons update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if givenName != "" {
				body["given_name"] = givenName
			}
			if familyName != "" {
				body["family_name"] = familyName
			}
			if sex != "" {
				body["sex"] = sex
			}
			if salutation != "" {
				body["salutation"] = salutation
			}
			if email != "" {
				body["email"] = email
			}
			if phone != "" {
				body["primary_phone"] = phone
			}
			resp, err := client.Do(http.MethodPut, "/persons/"+args[0], body, cmd.Context())
			if err != nil {
				return fmt.Errorf("persons update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&givenName, "given-name", "", "given (first) name")
	c.Flags().StringVar(&familyName, "family-name", "", "family (last) name")
	c.Flags().StringVar(&sex, "sex", "", "sex (M / F / other)")
	c.Flags().StringVar(&salutation, "salutation", "", "salutation e.g. Dr, Mr, Mrs")
	c.Flags().StringVar(&email, "email", "", "email address")
	c.Flags().StringVar(&phone, "phone", "", "primary phone number")
	return c
}
