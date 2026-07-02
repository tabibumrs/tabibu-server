package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/Nexus-Labs-254/Tabibu-Server/cli"
	serverconfig "github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Cmd returns the `tabibu config` subtree.
func Cmd(cfgFile *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage Tabibu server configuration",
	}
	cmd.AddCommand(
		initCmd(cfgFile),
		initCLICmd(),
		getCmd(),
		setCmd(cfgFile),
		validateCmd(cfgFile),
	)
	return cmd
}

func initCmd(cfgFile *string) *cobra.Command {
	var force bool
	var dir string
	c := &cobra.Command{
		Use:   "init",
		Short: "Generate a starter tabibu.toml",
		Long: `Generate a starter tabibu.toml with commented defaults.

Path resolution (first wins):
  1. --config <full-path>  global flag — explicit file path
  2. --dir <directory>     writes tabibu.toml inside the given directory
  3. ./tabibu.toml         default (current working directory)

Examples:
  tabibu config init                          # ./tabibu.toml
  tabibu config init --dir /etc/tabibu       # /etc/tabibu/tabibu.toml  (Docker volume)
  tabibu --config /opt/tabibu.toml config init`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := resolvePath(cfgFile, dir)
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

// resolvePath determines where to write tabibu.toml.
// --config (global, full path) wins; then --dir + filename; then CWD default.
func resolvePath(cfgFile *string, dir string) string {
	if cfgFile != nil && *cfgFile != "" {
		return *cfgFile
	}
	if dir != "" {
		return strings.TrimRight(dir, "/") + "/tabibu.toml"
	}
	return "tabibu.toml"
}

func initCLICmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init-cli",
		Short: "Generate a starter ~/.tabibu-cli.toml",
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
		Args:  cobra.MaximumNArgs(1),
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

func setCmd(cfgFile *string) *cobra.Command {
	var dir string
	c := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Update a config value in tabibu.toml",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value := args[0], args[1]
			path := resolvePath(cfgFile, dir)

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

func validateCmd(cfgFile *string) *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Parse and validate tabibu.toml; report errors",
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := "tabibu.toml"
			if *cfgFile != "" {
				path = *cfgFile
			}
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
