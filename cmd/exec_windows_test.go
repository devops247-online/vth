//go:build windows

package cmd

import (
	"bytes"
	"strings"
	"testing"
)

// TestExecInjectsTokenWindows: the same contract as on Unix, through cmd.exe.
func TestExecInjectsTokenWindows(t *testing.T) {
	useFileBackend(t)
	t.Setenv("VAULT_ADDR", "https://vault-a:8200")
	t.Setenv("VAULT_TOKEN", "stale-shell-token")
	run(t, "tok-a", "store")

	var out, errb bytes.Buffer
	code := Execute([]string{"exec", "--", "cmd", "/c", "echo %VAULT_ADDR%,%VAULT_TOKEN%"}, &out, &errb)
	if code != 0 || strings.TrimSpace(out.String()) != "https://vault-a:8200,tok-a" {
		t.Fatalf("exec: code %d, out %q, err %q", code, out.String(), errb.String())
	}
	if code := Execute([]string{"exec", "--", "cmd", "/c", "exit 7"}, &out, &errb); code != 7 {
		t.Fatalf("exec exit 7: code %d", code)
	}
}
