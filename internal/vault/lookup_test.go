package vault

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLookup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/auth/token/lookup-self" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Header.Get("X-Vault-Token") {
		case "good":
			if r.Header.Get("X-Vault-Namespace") != "team/" && r.Header.Get("X-Vault-Namespace") != "team" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"errors":["missing namespace"]}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":{"ttl":3600,"renewable":true}}`))
		default:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"errors":["2 errors occurred:\n\t* permission denied\n\t* invalid token\n\n"]}`))
		}
	}))
	defer srv.Close()

	st := Lookup(srv.URL, "team", "good")
	if st.Err != "" || !st.Valid || st.TTL != time.Hour || !st.Renewable {
		t.Fatalf("good token = %+v", st)
	}

	st = Lookup(srv.URL, "", "bad")
	if want := "HTTP 403: permission denied; invalid token"; st.Valid || st.Err != want {
		t.Fatalf("bad token Err = %q, want %q", st.Err, want)
	}

	st = Lookup("http://127.0.0.1:1", "", "x")
	if st.Valid || st.Err == "" {
		t.Fatalf("unreachable = %+v", st)
	}
}

// TestLookupIgnoresAmbientNamespace: a key stored without a namespace must be
// checked in the root namespace even if VAULT_NAMESPACE is set in the shell.
func TestLookupIgnoresAmbientNamespace(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Vault-Namespace")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"ttl":60,"renewable":false}}`))
	}))
	defer srv.Close()

	t.Setenv("VAULT_NAMESPACE", "other-team")
	if st := Lookup(srv.URL, "", "tok"); !st.Valid {
		t.Fatalf("lookup = %+v", st)
	}
	if got != "" {
		t.Fatalf("namespace header = %q, want none", got)
	}
}

// TestLookupIgnoresTLSEnvForHTTP (joemiller#25): TLS settings in the shell
// (often meant for another server) must not break lookups of an http:// Vault.
func TestLookupIgnoresTLSEnvForHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"ttl":60,"renewable":false}}`))
	}))
	defer srv.Close()

	t.Setenv("VAULT_CACERT", "/nonexistent/ca.pem")
	t.Setenv("VAULT_CLIENT_CERT", "/nonexistent/cert.pem")
	t.Setenv("VAULT_CLIENT_KEY", "/nonexistent/key.pem")
	if st := Lookup(srv.URL, "", "tok"); !st.Valid {
		t.Fatalf("http lookup with bogus TLS env = %+v, want valid", st)
	}

	// For https the TLS env applies, and a broken one must say so clearly.
	st := Lookup("https://vault.invalid:8200", "", "tok")
	if st.Valid || !strings.Contains(st.Err, "TLS settings from VAULT_") {
		t.Fatalf("https lookup with bogus TLS env: Err = %q", st.Err)
	}
}

// TestLookupHTTPSWithVaultTLSEnv: https lookups honour VAULT_CACERT and
// VAULT_SKIP_VERIFY like the vault CLI does.
func TestLookupHTTPSWithVaultTLSEnv(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"ttl":120,"renewable":true}}`))
	}))
	defer srv.Close()
	clearTLSEnv(t)

	// Unknown CA: must fail.
	if st := Lookup(srv.URL, "", "tok"); st.Valid {
		t.Fatal("https lookup against an untrusted CA succeeded")
	}

	// VAULT_CACERT pointing at the server's CA: trusted.
	ca := filepath.Join(t.TempDir(), "ca.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(ca, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VAULT_CACERT", ca)
	if st := Lookup(srv.URL, "", "tok"); !st.Valid || st.TTL != 2*time.Minute {
		t.Fatalf("https lookup with VAULT_CACERT = %+v", st)
	}

	// VAULT_SKIP_VERIFY: trusted without a CA; a bad value is reported.
	t.Setenv("VAULT_CACERT", "")
	t.Setenv("VAULT_SKIP_VERIFY", "true")
	if st := Lookup(srv.URL, "", "tok"); !st.Valid {
		t.Fatalf("https lookup with VAULT_SKIP_VERIFY = %+v", st)
	}
	t.Setenv("VAULT_SKIP_VERIFY", "maybe")
	if st := Lookup(srv.URL, "", "tok"); st.Valid || !strings.Contains(st.Err, "VAULT_SKIP_VERIFY") {
		t.Fatalf("bad VAULT_SKIP_VERIFY: %+v", st)
	}

	// Half a client key pair is a configuration error.
	t.Setenv("VAULT_SKIP_VERIFY", "")
	t.Setenv("VAULT_CLIENT_CERT", ca)
	if st := Lookup(srv.URL, "", "tok"); !strings.Contains(st.Err, "must be set together") {
		t.Fatalf("lone VAULT_CLIENT_CERT: %+v", st)
	}
}

