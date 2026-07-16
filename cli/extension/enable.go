package extension

import (
	"net/http"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func enableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "enable NAME",
		Short: "Enable a disabled extension",
		Long:  `Set is_enabled = true and start the extension's process. Same effect as start.`,
		Args:  cobra.ExactArgs(1),
		RunE:  setEnabledRunE(true),
	}
}

func disableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "disable NAME",
		Short: "Disable a running extension",
		Long:  `Set is_enabled = false and stop the extension's process. Same effect as stop. The extension stays installed and can be re-enabled later.`,
		Args:  cobra.ExactArgs(1),
		RunE:  setEnabledRunE(false),
	}
}

func startCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start NAME",
		Short: "Alias for enable",
		Long:  `Identical to enable — provided as the more intuitive verb when the extension is already installed and you just want it running again.`,
		Args:  cobra.ExactArgs(1),
		RunE:  setEnabledRunE(true),
	}
}

func stopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop NAME",
		Short: "Alias for disable",
		Long:  `Identical to disable — provided as the more intuitive verb for temporarily halting a running extension without uninstalling it.`,
		Args:  cobra.ExactArgs(1),
		RunE:  setEnabledRunE(false),
	}
}

func setEnabledRunE(enabled bool) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		client, err := cli.ResolveRemoteClient(cmd)
		if err != nil {
			return err
		}
		resp, err := client.Do(http.MethodPut, "/extensions/"+args[0]+"/enabled", map[string]bool{"enabled": enabled}, cmd.Context())
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		action := "enabled"
		if !enabled {
			action = "disabled"
		}
		return cli.CheckResponse(cmd, resp, action+" extension "+args[0])
	}
}
