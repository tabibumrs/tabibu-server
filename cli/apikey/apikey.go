package apikey

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	cli "github.com/tabibumrs/tabibu-server/cli"
	clidb "github.com/tabibumrs/tabibu-server/cli/db"
	serverconfig "github.com/tabibumrs/tabibu-server/config"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu api-key` subtree.
func Cmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api-key",
		Short: "Manage CLI/SDK API keys",
		Long: `Manage API keys stored in tabibu.toml — the credential used by CLI/SDK
callers on the server's /v1/api/... prefix (distinct from the JWT/cookie
auth used by app clients). All three subcommands read/write tabibu.toml
directly; none require the server to be running.

Rotation has no built-in overlap window: create the new key, switch every
caller over, confirm they all work, only then revoke the old one.`,
	}
	cmd.AddCommand(
		createCmd(cfgFn),
		listCmd(cfgFn),
		revokeCmd(cfgFn),
	)
	return cmd
}

func createCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var label string
	var dbURLFlag string
	c := &cobra.Command{
		Use:   "create",
		Short: "Generate a new API key and add it to tabibu.toml",
		Long: `Generate a new sk_-prefixed API key, append it to tabibu.toml, and print
it once — it is never shown again, so store it immediately.

Also idempotently bootstraps the four rows every Tabibu instance needs
(Administration role/department, system person/user — same as
tabibu db bootstrap) if a database URL is resolvable, so this is safe to
use as the very first command on a fresh install.`,
		Example: `  tabibu api-key create --label "admin-setup"
  tabibu api-key create --label ci --db-url postgres://localhost:5432/tabibu`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dbURL := dbURLFlag
			if dbURL == "" {
				dbURL = cfgFn().DB.URL
			}
			if dbURL == "" {
				fmt.Fprintln(cmd.OutOrStdout(), "⚠  DB_URL not set — skipping system bootstrap.")
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "Bootstrapping system prerequisites...")
				if err := clidb.EnsureBootstrap(dbURL, cmd.OutOrStdout()); err != nil {
					return fmt.Errorf("api-key create: bootstrap: %w", err)
				}
			}

			raw := make([]byte, 32)
			if _, err := rand.Read(raw); err != nil {
				return fmt.Errorf("api-key create: generate random bytes: %w", err)
			}
			key := "sk_" + hex.EncodeToString(raw)

			entry := serverconfig.APIKeyEntry{
				Key:       key,
				Label:     label,
				CreatedAt: time.Now().UTC().Format(time.RFC3339),
			}

			if err := appendAPIKey(&cfgFn().ConfigFilePath, entry); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "API key created. Store it safely — it will not be shown again here.")
			fmt.Fprintf(cmd.OutOrStdout(), "\nKey:   %s\nLabel: %s\n\n", key, label)
			fmt.Fprintln(cmd.OutOrStdout(), "It has been saved to tabibu.toml. Ensure the file has mode 600.")
			return nil
		},
	}
	c.Flags().StringVar(&label, "label", "", "human-readable description for this key")
	c.Flags().StringVar(&dbURLFlag, "db-url", "", "Postgres DSN (overrides config)")
	return c
}

func listCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all API keys (prefix + label only, never the full key)",
		Long: `List every API key in tabibu.toml as a prefix + label + creation time table.
The full key is never stored anywhere retrievable after creation — only
enough of the prefix to identify which key is which, e.g. when deciding
what to pass to revoke.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := cli.ResolveConfigPath(&cfgFn().ConfigFilePath)
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("api-key list: read %s: %w", path, err)
			}
			var doc struct {
				APIKeys []serverconfig.APIKeyEntry `toml:"api_keys"`
			}
			if err := toml.Unmarshal(data, &doc); err != nil {
				return fmt.Errorf("api-key list: parse %s: %w", path, err)
			}
			if len(doc.APIKeys) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No API keys configured.")
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), "PREFIX           LABEL                CREATED")
			fmt.Fprintln(cmd.OutOrStdout(), "───────────────────────────────────────────────────")
			for _, k := range doc.APIKeys {
				prefix := k.Key
				if len(prefix) > 12 {
					prefix = prefix[:12] + "..."
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%-16s %-20s %s\n", prefix, k.Label, k.CreatedAt)
			}
			return nil
		},
	}
}

func revokeCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "revoke KEY-PREFIX",
		Short: "Remove an API key from tabibu.toml",
		Long: `Remove every key in tabibu.toml whose value starts with KEY-PREFIX. Takes
effect on the very next request — no server restart needed. Revoking a key
before every caller has switched to a replacement causes an outage for
whichever caller hasn't switched yet.`,
		Args: cobra.ExactArgs(1),
		Example: `  tabibu api-key list              # find the prefix to revoke
  tabibu api-key revoke sk_a1b2c3`,
		RunE: func(cmd *cobra.Command, args []string) error {
			prefix := args[0]
			path := cli.ResolveConfigPath(&cfgFn().ConfigFilePath)
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("api-key revoke: read %s: %w", path, err)
			}
			var doc map[string]interface{}
			if err := toml.Unmarshal(data, &doc); err != nil {
				return fmt.Errorf("api-key revoke: parse %s: %w", path, err)
			}

			existing, _ := doc["api_keys"].([]interface{})
			var kept []interface{}
			removed := 0
			for _, raw := range existing {
				entry, ok := raw.(map[string]interface{})
				if !ok {
					kept = append(kept, raw)
					continue
				}
				keyVal, _ := entry["key"].(string)
				if len(keyVal) >= len(prefix) && keyVal[:len(prefix)] == prefix {
					removed++
				} else {
					kept = append(kept, raw)
				}
			}
			if removed == 0 {
				return fmt.Errorf("no key found with prefix %q", prefix)
			}
			doc["api_keys"] = kept
			out, err := toml.Marshal(doc)
			if err != nil {
				return fmt.Errorf("api-key revoke: marshal: %w", err)
			}
			if err := os.WriteFile(path, out, 0600); err != nil {
				return fmt.Errorf("api-key revoke: write %s: %w", path, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Revoked %d key(s) matching prefix %q from %s\n", removed, prefix, path)
			return nil
		},
	}
}

func appendAPIKey(cfgFile *string, entry serverconfig.APIKeyEntry) error {
	path := cli.ResolveConfigPath(cfgFile)
	var doc map[string]interface{}
	if data, err := os.ReadFile(path); err == nil {
		_ = toml.Unmarshal(data, &doc)
	}
	if doc == nil {
		doc = make(map[string]interface{})
	}
	existing, _ := doc["api_keys"].([]interface{})
	existing = append(existing, map[string]interface{}{
		"key":        entry.Key,
		"label":      entry.Label,
		"created_at": entry.CreatedAt,
	})
	doc["api_keys"] = existing
	out, err := toml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("api-key create: marshal config: %w", err)
	}
	return os.WriteFile(path, out, 0600)
}
