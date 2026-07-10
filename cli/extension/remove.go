package extension

import (
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Unregister an extension",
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
			return cli.CheckResponse(resp, "remove extension "+args[0])
		},
	}
}
