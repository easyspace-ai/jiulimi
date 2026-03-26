import type {
  Thread,
  CreateThreadRequest,
  ListThreadsResponse,
  SendMessageRequest,
  ListMessagesResponse,
  StreamEvent,
  Agent,
  CreateAgentRequest,
  Skill,
  MarketExploreResult,
  MarketSearchResponse,
} from '@/types/lginx'

const API_BASE = import.meta.env.VITE_LGINX_API_URL || '/api/v1'

class LginxApiClient {
  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const url = `${API_BASE}${endpoint}`
    const response = await fetch(url, {
      headers: {
        'Content-Type': 'application/json',
        ...options.headers,
      },
      ...options,
    })

    if (!response.ok) {
      const text = await response.text()
      let message = text || response.statusText
      try {
        const j = JSON.parse(text) as { message?: string }
        if (j.message) message = j.message
      } catch {
        // plain text
      }
      throw new Error(message || `API Error: ${response.status}`)
    }

    if (response.status === 204) {
      return undefined as T
    }

    return response.json()
  }

  async listThreads(params?: {
    limit?: number
    agent_id?: string
  }): Promise<ListThreadsResponse> {
    const sp = new URLSearchParams()
    if (params?.limit) sp.set('limit', String(params.limit))
    if (params?.agent_id) sp.set('agent_id', params.agent_id)
    const q = sp.toString() ? `?${sp}` : ''
    return this.request<ListThreadsResponse>(`/threads${q}`)
  }

  async createThread(req?: CreateThreadRequest): Promise<Thread> {
    return this.request<Thread>('/threads', {
      method: 'POST',
      body: JSON.stringify(req ?? {}),
    })
  }

  async getThread(id: string): Promise<Thread> {
    return this.request<Thread>(`/threads/${encodeURIComponent(id)}`)
  }

  async deleteThread(id: string): Promise<void> {
    await this.request<void>(`/threads/${id}`, { method: 'DELETE' })
  }

  async listMessages(threadId: string, limit = 200): Promise<ListMessagesResponse> {
    return this.request<ListMessagesResponse>(
      `/threads/${threadId}/messages?limit=${limit}`
    )
  }

  streamMessage(threadId: string, req: SendMessageRequest): ReadableStream<StreamEvent> {
    const url = `${API_BASE}/threads/${threadId}/messages/stream`

    return new ReadableStream({
      async start(controller) {
        try {
          const response = await fetch(url, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(req),
          })

          if (!response.ok) {
            const text = await response.text()
            throw new Error(text || `Stream failed: ${response.status}`)
          }

          const reader = response.body?.getReader()
          if (!reader) throw new Error('No response body')

          const decoder = new TextDecoder()
          let buffer = ''

          while (true) {
            const { done, value } = await reader.read()
            if (done) break

            buffer += decoder.decode(value, { stream: true })
            const lines = buffer.split('\n')
            buffer = lines.pop() || ''

            for (const line of lines) {
              if (line.startsWith('data: ')) {
                try {
                  const event = JSON.parse(line.slice(6)) as StreamEvent
                  controller.enqueue(event)
                } catch {
                  /* skip */
                }
              }
            }
          }

          controller.close()
        } catch (error) {
          controller.error(error)
        }
      },
    })
  }

  async listAgents(): Promise<Agent[]> {
    return this.request<Agent[]>('/agents')
  }

  async createAgent(req: CreateAgentRequest): Promise<Agent> {
    return this.request<Agent>('/agents', {
      method: 'POST',
      body: JSON.stringify(req),
    })
  }

  async getAgent(id: string): Promise<Agent> {
    return this.request<Agent>(`/agents/${id}`)
  }

  async deleteAgent(id: string): Promise<void> {
    await this.request<void>(`/agents/${id}`, { method: 'DELETE' })
  }

  /**
   * List skill library entries. Defaults to include_disabled=true for management UIs.
   * `filter` uses ChatClaw semantics: builtin → built-in/local, market, local → git-installed.
   */
  async listSkills(params?: {
    includeDisabled?: boolean
    source?: string
    category?: string
    filter?: 'all' | 'builtin' | 'market' | 'local'
  }): Promise<Skill[]> {
    const sp = new URLSearchParams()
    const include = params?.includeDisabled !== false
    if (include) sp.set('include_disabled', 'true')
    if (params?.source) sp.set('source', params.source)
    if (params?.category) sp.set('category', params.category)
    if (params?.filter && params.filter !== 'all') sp.set('filter', params.filter)
    const q = sp.toString() ? `?${sp}` : ''
    return this.request<Skill[]>(`/skills${q}`)
  }

  /** Enable/disable by UUID or skill name (slug). */
  async setSkillEnabled(idOrSlug: string, enabled: boolean): Promise<Skill> {
    return this.request<Skill>(`/skills/${encodeURIComponent(idOrSlug)}`, {
      method: 'PATCH',
      body: JSON.stringify({ enabled }),
    })
  }

  /** Remove market or git skill; built-in (local source) returns 403 from gateway. */
  async uninstallSkill(idOrSlug: string): Promise<void> {
    await this.request<void>(`/skills/${encodeURIComponent(idOrSlug)}`, { method: 'DELETE' })
  }

  async exploreMarketSkills(params?: {
    limit?: number
    sort?: string
    cursor?: string
  }): Promise<MarketExploreResult> {
    const sp = new URLSearchParams()
    if (params?.limit != null) sp.set('limit', String(params.limit))
    if (params?.sort) sp.set('sort', params.sort)
    if (params?.cursor) sp.set('cursor', params.cursor)
    const q = sp.toString() ? `?${sp}` : ''
    return this.request<MarketExploreResult>(`/skills/market/explore${q}`)
  }

  async searchMarketSkills(q: string, limit = 20): Promise<MarketSearchResponse> {
    const sp = new URLSearchParams()
    sp.set('q', q)
    sp.set('limit', String(limit))
    return this.request<MarketSearchResponse>(`/skills/market/search?${sp}`)
  }

  async installMarketSkill(slug: string, version?: string): Promise<Skill> {
    return this.request<Skill>('/skills/market/install', {
      method: 'POST',
      body: JSON.stringify({ slug, version: version ?? '' }),
    })
  }

  async installSkillFromGit(url: string, branch?: string): Promise<Skill> {
    return this.request<Skill>('/skills/install/git', {
      method: 'POST',
      body: JSON.stringify({ url, branch }),
    })
  }

  async copySkillToAgent(skillId: string, agentId: string): Promise<void> {
    await this.request<void>(`/skills/${skillId}/copy/${agentId}`, {
      method: 'POST',
    })
  }
}

export const lginxApi = new LginxApiClient()
