# Hermes Agent 部署执行情况

## 概览

当前 `hermes-agent` 已完成本地可用配置，重点完成了以下事项：

- 补齐了本地 Python 运行依赖，确保 `hermes_cli.main` 可以导入和执行。
- 排查并清理了残留 `gateway.lock` 占用问题，使 `gateway` 能进入真实启动流程。
- 将 Hermes 的主模型配置切换到内网 OpenAI 兼容端点。
- 新增了 Windows PowerShell 启动脚本，便于在原生 Windows 终端中启动 CLI/TUI。
- 已由用户手动验证当前 LLM 配置可正常使用。

## 项目根路径

- 项目根目录：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main`

## 关键源文件路径

### 启动与入口

- CLI 主入口：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/hermes_cli/main.py`
- 交互 CLI/TUI 实现：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/cli.py`
- Gateway 子命令实现：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/hermes_cli/gateway.py`
- Gateway 运行主逻辑：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/gateway/run.py`
- Gateway 状态与锁文件逻辑：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/gateway/status.py`
- 配置读写实现：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/hermes_cli/config.py`
- Provider 解析与鉴权逻辑：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/hermes_cli/auth.py`

### 新增启动脚本

- Windows CLI/TUI 启动脚本：`E:/开源项目/Agent团队创建/archive/reference project/hermes-agent-main/scripts/start-hermes-cli.ps1`

## 用户级配置文件路径

Hermes 当前使用的用户目录位于：

- Hermes 用户目录：`C:/Users/zhengweicheng/.hermes`

实际已确认存在的配置文件：

- 环境变量文件：`C:/Users/zhengweicheng/.hermes/.env`
- 主配置文件：`C:/Users/zhengweicheng/.hermes/config.yaml`

## 当前生效的 LLM 配置

### `C:/Users/zhengweicheng/.hermes/.env`

```env
OPENAI_API_KEY=***已配置***
OPENAI_BASE_URL=http://llmapi.dev.efunds.com.cn/v1
```

说明：

- `OPENAI_API_KEY` 已写入 Hermes 用户环境文件。
- `OPENAI_BASE_URL` 指向内网 OpenAI 兼容接口：`http://llmapi.dev.efunds.com.cn/v1`

### `C:/Users/zhengweicheng/.hermes/config.yaml`

```yaml
model:
  default: EFundGPT-m25
  provider: custom
  base_url: http://llmapi.dev.efunds.com.cn/v1
```

说明：

- 当前默认模型：`EFundGPT-m25`
- 当前 provider：`custom`
- 当前模型请求地址：`http://llmapi.dev.efunds.com.cn/v1`

## 启动方式

### 1. 直接通过 Python 启动 CLI

```powershell
E:\开源项目\Agent团队创建\archive\reference project\hermes-agent-main\venv\Scripts\python.exe -m hermes_cli.main
```

### 2. 通过 PowerShell 启动脚本启动 CLI

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File "E:\开源项目\Agent团队创建\archive\reference project\hermes-agent-main\scripts\start-hermes-cli.ps1"
```

### 3. 通过 PowerShell 启动脚本启动 TUI

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File "E:\开源项目\Agent团队创建\archive\reference project\hermes-agent-main\scripts\start-hermes-cli.ps1" -Tui
```

## 启动脚本行为

`scripts/start-hermes-cli.ps1` 当前逻辑：

- 设置 PowerShell 输出为 UTF-8。
- 设置 `PYTHONUTF8=1`。
- 自动定位项目根目录。
- 使用项目内虚拟环境：`venv\Scripts\python.exe`
- 默认启动 `-m hermes_cli.main`
- 传入 `-Tui` 时追加 `--tui`

## 外部入口与 Gateway 执行情况

### 结论摘要

当前 Hermes Agent **并非只能通过 CLI / TUI 使用**。

代码层面已经明确存在以下入口类型：

- CLI / TUI
- Messaging Gateway
- Webhook 入口
- ACP（Agent Client Protocol）服务入口
- Dashboard / Web UI 入口

需要特别说明的是：

- 当前已完成并验证的是 **CLI / TUI + LLM 配置**。
- 当前代码库 **存在多种外部入口能力**，但本轮没有把它们全部配置成可对外访问状态。
- 因此不能将当前状态误解为“Hermes 只能本地 CLI/TUI 使用”。

### 1. CLI / TUI 入口

- 命令入口：`hermes`
- 源码入口：`hermes_cli/main.py` -> `cli.py`

这是当前已经完成验证、并且用户已成功使用的入口。

### 2. Messaging Gateway 入口

- 命令入口：`hermes gateway`
- 运行链路：`hermes_cli/main.py` -> `hermes_cli/gateway.py` -> `gateway/run.py`

该入口的定位是“多平台消息接入层”，用于连接外部平台，例如：

- Telegram
- Discord
- Slack
- WhatsApp
- Home Assistant
- Feishu
- WeCom
- QQ Bot
- Mattermost
- 其他已实现适配平台

### 3. Webhook 入口

