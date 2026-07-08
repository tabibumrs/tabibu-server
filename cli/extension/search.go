package extension

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/spf13/cobra"
)

func searchCmd(cfgFn func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search the Tabibu extension registry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := cfgFn()
			url := cfg.Extension.RegistryURL + "/api/v1/extensions?q=" + args[0]
			resp, err := http.Get(url) //nolint:noctx
			if err != nil {
				return fmt.Errorf("registry request: %w", err)
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode >= 400 {
				return fmt.Errorf("registry returned %d: %s", resp.StatusCode, string(body))
			}

			var buf any
			if err := json.Unmarshal(body, &buf); err != nil {
				fmt.Fprintln(cmd.OutOrStdout(), string(body))
				return nil
			}
			out, _ := json.MarshalIndent(buf, "", "  ")
			fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return nil
		},
	}
}
