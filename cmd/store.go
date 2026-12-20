package cmd

import (
	"errors"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

func storeCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "store",
		Short: "Store a token read from stdin for $VAULT_ADDR (Vault token-helper contract)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			b, err := opts.openBackend()
			if err != nil {
				return err
			}
			key, err := currentKey()
			if err != nil {
				return err
			}
			data, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			tok := strings.TrimSpace(string(data))
			if tok == "" {
				return errors.New("no token provided on stdin")
			}
			return b.Set(key, tok)
		},
	}
}
