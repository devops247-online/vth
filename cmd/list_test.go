package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/devops247-online/vth/internal/store"
)

// memBackend is an in-memory store.Backend, so timing tests measure lookups,
// not the file backend's key derivation.
type memBackend map[string]string

func (memBackend) Name() string { return "memory" }
func (m memBackend) Get(k string) (string, error) {
	if v, ok := m[k]; ok {
		return v, nil
	}
	return "", store.ErrNotFound
}
func (m memBackend) Set(k, v string) error { m[k] = v; return nil }
func (m memBackend) Delete(k string) error { delete(m, k); return nil }
func (memBackend) List() ([]string, error) { return nil, errors.New("unused") }

// TestExtendedLinesLookUpInParallel: each lookup may wait for a timeout, so
// several slow or unreachable servers must not add up, and the lines keep the
// order of the keys.
func TestExtendedLinesLookUpInParallel(t *testing.T) {
	const servers, delay = 4, 400 * time.Millisecond
	b := memBackend{}
	var keys, want []string
	for i := range servers {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(delay)
			fmt.Fprintf(w, `{"data":{"ttl":%d,"renewable":false}}`, (i+1)*60)
		}))
		t.Cleanup(srv.Close)
		b[srv.URL] = "tok"
		keys = append(keys, srv.URL)
		want = append(want, fmt.Sprintf("%s\tvalid  ttl=%dm0s  renewable=false", srv.URL, i+1))
	}
	keys = append(keys, "https://missing.example")
	want = append(want, "https://missing.example\t(error: token not found)")

	start := time.Now()
	got := extendedLines(b, keys)
	if elapsed := time.Since(start); elapsed > servers*delay/2 {
		t.Fatalf("took %v for %d servers of %v each: lookups ran one by one", elapsed, servers, delay)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d: %q", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}
