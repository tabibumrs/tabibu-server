package extension

import (
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func listCmd() *cobra.Command {
	var (
		category    string
		enabledOnly bool
		pg          cli.PaginationFlags
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed extensions",
		Long: `List installed extensions, optionally filtering by category or enabled status.

Filters:
  --category   exact match against the extension's category
  --enabled    show only extensions currently enabled

Results are paginated (20 per page by default). Use --page/--per-page to
move through the list, and --sort/--order to change how it's ordered
(name is the only sortable field today).

Examples:
  tabibu extension list
  tabibu extension list --category billing --enabled
  tabibu extension list --sort name --order desc --page 2

Add --extract data to print only the rows, or --extract options.meta to
just check pagination state — see 'tabibu --help' for the full flag.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}

			v := pg.Values()
			if category != "" {
				v.Set("category", category)
			}
			if enabledOnly {
				v.Set("enabled", "true")
			}
			path := cli.WithQuery("/extensions", v)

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
	cli.AddPaginationFlags(cmd, &pg, ": name")

	return cmd
}
