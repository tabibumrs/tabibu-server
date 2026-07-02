package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/spf13/cobra"
)

// RunFn is the signature of cmd/server.Run, injected so this package has no
// import of cmd/ — the dependency runs one way (cmd → cli/server).
type RunFn func(ctx context.Context, cfg *config.Config) error

// Cmd returns the `tabibu server` subtree.
func Cmd(runFn RunFn, cfgFn func() *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Manage the Tabibu HTTP server",
	}
	cmd.AddCommand(
		startCmd(runFn, cfgFn),
		statusCmd(cfgFn),
		stopCmd(cfgFn),
		restartCmd(cfgFn),
	)
	return cmd
}

func startCmd(runFn RunFn, cfgFn func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the Tabibu HTTP server",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runFn(cmd.Context(), cfgFn())
		},
	}
}

func statusCmd(localCfg func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check if a Tabibu server is responding",
		Long: `Check the health of a Tabibu server.

Without --server, checks the server configured in tabibu.toml (local mode).
With --server, checks a named or ad-hoc remote server:

  tabibu server status --server https://tabibu.hospital.org
  tabibu server status --server production  # named in ~/.tabibu-cli.toml`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c := localCfg()
			localURL := fmt.Sprintf("http://localhost:%s", c.Server.Port)
			client, err := cli.ResolveRemoteClient(cmd, localURL)
			if err != nil {
				return err
			}

			httpClient := &http.Client{Timeout: 5 * time.Second}
			resp, err := httpClient.Get(client.BaseURL + "/health")
			if err != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "✗  %s  unreachable (%v)\n", client.BaseURL, err)
				return nil
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)
			var payload map[string]string
			_ = json.Unmarshal(body, &payload)
			status := payload["status"]
			if status == "" {
				status = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
			tag := "✓"
			if resp.StatusCode != http.StatusOK {
				tag = "✗"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  %s  [%s]\n", tag, client.BaseURL, status)
			return nil
		},
	}
}

func stopCmd(localCfg func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Gracefully stop a running Tabibu server",
		Long: `Send a graceful shutdown signal via the server's API.
Requires an API key (--api-key or configured in ~/.tabibu-cli.toml).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c := localCfg()
			client, err := cli.ResolveRemoteClient(cmd, fmt.Sprintf("http://localhost:%s", c.Server.Port))
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("server stop requires an API key — use --api-key or configure one in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodPost, "/server/stop", nil)
			if err != nil {
				return fmt.Errorf("server stop: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "stop signal sent")
		},
	}
}

func restartCmd(localCfg func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "restart",
		Short: "Restart a running Tabibu server in-place (re-reads config)",
		Long: `Send a restart signal via the server's API.
The server re-execs itself in-place (same PID, fresh config, connections dropped).
Requires an API key.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c := localCfg()
			client, err := cli.ResolveRemoteClient(cmd, fmt.Sprintf("http://localhost:%s", c.Server.Port))
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("server restart requires an API key — use --api-key or configure one in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodPost, "/server/restart", nil)
			if err != nil {
				return fmt.Errorf("server restart: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(resp, "restart signal sent")
		},
	}
}
