// Package cmd implements the vth command-line interface.
package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

// Version is the binary version, overridden at build time via -ldflags.
var Version = "dev"

// options holds one CLI instance's flags, so separate root commands never
// share state.
type options struct {
	backend string
}

func (o *options) openBackend() (store.Backend, error) {
	return store.Open(o.backend)
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "vth",
		Short: "vth — a Vault token helper with multi-Vault, OS-keychain storage",
		Long: "vth is a HashiCorp Vault token helper. It stores a token per VAULT_ADDR\n" +
			"in the OS keychain (or an encrypted file / pass), so one login is reused\n" +
			"across shells and across multiple Vault servers.",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	opts := &options{}
	root.PersistentFlags().StringVar(&opts.backend, "backend", envOr("VTH_BACKEND", store.KindAuto),
		"storage backend: auto|os|file|pass")
	root.AddCommand(
		getCmd(opts), storeCmd(opts), eraseCmd(opts),
		enableCmd(), listCmd(opts), backendsCmd(opts), doctorCmd(opts), versionCmd(),
		execCmd(opts), envCmd(opts),
	)
	return root
}

// Execute runs the CLI with args (os.Args[1:] in main), writing to stdout and
// stderr, and returns the process exit code.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := rootCmd()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.Execute(); err != nil {
		var ec exitCodeError
		if errors.As(err, &ec) {
			return ec.code // the child already reported its own failure
		}
		fmt.Fprintln(stderr, "vth:", err)
		return 1
	}
	return 0
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// errNoAddr means VAULT_ADDR is empty in the helper's environment. Vault does
// not pass an address given with -address to token helpers, so vth cannot tell
// which server the token belongs to and must not guess.
var errNoAddr = errors.New("VAULT_ADDR is not set: vth keys tokens by VAULT_ADDR, " +
	"and vault does not pass the -address flag to token helpers; export VAULT_ADDR " +
	"(or opt in with VTH_DEFAULT_ADDR=<address>)")

// envDefaultAddr opts in to an address used when VAULT_ADDR is empty, e.g.
// for a local Vault at vault's default https://127.0.0.1:8200. Opting in
// accepts that `vault -address=...` will also be filed under it.
const envDefaultAddr = "VTH_DEFAULT_ADDR"

// targetAddr returns the Vault address the helper is serving and whether it
// came from VTH_DEFAULT_ADDR.
func targetAddr() (addr string, fromDefault bool) {
	if a := strings.TrimSpace(os.Getenv("VAULT_ADDR")); a != "" {
		return a, false
	}
	if a := strings.TrimSpace(os.Getenv(envDefaultAddr)); a != "" {
		return a, true
	}
	return "", false
}

// currentKey derives the storage key from the ambient Vault environment.
func currentKey() (string, error) {
	addr, _ := targetAddr()
	if addr == "" {
		return "", errNoAddr
	}
	return store.NormalizeAddr(addr, os.Getenv("VAULT_NAMESPACE"))
}
