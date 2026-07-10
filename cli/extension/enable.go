package extension

import (
	"net/http"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/spf13/cobra"
)

func enableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "enable <name>",
		Short: "Enable a disabled extension",
		Args:  cobra.ExactArgs(1),
		RunE:  setEnabledRunE(true),
	}
}

func disableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "disable <name>",
		Short: "Disable a running extension",
		Args:  cobra.ExactArgs(1),
		RunE:  setEnabledRunE(false),
	}
}

func startCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start <name>",
		Short: "Alias for enable",
		Args:  cobra.ExactArgs(1),
		RunE:  setEnabledRunE(true),
	}
}

func stopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop <name>",
		Short: "Alias for disable",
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
		return cli.CheckResponse(resp, action+" extension "+args[0])
	}
}
