# agentswap

[English](README.md) | [繁體中文](README.zh-TW.md) | 简体中文

[![ci](https://github.com/WellWells/agentswap/actions/workflows/ci.yml/badge.svg)](https://github.com/WellWells/agentswap/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/WellWells/agentswap)](https://github.com/WellWells/agentswap/releases/latest)
[![license](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

快速、轻巧、隐私优先的账号切换工具，支持 Codex、Claude Code 和 Antigravity CLI。

有好几个订阅时，把登录文件复制来复制去撑不了几天：保存的那份很快就过期，重新登录又会把原来在用的账号登出。agentswap 让每个已保存的账号都保持登录，显示每个账号已用多少额度、何时重置，一条命令切换。只换登录，agent 的其他配置都不动。agentswap 会在这台电脑上加密保存账号快照。

![agentswap status：Codex、Claude Code、Antigravity 每个已保存账号的 5 小时与每周已用额度](docs/agentswap-status.zh-CN.png)

一个小程序，支持 macOS、Linux、Windows。不用另外安装任何东西，也不常驻后台。

agentswap 的灵感来自 claude-swap（`cswap`），把同样的做法扩展到 Codex 和 Antigravity CLI。每个已保存的账号都加密保存，只有这台电脑上的你能打开；整个工具就是一个程序，不需要另外安装其他东西。如果你要迁移过来，`ccswap import` 可以把账号一起带过来。

## 安装

macOS / Linux：

```sh
curl -fsSL https://github.com/WellWells/agentswap/releases/latest/download/install.sh | sh
```

Windows（PowerShell）：

```powershell
irm https://github.com/WellWells/agentswap/releases/latest/download/install.ps1 | iex
```

Homebrew（macOS / Linux）：

```sh
brew install wellwells/tap/agentswap
```

安装脚本会装到 `~/.local/bin`（Windows 是 `%LOCALAPPDATA%\agentswap\bin`，并加入 PATH），同时创建 `cxswap`、`ccswap`、`agswap` 等命令，不会弹出需要手动放行的安全提示。`AGENTSWAP_VERSION=v1.0.0` 可以指定版本，`AGENTSWAP_INSTALL_DIR` 可以更改安装目录。

用 Go 安装：`go install github.com/WellWells/agentswap/cmd/agentswap@latest`，再运行 `agentswap link`。

`agentswap update` 会更新到最新版（Homebrew 用 `brew upgrade agentswap`）。有新版本时，agentswap 会用一行字提醒你。

## 卸载

卸载 agentswap 不会登出任何 agent，当前使用的账号会保持登录。

**macOS / Linux**（用安装脚本安装）：

```sh
agentswap unlink                  # 移除 cxswap、ccswap 等命令
rm ~/.local/bin/agentswap
```

**Homebrew**：

```sh
brew uninstall agentswap
```

**Windows**（PowerShell）：删除程序目录（`cxswap`、`ccswap` 等命令也在里面），并从用户 PATH 中移除：

```powershell
Remove-Item -Recurse -Force "$env:LOCALAPPDATA\agentswap"
$key = Get-Item HKCU:\Environment
$path = ($key.GetValue('Path', '', 'DoNotExpandEnvironmentNames') -split ';' | Where-Object { $_ -and $_ -ne "$env:LOCALAPPDATA\agentswap\bin" }) -join ';'
Set-ItemProperty HKCU:\Environment Path $path -Type $key.GetValueKind('Path')
```

如果安装时用 `AGENTSWAP_INSTALL_DIR` 指定了其他目录，请改成那个目录。

**已保存的账号**会一直保留，直到你自己删除。设置了 `AGENTSWAP_HOME` 的话，请改删那个目录。

```sh
rm -rf ~/.agentswap                                   # macOS / Linux
```

```powershell
Remove-Item -Recurse -Force "$HOME\.agentswap"        # Windows
```

**加密密钥**：Windows 不需要另外处理。macOS 和 Linux 的密钥还留在系统的钥匙串里：

```sh
security delete-generic-password -s agentswap -a vault-key   # macOS
secret-tool clear service agentswap key vault                # Linux
```

## 快速上手

运行 `agentswap login` 可选择要登录的工具，也可以直接指定，例如 `agentswap login claude work`。

### Codex

```sh
cxswap add work          # 保存当前登录的账号
cxswap login personal    # 登录另一个账号并保存
cxswap list
```

```text
Codex 账号

  编号  账号                         套餐  切换命令
  1     work <dev@example.com>       team  ● 使用中
  2     personal <alex@example.org>  plus  cxswap 2
  3     side <alex@example.net>      pro   cxswap 3

切换账号：`cxswap <编号>`。编号按添加顺序排列，删除账号后，后面的编号会依次前移。
也可以用别名或 email 切换（`cxswap <别名|email>`）；`cxswap -` 切回上一个账号。
```

```sh
cxswap 2                 # 切换到 #2
cxswap -                 # 再切回来
```

切换后请重启 Codex；如果 Codex 还在运行，`cxswap` 会询问是否帮你关闭。Codex 设置为把登录信息存在系统钥匙串时，目前还不支持。

用 `cxswap login` 添加账号时，Codex 会在临时目录登录。直接运行 `codex login`、`codex logout`，或在 Codex 内输入 `/logout`，可能撤销当前 ChatGPT 登录的刷新令牌（refresh token）。已保存的同一份令牌也会失效，需要用 `cxswap login` 重新登录该账号。API key 仍然有效。

### Claude Code

```sh
ccswap add work          # 保存当前登录的账号
ccswap login personal    # 登录并保存另一个订阅账号
ccswap status
ccswap 2                 # 运行中的会话会在下一个请求改用新账号
```

`ccswap login` 会在临时配置目录运行官方 `claude auth login`，登录完成后自动保存账号。当前打开的 Claude Code 会继续使用原账号。切换只换登录，你的配置和 MCP 服务器都不会动。只支持 Claude 订阅登录，不支持 API key。

从 claude-swap 迁移过来：

```sh
ccswap import            # 选 1) cswap，或直接运行 `ccswap import 1`
ccswap list              # 确认账号都迁移过来了
cswap purge              # 再移除 claude-swap 留下的副本
```

别名会一起带过来，已经保存过的账号会跳过。迁移之后请不要再用 cswap：两个工具会刷新同一组登录，互相把对方登出。

### Antigravity CLI

```sh
agswap add work          # 保存当前登录的账号
agswap login personal    # 登录、保存并使用另一个账号
agswap list
agswap 2                 # 会先询问是否关闭运行中的 agy
```

`agswap login` 会先保存原账号，再清除系统钥匙串中当前的 agy 登录，让 agy 直接进入登录流程。如果未完成登录就退出，会恢复原账号。完成后按 Ctrl+D 退出，新账号会自动保存并成为当前账号。要切回原账号可用 `agswap -`。此流程适用于将登录信息保存在系统钥匙串的 agy。agy 只在启动时读取登录信息，所以 `agswap` 会询问是否关闭所有运行中的 agy（包括 `agy remote-control`），选否就取消切换。桌面版目前还不支持。

### 换到另一台电脑

```sh
agentswap export accounts.json   # 会要求输入两次密码
agentswap import accounts.json   # 在另一台电脑上运行
```

文件用你设置的密码加密（至少 8 个字符，输入时不会显示）。`cxswap export` 等各 agent 的命令只导出该 agent。另一台电脑上已保存的账号仍有效就保留，登录已失效才换成文件里的；当前登录的账号不会被改动。导入后请删除文件。导出导入是用来搬家的。Codex 与 Claude Code 会自动更新登录（Claude 约每 8 小时、Codex 约每 10 天），每次更新都会让另一台电脑上的同一份登录失效。同一个账号要在两台电脑使用，请在每台各自登录（`cxswap login`、`ccswap login`）。Antigravity 的登录没有这个问题。

## 命令

| Agent | 命令 |
|---|---|
| OpenAI Codex | `cxswap`、`codexswap`、`agentswap codex` |
| Claude Code | `ccswap`、`claudeswap`、`agentswap claude` |
| Antigravity CLI（`agy`） | `agswap`、`agyswap`、`agentswap antigravity` |

每个 agent 的命令都一样。`<account>` 可以是 `list` 里的编号、别名、邮箱，或其中任何不重复的片段。

| 命令 | 说明 |
|---|---|
| `cxswap status [account]` | 显示所有已保存账号的额度，或只显示一个，并标出剩余额度最多的账号（`usage` 相同） |
| `cxswap list` | 编号、别名、套餐，以及当前使用中的账号 |
| `cxswap <account>` | 切换（也可以写 `cxswap switch <account>`）；加 `--yes` 不询问直接关闭运行中的会话 |
| `cxswap -` | 切回上一个账号 |
| `cxswap add [alias]` | 保存当前登录的账号 |
| `agentswap login [agent] [alias]` | 通过官方 CLI 登录并保存账号 |
| `ccswap import` | 仅 Claude Code：不指定文件时，从 claude-swap 导入账号 |
| `cxswap alias <account> [name]` | 设置别名，不给名称则清除 |
| `cxswap rm <account>` | 移除已保存的账号（不会退出登录） |
| `cxswap export <file>` | 把账号导出为用密码加密的文件；`--plain` 经两次确认后以明文写出 |
| `cxswap import <file>` | 从导出文件导入账号；已保存的账号只有登录失效时才会被替换 |
| `agentswap status` | 一次显示所有 agent |
| `agentswap export <file>`、`agentswap import <file>` | 一次处理所有 agent |
| `agentswap lang [language]` | 英文（`en`）、繁体中文（`zh-TW`）或简体中文（`zh-CN`）；`auto` 跟随系统 |

任何命令不带参数运行，都会显示帮助。

| 环境变量 | 说明 |
|---|---|
| `AGENTSWAP_HOME` | 已保存账号的位置（默认 `~/.agentswap`） |
| `CODEX_HOME`、`CLAUDE_CONFIG_DIR` | 与 agent 本身的用法相同 |
| `AGENTSWAP_LANG` | 界面语言，优先于 `agentswap lang` |
| `AGENTSWAP_NO_UPDATE_CHECK` | 设置任意值即不检查新版本 |
| `NO_COLOR` | 不输出颜色 |

## 独立终端与脚本

`ccswap run work` 让当前终端使用已保存的 `work` 账号。首次需要用同一 Claude 账号登录，以后可以复用。Claude 会为它保存独立的登录、设置和对话记录。`--` 后的参数传给 Claude，例如 `ccswap run work -- --resume`。

在项目中执行 `ccswap map work .`，以后从子目录运行 `ccswap run` 会选用最近一级目录指定的账号。`ccswap map` 列出映射，`ccswap unmap .` 删除一条。目录未指定账号时会照常启动 Claude。映射和独立配置仅保存在本机。删除账号前，如需退出独立配置的登录，可运行 `ccswap run work -- auth logout`。

- `agentswap status --json` 输出版本 1 的 JSON。`providers` 包含各服务的账号、读数状态与来源、观测时间、各个时段和模型的额度，以及适用时的推荐。单个服务失败时返回非零退出码，其余服务的结果仍可读取。`cxswap list --json` 只列出账号资料。
- `agentswap status --cached --json` 只读本机用量，不连接服务商或刷新凭据。脚本可通过 `observedAt`、`status` 和 `retryAt` 查看测量时间及何时能重试。查询被限流时仍可查看上次读数，过期数据不参与推荐。
- `ccswap status --model Fable` 按指定模型和通用额度推荐账号，缺少该模型的读数时保留为未知。
- `ccswap repair work backup.json` 从 agentswap 导出文件中修复一个已保存的登录。请先切换到另一账号。修复 Claude 登录时会向 Anthropic 核对账号和组织，随后可自行切回。首次离线保存的 Claude 登录会标记为“待验证”，联网核对账号和组织后才能用于切换。

## 隐私

agentswap 没有服务器、无需注册、不收集任何使用数据。它对你的登录信息只做这些事：

- **在你的电脑上**：已保存的账号放在 `~/.agentswap`，用只有这台电脑的这个用户才能解开的密钥加密，密钥交给系统保管：Windows 本身、macOS 的钥匙串、Linux 的 keyring。文件复制到别的电脑也打不开；要迁移到别的电脑请用 `agentswap export`，以你设置的密码加密。Linux 没有 keyring 时，agentswap 会改用密钥文件，并明确告诉你。
- `ccswap run` 的独立登录由 Claude Code 通过平台原生方式保存。本地用量缓存只保存额度、时间及错误代码，不含 token。
- 每个 token 只会发给签发它的服务商，用于查询用量、续期或核对 Claude 账号和所属组织。连接对象如下。

  | Agent | 连接对象 |
  |---|---|
  | Codex | `chatgpt.com`、`auth.openai.com` |
  | Claude Code | `api.anthropic.com`、`platform.claude.com` |
  | Antigravity CLI | `cloudcode-pa.googleapis.com`、`oauth2.googleapis.com` |

  唯一的其他连接是向 `github.com` 检查新版本，不带任何 token。设置 `AGENTSWAP_NO_UPDATE_CHECK=1` 即可关闭。
- **覆盖当前登录之前**，agentswap 会先留一份加密备份，只保留最新五份。
- **开源**，MIT 许可证，不含任何第三方代码。

## 参与贡献

欢迎提问、报告问题和提交 pull request。[问题报告表单](https://github.com/WellWells/agentswap/issues/new?template=bug_report.yml)会询问排查时通常需要的信息；想支持其他 agent，可以提一个[功能建议](https://github.com/WellWells/agentswap/issues/new?template=feature_request.yml)。开发和测试方式见 [CONTRIBUTING.md](CONTRIBUTING.md)，可能泄露 token 的安全问题请按 [SECURITY.md](SECURITY.md) 私下报告。Issue 用中文写也没问题。

## 许可证

Copyright 2026 [WellsTsai](https://wellstsai.com)。[MIT 许可证](LICENSE)，另见 [NOTICE](NOTICE)。

agentswap 与 OpenAI、Anthropic、Google 没有任何关系。
