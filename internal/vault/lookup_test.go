package vault

import (
	"net/http"
	"net/http/httptest"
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
