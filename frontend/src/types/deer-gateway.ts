/** Deer-shaped gateway responses under /api (see lginx internal/app/gateway). */

export interface DeerModelInfo {
  name: string
  model: string
  display_name?: string
  description?: string
  supports_thinking?: boolean
  supports_reasoning_effort?: boolean
}

export interface DeerModelsResponse {
  models: DeerModelInfo[]
}

export interface DeerMCPServer {
  enabled: boolean
  type: string
  command?: string | null
  args?: string[]
  env?: Record<string, string>
  url?: string | null
  headers?: Record<string, string>
  description?: string
  oauth?: { enabled?: boolean } | null
}

export interface DeerMCPConfigPayload {
  mcp_servers: Record<string, DeerMCPServer>
}

export interface DeerMemoryContextSection {
  summary: string
  updatedAt: string
}

export interface DeerUserContext {
  workContext: DeerMemoryContextSection
  personalContext: DeerMemoryContextSection
  topOfMind: DeerMemoryContextSection
}

export interface DeerHistoryContext {
  recentMonths: DeerMemoryContextSection
  earlierContext: DeerMemoryContextSection
  longTermBackground: DeerMemoryContextSection
}

export interface DeerFact {
  id: string
  content: string
  category: string
  confidence: number
  createdAt: string
  source: string
}

export interface DeerMemoryPayload {
  version: string
  lastUpdated: string
  user: DeerUserContext
  history: DeerHistoryContext
  facts: DeerFact[]
}
