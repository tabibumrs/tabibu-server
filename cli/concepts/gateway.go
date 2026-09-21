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
	var baseURL, hospitalID, apiKey string
	c := &cobra.Command{
		Use:   "set",
		Short: "Set the Concept Gateway base_url, hospital_id, and (optionally) api_key",
		Long: `Update the [concepts] section of the running server's own tabibu.toml on
disk. Takes effect only after tabibu server restart, so the already-running process
keeps using whatever it started with until then.

--api-key is only needed for servers you manage remotely with no file/env
access at all — if you can reach the server's filesystem or env vars
directly, prefer setting TABIBU_CONCEPTS_API_KEY there instead, which always
takes priority over whatever this writes to tabibu.toml. Omit --api-key to
leave any existing key untouched.`,
		Example: `  tabibu concepts gateway set --base-url https://gateway.example.org --hospital-id H001
  tabibu concepts gateway set --base-url https://gateway.example.org --hospital-id H001 --api-key <gateway-bearer-token>
  tabibu server restart --api-key sk_...`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			body := map[string]string{"base_url": baseURL, "hospital_id": hospitalID}
			if apiKey != "" {
				body["api_key"] = apiKey
			}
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
	c.Flags().StringVar(&apiKey, "api-key", "", "Concept Gateway bearer credential — only for servers with no file/env access; leave unset to keep the existing key")
	_ = c.MarkFlagRequired("base-url")
	_ = c.MarkFlagRequired("hospital-id")
	return c
}