func TestLookupMalformedResponses(t *testing.T) {
	for name, body := range map[string]string{
		"not json":  `<html>`,
		"bad ttl":   `{"data":{"ttl":"soon"}}`,
		"no errors": ``,
	} {
		code := http.StatusOK
		if name == "no errors" {
			code = http.StatusInternalServerError
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(code)
			_, _ = w.Write([]byte(body))
		}))
		if st := Lookup(srv.URL, "", "tok"); st.Valid || st.Err == "" {
			t.Errorf("%s: want an error, got %+v", name, st)
		}
		srv.Close()
	}
	if st := Lookup("http://bad host", "", "tok"); st.Valid {
		t.Error("malformed address accepted")
	}
}

// TestLookupExpireTime (joemiller#13): the absolute expiry is what the user
// needs; "renewable" alone is misleading when renewals no longer extend.
func TestLookupExpireTime(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Vault-Token") == "root" {
			_, _ = w.Write([]byte(`{"data":{"ttl":0,"expire_time":null,"renewable":false}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"ttl":3600,"expire_time":"2026-12-20T15:04:05.123456Z","renewable":true}}`))
	}))
	defer srv.Close()

	st := Lookup(srv.URL, "", "tok")
	if want := time.Date(2026, 12, 20, 15, 4, 5, 123456000, time.UTC); !st.Expires.Equal(want) {
		t.Fatalf("Expires = %v, want %v", st.Expires, want)
	}
	if st := Lookup(srv.URL, "", "root"); !st.Expires.IsZero() {
		t.Fatalf("root token Expires = %v, want zero", st.Expires)
	}
}

// TestTLSEnvCAPathAndErrors covers the VAULT_CAPATH directory and the
// misconfigurations each TLS helper reports.
func TestTLSEnvCAPathAndErrors(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"ttl":60,"renewable":false}}`))
	}))
	defer srv.Close()
	clearTLSEnv(t)

	// A CA directory may hold non-PEM files next to the certificates.
	dir := t.TempDir()
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(filepath.Join(dir, "ca.pem"), caPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("not a cert"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VAULT_CAPATH", dir)
	if st := Lookup(srv.URL, "", "tok"); !st.Valid {
		t.Fatalf("https lookup with VAULT_CAPATH = %+v", st)
	}
	t.Setenv("VAULT_CAPATH", "")

	junk := filepath.Join(dir, "README")
	for name, tc := range map[string]struct {
		env  map[string]string
		want string
	}{
		"CACERT without PEM": {map[string]string{"VAULT_CACERT": junk}, "no PEM certificates found"},
		"bad CAPATH pattern": {map[string]string{"VAULT_CAPATH": "["}, "VAULT_CAPATH"},
		"invalid key pair":   {map[string]string{"VAULT_CLIENT_CERT": junk, "VAULT_CLIENT_KEY": junk}, "client certificate"},
	} {
		t.Run(name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if st := Lookup(srv.URL, "", "tok"); st.Valid || !strings.Contains(st.Err, tc.want) {
				t.Fatalf("Err = %q, want it to contain %q", st.Err, tc.want)
			}
		})
	}
}

// clearTLSEnv unsets every VAULT_* TLS variable for the test.
func clearTLSEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"VAULT_CACERT", "VAULT_CAPATH", "VAULT_CLIENT_CERT", "VAULT_CLIENT_KEY", "VAULT_SKIP_VERIFY", "VAULT_TLS_SERVER_NAME"} {
		t.Setenv(k, "")
	}
}
