package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/spf13/cobra"
)

// RunFn is the signature of cmd/server.Run, injected so this package has no
// import of cmd/ — the dependency runs one way (cmd → cli/server).
type RunFn func(ctx context.Context, cfg *config.Config, ready chan struct{}) error

// Cmd returns the `tabibu server` subtree.
func Cmd(runFn RunFn, cfgFn func() *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Manage the Tabibu HTTP server",
		Long: `Manage the Tabibu HTTP server.

start runs the server in the current process (foreground). status/stop/
restart all talk to an already-running server over its HTTP API — locally
by default, or against a remote server via --server/--api-key.`,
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
	var extDevDirs []string

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start the Tabibu HTTP server",
		Long: `Start the Tabibu HTTP server in the current process (foreground — use your
process manager/systemd/Docker restart policy for daemonization, not a
flag here).

Configuration comes from tabibu.toml (see tabibu config init), resolved
via --config or the current directory. If the server panics, it's
automatically restarted in place after a 5-second backoff rather than
exiting — a normal startup/runtime error (e.g. a bad DB connection
string) still exits immediately.`,
		Example: `  tabibu server start
  tabibu server start --ext-dev-dir ../my-extension`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg := cfgFn()
			// Merge --ext-dev-dir flag values into config so extension.New()
			// sees them during module initialisation.
			if len(extDevDirs) > 0 {
				cfg.Extension.DevPaths = append(cfg.Extension.DevPaths, extDevDirs...)
			}
			for {
				// A fresh channel per attempt: cmd/server.go's Run() closes
				// the channel it's given unconditionally on every successful
				// start. Reusing one channel across retries would mean a
				// panic occurring *after* a successful start (i.e. after its
				// close) crashes the whole process on the retry's second
				// close — exactly defeating this loop's reason to exist.
				ready := make(chan struct{})
				stopSpinner := cli.StartSpinner("Starting server...")
				go func() {
					select {
					case <-ready:
						stopSpinner()
						logger.Success("Server started on port " + cfg.Server.Port)
					case <-cmd.Context().Done():
						stopSpinner(false) // cancelled before the server reported ready
					}
				}()

				err := safeRun(cmd.Context(), cfg, ready, runFn)
				if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return nil
				}
				var pe *panicErr
				if !errors.As(err, &pe) {
					return err // normal startup/runtime error — propagate and exit
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "critical: server panic — restarting in 5s\n%v\n", pe)
				select {
				case <-cmd.Context().Done():
					return nil
				case <-time.After(5 * time.Second):
				}
			}
		},
	}
	cmd.Flags().StringArrayVar(&extDevDirs, "ext-dev-dir", nil, "local extension directory to auto-register (repeatable)")
	return cmd
}

type panicErr struct {
	cause interface{}
	stack []byte
}

func (e *panicErr) Error() string {
	return fmt.Sprintf("panic: %v\n%s", e.cause, e.stack)
}

func safeRun(ctx context.Context, cfg *config.Config, ready chan struct{}, fn RunFn) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &panicErr{cause: r, stack: debug.Stack()}
		}
	}()
	return fn(ctx, cfg, ready)
}

func statusCmd(localCfg func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check if a Tabibu server is responding",
		Long: `Check the health of a Tabibu server via its GET /health endpoint.

Without --server, checks the server configured in tabibu.toml (local mode).
With --server, checks a named or ad-hoc remote server instead. Prints a
single ✓/✗ line with the resolved URL and reported status — never returns
a non-nil error just because the server is unreachable, so this is safe
to use in a polling loop.`,
		Example: `  tabibu server status
  tabibu server status --server https://tabibu.hospital.org
  tabibu server status --server production  # named in ~/.tabibu-cli.toml`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c := localCfg()
			localURL := fmt.Sprintf("http://localhost:%s", c.Server.Port)
			client, err := cli.ResolveRemoteClient(cmd, localURL)
			if err != nil {
				return err
			}

			stopSpinner := cli.StartSpinner("Checking server health...")
			req, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, client.BaseURL+"/health", nil)
			if err != nil {
				stopSpinner(false)
				return fmt.Errorf("server status: %w", err)
			}
			httpclient := &http.Client{Timeout: 30 * time.Second}
			resp, err := httpclient.Do(req)
			stopSpinner(err == nil) // ✓ if reachable, ✗ if not — stop before printing either outcome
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
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s  [%s]\n", tag, client.BaseURL, status)
			return nil
		},
	}
}

func stopCmd(localCfg func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Gracefully stop a running Tabibu server",
		Long: `Send a graceful shutdown signal via the server's API — the server drains
in-flight requests before exiting, same as SIGTERM.
Requires an API key (--api-key or configured in ~/.tabibu-cli.toml).`,
		Example: `  tabibu server stop --api-key sk_...
  tabibu server stop --server production`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c := localCfg()
			client, err := cli.ResolveRemoteClient(cmd, fmt.Sprintf("http://localhost:%s", c.Server.Port))
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("server stop requires an API key — use --api-key or configure one in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodPost, "/server/stop", nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("server stop: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "stop signal sent")
		},
	}
}

func restartCmd(localCfg func() *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "restart",
		Short: "Restart a running Tabibu server in-place (re-reads config)",
		Long: `Send a restart signal via the server's API.
The server re-execs itself in-place (same PID, fresh config, connections
dropped — any in-flight request is cut off, unlike stop's graceful drain).
Requires an API key.`,
		Example: `  tabibu server restart --api-key sk_...
  tabibu server restart --server production`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c := localCfg()
			client, err := cli.ResolveRemoteClient(cmd, fmt.Sprintf("http://localhost:%s", c.Server.Port))
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("server restart requires an API key — use --api-key or configure one in ~/.tabibu-cli.toml")
			}
			resp, err := client.Do(http.MethodPost, "/server/restart", nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("server restart: %w", err)
			}
			defer resp.Body.Close()
			return cli.CheckResponse(cmd, resp, "restart signal sent")
		},
	}
}
