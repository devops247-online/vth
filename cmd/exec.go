package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

// exitCodeError makes vth exit with a child's exit code, without a message.
type exitCodeError struct{ code int }

func (e exitCodeError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

// storedToken returns the target Vault address and its stored token, or an
// error telling the user to log in. It serves tools that ignore token helpers.
func storedToken(opts *options) (addr, token string, err error) {
	b, err := opts.openBackend()
	if err != nil {
		return "", "", err
	}
	key, err := currentKey()
	if err != nil {
		return "", "", err
	}
	addr, _ = targetAddr()
	token, err = b.Get(key)
	if errors.Is(err, store.ErrNotFound) {
		return "", "", fmt.Errorf("no stored token for %s: run `vault login` first", key)
	}
	return addr, token, err
}

func execCmd(opts *options) *cobra.Command {
	c := &cobra.Command{
		Use:   "exec -- <command> [args...]",
		Short: "Run a command with VAULT_ADDR and VAULT_TOKEN set from the stored token",
		Long: "Run a command with VAULT_ADDR and VAULT_TOKEN for the current Vault, for tools\n" +
			"that read VAULT_TOKEN but ignore token helpers. The token is visible only to\n" +
			"that command, and vth exits with its exit code.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addr, token, err := storedToken(opts)
			if err != nil {
				return err
			}
			child := exec.Command(args[0], args[1:]...) //nolint:gosec // running the user's command is the point
			child.Env = append(withoutVaultCreds(os.Environ()), "VAULT_ADDR="+addr, "VAULT_TOKEN="+token)
			child.Stdin = cmd.InOrStdin()
			child.Stdout = cmd.OutOrStdout()
			child.Stderr = cmd.ErrOrStderr()
			err = child.Run()
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				code := ee.ExitCode()
				if code < 0 { // killed by a signal
					code = 1
				}
				return exitCodeError{code}
			}
			return err
		},
	}
	// Everything after the command name belongs to the command, not to vth.
	c.Flags().SetInterspersed(false)
	return c
}

func envCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "env",
		Short: "Print export lines for VAULT_ADDR and VAULT_TOKEN (eval \"$(vth env)\")",
		Long: "Print POSIX shell export lines for the current Vault's address and stored token,\n" +
			"for tools that read VAULT_TOKEN. Prefer `vth exec`, which keeps the token out of\n" +
			"your shell.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			addr, token, err := storedToken(opts)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "export VAULT_ADDR=%s\nexport VAULT_TOKEN=%s\n", shellQuote(addr), shellQuote(token))
			return nil
		},
	}
}

// withoutVaultCreds drops VAULT_ADDR and VAULT_TOKEN so the stored values win.
func withoutVaultCreds(env []string) []string {
	out := env[:0:0]
	for _, kv := range env {
		if strings.HasPrefix(kv, "VAULT_TOKEN=") || strings.HasPrefix(kv, "VAULT_ADDR=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// shellQuote single-quotes s for POSIX shells.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
