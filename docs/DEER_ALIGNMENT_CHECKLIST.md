# lginx ↔ DeerFlow 对齐开发清单

本文档汇总 **当前 lginx 与 DeerFlow（`deer-flow/`）仍未对齐** 或可进一步增强的部分，按主题分组、带优先级，供迭代排期。  
已完成项见 [`README.md`](../README.md) 中的「Deer 兼容 API」表格。

**优先级说明**

- **P0**：阻断「行为/契约与 Deer 一致」或安全/正确性。
- **P1**：明显提升产品完整度或与 Deer 前端/脚本互通。
- **P2**：体验、工程化、可选能力。

---

## 1. 运行时与架构

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P1 | 独立 LangGraph 或「类 LangGraph」对外协议 | Deer：`/api/langgraph/*` + 多进程；lginx：单进程 Eino。若要对齐 Deer 官方前端，需代理/SDK 协议层或接受双轨。 |
| [ ] | P1 | 会话/图状态持久化（checkpoint） | Deer：可配置 checkpointer；lginx：`runtime.ExecuteTurn` 仍用进程内 checkpoint store，需明确是否跨轮次持久化、与 `LocalClient` 历史一致。 |
| [ ] | P2 | Nginx / 多服务编排文档与一键脚本 | Deer：`make dev` 多端口；lginx：可维护 `compose` 或文档说明等价拓扑。 |

---

## 2. Gateway / HTTP API

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P1 | `PUT /mcp/config` 真正落地 | 当前 **501**。可选：`LGINX_CONFIG` TOML 原子写回，或引入 `extensions_config.json` 并与 `pkg/tools/mcp` 读路径统一。参考 `deer-flow/.../routers/mcp.py`。 |
| [ ] | P1 | 上传：PDF/PPT/Excel/Word → Markdown | Deer：`markitdown` 管线；lginx：仅原文件落盘。对齐需依赖与失败策略（见 `deer-flow/.../uploads.py`）。 |
| [ ] | P1 | Artifacts：`.skill` ZIP 内文件读取 | 当前 **501**。参考 `deer-flow/backend/app/gateway/routers/artifacts.py` 中 `_extract_file_from_skill_archive`。 |
| [ ] | P2 | `POST /threads/{id}/suggestions` 真实现 | 当前空列表。Deer：基于最近消息 + LLM 生成；需模型与超时控制。 |
| [ ] | P2 | OpenAPI：`GET /openapi.json`、`/docs` | Deer：FastAPI 自带；lginx 可手写 OpenAPI 或小型生成。 |
| [ ] | P2 | 与 Deer **完全一致** 的 Agents CRUD 路径 | lginx：`/v1/agents`；Deer Gateway：`/api/agents`（经代理后为 `/agents`）。若零改 Deer 管理 UI，需别名路由或网关改写。 |
| [ ] | P2 | Channels API + 运行时 | Deer：`/api/channels`、Feishu/Slack/Telegram；lginx：**未实现**（`deer-flow/backend/app/channels`）。 |

---

## 3. 中间件链（`pkg/harness/middleware`）

以下为 Deer 有序中间件在 lginx 中 **未完全接线或仍为 noop** 的项（顺序与语义见 Deer `lead_agent` 与团队内架构文档）。

| 状态 | 优先级 | 中间件 | 说明 |
|------|--------|--------|------|
| [ ] | P0 | DanglingToolCall | 中断后补全 tool 消息，避免坏图状态。 |
| [ ] | P1 | Summarization | 触顶 token/条数时摘要历史（配置驱动）。 |
| [ ] | P1 | TodoList（计划模式） | 与 `write_todos` 类工具、state 联动。 |
| [ ] | P1 | Title | 当前有非 LLM 简化标题；Deer 为独立 title 模型与结构化归一。 |
| [ ] | P1 | Memory（队列 → 抽取 → 注入） | API 为 Deer 形体；运行时需在回合后写入队列并与 prompt 注入一致（`pkg/harness/memory` + middleware After）。 |
| [ ] | P1 | ViewImage | 多模态模型前注入 base64；与 tools 中 view_image 协同。 |
| [ ] | P1 | SubagentLimit | After 模型截断超额 `task` 调用（需先有 task 工具）。 |
| [ ] | P0 | Clarification | 拦截澄清工具并中断回合（Deer：`Command(goto=END)` 语义）。 |

