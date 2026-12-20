package cmd

import (
	"fmt"
	"os"
	"os/exec"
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
			path := helperPath(exe)
			if err := config.WriteTokenHelper(path); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "configured token_helper = %q in %s\n", path, config.VaultConfigPath())
			return nil
		},
	}
}

// helperPath picks the path to write as token_helper. os.Executable may return
// a version-specific target (Linux resolves symlinks, so a Homebrew install
// gives .../Cellar/vth/<ver>/bin/vth, removed by `brew upgrade`). When the vth
// found in PATH is the same file, its PATH entry is stable across upgrades.
func helperPath(exe string) string {
	if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	found, err := exec.LookPath(filepath.Base(exe))
	if err != nil {
		return exe
	}
	if abs, err := filepath.Abs(found); err == nil {
		found = abs
	}
	a, errA := os.Stat(found)
	b, errB := os.Stat(exe)
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		return exe
	}
	return found
}
