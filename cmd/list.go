package cmd

import (
	"fmt"
	"sync"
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
			lines := keys
			if extended {
				lines = extendedLines(b, keys)
			}
			for _, l := range lines {
				fmt.Fprintln(out, l)
			}
			return nil
		},
	}
	c.Flags().BoolVarP(&extended, "extended", "e", false, "look up each token's TTL/expiry in Vault")
	return c
}

// maxParallelLookups bounds how many Vault servers `list -e` queries at once.
const maxParallelLookups = 8

// extendedLines describes each stored token for `list -e`, in the order of
// keys. Tokens are read one by one (backends need not be concurrency-safe),
// then the Vault lookups run in parallel, so slow or unreachable servers cost
// one timeout instead of one each.
func extendedLines(b store.Backend, keys []string) []string {
	lines := make([]string, len(keys))
	sem := make(chan struct{}, maxParallelLookups)
	var wg sync.WaitGroup
	for i, key := range keys {
		tok, err := b.Get(key)
		if err != nil {
			lines[i] = fmt.Sprintf("%s\t(error: %v)", key, err)
			continue
		}
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			addr, ns := store.SplitKey(key)
			lines[i] = statusLine(key, vault.Lookup(addr, ns, tok))
		})
	}
	wg.Wait()
	return lines
}

// statusLine formats one lookup result: validity, TTL, absolute expiry and
// renewability, or why the token could not be checked.
func statusLine(key string, st vault.Status) string {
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
