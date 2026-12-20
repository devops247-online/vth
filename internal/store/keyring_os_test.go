package store

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestOSKeyringRoundTrip(t *testing.T) {
	keyring.MockInit() // in-memory provider, no GUI prompts
	b := osKeyring{}

	if _, err := b.Get("https://a:8200"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty Get: want ErrNotFound, got %v", err)
	}
	if err := b.Set("https://a:8200", "tok"); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Get("https://a:8200"); err != nil || got != "tok" {
		t.Fatalf("Get = %q, %v", got, err)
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

func TestOSKeyringList(t *testing.T) {
	keyring.MockInit()
	b := osKeyring{}
	for _, k := range []string{"https://a:8200", "https://b:8200"} {
		if err := b.Set(k, "tok"); err != nil {
			t.Fatal(err)
		}
	}
	keys, err := b.List()
	if err != nil || len(keys) != 2 {
		t.Fatalf("List = %v, %v; want 2 keys", keys, err)
	}
	if b.Name() == "" {
		t.Fatal("empty Name")
	}
}
