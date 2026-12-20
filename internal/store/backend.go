// Package store provides a small secret-storage abstraction for vth.
//
// Every backend stores Vault tokens keyed by a normalized VAULT_ADDR (see
// NormalizeAddr) under a single logical service name. This lets vth keep tokens
// for several Vault servers side by side and swap the underlying storage
// (OS keychain, encrypted file, pass) without touching the command layer.
package store

import (
	"errors"
	"fmt"
	"os"
	"runtime"
)

// service is the fixed keyring service/collection name under which all vth
// tokens are stored. The per-Vault key is the normalized VAULT_ADDR.
const service = "vth"

// ErrNotFound is returned by a Backend when no token exists for a key.
var ErrNotFound = errors.New("vth: token not found")

// Backend is a minimal secret store keyed by a normalized VAULT_ADDR.
type Backend interface {
	// Name returns a human-readable description of the backend.
	Name() string
	// Get returns the token for key, or ErrNotFound.
	Get(key string) (string, error)
	// Set stores value for key, overwriting any existing token.
	Set(key, value string) error
	// Delete removes the token for key; ErrNotFound if it does not exist.
	Delete(key string) error
	// List returns all stored keys (normalized VAULT_ADDRs).
	List() ([]string, error)
}

// Backend kind identifiers accepted by Open.
const (
	KindAuto = "auto"
	KindOS   = "os"
	KindFile = "file"
	KindPass = "pass"
)

// Open returns the backend for the given kind. An empty kind or KindAuto picks
// the best available backend for the platform.
func Open(kind string) (Backend, error) {
	switch kind {
	case "", KindAuto:
		return openAuto()
	case KindOS, "keychain", "keyring", "wincred", "secret-service":
		return osKeyring{}, nil
	case KindFile:
		return newFileBackend()
	case KindPass:
		return newPassBackend()
	default:
		return nil, fmt.Errorf("unknown backend %q (want auto|os|file|pass)", kind)
	}
}

// Kinds lists the concrete backends in the order auto prefers them.
var Kinds = []string{KindOS, KindFile, KindPass}

// openAuto picks the OS keyring. Only when the encrypted-file backend is
// configured (VTH_FILE_PASSPHRASE set) does it probe the keyring and fall back
// to the file, e.g. on a headless Linux box without Secret Service; otherwise
// it adds no probe to every `vault` command.
func openAuto() (Backend, error) {
	osb := osKeyring{}
	if os.Getenv(EnvFilePassphrase) == "" || Probe(osb) == nil {
		return osb, nil
	}
	return newFileBackend()
}

// Probe reports whether b can actually be used right now, beyond being
// constructed: for the OS keyring, whether the secret service answers.
func Probe(b Backend) error {
	if p, ok := b.(interface{ probe() error }); ok {
		return p.probe()
	}
	return nil
}

// osBackendName returns the platform-specific OS keyring label.
func osBackendName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS Keychain"
	case "windows":
		return "Windows Credential Manager"
	default:
		return "Secret Service (dbus)"
	}
}
