package concepts

import (
	"fmt"
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func gatewayShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the current Concept Gateway base_url and hospital_id",
		Long:  `Show what this server is currently configured to use for the Concept Gateway connection — the values set (or defaulted) by gateway set.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/concepts/gateway/config", nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("concepts gateway show: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}

func gatewaySetCmd() *cobra.Command {
	var baseURL, hospitalID string
	c := &cobra.Command{
		Use:   "set",
		Short: "Set the Concept Gateway base_url and hospital_id",
		Long: `Update the [concepts] section of the running server's own tabibu.toml on
disk. Takes effect only after tabibu server restart, so the already-running process 
keeps using whatever it started with until then.`,
		Example: `  tabibu concepts gateway set --base-url https://gateway.example.org --hospital-id H001
  tabibu server restart --api-key sk_...`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			body := map[string]string{"base_url": baseURL, "hospital_id": hospitalID}
			resp, err := client.Do(http.MethodPut, "/concepts/gateway/config", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("concepts gateway set: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&baseURL, "base-url", "", "Concept Gateway base URL")
	c.Flags().StringVar(&hospitalID, "hospital-id", "", "hospital ID for the bundle endpoint")
	_ = c.MarkFlagRequired("base-url")
	_ = c.MarkFlagRequired("hospital-id")
	return c
}
