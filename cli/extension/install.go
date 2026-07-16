package extension

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/spf13/cobra"
)

func installCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install NAME-OR-PATH",
		Short: "Install an extension from a .tabibu package file or the registry",
		Long: `Install an extension, from either a registry name or a local package file
— which one is inferred from the argument's shape (starts with ./, /, or
ends in .tabibu means a local file; anything else is looked up in the
registry). A relative path is resolved to absolute before the request so
the server (which may have a different working directory) can read it.`,
		Example: `  tabibu extension install mpesa-payments              # from configured registry
  tabibu extension install ./mpesa-payments-1.0.tabibu  # from a local package file`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			source := args[0]

			// Resolve relative paths to absolute so the server can read the file.
			if isLocalSource(source) {
				abs, err := filepath.Abs(source)
				if err != nil {
					return fmt.Errorf("resolve path: %w", err)
				}
				if _, err := os.Stat(abs); err != nil {
					return fmt.Errorf("package file not found: %s", abs)
				}
				source = abs
			}

			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}

			resp, err := client.Do(http.MethodPost, "/extensions", map[string]string{
				"source": source,
			}, cmd.Context())
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}

// isLocalSource returns true when source looks like a file path rather than
// a plain registry extension name.
func isLocalSource(source string) bool {
	if len(source) == 0 {
		return false
	}
	// Starts with ./ ../ / or contains a path separator, or ends in .tabibu
	return source[0] == '.' || source[0] == '/' ||
		filepath.IsAbs(source) ||
		len(source) > 7 && source[len(source)-7:] == ".tabibu"
}
