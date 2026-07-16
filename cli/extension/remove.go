package extension

import (
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove NAME",
		Short: "Unregister an extension",
		Long:  `Stop and unregister an extension. Does not delete any local package file — only the server's record of it and its running process.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodDelete, "/extensions/"+args[0], nil, cmd.Context())
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "remove extension "+args[0])
		},
	}
}
