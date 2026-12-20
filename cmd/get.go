package cmd

import (
	"errors"
	"fmt"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

func getCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "Print the stored token for $VAULT_ADDR (Vault token-helper contract)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			b, err := opts.openBackend()
			if err != nil {
				return err
			}
			key, err := currentKey()
			if errors.Is(err, errNoAddr) {
				return nil // unknown server: hand out no token
			}
			if err != nil {
				return err
			}
			tok, err := b.Get(key)
			if errors.Is(err, store.ErrNotFound) {
				return nil // no token: empty stdout, exit 0
			}
			if err != nil {
				return err
			}
			fmt.Fprint(cmd.OutOrStdout(), tok)
			return nil
		},
	}
}
