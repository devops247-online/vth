package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVaultConfigPath(t *testing.T) {
	t.Setenv("VAULT_CONFIG_PATH", "/x/y")
	if got := VaultConfigPath(); got != "/x/y" {
		t.Fatalf("override = %q", got)
	}
	t.Setenv("VAULT_CONFIG_PATH", "")
	home, _ := os.UserHomeDir()
	if got := VaultConfigPath(); got != filepath.Join(home, ".vault") {
		t.Fatalf("default = %q", got)
	}
}

func TestWriteTokenHelper(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "vault.hcl")
	t.Setenv("VAULT_CONFIG_PATH", cfg)

	read := func() string {
		b, err := os.ReadFile(cfg)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	// Missing file: created with just the directive.
	if err := WriteTokenHelper("/bin/vth"); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != "token_helper = \"/bin/vth\"\n" {
		t.Fatalf("new file = %q", got)
	}

	// Existing directive: replaced in place, other settings kept.
	if err := os.WriteFile(cfg, []byte("a = 1\n  token_helper = \"/old\"\nb = 2"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteTokenHelper("/new/vth"); err != nil {
		t.Fatal(err)
	}
	if got, want := read(), "a = 1\ntoken_helper = \"/new/vth\"\nb = 2"; got != want {
		t.Fatalf("replace = %q, want %q", got, want)
	}

	// No directive: appended after existing content.
	if err := os.WriteFile(cfg, []byte("a = 1\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteTokenHelper("/bin/vth"); err != nil {
		t.Fatal(err)
	}
	if got, want := read(), "a = 1\ntoken_helper = \"/bin/vth\"\n"; got != want {
		t.Fatalf("append = %q, want %q", got, want)
	}
}
