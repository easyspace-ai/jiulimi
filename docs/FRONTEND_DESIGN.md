# lginx 前端系统设计

## 技术栈

- **框架**: React 19
- **构建工具**: Vite
- **UI 组件库**: Shadcn UI
- **AI 组件**: AI Elements (或 Vercel AI SDK)
- **状态管理**: Zustand
- **路由**: React Router v6
- **样式**: Tailwind CSS
- **类型**: TypeScript

## 系统功能架构

```
lginx/web/
├── src/
│   ├── components/
│   │   ├── ui/                    # Shadcn UI 组件
│   │   ├── chat/                  # 聊天相关组件
│   │   │   ├── ChatMessage.tsx
│   │   │   ├── ChatInput.tsx
│   │   │   ├── MessageList.tsx
│   │   │   ├── TypingIndicator.tsx
│   │   │   └── ToolCallRenderer.tsx
│   │   ├── agent/                 # Agent 管理组件
│   │   │   ├── AgentCard.tsx
│   │   │   ├── AgentList.tsx
│   │   │   ├── AgentEditor.tsx
│   │   │   ├── SkillSelector.tsx
│   │   │   └── ModelConfig.tsx
│   │   ├── skill/                 # Skill 管理组件
│   │   │   ├── SkillCard.tsx
│   │   │   ├── SkillList.tsx
│   │   │   ├── SkillInstaller.tsx
│   │   │   └── GitInstallForm.tsx
│   │   ├── thread/                # 线程管理组件
│   │   │   ├── ThreadList.tsx
│   │   │   ├── ThreadItem.tsx
│   │   │   └── ThreadTitle.tsx
│   │   ├── layout/                # 布局组件
│   │   │   ├── Sidebar.tsx
│   │   │   ├── Header.tsx
│   │   │   └── AppLayout.tsx
│   │   └── common/                # 通用组件
│   │       ├── EmptyState.tsx
│   │       ├── LoadingSpinner.tsx
│   │       └── ConfirmDialog.tsx
│   ├── pages/
│   │   ├── ChatPage.tsx            # 聊天页面
│   │   ├── AgentsPage.tsx          # Agent 管理页
│   │   ├── SkillsPage.tsx          # Skill 管理页
│   │   ├── SettingsPage.tsx        # 设置页
│   │   └── PlaygroundPage.tsx      # Playground
│   ├── hooks/
│   │   ├── useChat.ts
│   │   ├── useAgents.ts
│   │   ├── useSkills.ts
│   │   ├── useThreads.ts
│   │   └── useConfig.ts
│   ├── store/
│   │   ├── useChatStore.ts
│   │   ├── useAgentStore.ts
│   │   └── useConfigStore.ts
│   ├── types/
│   │   ├── chat.ts
│   │   ├── agent.ts
│   │   ├── skill.ts
│   │   └── api.ts
│   ├── services/
│   │   ├── api.ts                  # API 客户端
│   │   ├── sse.ts                  # SSE 客户端
│   │   └── mock.ts                 # Mock 数据
│   ├── App.tsx
│   ├── main.tsx
│   └── vite-env.d.ts
├── public/
├── package.json
├── tsconfig.json
├── vite.config.ts
├── tailwind.config.js
└── components.json
```

## 功能模块

### 1. 聊天模块 (Chat)

**页面**: `/chat/:threadId?`

**功能**:
- [ ] 消息列表展示
  - 用户消息
  - AI 回复
  - 工具调用渲染
  - 代码块高亮
  - Markdown 渲染
  - 图片预览
- [ ] 消息输入
  - 文本输入
  - 附件上传
  - 快捷键支持 (Enter 发送, Shift+Enter 换行)
  - 自动调整高度
- [ ] 线程管理
  - 创建新线程
  - 切换线程
  - 删除线程
  - 重命名线程
  - 线程列表侧边栏
- [ ] 流式输出
  - SSE 连接
  - 打字指示器
  - 增量渲染

### 2. Agent 管理模块 (Agents)

**页面**: `/agents`

**功能**:
- [ ] Agent 列表
  - 卡片视图/列表视图
  - 搜索/过滤
  - 启用/禁用
- [ ] Agent 创建
  - 名称/描述
  - System Prompt 编辑器
  - 模型配置
  - Skill 选择器
  - 工具配置
- [ ] Agent 编辑
  - 修改配置
  - 预览 System Prompt
  - 测试运行
- [ ] Agent 删除
  - 确认对话框
  - 级联删除确认

### 3. Skill 管理模块 (Skills)

**页面**: `/skills`

**功能**:
- [ ] Skill 库浏览
  - 分类过滤
  - 标签过滤
  - 搜索
