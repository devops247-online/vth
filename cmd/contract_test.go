package cmd

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/devops247-online/vth/internal/store"
	"github.com/zalando/go-keyring"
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

// runErr executes the CLI and returns its output and error.
func runErr(stdin string, args ...string) (string, error) {
	c := rootCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	c.SetIn(strings.NewReader(stdin))
	err := c.Execute()
	return out.String(), err
}

// TestContractWithoutVaultAddr covers `vault -address=...`, which does not
// pass the address to token helpers: VAULT_ADDR is empty in their env.
func TestContractWithoutVaultAddr(t *testing.T) {
	t.Setenv("VTH_BACKEND", store.KindFile)
	t.Setenv(store.EnvFilePassphrase, "pw")
	t.Setenv(store.EnvFilePath, filepath.Join(t.TempDir(), "s.enc"))

	// A token stored earlier for the default address must never be handed
	// to a server chosen with -address.
	t.Setenv("VAULT_ADDR", store.DefaultAddr)
	run(t, "default-token", "store")
	t.Setenv("VAULT_ADDR", "")

	if _, err := runErr("tok", "store"); err == nil || !strings.Contains(err.Error(), "VAULT_ADDR") {
		t.Fatalf("store without VAULT_ADDR: want an error naming VAULT_ADDR, got %v", err)
	}
	if out, err := runErr("", "get"); err != nil || out != "" {
		t.Fatalf("get without VAULT_ADDR = %q, %v; want empty output, exit 0", out, err)
	}
	if _, err := runErr("", "erase"); err != nil {
		t.Fatalf("erase without VAULT_ADDR: %v", err)
	}
	t.Setenv("VAULT_ADDR", store.DefaultAddr)
	if got := run(t, "", "get"); got != "default-token" {
		t.Fatalf("erase without VAULT_ADDR touched the default entry: get = %q", got)
	}
}

// TestBackendsReportsBrokenKeyring: a keyring that does not answer must show
// as unavailable, not [ok].
func TestBackendsReportsBrokenKeyring(t *testing.T) {
	keyring.MockInitWithError(errors.New("dbus: no session bus"))
	defer keyring.MockInit()
	t.Setenv(store.EnvFilePassphrase, "")

	out := run(t, "", "backends")
	if !strings.Contains(out, "[x]  os") || !strings.Contains(out, "no session bus") {
		t.Fatalf("backends with a broken keyring:\n%s", out)
	}
	if !strings.Contains(run(t, "", "doctor"), "[x]  os") {
		t.Fatal("doctor does not report the broken keyring")
	}
}

// TestRootCommandsDoNotShareState: each rootCmd owns its options, so two CLIs
// built in one process (tests, embedding) never see each other's --backend.
func TestRootCommandsDoNotShareState(t *testing.T) {
	var wg sync.WaitGroup
	for _, kind := range []string{"os", "pass", "os", "pass"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, _ := runErr("", "--backend="+kind, "backends")
			if !strings.Contains(out, "(--backend="+kind+")") {
				t.Errorf("--backend=%s run reported:\n%s", kind, out)
			}
		}()
	}
	wg.Wait()
}

// TestDefaultAddrOptIn (joemiller PR#70): with VTH_DEFAULT_ADDR set, an empty
// VAULT_ADDR means that address instead of an error.
func TestDefaultAddrOptIn(t *testing.T) {
	useFileBackend(t)
	t.Setenv("VAULT_ADDR", "")
	t.Setenv("VTH_DEFAULT_ADDR", "https://127.0.0.1:8200/")

	run(t, "local-token", "store")
	if got := run(t, "", "get"); got != "local-token" {
		t.Fatalf("get with VTH_DEFAULT_ADDR = %q", got)
	}
	if out := run(t, "", "doctor"); !strings.Contains(out, "storage key:     https://127.0.0.1:8200 (VTH_DEFAULT_ADDR)") {
		t.Fatalf("doctor does not show the default address:\n%s", out)
	}
	// An explicit VAULT_ADDR always wins.
	t.Setenv("VAULT_ADDR", "https://vault-b:8200")
	if got := run(t, "", "get"); got != "" {
		t.Fatalf("VAULT_ADDR set: get = %q, want the vault-b token (none)", got)
	}
	run(t, "", "erase")
	t.Setenv("VAULT_ADDR", "")
	run(t, "", "erase")
	if got := run(t, "", "get"); got != "" {
		t.Fatalf("erase with VTH_DEFAULT_ADDR left %q", got)
	}
}
