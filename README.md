# lginx - 超级 Agent 系统

> **对齐目标**: DeerFlow 架构 + 我们的特色多 Agent/SkillHub 功能 + 原项目可复用代码

## 架构概览

```
lginx/
├── pkg/
│   │
│   ├── harness/                    # 🔴 DeerFlow 对齐层 (核心框架)
│   │   ├── agent/                 # Agent 系统
│   │   │   ├── spec.go            # AgentSpec 定义
│   │   │   ├── instance.go        # AgentInstance 运行时
│   │   │   └── builder.go         # AgentBuilder 构建器
│   │   ├── middleware/            # 中间件链 (11个有序)
│   │   │   ├── middleware.go      # 中间件接口 + 注册表
│   │   │   └── thread_data.go    # 线程数据中间件
│   │   ├── sandbox/               # 沙箱 + 虚拟路径
│   │   │   ├── sandbox.go         # 沙箱接口
│   │   │   ├── path.go            # 虚拟路径翻译 (/mnt/...)
│   │   │   └── local/             # 本地沙箱实现
│   │   ├── subagent/              # 子代理执行器
│   │   ├── memory/                # 记忆系统 (已增强)
│   │   ├── state/                 # ThreadState
│   │   │   └── state.go
│   │   ├── config/                # 配置系统
│   │   └── client/                # 内嵌 Client (TODO)
│   │
│   ├── models/                     # 🟡 我们的特色：GORM 模型
│   │   ├── db.go                  # 数据库初始化
│   │   ├── jsonb.go               # JSONB 自定义类型
│   │   ├── agent.go               # Agent 模型
│   │   ├── skill_lib.go           # Skill 库模型
│   │   └── agent_skill.go        # Agent Skill 副本模型
│   │
│   ├── skillhub/                   # 🟡 我们的特色：SkillHub
│   │   ├── skillhub.go            # 核心接口
│   │   ├── git_puller.go          # Git 拉取器
│   │   ├── parser.go              # SKILL.md 解析 (YAML frontmatter)
│   │   └── storage.go             # 文件存储
│   │
│   ├── providers/                  # 🟢 从原项目复用：多模型提供者
│   │   ├── providers.go
│   │   ├── openai/
│   │   ├── deepseek/
│   │   ├── claude/
│   │   ├── ollama/
│   │   ├── ark/
│   │   ├── gemini/
│   │   ├── qwen/
│   │   └── openrouter/
│   │
│   ├── tools/                      # 🟢 从原项目复用：工具系统
│   │   ├── tools.go
│   │   ├── file/
│   │   ├── command/
│   │   ├── git/
│   │   ├── excel/
│   │   ├── search/
│   │   ├── fetch/
│   │   ├── doc/
│   │   ├── todo/
│   │   ├── ssh/
│   │   ├── scheduler/
│   │   ├── script/uv/
│   │   ├── script/bun/
│   │   ├── mcp/
│   │   └── approval/
│   │
│   ├── common/                     # 🟢 从原项目复用：通用工具
│   │   ├── common.go
│   │   ├── memory.go
│   │   ├── input_history.go
│   │   └── resource_cleaner.go
│   │
│   └── agentutil/                  # ⚪ 已废弃占位（请用 pkg/harness/agent）
│       └── agentutil.go
│
├── tests/
│   └── harness_boundary_test.go   # 🔴 Harness/App 边界测试
│
├── data/
│   ├── db/
│   │   └── fkteams.db             # SQLite 数据库
│   └── skills/
│       ├── lib/
│       │   ├── local/              # 本地内置 Skills
│       │   ├── market/             # 市场安装 Skills
│       │   └── git/                # Git 拉取 Skills
│       └── agents/                 # Agent 专属 Skill 副本
│
├── docs/
│   └── REUSE_ASSESSMENT.md       # 可复用代码评估
│
├── go.mod
└── README.md
```

## 成熟度：已落地 / 半落地 / 设计中

| 模块 | 成熟度 | 说明 |
|------|--------|------|
| `pkg/harness/runtime` + `client.LocalClient` | **已落地** | 中间件链 → Eino `ChatModelAgent`；同步/流式一轮对话（始终调用真实模型） |
| `pkg/harness/middleware` | **半落地** | `thread_data` / `uploads` / `sandbox` 有行为；其余为显式 noop（`LGINX_MW_DEBUG=1` 打印） |
| `pkg/models` `InitDB` PostgreSQL | **已落地** | `InitDB(dsn, "postgres")`；需有效 DSN（如 `host=... user=...`） |
| `pkg/harness/client` HTTP Gateway | **半落地** | `DeerFlowClient` + conformance tests；需独立进程对接时再补 |

### 从原项目复用的模块

| 原路径 | 新路径 | 状态 |
|--------|--------|------|
| `providers/` | `pkg/providers/` | 已落地（import 已对齐 `lginx/pkg/...`） |
| `tools/` | `pkg/tools/` | 已落地 |
| `common/` | `pkg/common/` | 已落地 |
| `memory/` | `pkg/harness/memory/` | 已落地（子系统）；与 middleware 注入未接线 |

