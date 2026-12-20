package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devops247-online/vth/internal/store"
)

// run executes the CLI with args (and optional stdin), returning combined output.
func run(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	c := rootCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	if stdin != "" {
		c.SetIn(strings.NewReader(stdin))
	}
	if err := c.Execute(); err != nil {
		t.Fatalf("execute %v: %v", args, err)
	}
	return out.String()
}

// TestContractRoundTrip exercises the Vault token-helper contract (store/get/
// erase) plus list across two Vault addresses, using the CI-safe file backend.
func TestContractRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VTH_BACKEND", store.KindFile)
	t.Setenv(store.EnvFilePassphrase, "pw")
	t.Setenv(store.EnvFilePath, filepath.Join(dir, "s.enc"))

	t.Setenv("VAULT_ADDR", "https://vault-a:8200")
	run(t, "secret-token-a\n", "store")
	if got := run(t, "", "get"); got != "secret-token-a" {
		t.Fatalf("get a = %q", got)
	}

	t.Setenv("VAULT_ADDR", "https://vault-b:8200")
	run(t, "secret-token-b", "store")
	if got := run(t, "", "get"); got != "secret-token-b" {
		t.Fatalf("get b = %q", got)
	}

	list := run(t, "", "list")
	if !strings.Contains(list, "https://vault-a:8200") || !strings.Contains(list, "https://vault-b:8200") {
		t.Fatalf("list missing entries:\n%s", list)
	}

	// erase b; a stays
	run(t, "", "erase")
	if got := run(t, "", "get"); got != "" {
		t.Fatalf("after erase, get b = %q, want empty", got)
	}
	t.Setenv("VAULT_ADDR", "https://vault-a:8200")
	if got := run(t, "", "get"); got != "secret-token-a" {
		t.Fatalf("a should survive b erase, got %q", got)
	}
}
