package cmd

import (
	"fmt"
	"os"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose the environment and backend availability",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()

			addr := os.Getenv("VAULT_ADDR")
			if addr == "" {
				addr = "- (unset)"
			}
			fmt.Fprintf(out, "VAULT_ADDR:      %s\n", addr)
			fmt.Fprintf(out, "VAULT_NAMESPACE: %s\n", envOrDash("VAULT_NAMESPACE"))
			if key, err := currentKey(); err == nil {
				fmt.Fprintf(out, "storage key:     %s\n", key)
			} else {
				fmt.Fprintf(out, "storage key:     WARNING %v\n", err)
			}

			fmt.Fprintln(out, "\nbackends:")
			for _, kind := range []string{store.KindOS, store.KindFile, store.KindPass} {
				if b, err := store.Open(kind); err != nil {
					fmt.Fprintf(out, "  [x] %-5s %v\n", kind, err)
				} else {
					fmt.Fprintf(out, "  [ok] %-5s %s\n", kind, b.Name())
				}
			}
			if active, err := openBackend(); err != nil {
				fmt.Fprintf(out, "\nactive backend (--backend=%s): ERROR %v\n", flagBackend, err)
			} else {
				fmt.Fprintf(out, "\nactive backend (--backend=%s): %s\n", flagBackend, active.Name())
			}
			return nil
		},
	}
}

func envOrDash(key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return "-"
}