- 命令入口：`hermes webhook`
- 代码定义位置：`hermes_cli/main.py`
- 已看到的路由说明：`/webhooks/<name>`

这说明 Hermes 具备基于 HTTP webhook 的事件触发入口，不是仅限交互式终端使用。

### 4. ACP 服务入口

- 命令入口：`hermes acp`
- 源码入口：`acp_adapter/entry.py`

该入口主要面向编辑器或 Agent Client Protocol 集成场景，属于协议服务入口，而不是仅限本地 CLI。

### 5. Dashboard / Web UI 入口

- 命令入口：`hermes dashboard`
- 代码定义位置：`hermes_cli/main.py`

该入口说明 Hermes 具备 Web UI / Dashboard 启动能力，至少在架构上并不局限于 CLI/TUI。

### Gateway 端口地址与对外监听情况

当前未确认固定对外监听端口，原因如下：

- 当前未启用任何外部 messaging platform。
- 已验证 gateway 可以进入运行逻辑，但只输出以下告警：
  - `No user allowlists configured`
  - `No messaging platforms enabled`
- 因此本轮执行未形成一个实际对外服务的固定网关监听地址。

### 关于 HTTP / WebSocket / 开放式 API 的准确判断

当前代码库**存在 HTTP / Webhook / WebSocket 相关能力**，但需要区分其用途：

1. **存在 Gateway**
   - 是，且已确认命令入口和源码入口。
   - 但它更偏向“消息平台接入网关”，不是默认对外暴露的通用业务 REST API。

2. **存在 WebSocket 能力**
   - 是，但主要体现在各平台适配层内部，例如 Home Assistant、Mattermost、WeCom、QQ Bot、Feishu、DingTalk 等接入实现。
   - 这些 WebSocket 更多是 Hermes 连接第三方平台时使用，不等价于 Hermes 默认开放一个统一的通用 WebSocket Agent API 给业务系统直接调用。

3. **存在 HTTP 入口能力**
   - 是，至少包括 webhook / dashboard 这类入口。
   - 但当前没有证据表明本轮部署已经把它配置成一个标准的、可直接对外提供 `POST /chat`、`WS /stream` 这类通用开放式 Agent API 服务。

### 本轮部署状态下的实际结论

在当前这次部署和验证范围内，可以得出更准确的结论：

- **不是只能 CLI / TUI 使用**。
- **代码层面明确具备 Gateway、Webhook、ACP、Dashboard 等多种入口**。
- **当前真正完成验证并可直接使用的是 CLI / TUI**。
- **Gateway 已验证到可启动逻辑层，但尚未配置出实际外部接入端口/地址**。
- **Webhook / ACP / Dashboard 在代码层面存在，但本轮未进一步完成端口、路由、服务监听层面的实机验证**。

## 已确认的问题与处理结果

### 1. Windows 控制台编码问题

现象：

- Hermes 某些命令会打印 Unicode 符号，默认 GBK 控制台会报 `UnicodeEncodeError`。

处理：

- 启动脚本中显式设置 UTF-8 输出。
- 同时设置 `PYTHONUTF8=1`。

### 2. `gateway.lock` 占用问题

现象：

- `C:/Users/zhengweicheng/.hermes/gateway.lock` 一度无法读取，表现为 `PermissionError`。

处理：

- 识别并结束了残留 Hermes Python 进程。
- 之后锁文件恢复可读，Gateway 能进入启动逻辑。

### 3. Claude 当前会话宿主与 prompt_toolkit 不兼容

现象：

- 在 Claude 当前的 bash/xterm 宿主里，Hermes CLI/TUI 会触发：
  - `prompt_toolkit.output.win32.NoConsoleScreenBufferError`

原因：

- 当前宿主是 `xterm-256color` 风格环境，不是 Hermes 期待的原生 Windows console buffer。

结论：

- Hermes 不适合在当前 Claude 这个终端宿主中直接交互运行。
- 应在原生 Windows PowerShell / CMD / Windows Terminal 中运行。

## 当前部署结论

当前 `hermes-agent` 已完成以下可用状态：

- 本地 Python 环境可运行。
- Hermes 配置已落到用户目录。
- 模型已切换到 `EFundGPT-m25`。
- 请求将通过 `http://llmapi.dev.efunds.com.cn/v1` 发往内网 LLM 服务。
- Windows 启动脚本已提供。
- 用户已验证当前 CLI/TUI 配置可正常使用。
- 代码层面已明确存在 **Gateway、Webhook、ACP、Dashboard** 等非 CLI/TUI 入口。
- 当前尚未完成这些外部入口的完整监听地址、端口、路由级实机验证，因此本轮不能宣称它们“已完成部署验证”，但也不能误写成“系统只能 CLI/TUI 使用”。

## 建议的后续使用方式

推荐统一使用以下命令启动：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File "E:\开源项目\Agent团队创建\archive\reference project\hermes-agent-main\scripts\start-hermes-cli.ps1"
```

如果需要 TUI：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File "E:\开源项目\Agent团队创建\archive\reference project\hermes-agent-main\scripts\start-hermes-cli.ps1" -Tui
```
