# vth usage guide

Worked scenarios for [vth](../README.md), the Vault token helper that keeps one token per
`VAULT_ADDR` in your OS keychain. Every snippet is copy-paste ready; replace the example
hostnames with yours.

- [How it works in 30 seconds](#how-it-works-in-30-seconds)
- [Getting started](#getting-started)
- [Daily work](#daily-work)
  - [See what you are logged in to](#see-what-you-are-logged-in-to)
  - [Renew a token](#renew-a-token)
  - [When a token expires](#when-a-token-expires)
  - [Log out](#log-out)
  - [Sign in to the Vault web UI with the same token](#sign-in-to-the-vault-web-ui-with-the-same-token)
- [Several Vault servers](#several-vault-servers)
  - [Switch between servers](#switch-between-servers)
  - [One command against another server](#one-command-against-another-server)
  - [A Vault per project with direnv](#a-vault-per-project-with-direnv)
  - [Namespaces (Vault Enterprise, HCP Vault Dedicated)](#namespaces-vault-enterprise-hcp-vault-dedicated)
  - [Vault behind a path prefix or several on one host](#vault-behind-a-path-prefix-or-several-on-one-host)
- [Login methods](#login-methods)
- [Tools that do not use token helpers](#tools-that-do-not-use-token-helpers)
  - [vth exec](#vth-exec)
  - [vth env](#vth-env)
  - [Terraform](#terraform)
  - [consul-template and envconsul](#consul-template-and-envconsul)
  - [Ansible (community.hashi_vault)](#ansible-communityhashi_vault)
  - [curl and the HTTP API](#curl-and-the-http-api)
- [Storage backends by platform](#storage-backends-by-platform)
  - [macOS](#macos)
  - [Linux desktop](#linux-desktop)
  - [Headless Linux, SSH sessions, containers](#headless-linux-ssh-sessions-containers)
  - [pass (GPG, YubiKey, git sync)](#pass-gpg-yubikey-git-sync)
  - [Windows](#windows)
  - [WSL](#wsl)
  - [Choosing a backend explicitly](#choosing-a-backend-explicitly)
- [A local dev Vault](#a-local-dev-vault)
- [CI and automation](#ci-and-automation)
- [Migrating to vth](#migrating-to-vth)
- [Environment variables](#environment-variables)
- [Troubleshooting](#troubleshooting)
- [Security model](#security-model)
- [Disable or uninstall](#disable-or-uninstall)

## How it works in 30 seconds

The `vault` CLI asks a *token helper* for its token on every command, and hands it the
token after `vault login`. `vth enable` points Vault at vth. vth files each token under
the current `VAULT_ADDR` (plus `VAULT_NAMESPACE`), so:

- one login serves every terminal, tab, tmux pane and IDE shell with the same `VAULT_ADDR`;
- logging in to another server does not overwrite the first one;
- tokens live in the OS keychain, not in a plaintext `~/.vault-token`.

vth only knows what is in its environment. **Export `VAULT_ADDR`** (and `VAULT_NAMESPACE`
if you use namespaces); the `-address` and `-namespace` flags never reach token helpers.

## Getting started

```sh
brew install devops247-online/tap/vth   # or: go install github.com/devops247-online/vth@latest
brew install hashicorp/tap/vault        # the vault CLI, if you do not have it yet

vth enable          # writes token_helper = "/path/to/vth" to ~/.vault
unset VAULT_TOKEN   # an exported VAULT_TOKEN always wins over any token helper
```

Remove any `export VAULT_TOKEN=...` from your shell profile, and add your usual server:

```sh
# ~/.zshrc or ~/.bashrc
export VAULT_ADDR=https://vault.example.com
```

Log in once:

```sh
vault login -method=oidc     # or userpass, ldap, ... - see "Login methods"
```

Open a new tab: no login is needed.

```sh
vault token lookup
vault kv get secret/app
```

Check the setup at any time:

```console
$ vth doctor
VAULT_ADDR:      https://vault.example.com
VAULT_NAMESPACE: -
storage key:     https://vault.example.com

backends:
  [ok] os    macOS Keychain
  [x]  file  unavailable: file backend requires VTH_FILE_PASSPHRASE to be set
  [x]  pass  unavailable: pass backend requires the `pass` CLI in PATH

active backend (--backend=auto): macOS Keychain
```

## Daily work

### See what you are logged in to

```console
$ vth list
https://vault.example.com
https://vault.stage.example.com

$ vth list -e
https://vault.example.com        valid  ttl=7h42m10s  expires=2026-12-20T18:30:00Z  renewable=true
https://vault.stage.example.com  unreachable/invalid (HTTP 403: permission denied; invalid token)
```

`list` prints only keys, one per line, so it is safe to pipe. `list -e` asks each Vault
about its token (`lookup-self`) and shows validity, remaining TTL, absolute expiry and
whether it can be renewed. A token with no expiry shows `ttl=never`.

### Renew a token

```sh
vault token renew      # extends the stored token; vth keeps the same token
```

Renewal cannot go past the token's max TTL. After that, log in again.

### When a token expires

Vault rejects it with `permission denied`. vth still holds the old token until you
replace it, and `vth list -e` marks it invalid. Log in again; the new token overwrites
the old one for that `VAULT_ADDR` only:

```sh
vault login -method=oidc
```

### Log out

`vault token revoke -self` revokes the token on the server **but does not remove it from
the token helper**. Remove it too:

```sh
vault token revoke -self && vth erase
```

`vth erase` alone forgets the token locally without revoking it.

### Sign in to the Vault web UI with the same token

Copy the token to the clipboard instead of logging in again (another TOTP code):

```sh
vth get | pbcopy                    # macOS
vth get | wl-copy                   # Linux, Wayland
vth get | xclip -selection clipboard  # Linux, X11
vth get | Set-Clipboard             # Windows PowerShell
```

Then choose the **Token** method in the UI and paste.

## Several Vault servers

### Switch between servers

Every server keeps its own token. Switching is just changing `VAULT_ADDR`:

```sh
export VAULT_ADDR=https://vault.example.com
vault login -method=oidc
export VAULT_ADDR=https://vault.stage.example.com
vault login -method=oidc

export VAULT_ADDR=https://vault.example.com
vault token lookup        # still logged in to prod
```

Shell shortcuts make it one word:

```sh
# ~/.zshrc or ~/.bashrc
vprod()  { export VAULT_ADDR=https://vault.example.com; unset VAULT_NAMESPACE; }
vstage() { export VAULT_ADDR=https://vault.stage.example.com; unset VAULT_NAMESPACE; }
```

```fish
# ~/.config/fish/config.fish
function vprod;  set -gx VAULT_ADDR https://vault.example.com; set -e VAULT_NAMESPACE; end
function vstage; set -gx VAULT_ADDR https://vault.stage.example.com; set -e VAULT_NAMESPACE; end
```

### One command against another server

Set the variables for a single command; your shell stays where it was:

```sh
VAULT_ADDR=https://vault.stage.example.com vault kv get secret/app
```

Do not use `vault -address=...` for this: Vault does not pass the flag to token helpers,
so vth would see the other `VAULT_ADDR` and hand out the wrong server's token (or none).

### A Vault per project with direnv

With [direnv](https://direnv.net/), each repository selects its Vault when you `cd` into it:

```sh
# project/.envrc
export VAULT_ADDR=https://vault.example.com
export VAULT_NAMESPACE=team/payments
```

```sh
direnv allow
```

The first `vault login` inside the project stores the token for that address and
namespace; every later shell in the project reuses it.

### Namespaces (Vault Enterprise, HCP Vault Dedicated)

The namespace is part of the storage key, so you can be logged in to several namespaces
of the same server at once:

```sh
export VAULT_ADDR=https://vault.example.com
export VAULT_NAMESPACE=team/app
vault login -method=oidc           # stored as https://vault.example.com#team/app

export VAULT_NAMESPACE=team/data
vault login -method=oidc           # stored as https://vault.example.com#team/data
```

HCP Vault Dedicated puts everything under the `admin` namespace:

```sh
export VAULT_ADDR=https://my-cluster.vault.hashicorp.cloud:8200
export VAULT_NAMESPACE=admin
```

Use the environment variable, not `-namespace`, which does not reach token helpers.

### Vault behind a path prefix or several on one host

The storage key keeps the path and the port, so these are three separate tokens:

```sh
VAULT_ADDR=https://gateway.example.com/vault-a
VAULT_ADDR=https://gateway.example.com/vault-b
VAULT_ADDR=https://vault.example.com:8300
```

The key is normalized: the host is lowercased, the scheme's default port (443, 80) and a
trailing slash are dropped. `https://Vault.example.com:443/` and `https://vault.example.com`
share one token.

## Login methods

vth stores whatever token `vault login` produces, so every auth method works the same way:

```sh
vault login -method=userpass username=me   # prompts for the password, then the TOTP code if MFA is on
vault login -method=oidc role=engineer     # opens the browser
vault login -method=ldap username=me
vault login -method=github                 # prompts for a GitHub token
vault login                                # prompts for an existing token
```

With MFA this is the main benefit: you type the passcode once, not once per terminal.

Avoid `vault login <token>` and `password=...` on the command line: they end up in your
shell history. Let Vault prompt.

To log in **without** storing the token (for a quick one-off check), use `-no-store`;
Vault prints the token and leaves the helper untouched:

```sh
vault login -no-store -method=userpass username=me
```

## Tools that do not use token helpers

Many Vault integrations read only `VAULT_TOKEN` (and sometimes `~/.vault-token`, which vth
does not write). Two commands bridge them.

### vth exec

Runs one command with `VAULT_ADDR` and `VAULT_TOKEN` for the current Vault. The token
exists only in that process and its children, and vth exits with the command's exit code:

```sh
vth exec -- ./deploy.sh
vth exec -- consul-template -template "app.tpl:app.conf" -once
```

If there is no stored token for the current `VAULT_ADDR`, vth refuses to run the command
and asks you to `vault login` first, instead of running the tool unauthenticated.

### vth env

Prints `export` lines for POSIX shells:

```console
$ vth env
export VAULT_ADDR='https://vault.example.com'
export VAULT_TOKEN='hvs.…'

$ eval "$(vth env)"
```

The token then stays in your shell (and every process it starts) until you `unset
VAULT_TOKEN`, and while it is set it overrides vth for every `vault` command. Prefer
`vth exec`.

### Terraform

The Terraform Vault provider reads the token helper from `~/.vault` itself, after the
provider's `token` argument and `VAULT_TOKEN`. It works with vth as long as
`VAULT_ADDR` is **exported**:

```sh
export VAULT_ADDR=https://vault.example.com
terraform plan
```

```hcl
provider "vault" {}   # address and token come from the environment and vth
```

If you set `address` only inside the `provider` block, vth does not see it and Terraform
fails with `no vault token set on Client`. Keep the address in `VAULT_ADDR`, or run
`vth exec -- terraform plan`.

### consul-template and envconsul

They read `VAULT_TOKEN` (consul-template also falls back to `~/.vault-token`), not token
helpers:

```sh
vth exec -- consul-template -config consul-template.hcl
vth exec -- envconsul -secret secret/data/app ./app
```

### Ansible (community.hashi_vault)

The `token` auth method reads the `token` option, `ANSIBLE_HASHI_VAULT_TOKEN`,
`VAULT_TOKEN`, then a `.vault-token` file. Run the playbook through vth:

```sh
vth exec -- ansible-playbook site.yml
```

### curl and the HTTP API

```sh
vth exec -- sh -c 'curl -sS -H "X-Vault-Token: $VAULT_TOKEN" "$VAULT_ADDR/v1/auth/token/lookup-self"'
```

Single quotes matter: the variables must expand inside the child, not in your shell.

## Storage backends by platform

`--backend` or `VTH_BACKEND` selects one of `auto` (default), `os`, `file` and `pass`.
`auto` uses the OS keychain and falls back to the encrypted file when the keychain does
not answer and `VTH_FILE_PASSPHRASE` is set. `vth backends` shows which ones work here.

### macOS

Tokens go to the login Keychain as generic passwords with the service `vth` and the
storage key as the account. vth talks to the Keychain through `/usr/bin/security`, so
upgrading vth does not trigger "allow access" prompts, and the token never appears in
`ps`.

```sh
security find-generic-password -s vth                        # list entries
security find-generic-password -s vth -a https://vault.example.com -w   # print one token
```

### Linux desktop

The `os` backend uses the Secret Service D-Bus API: GNOME Keyring, KWallet (KDE Frameworks
5.97 or later) or KeePassXC with Secret Service integration enabled. Inspect entries with
`secret-tool search service vth` (package `libsecret-tools`) or Seahorse.

If `vth backends` reports `os` as unavailable, the Secret Service is not running in your
session; see [Troubleshooting](#troubleshooting).

### Headless Linux, SSH sessions, containers

Without a Secret Service, use the encrypted file. It needs a passphrase in the
environment of every `vault` command, so export it for the session:

```sh
read -rs VTH_FILE_PASSPHRASE && export VTH_FILE_PASSPHRASE   # type it once per session
export VAULT_ADDR=https://vault.example.com
vault login -method=userpass username=me
```

`auto` falls back to the file automatically once the passphrase is set; to force it, set
`VTH_BACKEND=file`. The file lives at `$VTH_FILE_PATH`, by default
`$XDG_CONFIG_HOME/vth/store.enc` (`~/.config/vth/store.enc`).

You can take the passphrase from another secret store instead of typing it, e.g.
`export VTH_FILE_PASSPHRASE="$(secret-tool lookup app vth)"` or a password-manager CLI.
Do not write it in plain text into `~/.bashrc`: anyone who can read the file and the store
can decrypt your tokens.

Tokens are per machine. Logging in on your laptop does not log you in on a server you SSH
into; that server keeps its own store.

### pass (GPG, YubiKey, git sync)

With [pass](https://www.passwordstore.org/), tokens are GPG-encrypted files, so a YubiKey
or smart card can guard them, and they sync with `pass git`:

```sh
export VTH_BACKEND=pass
vault login -method=oidc
pass ls vth          # entries are vth/<url-escaped storage key>
```

`PASSWORD_STORE_DIR` is honoured. Syncing tokens between machines means they share one
login; decide whether that is what you want.

### Windows

Tokens go to Windows Credential Manager (Generic credentials, target `vth:<storage key>`).
Download the `windows_amd64.zip` from the
[releases](https://github.com/devops247-online/vth/releases) or run
`go install github.com/devops247-online/vth@latest`, then in PowerShell:

```powershell
vth enable                                   # writes token_helper to %USERPROFILE%\.vault
Remove-Item Env:VAULT_TOKEN -ErrorAction SilentlyContinue
$env:VAULT_ADDR = "https://vault.example.com"
vault login -method=oidc
```

Make the address permanent for your user:

```powershell
[Environment]::SetEnvironmentVariable("VAULT_ADDR", "https://vault.example.com", "User")
```

### WSL

WSL usually has no running Secret Service, so `os` is unavailable inside it. Two options:

1. **Windows Credential Manager through `vth.exe`**: one store for Windows and WSL.
   Point vault in WSL at the Windows build and pass the Vault variables through
   [`WSLENV`](https://learn.microsoft.com/en-us/windows/wsl/filesystems#share-environment-variables-between-windows-and-wsl-with-wslenv),
   because Windows processes only see the variables it lists:

   ```sh
   # ~/.vault inside WSL
   token_helper = "/mnt/c/Users/me/bin/vth.exe"
   ```

   ```sh
   # ~/.bashrc inside WSL
   export WSLENV="VAULT_ADDR/u:VAULT_NAMESPACE/u:$WSLENV"
   ```

2. **The encrypted file inside WSL**: set `VTH_FILE_PASSPHRASE` as in
   [Headless Linux](#headless-linux-ssh-sessions-containers); `auto` falls back to it.

### Choosing a backend explicitly

```sh
export VTH_BACKEND=file      # for every command, including those vault runs
vth --backend os list        # one-off, for vth's own commands
```

Each backend is a separate store: a token saved with `file` is not visible with `os`.
Changing backends means logging in again (or copying tokens with `vth get` / `vth store`).

## A local dev Vault

`vault server -dev` listens on `http://127.0.0.1:8200` and prints a root token:

```sh
vault server -dev -dev-no-store-token &   # -dev-no-store-token: do not touch ~/.vault-token
export VAULT_ADDR=http://127.0.0.1:8200
vault login                               # paste the root token from the server output
```

If you work with a local Vault without exporting `VAULT_ADDR`, opt in to a default:

```sh
export VTH_DEFAULT_ADDR=http://127.0.0.1:8200
```

An empty `VAULT_ADDR` then means that address, and `vth doctor` shows
`storage key: http://127.0.0.1:8200 (VTH_DEFAULT_ADDR)`. Any `vault -address=...` call is
filed under the default too, so keep this to machines that talk to one Vault.

## CI and automation

vth is for people at a terminal. In CI, use the platform's identity instead of a stored
token: [JWT/OIDC auth](https://developer.hashicorp.com/vault/docs/auth/jwt) from GitHub
Actions or GitLab CI, AppRole, or a cloud auth method, and pass the result as
`VAULT_TOKEN` for that job only.

Scripts you run yourself need nothing special: `vault` inside a script uses vth like your
shell does, as long as `VAULT_ADDR` is exported. For tools that need `VAULT_TOKEN`, wrap
the script with `vth exec`.

## Migrating to vth

**From the default `~/.vault-token`**: keep your current session instead of logging in
again, then delete the plaintext file:

```sh
vth enable
export VAULT_ADDR=https://vault.example.com      # the server this token belongs to
vth store < ~/.vault-token
vault token lookup                               # works through vth
rm ~/.vault-token
```

**From joemiller/vault-token-helper or another helper**: `vth enable` replaces the
`token_helper` line in `~/.vault`. Tokens are not migrated; log in once per server.
Remove the old helper's entries from your keychain when you are done.

## Environment variables

| Variable | Used by | Meaning |
|---|---|---|
| `VAULT_ADDR` | vault, vth | The server; vth files tokens under it. Required unless `VTH_DEFAULT_ADDR` is set |
| `VAULT_NAMESPACE` | vault, vth | Appended to the storage key as `#<namespace>` |
| `VAULT_TOKEN` | vault | When set, vault ignores token helpers entirely. Keep it unset |
| `VAULT_CONFIG_PATH` | vault, vth | Vault CLI config file, default `~/.vault`; `vth enable` writes there |
| `VTH_BACKEND` | vth | `auto` (default), `os`, `file` or `pass` |
| `VTH_FILE_PASSPHRASE` | vth | Passphrase of the encrypted file; enables the `auto` fallback |
| `VTH_FILE_PATH` | vth | Encrypted file location, default `<user config dir>/vth/store.enc` |
| `VTH_DEFAULT_ADDR` | vth | Opt-in address used when `VAULT_ADDR` is empty |
| `PASSWORD_STORE_DIR` | vth (`pass`) | pass store location |
| `VAULT_CACERT`, `VAULT_CAPATH` | vault, `vth list -e` | CA for `https` servers |
| `VAULT_CLIENT_CERT`, `VAULT_CLIENT_KEY` | vault, `vth list -e` | Client certificate (both or neither) |
| `VAULT_SKIP_VERIFY` | vault, `vth list -e` | Disable TLS verification (avoid) |
| `VAULT_TLS_SERVER_NAME` | vault, `vth list -e` | SNI / expected certificate name |
| `HTTPS_PROXY`, `NO_PROXY` | vault, `vth list -e` | Proxy settings |

`vth list -e` reads the TLS variables only for `https://` addresses, so a `VAULT_CACERT`
meant for one server does not break lookups of plain-`http` dev servers.

## Troubleshooting

Start with `vth doctor`: it shows the address, namespace, storage key and which backends
work.

**`vault` asks me to log in in a new tab.**
The tab has a different `VAULT_ADDR` or `VAULT_NAMESPACE`, or none. Compare
`vth doctor` in both tabs; the `storage key` lines must match.

**`vault login` says `Error storing token: ... VAULT_ADDR is not set`.**
You used `-address` or left `VAULT_ADDR` empty. Vault logged you in but could not store
the token. `export VAULT_ADDR=...` and log in again, or see
[A local dev Vault](#a-local-dev-vault) for `VTH_DEFAULT_ADDR`.

**vth seems ignored: `vault` uses some other token.**
`VAULT_TOKEN` is set somewhere (`env | grep VAULT_TOKEN`); vault then skips token helpers.
Unset it and remove it from your shell profile. Also check that `~/.vault` (or
`$VAULT_CONFIG_PATH`) contains vth's `token_helper` line; run `vth enable` again after
moving the binary.

**`failed to get token helper` or `unknown error getting the external helper path`.**
The `token_helper` path in `~/.vault` no longer exists, e.g. after uninstalling or moving
vth. Run `vth enable` with the vth you want.

**`permission denied` with a token that worked yesterday.**
It expired or was revoked; `vth list -e` shows it as invalid. Log in again.

**Linux: `os` unavailable in `vth backends`.**
No Secret Service on the session bus: start GNOME Keyring or KWallet, or in a headless
session use the [encrypted file](#headless-linux-ssh-sessions-containers).

**`cannot decrypt store (wrong passphrase?)`.**
`VTH_FILE_PASSPHRASE` differs from the one the file was created with. There is no
recovery without it; delete the file (`$VTH_FILE_PATH`) and log in again.

**`vth list -e` shows `TLS settings from VAULT_* environment: ...`.**
A TLS variable points to a missing or invalid file. vault fails on it too; fix or unset it.

**A namespace token is missing.**
Namespaced tokens are filed under `<addr>#<namespace>`. A shell without `VAULT_NAMESPACE`
looks up a different key. Export the same namespace you logged in with.

## Security model

- **At rest**: tokens are in the OS keychain, a GPG-encrypted pass store, or a file
  encrypted with NaCl secretbox (XSalsa20-Poly1305) under a key derived by scrypt
  (N=2^15, r=8, p=1), mode 0600, written atomically under a file lock. Never in
  plaintext on disk.
- **In transit between processes**: tokens move over stdin/stdout pipes between vault
  and vth (and to `/usr/bin/security` on macOS). They never appear in command-line
  arguments, so `ps` does not show them.
- **`vth exec`**: the child process gets `VAULT_TOKEN` in its environment. Other
  processes of the same user can usually read another process's environment, as with
  any `VAULT_TOKEN`. `vth env` widens this to your whole shell session.
- **What vth does not protect against**: code running as your user can call `vth get`
  just like vault does. vth removes plaintext token files and cross-server mix-ups;
  short token TTLs and MFA remain your main protection.
- **Lookups**: `vth list -e` sends each token only to the Vault it was stored for, using
  Vault's own TLS settings.

## Disable or uninstall

Stop vault from using vth by removing the `token_helper` line:

```sh
sed -i.bak '/^[[:space:]]*token_helper[[:space:]]*=/d' ~/.vault
```

Forget every stored token (namespaced ones included):

```sh
vth list | while IFS= read -r key; do
  case $key in *'#'*) ns=${key#*#} ;; *) ns= ;; esac
  VAULT_ADDR=${key%%#*} VAULT_NAMESPACE=$ns vth erase
done
```

Revoke them on the servers first (`vault token revoke -self` per server) if they should
stop working, not just be forgotten. Then remove the binary:

```sh
brew uninstall vth      # or delete the binary you installed
```
