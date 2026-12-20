package store

import "testing"

func TestNormalizeAddr(t *testing.T) {
	cases := []struct{ addr, ns, want string }{
		{"https://vault.example.com:8200", "", "https://vault.example.com:8200"},
		{"https://Vault.Example.com:8200/", "", "https://vault.example.com:8200"},
		{"https://vault:8200", "team/app", "https://vault:8200#team/app"},
		{"http://127.0.0.1:8200/", "", "http://127.0.0.1:8200"},
		// A path prefix (Vault behind a reverse proxy) is part of the address:
		// vault sends requests to <addr path>/v1/..., so it must stay in the key.
		{"https://gw.example.com/vault-a", "", "https://gw.example.com/vault-a"},
		{"https://GW.example.com/vault-b/", "", "https://gw.example.com/vault-b"},
		{"https://gw.example.com//vault-a/./", "", "https://gw.example.com/vault-a"},
		{"https://gw.example.com:443/Team/Vault?x=1", "ns", "https://gw.example.com/Team/Vault#ns"},
		{"", "", DefaultAddr},
		{"  https://vault:8200  ", "  ns  ", "https://vault:8200#ns"},
		// Default ports name the same server as no port.
		{"https://vault.example.com:443", "", "https://vault.example.com"},
		{"http://vault.example.com:80/", "", "http://vault.example.com"},
		{"http://vault.example.com:443", "", "http://vault.example.com:443"},
		{"https://[::1]:443", "", "https://[::1]"},
		{"https://[::1]:8200", "", "https://[::1]:8200"},
	}
	for _, c := range cases {
		got, err := NormalizeAddr(c.addr, c.ns)
		if err != nil {
			t.Fatalf("NormalizeAddr(%q,%q): %v", c.addr, c.ns, err)
		}
		if got != c.want {
			t.Errorf("NormalizeAddr(%q,%q) = %q, want %q", c.addr, c.ns, got, c.want)
		}
	}
}

func TestSplitKey(t *testing.T) {
	if a, ns := SplitKey("https://vault:8200#team/app"); a != "https://vault:8200" || ns != "team/app" {
		t.Fatalf("SplitKey ns case = %q,%q", a, ns)
	}
	if a, ns := SplitKey("https://vault:8200"); a != "https://vault:8200" || ns != "" {
		t.Fatalf("SplitKey plain case = %q,%q", a, ns)
	}
}

func TestNormalizeAddrRejectsMalformed(t *testing.T) {
	for _, addr := range []string{"http://[::1", "vault:8200", "/just/a/path"} {
		if _, err := NormalizeAddr(addr, ""); err == nil {
			t.Errorf("NormalizeAddr(%q): want error", addr)
		}
	}
}
