package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/devops247-online/vth/internal/config"
	"github.com/spf13/cobra"
)

func enableCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "enable",
		Short: "Configure Vault to use vth as its token_helper (writes ~/.vault)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			if abs, err := filepath.Abs(exe); err == nil {
				exe = abs
			}
			if err := config.WriteTokenHelper(exe); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "configured token_helper = %q in %s\n", exe, config.VaultConfigPath())
			return nil
		},
	}
}
