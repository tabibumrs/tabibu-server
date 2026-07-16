package extension

import (
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func reloadCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reload NAME",
		Short: "Request a graceful reload of a running extension",
		Long:  `Ask a running extension to reload without a full stop/start cycle — useful after a config change (see extension set) that the extension can pick up live.`,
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
			return cli.CheckResponse(cmd, resp, "reload extension "+args[0])
		},
	}
}
