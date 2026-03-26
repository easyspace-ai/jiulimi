import { useEffect } from 'react'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { useAgentWorkspaceStore } from '@/stores/agentWorkspaceStore'
import { LginxMessageList } from './LginxMessageList'
import { LginxChatInput } from './LginxChatInput'
import { Button } from '@/components/ui/button'

interface AgentChatPanelProps {
  agentId: string
  agentName?: string
}

export function AgentChatPanel({ agentId, agentName }: AgentChatPanelProps) {
  const currentThreadId = useLginxChatStore((s) => s.currentThreadId)
  const error = useLginxChatStore((s) => s.error)
  const clearError = useLginxChatStore((s) => s.clearError)

  useEffect(() => {
    let cancelled = false
    const run = async () => {
      await useLginxChatStore.getState().loadThreads(agentId)
      if (cancelled) return

      const cached =
        useAgentWorkspaceStore.getState().threadByAgentId[agentId] ?? null
      const threads = useLginxChatStore.getState().threads
      if (cached && threads.some((t) => t.id === cached)) {
        useLginxChatStore.getState().selectThread(cached)
        await useLginxChatStore.getState().loadMessages(cached)
        return
      }

      const meta: Record<string, string> = { agent_id: agentId }
      if (agentName) meta.agent_display_name = agentName
      const t = await useLginxChatStore.getState().createThread(meta)
      if (cancelled || !t) return
      useAgentWorkspaceStore.getState().setThreadForAgent(agentId, t.id)
      useLginxChatStore.getState().selectThread(t.id)
      await useLginxChatStore.getState().loadMessages(t.id)
    }
    void run()
    return () => {
      cancelled = true
    }
  }, [agentId, agentName])

  return (
    <div className="flex h-full min-h-0 flex-col bg-background">
      <div className="flex h-9 shrink-0 items-center justify-between border-b border-border px-4">
        <span className="text-sm font-medium text-muted-foreground truncate">
          {agentName ? `与「${agentName}」对话` : 'Agent 对话'}
        </span>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="text-xs"
          onClick={async () => {
            const meta: Record<string, string> = { agent_id: agentId }
            if (agentName) meta.agent_display_name = agentName
            const t = await useLginxChatStore.getState().createThread(meta)
            if (t) {
              useAgentWorkspaceStore.getState().setThreadForAgent(agentId, t.id)
              useLginxChatStore.getState().selectThread(t.id)
              await useLginxChatStore.getState().loadMessages(t.id)
            }
          }}
        >
          新会话
        </Button>
      </div>
      {error && (
        <div className="flex items-center justify-between gap-2 border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-sm text-destructive">
          <span className="min-w-0 break-words">{error}</span>
          <Button type="button" variant="ghost" size="sm" className="shrink-0" onClick={() => clearError()}>
            关闭
          </Button>
        </div>
      )}
      <div className="min-h-0 flex-1 overflow-hidden">
        <LginxMessageList key={currentThreadId ?? 'none'} />
      </div>
      <LginxChatInput />
    </div>
  )
}
