import { create } from 'zustand'
import { persist } from 'zustand/middleware'

interface AgentWorkspaceState {
  selectedAgentId: string | null
  selectedAgentName: string | null
  /** Persist agentId -> threadId for chat sessions */
  threadByAgentId: Record<string, string>
  setSelectedAgent: (id: string | null, name?: string | null) => void
  setThreadForAgent: (agentId: string, threadId: string) => void
  clearThreadForAgent: (agentId: string) => void
}

export const useAgentWorkspaceStore = create<AgentWorkspaceState>()(
  persist(
    (set) => ({
      selectedAgentId: null,
      selectedAgentName: null,
      threadByAgentId: {},
      setSelectedAgent: (id, name = null) =>
        set({ selectedAgentId: id, selectedAgentName: name ?? null }),
      setThreadForAgent: (agentId, threadId) =>
        set((s) => ({
          threadByAgentId: { ...s.threadByAgentId, [agentId]: threadId },
        })),
      clearThreadForAgent: (agentId) =>
        set((s) => {
          const next = { ...s.threadByAgentId }
          delete next[agentId]
          return { threadByAgentId: next }
        }),
    }),
    { name: 'lginx-agent-workspace' }
  )
)
