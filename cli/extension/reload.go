package extension

import (
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func reloadCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reload <name>",
		Short: "Request a graceful reload of a running extension",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodPost, "/extensions/"+args[0]+"/reload", nil, cmd.Context())
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "reload extension "+args[0])
		},
	}
}
