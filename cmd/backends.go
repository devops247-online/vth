package cmd

import (
	"fmt"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

func backendsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "backends",
		Short: "Show storage backends and which one is active",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "backends:")
			for _, kind := range []string{store.KindOS, store.KindFile, store.KindPass} {
				if b, err := store.Open(kind); err != nil {
					fmt.Fprintf(out, "  %-5s  unavailable: %v\n", kind, err)
				} else {
					fmt.Fprintf(out, "  %-5s  %s\n", kind, b.Name())
				}
			}
			if active, err := openBackend(); err == nil {
				fmt.Fprintf(out, "\nactive (--backend=%s): %s\n", flagBackend, active.Name())
			}
			return nil
		},
	}
}
