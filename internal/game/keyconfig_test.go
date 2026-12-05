package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsBindingValidation(t *testing.T) {
	k := DefaultKeys()
	if k[1][Fire] != "ENTER" || k[0][Fire] != "SPACE" {
		t.Fatal("unexpected defaults")
	}
	before := k
	for _, bad := range []string{"UP", "M", "R", "F11", "ESC", "QZ", ""} {
		if err := k.Bind(0, Up, bad); err == nil || k != before {
			t.Fatalf("invalid binding accepted %q", bad)
		}
	}
	if e := k.Bind(0, Up, "Z"); e != nil || k[0][Up] != "Z" {
		t.Fatal("valid binding rejected")
	}
}
func TestSettingsFileRoundTripAndInvalidRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test-config", "keys.json")
	t.Setenv("TANK_BATTLE_CONFIG", path)
	if p, e := KeyConfigPath(); e != nil || p != path {
		t.Fatal(p, e)
	}
	if k, e := LoadKeyConfig(path); e != nil || k != DefaultKeys() {
		t.Fatal(k, e)
	}
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("default read created file")
	}
	want := DefaultKeys()
	if e := want.Bind(0, Up, "Z"); e != nil {
		t.Fatal(e)
	}
	for _, next := range []Keys{want, DefaultKeys()} {
		if e := SaveKeyConfig(path, next); e != nil {
			t.Fatal(e)
		}
		if actual, e := LoadKeyConfig(path); e != nil || actual != next {
			t.Fatal(actual, e)
		}
	}
	broken := strings.Repeat("x", 4097)
	if e := os.WriteFile(path, []byte(broken), 0600); e != nil {
		t.Fatal(e)
	}
	if k, e := LoadKeyConfig(path); e == nil || k != DefaultKeys() {
		t.Fatal(k, e)
	}
	buf, e := os.ReadFile(path)
	if e != nil || string(buf) != broken {
		t.Fatal("fallback rewrote invalid data")
	}
}
