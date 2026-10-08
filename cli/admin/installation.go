package admin

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

// installationCmd returns the `tabibu admin installation` subtree.
func installationCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "installation",
		Short: "View and edit this instance's facility identity",
		Long: `View and edit the single installations row — facility name, KMHFL code,
county/sub-county, country, and currency. The frontend fetches this
alongside /enums at startup so prices render in the installation's own
currency (an ISO 4217 code, e.g. "KES", "USD").

GET /admin/installation is auth-only (no special privilege, same as
GET /admin/departments); update requires admin:installation:manage.`,
	}
	cmd.AddCommand(installationGetCmd(), installationUpdateCmd())
	return cmd
}

func installationGetCmd() *cobra.Command {
	c := &cobra.Command{
		Use:     "get",
		Short:   "Show this instance's facility identity",
		Example: `  tabibu admin installation get`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/admin/installation", nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("installation get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	return c
}

func installationUpdateCmd() *cobra.Command {
	var facilityName, kmhflCode, county, subCounty, country, currencyCode string
	c := &cobra.Command{
		Use:   "update",
		Short: "Edit this instance's facility identity",
		Long: `Edit the installations row. Only the flags you pass are changed — omit a
flag to leave that field as-is.

Requires an API key.`,
		Example: `  tabibu admin installation update --facility-name "Nairobi West Hospital" --county Nairobi --country Kenya --currency-code KES`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("installation update requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}
			body := map[string]any{}
			if cmd.Flags().Changed("facility-name") {
				body["facility_name"] = facilityName
			}
			if cmd.Flags().Changed("kmhfl-code") {
				body["kmhfl_code"] = kmhflCode
			}
			if cmd.Flags().Changed("county") {
				body["county"] = county
			}
			if cmd.Flags().Changed("sub-county") {
				body["sub_county"] = subCounty
			}
			if cmd.Flags().Changed("country") {
				body["country"] = country
			}
			if cmd.Flags().Changed("currency-code") {
				body["currency_code"] = currencyCode
			}
			resp, err := client.Do(http.MethodPut, "/admin/installation", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("installation update: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&facilityName, "facility-name", "", "facility name")
	c.Flags().StringVar(&kmhflCode, "kmhfl-code", "", "Kenya Master Health Facility List code")
	c.Flags().StringVar(&county, "county", "", "county")
	c.Flags().StringVar(&subCounty, "sub-county", "", "sub-county")
	c.Flags().StringVar(&country, "country", "", "country")
	c.Flags().StringVar(&currencyCode, "currency-code", "", "ISO 4217 currency code (e.g. KES, USD)")
	return c
}
