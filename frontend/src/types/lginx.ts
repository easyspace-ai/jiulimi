/** Types aligned with lginx/web and gateway JSON. */

export interface Thread {
  id: string
  created_at: number
  metadata?: Record<string, string>
}

export interface CreateThreadRequest {
  metadata?: Record<string, string>
}

export interface ListThreadsResponse {
  data: Thread[]
  has_more: boolean
  first_id?: string
  last_id?: string
}

export interface Message {
  id: string
  thread_id: string
  role: 'user' | 'assistant'
  content: string
  files?: string[]
  created_at: number
  metadata?: Record<string, string>
}

export interface SendMessageRequest {
  content: string
  files?: string[]
  metadata?: Record<string, string>
}

export interface ListMessagesResponse {
  data: Message[]
  has_more: boolean
  first_id?: string
  last_id?: string
}

export interface StreamEvent {
  type: string
  data?: unknown
  error?: string
}

export interface StreamToolCall {
  id?: string
  type?: string
  index?: number
  function?: { name?: string; arguments?: string }
}

export interface StreamingToolRow {
  name: string
  arguments?: string
  phase: 'preparing' | 'ready'
}

export interface ModelConfig {
  provider: string
  base_url?: string
  api_key?: string
  model_name: string
  max_tokens?: number
  temperature?: number
}

export interface MCPServerConfig {
  name: string
  enabled: boolean
  transport_type: 'stdio' | 'http'
  command?: string
  args?: string[]
  url?: string
}

export interface AgentSkill {
  id: string
  name: string
  description: string
  version: string
  storage_path: string
  enabled: boolean
  sort_order: number
  skill_lib_id?: string
}

export interface Agent {
  id: string
  name: string
  description: string
  version: string
  system_prompt: string
  model_config: ModelConfig
  tool_names: string[]
  mcp_servers: MCPServerConfig[]
  tags: string[]
  is_public: boolean
  created_by?: string
  skills: AgentSkill[]
  created_at: string
  updated_at: string
}

export interface CreateAgentRequest {
  name: string
  description: string
  system_prompt?: string
  model?: ModelConfig
  skill_ids?: string[]
  tool_names?: string[]
  metadata?: Record<string, string>
}

/** DB/source field; use claw_source for ChatClaw-style builtin|market|local. */
export interface Skill {
  id: string
  /** Same as name for library skills; aligns with ChatClaw slug. */
  slug?: string
  name: string
  description: string
  version: string
  source: 'local' | 'git' | 'market'
  claw_source?: 'builtin' | 'market' | 'local'
  source_url?: string
  source_branch?: string
  storage_path: string
  author?: string
  license?: string
  allowed_tools: string[]
  category?: string
  tags: string[]
  enabled: boolean
  /** RFC3339; mirrors ChatClaw installedAt. */
  installedAt?: string
  created_at: string
  updated_at: string
}

/** ClawHub list/search item (gateway JSON). */
export interface MarketSkill {
  slug: string
  displayName: string
  summary: string
  version: string
  downloads?: number
  installs?: number
  stars?: number
  installed?: boolean
}

export interface MarketExploreResult {
  items: MarketSkill[]
  nextCursor?: string
}

export interface MarketSearchResponse {
  results: MarketSkill[]
}
