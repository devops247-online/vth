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

// TestWriteTokenHelperQuotesPath: the path is an HCL string, so Windows
// backslashes must be escaped (vault rejects "C:\Users" as an illegal escape),
// and a "$1" in the path must not be read as a regexp group on rewrite.
func TestWriteTokenHelperQuotesPath(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "vault.hcl")
	t.Setenv("VAULT_CONFIG_PATH", cfg)

	for _, tc := range []struct{ path, line string }{
		{`C:\Users\me\bin\vth.exe`, `token_helper = "C:\\Users\\me\\bin\\vth.exe"`},
		{`/opt/a"b/$1/vth`, `token_helper = "/opt/a\"b/$1/vth"`},
	} {
		// Twice: once appending, once replacing the existing directive.
		for i := 0; i < 2; i++ {
			if err := WriteTokenHelper(tc.path); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.line+"\n" {
				t.Fatalf("write %d of %q:\n got %q\nwant %q", i+1, tc.path, got, tc.line+"\n")
			}
		}
		if err := os.Remove(cfg); err != nil {
			t.Fatal(err)
		}
	}
}