`pkg/agentutil` 已废弃占位，请使用 `pkg/harness/agent`。

### Deer Ultra 对齐：线程 / 消息 metadata

与 Deer LangGraph `context` 对齐的键（可放在 **thread** `metadata` 或 **发送消息** `metadata`，后者覆盖前者；`AgentSpec` 指针字段可作默认值）：

| 键 | 说明 |
|----|------|
| `deer_mode` | `flash` / `standard` / `pro` / `ultra`，一次设定 `thinking_enabled` + `is_plan_mode` + `subagent_enabled` |
| `thinking_enabled` | `true` / `false` — 是否启用 extended reasoning（OpenAI 路径映射 `ReasoningEffort`） |
| `is_plan_mode` | 为 `true` 时注入计划上下文并启用 `write_todos`（工具组 `plantodos`） |
| `subagent_enabled` | 为 `false` 时从本轮工具集移除 `task` / `spawn` |
| `max_concurrent_subagents` | 每轮最多子代理委派次数（2–4，默认 3） |
| `reasoning_effort` | `minimal` / `low` / `medium` / `high`（主要影响 OpenAI 兼容） |

默认工具集（`runtime.DefaultAgentSpec`）含 `task`、`spawn`、`plantodos`；是否实际挂载由上述开关过滤。

### 进程内消息总线（可选）

[`pkg/bus`](pkg/bus) 提供 `MessageBus` + `Loop`，用于之后用与 HTTP 相同的 `LocalClient` 处理飞书/定时等入站消息（思路参考 nanobot-go/OpenClaw）。

---

### pkg/models/ - GORM 模型
- `Agent`（含 `enabled`）、`SkillLib`、`AgentSkill`、`JSONB`
- `InitDB()`：**SQLite**、`postgres`（DSN 非空）

---

### pkg/harness/middleware/ - 中间件链 (11个)
- 框架：`Middleware` / `Register` / `ExecuteChain`（Before → Main → After）
- **已落地**：`ThreadDataMiddleware`(10)、`UploadsMiddleware`(20)、`SandboxMiddleware`(30)
- **半落地**：`DanglingToolCall`(40) 悬垂 tool 修复；`Summarization`(50) 环境变量；`TodoList`(60) 在 `is_plan_mode` 下注入 `write_todos` / `todos.json`；`Title`(70)；`Memory`(80)；`ViewImage`(90)；`SubagentLimit`(95)；`Clarification`(999)

---

### ✅ pkg/harness/sandbox/ - 沙箱系统
- `Sandbox` 接口 (ExecuteCommand, ReadFile, WriteFile, ListDir)
- `Provider` 接口 (Acquire, Release)
- `PathTranslator` - 虚拟路径翻译
  - `/mnt/user-data/` → `data/threads/{id}/user-data/`
  - `/mnt/skills/` → `data/skills/`
- `LocalSandbox` + `LocalProvider` - 本地实现

---

### ✅ pkg/harness/state/ - 状态管理
- `State` - 线程状态
- `ThreadData` - 线程路径数据
- `SandboxInfo` - 沙箱信息
- `TodoItem` - 计划模式任务

---

### ✅ pkg/skillhub/ - SkillHub
- `SkillHub` - 核心管理接口
- `GitPuller` - Git 拉取器 (clone/pull)
- `ParseSkill()` - SKILL.md YAML frontmatter 解析
- `CopyToAgent()` - 从库复制到 Agent (创建独立副本)
- `UpdateAgentSkill()` - 修改 Agent 的 Skill 副本

---

### ✅ tests/ - 边界测试
- `TestHarnessNeverImportsApp()` - 确保 `pkg/harness/` 绝不导入 `internal/app/`

---

## 待完成部分

### pkg/harness/agent/ - Agent 系统
- `AgentSpec`、`AgentInstance`、`Builder`（`pkg/providers` + `pkg/tools`）
- 与 GORM 互转请使用 `pkg/agentstore`（`AgentSpecFromModel` / `AgentSpecToModel`）

---

### ✅ pkg/harness/subagent/ - 子代理执行器
- 双线程池 (`schedulerPool` + `executionPool`)
- `MAX_CONCURRENT_SUBAGENTS = 3`
- 15 分钟超时
- SSE 事件: `task_started` / `task_running` / `task_completed` / `task_failed` / `task_timed_out`

---

### ✅ pkg/harness/memory/ - 记忆系统增强
- 集成原项目的 BM25 记忆系统
- 加入防抖队列 (30s)
- 事实去重 (trim 后对比)
- 原子文件写入 (tmp + rename)

---

### ✅ pkg/harness/config/ - 配置系统
- 配置版本管理 (`config_version`)
- 自动迁移工具
- 原子文件写入

---

### internal/app/ - 应用层
- Gateway API 骨架 + `AgentExecutor` 与 `runtime.ExecuteTurn` 同路径
- IM Channels：未实现

### agents/ - Agent 实现
- Father Agent：`agents/father`（GORM + SkillHub）
- 其他垂直 Agent：未实现

---

## 核心原则

