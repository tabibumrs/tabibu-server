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
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"golang.org/x/term"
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

func ResolveConfigPath(cfgFile *string) string {
	if cfgFile != nil && *cfgFile != "" {
		return *cfgFile
	}
	return "tabibu.toml"
}

// ResolveConfigPathWithDir determines where to write tabibu.toml.
func ResolveConfigPathWithDir(cfgFile *string, dir string) string {
	if dir != "" {
		return strings.TrimRight(dir, "/") + "/tabibu.toml"
	}
	if cfgFile != nil && *cfgFile != "" {
		return *cfgFile
	}
	return "tabibu.toml"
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

// Do sends a request to the server's /v1/api/... prefix. timeout is
// optional and defaults to 30s (the prior hardcoded value) — pass a longer
// override for calls expected to take a while (e.g. large seed batches).
func (c *APIClient) Do(method, path string, body any, ctx context.Context, timeout ...time.Duration) (*http.Response, error) {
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

	t := 30 * time.Second
	if len(timeout) > 0 {
		t = timeout[0]
	}

	stopSpinner := StartSpinner()
	client := &http.Client{Timeout: t}
	resp, err := client.Do(req)
	stopSpinner(err == nil)

	if err != nil {
		return nil, fmt.Errorf("cli: request %s %s: %w", method, path, err)
	}
	return resp, nil
}

// PaginationFlags holds the page/per_page/sort/order flags shared by every
// list-style command — mirrors the server's pkg/listquery.Params. Zero
// values (unset flags) are omitted from Values() so the server applies its
// own defaults (page 1, 20 per page) rather than the CLI silently sending 0s.
type PaginationFlags struct {
	Page    int
	PerPage int
	Sort    string
	Order   string
}

// AddPaginationFlags registers --page, --per-page, --sort, and --order on
// cmd. sortHelp should name the endpoint's valid --sort values (from its
// response's options.sort_fields) since the server rejects an unknown one.
func AddPaginationFlags(cmd *cobra.Command, f *PaginationFlags, sortHelp string) {
	cmd.Flags().IntVar(&f.Page, "page", 0, "page number (server default: 1)")
	cmd.Flags().IntVar(&f.PerPage, "per-page", 0, "results per page (server default: 20, max: 100)")
	cmd.Flags().StringVar(&f.Sort, "sort", "", "sort field"+sortHelp)
	cmd.Flags().StringVar(&f.Order, "order", "", "sort order: asc or desc (server default varies by endpoint)")
}

// Values returns the set pagination flags as url.Values entries.
func (f PaginationFlags) Values() url.Values {
	v := url.Values{}
	if f.Page > 0 {
		v.Set("page", strconv.Itoa(f.Page))
	}
	if f.PerPage > 0 {
		v.Set("per_page", strconv.Itoa(f.PerPage))
	}
	if f.Sort != "" {
		v.Set("sort", f.Sort)
	}
	if f.Order != "" {
		v.Set("order", f.Order)
	}
	return v
}

// WithQuery appends v as a "?..."-encoded query string to path, properly
// escaping every value — replaces the ad hoc, unescaped `path += "?" + x`
// string concatenation list commands used before this helper existed.
// Returns path unchanged if v is empty.
func WithQuery(path string, v url.Values) string {
	if len(v) == 0 {
		return path
	}
	return path + "?" + v.Encode()
}

// spinnerVerbThreshold is how long a spinner must have been running before
// it starts cycling through defaultSpinnerVerbs — short operations never see
// them, only ones that are genuinely taking a while.
const spinnerVerbThreshold = 10 * time.Second

// spinnerVerbInterval is how often the displayed verb changes once past
// spinnerVerbThreshold.
const spinnerVerbInterval = 5 * time.Second

// defaultSpinnerVerbs replace the spinner's static text past
// spinnerVerbThreshold. Kept generic since StartSpinner wraps all kinds of
// requests, not one specific operation.
var defaultSpinnerVerbs = []string{
	"Still working",
	"Hang tight",
	"This is taking a while",
	"Waiting on a response",
	"Sit tight",
	"Working on it",
	"Almost there",
	"Won't be much longer",
}

// StartSpinner starts a Braille spinner on stderr; returns a stop function
// (optional success bool, default true) that prints "✓"/"✗", blocks until
// the spinner clears, and is safe to call more than once. No-ops when
// stderr isn't a TTY. Past spinnerVerbThreshold it drops the caller's text
// and cycles defaultSpinnerVerbs instead, since static text can't cover an
// indefinite wait.
func StartSpinner(text ...string) func(success ...bool) {
	noop := func(...bool) {}
	if !isatty.IsTerminal(os.Stderr.Fd()) {
		return noop
	}

	msg := strings.Join(text, " ")
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

	// Buffered so the stop function never blocks sending, even if the
	// spinner goroutine has already exited from a prior stop call.
	result := make(chan bool, 1)
	var wg sync.WaitGroup

	wg.Go(func() {
		t := time.NewTicker(80 * time.Millisecond)
		defer t.Stop()
		start := time.Now()

		i := 0
		for {
			select {
			case ok := <-result:
				icon := "✓"
				if !ok {
					icon = "✗"
				}
				fmt.Fprintf(os.Stderr, "\r\033[K%s %s\n", icon, msg)
				return

			case <-t.C:
				line := msg
				if elapsed := time.Since(start); elapsed >= spinnerVerbThreshold {
					verbIdx := int((elapsed - spinnerVerbThreshold) / spinnerVerbInterval)
					line = defaultSpinnerVerbs[verbIdx%len(defaultSpinnerVerbs)]
				}
				// \033[K clears the rest of the line before redrawing — once
				// line can change length (static text vs. a cycled verb),
				// a shorter line no longer overwrites every character a
				// longer prior one left behind.
				fmt.Fprintf(os.Stderr, "\r\033[K%s %s", frames[i%len(frames)], line)
				i++
			}
		}
	})

	return func(success ...bool) {
		ok := true
		if len(success) > 0 {
			ok = success[0]
		}
		result <- ok
		wg.Wait()
	}
}

// StartProgress renders a full-terminal-width "Progress: [ NN%] [bar]" line
// on stderr, redrawn in place; label is a static header printed once above
// it. Bar width follows the live terminal width (falls back to 80 cols).
// No-ops when stderr isn't a TTY or total <= 0.
func StartProgress(label string, total int) func(done int) {
	if !isatty.IsTerminal(os.Stderr.Fd()) || total <= 0 {
		return func(int) {}
	}
	fmt.Fprintln(os.Stderr, label)

	return func(done int) {
		if done > total {
			done = total
		}
		percent := done * 100 / total
		prefix := fmt.Sprintf("Progress: [%3d%%] [", percent)
		suffix := "]"

		width, _, err := term.GetSize(int(os.Stderr.Fd()))
		if err != nil || width <= 0 {
			width = 80
		}
		barWidth := width - len(prefix) - len(suffix)
		if barWidth < 10 {
			barWidth = 10
		}
		filled := barWidth * done / total
		if filled > barWidth {
			filled = barWidth
		}
		bar := strings.Repeat("#", filled) + strings.Repeat(".", barWidth-filled)
		line := prefix + bar + suffix

		if done >= total {
			fmt.Fprintf(os.Stderr, "\r\033[K%s\n", line)
		} else {
			fmt.Fprintf(os.Stderr, "\r\033[K%s", line)
		}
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

// PrintJSON writes the response body to cmd's stdout on success, or an error
// extracted from {"error": "..."} on failure.
//
// --extract <key>[,...] prints only those dot-path values instead of the
// full body (never applied to errors). --output <file>.json writes the
// (possibly extracted) body to a file instead of stdout; a non-.json path is
// ignored with a stderr warning, while a valid path that fails to write is a
// real error. --raw with exactly one scalar --extract result prints it bare
// (no quotes/newline) for command substitution; it's a silent no-op for any
// compound/multi-key/absent --extract.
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

	keys, _ := cmd.Root().PersistentFlags().GetStringSlice("extract")
	if len(keys) > 0 {
		extracted, err := extractKeys(body, keys)
		if err != nil {
			return err
		}
		body = extracted
	}

	if raw, _ := cmd.Root().PersistentFlags().GetBool("raw"); raw && len(keys) == 1 {
		var v any
		if err := json.Unmarshal(body, &v); err == nil {
			switch s := v.(type) {
			case string:
				fmt.Fprint(cmd.OutOrStdout(), s)
				return nil
			case float64, bool, nil:
				fmt.Fprint(cmd.OutOrStdout(), string(body))
				return nil
			}
		}
	}

	var buf bytes.Buffer
	if err := json.Indent(&buf, body, "", "  "); err != nil {
		fmt.Fprintln(cmd.OutOrStdout(), string(body))
		return nil
	}

	if outPath, _ := cmd.Root().PersistentFlags().GetString("output"); outPath != "" {
		if isJSONFilename(outPath) {
			if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
				return fmt.Errorf("cli: write --output file %q: %w", outPath, err)
			}
			return nil
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: --output %q does not end in .json — printing to stdout instead\n", outPath)
	}

	fmt.Fprintln(cmd.OutOrStdout(), buf.String())
	return nil
}

// isJSONFilename reports whether path's extension is .json, case-insensitive
// — the only validation --output needs; relative-vs-absolute is handled
// transparently by os.WriteFile (a relative path resolves against the
// process's current working directory).
func isJSONFilename(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".json")
}

// extractKeys pulls each dot-path in keys out of a JSON body: a single key
// returns that value alone, multiple keys return a {"<path>": <value>, ...}
// object. An unresolvable path is a loud error, never a silent omission.
func extractKeys(body []byte, keys []string) ([]byte, error) {
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, fmt.Errorf("cli: --extract: response is not valid JSON: %w", err)
	}

	if len(keys) == 1 {
		v, err := extractPath(root, keys[0])
		if err != nil {
			return nil, err
		}
		return json.Marshal(v)
	}

	out := make(map[string]any, len(keys))
	for _, k := range keys {
		v, err := extractPath(root, k)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return json.Marshal(out)
}

// bracketIndexRe matches one "[N]" array-index suffix within a path segment
// — e.g. the "[0]" in "data[0]" or the two groups in "data[0][1]".
var bracketIndexRe = regexp.MustCompile(`\[(\d+)\]`)

// splitSegment splits a path segment like "data[0][1]" into key "data" and
// indices [0,1]; a bracket-free segment returns unchanged as key with no
// indices, since extractPath treats a bare-numeric key as an array index
// too — keeping the old dot-only form ("data.0.id") working alongside the
// new bracket form ("data[0].id").
func splitSegment(seg string) (key string, indices []int, err error) {
	key = seg
	if i := strings.IndexByte(seg, '['); i >= 0 {
		key = seg[:i]
		bracketPart := seg[i:]
		matches := bracketIndexRe.FindAllStringSubmatch(bracketPart, -1)
		// Anything left after stripping every valid "[N]" group is malformed
		// input (e.g. "data[abc]", "data[0", "data[0]x") — reject it instead
		// of silently ignoring the garbage.
		if len(matches) == 0 || bracketIndexRe.ReplaceAllString(bracketPart, "") != "" {
			return "", nil, fmt.Errorf("malformed array index in %q", seg)
		}
		for _, m := range matches {
			n, _ := strconv.Atoi(m[1]) // regex guarantees \d+, Atoi can't fail
			indices = append(indices, n)
		}
	}
	return key, indices, nil
}

// extractPath walks root through path's dot-separated segments, each an
// object key, a bracketed array index ("data[0]"), or the older bare-numeric
// form ("data.0"). Indices are bounds-checked; an unresolvable segment
// errors out naming exactly what failed.
func extractPath(root any, path string) (any, error) {
	cur := root
	for seg := range strings.SplitSeq(path, ".") {
		key, indices, err := splitSegment(seg)
		if err != nil {
			return nil, fmt.Errorf("--extract %q: %w", path, err)
		}

		if key != "" {
			switch v := cur.(type) {
			case map[string]any:
				next, ok := v[key]
				if !ok {
					return nil, fmt.Errorf("--extract %q: key %q not found", path, key)
				}
				cur = next
			case []any:
				// Bare-numeric key against an array — the pre-bracket-syntax
				// form (--extract data.0.id) still works.
				i, convErr := strconv.Atoi(key)
				if convErr != nil {
					return nil, fmt.Errorf("--extract %q: can't look up key %q — value is an array, not an object", path, key)
				}
				if i < 0 || i >= len(v) {
					return nil, fmt.Errorf("--extract %q: index %d out of bounds for %d-element array", path, i, len(v))
				}
				cur = v[i]
			default:
				return nil, fmt.Errorf("--extract %q: can't descend into %q — not an object or array", path, key)
			}
		}

		for _, idx := range indices {
			arr, ok := cur.([]any)
			if !ok {
				return nil, fmt.Errorf("--extract %q: can't apply index %d in %q — not an array", path, idx, seg)
			}
			if idx < 0 || idx >= len(arr) {
				return nil, fmt.Errorf("--extract %q: index %d out of bounds for %d-element array", path, idx, len(arr))
			}
			cur = arr[idx]
		}
	}
	return cur, nil
}

// DecodeJSON reads resp's body and either unmarshals it into out (2xx) or
// returns an error extracted from the JSON {"error": "..."} body, mirroring
// PrintJSON/CheckResponse's error-extraction convention. out may be nil if
// the caller only cares whether the request succeeded.
func DecodeJSON(resp *http.Response, out any) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("cli: read response body: %w", err)
	}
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
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}

// CheckResponse prints a success line to cmd's stdout or returns an error
// from a JSON body. Routes through cmd.OutOrStdout() (not a bare
// fmt.Printf) so redirection/capture behaves the same as PrintJSON.
func CheckResponse(cmd *cobra.Command, resp *http.Response, action string) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Fprintf(cmd.OutOrStdout(), "OK: %s\n", action)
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
