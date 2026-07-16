// Package tomlconfig provides a shared read-modify-write helper for editing
// a tabibu.toml file's top-level sections in place, preserving every other
// key. Used by server modules that need to persist operator-editable
// settings back to the config file the running server was booted from (e.g.
// modules/concepts's gateway-config endpoint) — logic mirrors, but does not
// import, cli/config's `tabibu config set` (server modules never import
// cli/, which is CLI-only infrastructure).
package tomlconfig

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// SetKeys reads the TOML file at path, sets each key in kv within the named
// section (creating the section if absent), and writes the file back at
// mode 0600. Keys not present in kv, and sections other than section, are
// left untouched.
func SetKeys(path, section string, kv map[string]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("tomlconfig: read %s: %w", path, err)
	}
	var doc map[string]interface{}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("tomlconfig: parse %s: %w", path, err)
	}

	sec, ok := doc[section].(map[string]interface{})
	if !ok {
		sec = make(map[string]interface{})
	}
	for k, v := range kv {
		sec[k] = v
	}
	doc[section] = sec

	out, err := toml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("tomlconfig: marshal: %w", err)
	}
	if err := os.WriteFile(path, out, 0600); err != nil {
		return fmt.Errorf("tomlconfig: write %s: %w", path, err)
	}
	return nil
}
