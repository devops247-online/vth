//go:build !windows

package cmd

import (
	"bytes"
	"strings"
	"testing"
)

// TestExecInjectsToken (joemiller#61): tools that ignore token helpers get the
// stored token as VAULT_TOKEN, scoped to one child process.
func TestExecInjectsToken(t *testing.T) {
	useFileBackend(t)
	t.Setenv("VAULT_ADDR", "https://vault-a:8200")
	t.Setenv("VAULT_TOKEN", "stale-shell-token")
	run(t, "tok-a", "store")

	var out, errb bytes.Buffer
	code := Execute([]string{"exec", "--", "sh", "-c", `printf '%s|%s' "$VAULT_ADDR" "$VAULT_TOKEN"`}, &out, &errb)
	if code != 0 || out.String() != "https://vault-a:8200|tok-a" {
		t.Fatalf("exec: code %d, out %q, err %q", code, out.String(), errb.String())
	}

	// The child's exit code is vth's exit code, without a "vth:" message.
	errb.Reset()
	if code := Execute([]string{"exec", "--", "sh", "-c", "exit 7"}, &out, &errb); code != 7 || errb.Len() != 0 {
		t.Fatalf("exec exit 7: code %d, stderr %q", code, errb.String())
	}

	// No stored token: refuse instead of running the tool unauthenticated.
	t.Setenv("VAULT_ADDR", "https://vault-b:8200")
	if code := Execute([]string{"exec", "--", "true"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "vault login") {
		t.Fatalf("exec without a token: code %d, stderr %q", code, errb.String())
	}
	if code := Execute([]string{"exec"}, &out, &errb); code != 1 {
		t.Fatalf("exec without a command: code %d", code)
	}
	if code := Execute([]string{"exec", "--", "/nonexistent/tool"}, &out, &errb); code != 1 {
		t.Fatalf("exec of a missing tool: code %d", code)
	}
}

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
