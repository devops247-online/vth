package cmd

import (
	"strings"
	"testing"
)

func TestEnvPrintsExports(t *testing.T) {
	useFileBackend(t)
	t.Setenv("VAULT_ADDR", "https://vault-a:8200")
	run(t, "tok'a", "store")

	want := "export VAULT_ADDR='https://vault-a:8200'\nexport VAULT_TOKEN='tok'\\''a'\n"
	if got := run(t, "", "env"); got != want {
		t.Fatalf("env = %q, want %q", got, want)
	}
	t.Setenv("VAULT_ADDR", "https://vault-b:8200")
	if _, err := runErr("", "env"); err == nil || !strings.Contains(err.Error(), "vault login") {
		t.Fatalf("env without a token: %v", err)
	}
}
