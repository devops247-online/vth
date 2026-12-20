package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestFileBackendRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvFilePassphrase, "test-pass")
	t.Setenv(EnvFilePath, filepath.Join(dir, "store.enc"))

	b, err := newFileBackend()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := b.Get("https://a:8200"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty Get: want ErrNotFound, got %v", err)
	}
	if err := b.Set("https://a:8200", "tok-a"); err != nil {
		t.Fatal(err)
	}
	if err := b.Set("https://b:8200", "tok-b"); err != nil {
		t.Fatal(err)
	}

	if got, err := b.Get("https://a:8200"); err != nil || got != "tok-a" {
		t.Fatalf("Get a = %q, %v", got, err)
	}

	keys, err := b.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("List = %v, want 2 keys", keys)
	}

	if err := b.Delete("https://a:8200"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Get("https://a:8200"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after delete: want ErrNotFound, got %v", err)
	}
	if err := b.Delete("https://a:8200"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("double delete: want ErrNotFound, got %v", err)
	}
}

func TestFileBackendWrongPassphrase(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvFilePath, filepath.Join(dir, "store.enc"))

	t.Setenv(EnvFilePassphrase, "right")
	b, _ := newFileBackend()
	if err := b.Set("k", "v"); err != nil {
		t.Fatal(err)
	}

	t.Setenv(EnvFilePassphrase, "wrong")
	b2, _ := newFileBackend()
	if _, err := b2.Get("k"); err == nil {
		t.Fatal("expected decryption failure with wrong passphrase")
	}
}

func TestFileBackendRequiresPassphrase(t *testing.T) {
	t.Setenv(EnvFilePassphrase, "")
	if _, err := newFileBackend(); err == nil {
		t.Fatal("expected error when passphrase unset")
	}
}

func TestFileBackendWrongPassphraseAndCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.enc")
	t.Setenv(EnvFilePath, path)

	t.Setenv(EnvFilePassphrase, "right")
	b, _ := newFileBackend()
	if err := b.Set("https://a:8200", "tok"); err != nil {
		t.Fatal(err)
	}

	t.Setenv(EnvFilePassphrase, "wrong")
	b, _ = newFileBackend()
	if _, err := b.Get("https://a:8200"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong passphrase: want decrypt error, got %v", err)
	}
	if err := b.Set("https://b:8200", "x"); err == nil {
		t.Fatal("Set with wrong passphrase must not overwrite the store")
	}
	if _, err := b.List(); err == nil {
		t.Fatal("List with wrong passphrase: want error")
	}
	if err := b.Delete("https://a:8200"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete with wrong passphrase: want decrypt error, got %v", err)
	}

	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Get("https://a:8200"); err == nil {
		t.Fatal("truncated store: want error")
	}
}

// TestFileBackendConcurrentSet reproduces parallel `vault login` runs in
// several shells: every token must survive, none may fail.
func TestFileBackendConcurrentSet(t *testing.T) {
	t.Setenv(EnvFilePassphrase, "pw")
	t.Setenv(EnvFilePath, filepath.Join(t.TempDir(), "store.enc"))

	const n = 12
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, err := newFileBackend()
			if err == nil {
				err = b.Set(fmt.Sprintf("https://v%d:8200", i), fmt.Sprintf("tok-%d", i))
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("concurrent Set: %v", err)
		}
	}

	b, _ := newFileBackend()
	keys, err := b.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != n {
		t.Fatalf("after %d concurrent Set: %d keys survived: %v", n, len(keys), keys)
	}
}

func TestFileBackendProbeAndWriteErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.enc")
	t.Setenv(EnvFilePath, path)
	t.Setenv(EnvFilePassphrase, "right")
	b, _ := newFileBackend()
	if err := Probe(b); err != nil {
		t.Fatalf("Probe of a missing store = %v, want nil", err)
	}
	if err := b.Set("https://a:8200", "tok"); err != nil {
		t.Fatal(err)
	}
	if err := Probe(b); err != nil {
		t.Fatalf("Probe with the right passphrase = %v", err)
	}
	t.Setenv(EnvFilePassphrase, "wrong")
	wrong, _ := newFileBackend()
	if err := Probe(wrong); err == nil {
		t.Fatal("Probe with a wrong passphrase: want error")
	}

	// Store path under a regular file: directory creation must fail cleanly.
	t.Setenv(EnvFilePassphrase, "right")
	t.Setenv(EnvFilePath, filepath.Join(path, "sub", "store.enc"))
	bad, _ := newFileBackend()
	if err := bad.Set("https://a:8200", "tok"); err == nil {
		t.Fatal("Set under a file path: want error")
	}
}
