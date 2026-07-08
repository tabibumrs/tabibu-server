package extension

// Manifest mirrors the manifest.toml format inside a .tabibu package.
// The Runtime section drives process management; Contributes registers
// capabilities into the Capability Registry.
type Manifest struct {
	Extension struct {
		Name        string `toml:"name"`
		Version     string `toml:"version"`
		Description string `toml:"description"`
		Author      string `toml:"author"`
		Category    string `toml:"category"`
		MinTabibu   string `toml:"min_tabibu"`
		Privileges  struct {
			Required []string `toml:"required"`
		} `toml:"privileges"`
		UI struct {
			HasUI   bool `toml:"has_ui"`
			DevPort int  `toml:"dev_port"`
		} `toml:"ui"`
		Events struct {
			Subscribe []string `toml:"subscribe"`
		} `toml:"events"`
	} `toml:"extension"`

	Runtime struct {
		Binary          string `toml:"binary"`
		StopGracePeriod int    `toml:"stop_grace_period"`
	} `toml:"runtime"`

	Contributes struct {
		Actions []ContributedAction `toml:"actions"`
		Events  []ContributedEvent  `toml:"events"`
	} `toml:"contributes"`
}

type ContributedAction struct {
	ID      string `toml:"id"`
	Label   string `toml:"label"`
	Context string `toml:"context"` // screen context where the action appears
}

type ContributedEvent struct {
	Subscribe string `toml:"subscribe"`
}

// BinaryName returns the platform-specific binary filename inside the package's
// bin/ directory (e.g. "mpesa-payments-linux-amd64").
func (m Manifest) BinaryName(goos, goarch string) string {
	name := m.Extension.Name
	if goos == "windows" {
		return name + "-" + goos + "-" + goarch + ".exe"
	}
	return name + "-" + goos + "-" + goarch
}

// DefaultBinaryPath returns the relative path to the canonical symlink that
// the supervisor uses to launch the extension (e.g. "bin/mpesa-payments").
func (m Manifest) DefaultBinaryPath() string {
	return "bin/" + m.Extension.Name
}

func (m Manifest) GracePeriod() int {
	if m.Runtime.StopGracePeriod > 0 {
		return m.Runtime.StopGracePeriod
	}
	return 30
}
