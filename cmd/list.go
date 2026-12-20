package cmd

import (
	"fmt"
	"time"

	"github.com/devops247-online/vth/internal/store"
	"github.com/devops247-online/vth/internal/vault"
	"github.com/spf13/cobra"
)

func listCmd(opts *options) *cobra.Command {
	var extended bool
	c := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List Vault addresses that have a stored token",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			b, err := opts.openBackend()
			if err != nil {
				return err
			}
			keys, err := b.List()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(keys) == 0 {
				fmt.Fprintln(out, "no stored tokens")
				return nil
			}
			for _, k := range keys {
				if !extended {
					fmt.Fprintln(out, k)
					continue
				}
				tok, err := b.Get(k)
				if err != nil {
					fmt.Fprintf(out, "%s\t(error: %v)\n", k, err)
					continue
				}
				addr, ns := store.SplitKey(k)
				st := vault.Lookup(addr, ns, tok)
				switch {
				case st.Err != "":
					fmt.Fprintf(out, "%s\tunreachable/invalid (%s)\n", k, st.Err)
				default:
					ttl := "never"
					if st.TTL > 0 {
						ttl = st.TTL.Round(time.Second).String()
					}
					fmt.Fprintf(out, "%s\tvalid  ttl=%s  renewable=%t\n", k, ttl, st.Renewable)
				}
			}
			return nil
		},
	}
	c.Flags().BoolVarP(&extended, "extended", "e", false, "look up each token's TTL/expiry in Vault")
	return c
}
