package store

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// passPrefix is the subtree under which vth stores entries in the password store.
const passPrefix = "vth"

// passBackend stores tokens with the `pass` CLI (GPG-encrypted, git-syncable).
// Each Vault key is url-escaped into a single leaf entry: vth/<escaped-key>.
type passBackend struct{}

func newPassBackend() (Backend, error) {
	if _, err := exec.LookPath("pass"); err != nil {
		return nil, errors.New("pass backend requires the `pass` CLI in PATH")
	}
	return passBackend{}, nil
}

func (passBackend) Name() string { return "pass (GPG)" }

func passEntry(key string) string { return passPrefix + "/" + url.QueryEscape(key) }

// passStoreDir is the password store root, as `pass` itself resolves it.
func passStoreDir() (string, error) {
	if dir := os.Getenv("PASSWORD_STORE_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".password-store"), nil
}

// passExists reports whether the entry for key is in the store. Checking the
// file lets vth tell "no token" apart from a failing gpg or pass.
func passExists(key string) (bool, error) {
	dir, err := passStoreDir()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(filepath.Join(dir, passEntry(key)+".gpg"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// runPass runs `pass args...` with stdin, returning stdout; a failure carries
// pass's own stderr (gpg-agent locked, no secret key, ...).
func runPass(stdin string, args ...string) (string, error) {
	var out, errb bytes.Buffer
	cmd := exec.Command("pass", args...)
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(errb.String()); msg != "" {
			return "", fmt.Errorf("pass %s: %w: %s", args[0], err, msg)
		}
		return "", fmt.Errorf("pass %s: %w", args[0], err)
	}
	return out.String(), nil
}

func (passBackend) Get(key string) (string, error) {
	ok, err := passExists(key)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrNotFound
	}
	s, err := runPass("", "show", passEntry(key))
	if err != nil {
		return "", err
	}
	// The secret is the first line of the entry.
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s, nil
}

func (passBackend) Set(key, value string) error {
	_, err := runPass(value+"\n", "insert", "-m", "-f", passEntry(key))
	return err
}

func (passBackend) Delete(key string) error {
	ok, err := passExists(key)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	_, err = runPass("", "rm", "-f", passEntry(key))
	return err
}

func (passBackend) List() ([]string, error) {
	dir, err := passStoreDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Join(dir, passPrefix))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".gpg") {
			continue
		}
		k, err := url.QueryUnescape(strings.TrimSuffix(name, ".gpg"))
		if err != nil {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}
