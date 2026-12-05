package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const maxKeyFile = 4096

type keyFile struct {
	Version int        `json:"version"`
	Keys    [][]string `json:"keys"`
}

// KeyConfigPath locates the per-user keyboard preferences, or uses the
// explicit per-process path for isolated tests.
func KeyConfigPath() (string, error) {
	if f := os.Getenv("TANK_BATTLE_CONFIG"); f != "" {
		return f, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "TankBattle8Bit", "keys.json"), nil
}
func loadKeys(raw []byte) (Keys, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	var doc keyFile
	if err := d.Decode(&doc); err != nil {
		return DefaultKeys(), err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return DefaultKeys(), fmt.Errorf("trailing settings data")
	}
	if doc.Version != 1 || len(doc.Keys) != 2 {
		return DefaultKeys(), fmt.Errorf("unknown settings format")
	}
	var k Keys
	for p, actions := range doc.Keys {
		if len(actions) != int(ActionCount) {
			return DefaultKeys(), fmt.Errorf("wrong key count")
		}
		for a, key := range actions {
			if err := k.Bind(p, Action(a), key); err != nil {
				return DefaultKeys(), err
			}
		}
	}
	return k, nil
}

// LoadKeyConfig falls back to defaults for missing or invalid content.
// It never creates, modifies or deletes the existing file.
func LoadKeyConfig(path string) (Keys, error) {
	if path == "" {
		return DefaultKeys(), nil
	}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return DefaultKeys(), nil
	}
	if err != nil {
		return DefaultKeys(), err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxKeyFile+1))
	if err != nil {
		return DefaultKeys(), err
	}
	if len(data) > maxKeyFile {
		return DefaultKeys(), fmt.Errorf("settings too large")
	}
	return loadKeys(data)
}

// SaveKeyConfig writes a complete and validated document when the player
// explicitly changes or resets a binding.
func SaveKeyConfig(path string, k Keys) error {
	if path == "" {
		return fmt.Errorf("settings path unavailable")
	}
	raw, err := json.MarshalIndent(keyFile{Version: 1, Keys: [][]string{k[0][:], k[1][:]}}, "", "  ")
	if err != nil {
		return err
	}
	if _, err = loadKeys(raw); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".keys-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(raw, '\n')); err == nil {
		err = f.Sync()
	}
	closed := f.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	return os.Rename(f.Name(), path)
}
