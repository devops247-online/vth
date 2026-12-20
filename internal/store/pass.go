package store

import (
	"bytes"
	"errors"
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

func (passBackend) Get(key string) (string, error) {
	var out, errb bytes.Buffer
	cmd := exec.Command("pass", "show", passEntry(key))
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		// `pass` exits non-zero when the entry does not exist.
		return "", ErrNotFound
	}
	// The secret is the first line of the entry.
	s := out.String()
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s, nil
}

func (passBackend) Set(key, value string) error {
	cmd := exec.Command("pass", "insert", "-m", "-f", passEntry(key))
	cmd.Stdin = strings.NewReader(value + "\n")
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (p passBackend) Delete(key string) error {
	if _, err := p.Get(key); errors.Is(err, ErrNotFound) {
		return ErrNotFound
	}
	cmd := exec.Command("pass", "rm", "-f", passEntry(key))
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (passBackend) List() ([]string, error) {
	dir := os.Getenv("PASSWORD_STORE_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, ".password-store")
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
