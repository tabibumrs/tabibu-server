package apikey

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	clidb "github.com/Nexus-Labs-254/Tabibu-Server/cli/db"
	serverconfig "github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

// Cmd returns the `tabibu api-key` subtree.
func Cmd(cfgFile *string, cfgFn func() *serverconfig.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api-key",
		Short: "Manage CLI/SDK API keys",
	}
	cmd.AddCommand(
		createCmd(cfgFile, cfgFn),
		listCmd(cfgFile),
		revokeCmd(cfgFile),
	)
	return cmd
}

func createCmd(cfgFile *string, cfgFn func() *serverconfig.Config) *cobra.Command {
	var label string
	var dbURLFlag string
	c := &cobra.Command{
		Use:   "create",
		Short: "Generate a new API key and add it to tabibu.toml",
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

			if err := appendAPIKey(cfgFile, entry); err != nil {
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

func listCmd(cfgFile *string) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all API keys (prefix + label only, never the full key)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := resolveConfigPath(cfgFile)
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

func revokeCmd(cfgFile *string) *cobra.Command {
	return &cobra.Command{
		Use:   "revoke <key-prefix>",
		Short: "Remove an API key from tabibu.toml",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			prefix := args[0]
			path := resolveConfigPath(cfgFile)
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
	path := resolveConfigPath(cfgFile)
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

func resolveConfigPath(cfgFile *string) string {
	if cfgFile != nil && *cfgFile != "" {
		return *cfgFile
	}
	return "tabibu.toml"
}
