// Package vault performs read-only token status lookups for `vth list -e`.
package vault

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	vaultapi "github.com/hashicorp/vault/api"
)

// Status is the outcome of a token lookup against a Vault server.
type Status struct {
	Valid     bool
	TTL       time.Duration
	Renewable bool
	Err       string
}

// Lookup validates token against the Vault at addr (optionally scoped to a
// namespace) via auth/token/lookup-self and reports its TTL/renewable status.
func Lookup(addr, namespace, token string) Status {
	cfg := vaultapi.DefaultConfig()
	cfg.Address = addr
	cfg.Timeout = 5 * time.Second

	client, err := vaultapi.NewClient(cfg)
	if err != nil {
		return Status{Err: err.Error()}
	}
	client.SetToken(token)
	// The namespace comes from the storage key only: NewClient also reads
	// VAULT_NAMESPACE from the shell, which may belong to another server.
	if namespace != "" {
		client.SetNamespace(namespace)
	} else {
		client.ClearNamespace()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	secret, err := client.Auth().Token().LookupSelfWithContext(ctx)
	if err != nil {
		return Status{Err: compactErr(err)}
	}

	st := Status{Valid: true}
	if secret != nil {
		if ttl, err := secret.TokenTTL(); err == nil {
			st.TTL = ttl
		}
		if r, err := secret.TokenIsRenewable(); err == nil {
			st.Renewable = r
		}
	}
	return st
}

// compactErr renders a Vault API error on a single line, e.g.
// "HTTP 403: permission denied; invalid token".
func compactErr(err error) string {
	var re *vaultapi.ResponseError
	if errors.As(err, &re) {
		var msgs []string
		for _, e := range re.Errors {
			for _, line := range strings.Split(e, "\n") {
				line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*"))
				if line == "" || strings.HasSuffix(line, "errors occurred:") {
					continue
				}
				msgs = append(msgs, line)
			}
		}
		return fmt.Sprintf("HTTP %d: %s", re.StatusCode, strings.Join(msgs, "; "))
	}
	return strings.Join(strings.Fields(err.Error()), " ")
}
