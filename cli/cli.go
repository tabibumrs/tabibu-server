// Package cli contains shared infrastructure for all Tabibu CLI sub-packages.
// Sub-packages (cli/server, cli/config, cli/admin, cli/db, etc.) import this
// package for shared types and helpers. cmd/cmd.go owns the Cobra root command
// and composes those sub-packages; cli/ itself never imports cmd/.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

// CLIConfig is the per-machine CLI config file (~/.tabibu-cli.toml).
// It stores named remote servers so the user doesn't need to pass
// --server and --api-key on every invocation.
type CLIConfig struct {
	Default string               `toml:"default"`
	Servers map[string]CLIServer `toml:"servers"`
}

type CLIServer struct {
	URL    string `toml:"url"`
	APIKey string `toml:"api_key"`
}

func cliConfigPath() string {
	home, _ := os.UserHomeDir()
	return home + "/.tabibu-cli.toml"
}

// LoadCLIConfig reads ~/.tabibu-cli.toml. Missing file is not an error —
// it just means the user is operating in local-only mode.
func LoadCLIConfig() (CLIConfig, error) {
	var cfg CLIConfig
	data, err := os.ReadFile(cliConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	return cfg, toml.Unmarshal(data, &cfg)
}

// DefaultCLITOML returns the starter content for `tabibu config init-cli`.
func DefaultCLITOML() string {
	return `# ~/.tabibu-cli.toml — Tabibu CLI connection config
# Use ` + "`tabibu --server <name>`" + ` to select a server.

default = "local"

[servers.local]
url     = "http://localhost:8080"
api_key = ""

# [servers.production]
# url     = "https://tabibu.hospital.org"
# api_key = "sk_live_..."
`
}

// APIClient performs a single API-key-authenticated request against the
// server's /v1/api/... prefix. Used by CLI commands in remote mode.
type APIClient struct {
	BaseURL string
	APIKey  string
}

func (c *APIClient) Do(method, path string, body any, ctx context.Context) (*http.Response, error) {
	var buf *bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("cli: marshal request body: %w", err)
		}
		buf = bytes.NewBuffer(b)
	}

	var req *http.Request
	var err error
	if buf != nil {
		req, err = http.NewRequestWithContext(ctx, method, c.BaseURL+"/v1/api"+path, buf)
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
	} else {
		req, err = http.NewRequestWithContext(ctx, method, c.BaseURL+"/v1/api"+path, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("cli: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	stopSpinner := StartSpinner()
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	stopSpinner()

	if err != nil {
		return nil, fmt.Errorf("cli: request %s %s: %w", method, path, err)
	}
	return resp, nil
}

// StartSpinner starts a Braille spinner on stderr and returns a stop function.
// The stop function blocks until the spinner goroutine has cleared the line.
// No-ops when stderr is not a TTY (e.g. piped output, CI).
func StartSpinner(text ...string) func() {
	if !isatty.IsTerminal(os.Stderr.Fd()) {
		return func() {}
	}

	msg := strings.Join(text, " ")
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

	done := make(chan struct{})
	var wg sync.WaitGroup

	wg.Go(func() {
		t := time.NewTicker(80 * time.Millisecond)
		defer t.Stop()

		i := 0
		for {
			select {
			case <-done:
				fmt.Fprintf(os.Stderr, "\r\033[K✓ %s\n", msg)
				return

			case <-t.C:
				fmt.Fprintf(os.Stderr, "\r%s %s", frames[i%len(frames)], msg)
				i++
			}
		}
	})

	return func() {
		close(done)
		wg.Wait()
	}
}

// ResolveRemoteClient builds an APIClient for the target server using, in order:
//  1. --server / --api-key flags (flag value can be a URL or a named server from ~/.tabibu-cli.toml)
//  2. The default server entry in ~/.tabibu-cli.toml
//  3. The optional fallbackURL (e.g. http://localhost:8080 for local-only commands)
//
// An error is returned only if none of the above resolves to a usable URL.
func ResolveRemoteClient(cmd *cobra.Command, fallbackURL ...string) (*APIClient, error) {
	root := cmd.Root()
	serverFlag, _ := root.PersistentFlags().GetString("server")
	apiKeyFlag, _ := root.PersistentFlags().GetString("api-key")

	url := serverFlag
	key := apiKeyFlag

	// --server is a named entry, not a URL — look it up in the CLI config.
	if url != "" && !IsURL(url) {
		cliCfg, err := LoadCLIConfig()
		if err != nil {
			return nil, fmt.Errorf("resolve server: read ~/.tabibu-cli.toml: %w", err)
		}
		s, ok := cliCfg.Servers[url]
		if !ok {
			return nil, fmt.Errorf("unknown server name %q — check ~/.tabibu-cli.toml", url)
		}
		url = s.URL
		if key == "" {
			key = s.APIKey
		}
	}

	// No --server flag — try the default entry in ~/.tabibu-cli.toml.
	if url == "" {
		cliCfg, err := LoadCLIConfig()
		if err != nil {
			return nil, fmt.Errorf("resolve server: read ~/.tabibu-cli.toml: %w", err)
		}
		if cliCfg.Default != "" {
			if s, ok := cliCfg.Servers[cliCfg.Default]; ok {
				url = s.URL
				if key == "" {
					key = s.APIKey
				}
			}
		}
	}

	// Still no URL — use the caller-supplied fallback if any.
	if url == "" && len(fallbackURL) > 0 && fallbackURL[0] != "" {
		url = fallbackURL[0]
	}

	if url == "" {
		return nil, fmt.Errorf("no server configured — run `tabibu config init-cli` and set a default server, or pass --server and --api-key")
	}

	return &APIClient{BaseURL: url, APIKey: key}, nil
}

// IsURL returns true if s begins with http or https.
func IsURL(s string) bool {
	return len(s) >= 7 && (s[:7] == "http://" || (len(s) >= 8 && s[:8] == "https://"))
}

// PrintJSON writes the response body to cmd's stdout on success, or returns
// an error extracted from the JSON {"error": "..."} body on failure.
// Use this for CLI commands that need to display the returned resource.
func PrintJSON(cmd *cobra.Command, resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		if e.Error != "" {
			return fmt.Errorf("request failed (%d): %s", resp.StatusCode, e.Error)
		}
		return fmt.Errorf("request failed (%d)", resp.StatusCode)
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, body, "", "  "); err != nil {
		fmt.Fprintln(cmd.OutOrStdout(), string(body))
		return nil
	}
	fmt.Fprintln(cmd.OutOrStdout(), buf.String())
	return nil
}

// CheckResponse prints a success line or returns an error from a JSON body.
func CheckResponse(resp *http.Response, action string) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Printf("OK: %s\n", action)
		return nil
	}
	body, _ := io.ReadAll(resp.Body)
	var e struct{ Error string }
	_ = json.Unmarshal(body, &e)
	if e.Error != "" {
		return fmt.Errorf("%s failed (%d): %s", action, resp.StatusCode, e.Error)
	}
	return fmt.Errorf("%s failed (%d)", action, resp.StatusCode)
}
