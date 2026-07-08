package extension

import (
	"fmt"

	"github.com/spf13/cobra"
)

func logsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logs <name>",
		Short: "Stream extension logs (requires WebSocket proxy)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.ErrOrStderr(), "TODO: log streaming via WebSocket proxy not yet implemented")
			fmt.Fprintln(cmd.ErrOrStderr(), "Until then, check the logs/ directory inside the running container.")
			return nil
		},
	}
}