- [ ] Skill 详情
  - Skill 信息展示
  - README 预览
  - 安装到 Agent
- [ ] Skill 安装
  - 本地安装
  - Git 安装 (URL + Branch)
  - 市场安装 (TODO)
- [ ] Skill 管理
  - 更新已安装的 Skill
  - 卸载 Skill
  - 编辑 Skill 副本

### 4. 设置模块 (Settings)

**页面**: `/settings`

**功能**:
- [ ] 模型配置
  - 提供商选择
  - API Key 管理
  - Base URL 配置
  - 模型参数
- [ ] 系统设置
  - 主题切换 (Light/Dark)
  - 语言切换
  - 沙箱配置
  - 记忆系统开关
- [ ] 高级设置
  - 子代理并发数
  - 超时配置
  - 调试模式

### 5. Playground 模块 (Playground)

**页面**: `/playground`

**功能**:
- [ ] Prompt 测试
  - System Prompt 编辑
  - 消息历史
  - 实时测试
- [ ] 模型对比
  - 多模型并行测试
  - 结果对比
- [ ] Tool 测试
  - 单个 Tool 测试
  - 参数配置

## 核心组件设计

### ChatMessage 组件

```tsx
interface ChatMessageProps {
  message: Message
  onRetry?: () => void
  onEdit?: (content: string) => void
}
```

### AgentCard 组件

```tsx
interface AgentCardProps {
  agent: Agent
  onEdit: (id: string) => void
  onDelete: (id: string) => void
  onToggle: (id: string, enabled: boolean) => void
  onChat: (id: string) => void
}
```

### SkillCard 组件

```tsx
interface SkillCardProps {
  skill: Skill
  onInstall: (id: string) => void
  onView: (id: string) => void
}
```

## API 集成

### 客户端封装

```typescript
// src/services/api.ts
class ApiClient {
  async listThreads(): Promise<Thread[]>
  async createThread(): Promise<Thread>
  async getThread(id: string): Promise<Thread>
  async deleteThread(id: string): Promise<void>

  async listMessages(threadId: string): Promise<Message[]>
  async sendMessage(threadId: string, content: string): Promise<Message>
  async streamMessage(threadId: string, content: string): AsyncIterable<StreamEvent>

  async listAgents(): Promise<Agent[]>
  async createAgent(data: CreateAgentRequest): Promise<Agent>
  async updateAgent(id: string, data: UpdateAgentRequest): Promise<Agent>
  async deleteAgent(id: string): Promise<void>

  async listSkills(): Promise<Skill[]>
  async installSkillFromGit(url: string, branch?: string): Promise<Skill>
  async copySkillToAgent(skillId: string, agentId: string): Promise<AgentSkill>
}
```

## 状态管理

### Chat Store (Zustand)

```typescript
interface ChatStore {
  threads: Thread[]
  currentThreadId: string | null
  messages: Record<string, Message[]>
  isLoading: boolean
  error: string | null

  actions: {
    loadThreads: () => Promise<void>
    createThread: () => Promise<void>
    selectThread: (id: string) => void
    sendMessage: (content: string) => Promise<void>
  }
}
```

### Agent Store (Zustand)

```typescript
interface AgentStore {
  agents: Agent[]
  isLoading: boolean
  error: string | null

  actions: {
    loadAgents: () => Promise<void>
    createAgent: (data: CreateAgentRequest) => Promise<void>
    updateAgent: (id: string, data: UpdateAgentRequest) => Promise<void>
    deleteAgent: (id: string) => Promise<void>
  }
}
```

## 路由设计

```
/                          -> 重定向到 /chat
/chat                      -> 聊天页面 (新线程或最近线程)
/chat/:threadId            -> 指定线程的聊天页面
/agents                    -> Agent 列表页
/agents/new                -> 创建新 Agent
/agents/:id/edit           -> 编辑 Agent
/skills                    -> Skill 库
/skills/git-install        -> Git 安装 Skill
/settings                  -> 设置页
/playground                -> Playground
```

## MVP 开发优先级

### Phase 1: 基础聊天功能
1. 项目初始化 + 基础布局
2. 线程列表 + 切换
3. 消息展示 (Markdown, 代码高亮)
4. 消息发送 (非流式)
5. Mock API

### Phase 2: Agent 管理
1. Agent 列表页
2. Agent 创建/编辑
3. 模型配置
4. Skill 选择器

### Phase 3: Skill 管理
1. Skill 列表页
2. Skill 详情页
3. Git 安装
4. Skill 复制到 Agent

### Phase 4: 完整集成
1. 真实 API 集成
2. 流式输出
3. 工具调用渲染
4. 完善设置页
