package extension

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func setCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set NAME KEY=VALUE...",
		Short: "Update extension config key(s)",
		Long: `Update one or more config keys for an installed extension. Every value is
sent as a string — the extension is responsible for parsing anything else
(numbers, booleans) from its own config. Values already applied take
effect on the extension's next reload/restart, not necessarily instantly
— use extension reload afterward if it doesn't pick the change up live.`,
		Example: `  tabibu extension set mpesa-payments api_key=sk_live_... timeout=30`,
		Args:    cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			cfg := make(map[string]string)
			for _, pair := range args[1:] {
				k, v, ok := strings.Cut(pair, "=")
				if !ok {
					return fmt.Errorf("invalid key=value pair: %q", pair)
				}
				cfg[k] = v
			}

			raw, err := json.Marshal(cfg)
			if err != nil {
				return err
			}

			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodPut, "/extensions/"+name+"/config", json.RawMessage(raw), cmd.Context())
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "set config for "+name)
		},
	}
}
