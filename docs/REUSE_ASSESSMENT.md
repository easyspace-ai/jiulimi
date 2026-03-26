# 原项目代码复用评估

## 可直接复用的模块

### ✅ 高优先级 - 几乎不需要修改

| 原路径 | 新路径 | 说明 |
|--------|--------|------|
| `providers/` | `pkg/providers/` | 多模型提供者工厂 (OpenAI/DeepSeek/Claude/...) |
| `tools/` | `pkg/tools/` | 工具系统 (file/git/excel/command/mcp/...) |
| `agents/common/` | `pkg/agentutil/` | Agent builder 工具 |
| `common/` | `pkg/common/` | 通用工具 (workspace dir, resource cleaner, etc.) |

---

### ✅ 中优先级 - 需要小改

| 原路径 | 新路径 | 修改内容 |
|--------|--------|---------|
| `memory/` | `pkg/harness/memory/` | 集成到中间件链，加入防抖队列 |

---

### ❌ 低优先级 - 新架构已重写

| 原路径 | 原因 |
|--------|------|
| `agents/` | 新架构用 GORM + AgentSpec |
| `config/` | 新架构用 GORM + 版本管理 |
| `server/` | 新架构用 internal/app/ |

---

## 详细复用清单

### 1. providers/ - 模型提供者 ✅ 直接复制

**文件**:
- `providers/providers.go` - 工厂注册表
- `providers/openai/`
- `providers/deepseek/`
- `providers/claude/`
- `providers/ollama/`
- `providers/ark/`
- `providers/gemini/`
- `providers/qwen/`
- `providers/openrouter/`

**说明**: 这部分完全独立，不依赖其他模块，直接复制。

---

### 2. tools/ - 工具系统 ✅ 直接复制

**文件**:
- `tools/tools.go` - 工具注册表
- `tools/file/`
- `tools/command/`
- `tools/git/`
- `tools/excel/`
- `tools/search/`
- `tools/fetch/`
- `tools/doc/`
- `tools/todo/`
- `tools/ssh/`
- `tools/scheduler/`
- `tools/script/uv/`
- `tools/script/bun/`
- `tools/mcp/`
- `tools/approval/`

**说明**: 完全独立，直接复制。

---

### 3. agents/common/ - Agent Builder ✅ 直接复制

**文件**:
- `agents/common/builder.go`
- `agents/common/common.go`

**新路径**: `pkg/agentutil/builder.go`, `pkg/agentutil/common.go`

**说明**: 用于从 AgentSpec 构建 Eino Agent。

---

### 4. common/ - 通用工具 ✅ 直接复制

**文件**:
- `common/common.go`
- `common/memory.go`
- `common/input_history.go`
- `common/resource_cleaner.go`

**说明**: 完全独立，直接复制。

---

### 5. memory/ - 记忆系统 ⚠️ 需要集成

**原文件**:
- `memory/types.go`
- `memory/adapter.go`
- `memory/bm25.go`
- `memory/manager.go`
- `memory/extractor.go`
- `memory/injector.go`
- `memory/markdown.go`

**新路径**: `pkg/harness/memory/`

**需要修改**:
- 加入 `queue.go` - 防抖队列
- 加入 `updater.go` - 批量更新
- 集成到 `MemoryMiddleware`

---

## 建议的复制顺序

### Phase 1: 基础依赖
```bash
# 复制 providers
cp -r ../providers pkg/

# 复制 tools
cp -r ../tools pkg/

# 复制 common
cp -r ../common pkg/

# 复制 agents/common
mkdir -p pkg/agentutil
cp ../agents/common/*.go pkg/agentutil/
```

### Phase 2: 记忆系统
```bash
# 复制 memory 并修改
cp -r ../memory pkg/harness/
# 然后加入防抖队列
```

### Phase 3: 集成
- 在 `pkg/harness/agent/builder.go` 中使用 `providers` 和 `tools`
- 在 `pkg/harness/middleware/memory.go` 中集成 `memory`

---

## go.mod 需要添加的依赖

原项目 go.mod 已包含所有需要的依赖，直接用原 go.mod 即可。
