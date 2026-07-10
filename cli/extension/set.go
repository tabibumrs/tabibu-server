package extension

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func setCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <name> <key=value>...",
		Short: "Update extension config key(s)",
		Args:  cobra.MinimumNArgs(2),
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
			return cli.CheckResponse(resp, "set config for "+name)
		},
	}
}