---

## 4. 子代理（`pkg/harness/subagent`）

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P1 | `task` 工具接入主 Agent | 将 `Executor` / `harness_runner` 挂到 Eino 工具注册，与 Deer `task_tool` 行为对齐。 |
| [ ] | P1 | SSE/流式事件：`task_started` / `running` / `completed` / `failed` / `timed_out` | 与前端或日志消费者契约一致。 |
| [ ] | P2 | 并发与超时配置化 | 已与 Deer 常量部分对齐，可从 `pkg/harness/config` 读取。 |

---

## 5. 沙箱

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P2 | 远程 / Docker（AIO）Sandbox | Deer：`community/aio_sandbox`、Provisioner K8s；lginx：以 `LocalSandbox` 为主。 |
| [ ] | P2 | 命令与路径翻译全覆盖 | `TranslateCommand` 现为简化替换，需与 Deer 行为对拍边界用例。 |

---

## 6. MCP

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P1 | OAuth / 多传输与缓存失效 | Deer：`deerflow/mcp`（HTTP/SSE OAuth、mtime 缓存）；lginx：`pkg/tools/mcp` 需逐项对拍。 |
| [ ] | P1 | Gateway 改配置后运行时热更新 | Deer：写 `extensions_config.json`，LangGraph 侧感知；lginx：改 TOML/JSON 后是否需重载 Agent 实例要有统一策略。 |

---

## 7. Memory（数据形态与 Deer）

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P1 | `user` / `history` 结构化块 | Deer：`memory.json` + LLM updater；lginx API 已返回空壳，可逐步填 `workContext` 等或明确「仅 facts 模式」。 |
| [ ] | P2 | 与中间件 debounce 队列统一 | Deer：30s debounce + 批量提取；lginx Manager 已有防抖，需与回合结束钩子一致。 |

---

## 8. Skills / 安装形态

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P2 | `.skill` ZIP 安装到库 | Deer：`POST /api/skills/install`；lginx：Git / ClawHub + SkillHub，路径不同。可选增加兼容端点。 |

---

## 9. 配置

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P2 | `config_version` + 启动校验 + 迁移命令 | Deer：`config.yaml`、`make config-upgrade`；lginx：以 env + 可选 TOML 为主。 |
| [ ] | P2 | 统一「模型列表」与 `NewChatModelFromEnv` | 已有 `models.json` / env 推导；可演进为与运行中模型 ID 严格一致。 |

---

## 10. 嵌入式 Client 与测试

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P1 | `DeerFlowClient`（Go）覆盖 Gateway 全量响应契约 | Deer：`test_client.py` + Pydantic；lginx：`gateway_conformance_test` + `deer_gateway_test` 可扩展到 memory/mcp/suggestions 边界与错误码。 |
| [ ] | P2 | Harness 边界测试扩充 | 确保 `pkg/harness` 不导入 `internal/app`（已有基线）。 |

---

## 11. 前端（lginx `web/`、`frontend/`）

| 状态 | 优先级 | 项 | 说明 |
|------|--------|----|------|
| [ ] | P1 | 消费 Deer 形 API：models、mcp、memory、uploads、artifacts | 与 [`FRONTEND_DESIGN.md`](FRONTEND_DESIGN.md) 对齐页面与状态。 |
| [ ] | P2 | 与 Deer 官方 UI 换皮 | 需统一线程/流式协议或维持双 API（`/v1` vs LangGraph）。 |

---

## 12. 参考路径（仓库内）

- Deer Gateway 路由：`deer-flow/backend/app/gateway/`
- Deer Harness：`deer-flow/backend/packages/harness/deerflow/`
- lginx Gateway：`lginx/internal/app/gateway/`（`api.go`、`deer_api.go`、`models_registry.go`）
- lginx Harness：`lginx/pkg/harness/`

---

*文档版本：与当前代码库同步整理；随实现勾选可在 PR 中更新本文件或通过「已完成」小结链接到 README。*
