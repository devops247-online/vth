// Package cmd implements the vth command-line interface.
package cmd

import (
	"fmt"
	"os"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

// Version is the binary version, overridden at build time via -ldflags.
var Version = "dev"

var flagBackend string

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
	root.PersistentFlags().StringVar(&flagBackend, "backend", envOr("VTH_BACKEND", store.KindAuto),
		"storage backend: auto|os|file|pass")
	root.AddCommand(
		getCmd(), storeCmd(), eraseCmd(),
		enableCmd(), listCmd(), backendsCmd(), doctorCmd(), versionCmd(),
	)
	return root
}

// Execute runs the CLI and returns a process exit code.
func Execute() int {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "vth:", err)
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

func openBackend() (store.Backend, error) {
	return store.Open(flagBackend)
}

// currentKey derives the storage key from the ambient Vault environment.
func currentKey() (string, error) {
	return store.NormalizeAddr(os.Getenv("VAULT_ADDR"), os.Getenv("VAULT_NAMESPACE"))
}
