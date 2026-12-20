package store

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// DefaultAddr mirrors Vault's default when VAULT_ADDR is unset.
const DefaultAddr = "https://127.0.0.1:8200"

// NormalizeAddr canonicalizes a VAULT_ADDR into a stable storage key: it keeps
// scheme + lowercased host[:port] (without the scheme's default port) and the
// cleaned path prefix, drops query/fragment/trailing slash, and
// appends "#<namespace>" when a namespace is provided. The result is both the
// storage key and a valid address usable for a Vault lookup.
func NormalizeAddr(addr, namespace string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		addr = DefaultAddr
	}
	u, err := url.Parse(addr)
	if err != nil {
		return "", fmt.Errorf("invalid VAULT_ADDR %q: %w", addr, err)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid VAULT_ADDR %q: missing scheme://host", addr)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "" {
		scheme = "https"
	}
	host := strings.ToLower(u.Host)
	// Drop the scheme's default port: https://vault:443 is https://vault.
	if port := u.Port(); (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
		host = strings.TrimSuffix(host, ":"+port)
	}
	key := scheme + "://" + host
	// Keep a path prefix (Vault behind a reverse proxy): vault sends requests
	// to <path>/v1/..., so https://gw/vault-a and https://gw/vault-b differ.
	if p := path.Clean("/" + u.Path); p != "/" {
		key += p
	}
	if ns := strings.Trim(strings.TrimSpace(namespace), "/"); ns != "" {
		key += "#" + ns
	}
	return key, nil
}

// SplitKey separates a storage key into its address and namespace parts.
// "https://vault:8200#team/app" -> ("https://vault:8200", "team/app").
func SplitKey(key string) (addr, namespace string) {
	if i := strings.IndexByte(key, '#'); i >= 0 {
		return key[:i], key[i+1:]
	}
	return key, ""
}
