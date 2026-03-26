import { useEffect } from 'react'
import { MessageSquare } from 'lucide-react'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { useAgentWorkspaceStore } from '@/stores/agentWorkspaceStore'
import { cn } from '@/lib/utils'

function formatThreadTime(createdAt: number) {
  if (!createdAt) return ''
  const d = new Date(createdAt * 1000)
  return d.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

export function AgentChatSessionPanel() {
  const agentId = useAgentWorkspaceStore((s) => s.selectedAgentId)
  const threads = useLginxChatStore((s) => s.threads)
  const currentThreadId = useLginxChatStore((s) => s.currentThreadId)
  const loadThreads = useLginxChatStore((s) => s.loadThreads)
  const selectThread = useLginxChatStore((s) => s.selectThread)
  const loadMessages = useLginxChatStore((s) => s.loadMessages)
  const setThreadForAgent = useAgentWorkspaceStore((s) => s.setThreadForAgent)

  useEffect(() => {
    if (agentId) void loadThreads(agentId)
  }, [agentId, loadThreads])

  if (!agentId) {
    return null
  }

  const agentThreads = (threads ?? []).filter((t) => t.metadata?.agent_id === agentId)

  return (
    <div className="flex h-full min-h-0 flex-col text-sm">
      <div className="flex-1 overflow-y-auto py-1">
        {agentThreads.length === 0 ? (
          <p className="px-3 py-4 text-xs text-muted-foreground">暂无会话，发送消息后会出现于此。</p>
        ) : (
          <ul className="space-y-0.5 px-1">
            {agentThreads.map((t) => {
              const label =
                (t.metadata?.title && t.metadata.title.trim()) || '新会话'
              const active = currentThreadId === t.id
              return (
                <li key={t.id}>
                  <button
                    type="button"
                    onClick={async () => {
                      selectThread(t.id)
                      setThreadForAgent(agentId, t.id)
                      await loadMessages(t.id)
                    }}
                    className={cn(
                      'flex w-full min-w-0 items-start gap-2 rounded-md px-2 py-2 text-left transition-colors',
                      active
                        ? 'bg-primary/15 text-foreground'
                        : 'text-muted-foreground hover:bg-muted/80 hover:text-foreground'
                    )}
                  >
                    <MessageSquare className="mt-0.5 h-4 w-4 shrink-0 opacity-70" />
                    <span className="min-w-0 flex-1">
                      <span className="line-clamp-2 font-medium text-foreground">{label}</span>
                      <span className="mt-0.5 block text-[10px] text-muted-foreground">
                        {formatThreadTime(t.created_at)}
                      </span>
                    </span>
                  </button>
                </li>
              )
            })}
          </ul>
        )}
      </div>
    </div>
  )
}
