package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// TestHelperPathPrefersStablePathEntry: on Linux os.Executable resolves
// symlinks, so a Homebrew install reports .../Cellar/vth/<ver>/bin/vth, which
// `brew upgrade` deletes. The PATH entry pointing at the same file survives.
func TestHelperPathPrefersStablePathEntry(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "Cellar", "vth", "0.1.0", "bin", "vth")
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("#!/bin/sh\n"), 0o755); err != nil { //nolint:gosec // must be executable
		t.Fatal(err)
	}
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o750); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(bin, "vth")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	t.Setenv("PATH", bin)
	if got := helperPath(target); got != link {
		t.Fatalf("helperPath(%q) = %q, want the PATH entry %q", target, got, link)
	}

	// A different vth earlier in PATH must not be picked.
	other := filepath.Join(root, "other")
	if err := os.MkdirAll(other, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "vth"), []byte("#!/bin/sh\n# other\n"), 0o755); err != nil { //nolint:gosec // must be executable
		t.Fatal(err)
	}
	t.Setenv("PATH", other)
	if got := helperPath(target); got != target {
		t.Fatalf("with an unrelated vth in PATH, helperPath = %q, want %q", got, target)
	}
}
