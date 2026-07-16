package extension

import (
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func updateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update NAME",
		Short: "Pull the latest image and restart an extension",
		Long:  `Fetch the extension's latest published version from the registry and restart it running that version — an in-place upgrade, not a fresh install.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodPost, "/extensions/"+args[0]+"/update", nil, cmd.Context())
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "update extension "+args[0])
		},
	}
}
