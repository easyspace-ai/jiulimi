import { useCallback, useEffect, useState } from 'react'
import { lginxApi } from '@/services/lginxApi'
import type { Thread } from '@/types/lginx'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { useAgentWorkspaceStore } from '@/stores/agentWorkspaceStore'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Loader2, MessageSquare } from 'lucide-react'
import { cn } from '@/lib/utils'

interface AgentHistoryPanelProps {
  agentId: string
  agentName?: string
  onOpenThread?: () => void
}

export function AgentHistoryPanel({ agentId, agentName, onOpenThread }: AgentHistoryPanelProps) {
  const [threads, setThreads] = useState<Thread[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState<string | null>(null)

  const load = useCallback(async () => {
    setErr(null)
    setLoading(true)
    try {
      const r = await lginxApi.listThreads({ agent_id: agentId, limit: 100 })
      setThreads(Array.isArray(r.data) ? r.data : [])
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [agentId])

  useEffect(() => {
    void load()
  }, [load])

  const currentThreadId = useLginxChatStore((s) => s.currentThreadId)

  const openThread = async (tid: string) => {
    useAgentWorkspaceStore.getState().setThreadForAgent(agentId, tid)
    useLginxChatStore.getState().selectThread(tid)
    await useLginxChatStore.getState().loadMessages(tid)
    onOpenThread?.()
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 items-center justify-between border-b border-border px-4 py-2">
        <span className="text-sm text-muted-foreground">
          对话历史{agentName ? ` · ${agentName}` : ''}
        </span>
        <Button size="sm" variant="outline" className="h-8" onClick={() => void load()}>
          刷新
        </Button>
      </div>
      {err && (
        <div className="shrink-0 border-b border-border px-4 py-2 text-xs text-destructive">{err}</div>
      )}
      <ScrollArea className="flex-1">
        <div className="space-y-1 p-3">
          {loading ? (
            <div className="flex justify-center py-12 text-muted-foreground">
              <Loader2 className="h-6 w-6 animate-spin" />
            </div>
          ) : threads.length === 0 ? (
            <p className="text-sm text-muted-foreground px-1">暂无会话记录。</p>
          ) : (
            threads.map((t) => (
              <button
                key={t.id}
                type="button"
                onClick={() => void openThread(t.id)}
                className={cn(
                  'flex w-full items-center gap-2 rounded-md border border-transparent px-3 py-2 text-left text-sm transition-colors',
                  currentThreadId === t.id
                    ? 'border-primary/30 bg-primary/10'
                    : 'hover:bg-muted'
                )}
              >
                <MessageSquare className="h-4 w-4 shrink-0 opacity-60" />
                <span className="font-mono text-xs truncate">{t.id}</span>
                {t.metadata?.agent_display_name && (
                  <span className="text-xs text-muted-foreground truncate">
                    {t.metadata.agent_display_name}
                  </span>
                )}
              </button>
            ))
          )}
        </div>
      </ScrollArea>
    </div>
  )
}
