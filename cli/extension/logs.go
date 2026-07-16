package extension

import (
	"fmt"

	"github.com/spf13/cobra"
)

func logsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logs NAME",
		Short: "Stream extension logs (requires WebSocket proxy)",
		Long: `Not yet implemented — log streaming needs a WebSocket proxy that doesn't
exist yet. Running this today just prints a pointer to the extension's
own logs/ directory instead of streaming anything.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.ErrOrStderr(), "TODO: log streaming via WebSocket proxy not yet implemented")
			fmt.Fprintln(cmd.ErrOrStderr(), "Until then, check the logs/ directory inside the running container.")
			return nil
		},
	}
}
