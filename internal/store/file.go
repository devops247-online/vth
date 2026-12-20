package store

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/crypto/nacl/secretbox"
	"golang.org/x/crypto/scrypt"
)

// Environment variables controlling the encrypted-file backend.
const (
	EnvFilePassphrase = "VTH_FILE_PASSPHRASE"
	EnvFilePath       = "VTH_FILE_PATH"
)

const (
	saltLen  = 16
	nonceLen = 24
)

// fileBackend keeps all tokens in a single file encrypted with NaCl secretbox,
// using a key derived from a passphrase via scrypt. It needs no OS keyring, so
// it works on headless servers and in CI. File layout: salt | nonce | box.
type fileBackend struct {
	path string
	pass []byte
}

func newFileBackend() (Backend, error) {
	pass := os.Getenv(EnvFilePassphrase)
	if pass == "" {
		return nil, fmt.Errorf("file backend requires %s to be set", EnvFilePassphrase)
	}
	path := os.Getenv(EnvFilePath)
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(dir, "vth", "store.enc")
	}
	return &fileBackend{path: path, pass: []byte(pass)}, nil
}

func (f *fileBackend) Name() string { return "encrypted-file (" + f.path + ")" }

func deriveKey(pass, salt []byte) (*[32]byte, error) {
	dk, err := scrypt.Key(pass, salt, 1<<15, 8, 1, 32)
	if err != nil {
		return nil, err
	}
	var key [32]byte
	copy(key[:], dk)
	return &key, nil
}

func (f *fileBackend) load() (map[string]string, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) < saltLen+nonceLen+secretbox.Overhead {
		return nil, errors.New("vth: store file is corrupt or truncated")
	}
	var salt [saltLen]byte
	var nonce [nonceLen]byte
	copy(salt[:], data[:saltLen])
	copy(nonce[:], data[saltLen:saltLen+nonceLen])
	key, err := deriveKey(f.pass, salt[:])
	if err != nil {
		return nil, err
	}
	plain, ok := secretbox.Open(nil, data[saltLen+nonceLen:], &nonce, key)
	if !ok {
		return nil, errors.New("vth: cannot decrypt store (wrong passphrase?)")
	}
	m := map[string]string{}
	if err := json.Unmarshal(plain, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (f *fileBackend) save(m map[string]string) error {
	plain, err := json.Marshal(m)
	if err != nil {
		return err
	}
	var salt [saltLen]byte
	var nonce [nonceLen]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return err
	}
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	key, err := deriveKey(f.pass, salt[:])
	if err != nil {
		return err
	}
	sealed := secretbox.Seal(nil, plain, &nonce, key)

	buf := make([]byte, 0, saltLen+nonceLen+len(sealed))
	buf = append(buf, salt[:]...)
	buf = append(buf, nonce[:]...)
	buf = append(buf, sealed...)

	// A unique temp file in the same directory, synced before the atomic
	// rename, so a crash or a concurrent writer never leaves a torn store.
	tmp, err := os.CreateTemp(filepath.Dir(f.path), ".store-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op once renamed
	if _, err := tmp.Write(buf); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f.path)
}

// update runs fn on the decrypted store under an exclusive lock held across
// load and save, so concurrent writers (parallel `vault login`s) never lose
// each other's tokens. fn returning an error aborts without saving.
func (f *fileBackend) update(fn func(m map[string]string) error) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	lf, err := os.OpenFile(f.path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = lf.Close() }()
	if err := lockFile(lf); err != nil {
		return fmt.Errorf("vth: lock store: %w", err)
	}
	defer unlockFile(lf) //nolint:errcheck // released on Close anyway

	m, err := f.load()
	if err != nil {
		return err
	}
	if err := fn(m); err != nil {
		return err
	}
	return f.save(m)
}

func (f *fileBackend) Get(key string) (string, error) {
	m, err := f.load()
	if err != nil {
		return "", err
	}
	v, ok := m[key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

func (f *fileBackend) Set(key, value string) error {
	return f.update(func(m map[string]string) error {
		m[key] = value
		return nil
	})
}

func (f *fileBackend) Delete(key string) error {
	return f.update(func(m map[string]string) error {
		if _, ok := m[key]; !ok {
			return ErrNotFound
		}
		delete(m, key)
		return nil
	})
}

func (f *fileBackend) List() ([]string, error) {
	m, err := f.load()
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

// probe checks that the store, if present, decrypts with the passphrase.
func (f *fileBackend) probe() error {
	_, err := f.load()
	return err
}
