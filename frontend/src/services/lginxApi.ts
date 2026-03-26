import type { DeerModelsResponse } from '@/types/deer-gateway'
import type {
  ProjectsWorkspaceSnapshot,
  ProjectUploadIndexRow,
  ProjectWorkIndexRow,
} from '@/types/projects'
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
  ImportModelsResponse,
  ModelProviderDetailResponse,
  ModelProviderListResponse,
  ModelProviderSummary,
  ProviderModelEntry,
  TestModelProviderResponse,
  AgentNameCheckResult,
  FatherAgentInfo,
  AgentSkill,
  ListAgentBundleResponse,
  UpdateAgentRequest,
} from '@/types/lginx'

const API_BASE = import.meta.env.VITE_LGINX_API_URL || '/api/v1'
/** Deer-shaped routes proxied at /api → gateway root (not under /v1). */
const DEER_API_BASE = import.meta.env.VITE_LGINX_DEER_API_URL || '/api'

class LginxApiClient {
  private async deerRequest<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const url = `${DEER_API_BASE}${endpoint}`
    const response = await fetch(url, {
      headers: {
        'Content-Type': 'application/json',
        ...options.headers,
      },
      ...options,
    })
    if (!response.ok) {
      const text = await response.text()
      throw new Error(text || response.statusText)
    }
    if (response.status === 204) {
      return undefined as T
    }
    return response.json()
  }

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

  async getProjectsWorkspace(): Promise<ProjectsWorkspaceSnapshot> {
    return this.request<ProjectsWorkspaceSnapshot>('/projects/workspace')
  }

  async putProjectsWorkspace(body: ProjectsWorkspaceSnapshot): Promise<ProjectsWorkspaceSnapshot> {
    return this.request<ProjectsWorkspaceSnapshot>('/projects/workspace', {
      method: 'PUT',
      body: JSON.stringify(body),
    })
  }

  /** 库表 lgx_project_uploads，便于列表页只拉元数据 */
  async listProjectUploads(projectId: string): Promise<ProjectUploadIndexRow[]> {
    return this.request<ProjectUploadIndexRow[]>(
      `/projects/${encodeURIComponent(projectId)}/uploads`
    )
  }

  /** 库表 lgx_project_works */
  async listProjectWorks(projectId: string): Promise<ProjectWorkIndexRow[]> {
    return this.request<ProjectWorkIndexRow[]>(
      `/projects/${encodeURIComponent(projectId)}/works`
    )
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

  async updateAgent(id: string, body: UpdateAgentRequest): Promise<Agent> {
    return this.request<Agent>(`/agents/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    })
  }

  async deleteAgent(id: string): Promise<void> {
    await this.request<void>(`/agents/${id}`, { method: 'DELETE' })
  }

  async getFatherAgentInfo(): Promise<FatherAgentInfo> {
    return this.request<FatherAgentInfo>('/workspace/father-agent')
  }

  async checkAgentName(name: string): Promise<AgentNameCheckResult> {
    const sp = new URLSearchParams({ name })
    return this.request<AgentNameCheckResult>(`/agents/check?${sp}`)
  }

  async patchThreadMetadata(threadId: string, metadata: Record<string, string>): Promise<Thread> {
    return this.request<Thread>(`/threads/${encodeURIComponent(threadId)}`, {
      method: 'PATCH',
      body: JSON.stringify({ metadata }),
    })
  }

  async listAgentBundleFiles(agentId: string): Promise<ListAgentBundleResponse> {
    return this.request<ListAgentBundleResponse>(`/agents/${encodeURIComponent(agentId)}/files`)
  }

  async createAgentBundleDirectory(agentId: string, path: string): Promise<void> {
    await this.request<void>(`/agents/${encodeURIComponent(agentId)}/directories`, {
      method: 'POST',
      body: JSON.stringify({ path }),
    })
  }

  async createAgentBundleFile(agentId: string, path: string, content: string): Promise<void> {
    await this.request<void>(`/agents/${encodeURIComponent(agentId)}/files`, {
      method: 'POST',
      body: JSON.stringify({ path, content }),
    })
  }

  async deleteAgentBundlePath(agentId: string, path: string): Promise<void> {
    const sp = new URLSearchParams({ path })
    await this.request<void>(`/agents/${encodeURIComponent(agentId)}/file?${sp}`, {
      method: 'DELETE',
    })
  }

  async getAgentBundleFile(agentId: string, path: string): Promise<string> {
    const sp = new URLSearchParams({ path })
    const url = `${API_BASE}/agents/${encodeURIComponent(agentId)}/file?${sp}`
    const response = await fetch(url)
    if (!response.ok) {
      throw new Error(await response.text())
    }
    return response.text()
  }

  async putAgentBundleFile(agentId: string, path: string, body: string): Promise<void> {
    const sp = new URLSearchParams({ path })
    const url = `${API_BASE}/agents/${encodeURIComponent(agentId)}/file?${sp}`
    const response = await fetch(url, {
      method: 'PUT',
      headers: { 'Content-Type': 'text/plain; charset=utf-8' },
      body,
    })
    if (!response.ok) {
      throw new Error(await response.text())
    }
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

  async addSkillToAgent(agentId: string, skillLibId: string): Promise<AgentSkill> {
    return this.request<AgentSkill>(`/agents/${encodeURIComponent(agentId)}/skills`, {
      method: 'POST',
      body: JSON.stringify({ skill_lib_id: skillLibId }),
    })
  }

  async removeSkillFromAgent(agentId: string, agentSkillId: string): Promise<void> {
    await this.request<void>(
      `/agents/${encodeURIComponent(agentId)}/skills/${encodeURIComponent(agentSkillId)}`,
      { method: 'DELETE' }
    )
  }

  /** GET /memory (Deer shape: user, history, facts). */
  async getDeerMemory(): Promise<unknown> {
    return this.deerRequest<unknown>('/memory')
  }

  /** POST /memory/reload */
  async postDeerMemoryReload(): Promise<unknown> {
    return this.deerRequest<unknown>('/memory/reload', { method: 'POST', body: '{}' })
  }

  /** GET /mcp/config */
  async getDeerMCPConfig(): Promise<unknown> {
    return this.deerRequest<unknown>('/mcp/config')
  }

  /** PUT /mcp/config */
  async putDeerMCPConfig(body: unknown): Promise<unknown> {
    return this.deerRequest<unknown>('/mcp/config', {
      method: 'PUT',
      body: JSON.stringify(body),
    })
  }

  /** POST /mcp/reload (no-op beyond documentation until MCP clients are restartable in-process). */
  async postDeerMCPReload(): Promise<unknown> {
    return this.deerRequest<unknown>('/mcp/reload', { method: 'POST', body: '{}' })
  }

  /** GET /models (Deer list). */
  async listDeerModels(): Promise<unknown> {
    return this.deerRequest<unknown>('/models')
  }

  /** Typed GET /models (includes DB-backed lgx-* managed models). */
  async listDeerModelsTyped(): Promise<DeerModelsResponse> {
    return this.deerRequest<DeerModelsResponse>('/models')
  }

  async listModelProviders(): Promise<ModelProviderListResponse> {
    return this.request<ModelProviderListResponse>('/model-providers')
  }

  async getModelProvider(id: string): Promise<ModelProviderDetailResponse> {
    return this.request<ModelProviderDetailResponse>(
      `/model-providers/${encodeURIComponent(id)}`
    )
  }

  async createModelProvider(body: {
    name: string
    base_url: string
    api_key: string
  }): Promise<ModelProviderSummary> {
    return this.request<ModelProviderSummary>('/model-providers', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  }

  async patchModelProvider(
    id: string,
    body: { name?: string; base_url?: string; api_key?: string }
  ): Promise<void> {
    await this.request<void>(`/model-providers/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(body),
    })
  }

  async deleteModelProvider(id: string): Promise<void> {
    await this.request<void>(`/model-providers/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  }

  async testModelProvider(id: string): Promise<TestModelProviderResponse> {
    return this.request<TestModelProviderResponse>(
      `/model-providers/${encodeURIComponent(id)}/test`,
      { method: 'POST', body: '{}' }
    )
  }

  async importProviderModels(id: string): Promise<ImportModelsResponse> {
    return this.request<ImportModelsResponse>(
      `/model-providers/${encodeURIComponent(id)}/import-models`,
      { method: 'POST', body: '{}' }
    )
  }

  async createProviderModel(
    providerId: string,
    body: { model_id: string; display_name?: string; capabilities?: string[] }
  ): Promise<ProviderModelEntry> {
    return this.request<ProviderModelEntry>(
      `/model-providers/${encodeURIComponent(providerId)}/models`,
      { method: 'POST', body: JSON.stringify(body) }
    )
  }

  async patchProviderModel(
    providerId: string,
    mmId: string,
    body: { model_id?: string; display_name?: string; capabilities?: string[] }
  ): Promise<ProviderModelEntry> {
    return this.request<ProviderModelEntry>(
      `/model-providers/${encodeURIComponent(providerId)}/models/${encodeURIComponent(mmId)}`,
      { method: 'PATCH', body: JSON.stringify(body) }
    )
  }

  async deleteProviderModel(providerId: string, mmId: string): Promise<void> {
    await this.request<void>(
      `/model-providers/${encodeURIComponent(providerId)}/models/${encodeURIComponent(mmId)}`,
      { method: 'DELETE' }
    )
  }

  /**
   * POST /threads/:id/uploads (multipart, field name "files").
   */
  async listThreadUploads(threadId: string): Promise<{
    files: Array<{ filename?: string; virtual_path?: string; size?: number }>
    count?: number
  }> {
    return this.deerRequest(
      `/threads/${encodeURIComponent(threadId)}/uploads/list`
    )
  }

  async uploadThreadFiles(threadId: string, files: File[]): Promise<unknown> {
    const fd = new FormData()
    for (const f of files) {
      fd.append('files', f)
    }
    const url = `${DEER_API_BASE}/threads/${encodeURIComponent(threadId)}/uploads`
    const response = await fetch(url, { method: 'POST', body: fd })
    if (!response.ok) {
      throw new Error(await response.text())
    }
    return response.json()
  }

  artifactUrl(threadId: string, virtualPath: string): string {
    const p = virtualPath.replace(/^\//, '')
    return `${DEER_API_BASE}/threads/${encodeURIComponent(threadId)}/artifacts/${p}`
  }
}

export const lginxApi = new LginxApiClient()
