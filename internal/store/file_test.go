package store

import (
	"errors"
	"os"
	"path/filepath"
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
