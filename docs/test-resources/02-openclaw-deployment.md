# OpenClaw 本地部署执行情况

## 1. 当前部署状态

- 部署时间：2026-04-25
- 运行模式：`dev profile`
- 当前状态：已成功启动
- 健康检查结果：`200 {"ok":true,"status":"live"}`

## 2. 当前网关与访问地址

- WebSocket 网关地址：`ws://127.0.0.1:19001`
- 健康检查地址：`http://127.0.0.1:19001/healthz`
- Canvas 挂载地址：`http://127.0.0.1:19001/__openclaw__/canvas/`

说明：
- 当前使用的是 `--dev` 模式，因此端口不是默认的 `18789`，而是 `19001`。
- 当前 `gateway.bind` 为 `loopback`，仅本机可访问。

## 3. 项目源文件路径

OpenClaw 项目根目录：

```text
E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28
```

关键文件路径：

- 启动入口：
  - `E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\openclaw.mjs`
- 开发启动脚本：
  - `E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\scripts\run-node.mjs`
- 运行时构建脚本：
  - `E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\scripts\stage-bundled-plugin-runtime.mjs`
- 运行时依赖 staging 脚本：
  - `E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\scripts\stage-bundled-plugin-runtime-deps.mjs`
- 项目配置文件：
  - `E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\package.json`

## 4. 当前 OpenClaw 运行配置文件路径

Dev 配置文件：

```text
C:\Users\zhengweicheng\.openclaw-dev\openclaw.json
```

Dev 工作区目录：

```text
C:\Users\zhengweicheng\.openclaw\workspace-dev
```

Dev 配置中的关键项：

- profile：`dev`
- 默认模型：`efund-llm/EFundGPT-m25`
- provider：`efund-llm`
- provider baseUrl：`http://llmapi.dev.efunds.com.cn/v1`
- provider api 类型：`openai-completions`

## 5. 已同步的 LLM 配置来源

参考文件：

```text
E:\智能运营系统\isale-agent-service-new\.env
```

已读取并应用的主要字段：

- `LLM_API_BASE=http://llmapi.dev.efunds.com.cn/v1`
- `LLM_API_KEY=***`
- `LLM_MODEL_NAME=EFundGPT-m25`（当前已切换为 `EFundGPT-m25`）

说明：
- 仅同步了 LLM 相关配置。
- `.env` 中的 sandbox 相关配置暂未同步到 OpenClaw。

## 6. 当前模型验证结果

命令验证结果显示当前默认模型为：

```text
efund-llm/EFundGPT-m25
```

模型标签：

- `default`
- `configured`
- `alias:EFundGPT-m25`

## 7. 本次为成功启动所做的关键处理

### 7.1 GitHub 依赖替换

由于当前内网环境无法访问 GitHub 的 `codeload.github.com` / git 仓库依赖，本次将 `libsignal-node` 的远程依赖改为本地来源。

涉及内容：

- 本地依赖包来源：
  - `C:\Users\zhengweicheng\Downloads\libsignal-node-1c30d7d7e76a3b0aa120b04dc6a26f5a12dccf67.tar.gz`
- 本地 vendor 目录：
  - `E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\vendor\libsignal-node-1c30d7d7e76a3b0aa120b04dc6a26f5a12dccf67\`

### 7.2 Windows 软链接兼容处理

当前 Windows 环境下创建 `dist-runtime` 所需符号链接时出现 `EPERM`，因此对运行时 staging 逻辑做了兼容处理：

- 当创建 symlink 失败时，回退为复制文件/目录。

涉及脚本：

- `scripts/stage-bundled-plugin-runtime.mjs`

### 7.3 清理运行时临时残留目录

启动过程中出现过插件运行时依赖 staging 的临时目录残留，需要清理：

- 目录模式：`dist/extensions/**/.runtime-deps-*`

## 8. 当前日志文件位置

运行日志：

```text
C:\Users\ZHENGW~1\AppData\Local\Temp\openclaw\openclaw-2026-04-25.log
```

## 9. Windows 下可执行的验证命令

### 9.1 打开 OpenClaw TUI

```bat
node "E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\openclaw.mjs" --profile dev tui
```

### 9.2 查看模型列表

```bat
node "E:\智能运营系统\智能告警分析\reference project\openclaw-2026.3.28\openclaw.mjs" --profile dev models list
```

### 9.3 健康检查

```bat
node -e "fetch('http://127.0.0.1:19001/healthz').then(r=>r.text().then(t=>console.log(r.status+' '+t)))"
```

## 10. 说明与注意事项

- `pnpm dev` 在当前仓库/当前环境下不适合作为最终验证入口，实际成功启动采用的是底层命令：

```text
node scripts/run-node.mjs --dev gateway
```

- `package.json` 中某些脚本包含 Unix 风格环境变量前缀，在 Windows 下可能无法直接执行。
- 当前服务已经启动成功，且网关健康检查正常。
- 当前配置仅保证本机 dev 模式验证通过，不代表生产部署参数已完成。
