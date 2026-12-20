package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpen(t *testing.T) {
	t.Setenv(EnvFilePassphrase, "pw")
	t.Setenv(EnvFilePath, filepath.Join(t.TempDir(), "s.enc"))

	for _, kind := range []string{"", KindAuto, KindOS, "keychain", "keyring", "wincred", "secret-service", KindFile} {
		b, err := Open(kind)
		if err != nil {
			t.Fatalf("Open(%q): %v", kind, err)
		}
		if b.Name() == "" {
			t.Fatalf("Open(%q): empty Name", kind)
		}
	}
	if _, err := Open("bogus"); err == nil {
		t.Fatal("Open(bogus): want error")
	}
}

func TestOpenPassWithoutCLI(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := Open(KindPass); err == nil {
		t.Fatal("Open(pass) without pass in PATH: want error")
	}
}

func TestFileBackendDefaultPath(t *testing.T) {
	t.Setenv(EnvFilePassphrase, "pw")
	t.Setenv(EnvFilePath, "")
	b, err := newFileBackend()
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := os.UserConfigDir()
	if want := filepath.Join(dir, "vth", "store.enc"); b.(*fileBackend).path != want {
		t.Fatalf("default path = %q, want %q", b.(*fileBackend).path, want)
	}
}
