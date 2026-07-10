package extension

import (
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func listCmd() *cobra.Command {
	var (
		category    string
		enabledOnly bool
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed extensions",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}

			path := "/extensions"
			if category != "" {
				path += "?category=" + category
			}
			if enabledOnly {
				if category != "" {
					path += "&enabled=true"
				} else {
					path += "?enabled=true"
				}
			}

			resp, err := client.Do(http.MethodGet, path, nil, cmd.Context())
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}

	cmd.Flags().StringVar(&category, "category", "", "Filter by category")
	cmd.Flags().BoolVar(&enabledOnly, "enabled", false, "Show only enabled extensions")

	return cmd
}
