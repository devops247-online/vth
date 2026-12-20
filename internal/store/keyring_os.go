package store

import (
	"errors"

	"github.com/zalando/go-keyring"
)

// osKeyring stores tokens in the OS-native secret store via zalando/go-keyring:
// macOS Keychain, Linux Secret Service (dbus), or Windows Credential Manager.
type osKeyring struct{}

func (osKeyring) Name() string { return osBackendName() }

func (osKeyring) Get(key string) (string, error) {
	v, err := keyring.Get(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return v, err
}

func (osKeyring) Set(key, value string) error {
	return keyring.Set(service, key, value)
}

func (osKeyring) Delete(key string) error {
	err := keyring.Delete(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (osKeyring) List() ([]string, error) {
	return keyring.ListUsers(service)
}

// probeKey is never stored; looking it up only checks that the keyring answers.
const probeKey = "__vth_probe__"

func (osKeyring) probe() error {
	_, err := keyring.Get(service, probeKey)
	if err == nil || errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
