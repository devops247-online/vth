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
				// stderr: stdout holds only keys, so scripts can pipe it.
				fmt.Fprintln(cmd.ErrOrStderr(), "no stored tokens")
				return nil
			}
			for _, k := range keys {
				if extended {
					fmt.Fprintln(out, extendedLine(b, k))
				} else {
					fmt.Fprintln(out, k)
				}
			}
			return nil
		},
	}
	c.Flags().BoolVarP(&extended, "extended", "e", false, "look up each token's TTL/expiry in Vault")
	return c
}

// extendedLine describes one stored token for `list -e`: whether Vault accepts
// it, its TTL, absolute expiry and renewability, or why it could not be checked.
func extendedLine(b store.Backend, key string) string {
	tok, err := b.Get(key)
	if err != nil {
		return fmt.Sprintf("%s\t(error: %v)", key, err)
	}
	addr, ns := store.SplitKey(key)
	st := vault.Lookup(addr, ns, tok)
	if st.Err != "" {
		return fmt.Sprintf("%s\tunreachable/invalid (%s)", key, st.Err)
	}
	ttl := "never"
	if st.TTL > 0 {
		ttl = st.TTL.Round(time.Second).String()
	}
	expires := ""
	if !st.Expires.IsZero() {
		expires = "  expires=" + st.Expires.Format(time.RFC3339)
	}
	return fmt.Sprintf("%s\tvalid  ttl=%s%s  renewable=%t", key, ttl, expires, st.Renewable)
}
