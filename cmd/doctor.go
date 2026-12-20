package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func doctorCmd(opts *options) *cobra.Command {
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
				if _, fromDefault := targetAddr(); fromDefault {
					key += " (" + envDefaultAddr + ")"
				}
				fmt.Fprintf(out, "storage key:     %s\n", key)
			} else {
				fmt.Fprintf(out, "storage key:     WARNING %v\n", err)
			}

			fmt.Fprintln(out)
			printBackends(out, opts)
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
