// Package vault performs read-only token status lookups for `vth list -e`.
//
// It talks to Vault's HTTP API directly instead of using hashicorp/vault/api:
// vth needs a single endpoint, and the official client re-reads VAULT_*
// TLS settings from the environment on every NewClient call, failing even
// for servers those settings do not belong to (see joemiller/vault-token-helper#25).
package vault

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Status is the outcome of a token lookup against a Vault server.
type Status struct {
	Valid     bool
	TTL       time.Duration
	Expires   time.Time // zero when the token never expires
	Renewable bool
	Err       string
}

const timeout = 5 * time.Second

// Lookup validates token against the Vault at addr (optionally scoped to a
// namespace) via auth/token/lookup-self and reports its TTL/renewable status.
// The namespace comes from the storage key only, never from VAULT_NAMESPACE.
func Lookup(addr, namespace, token string) Status {
	u, err := url.Parse(addr)
	if err != nil {
		return Status{Err: err.Error()}
	}
	client, err := httpClient(u.Scheme)
	if err != nil {
		return Status{Err: "TLS settings from VAULT_* environment: " + err.Error()}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	endpoint := strings.TrimSuffix(addr, "/") + "/v1/auth/token/lookup-self"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Status{Err: err.Error()}
	}
	req.Header.Set("X-Vault-Token", token)
	req.Header.Set("X-Vault-Request", "true")
	if namespace != "" {
		req.Header.Set("X-Vault-Namespace", namespace)
	}

	resp, err := client.Do(req)
	if err != nil {
		return Status{Err: err.Error()}
	}
	defer func() { _ = resp.Body.Close() }()

	var body struct {
		Data struct {
			TTL        json.Number `json:"ttl"`
			ExpireTime *time.Time  `json:"expire_time"`
			Renewable  bool        `json:"renewable"`
		} `json:"data"`
		Errors []string `json:"errors"`
	}
	decodeErr := json.NewDecoder(resp.Body).Decode(&body)
	if resp.StatusCode != http.StatusOK {
		return Status{Err: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, joinErrors(body.Errors))}
	}
	if decodeErr != nil {
		return Status{Err: "decode lookup-self response: " + decodeErr.Error()}
	}
	secs, err := strconv.ParseInt(body.Data.TTL.String(), 10, 64)
	if err != nil {
		return Status{Err: "bad ttl in lookup-self response: " + err.Error()}
	}
	st := Status{Valid: true, TTL: time.Duration(secs) * time.Second, Renewable: body.Data.Renewable}
	if body.Data.ExpireTime != nil {
		st.Expires = body.Data.ExpireTime.UTC()
	}
	return st
}

// joinErrors renders Vault's error list on one line, flattening multi-error
// strings like "2 errors occurred:\n\t* permission denied\n\t* invalid token".
func joinErrors(errs []string) string {
	var msgs []string
	for _, e := range errs {
		for _, line := range strings.Split(e, "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*"))
			if line == "" || strings.HasSuffix(line, "errors occurred:") {
				continue
			}
			msgs = append(msgs, line)
		}
	}
	if len(msgs) == 0 {
		return "no error details"
	}
	return strings.Join(msgs, "; ")
}

// httpClient returns a client for scheme. Only https reads Vault's TLS
// environment (VAULT_CACERT, VAULT_CAPATH, VAULT_CLIENT_CERT/KEY,
// VAULT_SKIP_VERIFY, VAULT_TLS_SERVER_NAME); plain http ignores it.
func httpClient(scheme string) (*http.Client, error) {
	tr := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: timeout}
	if strings.EqualFold(scheme, "https") {
		cfg, err := tlsConfigFromEnv()
		if err != nil {
			return nil, err
		}
		tr.TLSClientConfig = cfg
	}
	return &http.Client{Transport: tr, Timeout: timeout}, nil
}

// tlsConfigFromEnv builds the client TLS settings from the same VAULT_*
// variables the vault CLI reads.
func tlsConfigFromEnv() (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: os.Getenv("VAULT_TLS_SERVER_NAME")}
	skip, err := skipVerifyFromEnv()
	if err != nil {
		return nil, err
	}
	cfg.InsecureSkipVerify = skip //nolint:gosec // explicit user opt-in, as in the vault CLI
	if cfg.RootCAs, err = rootCAsFromEnv(); err != nil {
		return nil, err
	}
	if cfg.Certificates, err = clientCertFromEnv(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func skipVerifyFromEnv() (bool, error) {
	v := os.Getenv("VAULT_SKIP_VERIFY")
	if v == "" {
		return false, nil
	}
	skip, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("VAULT_SKIP_VERIFY=%q: %w", v, err)
	}
	return skip, nil
}

// rootCAsFromEnv returns the CA pool from VAULT_CACERT and VAULT_CAPATH, or nil
// for the system roots when neither is set.
func rootCAsFromEnv() (*x509.CertPool, error) {
	caFile, caPath := os.Getenv("VAULT_CACERT"), os.Getenv("VAULT_CAPATH")
	if caFile == "" && caPath == "" {
		return nil, nil
	}
	pool := x509.NewCertPool()
	if err := addCAFile(pool, caFile); err != nil {
		return nil, err
	}
	if err := addCADir(pool, caPath); err != nil {
		return nil, err
	}
	return pool, nil
}

// addCAFile adds VAULT_CACERT, which must hold at least one certificate.
func addCAFile(pool *x509.CertPool, f string) error {
	if f == "" {
		return nil
	}
	found, err := appendPEMFile(pool, f)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("VAULT_CACERT %s: no PEM certificates found", f)
	}
	return nil
}

// addCADir adds every file in VAULT_CAPATH; files without PEM data are
// skipped, as a CA directory may also hold other files.
func addCADir(pool *x509.CertPool, dir string) error {
	if dir == "" {
		return nil
	}
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		return fmt.Errorf("VAULT_CAPATH: %w", err)
	}
	for _, f := range files {
		if _, err := appendPEMFile(pool, f); err != nil {
			return err
		}
	}
	return nil
}

// appendPEMFile adds the certificates in f to pool and reports whether it
// found any.
func appendPEMFile(pool *x509.CertPool, f string) (bool, error) {
	pem, err := os.ReadFile(f)
	if err != nil {
		return false, fmt.Errorf("read CA %s: %w", f, err)
	}
	return pool.AppendCertsFromPEM(pem), nil
}

func clientCertFromEnv() ([]tls.Certificate, error) {
	certFile, keyFile := os.Getenv("VAULT_CLIENT_CERT"), os.Getenv("VAULT_CLIENT_KEY")
	if certFile == "" && keyFile == "" {
		return nil, nil
	}
	if certFile == "" || keyFile == "" {
		return nil, errors.New("VAULT_CLIENT_CERT and VAULT_CLIENT_KEY must be set together")
	}
	pair, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("client certificate: %w", err)
	}
	return []tls.Certificate{pair}, nil
}
