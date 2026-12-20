// Package config handles the ~/.vault token_helper wiring used by `vth enable`.
package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// VaultConfigPath returns the path to Vault's CLI config file, honoring the
// VAULT_CONFIG_PATH override (also useful for tests) and defaulting to ~/.vault.
func VaultConfigPath() string {
	if p := os.Getenv("VAULT_CONFIG_PATH"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".vault")
}

var tokenHelperRe = regexp.MustCompile(`(?m)^[ \t]*token_helper[ \t]*=.*$`)

// WriteTokenHelper sets `token_helper = "<binPath>"` in the Vault config file,
// replacing an existing directive in place or appending one, preserving the
// rest of the file.
func WriteTokenHelper(binPath string) error {
	cfgPath := VaultConfigPath()
	line := `token_helper = ` + hclQuote(binPath)

	existing, err := os.ReadFile(cfgPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	var content string
	if tokenHelperRe.Match(existing) {
		content = tokenHelperRe.ReplaceAllLiteralString(string(existing), line)
	} else {
		content = strings.TrimRight(string(existing), "\n")
		if content != "" {
			content += "\n"
		}
		content += line + "\n"
	}
	return os.WriteFile(cfgPath, []byte(content), 0o600)
}

// hclQuote returns s as an HCL string literal: vault parses ~/.vault as HCL,
// where a raw Windows path such as C:\Users is an illegal escape.
func hclQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
