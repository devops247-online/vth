package cmd

import (
	"errors"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

func eraseCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "erase",
		Short: "Erase the stored token for $VAULT_ADDR (Vault token-helper contract)",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			b, err := opts.openBackend()
			if err != nil {
				return err
			}
			key, err := currentKey()
			if errors.Is(err, errNoAddr) {
				return nil // unknown server: nothing to erase
			}
			if err != nil {
				return err
			}
			if err := b.Delete(key); err != nil && !errors.Is(err, store.ErrNotFound) {
				return err
			}
			return nil
		},
	}
}
