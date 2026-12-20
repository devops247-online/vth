# vth — Vault Token Helper

[![CI](https://github.com/devops247-online/vth/actions/workflows/ci.yml/badge.svg)](https://github.com/devops247-online/vth/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fdevops247-online%2Fvth%2Fbadges%2Fcoverage.json)](https://github.com/devops247-online/vth/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/devops247-online/vth)](https://github.com/devops247-online/vth/releases)
[![License](https://img.shields.io/github/license/devops247-online/vth)](LICENSE)

`vth` is a [HashiCorp Vault token helper](https://developer.hashicorp.com/vault/docs/commands/token-helper)
that stores **one token per `VAULT_ADDR`** in your OS keychain.

Log in once (MFA included) and reuse that token in every shell, terminal tab and
pane — for **several Vault servers at the same time**. Switching servers is just
changing `VAULT_ADDR`.

Why: the default `~/.vault-token` holds a single token that is not keyed by address,
so logging in to Vault B overwrites Vault A. TOTP passcodes are single-use, so
re-logging in every tab means waiting for a new code each time.

## Install

```sh
brew install devops247-online/tap/vth
# or
go install github.com/devops247-online/vth@latest
```

vth does not depend on the `vault` formula (disabled in homebrew-core after the BUSL
license change). Install the vault CLI from HashiCorp's tap:
`brew install hashicorp/tap/vault`.

## Setup

```sh
vth enable            # writes token_helper = "/path/to/vth" to ~/.vault
unset VAULT_TOKEN     # an exported VAULT_TOKEN always wins over any token helper
```

Then use Vault as usual:

```sh
export VAULT_ADDR=https://vault-a.example.com
vault login -method=userpass username=me     # password + MFA once
# any other tab:
export VAULT_ADDR=https://vault-a.example.com
vault token lookup                           # no login needed
```

## Usage guide

**[docs/USAGE.md](docs/USAGE.md)** walks through real scenarios with copy-paste examples:

- [several Vault servers](docs/USAGE.md#several-vault-servers) at once, per-project
  addresses with direnv, [namespaces](docs/USAGE.md#namespaces-vault-enterprise-hcp-vault-dedicated)
  and servers behind a gateway path;
- [every login method](docs/USAGE.md#login-methods) (OIDC, userpass + MFA, LDAP, GitHub, token);
- [Terraform, consul-template, Ansible, curl](docs/USAGE.md#tools-that-do-not-use-token-helpers)
  and other tools that read only `VAULT_TOKEN`, via `vth exec`;
- [macOS, Linux desktop, headless servers, pass, Windows and WSL](docs/USAGE.md#storage-backends-by-platform);
- [migrating from `~/.vault-token`](docs/USAGE.md#migrating-to-vth),
  [troubleshooting](docs/USAGE.md#troubleshooting) and the
  [security model](docs/USAGE.md#security-model).

## Commands

| Command | Description |
|---|---|
| `vth enable` | Configure Vault to use vth (`~/.vault`, or `$VAULT_CONFIG_PATH`) |
| `vth get` / `store` / `erase` | Token-helper contract, invoked by the `vault` CLI |
| `vth list [-e]` | Stored Vault addresses; `-e` looks up validity, TTL, expiry, renewability |
| `vth exec -- <cmd>` | Run a tool that ignores token helpers with `VAULT_ADDR`/`VAULT_TOKEN` set; exits with its code |
| `vth env` | Print `export VAULT_ADDR=… VAULT_TOKEN=…` for `eval "$(vth env)"` (prefer `exec`) |
| `vth backends` | Available storage backends and the active one |
| `vth doctor` | Diagnose environment, storage key and backend availability |
| `vth completion <bash\|zsh\|fish\|powershell>` | Shell completion script (installed automatically by Homebrew) |
| `vth version` | Print version |

## Storage backends

Select with `--backend` or `VTH_BACKEND` (default `auto`). `auto` uses the OS keychain;
when `VTH_FILE_PASSPHRASE` is set and the keychain does not answer (for example a headless
Linux box without Secret Service), it falls back to the encrypted file. `vth backends`
shows which backends actually work.

| Backend | Where | Notes |
|---|---|---|
| `os` (default) | macOS Keychain, Linux Secret Service, Windows Credential Manager | via `zalando/go-keyring`, no cgo |
| `file` | `$VTH_FILE_PATH` (default `<config dir>/vth/store.enc`) | NaCl secretbox + scrypt; needs `VTH_FILE_PASSPHRASE`. For headless servers / CI |
| `pass` | `pass` store under `vth/` | GPG-encrypted, git-syncable; needs the `pass` CLI |

Platform notes (Linux Secret Service, headless servers, Windows, WSL) are in the
[usage guide](docs/USAGE.md#storage-backends-by-platform).

### Storage key

The key is the normalized `VAULT_ADDR`: scheme + lowercased host[:port] (the scheme's
default port is dropped) + the path prefix, if Vault sits behind a reverse proxy, without a
trailing slash. When `VAULT_NAMESPACE` is set, `#<namespace>` is appended, e.g.
`https://vault.example.com:8200#team/app` or `https://gw.example.com/vault-a`.

On macOS you can inspect entries with `security find-generic-password -s vth`.

### Always set `VAULT_ADDR`

Vault does not pass an address given with `-address` to token helpers, so vth only
knows the server from `VAULT_ADDR`. When it is empty, vth refuses to store a token
(`vault login` fails with a clear error) and hands out none, rather than guessing and
mixing up tokens of different servers. Export `VAULT_ADDR` instead of using `-address`.

If you mostly talk to one Vault without exporting `VAULT_ADDR` (for example a local one
at vault's default `https://127.0.0.1:8200`), opt in with `VTH_DEFAULT_ADDR=<address>`:
an empty `VAULT_ADDR` then means that address. Note that `vault -address=...` calls are
then filed under it too.

## Status

v0.1: macOS — GA; Linux / Windows — beta.

## Inspiration

vth is inspired by [joemiller/vault-token-helper](https://github.com/joemiller/vault-token-helper)
by Joe Miller: the idea of a token helper keyed by `VAULT_ADDR` with OS-keychain storage,
and its command model (`enable`, `get`/`store`/`erase`, `list`, `backends`). vth is a new
implementation written from scratch on current, actively maintained dependencies, and
adds an encrypted-file backend, a `pass` backend, namespace-aware keys and `doctor`.

Thanks also to [zalando/go-keyring](https://github.com/zalando/go-keyring), which powers
the OS keychain backend.

## License

MIT
