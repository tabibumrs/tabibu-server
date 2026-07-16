package extension

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/spf13/cobra"
)

// manifestTOML mirrors the full manifest.toml structure used by both dev
// extensions and packaged .tabibu files.
type manifestTOML struct {
	Extension struct {
		Name        string `toml:"name"`
		Version     string `toml:"version"`
		Description string `toml:"description"`
		Author      string `toml:"author"`
		Category    string `toml:"category"`
		MinTabibu   string `toml:"min_tabibu"`
		Events      struct {
			Subscribe []string `toml:"subscribe"`
		} `toml:"events"`
		Privileges struct {
			Required string `toml:"required"`
		} `toml:"privileges"`
		UI struct {
			HasUI   bool `toml:"has_ui"`
			DevPort int  `toml:"dev_port"`
		} `toml:"ui"`
	} `toml:"extension"`
	Runtime struct {
		Binary          string `toml:"binary"`
		StopGracePeriod int    `toml:"stop_grace_period"`
	} `toml:"runtime"`
	Contributes struct {
		Actions []struct {
			ID      string `toml:"id"`
			Label   string `toml:"label"`
			Context string `toml:"context"`
		} `toml:"actions"`
		Events []struct {
			Subscribe string `toml:"subscribe"`
		} `toml:"events"`
	} `toml:"contributes"`
}

func validateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate [manifest.toml]",
		Short: "Validate a local extension manifest",
		Long: `Check a manifest.toml (default: ./manifest.toml) for the required fields
(name, version, category, author, runtime.binary) and print ✓/✗ per field,
plus a warning if extension.ui.has_ui is set without a dev_port. Purely
local — no server call, doesn't require the extension to be installed.`,
		Example: `  tabibu extension validate
  tabibu extension validate ./my-extension/manifest.toml`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "manifest.toml"
			if len(args) > 0 {
				path = args[0]
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read %s: %w", path, err)
			}

			var m manifestTOML
			if err := toml.Unmarshal(data, &m); err != nil {
				return fmt.Errorf("parse error: %w", err)
			}

			ext := m.Extension
			required := []struct {
				label string
				value string
			}{
				{"extension.name", ext.Name},
				{"extension.version", ext.Version},
				{"extension.category", ext.Category},
				{"extension.author", ext.Author},
				{"runtime.binary", m.Runtime.Binary},
			}

			ok := true
			for _, f := range required {
				if f.value == "" {
					fmt.Fprintf(cmd.OutOrStdout(), "✗ %s — missing\n", f.label)
					ok = false
				} else {
					fmt.Fprintf(cmd.OutOrStdout(), "✓ %s = %q\n", f.label, f.value)
				}
			}

			if ext.UI.HasUI && ext.UI.DevPort == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "⚠ extension.ui.has_ui = true but extension.ui.dev_port is not set (needed for dev hot-reload)")
			}

			if !ok {
				return fmt.Errorf("manifest has validation errors")
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Manifest is valid.")
			return nil
		},
	}
}
