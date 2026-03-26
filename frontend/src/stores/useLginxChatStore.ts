import { create } from 'zustand'
import type { Message, StreamingToolRun } from '@/types/lginx'
import { lginxApi } from '@/services/lginxApi'
import {
  formatSubagentTaskLine,
  parseContentDelta,
  parseToolCallsPayload,
  parseToolResultDelta,
  SSE,
} from '@/lib/lginx-stream'

interface LginxChatStore {
  threads: import('@/types/lginx').Thread[]
  currentThreadId: string | null
  messages: Record<string, Message[]>
  streamingAssistantText: string
  streamingReasoningText: string
  streamingTools: StreamingToolRun[]
  /** Legacy: tool output when tool_name could not be matched */
  streamingToolOutput: string
  isLoading: boolean
  error: string | null
  /** Merged into every stream request until cleared (Father bootstrap_agent_name). */
  outboundMessageMetadata: Record<string, string> | null

  loadThreads: (agentId?: string, opts?: { silent?: boolean }) => Promise<void>
  /** Refreshes one thread (e.g. metadata.title after first reply). */
  syncThread: (threadId: string) => Promise<void>
  loadMessages: (threadId: string) => Promise<void>
  /** 参数为线程 metadata 的键值（扁平），勿再包一层 `{ metadata: … }`。 */
  createThread: (metadata?: Record<string, string>) => Promise<import('@/types/lginx').Thread | null>
  selectThread: (id: string | null) => void
  deleteThread: (id: string) => Promise<void>
  sendMessage: (
    content: string,
    metadata?: Record<string, string>,
    files?: string[]
  ) => Promise<void>
  setOutboundMessageMetadata: (meta: Record<string, string> | null) => void
  clearError: () => void
}

