package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/tabibumrs/tabibu-server/cli"
	serverconfig "github.com/tabibumrs/tabibu-server/config"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Cmd returns the `tabibu config` subtree.
func Cmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage Tabibu cli and server configuration",
		Long: `Manage Tabibu configuration files — two distinct ones:

  tabibu.toml         the server's own config (database URL, ports, provider
                       settings, ...). init/get/set/validate all operate on
                       this file.
  ~/.tabibu-cli.toml   this CLI's own config (named remote servers + their
                       API keys, so you don't need --server/--api-key on
                       every invocation). init-cli writes this one.

Every subcommand here reads/writes local files directly — none of them
call a running server.`,
	}
	cmd.AddCommand(
		initCmd(cfgFn),
		initCLICmd(),
		getCmd(),
		setCmd(cfgFn),
		validateCmd(cfgFn),
	)
	return cmd
}

func initCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var force bool
	var dir string
	c := &cobra.Command{
		Use:   "init",
		Short: "Generate a starter tabibu.toml",
		Long: `Generate a starter tabibu.toml with commented defaults.

Path resolution (first wins):
  1. --config (the global flag) — explicit file path
  2. --dir                      — writes tabibu.toml inside the given directory
  3. (default)                  — ./tabibu.toml in the current working directory

Refuses to overwrite an existing file unless --force is also given.`,
		Example: `  tabibu config init                    # ./tabibu.toml
  tabibu config init --dir /etc/tabibu  # /etc/tabibu/tabibu.toml (Docker volume)
  tabibu --config /opt/tabibu.toml config init`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := cli.ResolveConfigPathWithDir(&cfgFn().ConfigFilePath, dir)
			if _, err := os.Stat(path); err == nil && !force {
				return fmt.Errorf("%s already exists; use --force to overwrite", path)
			}
			if dir != "" {
				if err := os.MkdirAll(dir, 0755); err != nil {
					return fmt.Errorf("config init: create directory %s: %w", dir, err)
				}
			}
			if err := os.WriteFile(path, []byte(serverconfig.DefaultTOML()), 0600); err != nil {
				return fmt.Errorf("config init: write %s: %w", path, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created %s (mode 600)\n", path)
			return nil
		},
	}
	c.Flags().BoolVar(&force, "force", false, "overwrite existing file")
	c.Flags().StringVar(&dir, "dir", "", "directory to write tabibu.toml into (created if absent)")
	return c
}

func initCLICmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init-cli",
		Short: "Generate a starter ~/.tabibu-cli.toml",
		Long: `Generate a starter ~/.tabibu-cli.toml (mode 600) — the CLI's own config,
distinct from the server's tabibu.toml. Stores named remote servers (URL +
API key) so later commands can use --server production instead of passing
the full URL and key every time. Refuses to overwrite an existing file.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cliCfg, _ := cli.LoadCLIConfig()
			_ = cliCfg
			home, _ := os.UserHomeDir()
			path := home + "/.tabibu-cli.toml"
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%s already exists", path)
			}
			if err := os.WriteFile(path, []byte(cli.DefaultCLITOML()), 0600); err != nil {
				return fmt.Errorf("config init-cli: write %s: %w", path, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created %s (mode 600)\n", path)
			return nil
		},
	}
}

func getCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get [key]",
		Short: "Print a config value (or all values if no key is given; secrets masked)",
		Long: `Print one value from tabibu.toml, or the whole file, as parsed by the
running config loader (env var overrides already applied).

key is a dotted section.field path, e.g. server.port or database.url.
Secret-shaped keys (jwt_secret, api_key, url, and similar) are always
masked as *** in the all-values form — get a specific key directly if you
need the real value.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  tabibu config get                # every setting, secrets masked
  tabibu config get server.port`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				settings := viper.AllSettings()
				maskSecrets(settings)
				enc := toml.NewEncoder(cmd.OutOrStdout())
				return enc.Encode(settings)
			}
			key := args[0]
			val := viper.Get(key)
			if val == nil {
				return fmt.Errorf("key %q not found", key)
			}
			fmt.Fprintln(cmd.OutOrStdout(), val)
			return nil
		},
	}
}

func setCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var dir string
	c := &cobra.Command{
		Use:   "set KEY VALUE",
		Short: "Update a config value in tabibu.toml",
		Long: `Update a single key in tabibu.toml directly, without hand-editing the file.

KEY is a dotted section.field path (e.g. server.port, database.url); a key
with no dot is written at the top level. VALUE is always written as a TOML
string — for a non-string setting, edit tabibu.toml directly instead.`,
		Args: cobra.ExactArgs(2),
		Example: `  tabibu config set server.port 9090
  tabibu config set database.url postgres://localhost:5432/tabibu`,
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value := args[0], args[1]
			path := cli.ResolveConfigPathWithDir(&cfgFn().ConfigFilePath, dir)
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("config set: read %s: %w", path, err)
			}
			var doc map[string]interface{}
			if err := toml.Unmarshal(data, &doc); err != nil {
				return fmt.Errorf("config set: parse %s: %w", path, err)
			}

			parts := strings.SplitN(key, ".", 2)
			if len(parts) == 2 {
				section, ok := doc[parts[0]].(map[string]interface{})
				if !ok {
					section = make(map[string]interface{})
				}
				section[parts[1]] = value
				doc[parts[0]] = section
			} else {
				doc[key] = value
			}

			out, err := toml.Marshal(doc)
			if err != nil {
				return fmt.Errorf("config set: marshal: %w", err)
			}
			if err := os.WriteFile(path, out, 0600); err != nil {
				return fmt.Errorf("config set: write %s: %w", path, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Set %s = %s in %s\n", key, value, path)
			return nil
		},
	}
	c.Flags().StringVar(&dir, "dir", "", "directory containing tabibu.toml")
	return c
}

func validateCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Parse and validate tabibu.toml; report errors",
		Long: `Read tabibu.toml (resolved via --config, or ./tabibu.toml by default) and
confirm it parses as valid TOML. Reports a parse error with its location
if the file is malformed; does not check individual setting values beyond
that — a syntactically valid file with a nonsensical value still passes.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := cli.ResolveConfigPath(&cfgFn().ConfigFilePath)
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("config validate: read %s: %w", path, err)
			}
			var doc map[string]interface{}
			if err := toml.Unmarshal(data, &doc); err != nil {
				return fmt.Errorf("config validate: parse error in %s: %w", path, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is valid TOML (%d top-level keys)\n", path, len(doc))
			return nil
		},
	}
}

var secretKeys = map[string]bool{
	"jwt_secret": true, "url": true, "api_key": true,
	"postal_api_key": true, "ses_access_key": true, "ses_secret_key": true,
	"twilio_account_sid": true, "twilio_auth_token": true,
	"access_key": true, "secret_key": true, "expo_access_token": true,
}

func maskSecrets(m map[string]interface{}) {
	for k, v := range m {
		if secretKeys[k] && v != "" {
			m[k] = "***"
			continue
		}
		if sub, ok := v.(map[string]interface{}); ok {
			maskSecrets(sub)
		}
	}
}
