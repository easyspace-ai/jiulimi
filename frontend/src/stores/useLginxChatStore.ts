import { create } from 'zustand'
import type { Message, StreamingToolRow } from '@/types/lginx'
import { lginxApi } from '@/services/lginxApi'
import { parseContentDelta, parseToolCallsPayload, SSE } from '@/lib/lginx-stream'

interface LginxChatStore {
  threads: import('@/types/lginx').Thread[]
  currentThreadId: string | null
  messages: Record<string, Message[]>
  streamingAssistantText: string
  streamingReasoningText: string
  streamingTools: StreamingToolRow[]
  streamingToolOutput: string
  isLoading: boolean
  error: string | null

  loadThreads: (agentId?: string) => Promise<void>
  /** Refreshes one thread (e.g. metadata.title after first reply). */
  syncThread: (threadId: string) => Promise<void>
  loadMessages: (threadId: string) => Promise<void>
  createThread: (metadata?: Record<string, string>) => Promise<import('@/types/lginx').Thread | null>
  selectThread: (id: string | null) => void
  deleteThread: (id: string) => Promise<void>
  sendMessage: (content: string) => Promise<void>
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

  clearError: () => set({ error: null }),

  loadThreads: async (agentId?: string) => {
    set({ isLoading: true, error: null })
    try {
      const res = await lginxApi.listThreads({ limit: 80, agent_id: agentId })
      const list = Array.isArray(res.data) ? res.data : []
      set({ threads: list, isLoading: false })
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
    } catch (e) {
      set({ error: e instanceof Error ? e.message : String(e) })
    }
  },

  createThread: async (metadata?: Record<string, string>) => {
    set({ isLoading: true, error: null })
    try {
      const t = await lginxApi.createThread({ metadata })
      set((s) => ({
        threads: [t, ...(s.threads ?? [])],
        currentThreadId: t.id,
        messages: { ...s.messages, [t.id]: s.messages[t.id] ?? [] },
        streamingAssistantText: '',
        streamingReasoningText: '',
        streamingTools: [],
        streamingToolOutput: '',
        isLoading: false,
      }))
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

  sendMessage: async (content: string) => {
    const { currentThreadId } = get()
    if (!currentThreadId) return

    const tid = currentThreadId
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

    const stream = lginxApi.streamMessage(tid, { content })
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
          for (const tc of tool_calls) {
            const name = tc.function?.name?.trim() || 'tool'
            set((s) => ({
              streamingTools: [...s.streamingTools, { name, phase: 'preparing' }],
            }))
          }
        } else if (value.type === SSE.toolCalls) {
          const { tool_calls } = parseToolCallsPayload(value.data)
          const rows: StreamingToolRow[] = tool_calls.map((tc) => ({
            name: tc.function?.name?.trim() || 'tool',
            arguments: tc.function?.arguments,
            phase: 'ready',
          }))
          set({ streamingTools: rows })
        } else if (value.type === SSE.toolResultDelta) {
          const piece = parseContentDelta(value.data)
          if (piece) {
            set((s) => ({
              streamingToolOutput: s.streamingToolOutput + piece,
            }))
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
