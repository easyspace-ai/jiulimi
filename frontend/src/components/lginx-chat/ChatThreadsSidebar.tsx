import { useEffect, useMemo } from 'react'
import { MessageSquarePlus, RefreshCw, Trash2 } from 'lucide-react'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'

function threadLabel(t: { metadata?: Record<string, string> }): string {
  const title = t.metadata?.title?.trim()
  if (title) return title
  return '新会话'
}

/** 左侧栏：仅「无 agent_id」的通用会话（与 Agent 工作台线程分离） */
export function ChatThreadsSidebar() {
  const threads = useLginxChatStore((s) => s.threads)
  const currentThreadId = useLginxChatStore((s) => s.currentThreadId)
  const loadThreads = useLginxChatStore((s) => s.loadThreads)
  const createThread = useLginxChatStore((s) => s.createThread)
  const selectThread = useLginxChatStore((s) => s.selectThread)
  const deleteThread = useLginxChatStore((s) => s.deleteThread)
  const isLoading = useLginxChatStore((s) => s.isLoading)

  useEffect(() => {
    void loadThreads()
  }, [loadThreads])

  const generalThreads = useMemo(
    () => [...threads].filter((t) => !t.metadata?.agent_id).sort((a, b) => b.created_at - a.created_at),
    [threads]
  )

  const onNewChat = async () => {
    const t = await createThread({ title: '新会话' })
    if (t) selectThread(t.id)
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 items-center gap-1 border-b border-border p-2">
        <Button
          type="button"
          size="sm"
          className="flex-1 justify-start gap-1.5"
          onClick={() => void onNewChat()}
          disabled={isLoading}
        >
          <MessageSquarePlus className="h-4 w-4" />
          新会话
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          className="h-8 w-8 shrink-0"
          title="刷新列表"
          onClick={() => void loadThreads()}
          disabled={isLoading}
        >
          <RefreshCw className={cn('h-3.5 w-3.5 text-muted-foreground', isLoading && 'animate-spin')} />
        </Button>
      </div>
      <ScrollArea className="min-h-0 flex-1">
        <ul className="p-1">
          {generalThreads.length === 0 ? (
            <li className="px-2 py-8 text-center text-xs text-muted-foreground">
              暂无会话，点击「新会话」开始
            </li>
          ) : (
            generalThreads.map((t) => {
              const active = t.id === currentThreadId
              return (
                <li key={t.id} className="group relative mb-0.5">
                  <button
                    type="button"
                    onClick={() => {
                      selectThread(t.id)
                      void useLginxChatStore.getState().loadMessages(t.id)
                    }}
                    className={cn(
                      'flex w-full items-center rounded-md px-2 py-2 pr-8 text-left text-sm transition-colors',
                      active
                        ? 'bg-primary/15 text-foreground font-medium'
                        : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                    )}
                  >
                    <span className="min-w-0 flex-1 truncate">{threadLabel(t)}</span>
                  </button>
                  <button
                    type="button"
                    className={cn(
                      'absolute right-1 top-1/2 -translate-y-1/2 rounded p-1 text-muted-foreground opacity-0 hover:bg-destructive/10 hover:text-destructive group-hover:opacity-100',
                      active && 'opacity-100'
                    )}
                    title="删除会话"
                    onClick={(e) => {
                      e.stopPropagation()
                      void deleteThread(t.id)
                    }}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </li>
              )
            })
          )}
        </ul>
      </ScrollArea>
    </div>
  )
}