1. **Harness/App 边界**: `pkg/harness/` 绝不导入 `internal/app/`
2. **中间件顺序**: 11 个中间件严格按 Priority 执行，最后必须是 `ClarificationMiddleware`
3. **Skill 副本机制**: Agent 的 Skill 从 `SkillLib` 复制，可独立修改
4. **沙箱虚拟路径**: `/mnt/user-data/` 和 `/mnt/skills/` 统一路径格式

---

## 数据流程

### Skill 复制流程
```
SkillLib (总库，只读)
    ↓ CopyToAgent()
AgentSkill (副本，AgentID + SkillLibID，可独立修改)
```

### 中间件执行流程
```
Before (Priority 升序)
    ↓
Main Agent Execution
    ↓
After (Priority 降序)
```

---

## 环境变量（.env）

- 在 **`lginx/`** 目录：`cp .env.example .env`，按需填写（`.env` 已被 `.gitignore` 忽略）。
- 启动 Gateway 时会按顺序尝试：`LGINX_ENV_FILE`、`./.env`、`./lginx/.env`（见 `pkg/env`）。
- 配置了 **`LGINX_VOLC_ARK_API_KEY`** 时，默认聊天模型走火山方舟 Coding 端点（见 `pkg/providers.NewChatModelFromEnv`）。

## Web 前端 + Gateway（本地联调）

1. 在仓库 `lginx` 目录准备 `.env` 后启动 API：`CGO_ENABLED=0 go run ./cmd/gateway`（默认 `:8080`，可用 `LGINX_GATEWAY_ADDR`）
2. 另开终端：`cd web && npm run dev`（Vite 将 `/api` 代理到 Gateway）
3. 浏览器打开 Vite 提示的地址；聊天走真实 `DeerFlowClient` / `runtime.ExecuteTurn`（需在 `.env` 中配置模型密钥）。

## Deer 兼容 API（经 `/api` 代理）

本地 Vite 将 `/api` 前缀去掉后转发到 Gateway，因此浏览器请求 `/api/health` 即 Gateway 的 **`GET /health`**。以下路径与 [DeerFlow Gateway](https://github.com/bytedance/deer-flow) 常见路由对齐，便于共用脚本或渐进替换前端。

| 方法 | Gateway 路径 | 说明 |
|------|----------------|------|
| GET | `/health` | 健康检查 |
| GET | `/models` | 模型列表（`LGINX_MODELS_FILE` 或 `data/models.json`，否则从当前模型环境变量推导） |
| GET | `/models/{name}` | 单个模型 |
| POST | `/threads/{id}/uploads` | 多文件上传，`multipart` 字段名 `files`（**不做** PDF/PPT/Office 的 markitdown 转换，仅原样落盘） |
| GET | `/threads/{id}/uploads/list` | 列出上传文件 |
| DELETE | `/threads/{id}/uploads/{filename}` | 删除上传文件 |
| GET | `/threads/{id}/artifacts/{path...}` | 下载产物，`path` 形如 `mnt/user-data/uploads/...` 或 `mnt/skills/...`；`.skill/` 解压未实现，返回 501 |
| GET | `/memory` | Deer 形体的全局记忆 JSON；事实来自 `pkg/harness/memory`（若启用） |
| POST | `/memory/reload` | 从磁盘重载记忆 |
| GET | `/memory/config` | 记忆配置（含 `LGINX_MEMORY_ENABLED`） |
| GET | `/memory/status` | config + data |
| GET | `/mcp/config` | 从 `LGINX_CONFIG` TOML 映射为 Deer 形体的 `mcp_servers` |
| PUT | `/mcp/config` | **501**；请直接改 TOML |
| POST | `/threads/{id}/suggestions` | 返回空 `suggestions`，仅占位 |

**未纳入（与 Deer 仍有差距）**：独立 LangGraph、markitdown 上传转换、MCP 运行时写回、IM channels、artifacts 内 `.skill` 包内文件读取。

完整未对齐项与优先级排期见 **[docs/DEER_ALIGNMENT_CHECKLIST.md](docs/DEER_ALIGNMENT_CHECKLIST.md)**。

## 调试环境变量

- `LGINX_VOLC_ARK_API_KEY` / `LGINX_VOLC_ARK_BASE_URL` / `LGINX_VOLC_ARK_MODEL`：火山方舟 Coding API（与 `.env.example` 一致）
- `FIRECRAWL_API_KEY` / `TAVILY_API_KEY`：预留供后续抓取/搜索类工具读取
- `LGINX_MW_DEBUG=1`：未实现的中间件在 noop 路径打印日志
- `LGINX_CONFIG`：可选 TOML 路径（`pkg/config`，供 MCP 等读取 `[custom].mcp_servers`）
- `LGINX_STRICT_SKILLS=1`：`FatherAgent.BuildAgent` 会校验每个启用 Skill 的 `SKILL.md` 是否存在
- `LGINX_MODELS_FILE`：Deer 形 `GET /models` 的 JSON 列表文件（可选）
- `LGINX_MEMORY_ENABLED`：Deer 形 `GET /memory/config` 中 enabled / injection_enabled（`1` / `true`）
