package cmd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devops247-online/vth/internal/store"
)

// useFileBackend points every command at a fresh encrypted-file store.
func useFileBackend(t *testing.T) {
	t.Helper()
	t.Setenv("VTH_BACKEND", store.KindFile)
	t.Setenv(store.EnvFilePassphrase, "pw")
	t.Setenv(store.EnvFilePath, filepath.Join(t.TempDir(), "s.enc"))
	t.Setenv("VAULT_NAMESPACE", "")
}

func TestExecuteExitCodes(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Execute([]string{"version"}, &out, &errb); code != 0 || out.String() != "vth dev\n" {
		t.Fatalf("version: code %d, out %q, err %q", code, out.String(), errb.String())
	}
	out.Reset()
	if code := Execute([]string{"--version"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "dev") {
		t.Fatalf("--version: code %d, out %q", code, out.String())
	}
	errb.Reset()
	if code := Execute([]string{"no-such-command"}, &out, &errb); code != 1 || !strings.HasPrefix(errb.String(), "vth: ") {
		t.Fatalf("unknown command: code %d, stderr %q", code, errb.String())
	}
}

func TestCommandErrors(t *testing.T) {
	useFileBackend(t)
	t.Setenv("VAULT_ADDR", "https://vault:8200")

	cases := []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"store with empty stdin", "  \n", []string{"store"}, "no token"},
		{"unknown backend", "", []string{"--backend=bogus", "get"}, "unknown backend"},
		{"unknown backend on store", "tok", []string{"--backend=bogus", "store"}, "unknown backend"},
		{"unknown backend on erase", "", []string{"--backend=bogus", "erase"}, "unknown backend"},
		{"unknown backend on list", "", []string{"--backend=bogus", "list"}, "unknown backend"},
		{"extra args", "", []string{"get", "extra"}, "unknown command"},
	}
	for _, c := range cases {
		if _, err := runErr(c.stdin, c.args...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want error containing %q, got %v", c.name, c.want, err)
		}
	}

	t.Setenv("VAULT_ADDR", "vault:8200") // no scheme://host
	for _, args := range [][]string{{"get"}, {"store"}, {"erase"}} {
		if _, err := runErr("tok", args...); err == nil || !strings.Contains(err.Error(), "invalid VAULT_ADDR") {
			t.Errorf("%v with a bad VAULT_ADDR: got %v", args, err)
		}
	}
}

func TestListEmptyAndExtended(t *testing.T) {
	useFileBackend(t)
	// stdout carries only keys, so `vth list | while read key` stays safe; the
	// human-readable note goes to stderr.
	var stdout, stderr bytes.Buffer
	if code := Execute([]string{"list"}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.String() != "no stored tokens\n" {
		t.Fatalf("empty list: code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Header.Get("X-Vault-Token") {
		case "short":
			_, _ = w.Write([]byte(`{"data":{"ttl":90,"expire_time":"2026-12-20T15:04:05Z","renewable":true}}`))
		case "root":
			_, _ = w.Write([]byte(`{"data":{"ttl":0,"renewable":false}}`))
		default:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
		}
	}))
	defer srv.Close()

	// Three tokens for the same server, told apart by namespace.
	for ns, tok := range map[string]string{"": "short", "root-ns": "root", "dead": "revoked"} {
		t.Setenv("VAULT_ADDR", srv.URL)
		t.Setenv("VAULT_NAMESPACE", ns)
		run(t, tok, "store")
	}
	t.Setenv("VAULT_NAMESPACE", "")

	out := run(t, "", "list", "-e")
	for _, want := range []string{
		srv.URL + "\tvalid  ttl=1m30s  expires=2026-12-20T15:04:05Z  renewable=true",
		srv.URL + "#root-ns\tvalid  ttl=never  renewable=false",
		srv.URL + "#dead\tunreachable/invalid (HTTP 403: permission denied)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("list -e missing %q in:\n%s", want, out)
		}
	}
}

func TestEnableWritesVaultConfig(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "vault.hcl")
	t.Setenv("VAULT_CONFIG_PATH", cfg)

	out := run(t, "", "enable")
	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	exe, _ := os.Executable()
	// The path is an HCL string: Windows backslashes are escaped.
	quoted := strings.ReplaceAll(helperPath(exe), `\`, `\\`)
	if want := `token_helper = "` + quoted + `"`; !strings.Contains(string(data), want) {
		t.Fatalf("config = %q, want %q", data, want)
	}
	if !strings.Contains(out, cfg) {
		t.Fatalf("enable output does not name the config file: %q", out)
	}

	// Unwritable config path: the error must surface.
	t.Setenv("VAULT_CONFIG_PATH", filepath.Join(cfg, "not-a-dir", "vault.hcl"))
	if _, err := runErr("", "enable"); err == nil {
		t.Fatal("enable with an unwritable config path: want error")
	}
}

func TestDoctorWithoutNamespace(t *testing.T) {
	useFileBackend(t)
	t.Setenv("VAULT_ADDR", "https://vault:8200")
	t.Setenv("VAULT_NAMESPACE", "team")
	out := run(t, "", "doctor")
	if !strings.Contains(out, "VAULT_NAMESPACE: team") || !strings.Contains(out, "storage key:     https://vault:8200#team") {
		t.Fatalf("doctor:\n%s", out)
	}
	t.Setenv("VTH_BACKEND", "bogus")
	if out := run(t, "", "--backend=bogus", "doctor"); !strings.Contains(out, "active backend (--backend=bogus): ERROR") {
		t.Fatalf("doctor with a bad backend:\n%s", out)
	}
}

// TestErrorPrefixOnce: Execute adds the "vth:" prefix, so backend errors must
// not carry their own, or the user sees "vth: vth: ...".
func TestErrorPrefixOnce(t *testing.T) {
	useFileBackend(t)
	t.Setenv("VAULT_ADDR", "https://vault-a:8200")
	run(t, "tok", "store")
	t.Setenv(store.EnvFilePassphrase, "wrong")

	var out, errb bytes.Buffer
	if code := Execute([]string{"get"}, &out, &errb); code != 1 {
		t.Fatalf("get with a wrong passphrase: code %d", code)
	}
	if got := errb.String(); strings.Count(got, "vth:") != 1 || !strings.Contains(got, "wrong passphrase") {
		t.Fatalf("stderr = %q, want one vth: prefix", got)
	}
}
