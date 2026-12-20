//go:build !windows

package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakePass is a minimal stand-in for the `pass` CLI that keeps entries as
// plain files named <entry>.gpg under $PASSWORD_STORE_DIR.
const fakePass = `#!/bin/sh
f="$PASSWORD_STORE_DIR/$(eval echo \${$#}).gpg"
if [ -n "$FAKE_PASS_FAIL" ]; then echo "gpg: decryption failed: No secret key" >&2; exit 2; fi
case "$1" in
show) [ -f "$f" ] || exit 1; cat "$f" ;;
insert) mkdir -p "$(dirname "$f")"; cat > "$f" ;;
rm) [ -f "$f" ] || exit 1; rm -f "$f" ;;
*) exit 2 ;;
esac
`

func installFakePass(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "pass"), []byte(fakePass), 0o700); err != nil { //nolint:gosec // must be executable
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PASSWORD_STORE_DIR", t.TempDir())
}

func TestPassBackend(t *testing.T) {
	installFakePass(t)

	b, err := Open(KindPass)
	if err != nil {
		t.Fatal(err)
	}
	if b.Name() == "" {
		t.Fatal("empty Name")
	}
	if keys, err := b.List(); err != nil || len(keys) != 0 {
		t.Fatalf("empty List = %v, %v", keys, err)
	}

	const ka, kb = "https://a:8200", "https://b:8200#team/app"
	if _, err := b.Get(ka); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty Get: want ErrNotFound, got %v", err)
	}
	if err := b.Set(ka, "tok-a"); err != nil {
		t.Fatal(err)
	}
	if err := b.Set(kb, "tok-b"); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Get(kb); err != nil || got != "tok-b" {
		t.Fatalf("Get b = %q, %v", got, err)
	}
	keys, err := b.List()
	if err != nil || len(keys) != 2 || keys[0] != ka || keys[1] != kb {
		t.Fatalf("List = %v, %v", keys, err)
	}
	if err := b.Delete(ka); err != nil {
		t.Fatal(err)
	}
	if err := b.Delete(ka); !errors.Is(err, ErrNotFound) {
		t.Fatalf("double delete: want ErrNotFound, got %v", err)
	}
}

func TestPassListDefaultDir(t *testing.T) {
	t.Setenv("PASSWORD_STORE_DIR", "")
	t.Setenv("HOME", t.TempDir())
	if keys, err := (passBackend{}).List(); err != nil || len(keys) != 0 {
		t.Fatalf("List with no store = %v, %v", keys, err)
	}
}

// TestPassBackendSurfacesErrors: a broken gpg/pass must not look like "no
// token", or vault silently treats the user as logged out.
func TestPassBackendSurfacesErrors(t *testing.T) {
	installFakePass(t)
	b, err := Open(KindPass)
	if err != nil {
		t.Fatal(err)
	}
	const k = "https://a:8200"
	if err := b.Set(k, "tok"); err != nil {
		t.Fatal(err)
	}

	t.Setenv("FAKE_PASS_FAIL", "1")
	if _, err := b.Get(k); err == nil || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), "decryption failed") {
		t.Fatalf("Get with failing pass: want the pass error, got %v", err)
	}
	if err := b.Delete(k); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete with failing pass: want the pass error, got %v", err)
	}
	if _, err := b.Get("https://missing:8200"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get of a missing entry: want ErrNotFound, got %v", err)
	}
}
