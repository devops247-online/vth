package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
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

func TestProbeAndAutoFallback(t *testing.T) {
	t.Setenv(EnvFilePath, filepath.Join(t.TempDir(), "s.enc"))
	defer keyring.MockInit()

	// OS keyring reachable: Probe passes, auto keeps it.
	keyring.MockInit()
	if err := Probe(osKeyring{}); err != nil {
		t.Fatalf("Probe(reachable os) = %v", err)
	}
	t.Setenv(EnvFilePassphrase, "pw")
	if b, _ := Open(KindAuto); b.Name() != osBackendName() {
		t.Fatalf("auto with reachable os = %s", b.Name())
	}

	// OS keyring broken (e.g. no Secret Service on a headless Linux box).
	keyring.MockInitWithError(errors.New("dbus: no session bus"))
	if err := Probe(osKeyring{}); err == nil {
		t.Fatal("Probe(broken os): want error")
	}
	b, err := Open(KindAuto)
	if err != nil || !strings.HasPrefix(b.Name(), "encrypted-file") {
		t.Fatalf("auto with broken os and a passphrase = %v, %v; want the file backend", b, err)
	}

	// No passphrase: nothing to fall back to, auto stays on os (errors surface).
	t.Setenv(EnvFilePassphrase, "")
	if b, _ := Open(KindAuto); b.Name() != osBackendName() {
		t.Fatalf("auto without passphrase = %s", b.Name())
	}
}

func TestProbeWithoutProber(t *testing.T) {
	if err := Probe(passBackend{}); err != nil {
		t.Fatalf("Probe of a backend with no probe = %v, want nil", err)
	}
}