export const useLginxChatStore = create<LginxChatStore>((set, get) => ({
  threads: [],
  currentThreadId: null,
  messages: {},
  streamingAssistantText: '',
  streamingReasoningText: '',
  streamingTools: [],
  streamingToolOutput: '',
  isLoading: false,
  error: null,
  outboundMessageMetadata: null,

  clearError: () => set({ error: null }),
  setOutboundMessageMetadata: (meta) => set({ outboundMessageMetadata: meta }),

  loadThreads: async (agentId?: string, opts?: { silent?: boolean }) => {
    const silent = opts?.silent === true
    if (!silent) set({ isLoading: true, error: null })
    try {
      const res = await lginxApi.listThreads({ limit: 80, agent_id: agentId })
      const list = Array.isArray(res.data) ? res.data : []
      const s0 = get()
      const curId = s0.currentThreadId
      let merged = list
      if (curId && !list.some((x) => x.id === curId)) {
        const local = (s0.threads ?? []).find((x) => x.id === curId)
        if (local) {
          merged = [local, ...list.filter((x) => x.id !== curId)]
        }
      }
      set({ threads: merged, isLoading: silent ? s0.isLoading : false })

      const { useProjectWorkspaceStore } = await import('@/stores/projectWorkspaceStore')
      const syncTitle = useProjectWorkspaceStore.getState().syncSessionTitleFromThread
      for (const t of merged) {
        const tit = t.metadata?.title?.trim()
        if (tit) syncTitle(t.id, tit)
      }
    } catch (e) {
      set({
        error: e instanceof Error ? e.message : String(e),
        isLoading: false,
      })
    }
  },

  syncThread: async (threadId: string) => {
    try {
      const t = await lginxApi.getThread(threadId)
      set((s) => ({
        threads: (s.threads ?? []).map((x) => (x.id === t.id ? t : x)),
      }))
      const tit = t.metadata?.title?.trim()
      if (tit) {
        const { useProjectWorkspaceStore } = await import('@/stores/projectWorkspaceStore')
        useProjectWorkspaceStore.getState().syncSessionTitleFromThread(threadId, tit)
      }
    } catch {
      /* ignore; list will refresh on next loadThreads */
    }
  },

  loadMessages: async (threadId: string) => {
    try {
      const res = await lginxApi.listMessages(threadId, 200)
      const list = Array.isArray(res.data) ? res.data : []
      set((s) => ({
        messages: { ...s.messages, [threadId]: list },
      }))
      const { ingestProjectWorksForThread } = await import('@/lib/projectWorksIngest')
      ingestProjectWorksForThread(threadId)
    } catch (e) {
      set({ error: e instanceof Error ? e.message : String(e) })
    }
  },

  createThread: async (metadata?: Record<string, string>) => {
    set({ isLoading: true, error: null })
    try {
      const t = await lginxApi.createThread({ metadata })
      const agentId = metadata?.agent_id
      set((s) => ({
        threads: [t, ...(s.threads ?? []).filter((x) => x.id !== t.id)],
        currentThreadId: t.id,
        messages: { ...s.messages, [t.id]: s.messages[t.id] ?? [] },
        streamingAssistantText: '',
        streamingReasoningText: '',
        streamingTools: [],
        streamingToolOutput: '',
      }))
      await get().loadThreads(agentId, { silent: true })
      set({ isLoading: false })
      return t
    } catch (e) {
      set({
        error: e instanceof Error ? e.message : String(e),
        isLoading: false,
      })
      return null
    }
  },

  selectThread: (id: string | null) => {
    set({
      currentThreadId: id,
      streamingAssistantText: '',
      streamingReasoningText: '',
      streamingTools: [],
      streamingToolOutput: '',
    })
  },

  deleteThread: async (id: string) => {
    set({ error: null })
    try {
      await lginxApi.deleteThread(id)
      set((s) => {
        const threads = (s.threads ?? []).filter((t) => t.id !== id)
        const messages = { ...s.messages }
        delete messages[id]
        let currentThreadId = s.currentThreadId
        if (currentThreadId === id) {
          currentThreadId = threads[0]?.id ?? null
        }
        return {
          threads,
          messages,
          currentThreadId,
          streamingAssistantText: '',
          streamingReasoningText: '',
          streamingTools: [],
          streamingToolOutput: '',
        }
      })
    } catch (e) {
      set({ error: e instanceof Error ? e.message : String(e) })
    }
  },

  sendMessage: async (content: string, metadata?: Record<string, string>, files?: string[]) => {
    const { currentThreadId, outboundMessageMetadata } = get()
    if (!currentThreadId) return

    const tid = currentThreadId
    const mergedMeta = (() => {
      const m = { ...(outboundMessageMetadata ?? {}), ...(metadata ?? {}) }
      return Object.keys(m).length ? m : undefined
    })()
    const now = Math.floor(Date.now() / 1000)
    const userMsg: Message = {
      id: `local-user-${Date.now()}`,
      thread_id: tid,
      role: 'user',
      content,
      created_at: now,
    }

    set((s) => ({
      isLoading: true,
      error: null,
      streamingAssistantText: '',
      streamingReasoningText: '',
      streamingTools: [],
      streamingToolOutput: '',
      messages: {
        ...s.messages,
        [tid]: [...(s.messages[tid] ?? []), userMsg],
      },
    }))

    const stream = lginxApi.streamMessage(tid, {
      content,
      metadata: mergedMeta,
      ...(files?.length ? { files } : {}),
    })
    const reader = stream.getReader()

    try {
      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        if (!value) continue

        if (value.type === SSE.contentDelta) {
          const piece = parseContentDelta(value.data)
          if (piece) {
            set((s) => ({
              streamingAssistantText: s.streamingAssistantText + piece,
              streamingTools: s.streamingTools.map((t) =>
                t.phase !== 'completed' && t.result
                  ? { ...t, phase: 'completed' as const }
                  : t
              ),
            }))
          }
        } else if (value.type === SSE.reasoningDelta) {
          const piece = parseContentDelta(value.data)
          if (piece) {
            set((s) => ({
              streamingReasoningText: s.streamingReasoningText + piece,
            }))
          }
        } else if (value.type === SSE.toolPreparing) {
          const { tool_calls } = parseToolCallsPayload(value.data)
          set((s) => {
            const prep = tool_calls.map((tc, i) => {
              const name = tc.function?.name?.trim() || 'tool'
              const id = tc.id?.trim() || `prep-${Date.now()}-${i}`
              return {
                id,
                name,
                result: '',
                phase: 'preparing' as const,
              }
            })
            return { streamingTools: [...s.streamingTools, ...prep] }
          })
        } else if (value.type === SSE.toolCalls) {
          const { tool_calls } = parseToolCallsPayload(value.data)
          set((s) => {
            const finalized = s.streamingTools.map((t) => {
              if (t.phase === 'preparing') return t
              if (t.phase !== 'completed' && t.result) {
                return { ...t, phase: 'completed' as const }
              }
              return t
            })
            const prepQueue = finalized.filter((t) => t.phase === 'preparing')
            const rest = finalized.filter((t) => t.phase !== 'preparing')
            const merged: StreamingToolRun[] = tool_calls.map((tc, i) => {
              const name = tc.function?.name?.trim() || 'tool'
              const id = tc.id?.trim() || prepQueue[i]?.id || `call-${Date.now()}-${i}`
              const args = tc.function?.arguments
              const carryResult = prepQueue[i]?.result ?? ''
              return {
                id,
                name,
                arguments: args,
                result: carryResult,
                phase: 'ready' as const,
              }
            })
            const leftoverPrep = prepQueue.slice(tool_calls.length)
            return { streamingTools: [...rest, ...merged, ...leftoverPrep] }
          })
        } else if (
          value.type === SSE.taskStarted ||
          value.type === SSE.taskRunning ||
          value.type === SSE.taskCompleted ||
          value.type === SSE.taskFailed ||
          value.type === SSE.taskTimedOut
        ) {
          const line = formatSubagentTaskLine(value.type, value.data)
          if (line) {
            set((s) => ({
              streamingAssistantText: s.streamingAssistantText + line,
            }))
          }
        } else if (value.type === SSE.toolResultDelta) {
          const { delta, toolName } = parseToolResultDelta(value.data)
          if (!delta) {
            /* skip empty */
          } else {
          set((s) => {
            const tools = [...s.streamingTools]
            let idx = -1
            if (toolName) {
              idx = tools.findLastIndex(
                (t) => t.name === toolName && (t.phase === 'ready' || t.phase === 'running')
              )
            }
            if (idx < 0) {
              idx = tools.findLastIndex((t) => t.phase === 'ready' || t.phase === 'running')
            }
            if (idx < 0) {
              return { streamingToolOutput: s.streamingToolOutput + delta }
            }
            const t = tools[idx]
            tools[idx] = {
              ...t,
              result: t.result + delta,
              phase: 'running',
            }
            return { streamingTools: tools, streamingToolOutput: '' }
          })
          }
        } else if (value.type === SSE.error) {
          throw new Error(value.error || 'Stream error')
        }
      }
    } catch (e) {
      set({
        isLoading: false,
        streamingAssistantText: '',
        streamingReasoningText: '',
        streamingTools: [],
        streamingToolOutput: '',
        error: e instanceof Error ? e.message : String(e),
      })
      await get().loadMessages(tid)
      return
    } finally {
      reader.releaseLock()
    }

    set({
      streamingAssistantText: '',
      streamingReasoningText: '',
      streamingTools: [],
      streamingToolOutput: '',
    })
    try {
      await get().loadMessages(tid)
      await get().syncThread(tid)
    } finally {
      set({ isLoading: false })
    }
  },
}))
