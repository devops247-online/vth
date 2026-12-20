package cmd

import (
	"fmt"
	"io"

	"github.com/devops247-online/vth/internal/store"
	"github.com/spf13/cobra"
)

func backendsCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "backends",
		Short: "Show storage backends, whether each works, and which one is active",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			printBackends(cmd.OutOrStdout(), opts)
			return nil
		},
	}
}

// printBackends reports each backend's real availability (constructed and
// probed) and the backend the current --backend/VTH_BACKEND resolves to.
func printBackends(out io.Writer, opts *options) {
	fmt.Fprintln(out, "backends:")
	for _, kind := range store.Kinds {
		b, err := store.Open(kind)
		switch {
		case err != nil:
			fmt.Fprintf(out, "  [x]  %-5s unavailable: %v\n", kind, err)
		case store.Probe(b) != nil:
			fmt.Fprintf(out, "  [x]  %-5s %s: %v\n", kind, b.Name(), store.Probe(b))
		default:
			fmt.Fprintf(out, "  [ok] %-5s %s\n", kind, b.Name())
		}
	}
	if active, err := opts.openBackend(); err != nil {
		fmt.Fprintf(out, "\nactive backend (--backend=%s): ERROR %v\n", opts.backend, err)
	} else {
		fmt.Fprintf(out, "\nactive backend (--backend=%s): %s\n", opts.backend, active.Name())
	}
}
