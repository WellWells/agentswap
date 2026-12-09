# agentswap

English | [繁體中文](README.zh-TW.md) | [简体中文](README.zh-CN.md)

[![ci](https://github.com/WellWells/agentswap/actions/workflows/ci.yml/badge.svg)](https://github.com/WellWells/agentswap/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/WellWells/agentswap)](https://github.com/WellWells/agentswap/releases/latest)
[![license](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

A fast, compact, privacy-first account switcher for Codex, Claude Code and the Antigravity CLI.

With more than one subscription, copying the login file back and forth only lasts a few days: the saved copy expires, and signing in again logs out the account you were using. agentswap keeps every saved account signed in, shows how much of each account's quota it has used and when it resets, and switches with one command. Only the login changes; the rest of your agent's settings stay as they are. agentswap encrypts your saved account snapshots on this machine.

![agentswap status: 5-hour and weekly usage for every saved Codex, Claude Code and Antigravity account](docs/agentswap-status.png)

One small program for macOS, Linux and Windows. Nothing else to install, nothing running in the background.

agentswap was inspired by claude-swap (`cswap`). It brings the same idea to Codex and the Antigravity CLI, keeps every saved account encrypted so only your user on this computer can open it, and comes as one program with nothing else to install. If you are moving over, `ccswap import` brings your accounts with you.

## Install

macOS / Linux:

```sh
curl -fsSL https://github.com/WellWells/agentswap/releases/latest/download/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://github.com/WellWells/agentswap/releases/latest/download/install.ps1 | iex
```

Homebrew (macOS / Linux):

```sh
brew install wellwells/tap/agentswap
```

The scripts install to `~/.local/bin` (Windows: `%LOCALAPPDATA%\agentswap\bin`, added to your PATH) together with the `cxswap`, `ccswap` and `agswap` commands. There is no security prompt to click through. `AGENTSWAP_VERSION=v1.0.0` pins a version, `AGENTSWAP_INSTALL_DIR` changes the folder.

With Go: `go install github.com/WellWells/agentswap/cmd/agentswap@latest`, then `agentswap link`.

`agentswap update` installs the latest release (Homebrew: `brew upgrade agentswap`). When a new release is out, agentswap mentions it in one line.

## Uninstall

Removing agentswap does not sign you out of any agent; the account in use stays signed in.

**macOS / Linux**, installed with the script:

```sh
agentswap unlink                  # remove cxswap, ccswap and the other commands
rm ~/.local/bin/agentswap
```

**Homebrew**:

```sh
brew uninstall agentswap
```

**Windows**, in PowerShell. This deletes the program folder, which also holds `cxswap`, `ccswap` and the other commands, and removes it from your user PATH:

```powershell
Remove-Item -Recurse -Force "$env:LOCALAPPDATA\agentswap"
$key = Get-Item HKCU:\Environment
$path = ($key.GetValue('Path', '', 'DoNotExpandEnvironmentNames') -split ';' | Where-Object { $_ -and $_ -ne "$env:LOCALAPPDATA\agentswap\bin" }) -join ';'
Set-ItemProperty HKCU:\Environment Path $path -Type $key.GetValueKind('Path')
```

If you installed with `AGENTSWAP_INSTALL_DIR`, use that folder instead.

**Saved accounts** stay until you delete them. If you set `AGENTSWAP_HOME`, delete that folder instead.

```sh
rm -rf ~/.agentswap                                   # macOS / Linux
```

```powershell
Remove-Item -Recurse -Force "$HOME\.agentswap"        # Windows
```

**Encryption key**: Windows has nothing else to remove. On macOS and Linux the key stays in the system keyring:

```sh
security delete-generic-password -s agentswap -a vault-key   # macOS
secret-tool clear service agentswap key vault                # Linux
```

## Getting started

Run `agentswap login` to choose an agent, or specify one directly, for example `agentswap login claude work`.

### Codex

```sh
cxswap add work          # save the account you are signed in to
cxswap login personal    # sign in to another account and save it
cxswap list
```

```text
Codex accounts

  #  Account                      Plan  Switch with
  1  work <dev@example.com>       team  ● active
  2  personal <alex@example.org>  plus  cxswap 2
  3  side <alex@example.net>      pro   cxswap 3

Switch with `cxswap <number>`. Numbers follow the order accounts were added and shift up when one is removed.
You can also use an alias or email (`cxswap <alias|email>`); `cxswap -` switches back to the previous account.
```

```sh
cxswap 2                 # switch to #2
cxswap -                 # and back
```

Restart Codex after switching; if it is still running, `cxswap` offers to close it. Codex set to keep its login in the system keyring is not supported yet.

Use `cxswap login` to add an account in a temporary Codex profile. Running `codex login`, `codex logout`, or `/logout` inside your usual Codex session can revoke its ChatGPT refresh token. Any saved copy of that token also stops working. Run `cxswap login` for the affected account to sign in again. API keys remain valid.

### Claude Code

```sh
ccswap add work          # save the account you are signed in to
ccswap login personal    # sign in and save another subscription
ccswap status
ccswap 2                 # running sessions pick it up on their next request
```

`ccswap login` runs the official `claude auth login` in a temporary configuration directory and saves the account you sign in to. Your current Claude session keeps its account. Only the login is swapped; your settings and MCP servers stay as they are. Claude subscription logins only, not API keys.

Coming from claude-swap:

```sh
ccswap import            # choose 1) cswap, or run `ccswap import 1`
ccswap list              # check that every account came over
cswap purge              # then remove the copies claude-swap kept
```

Aliases come along, and accounts you already saved are skipped. Stop using cswap afterwards: both tools would keep refreshing the same logins and sign each other out.

### Antigravity CLI

```sh
agswap add work          # save the account you are signed in to
agswap login personal    # sign in, save and use another account
agswap list
agswap 2                 # offers to close running agy first
```

`agswap login` saves the current account, clears its entry from the system keyring, and opens agy for sign-in. If you exit without signing in, agentswap restores the original entry. Press Ctrl+D to exit agy and save the new active account. Use `agswap -` to return to the previous account. This flow requires agy to store its login in the system keyring. agy only picks up a new login when it starts, so `agswap` asks to close every running agy, `agy remote-control` included, and cancels the switch if you say no. The desktop app is not supported yet.

### Another computer

```sh
agentswap export accounts.json   # asks for a passphrase twice
agentswap import accounts.json   # on the other computer
```

The file is encrypted with your passphrase (at least 8 characters, not shown as you type). `cxswap export` and the other agent commands export just that agent. Accounts already saved on the other computer are kept if they still work and replaced if their login has expired; the account signed in there is left alone. Delete the file once it has been imported. This is for moving accounts. Codex and Claude Code renew their logins on their own (Claude about every 8 hours, Codex about every 10 days), and each renewal signs out the same login on the other computer. To use an account on both computers, sign in on each one (`cxswap login`, `ccswap login`). Antigravity logins do not have this problem.

## Commands

| Agent | Commands |
|---|---|
| OpenAI Codex | `cxswap`, `codexswap`, `agentswap codex` |
| Claude Code | `ccswap`, `claudeswap`, `agentswap claude` |
| Antigravity CLI (`agy`) | `agswap`, `agyswap`, `agentswap antigravity` |

Every agent has the same commands. `<account>` is the number from `list`, an alias, an email, or any unique part of one.

| Command | |
|---|---|
| `cxswap status [account]` | limits of every saved account, or just one, and which account has the most room left (`usage` is the same) |
| `cxswap list` | numbers, aliases, plans and which account is active |
| `cxswap <account>` | switch (also `cxswap switch <account>`); `--yes` closes running sessions without asking |
| `cxswap -` | switch back to the previous account |
| `cxswap add [alias]` | save the account you are signed in to |
| `agentswap login [agent] [alias]` | Sign in with the official CLI and save the account |
| `ccswap import` | Claude Code only: without a file, import accounts from claude-swap |
| `cxswap alias <account> [name]` | set an alias, or clear it |
| `cxswap rm <account>` | forget a saved account (it stays signed in) |
| `cxswap export <file>` | save the accounts to a file encrypted with a passphrase; `--plain` writes it unencrypted after two confirmations |
| `cxswap import <file>` | import accounts from an export file; saved accounts are replaced only if their login has expired |
| `agentswap status` | all agents at once |
| `agentswap export <file>`, `agentswap import <file>` | the same for all agents at once |
| `agentswap lang [language]` | English (`en`), Traditional Chinese (`zh-TW`) or Simplified Chinese (`zh-CN`); `auto` follows the system |

Run any command without arguments for its help.

| Environment variable | |
|---|---|
| `AGENTSWAP_HOME` | where saved accounts live (default `~/.agentswap`) |
| `CODEX_HOME`, `CLAUDE_CONFIG_DIR` | respected the same way the agents respect them |
| `AGENTSWAP_LANG` | message language, overrides `agentswap lang` |
| `AGENTSWAP_NO_UPDATE_CHECK` | set to anything to skip the release check |
| `NO_COLOR` | plain output |

## Terminal sessions and scripting

`ccswap run work` starts Claude for the saved account named `work` in this terminal. On the first run, sign in with the matching Claude account. Claude keeps a separate login, settings, and conversation history for this profile. Later runs reuse it. Arguments after `--` go to Claude, for example `ccswap run work -- --resume`.

Use `ccswap map work .` in a project, then `ccswap run` anywhere under it. The closest mapping wins. `ccswap map` lists mappings and `ccswap unmap .` removes one. Without a mapping, a bare run starts Claude normally. Mappings and isolated profiles stay on this machine. To sign an isolated profile out before removing its saved account, run `ccswap run work -- auth logout`.

- `agentswap status --json` returns schema version 1 and a `providers` array. Each provider lists accounts, reading status and source, timestamps, quota windows, and a recommendation when applicable. A provider-level failure gives a nonzero exit code and preserves the other results. `cxswap list --json` returns account metadata without querying quotas.
- `agentswap status --cached --json` reads saved usage without contacting providers or refreshing credentials. Check `observedAt`, `status`, and `retryAt` before acting. After a rate limit the previous reading remains visible. Older readings are excluded from recommendations.
- `ccswap status --model Fable` recommends among accounts with a reading for that model, considering both its quota and the general limits. A missing model reading is unknown.
- `ccswap repair work backup.json` restores only the selected saved login from an agentswap export. Use another account as the current login first. Claude recovery verifies the account and organization with Anthropic. Switch to the recovered account when ready. A first Claude login saved offline is marked pending until Anthropic confirms the account and organization.

## Privacy

agentswap has no server, no sign-up and no telemetry. Here is everything it does with your logins:

- **On your computer**, saved accounts live in `~/.agentswap`, encrypted with a key that only your user on this computer can use, kept by the system: Windows itself, the Keychain on macOS, the keyring on Linux. Copied to another computer, they cannot be opened; `agentswap export` moves them in a file encrypted with a passphrase you choose. On Linux without a keyring, agentswap uses a key file instead and tells you so.
- Isolated `ccswap run` profiles use Claude Code’s native credential storage. The local usage cache stores quota readings, timestamps and error codes without tokens.
- **On the network**, each token goes only to its issuer to read usage, renew the login or verify which Claude account and organization own it:

  | Agent | Hosts |
  |---|---|
  | Codex | `chatgpt.com`, `auth.openai.com` |
  | Claude Code | `api.anthropic.com`, `platform.claude.com` |
  | Antigravity CLI | `cloudcode-pa.googleapis.com`, `oauth2.googleapis.com` |

  The only other connection is the release check on `github.com`, which carries no token. `AGENTSWAP_NO_UPDATE_CHECK=1` turns it off.
- **Before replacing your current login**, agentswap keeps an encrypted backup of it. Only the latest five are kept.
- **Open source** under the MIT License, with no third-party code.

## Contributing

Questions, bug reports and pull requests are welcome. The [bug report form](https://github.com/WellWells/agentswap/issues/new?template=bug_report.yml) asks for the details that usually matter, and [feature requests](https://github.com/WellWells/agentswap/issues/new?template=feature_request.yml) are the place to suggest another agent. See [CONTRIBUTING.md](CONTRIBUTING.md) for building and testing, and [SECURITY.md](SECURITY.md) for reporting anything that could expose tokens. Writing in English or Chinese is fine.

## License

Copyright 2026 [WellsTsai](https://wellstsai.com). [MIT License](LICENSE), see [NOTICE](NOTICE).

agentswap is not affiliated with OpenAI, Anthropic or Google.
